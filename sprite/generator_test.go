package sprite

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerate_SmallContent(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "output.png")

	gen := NewGenerator(StyleRetroGreen, 8, 64, outputPath)
	err := gen.Generate([]byte("Hello, World!"))
	if err != nil {
		t.Fatalf("生成图片失败: %v", err)
	}

	// 检查输出文件是否存在
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Errorf("输出文件不存在: %s", outputPath)
	}

	// 检查文件大小
	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatalf("无法获取输出文件信息: %v", err)
	}
	if info.Size() == 0 {
		t.Error("输出文件为空")
	}
}

func TestGenerate_EmptyContent(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "empty.png")

	gen := NewGenerator(StyleNeon, 4, 64, outputPath)
	err := gen.Generate([]byte(""))
	if err != nil {
		t.Fatalf("生成空内容图片失败: %v", err)
	}

	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Errorf("输出文件不存在: %s", outputPath)
	}
}

func TestGenerate_WithNewlines(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "newlines.png")

	content := []byte("line1\nline2\nline3\n")
	gen := NewGenerator(StyleMono, 4, 10, outputPath)
	err := gen.Generate(content)
	if err != nil {
		t.Fatalf("生成多行图片失败: %v", err)
	}

	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Errorf("输出文件不存在: %s", outputPath)
	}
}

func TestGenerate_DifferentStyles(t *testing.T) {
	styles := []Style{StyleRetroGreen, StyleNeon, StyleMono}
	content := []byte("test123")

	for _, style := range styles {
		tmpDir := t.TempDir()
		outputPath := filepath.Join(tmpDir, "output.png")

		gen := NewGenerator(style, 4, 64, outputPath)
		err := gen.Generate(content)
		if err != nil {
			t.Errorf("风格 %s 生成失败: %v", style, err)
		}
	}
}

func TestGenerateFromFile_FileNotExists(t *testing.T) {
	gen := NewGenerator(StyleRetroGreen, 8, 64, "output.png")
	err := gen.GenerateFromFile("/nonexistent/file.go")
	if err == nil {
		t.Fatal("期望文件不存在的错误，但没有得到")
	}
}

func TestGenerateFromFile_Success(t *testing.T) {
	tmpDir := t.TempDir()

	// 创建临时代码文件
	codeFile := filepath.Join(tmpDir, "test.go")
	codeContent := []byte("package main\nfunc main() {\n\tprintln(\"hello\")\n}\n")
	if err := os.WriteFile(codeFile, codeContent, 0644); err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}

	outputPath := filepath.Join(tmpDir, "output.png")
	gen := NewGenerator(StyleRetroGreen, 4, 64, outputPath)
	err := gen.GenerateFromFile(codeFile)
	if err != nil {
		t.Fatalf("从文件生成图片失败: %v", err)
	}

	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Errorf("输出文件不存在: %s", outputPath)
	}
}

func TestSplitIntoLines(t *testing.T) {
	tests := []struct {
		text          string
		charsPerLine  int
		expectedLines int
	}{
		{"hello", 64, 1},
		{"hello world", 5, 3}, // "hello" " worl" "d"
		{"", 64, 0},
		{"abc\ndef", 64, 2},
		// 只有换行符时，每一对 \n 之间是空行，产生空行
		// 但末尾的 \n 不产生额外的空行（最后一行空的不添加）
		// 实际上 "\n\n" 中：第一个 \n 前是空行，\n\n之间是空行，末尾\n不产生新行
		// 当前实现：遇到\n保存当前行（空），然后继续，再遇到\n保存空行
		{"\n\n", 64, 2},
		{"hello\n", 64, 1}, // 末尾换行不额外产生空行
	}

	for _, tt := range tests {
		lines := splitIntoLines(tt.text, tt.charsPerLine)
		if len(lines) != tt.expectedLines {
			t.Errorf("splitIntoLines(%q, %d) 得到 %d 行, 期望 %d 行, 内容: %v",
				tt.text, tt.charsPerLine, len(lines), tt.expectedLines, lines)
		}
	}
}
