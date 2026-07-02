package sprite

import "image/color"

// Style 表示像素风格类型
type Style string

const (
	StyleRetroGreen Style = "retro-green"
	StyleNeon       Style = "neon"
	StyleMono       Style = "mono"
)

// CharType 表示字符类型
type CharType int

const (
	CharBackground CharType = iota
	CharLetter
	CharDigit
	CharSymbol
	CharSpace
)

// Palette 定义了一种风格的颜色调色板
type Palette struct {
	Name        string
	Description string
	Colors      map[CharType]color.RGBA
}

// GetColor 根据字符类型返回对应的颜色
func (p *Palette) GetColor(ct CharType) color.RGBA {
	if c, ok := p.Colors[ct]; ok {
		return c
	}
	return p.Colors[CharBackground]
}

// palettes 存储所有支持的风格调色板
var palettes = map[Style]*Palette{
	StyleRetroGreen: {
		Name:        "Retro Green",
		Description: "经典复古绿风格，模仿早期绿色终端显示器",
		Colors: map[CharType]color.RGBA{
			CharBackground: {0x0a, 0x0f, 0x0a, 0xff},
			CharLetter:     {0x00, 0xff, 0x41, 0xff},
			CharDigit:      {0x80, 0xff, 0x80, 0xff},
			CharSymbol:     {0x00, 0xaa, 0x2a, 0xff},
			CharSpace:      {0x0d, 0x15, 0x0d, 0xff},
		},
	},
	StyleNeon: {
		Name:        "Neon",
		Description: "霓虹风格，明亮的霓虹紫/粉/蓝配色",
		Colors: map[CharType]color.RGBA{
			CharBackground: {0x0a, 0x00, 0x15, 0xff},
			CharLetter:     {0xff, 0x00, 0xff, 0xff},
			CharDigit:      {0x00, 0xff, 0xff, 0xff},
			CharSymbol:     {0xff, 0xff, 0x00, 0xff},
			CharSpace:      {0x0f, 0x00, 0x20, 0xff},
		},
	},
	StyleMono: {
		Name:        "Monochrome",
		Description: "经典黑白风格，纯黑白灰色调",
		Colors: map[CharType]color.RGBA{
			CharBackground: {0x00, 0x00, 0x00, 0xff},
			CharLetter:     {0xff, 0xff, 0xff, 0xff},
			CharDigit:      {0xaa, 0xaa, 0xaa, 0xff},
			CharSymbol:     {0x66, 0x66, 0x66, 0xff},
			CharSpace:      {0x00, 0x00, 0x00, 0xff},
		},
	},
}

// GetPalette 根据风格名称返回对应的调色板
func GetPalette(style Style) *Palette {
	if p, ok := palettes[style]; ok {
		return p
	}
	return palettes[StyleRetroGreen]
}

// ValidStyles 返回所有有效的风格名称列表
func ValidStyles() []Style {
	styles := make([]Style, 0, len(palettes))
	for s := range palettes {
		styles = append(styles, s)
	}
	return styles
}

// ClassifyChar 对字符进行分类
func ClassifyChar(ch byte) CharType {
	if ch == ' ' {
		return CharSpace
	}
	if ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
		return CharLetter
	}
	if ch >= '0' && ch <= '9' {
		return CharDigit
	}
	return CharSymbol
}
