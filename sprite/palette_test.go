package sprite

import (
	"image/color"
	"testing"
)

func TestGetPalette_RetroGreen(t *testing.T) {
	p := GetPalette(StyleRetroGreen)
	if p == nil {
		t.Fatal("调色板不应为 nil")
	}
	if p.Name != "Retro Green" {
		t.Errorf("期望名称 'Retro Green'，得到 '%s'", p.Name)
	}
}

func TestGetPalette_Neon(t *testing.T) {
	p := GetPalette(StyleNeon)
	if p == nil {
		t.Fatal("调色板不应为 nil")
	}
	if p.Name != "Neon" {
		t.Errorf("期望名称 'Neon'，得到 '%s'", p.Name)
	}
}

func TestGetPalette_Mono(t *testing.T) {
	p := GetPalette(StyleMono)
	if p == nil {
		t.Fatal("调色板不应为 nil")
	}
	if p.Name != "Monochrome" {
		t.Errorf("期望名称 'Monochrome'，得到 '%s'", p.Name)
	}
}

func TestGetPalette_Invalid(t *testing.T) {
	p := GetPalette("invalid-style")
	if p == nil {
		t.Fatal("无效风格应返回默认调色板，不应为 nil")
	}
	if p.Name != "Retro Green" {
		t.Errorf("无效风格应返回默认调色板，得到 '%s'", p.Name)
	}
}

func TestGetColor(t *testing.T) {
	p := GetPalette(StyleRetroGreen)

	bgColor := p.GetColor(CharBackground)
	if bgColor != (color.RGBA{0x0a, 0x0f, 0x0a, 0xff}) {
		t.Errorf("背景色不匹配，得到 %v", bgColor)
	}

	letterColor := p.GetColor(CharLetter)
	if letterColor != (color.RGBA{0x00, 0xff, 0x41, 0xff}) {
		t.Errorf("字母色不匹配，得到 %v", letterColor)
	}

	// 测试未知类型应返回背景色
	unknownColor := p.GetColor(CharType(99))
	if unknownColor != bgColor {
		t.Errorf("未知类型应返回背景色")
	}
}

func TestClassifyChar(t *testing.T) {
	tests := []struct {
		ch   byte
		want CharType
	}{
		{' ', CharSpace},
		{'a', CharLetter},
		{'Z', CharLetter},
		{'0', CharDigit},
		{'9', CharDigit},
		{'+', CharSymbol},
		{'{', CharSymbol},
		{';', CharSymbol},
	}

	for _, tt := range tests {
		got := ClassifyChar(tt.ch)
		if got != tt.want {
			t.Errorf("ClassifyChar(%q) = %d, 期望 %d", tt.ch, got, tt.want)
		}
	}
}

func TestValidStyles(t *testing.T) {
	styles := ValidStyles()
	if len(styles) < 3 {
		t.Errorf("期望至少3种风格，得到 %d", len(styles))
	}

	styleMap := make(map[Style]bool)
	for _, s := range styles {
		styleMap[s] = true
	}

	if !styleMap[StyleRetroGreen] {
		t.Error("应包含 retro-green")
	}
	if !styleMap[StyleNeon] {
		t.Error("应包含 neon")
	}
	if !styleMap[StyleMono] {
		t.Error("应包含 mono")
	}
}
