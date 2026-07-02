package sprite

import (
	"testing"
)

func TestGetFont_NotEmpty(t *testing.T) {
	font := GetFont()
	if font == nil {
		t.Fatal("字体数据不应为 nil")
	}
}

func TestGetFont_HasPrintableChars(t *testing.T) {
	font := GetFont()

	// 检查一些关键字符是否存在
	keyChars := []byte{'A', 'a', '0', '+', ' ', 'Z', 'z', '9'}
	for _, ch := range keyChars {
		if _, exists := font[ch]; !exists {
			t.Errorf("缺少字符 '%c' (ASCII %d) 的字形数据", ch, ch)
		}
	}
}

func TestGetFont_AllPrintable(t *testing.T) {
	font := GetFont()

	// 检查所有可打印字符（32-126）
	missingCount := 0
	for ch := byte(32); ch <= 126; ch++ {
		if _, exists := font[ch]; !exists {
			missingCount++
			if missingCount <= 3 {
				t.Errorf("缺少 ASCII %d ('%c') 的字形数据", ch, ch)
			}
		}
	}
	if missingCount > 3 {
		t.Errorf("共缺少 %d 个字符的字形数据", missingCount)
	}
}

func TestGetFont_GlyphSize(t *testing.T) {
	font := GetFont()

	for ch := byte(32); ch <= 126; ch++ {
		glyph, exists := font[ch]
		if !exists {
			continue
		}
		// 每个字形应为 8 行
		if len(glyph) != 8 {
			t.Errorf("字符 '%c' 的字形应有 8 行，得到 %d 行", ch, len(glyph))
		}
	}
}

func TestFont_LetterA(t *testing.T) {
	font := GetFont()
	glyph, exists := font['A']
	if !exists {
		t.Fatal("缺少 'A' 的字形数据")
	}

	// A 的典型 8x8 点阵：中间有横杠的形状
	if glyph[0] != 0b00011000 {
		t.Errorf("A 的第1行应为 0b00011000, 得到 0b%08b", glyph[0])
	}
	if glyph[1] != 0b00100100 {
		t.Errorf("A 的第2行应为 0b00100100, 得到 0b%08b", glyph[1])
	}
	if glyph[3] != 0b01111110 {
		t.Errorf("A 的第4行（中间横杠）应为 0b01111110, 得到 0b%08b", glyph[3])
	}
}
