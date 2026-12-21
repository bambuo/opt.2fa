// genicon 生成托盘图标 resources/tray.png：32×32 黑色透明模板图，
// macOS 会把它染成菜单栏文字的颜色。盾牌加钥匙孔，4 倍超采样抗锯齿。
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

type pt struct{ x, y float64 }

// shield 盾牌外轮廓（32pt 坐标系）。
var shield = []pt{
	{16, 6}, {20.6, 7.4}, {24.4, 9.2}, {24.4, 14.6},
	{23.4, 18.6}, {20.2, 22.8}, {16, 28.4}, {11.8, 22.8},
	{8.6, 18.6}, {7.6, 14.6}, {7.6, 9.2}, {11.4, 7.4},
}

func inPoly(x, y float64, poly []pt) bool {
	inside := false
	j := len(poly) - 1
	for i, p := range poly {
		q := poly[j]
		if (p.y > y) != (q.y > y) &&
			x < (q.x-p.x)*(y-p.y)/(q.y-p.y)+p.x {
			inside = !inside
		}
		j = i
	}
	return inside
}

func inCircle(x, y float64, cx, cy, r float64) bool {
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

// keyhole 钥匙孔：一个圆加一条下圆角的竖条。
func inKeyhole(x, y float64) bool {
	if inCircle(x, y, 16, 13.6, 3.1) {
		return true
	}
	if x >= 14.6 && x <= 17.4 && y >= 15.5 && y <= 21.6 {
		// 竖条底部收圆。
		if y > 19.4 && !inCircle(x, y, 16, 19.4, 1.4) {
			return false
		}
		return true
	}
	return false
}

func shieldInk(x, y float64) float64 {
	if inPoly(x, y, shield) && !inKeyhole(x, y) {
		return 1
	}
	return 0
}

func main() {
	const size = 32
	const ss = 4 // 每边超采样倍数

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var alpha float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := (float64(px) + (float64(sx)+0.5)/ss) / 1
					y := (float64(py) + (float64(sy)+0.5)/ss) / 1
					alpha += shieldInk(x, y)
				}
			}
			a := uint8(alpha / float64(ss*ss) * 255)
			img.SetRGBA(px, py, color.RGBA{0, 0, 0, a})
		}
	}

	out := filepath.Join("resources", "tray.png")
	f, err := os.Create(out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	log.Printf("写入 %s", out)
}
