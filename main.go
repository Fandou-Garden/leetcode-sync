package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"leetcode-sync/client"
	"leetcode-sync/model"
	"leetcode-sync/syncer"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	syncCmd := flag.NewFlagSet("sync", flag.ExitOnError)
	limit := syncCmd.Int("limit", 5, "每题最多拉取几份提交")
	lang := syncCmd.String("lang", "", "只拉取指定语言的提交，如 go、python，空表示全部")
	configPath := syncCmd.String("config", "config.json", "配置文件路径")
	problemsPath := syncCmd.String("problems", "problems.json", "题单文件路径")

	if len(os.Args) < 2 {
		fmt.Println("用法: leetcode-sync <命令> [选项]")
		fmt.Println("  ping       验证 Cookie 是否有效")
		fmt.Println("  sync       执行题单同步")
		fmt.Println("  fix        修复已拉取文件的编译问题（注入类型定义）")
		fmt.Println("  fix-header 为已拉取的 solution.go 补充题目链接")
		fmt.Println("  fetch-desc 为已拉取的题目补全题目描述 problem.md")
		fmt.Println("  submit     提交指定题目的解法")
		fmt.Println("  mcp        以 MCP Server 模式运行（供 Cursor 调用）")
		fmt.Println("\n选项 (sync):")
		syncCmd.PrintDefaults()
		os.Exit(0)
	}

	switch os.Args[1] {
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
		submitLang := submitCmd.String("lang", "golang", "提交语言")
		_ = submitCmd.Parse(os.Args[2:])
		runSubmit(*submitConfig, *submitSlug, *submitFile, *submitLang)
	case "mcp":
		runMCP()
	default:
		fmt.Printf("未知命令 %q，可用命令: ping, sync, fix, fix-header, fetch-desc, submit, mcp\n", os.Args[1])
		os.Exit(1)
	}
}

func runPing(configPath string) {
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

func runSubmit(configPath, slug, filePath, lang string) {
	if slug == "" || filePath == "" {
		log.Fatal("请提供 --slug 和 --file 参数\n示例: ./leetcode-sync submit --slug two-sum --file ./leetcode-practice/HashTable/1-两数之和/solution.go")
	}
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
		"1.0.0",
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
