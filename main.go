package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Hatsume0202/codesprite-cli/sprite"
)

func main() {
	// 定义命令行参数
	var (
		filePath     string
		styleName    string
		scale        int
		outputPath   string
		charsPerLine int
		showVersion  bool
	)

	// 短选项
	flag.StringVar(&filePath, "f", "", "代码文件路径（必填）")
	flag.StringVar(&styleName, "s", "retro-green", "像素风格: retro-green / neon / mono")
	flag.IntVar(&scale, "sc", 8, "像素缩放倍数")
	flag.StringVar(&outputPath, "o", "output.png", "输出图片路径")
	flag.IntVar(&charsPerLine, "cpl", 64, "每行字符数")
	flag.BoolVar(&showVersion, "v", false, "显示版本信息")

	// 长选项
	flag.StringVar(&filePath, "file", "", "代码文件路径（必填）")
	flag.StringVar(&styleName, "style", "retro-green", "像素风格: retro-green / neon / mono")
	flag.IntVar(&scale, "scale", 8, "像素缩放倍数")
	flag.StringVar(&outputPath, "output", "output.png", "输出图片路径")
	flag.IntVar(&charsPerLine, "chars-per-line", 64, "每行字符数")
	flag.BoolVar(&showVersion, "version", false, "显示版本信息")

	flag.Usage = printUsage
	flag.Parse()

	// 显示版本信息
	if showVersion {
		fmt.Println("CodeSprite-CLI v1.0.0")
		fmt.Println("将代码文件转换为8位像素风格PNG图片")
		return
	}

	// 验证文件路径
	if filePath == "" {
		printError("请指定代码文件路径，使用 -f 或 -file 参数")
	}

	// 验证文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		printError("文件不存在: " + filePath)
	}

	// 解析风格
	style := sprite.Style(strings.ToLower(styleName))
	validStyles := sprite.ValidStyles()
	isValid := false
	for _, s := range validStyles {
		if style == s {
			isValid = true
			break
		}
	}
	if !isValid {
		validList := make([]string, len(validStyles))
		for i, s := range validStyles {
			validList[i] = string(s)
		}
		printError(fmt.Sprintf("无效的风格: %s，有效值为: %s", styleName, strings.Join(validList, ", ")))
	}

	// 验证参数
	if scale < 1 {
		scale = 1
	}
	if scale > 64 {
		printError("缩放倍数不能超过 64")
	}
	if charsPerLine < 1 {
		charsPerLine = 1
	}
	if charsPerLine > 512 {
		printError("每行字符数不能超过 512")
	}

	// 显示配置信息
	fmt.Printf("CodeSprite-CLI 配置:\n")
	fmt.Printf("  文件路径: %s\n", filePath)
	fmt.Printf("  像素风格: %s\n", style)
	fmt.Printf("  缩放倍数: %d\n", scale)
	fmt.Printf("  输出路径: %s\n", outputPath)
	fmt.Printf("  每行字符: %d\n", charsPerLine)
	fmt.Println()

	// 生成图片
	generator := sprite.NewGenerator(style, scale, charsPerLine, outputPath)
	if err := generator.GenerateFromFile(filePath); err != nil {
		printError(err.Error())
	}

	fmt.Printf("✅ 成功生成像素风格图片: %s\n", outputPath)

	// 显示文件信息
	if info, err := os.Stat(outputPath); err == nil {
		sizeKB := float64(info.Size()) / 1024
		fmt.Printf("   图片大小: %.1f KB\n", sizeKB)
	}
}

func printUsage() {
	fmt.Println(`CodeSprite-CLI - 将代码文件转换为8位像素风格PNG图片

用法:
  codesprite-cli -f <文件路径> [选项]

必选参数:
  -f, -file <路径>      代码文件路径

可选参数:
  -s, -style <风格>     像素风格 (默认: "retro-green")
                           retro-green  复古绿风格
                           neon         霓虹风格
                           mono         黑白风格
  -sc, -scale <数字>    像素缩放倍数 (默认: 8, 范围: 1-64)
  -o, -output <路径>    输出图片路径 (默认: "output.png")
  -cpl, -chars-per-line <数字>
                         每行字符数 (默认: 64, 范围: 1-512)
  -v, -version          显示版本信息
  -h, -help             显示帮助信息

示例:
  codesprite-cli -f main.go
  codesprite-cli -f app.js -s neon -o code-art.png
  codesprite-cli -f style.css -s mono -sc 10 -cpl 80
  codesprite-cli -f index.html -s retro-green -o retro-output.png`)
}

func printError(msg string) {
	fmt.Fprintf(os.Stderr, "❌ 错误: %s\n\n", msg)
	fmt.Fprintf(os.Stderr, "使用 codesprite-cli -h 查看帮助信息\n")
	os.Exit(1)
}
