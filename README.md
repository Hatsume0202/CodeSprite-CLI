# CodeSprite-CLI 🎮✨

**将代码文件转换为8位像素风格PNG图片的命令行工具**

CodeSprite-CLI 将你的源代码文件转化为复古像素艺术风格的 PNG 图片。每个字符都以 8x8 点阵字形渲染，支持多种像素风格，是生成代码截图、分享代码片段的创意工具。

![retro-green](https://img.shields.io/badge/style-retro--green-00ff41)
![neon](https://img.shields.io/badge/style-neon-ff00ff)
![mono](https://img.shields.io/badge/style-mono-ffffff)

## 安装

### 方式一：使用 Go 安装（推荐）

```bash
go install github.com/Hatsume0202/codesprite-cli@latest
```

### 方式二：从源码编译

```bash
# 克隆仓库
git clone https://github.com/Hatsume0202/codesprite-cli.git
cd codesprite-cli

# 编译
go build -o codesprite-cli .

# 可选：移动到系统 PATH
sudo mv codesprite-cli /usr/local/bin/
```

## 命令行参数

| 参数 | 短选项 | 说明 | 默认值 |
|------|--------|------|--------|
| `-file` | `-f` | **代码文件路径（必填）** | - |
| `-style` | `-s` | 像素风格：`retro-green` / `neon` / `mono` | `retro-green` |
| `-scale` | `-sc` | 像素缩放倍数 (1-64) | `8` |
| `-output` | `-o` | 输出 PNG 图片路径 | `output.png` |
| `-chars-per-line` | `-cpl` | 每行字符数 (1-512) | `64` |
| `-version` | `-v` | 显示版本信息 | - |
| `-help` | `-h` | 显示帮助信息 | - |

## 使用示例

### 示例 1：基本用法（复古绿风格）

```bash
codesprite-cli -f main.go
```

### 示例 2：霓虹风格

```bash
codesprite-cli -f app.js -s neon -o neon-code.png
```

### 示例 3：黑白风格 + 大像素

```bash
codesprite-cli -f style.css -s mono -sc 12 -o mono-style.png
```

### 示例 4：紧凑布局

```bash
codesprite-cli -f index.html -cpl 80 -o compact.png
```

### 示例 5：超大像素艺术效果

```bash
codesprite-cli -f hello.py -s neon -sc 16 -cpl 32 -o pixel-art.png
```

### 示例 6：查看版本

```bash
codesprite-cli -v
```

## 像素风格

### 🌿 复古绿 (retro-green)
- **灵感来源**：早期绿色单色 CRT 显示器
- **背景色**：深绿 `#0a0f0a`
- **字母**：亮绿 `#00ff41`
- **数字**：浅绿 `#80ff80`
- **符号**：中绿 `#00aa2a`
- **特点**：复古终端风格，阅读舒适

### 🌈 霓虹 (neon)
- **灵感来源**：80年代赛博朋克霓虹灯
- **背景色**：深紫 `#0a0015`
- **字母**：霓虹粉 `#ff00ff`
- **数字**：霓虹蓝 `#00ffff`
- **符号**：霓虹黄 `#ffff00`
- **特点**：高对比度，视觉冲击力强

### ⚫ 黑白 (mono)
- **灵感来源**：经典单色显示
- **背景色**：纯黑 `#000000`
- **字母**：纯白 `#ffffff`
- **数字**：浅灰 `#aaaaaa`
- **符号**：中灰 `#666666`
- **特点**：极简主义，适合打印

## 工作原理

1. **读取文件**：读取源代码文件的文本内容
2. **字符分类**：将每个字符分类为字母、数字、符号或空格
3. **字形映射**：使用内置的 8×8 点阵字体数据，将每个字符映射为像素矩阵
4. **颜色渲染**：根据选择的风格调色板，为不同类型的字符分配颜色
5. **缩放绘制**：按指定的缩放倍数放大像素，绘制到 RGBA 图片上
6. **输出 PNG**：将最终图片编码为 PNG 格式并保存

## 项目结构

```
codesprite-cli/
├── main.go                # 入口文件，命令行参数解析
├── sprite/
│   ├── generator.go       # 图片生成主逻辑
│   ├── font.go            # 8x8 点阵字形数据 (ASCII 32-126)
│   ├── palette.go         # 调色板定义和字符分类
│   ├── renderer.go        # 像素渲染逻辑
│   ├── *_test.go          # 测试文件
├── go.mod
├── go.sum
└── README.md
```

## 开发指南

### 添加新的像素风格

1. 在 `sprite/palette.go` 的 `palettes` 映射中添加新的 `Style` 常量和新调色板
2. 为新风格定义 `CharType` 对应的颜色值
3. 重新编译即可使用

### 修改字形数据

字形数据位于 `sprite/font.go`，每个字符使用 8 个 byte 表示 8×8 的点阵。

### 运行测试

```bash
go test ./... -v
```

### 编译

```bash
go build -o codesprite-cli .
```

## 许可证

[MIT License](LICENSE)

Copyright (c) 2025 Hatsume0202

## 相关项目

- [CodeSteg-Web](https://github.com/Hatsume0202/CodeSteg-Web) - 代码隐写术相关项目

---

**CodeSprite-CLI** - 让你的代码变成像素艺术！🎨
