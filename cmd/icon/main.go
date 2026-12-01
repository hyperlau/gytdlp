// 生成原创下载图标及 Windows ICO，无需第三方图片或图形库。
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	if err := os.MkdirAll("assets", 0755); err != nil {
		panic(err)
	}
	var images [][]byte
	sizes := []int{16, 32, 48, 64, 128, 256}
	for _, size := range sizes {
		im := image.NewNRGBA(image.Rect(0, 0, size, size))
		// 4×采样使小尺寸图标的圆角和箭头边缘保持平滑。
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				var sums [4]int
				for sy := 0; sy < 4; sy++ {
					for sx := 0; sx < 4; sx++ {
						u, v := (float64(x)+(float64(sx)+.5)/4)/float64(size), (float64(y)+(float64(sy)+.5)/4)/float64(size)
						c := pixel(u, v)
						sums[0] += int(c.R) * int(c.A)
						sums[1] += int(c.G) * int(c.A)
						sums[2] += int(c.B) * int(c.A)
						sums[3] += int(c.A)
					}
				}
				if sums[3] > 0 {
					im.SetNRGBA(x, y, color.NRGBA{uint8(sums[0] / sums[3]), uint8(sums[1] / sums[3]), uint8(sums[2] / sums[3]), uint8(sums[3] / 16)})
				}
			}
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, im); err != nil {
			panic(err)
		}
		images = append(images, buf.Bytes())
	}
	if err := os.WriteFile("assets/icon.png", images[len(images)-1], 0644); err != nil {
		panic(err)
	}
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, uint16(0))
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	binary.Write(&ico, binary.LittleEndian, uint16(len(images)))
	offset := 6 + 16*len(images)
	for i, data := range images {
		ico.Write([]byte{byte(sizes[i] % 256), byte(sizes[i] % 256), 0, 0})
		binary.Write(&ico, binary.LittleEndian, uint16(1))
		binary.Write(&ico, binary.LittleEndian, uint16(32))
		binary.Write(&ico, binary.LittleEndian, uint32(len(data)))
		binary.Write(&ico, binary.LittleEndian, uint32(offset))
		offset += len(data)
	}
	for _, data := range images {
		ico.Write(data)
	}
	if err := os.WriteFile("assets/icon.ico", ico.Bytes(), 0644); err != nil {
		panic(err)
	}
}

func rounded(x, y, left, top, right, bottom, r float64) bool {
	if x < left || x > right || y < top || y > bottom {
		return false
	}
	cx, cy := x, y
	if x < left+r {
		cx = left + r
	}
	if x > right-r {
		cx = right - r
	}
	if y < top+r {
		cy = top + r
	}
	if y > bottom-r {
		cy = bottom - r
	}
	return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r
}

func pixel(x, y float64) color.NRGBA {
	if !rounded(x, y, .04, .04, .96, .96, .19) {
		return color.NRGBA{}
	}
	c := color.NRGBA{uint8(20 + 16*(1-y)), uint8(75 + 60*(1-y)), uint8(145 + 55*(1-y)), 255}
	// 白色向下箭头与接收托盘。
	if (x > .43 && x < .57 && y > .25 && y < .55) || (y >= .49 && y < .71 && x > .5-(.71-y) && x < .5+(.71-y)) ||
		(y > .75 && y < .82 && x > .25 && x < .75) || (y > .66 && y < .81 && (x > .25 && x < .32 || x > .68 && x < .75)) {
		c = color.NRGBA{245, 250, 255, 255}
	}
	// 右上角红色播放标记，与视频下载用途对应。
	if rounded(x, y, .61, .13, .86, .33, .06) {
		c = color.NRGBA{240, 65, 75, 255}
		if x > .70 && x < .79 && y > .23-(.79-x)*.65 && y < .23+(.79-x)*.65 {
			c = color.NRGBA{255, 255, 255, 255}
		}
	}
	return c
}
