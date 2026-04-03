# LeetCode Sync

一个可以在终端中完全闭环（选、看、写、测、交）的 LeetCode 刷题辅助工具。

## 核心特性

- **多平台无需 Go 环境**：通过 GitHub Releases 提供预编译好的二进制文件（Windows, Linux, macOS），即下即用。
- **完全终端化**：
  - `list` 浏览题单。
  - `pick` 本地初始化题目（自动生成 `problem.md` 和带有预设函数签名的 `solution.*`）。
  - `open` 一键用浏览器打开题目网址。
  - `submit` 一键在本地终端提交代码，并打印评测结果。
- **版本可见**：
  - `version` / `--version` 查看当前安装版本、提交哈希和构建时间。
- **智能上下文感知**：在具体的题目目录中执行 `submit` 命令，会自动向上推断配置，向下推断代码语言，无需手动指定任何参数。

## 安装方式

### 方式 1：一键安装（推荐，无需 Go 环境）
macOS / Linux 可以直接执行：

```bash
curl -fsSL https://raw.githubusercontent.com/Fandou-Garden/leetcode-sync/main/install.sh | bash
```

默认安装到 `/usr/local/bin/leetcode-sync`，脚本会自动识别系统和架构，并从 GitHub Releases 下载对应二进制。

如果需要安装指定版本：
```bash
curl -fsSL https://raw.githubusercontent.com/Fandou-Garden/leetcode-sync/main/install.sh | VERSION=v1.0.0 bash
```

如果需要安装到自定义目录：
```bash
curl -fsSL https://raw.githubusercontent.com/Fandou-Garden/leetcode-sync/main/install.sh | INSTALL_DIR="$HOME/.local/bin" bash
```

一键卸载：
```bash
curl -fsSL https://raw.githubusercontent.com/Fandou-Garden/leetcode-sync/main/uninstall.sh | bash
```

### 方式 2：从 GitHub Releases 手动下载
发布产物由 GitHub Actions 在推送 tag 后自动构建并上传到 Releases。

- **macOS (Intel/M1)**：`leetcode-sync-darwin-amd64` / `leetcode-sync-darwin-arm64`
- **Linux**：`leetcode-sync-linux-amd64`
- **Windows**：`leetcode-sync-windows-amd64.exe`

### 方式 3：自行编译（需要 Go 1.23+ 环境）
如果你有 Go 环境，可以直接使用 `Makefile`：
```bash
make
# 编译后的可执行文件为 leetcode-sync，你可以移动到你的系统 PATH 下
```

如果你想交叉编译全平台版本：
```bash
make release
# 产物会输出到 dist/
```

## 发布流程

推送 `v*` tag 即可自动构建 GitHub Release，例如：

```bash
git tag v1.0.0
git push origin v1.0.0
```

工作流会自动构建以下平台产物并上传到 Release：

- `leetcode-sync-darwin-amd64`
- `leetcode-sync-darwin-arm64`
- `leetcode-sync-linux-amd64`
- `leetcode-sync-windows-amd64.exe`
- `checksums.txt`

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

### 3.1 查看当前版本
```bash
leetcode-sync version
# 或 leetcode-sync --version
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
