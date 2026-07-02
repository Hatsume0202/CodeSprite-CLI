package sprite

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
)

const maxFileSize = 1 * 1024 * 1024 // 1MB

// Generator 是图片生成器的主结构
type Generator struct {
	Style        Style
	Scale        int
	CharsPerLine int
	OutputPath   string
}

// NewGenerator 创建新的生成器
func NewGenerator(style Style, scale, charsPerLine int, outputPath string) *Generator {
	return &Generator{
		Style:        style,
		Scale:        scale,
		CharsPerLine: charsPerLine,
		OutputPath:   outputPath,
	}
}

// GenerateFromFile 从代码文件生成像素风格 PNG 图片
func (g *Generator) GenerateFromFile(filePath string) error {
	// 检查文件是否存在
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("文件不存在: %s", filePath)
		}
		return fmt.Errorf("无法访问文件 %s: %v", filePath, err)
	}

	// 检查文件大小
	if fileInfo.Size() > maxFileSize {
		return fmt.Errorf("文件过大（%.2f MB），超过限制 1MB", float64(fileInfo.Size())/maxFileSize)
	}

	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("读取文件失败 %s: %v", filePath, err)
	}

	return g.Generate(content)
}

// Generate 从字节内容生成像素风格 PNG 图片
func (g *Generator) Generate(content []byte) error {
	renderer := NewRenderer(g.Style, g.Scale)

	// 将内容分割为行
	text := string(content)
	lines := splitIntoLines(text, g.CharsPerLine)

	if len(lines) == 0 {
		lines = []string{""}
	}

	// 计算图片尺寸
	width, height := renderer.EstimateImageSize(lines, g.CharsPerLine)

	// 创建图片
	img := NewImage(width, height)

	// 渲染每一行
	charSize := renderer.CharSize()
	for lineIdx, line := range lines {
		y := lineIdx * charSize
		for colIdx := 0; colIdx < len(line); colIdx++ {
			x := colIdx * charSize
			renderer.RenderChar(img, x, y, line[colIdx])
		}
	}

	// 确保输出目录存在
	outputDir := filepath.Dir(g.OutputPath)
	if outputDir != "." {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败 %s: %v", outputDir, err)
		}
	}

	// 创建输出文件
	outFile, err := os.Create(g.OutputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败 %s: %v", g.OutputPath, err)
	}
	defer outFile.Close()

	// 编码为 PNG
	if err := png.Encode(outFile, img); err != nil {
		return fmt.Errorf("PNG 编码失败: %v", err)
	}

	return nil
}

// splitIntoLines 将文本分割为指定宽度的行
func splitIntoLines(text string, charsPerLine int) []string {
	if charsPerLine <= 0 {
		charsPerLine = 64
	}

	var lines []string
	currentLine := make([]byte, 0, charsPerLine)

	for _, ch := range []byte(text) {
		if ch == '\n' {
			// 遇到换行符，保存当前行
			lines = append(lines, string(currentLine))
			currentLine = currentLine[:0]
			continue
		}

		if len(currentLine) >= charsPerLine {
			lines = append(lines, string(currentLine))
			currentLine = currentLine[:0]
		}

		// 只处理可打印字符（ASCII 32-126）
		if ch >= 32 && ch <= 126 {
			currentLine = append(currentLine, ch)
		}
	}

	// 保存最后一行
	if len(currentLine) > 0 {
		lines = append(lines, string(currentLine))
	}

	return lines
}
