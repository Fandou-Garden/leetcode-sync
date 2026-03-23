package syncer

import (
	"regexp"
	"strings"
)

// htmlToMarkdown 将力扣返回的 HTML 题目描述转为可读的 Markdown
func htmlToMarkdown(html string) string {
	s := html

	// 代码块（pre > code）先处理，避免内容被后续规则破坏
	s = reReplace(s, `(?s)<pre>\s*<code[^>]*>(.*?)</code>\s*</pre>`, func(m string) string {
		inner := extractGroup(m, `(?s)<pre>\s*<code[^>]*>(.*?)</code>\s*</pre>`, 1)
		inner = unescapeHTML(inner)
		return "\n```\n" + strings.TrimSpace(inner) + "\n```\n"
	})
	s = reReplace(s, `(?s)<pre>(.*?)</pre>`, func(m string) string {
		inner := extractGroup(m, `(?s)<pre>(.*?)</pre>`, 1)
		inner = unescapeHTML(inner)
		return "\n```\n" + strings.TrimSpace(inner) + "\n```\n"
	})

	// 行内代码
	s = reReplace(s, `<code>(.*?)</code>`, func(m string) string {
		inner := extractGroup(m, `<code>(.*?)</code>`, 1)
		return "`" + inner + "`"
	})

	// 加粗
	s = reReplace(s, `<strong>(.*?)</strong>`, func(m string) string {
		return "**" + extractGroup(m, `<strong>(.*?)</strong>`, 1) + "**"
	})
	s = reReplace(s, `<b>(.*?)</b>`, func(m string) string {
		return "**" + extractGroup(m, `<b>(.*?)</b>`, 1) + "**"
	})

	// 斜体
	s = reReplace(s, `<em>(.*?)</em>`, func(m string) string {
		return "*" + extractGroup(m, `<em>(.*?)</em>`, 1) + "*"
	})

	// 列表
	s = reReplace(s, `<li>(.*?)</li>`, func(m string) string {
		return "- " + strings.TrimSpace(extractGroup(m, `<li>(.*?)</li>`, 1))
	})

	// 段落 / 换行
	s = regexp.MustCompile(`<p>`).ReplaceAllString(s, "\n")
	s = regexp.MustCompile(`</p>`).ReplaceAllString(s, "\n")
	s = regexp.MustCompile(`<br\s*/?>`).ReplaceAllString(s, "\n")

	// 标题
	for i := 3; i >= 1; i-- {
		prefix := strings.Repeat("#", i+1) + " "
		open := regexp.MustCompile(`<h` + string(rune('0'+i)) + `[^>]*>`)
		close := regexp.MustCompile(`</h` + string(rune('0'+i)) + `>`)
		s = open.ReplaceAllString(s, "\n"+prefix)
		s = close.ReplaceAllString(s, "\n")
	}

	// 去掉 ul/ol 标签（已处理 li）
	s = regexp.MustCompile(`</?[uо]l[^>]*>`).ReplaceAllString(s, "\n")

	// 去掉其他所有 HTML 标签
	s = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(s, "")

	// HTML 实体
	s = unescapeHTML(s)

	// 整理多余空行
	s = regexp.MustCompile(`\n{3,}`).ReplaceAllString(s, "\n\n")

	return strings.TrimSpace(s)
}

func reReplace(s, pattern string, fn func(string) string) string {
	re := regexp.MustCompile(pattern)
	return re.ReplaceAllStringFunc(s, fn)
}

func extractGroup(s, pattern string, group int) string {
	re := regexp.MustCompile(pattern)
	m := re.FindStringSubmatch(s)
	if len(m) > group {
		return m[group]
	}
	return s
}

func unescapeHTML(s string) string {
	replacer := strings.NewReplacer(
		"&lt;", "<",
		"&gt;", ">",
		"&amp;", "&",
		"&quot;", `"`,
		"&#39;", "'",
		"&nbsp;", " ",
		"&le;", "≤",
		"&ge;", "≥",
		"&ne;", "≠",
		"&times;", "×",
		"&divide;", "÷",
		"&infin;", "∞",
	)
	return replacer.Replace(s)
}
