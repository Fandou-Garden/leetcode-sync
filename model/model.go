package model

// Config 配置文件结构
type Config struct {
	Site      string       `json:"site"`
	Cookies   CookieConfig `json:"cookies"`
	OutputDir string       `json:"output_dir"`
	DelayMs   int          `json:"delay_ms"`
}

type CookieConfig struct {
	LeetcodeSession string `json:"LEETCODE_SESSION"`
	CsrfToken       string `json:"csrftoken"`
	CfClearance     string `json:"cf_clearance"`
}

// Problem 题单中的题目
type Problem struct {
	Index      int    `json:"index"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	Difficulty string `json:"difficulty"`
	Category   string `json:"category"`
}

// Submission 提交记录
type Submission struct {
	ID            string `json:"id"`
	StatusDisplay string `json:"statusDisplay"`
	Lang          string `json:"lang"`
	Runtime       string `json:"runtime"`
	Memory        string `json:"memory"`
	Timestamp     string `json:"timestamp"`
	Code          string `json:"code,omitempty"`
	LangVerbose   string `json:"langVerbose,omitempty"`
}
