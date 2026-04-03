package syncer

import (
	"regexp"
	"strings"
)

var (
	rePreCode   = regexp.MustCompile(`(?s)<pre>\s*<code[^>]*>(.*?)</code>\s*</pre>`)
	rePre       = regexp.MustCompile(`(?s)<pre>(.*?)</pre>`)
	reCode      = regexp.MustCompile(`<code>(.*?)</code>`)
	reStrong    = regexp.MustCompile(`<strong>(.*?)</strong>`)
	reB         = regexp.MustCompile(`<b>(.*?)</b>`)
	reEm        = regexp.MustCompile(`<em>(.*?)</em>`)
	reLi        = regexp.MustCompile(`<li>(.*?)</li>`)
	reP         = regexp.MustCompile(`<p>`)
	rePEnd      = regexp.MustCompile(`</p>`)
	reBr        = regexp.MustCompile(`<br\s*/?>`)
	reH1Open    = regexp.MustCompile(`<h1[^>]*>`)
	reH1Close   = regexp.MustCompile(`</h1>`)
	reH2Open    = regexp.MustCompile(`<h2[^>]*>`)
	reH2Close   = regexp.MustCompile(`</h2>`)
	reH3Open    = regexp.MustCompile(`<h3[^>]*>`)
	reH3Close   = regexp.MustCompile(`</h3>`)
	reUlOl      = regexp.MustCompile(`</?[uо]l[^>]*>`)
	reAnyTag    = regexp.MustCompile(`<[^>]+>`)
	reEmptyLine = regexp.MustCompile(`\n{3,}`)

	htmlReplacer = strings.NewReplacer(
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
)

// htmlToMarkdown 将力扣返回的 HTML 题目描述转为可读的 Markdown
func htmlToMarkdown(html string) string {
	s := html

	// 代码块（pre > code）先处理，避免内容被后续规则破坏
	s = rePreCode.ReplaceAllStringFunc(s, func(m string) string {
		match := rePreCode.FindStringSubmatch(m)
		inner := m
		if len(match) > 1 {
			inner = match[1]
		}
		inner = unescapeHTML(inner)
		return "\n```\n" + strings.TrimSpace(inner) + "\n```\n"
	})
	s = rePre.ReplaceAllStringFunc(s, func(m string) string {
		match := rePre.FindStringSubmatch(m)
		inner := m
		if len(match) > 1 {
			inner = match[1]
		}
		inner = unescapeHTML(inner)
		return "\n```\n" + strings.TrimSpace(inner) + "\n```\n"
	})

	// 行内代码
	s = reCode.ReplaceAllStringFunc(s, func(m string) string {
		match := reCode.FindStringSubmatch(m)
		if len(match) > 1 {
			return "`" + match[1] + "`"
		}
		return m
	})

	// 加粗
	s = reStrong.ReplaceAllStringFunc(s, func(m string) string {
		match := reStrong.FindStringSubmatch(m)
		if len(match) > 1 {
			return "**" + match[1] + "**"
		}
		return m
	})
	s = reB.ReplaceAllStringFunc(s, func(m string) string {
		match := reB.FindStringSubmatch(m)
		if len(match) > 1 {
			return "**" + match[1] + "**"
		}
		return m
	})

	// 斜体
	s = reEm.ReplaceAllStringFunc(s, func(m string) string {
		match := reEm.FindStringSubmatch(m)
		if len(match) > 1 {
			return "*" + match[1] + "*"
		}
		return m
	})

	// 列表
	s = reLi.ReplaceAllStringFunc(s, func(m string) string {
		match := reLi.FindStringSubmatch(m)
		if len(match) > 1 {
			return "- " + strings.TrimSpace(match[1])
		}
		return m
	})

	// 段落 / 换行
	s = reP.ReplaceAllString(s, "\n")
	s = rePEnd.ReplaceAllString(s, "\n")
	s = reBr.ReplaceAllString(s, "\n")

	// 标题
	s = reH3Open.ReplaceAllString(s, "\n#### ")
	s = reH3Close.ReplaceAllString(s, "\n")
	s = reH2Open.ReplaceAllString(s, "\n### ")
	s = reH2Close.ReplaceAllString(s, "\n")
	s = reH1Open.ReplaceAllString(s, "\n## ")
	s = reH1Close.ReplaceAllString(s, "\n")

	// 去掉 ul/ol 标签（已处理 li）
	s = reUlOl.ReplaceAllString(s, "\n")

	// 去掉其他所有 HTML 标签
	s = reAnyTag.ReplaceAllString(s, "")

	// HTML 实体
	s = unescapeHTML(s)

	// 整理多余空行
	s = reEmptyLine.ReplaceAllString(s, "\n\n")

	return strings.TrimSpace(s)
}

func unescapeHTML(s string) string {
	return htmlReplacer.Replace(s)
}
