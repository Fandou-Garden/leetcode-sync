# LeetCode Sync

一个可以在终端中完全闭环（选、看、写、测、交）的 LeetCode 刷题辅助工具。

## 核心特性

- **多平台无需 Go 环境**：提供预编译好的二进制文件（Windows, Linux, macOS），即下即用。
- **完全终端化**：
  - `list` 浏览题单。
  - `pick` 本地初始化题目（自动生成 `problem.md` 和带有预设函数签名的 `solution.*`）。
  - `open` 一键用浏览器打开题目网址。
  - `submit` 一键在本地终端提交代码，并打印评测结果。
- **智能上下文感知**：在具体的题目目录中执行 `submit` 命令，会自动向上推断配置，向下推断代码语言，无需手动指定任何参数。

## 安装方式

### 方式 1：使用预编译的二进制文件（推荐，无需 Go 环境）
你可以在项目的 `release/` 目录中找到已经编译好的二进制文件，选择你对应的系统版本。

- **macOS (Intel/M1)**：`leetcode-sync-darwin-amd64` / `leetcode-sync-darwin-arm64`
- **Linux**：`leetcode-sync-linux-amd64`
- **Windows**：`leetcode-sync-windows-amd64.exe`

将下载的二进制文件重命名为 `leetcode-sync` 并将其放入系统的 `PATH` 路径中（例如 `/usr/local/bin`）。如果你在 macOS/Linux 上，可以直接运行安装脚本：
```bash
./install.sh
```

### 方式 2：自行编译（需要 Go 1.20+ 环境）
如果你有 Go 环境，可以直接使用 `Makefile`：
```bash
make
# 编译后的可执行文件为 leetcode-sync，你可以移动到你的系统 PATH 下
```

如果你想交叉编译全平台版本：
```bash
make release
```

## 快速开始

### 1. 配置 Cookie (必须)
将 `config.json.example` 复制为 `config.json`，然后填入你在浏览器登录 LeetCode 后的 `LEETCODE_SESSION` 和 `csrftoken`。

### 2. 测试配置是否成功
```bash
leetcode-sync ping
```

### 3. 查看题单
```bash
leetcode-sync list
```

### 4. 挑选题目并初始化
在终端里挑选一个 ID（比如 `1` 两数之和）：
```bash
leetcode-sync pick 1
```
> 如果你想写 Python，可以带上参数：`leetcode-sync pick 1 -lang python3`

此时会在 `output_dir` 下生成 `1-两数之和` 的文件夹，里面包含了 `problem.md` 题目描述，以及预设好函数签名的 `solution.go`（或者 `solution.py` 等）。

### 5. 提交代码
当你在这个题目目录写完代码后，无需输入任何题目 ID 或文件名参数，直接在**题目目录下**敲：
```bash
leetcode-sync submit
```
工具会自动推断出你提交的题目是两数之和，并把当前目录下的代码发给 LeetCode 评测，然后直接在终端把结果打印出来。

### 6. 查看原题网页
如果在写题过程中觉得 markdown 格式排版不够好，或者需要看图，在题目目录下直接输入：
```bash
leetcode-sync open
```
会自动用你的默认浏览器打开该题目的 LeetCode 页面。