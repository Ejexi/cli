package main

import (
	"agent-tui/styles" // تأكد أن المسار صحيح لمشروعك
	"fmt"
	"github.com/charmbracelet/lipgloss"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
)

func RenderImageToBraille(path string, width, height int) (string, error) {
	// فتح الصورة وفك تشفيرها
	reader, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer reader.Close()

	img, _, err := image.Decode(reader)
	if err != nil {
		return "", err
	}

	bounds := img.Bounds()
	imgW, imgH := bounds.Dx(), bounds.Dy()

	// حساب نسب التوسيع لملء الخلايا (كل خلية 2x4 بكسل بريل)
	ratioX := float64(width*2) / float64(imgW)
	ratioY := float64(height*4) / float64(imgH)

	var builder strings.Builder
	// نستخدم خلفية سوداء صلبة لضمان التوافق وعدم ظهور خلفية التيرمينال
	baseStyle := lipgloss.NewStyle().Background(styles.Black).Padding(0).Margin(0)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var mask int
			var rMax, gMax, bMax uint32
			var found bool

			for by := 0; by < 4; by++ {
				for bx := 0; bx < 2; bx++ {
					px := int(float64(x*2+bx) / ratioX)
					py := int(float64(y*4+by) / ratioY)

					if px < imgW && py < imgH {
						r, g, b, a := img.At(px, py).RGBA()
						// تجاهل البكسلات الشفافة جداً
						if a > 0x1000 {
							// حساب السطوع - نعرض النقاط للبكسلات الفاتحة فقط
							lum := 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
							if lum > 32768 { // 50% threshold للبكسلات الفاتحة
								mask |= BrailleMasks[by][bx]
								if r+g+b > rMax+gMax+bMax {
									rMax, gMax, bMax = r>>8, g>>8, b>>8
								}
								found = true
							}
						}
					}
				}
			}

			char := string(rune(BrailleOffset + mask))
			if found && mask > 0 {
				color := fmt.Sprintf("#%02x%02x%02x", rMax, gMax, bMax)
				builder.WriteString(baseStyle.Foreground(lipgloss.Color(color)).Render(char))
			} else {
				builder.WriteString(baseStyle.Render(" "))
			}
		}
		builder.WriteString("\n")
	}
	return builder.String(), nil
}
