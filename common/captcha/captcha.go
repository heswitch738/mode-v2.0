package captcha

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"strings"
	"sync"
	"time"
)

type captchaItem struct {
	code     string
	expireAt time.Time
}

var (
	store   = make(map[string]captchaItem)
	mu      sync.RWMutex
	chars   = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	once    sync.Once
)

func init() {
	once.Do(func() {
		go func() {
			for {
				time.Sleep(5 * time.Minute)
				mu.Lock()
				now := time.Now()
				for k, v := range store {
					if now.After(v.expireAt) {
						delete(store, k)
					}
				}
				mu.Unlock()
			}
		}()
	})
}

func genCode(length int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var sb strings.Builder
	for i := 0; i < length; i++ {
		sb.WriteByte(chars[r.Intn(len(chars))])
	}
	return sb.String()
}

func genID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// Generate creates a new captcha, returns id and base64 image
func Generate() (id string, b64 string) {
	id = genID()
	code := genCode(4)

	mu.Lock()
	store[id] = captchaItem{code: code, expireAt: time.Now().Add(5 * time.Minute)}
	mu.Unlock()

	b64 = generateImage(code)
	return
}

// Verify checks if the captcha code is correct
func Verify(id, code string) bool {
	mu.Lock()
	defer mu.Unlock()

	item, ok := store[id]
	if !ok {
		return false
	}
	delete(store, id)

	if time.Now().After(item.expireAt) {
		return false
	}

	return strings.EqualFold(item.code, code)
}

func generateImage(code string) string {
	width, height := 120, 40
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// 背景色
	bg := color.RGBA{R: 240 + uint8(r.Intn(15)), G: 245 + uint8(r.Intn(10)), B: 240 + uint8(r.Intn(15)), A: 255}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, bg)
		}
	}

	// 干扰线
	for i := 0; i < 4; i++ {
		c := color.RGBA{R: uint8(r.Intn(200)), G: uint8(r.Intn(200)), B: uint8(r.Intn(200)), A: 255}
		x1, y1 := r.Intn(width), r.Intn(height)
		x2, y2 := r.Intn(width), r.Intn(height)
		drawLine(img, x1, y1, x2, y2, c)
	}

	// 干扰点
	for i := 0; i < 30; i++ {
		c := color.RGBA{R: uint8(r.Intn(200)), G: uint8(r.Intn(200)), B: uint8(r.Intn(200)), A: 255}
		img.Set(r.Intn(width), r.Intn(height), c)
	}

	// 文字
	startX := 10
	for i, ch := range code {
		x := startX + i*26
		y := 10 + r.Intn(8)
		c := color.RGBA{R: uint8(r.Intn(100)), G: uint8(r.Intn(100)), B: uint8(r.Intn(150)), A: 255}
		drawChar(img, x, y, byte(ch), c, r)
	}

	// 编码为 base64
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 int, c color.RGBA) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx, sy := 1, 1
	if x1 >= x2 {
		sx = -1
	}
	if y1 >= y2 {
		sy = -1
	}
	err := dx - dy
	for {
		if x1 >= 0 && x1 < img.Bounds().Dx() && y1 >= 0 && y1 < img.Bounds().Dy() {
			img.Set(x1, y1, c)
		}
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func drawChar(img *image.RGBA, x, y int, ch byte, c color.RGBA, r *rand.Rand) {
	fonts := map[byte][]string{
		'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
		'B': {"11110", "10001", "11110", "10001", "10001", "10001", "11110"},
		'C': {"01110", "10001", "10000", "10000", "10000", "10001", "01110"},
		'D': {"11110", "10001", "10001", "10001", "10001", "10001", "11110"},
		'E': {"11111", "10000", "11110", "10000", "10000", "10000", "11111"},
		'F': {"11111", "10000", "11110", "10000", "10000", "10000", "10000"},
		'G': {"01110", "10001", "10000", "10111", "10001", "10001", "01110"},
		'H': {"10001", "10001", "10001", "11111", "10001", "10001", "10001"},
		'J': {"00111", "00010", "00010", "00010", "00010", "10010", "01100"},
		'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
		'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
		'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
		'N': {"10001", "11001", "10101", "10011", "10001", "10001", "10001"},
		'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
		'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"},
		'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
		'S': {"01110", "10001", "10000", "01110", "00001", "10001", "01110"},
		'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
		'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
		'V': {"10001", "10001", "10001", "10001", "01010", "01010", "00100"},
		'W': {"10001", "10001", "10001", "10101", "10101", "11011", "10001"},
		'X': {"10001", "10001", "01010", "00100", "01010", "10001", "10001"},
		'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
		'Z': {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
		'2': {"01110", "10001", "00001", "00110", "01000", "10000", "11111"},
		'3': {"01110", "10001", "00001", "00110", "00001", "10001", "01110"},
		'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
		'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
		'6': {"01110", "10000", "11110", "10001", "10001", "10001", "01110"},
		'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
		'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
		'9': {"01110", "10001", "10001", "01111", "00001", "00001", "01110"},
		'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	}

	lines, ok := fonts[ch]
	if !ok {
		return
	}

	scale := 3 + r.Intn(2)
	offsetY := r.Intn(4) - 2

	for row, line := range lines {
		for col, c2 := range line {
			if c2 == '1' {
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						px := x + col*scale + dx
						py := y + row*scale + dy + offsetY
						if px >= 0 && px < img.Bounds().Dx() && py >= 0 && py < img.Bounds().Dy() {
							img.Set(px, py, c)
						}
					}
				}
			}
		}
	}
}
