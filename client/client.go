package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"leetcode-sync/model"
	"net/http"
	"strconv"
	"time"
)

const (
	LCComURL = "https://leetcode.com"
	LCCnURL  = "https://leetcode.cn"
)

type Client struct {
	baseURL string
	cookies *model.CookieConfig
	client  *http.Client
	delay   time.Duration
}

func New(cfg *model.Config) *Client {
	base := LCComURL
	if cfg.Site == "leetcode.cn" {
		base = LCCnURL
	}
	delay := 500 * time.Millisecond
	if cfg.DelayMs > 0 {
		delay = time.Duration(cfg.DelayMs) * time.Millisecond
	}
	return &Client{
		baseURL: base,
		cookies: &cfg.Cookies,
		client:  &http.Client{Timeout: 30 * time.Second},
		delay:   delay,
	}
}

func (c *Client) GraphqlExport(query string, variables map[string]any, result any) error {
	reqBody := map[string]any{
		"query":     query,
		"variables": variables,
	}
	data, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", c.baseURL+"/graphql/", bytes.NewReader(data))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", c.baseURL+"/")
	req.Header.Set("Origin", c.baseURL)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36")
	if c.cookies.CsrfToken != "" {
		req.Header.Set("x-csrftoken", c.cookies.CsrfToken)
	}
	// 拼装所有必要的 Cookie（包括 cf_clearance 用于绕过 Cloudflare 验证）
	cookieVal := ""
	if c.cookies.LeetcodeSession != "" {
		cookieVal += "LEETCODE_SESSION=" + c.cookies.LeetcodeSession
	}
	if c.cookies.CsrfToken != "" {
		if cookieVal != "" {
			cookieVal += "; "
		}
		cookieVal += "csrftoken=" + c.cookies.CsrfToken
	}
	if c.cookies.CfClearance != "" {
		if cookieVal != "" {
			cookieVal += "; "
		}
		cookieVal += "cf_clearance=" + c.cookies.CfClearance
	}
	if cookieVal != "" {
		req.Header.Set("Cookie", cookieVal)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var wrap struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &wrap); err != nil {
		return fmt.Errorf("parse response: %w (body: %s)", err, string(body))
	}
	if len(wrap.Errors) > 0 {
		return fmt.Errorf("graphql error: %s", wrap.Errors[0].Message)
	}

	if result != nil && len(wrap.Data) > 0 {
		return json.Unmarshal(wrap.Data, result)
	}
	return nil
}

func (c *Client) Sleep() {
	time.Sleep(c.delay)
}

// CodeSnippet 代码片段
type CodeSnippet struct {
	Lang     string
	LangSlug string
	Code     string
}

// ProblemDetail 题目详情
type ProblemDetail struct {
	QuestionID      string
	Title           string
	TranslatedTitle string
	Difficulty      string
	TopicTags       []string
	Content         string // HTML 格式的题目描述（中文）
	CodeSnippets    []CodeSnippet
}

// GetProblemDetail 获取题目描述
func (c *Client) GetProblemDetail(titleSlug string) (*ProblemDetail, error) {
	query := `
query questionData($titleSlug: String!) {
  question(titleSlug: $titleSlug) {
    questionId
    title
    translatedTitle
    difficulty
    topicTags { name translatedName }
    translatedContent
    codeSnippets {
      lang
      langSlug
      code
    }
  }
}`
	var resp struct {
		Question *struct {
			QuestionId      string `json:"questionId"`
			Title           string `json:"title"`
			TranslatedTitle string `json:"translatedTitle"`
			Difficulty      string `json:"difficulty"`
			TopicTags       []struct {
				Name           string `json:"name"`
				TranslatedName string `json:"translatedName"`
			} `json:"topicTags"`
			TranslatedContent string `json:"translatedContent"`
			CodeSnippets      []struct {
				Lang     string `json:"lang"`
				LangSlug string `json:"langSlug"`
				Code     string `json:"code"`
			} `json:"codeSnippets"`
		} `json:"question"`
	}
	if err := c.GraphqlExport(query, map[string]any{"titleSlug": titleSlug}, &resp); err != nil {
		return nil, err
	}
	if resp.Question == nil {
		return nil, fmt.Errorf("题目不存在: %s", titleSlug)
	}
	q := resp.Question
	tags := make([]string, 0, len(q.TopicTags))
	for _, t := range q.TopicTags {
		name := t.TranslatedName
		if name == "" {
			name = t.Name
		}
		tags = append(tags, name)
	}
	snippets := make([]CodeSnippet, 0, len(q.CodeSnippets))
	for _, s := range q.CodeSnippets {
		snippets = append(snippets, CodeSnippet{
			Lang:     s.Lang,
			LangSlug: s.LangSlug,
			Code:     s.Code,
		})
	}
	return &ProblemDetail{
		QuestionID:      q.QuestionId,
		Title:           q.Title,
		TranslatedTitle: q.TranslatedTitle,
		Difficulty:      q.Difficulty,
		TopicTags:       tags,
		Content:         q.TranslatedContent,
		CodeSnippets:    snippets,
	}, nil
}

// SubmissionListResponse 提交列表响应
type SubmissionListResponse struct {
	SubmissionList struct {
		Submissions []struct {
			ID            string `json:"id"`
			StatusDisplay string `json:"statusDisplay"`
			Lang          string `json:"lang"`
			Runtime       string `json:"runtime"`
			Memory        string `json:"memory"`
			Timestamp     string `json:"timestamp"`
		} `json:"submissions"`
		HasNext bool `json:"hasNext"`
	} `json:"submissionList"`
}

// Ping 验证 Cookie 是否有效，返回用户名
func (c *Client) Ping() (string, error) {
	query := `
query globalData {
  userStatus {
    isSignedIn
    username
  }
}`
	var resp struct {
		UserStatus struct {
			IsSignedIn bool   `json:"isSignedIn"`
			Username   string `json:"username"`
		} `json:"userStatus"`
	}
	if err := c.GraphqlExport(query, nil, &resp); err != nil {
		return "", err
	}
	if !resp.UserStatus.IsSignedIn {
		return "", fmt.Errorf("未登录，请检查 Cookie 是否正确或已过期")
	}
	return resp.UserStatus.Username, nil
}

// GetSubmissions 获取某题的提交列表
func (c *Client) GetSubmissions(questionSlug string, limit int) ([]model.Submission, error) {
	query := `
query submissionList($offset: Int!, $limit: Int!, $questionSlug: String!) {
  submissionList(offset: $offset, limit: $limit, questionSlug: $questionSlug) {
    hasNext
    submissions {
      id
      statusDisplay
      lang
      runtime
      memory
      timestamp
    }
  }
}`
	if limit <= 0 {
		limit = 20
	}
	var resp SubmissionListResponse
	err := c.GraphqlExport(query, map[string]any{
		"offset":       0,
		"limit":        limit,
		"questionSlug": questionSlug,
	}, &resp)
	if err != nil {
		return nil, err
	}
	out := make([]model.Submission, 0, len(resp.SubmissionList.Submissions))
	for _, s := range resp.SubmissionList.Submissions {
		out = append(out, model.Submission{
			ID:            s.ID,
			StatusDisplay: s.StatusDisplay,
			Lang:          s.Lang,
			Runtime:       s.Runtime,
			Memory:        s.Memory,
			Timestamp:     s.Timestamp,
		})
	}
	return out, nil
}

// GetSubmissionDetail 获取提交代码详情，逐一尝试多种查询变体
func (c *Client) GetSubmissionDetail(submissionID string) (code string, langVerbose string, err error) {
	idInt, _ := strconv.Atoi(submissionID)

	// leetcode.cn: lang 字段是 String! 直接返回语言名，不是对象
	type detailCN struct {
		Code string `json:"code"`
		Lang string `json:"lang"` // e.g. "golang", "java"
	}
	// leetcode.com: lang 是对象
	type detailCOM struct {
		Code string `json:"code"`
		Lang *struct {
			VerboseName string `json:"verboseName"`
		} `json:"lang"`
	}

	type variant struct {
		query string
		vars  map[string]any
		key   string
		isCN  bool
	}

	variants := []variant{
		// leetcode.cn: submissionDetail(submissionId: ID!), lang 为 String
		{
			query: `query($submissionId: ID!) { submissionDetail(submissionId: $submissionId) { code lang } }`,
			vars:  map[string]any{"submissionId": submissionID},
			key:   "submissionDetail",
			isCN:  true,
		},
		// leetcode.com: submissionDetails(submissionId: Int!), lang 为对象
		{
			query: `query($submissionId: Int!) { submissionDetails(submissionId: $submissionId) { code lang { verboseName } } }`,
			vars:  map[string]any{"submissionId": idInt},
			key:   "submissionDetails",
			isCN:  false,
		},
	}

	for _, v := range variants {
		var raw map[string]json.RawMessage
		if e := c.GraphqlExport(v.query, v.vars, &raw); e != nil {
			continue
		}
		data, ok := raw[v.key]
		if !ok || string(data) == "null" {
			continue
		}
		if v.isCN {
			var detail detailCN
			if e := json.Unmarshal(data, &detail); e != nil || detail.Code == "" {
				continue
			}
			return detail.Code, detail.Lang, nil
		}
		var detail detailCOM
		if e := json.Unmarshal(data, &detail); e != nil || detail.Code == "" {
			continue
		}
		if detail.Lang != nil {
			langVerbose = detail.Lang.VerboseName
		}
		return detail.Code, langVerbose, nil
	}

	return "", "", fmt.Errorf("拉取提交代码失败，submissionID=%s（两种查询均不支持，请检查 Cookie 或网络）", submissionID)
}

func mapKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// SubmitResult 提交结果
type SubmitResult struct {
	SubmissionID   string
	State          string // PENDING / SUCCESS / FAILED
	StatusDisplay  string // Accepted / Wrong Answer / ...
	Runtime        string
	Memory         string
	TotalCorrect   int
	TotalTestcases int
	RuntimeError   string
	CompileError   string
}

// Submit 提交代码，返回 submissionId
func (c *Client) Submit(questionSlug string, lang string, code string) (string, error) {
	// 1. 获取题目的 QuestionID
	detail, err := c.GetProblemDetail(questionSlug)
	if err != nil {
		return "", fmt.Errorf("获取题目信息失败: %v", err)
	}

	// 2. 构造 REST 请求
	url := fmt.Sprintf("%s/problems/%s/submit/", c.baseURL, questionSlug)
	body := map[string]any{
		"question_id": detail.QuestionID,
		"lang":        lang,
		"typed_code":  code,
	}
	b, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(b))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", fmt.Sprintf("%s/problems/%s/", c.baseURL, questionSlug))
	req.Header.Set("Origin", c.baseURL)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36")

	if c.cookies.CsrfToken != "" {
		req.Header.Set("x-csrftoken", c.cookies.CsrfToken)
	}
	cookieVal := ""
	if c.cookies.LeetcodeSession != "" {
		cookieVal += "LEETCODE_SESSION=" + c.cookies.LeetcodeSession
	}
	if c.cookies.CsrfToken != "" {
		if cookieVal != "" {
			cookieVal += "; "
		}
		cookieVal += "csrftoken=" + c.cookies.CsrfToken
	}
	if cookieVal != "" {
		req.Header.Set("Cookie", cookieVal)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		SubmissionID int    `json:"submission_id"`
		Error        string `json:"error"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("解析提交结果失败: %v (body: %s)", err, string(respBody))
	}

	if result.Error != "" {
		return "", fmt.Errorf("提交失败: %s", result.Error)
	}

	if result.SubmissionID == 0 {
		return "", fmt.Errorf("提交失败，未返回 submission_id: %s", string(respBody))
	}

	return fmt.Sprintf("%d", result.SubmissionID), nil
}

// CheckSubmission 轮询提交结果（最多 30 秒）
func (c *Client) CheckSubmission(submissionID string) (*SubmitResult, error) {
	url := fmt.Sprintf("%s/submissions/detail/%s/check/", c.baseURL, submissionID)

	for i := 0; i < 20; i++ {
		time.Sleep(1500 * time.Millisecond)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36")
		req.Header.Set("Referer", fmt.Sprintf("%s/submissions/detail/%s/", c.baseURL, submissionID))
		req.Header.Set("Origin", c.baseURL)

		if c.cookies.CsrfToken != "" {
			req.Header.Set("x-csrftoken", c.cookies.CsrfToken)
		}
		cookieVal := ""
		if c.cookies.LeetcodeSession != "" {
			cookieVal += "LEETCODE_SESSION=" + c.cookies.LeetcodeSession
		}
		if c.cookies.CsrfToken != "" {
			if cookieVal != "" {
				cookieVal += "; "
			}
			cookieVal += "csrftoken=" + c.cookies.CsrfToken
		}
		if cookieVal != "" {
			req.Header.Set("Cookie", cookieVal)
		}

		resp, err := c.client.Do(req)
		if err != nil {
			return nil, err
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		var r struct {
			State          string `json:"state"`
			StatusMsg      string `json:"status_msg"`
			StatusRuntime  string `json:"status_runtime"`
			StatusMemory   string `json:"status_memory"`
			TotalCorrect   int    `json:"total_correct"`
			TotalTestcases int    `json:"total_testcases"`
			CompileError   string `json:"compile_error"`
			RuntimeError   string `json:"runtime_error"`
		}
		if err := json.Unmarshal(respBody, &r); err != nil {
			continue
		}

		if r.State == "PENDING" || r.State == "STARTED" || r.State == "" {
			continue
		}

		return &SubmitResult{
			SubmissionID:   submissionID,
			State:          r.State,
			StatusDisplay:  r.StatusMsg,
			Runtime:        r.StatusRuntime,
			Memory:         r.StatusMemory,
			TotalCorrect:   r.TotalCorrect,
			TotalTestcases: r.TotalTestcases,
			RuntimeError:   r.RuntimeError,
			CompileError:   r.CompileError,
		}, nil
	}
	return nil, fmt.Errorf("提交结果超时，请去力扣网页查看 submissionID=%s", submissionID)
}
