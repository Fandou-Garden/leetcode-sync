package syncer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"leetcode-sync/client"
	"leetcode-sync/model"
)

type Syncer struct {
	client    *client.Client
	outputDir string
	site      string
	problems  []model.Problem
}

func New(cfg *model.Config, problems []model.Problem) *Syncer {
	return &Syncer{
		client:    client.New(cfg),
		outputDir: cfg.OutputDir,
		site:      cfg.Site,
		problems:  problems,
	}
}

// DirName 生成目录名，与 leetcode-practice 现有格式一致
func DirName(p model.Problem) string {
	title := p.Title
	// 处理特殊字符
	title = strings.ReplaceAll(title, " ", "_")
	title = strings.ReplaceAll(title, "(", "_")
	title = strings.ReplaceAll(title, ")", "")
	title = strings.ReplaceAll(title, " ", "_")
	return fmt.Sprintf("%s-%s", p.ID, title)
}

func (s *Syncer) Sync(limitPerProblem int, langFilter string) error {
	if limitPerProblem <= 0 {
		limitPerProblem = 5
	}
	for i, p := range s.problems {
		fmt.Printf("[%d/%d] 同步: %s (%s)\n", i+1, len(s.problems), p.Title, p.Slug)
		if err := s.syncProblem(p, limitPerProblem, langFilter); err != nil {
			fmt.Printf("  跳过 (错误: %v)\n", err)
		}
		s.client.Sleep()
	}
	return nil
}

func (s *Syncer) syncProblem(p model.Problem, limit int, langFilter string) error {
	subs, err := s.client.GetSubmissions(p.Slug, limit)
	if err != nil {
		return err
	}
	if len(subs) == 0 {
		fmt.Printf("  无提交记录\n")
		return nil
	}

	// 找最新一份 AC 提交；没有 AC 则找最新的任意提交
	// 打印实际返回的语言，方便排查
	langs := make([]string, 0, len(subs))
	for _, sub := range subs {
		langs = append(langs, sub.Lang)
	}
	fmt.Printf("  实际提交语言: %v\n", langs)

	var target *model.Submission
	for i := range subs {
		sub := &subs[i]
		if langFilter != "" && !matchLang(sub.Lang, langFilter) {
			continue
		}
		if sub.StatusDisplay == "Accepted" || sub.StatusDisplay == "通过" {
			target = sub
			break
		}
		if target == nil {
			target = sub
		}
	}
	if target == nil {
		fmt.Printf("  无符合语言条件(%s)的提交记录\n", langFilter)
		return nil
	}

	code, _, err := s.client.GetSubmissionDetail(target.ID)
	s.client.Sleep()
	if err != nil || code == "" {
		return fmt.Errorf("拉取提交代码失败: %v", err)
	}

	dir := filepath.Join(s.outputDir, p.Category, DirName(p))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	ext := LangToExt(target.Lang)
	solutionPath := filepath.Join(dir, fmt.Sprintf("solution.%s", ext))
	if err := s.writeSolution(solutionPath, code, p, *target); err != nil {
		return err
	}

	// 拉取题目描述
	s.client.Sleep()
	if err := s.WriteProblemMd(dir, p); err != nil {
		fmt.Printf("  题目描述拉取失败: %v\n", err)
	}

	fmt.Printf("  完成: %s [%s] %s %s\n", target.StatusDisplay, target.Lang, target.Runtime, target.Memory)
	return nil
}

func (s *Syncer) WriteProblemMd(dir string, p model.Problem) error {
	mdPath := filepath.Join(dir, "problem.md")
	detail, err := s.client.GetProblemDetail(p.Slug)
	if err != nil {
		return err
	}

	diffMap := map[string]string{"Easy": "简单", "Medium": "中等", "Hard": "困难"}
	diffCN := detail.Difficulty
	if v, ok := diffMap[detail.Difficulty]; ok {
		diffCN = v
	}

	var sb strings.Builder
	title := detail.TranslatedTitle
	if title == "" {
		title = detail.Title
	}
	sb.WriteString(fmt.Sprintf("# %s. %s\n\n", detail.QuestionID, title))
	sb.WriteString(fmt.Sprintf("**难度**：%s\n\n", diffCN))
	if len(detail.TopicTags) > 0 {
		sb.WriteString(fmt.Sprintf("**标签**：%s\n\n", strings.Join(detail.TopicTags, "、")))
	}
	sb.WriteString("---\n\n")
	if detail.Content != "" {
		sb.WriteString(htmlToMarkdown(detail.Content))
		sb.WriteString("\n")
	} else {
		sb.WriteString("（暂无中文描述）\n")
	}

	return os.WriteFile(mdPath, []byte(sb.String()), 0644)
}

// FetchDesc 对 outputDir 下已有 solution.go 的目录补全 problem.md
func FetchDesc(cfg interface{ GetClient() *client.Client }, outputDir string, problems []model.Problem) error {
	return nil // 下方 FetchDescWithClient 是实际实现
}

// FetchDescAll 根据题单批量补全题目描述
func FetchDescAll(c *client.Client, outputDir string, problems []model.Problem) error {
	for i, p := range problems {
		dir := filepath.Join(outputDir, p.Category, DirName(p))
		mdPath := filepath.Join(dir, "problem.md")

		// 目录不存在或已有描述则跳过
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		if _, err := os.Stat(mdPath); err == nil {
			fmt.Printf("[%d/%d] 跳过（已存在）: %s\n", i+1, len(problems), p.Title)
			continue
		}

		fmt.Printf("[%d/%d] 拉取描述: %s\n", i+1, len(problems), p.Title)
		s := &Syncer{client: c, outputDir: outputDir}
		if err := s.WriteProblemMd(dir, p); err != nil {
			fmt.Printf("  失败: %v\n", err)
		} else {
			fmt.Printf("  完成\n")
		}
		c.Sleep()
	}
	return nil
}

// matchLang 宽松匹配语言，go/golang 视为同一语言，大小写不敏感
func matchLang(actual, filter string) bool {
	normalize := func(s string) string {
		s = strings.ToLower(s)
		if s == "golang" {
			return "go"
		}
		return s
	}
	return normalize(actual) == normalize(filter)
}

func LangToExt(lang string) string {
	m := map[string]string{
		"go":         "go",
		"golang":     "go",
		"python":     "py",
		"python3":    "py",
		"java":       "java",
		"cpp":        "cpp",
		"c++":        "cpp",
		"c":          "c",
		"javascript": "js",
		"typescript": "ts",
		"rust":       "rs",
	}
	if ext, ok := m[strings.ToLower(lang)]; ok {
		return ext
	}
	return "txt"
}

// NormalizeLangSlug 将用户输入的简写转换为 LeetCode 的 langSlug
func NormalizeLangSlug(lang string) string {
	lang = strings.ToLower(lang)
	switch lang {
	case "py", "python":
		return "python3"
	case "go":
		return "golang"
	case "js":
		return "javascript"
	case "ts":
		return "typescript"
	case "rs":
		return "rust"
	case "c++":
		return "cpp"
	default:
		return lang
	}
}

func ProblemURL(site, slug string) string {
	if site == "" {
		site = "leetcode.cn"
	}
	return fmt.Sprintf("https://%s/problems/%s/", site, slug)
}

func (s *Syncer) writeSolution(path string, code string, p model.Problem, sub model.Submission) error {
	url := ProblemURL(s.site, p.Slug)
	header := fmt.Sprintf("// %s | %s | %s %s\n// %s\n\n", p.Title, sub.StatusDisplay, sub.Runtime, sub.Memory, url)
	if strings.HasSuffix(path, ".go") {
		if !strings.Contains(code, "package ") {
			code = "package main\n\n" + code
		}
		code = PostprocessCode(code)
	}
	return os.WriteFile(path, []byte(header+code), 0644)
}

// FixHeaders 为已有 solution.go 的第一行注释补充题目链接
func FixHeaders(outputDir, site string, problems []model.Problem) error {
	// 建立 DirName → Problem 的映射
	byDir := make(map[string]model.Problem, len(problems))
	for _, p := range problems {
		byDir[DirName(p)] = p
	}

	return filepath.WalkDir(outputDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		// 从路径中找到题目目录名，如 "206-反转链表"
		problemDir := filepath.Base(filepath.Dir(path))
		p, ok := byDir[problemDir]
		if !ok {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(data)
		url := ProblemURL(site, p.Slug)

		// 已有链接则跳过
		if strings.Contains(content, url) {
			return nil
		}

		// 在第一行注释末尾追加链接行（第一行是 // 题目 | 状态 | 耗时 内存）
		lines := strings.SplitN(content, "\n", 3)
		if len(lines) < 2 {
			return nil
		}
		// lines[0] 是原来的 header 行
		newContent := lines[0] + "\n// " + url + "\n" + strings.Join(lines[1:], "\n")
		fmt.Printf("  补充链接: %s\n", problemDir)
		return os.WriteFile(path, []byte(newContent), 0644)
	})
}

// FixExisting 对 outputDir 下已存在的所有 .go 文件补注类型定义（批量修复）
func FixExisting(outputDir string) error {
	return filepath.WalkDir(outputDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fixed := PostprocessCode(string(data))
		if fixed == string(data) {
			return nil // 无需修改
		}
		fmt.Printf("  修复: %s\n", path)
		return os.WriteFile(path, []byte(fixed), 0644)
	})
}

// LoadProblems 从 problems.json 加载题单
func LoadProblems(path string) ([]model.Problem, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var problems []model.Problem
	if err := json.Unmarshal(data, &problems); err != nil {
		return nil, err
	}
	return problems, nil
}
