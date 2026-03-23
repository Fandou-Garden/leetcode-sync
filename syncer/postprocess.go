package syncer

import (
	"strings"
)

// 常用 LeetCode Go 类型定义
const listNodeDef = `// ListNode 单向链表节点
type ListNode struct {
	Val  int
	Next *ListNode
}
`

const treeNodeDef = `// TreeNode 二叉树节点
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}
`

const naryNodeDef = `// Node N 叉树节点
type Node struct {
	Val      int
	Children []*Node
}
`

// PostprocessCode 对从 LeetCode 拉取的代码做后处理：
//  1. package main → package solution（无需 main() 即可编译）
//  2. 注入缺失的类型定义（ListNode、TreeNode 等）
func PostprocessCode(code string) string {
	// 1. 把 package main 换成 package solution
	code = strings.Replace(code, "package main\n", "package solution\n", 1)

	// 2. 收集需要注入的类型
	var inject strings.Builder

	if needsType(code, "ListNode") {
		inject.WriteString(listNodeDef + "\n")
	}
	if needsType(code, "TreeNode") {
		inject.WriteString(treeNodeDef + "\n")
	}
	// Node 只在没有 ListNode/TreeNode 且被使用时注入（避免冲突）
	if !strings.Contains(code, "ListNode") && !strings.Contains(code, "TreeNode") &&
		needsType(code, "Node") {
		inject.WriteString(naryNodeDef + "\n")
	}

	if inject.Len() == 0 {
		return code
	}

	// 3. 找插入位置：package 行之后
	lines := strings.Split(code, "\n")
	insertIdx := 0
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "package ") {
			insertIdx = i + 1
			break
		}
	}

	before := strings.Join(lines[:insertIdx], "\n")
	after := strings.Join(lines[insertIdx:], "\n")
	return before + "\n\n" + inject.String() + after
}

// needsType 判断代码中是否使用了 typeName 但没有定义它
// 忽略注释行和 type 定义行本身
func needsType(code, typeName string) bool {
	used := false
	defined := false

	for _, line := range strings.Split(code, "\n") {
		trimmed := strings.TrimSpace(line)

		// 跳过注释行（单行 // 和块注释里的 *）
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
			continue
		}

		// 检查是否定义了该类型
		if strings.Contains(trimmed, "type "+typeName+" struct") {
			defined = true
		}

		// 检查是否使用了该类型
		if strings.Contains(trimmed, typeName) {
			used = true
		}
	}

	return used && !defined
}
