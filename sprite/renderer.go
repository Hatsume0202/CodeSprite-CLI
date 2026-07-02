package sprite

import (
	"image"
	"image/color"
	"image/draw"
)

// Renderer 负责将字符渲染为像素块
type Renderer struct {
	font    Font8x8
	palette *Palette
	scale   int
}

// NewRenderer 创建新的渲染器
func NewRenderer(style Style, scale int) *Renderer {
	return &Renderer{
		font:    GetFont(),
		palette: GetPalette(style),
		scale:   scale,
	}
}

// CharSize 返回单个字符渲染后的像素大小
func (r *Renderer) CharSize() int {
	return 8 * r.scale
}

// RenderChar 将单个字符渲染到目标图片的指定位置
func (r *Renderer) RenderChar(img draw.Image, x, y int, ch byte) {
	glyph, exists := r.font[ch]
	if !exists {
		return
	}

	charType := ClassifyChar(ch)
	fgColor := r.palette.GetColor(charType)
	bgColor := r.palette.GetColor(CharBackground)

	s := r.scale
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			// 检查该位是否点亮（从最高位开始）
			if glyph[row]&(1<<(7-col)) != 0 {
				// 点亮像素
				for dy := 0; dy < s; dy++ {
					for dx := 0; dx < s; dx++ {
						img.Set(x+col*s+dx, y+row*s+dy, fgColor)
					}
				}
			} else {
				// 背景像素
				for dy := 0; dy < s; dy++ {
					for dx := 0; dx < s; dx++ {
						img.Set(x+col*s+dx, y+row*s+dy, bgColor)
					}
				}
			}
		}
	}
}

// EstimateImageSize 估算渲染文本所需的图片尺寸
func (r *Renderer) EstimateImageSize(lines []string, charsPerLine int) (width, height int) {
	charSize := r.CharSize()
	width = charsPerLine * charSize
	height = len(lines) * charSize
	return
}

// ColorModel 返回图片的颜色模型
func (r *Renderer) ColorModel() color.Model {
	return color.RGBAModel
}

// NewImage 创建一个新的 RGBA 图片
func NewImage(width, height int) *image.RGBA {
	return image.NewRGBA(image.Rect(0, 0, width, height))
}
