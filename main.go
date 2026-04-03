package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"leetcode-sync/client"
	"leetcode-sync/model"
	"leetcode-sync/syncer"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

func main() {
	syncCmd := flag.NewFlagSet("sync", flag.ExitOnError)
	limit := syncCmd.Int("limit", 5, "每题最多拉取几份提交")
	lang := syncCmd.String("lang", "", "只拉取指定语言的提交，如 go、python，空表示全部")
	configPath := syncCmd.String("config", "config.json", "配置文件路径")
	problemsPath := syncCmd.String("problems", "problems.json", "题单文件路径")

	if len(os.Args) < 2 {
		printUsage(syncCmd)
		os.Exit(0)
	}

	switch os.Args[1] {
	case "version", "-version", "--version", "-v":
		printVersion()
	case "list":
		listCmd := flag.NewFlagSet("list", flag.ExitOnError)
		listProblems := listCmd.String("problems", "problems.json", "题单文件路径")
		_ = listCmd.Parse(os.Args[2:])
		runList(*listProblems)
	case "pick":
		pickCmd := flag.NewFlagSet("pick", flag.ExitOnError)
		pickConfig := pickCmd.String("config", "config.json", "配置文件路径")
		pickProblems := pickCmd.String("problems", "problems.json", "题单文件路径")
		pickLang := pickCmd.String("lang", "golang", "目标语言（默认 golang）")
		_ = pickCmd.Parse(os.Args[2:])
		if pickCmd.NArg() == 0 {
			log.Fatal("请提供题目 ID 或 Slug，例如: leetcode-sync pick 1 或 leetcode-sync pick two-sum")
		}
		runPick(*pickConfig, *pickProblems, pickCmd.Arg(0), *pickLang)
	case "open":
		openCmd := flag.NewFlagSet("open", flag.ExitOnError)
		openConfig := openCmd.String("config", "config.json", "配置文件路径")
		openProblems := openCmd.String("problems", "problems.json", "题单文件路径")
		_ = openCmd.Parse(os.Args[2:])
		target := ""
		if openCmd.NArg() > 0 {
			target = openCmd.Arg(0)
		}
		runOpen(*openConfig, *openProblems, target)
	case "ping":
		pingCmd := flag.NewFlagSet("ping", flag.ExitOnError)
		pingConfig := pingCmd.String("config", "config.json", "配置文件路径")
		_ = pingCmd.Parse(os.Args[2:])
		runPing(*pingConfig)
	case "sync":
		_ = syncCmd.Parse(os.Args[2:])
		runSync(*configPath, *problemsPath, *limit, *lang)
	case "fix":
		fixCmd := flag.NewFlagSet("fix", flag.ExitOnError)
		fixDir := fixCmd.String("dir", "./leetcode-practice", "要修复的目录")
		_ = fixCmd.Parse(os.Args[2:])
		fmt.Printf("修复 %s 下所有 .go 文件...\n", *fixDir)
		if err := syncer.FixExisting(*fixDir); err != nil {
			log.Fatalf("修复失败: %v", err)
		}
		fmt.Println("修复完成")
	case "fix-header":
		hCmd := flag.NewFlagSet("fix-header", flag.ExitOnError)
		hConfig := hCmd.String("config", "config.json", "配置文件路径")
		hProblems := hCmd.String("problems", "problems.json", "题单文件路径")
		hDir := hCmd.String("dir", "./leetcode-practice", "目录")
		_ = hCmd.Parse(os.Args[2:])
		cfg, err := loadConfig(*hConfig)
		if err != nil {
			log.Fatalf("加载配置失败: %v", err)
		}
		problems, err := syncer.LoadProblems(*hProblems)
		if err != nil {
			log.Fatalf("加载题单失败: %v", err)
		}
		absDir := *hDir
		if !filepath.IsAbs(absDir) {
			wd, _ := os.Getwd()
			absDir = filepath.Join(wd, absDir)
		}
		fmt.Printf("为 %s 下的 solution.go 补充题目链接...\n", absDir)
		if err := syncer.FixHeaders(absDir, cfg.Site, problems); err != nil {
			log.Fatalf("失败: %v", err)
		}
		fmt.Println("完成")
	case "fetch-desc":
		descCmd := flag.NewFlagSet("fetch-desc", flag.ExitOnError)
		descConfig := descCmd.String("config", "config.json", "配置文件路径")
		descProblems := descCmd.String("problems", "problems.json", "题单文件路径")
		descDir := descCmd.String("dir", "./leetcode-practice", "输出目录")
		_ = descCmd.Parse(os.Args[2:])
		runFetchDesc(*descConfig, *descProblems, *descDir)
	case "submit":
		submitCmd := flag.NewFlagSet("submit", flag.ExitOnError)
		submitConfig := submitCmd.String("config", "config.json", "配置文件路径")
		submitSlug := submitCmd.String("slug", "", "题目 slug，如 two-sum")
		submitFile := submitCmd.String("file", "", "要提交的 .go 文件路径")
		submitLang := submitCmd.String("lang", "", "提交语言（留空则根据文件扩展名自动推断）")
		_ = submitCmd.Parse(os.Args[2:])
		runSubmit(*submitConfig, *submitSlug, *submitFile, *submitLang)
	case "mcp":
		runMCP()
	default:
		fmt.Printf("未知命令 %q，可用命令: version, list, pick, open, ping, sync, fix, fix-header, fetch-desc, submit, mcp\n", os.Args[1])
		os.Exit(1)
	}
}

func printUsage(syncCmd *flag.FlagSet) {
	fmt.Println("用法: leetcode-sync <命令> [选项]")
	fmt.Println("  version    查看当前安装版本")
	fmt.Println("  list       列出题单中的所有题目")
	fmt.Println("  pick       在本地初始化某道题（按 ID 或 Slug）")
	fmt.Println("  open       在浏览器中打开某道题（或当前目录的题）")
	fmt.Println("  ping       验证 Cookie 是否有效")
	fmt.Println("  sync       执行题单同步")
	fmt.Println("  fix        修复已拉取文件的编译问题（注入类型定义）")
	fmt.Println("  fix-header 为已拉取的 solution.go 补充题目链接")
	fmt.Println("  fetch-desc 为已拉取的题目补全题目描述 problem.md")
	fmt.Println("  submit     提交指定题目的解法（在题目目录下可免参）")
	fmt.Println("  mcp        以 MCP Server 模式运行（供 Cursor 调用）")
	fmt.Println("\n快捷方式:")
	fmt.Println("  leetcode-sync --version")
	fmt.Println("  leetcode-sync -v")
	fmt.Println("\n选项 (sync):")
	syncCmd.PrintDefaults()
}

func printVersion() {
	fmt.Printf("leetcode-sync %s\n", version)
	fmt.Printf("commit: %s\n", commit)
	fmt.Printf("built:  %s\n", buildDate)
}

func runList(problemsPath string) {
	if problemsPath == "problems.json" {
		problemsPath = findFileUpwards("problems.json")
	}
	problems, err := syncer.LoadProblems(problemsPath)
	if err != nil {
		log.Fatalf("加载题单失败: %v", err)
	}
	fmt.Printf("%-5s %-30s %-10s %s\n", "ID", "标题", "难度", "分类")
	fmt.Println(strings.Repeat("-", 60))
	for _, p := range problems {
		// 截断标题，避免过长
		title := p.Title
		// 如果有中文字符，长度计算会比较复杂，这里简单处理
		fmt.Printf("%-5s %-30s %-10s %s\n", p.ID, title, p.Difficulty, p.Category)
	}
}

func runPick(configPath, problemsPath, target, lang string) {
	if configPath == "config.json" {
		configPath = findFileUpwards("config.json")
	}
	if problemsPath == "problems.json" {
		problemsPath = findFileUpwards("problems.json")
	}
	lang = syncer.NormalizeLangSlug(lang)
	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	problems, err := syncer.LoadProblems(problemsPath)
	if err != nil {
		log.Fatalf("加载题单失败: %v", err)
	}

	var p *model.Problem
	for _, prob := range problems {
		if prob.ID == target || prob.Slug == target {
			p = &prob
			break
		}
	}
	if p == nil {
		log.Fatalf("找不到题目: %s", target)
	}

	if !filepath.IsAbs(cfg.OutputDir) {
		wd, _ := os.Getwd()
		cfg.OutputDir = filepath.Join(wd, cfg.OutputDir)
	}

	dir := filepath.Join(cfg.OutputDir, p.Category, syncer.DirName(*p))
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("创建目录失败: %v", err)
	}

	c := client.New(cfg)
	s := syncer.New(cfg, problems)

	fmt.Printf("初始化题目: %s (%s)\n", p.Title, p.Slug)
	if err := s.WriteProblemMd(dir, *p); err != nil {
		fmt.Printf("拉取题目描述失败: %v\n", err)
	} else {
		fmt.Println("已生成 problem.md")
	}

	detail, err := c.GetProblemDetail(p.Slug)
	if err != nil {
		log.Fatalf("获取题目详情失败: %v", err)
	}

	ext := syncer.LangToExt(lang)
	solutionPath := filepath.Join(dir, fmt.Sprintf("solution.%s", ext))
	if _, err := os.Stat(solutionPath); err == nil {
		fmt.Printf("文件 %s 已存在，跳过生成\n", solutionPath)
	} else {
		var codeSnippet string
		// langSlug matches
		for _, snip := range detail.CodeSnippets {
			if snip.LangSlug == lang {
				codeSnippet = snip.Code
				break
			}
		}
		if codeSnippet == "" {
			fmt.Printf("未找到语言 %s 的代码片段，生成空文件\n", lang)
		}

		if ext == "go" {
			codeSnippet = "package main\n\n" + codeSnippet
			codeSnippet = syncer.PostprocessCode(codeSnippet)
		}

		url := syncer.ProblemURL(cfg.Site, p.Slug)
		var header string
		if ext == "py" {
			header = fmt.Sprintf("# %s\n# %s\n\n", p.Title, url)
		} else {
			header = fmt.Sprintf("// %s\n// %s\n\n", p.Title, url)
		}
		if err := os.WriteFile(solutionPath, []byte(header+codeSnippet), 0644); err != nil {
			log.Fatalf("生成代码文件失败: %v", err)
		}
		fmt.Printf("已生成 %s\n", solutionPath)
	}
}

func runOpen(configPath, problemsPath, target string) {
	if configPath == "config.json" {
		configPath = findFileUpwards("config.json")
	}
	if problemsPath == "problems.json" {
		problemsPath = findFileUpwards("problems.json")
	}
	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	var slug string
	if target != "" {
		problems, err := syncer.LoadProblems(problemsPath)
		if err == nil {
			for _, p := range problems {
				if p.ID == target || p.Slug == target {
					slug = p.Slug
					break
				}
			}
		}
		if slug == "" {
			slug = target // 假设 target 就是 slug
		}
	} else {
		// 从当前目录推断
		wd, _ := os.Getwd()
		dirName := filepath.Base(wd)
		// dirName 格式是 "1-两数之和"
		parts := strings.SplitN(dirName, "-", 2)
		if len(parts) > 0 {
			id := parts[0]
			problems, err := syncer.LoadProblems(problemsPath)
			if err == nil {
				for _, p := range problems {
					if p.ID == id {
						slug = p.Slug
						break
					}
				}
			}
		}
	}

	if slug == "" {
		log.Fatal("无法推断题目，请提供 ID 或 Slug，或在题目目录下运行")
	}

	url := syncer.ProblemURL(cfg.Site, slug)
	fmt.Printf("在浏览器中打开: %s\n", url)

	// 根据操作系统调用不同命令
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}

	if err := exec.Command(cmd, args...).Start(); err != nil {
		log.Printf("打开浏览器失败: %v", err)
	}
}

func runPing(configPath string) {
	if configPath == "config.json" {
		configPath = findFileUpwards("config.json")
	}
	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v\n请复制 config.json.example 为 config.json 并填入 Cookie", err)
	}
	c := client.New(cfg)
	username, err := c.Ping()
	if err != nil {
		log.Fatalf("认证失败: %v", err)
	}
	fmt.Printf("认证成功！当前登录用户: %s\n", username)
}

func runSync(configPath, problemsPath string, limit int, lang string) {
	if configPath == "config.json" {
		configPath = findFileUpwards("config.json")
	}
	if problemsPath == "problems.json" {
		problemsPath = findFileUpwards("problems.json")
	}
	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v\n请复制 config.json.example 为 config.json 并填入 Cookie", err)
	}

	// 解析 output_dir 为绝对路径
	if !filepath.IsAbs(cfg.OutputDir) {
		wd, _ := os.Getwd()
		cfg.OutputDir = filepath.Join(wd, cfg.OutputDir)
	}

	problems, err := syncer.LoadProblems(problemsPath)
	if err != nil {
		log.Fatalf("加载题单失败: %v", err)
	}

	fmt.Printf("已加载 %d 道题目，开始同步到 %s\n", len(problems), cfg.OutputDir)
	s := syncer.New(cfg, problems)
	if err := s.Sync(limit, lang); err != nil {
		log.Fatalf("同步失败: %v", err)
	}
	fmt.Println("同步完成")
}

func loadConfig(path string) (*model.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg model.Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func runFetchDesc(configPath, problemsPath, outputDir string) {
	if configPath == "config.json" {
		configPath = findFileUpwards("config.json")
	}
	if problemsPath == "problems.json" {
		problemsPath = findFileUpwards("problems.json")
	}
	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	problems, err := syncer.LoadProblems(problemsPath)
	if err != nil {
		log.Fatalf("加载题单失败: %v", err)
	}
	if !filepath.IsAbs(outputDir) {
		wd, _ := os.Getwd()
		outputDir = filepath.Join(wd, outputDir)
	}
	fmt.Printf("开始为 %d 道题目补全描述，输出到 %s\n", len(problems), outputDir)
	c := client.New(cfg)
	if err := syncer.FetchDescAll(c, outputDir, problems); err != nil {
		log.Fatalf("失败: %v", err)
	}
	fmt.Println("描述补全完成")
}

func findFileUpwards(name string) string {
	dir, err := os.Getwd()
	if err != nil {
		return name
	}
	for {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return name
}

func runSubmit(configPath, slug, filePath, lang string) {
	if configPath == "config.json" {
		configPath = findFileUpwards("config.json")
	}
	if slug == "" || filePath == "" {
		// 尝试从当前目录推断
		wd, err := os.Getwd()
		if err == nil {
			if filePath == "" {
				// 查找当前目录下的代码文件，优先找 solution.go 等
				files, _ := os.ReadDir(wd)
				for _, f := range files {
					if !f.IsDir() && strings.HasPrefix(f.Name(), "solution.") {
						filePath = filepath.Join(wd, f.Name())
						break
					}
				}
				if filePath == "" {
					for _, f := range files {
						if !f.IsDir() && (strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), ".py") || strings.HasSuffix(f.Name(), ".java") || strings.HasSuffix(f.Name(), ".cpp")) {
							filePath = filepath.Join(wd, f.Name())
							break
						}
					}
				}
			}
			if slug == "" {
				dirName := filepath.Base(wd)
				parts := strings.SplitN(dirName, "-", 2)
				if len(parts) > 0 {
					id := parts[0]
					problemsPath := findFileUpwards("problems.json")
					problems, err := syncer.LoadProblems(problemsPath)
					if err == nil {
						for _, p := range problems {
							if p.ID == id {
								slug = p.Slug
								break
							}
						}
					}
				}
			}
		}
	}

	if slug == "" || filePath == "" {
		log.Fatal("请提供 --slug 和 --file 参数，或在包含 solution.go 的题目目录下运行\n示例: ./leetcode-sync submit --slug two-sum --file ./leetcode-practice/HashTable/1-两数之和/solution.go")
	}

	if lang == "" {
		ext := strings.TrimPrefix(filepath.Ext(filePath), ".")
		switch ext {
		case "go":
			lang = "golang"
		case "py":
			lang = "python3"
		case "java":
			lang = "java"
		case "cpp":
			lang = "cpp"
		case "c":
			lang = "c"
		case "js":
			lang = "javascript"
		case "ts":
			lang = "typescript"
		case "rs":
			lang = "rust"
		default:
			lang = "golang"
		}
	}
	lang = syncer.NormalizeLangSlug(lang)
	code, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("读取文件失败: %v", err)
	}
	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 提交的代码需要还原 package solution → package main（力扣要求）
	submitCode := strings.ReplaceAll(string(code), "package solution\n", "package main\n")
	// 去掉注入的类型定义注释行和类型定义块（力扣自己有）
	submitCode = stripInjectedTypes(submitCode)

	c := client.New(cfg)
	fmt.Printf("提交 %s (%s)...\n", slug, lang)
	subID, err := c.Submit(slug, lang, submitCode)
	if err != nil {
		log.Fatalf("提交失败: %v", err)
	}
	fmt.Printf("提交成功，submissionID=%s，等待判题结果...\n", subID)

	result, err := c.CheckSubmission(subID)
	if err != nil {
		log.Fatalf("获取结果失败: %v", err)
	}

	fmt.Printf("\n========== 判题结果 ==========\n")
	fmt.Printf("状态   : %s\n", result.StatusDisplay)
	fmt.Printf("通过   : %d / %d\n", result.TotalCorrect, result.TotalTestcases)
	if result.Runtime != "" {
		fmt.Printf("耗时   : %s\n", result.Runtime)
	}
	if result.Memory != "" {
		fmt.Printf("内存   : %s\n", result.Memory)
	}
	if result.CompileError != "" {
		fmt.Printf("编译错误:\n%s\n", result.CompileError)
	}
	if result.RuntimeError != "" {
		fmt.Printf("运行错误:\n%s\n", result.RuntimeError)
	}
}

// stripInjectedTypes 去除我们注入的类型定义，只保留核心解法代码
func stripInjectedTypes(code string) string {
	injectedPrefixes := []string{
		"// ListNode 单向链表节点",
		"// TreeNode 二叉树节点",
		"// Node N 叉树节点",
	}
	lines := strings.Split(code, "\n")
	result := make([]string, 0, len(lines))
	skip := 0
	for i := 0; i < len(lines); i++ {
		if skip > 0 {
			skip--
			continue
		}
		trimmed := strings.TrimSpace(lines[i])
		isInjected := false
		for _, prefix := range injectedPrefixes {
			if trimmed == prefix {
				isInjected = true
				// 跳过注释行 + type struct { ... } 块（最多 6 行）
				skip = 6
				break
			}
		}
		if !isInjected {
			result = append(result, lines[i])
		}
	}
	return strings.Join(result, "\n")
}

func runMCP() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.json"
	}
	problemsPath := os.Getenv("PROBLEMS_PATH")
	if problemsPath == "" {
		problemsPath = "problems.json"
	}

	s := server.NewMCPServer(
		"LeetCode Sync",
		mcpServerVersion(),
		server.WithLogging(),
	)

	tool := mcp.NewTool("leetcode_sync",
		mcp.WithDescription("根据题单拉取 LeetCode/力扣 上的提交记录和代码，同步到本地 leetcode-practice 目录。需要先配置 config.json 中的 Cookie。"),
		mcp.WithNumber("limit", mcp.Description("每题最多拉取几份提交，默认 5")),
		mcp.WithString("lang", mcp.Description("只拉取指定语言，如 go、python，空表示全部")),
	)
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limit := int(req.GetFloat("limit", 5))
		lang := req.GetString("lang", "")
		cfg, err := loadConfig(configPath)
		if err != nil {
			return mcp.NewToolResultText("配置加载失败: " + err.Error()), nil
		}
		wd, _ := os.Getwd()
		if !filepath.IsAbs(cfg.OutputDir) {
			cfg.OutputDir = filepath.Join(wd, cfg.OutputDir)
		}
		problems, err := syncer.LoadProblems(problemsPath)
		if err != nil {
			return mcp.NewToolResultText("题单加载失败: " + err.Error()), nil
		}
		syn := syncer.New(cfg, problems)
		if err := syn.Sync(limit, lang); err != nil {
			return mcp.NewToolResultText("同步失败: " + err.Error()), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("同步完成，共 %d 道题目", len(problems))), nil
	})

	log.Println("Starting LeetCode Sync MCP server on stdio...")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func mcpServerVersion() string {
	v := strings.TrimPrefix(version, "v")
	if v == "" || v == "dev" {
		return "0.0.0-dev"
	}
	return v
}
