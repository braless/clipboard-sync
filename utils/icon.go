package utils

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

// WriteNotificationIcon 在指定路径生成一个剪切板同步主题的 PNG 图标，
// 用于 toast 通知左侧的 appLogoOverride 图标（128x128）。
func WriteNotificationIcon(path string) error {
	const size = 128
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	blue := color.RGBA{0x2f, 0x6f, 0xed, 0xff}  // 背景
	white := color.RGBA{0xff, 0xff, 0xff, 0xff} // 剪切板
	green := color.RGBA{0x1b, 0xb5, 0x4f, 0xff} // 同步箭头

	fillRoundedRect(img, 0, 0, size, size, 26, blue)

	// 剪切板主体（白色圆角矩形）
	fillRoundedRect(img, 42, 34, 86, 100, 10, white)
	// 顶部夹子（用背景色盖出缺口）
	draw.Draw(img, image.Rect(54, 22, 74, 38), &image.Uniform{C: blue}, image.Point{}, draw.Src)

	// 剪切板中央：上下两个绿色同步箭头（三角）
	fillTriangle(img, [3]image.Point{{58, 66}, {70, 54}, {70, 66}}, green)
	fillTriangle(img, [3]image.Point{{70, 58}, {70, 70}, {82, 58}}, green)

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// WriteIPhoneIcon 在指定路径生成一个自绘的 iPhone 图标（128x128，透明背景），
// 用于非 /message 来源（即手机端剪切板读写）的通知左侧图标。
// 风格：消息气泡风——绿色渐变气泡（带尾巴）+ 白色手机，语义为"手机来消息了"。
// 采用 4 倍超采样绘制后缩小，边缘更平滑。
func WriteIPhoneIcon(path string) error {
	const size, ss = 128, 4
	w := size * ss
	big := image.NewRGBA(image.Rect(0, 0, w, w))
	s := func(v int) int { return v * ss }

	white := color.RGBA{0xff, 0xff, 0xff, 0xff}
	bubbleTop := color.RGBA{0x34, 0xd3, 0x99, 0xff}
	bubbleBottom := color.RGBA{0x12, 0xa5, 0x6f, 0xff}

	// 气泡主体（绿色竖向渐变圆角矩形）
	fillRoundedRectGradient(big, s(8), s(24), s(120), s(96), s(30), bubbleTop, bubbleBottom)
	// 气泡尾巴（左下角三角）
	fillTriangle(big, [3]image.Point{{s(38), s(94)}, {s(38), s(118)}, {s(66), s(94)}}, bubbleBottom)

	// 白色手机：机身 + 绿色屏幕 + 刘海 + 底部指示条
	fillRoundedRect(big, s(50), s(36), s(78), s(84), s(8), white)
	fillRoundedRect(big, s(55), s(44), s(73), s(74), s(4), bubbleBottom)
	fillRoundedRect(big, s(58), s(40), s(70), s(43), s(2), bubbleBottom)
	fillRoundedRect(big, s(60), s(77), s(68), s(80), s(2), white)

	// 4x4 盒式降采样（按 alpha 加权，避免边缘出现暗边）
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	n := uint32(ss * ss)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var rs, gs, bs, as uint32
			for dy := 0; dy < ss; dy++ {
				for dx := 0; dx < ss; dx++ {
					c := color.NRGBAModel.Convert(big.At(x*ss+dx, y*ss+dy)).(color.NRGBA)
					a := uint32(c.A)
					rs += uint32(c.R) * a
					gs += uint32(c.G) * a
					bs += uint32(c.B) * a
					as += a
				}
			}
			px := color.NRGBA{A: uint8(as / n)}
			if as > 0 {
				px.R = uint8(rs / as)
				px.G = uint8(gs / as)
				px.B = uint8(bs / as)
			}
			out.Set(x, y, px)
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}

// fillRoundedRectGradient 用从 top 到 bottom 的竖向渐变填充圆角矩形
func fillRoundedRectGradient(dst *image.RGBA, x0, y0, x1, y1, r int, top, bottom color.RGBA) {
	for y := y0; y < y1; y++ {
		t := float64(y-y0) / float64(y1-y0)
		c := color.RGBA{
			R: uint8(float64(top.R) + (float64(bottom.R)-float64(top.R))*t),
			G: uint8(float64(top.G) + (float64(bottom.G)-float64(top.G))*t),
			B: uint8(float64(top.B) + (float64(bottom.B)-float64(top.B))*t),
			A: 0xff,
		}
		for x := x0; x < x1; x++ {
			if inRoundedRect(x, y, x0, y0, x1, y1, r) {
				dst.Set(x, y, c)
			}
		}
	}
}

// strokeRoundedRect 沿圆角矩形边线描出宽度为 t 的环
func strokeRoundedRect(dst *image.RGBA, x0, y0, x1, y1, r, t int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if !inRoundedRect(x, y, x0, y0, x1, y1, r) {
				continue
			}
			inner := x >= x0+t && x < x1-t && y >= y0+t && y < y1-t &&
				inRoundedRect(x, y, x0+t, y0+t, x1-t, y1-t, r-t)
			if !inner {
				dst.Set(x, y, c)
			}
		}
	}
}

// fillRoundedRect 用 c 填充左上角 (x0,y0) 到右下角 (x1,y1)、圆角半径 r 的矩形
func fillRoundedRect(img *image.RGBA, x0, y0, x1, y1, r int, c color.RGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if inRoundedRect(x, y, x0, y0, x1, y1, r) {
				img.Set(x, y, c)
			}
		}
	}
}

// inRoundedRect 判断点 (x,y) 是否位于圆角矩形内部
func inRoundedRect(x, y, x0, y0, x1, y1, r int) bool {
	if x < x0+r && y < y0+r {
		return (x-(x0+r))*(x-(x0+r))+(y-(y0+r))*(y-(y0+r)) <= r*r
	}
	if x >= x1-r && y < y0+r {
		return (x-(x1-r))*(x-(x1-r))+(y-(y0+r))*(y-(y0+r)) <= r*r
	}
	if x < x0+r && y >= y1-r {
		return (x-(x0+r))*(x-(x0+r))+(y-(y1-r))*(y-(y1-r)) <= r*r
	}
	if x >= x1-r && y >= y1-r {
		return (x-(x1-r))*(x-(x1-r))+(y-(y1-r))*(y-(y1-r)) <= r*r
	}
	return true
}

// fillTriangle 用 c 填充三个顶点围成的三角形
func fillTriangle(img *image.RGBA, pts [3]image.Point, c color.RGBA) {
	minX, maxX := pts[0].X, pts[0].X
	minY, maxY := pts[0].Y, pts[0].Y
	for _, p := range pts {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if pointInTriangle(image.Pt(x, y), pts) {
				img.Set(x, y, c)
			}
		}
	}
}

// pointInTriangle 判断点 p 是否在三角形 pts 内（含边界）
func pointInTriangle(p image.Point, pts [3]image.Point) bool {
	d1 := sign(p, pts[0], pts[1])
	d2 := sign(p, pts[1], pts[2])
	d3 := sign(p, pts[2], pts[0])
	hasNeg := (d1 < 0) || (d2 < 0) || (d3 < 0)
	hasPos := (d1 > 0) || (d2 > 0) || (d3 > 0)
	return !(hasNeg && hasPos)
}

func sign(p1, p2, p3 image.Point) int {
	return (p1.X-p3.X)*(p2.Y-p3.Y) - (p2.X-p3.X)*(p1.Y-p3.Y)
}
