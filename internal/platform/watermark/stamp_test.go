package watermark

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"testing"
)

func solid(w, h int, c color.Color) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func changed(t *testing.T, data []byte, base uint8) (area image.Rectangle, strongest int) {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			delta := int(r>>8) - int(base)
			if delta == 0 {
				continue
			}
			area = area.Union(image.Rect(x, y, x+1, y+1))
			if max(delta, -delta) > max(strongest, -strongest) {
				strongest = delta
			}
		}
	}
	return area, strongest
}

func TestStampIsFaintAndInsideTheMiddle(t *testing.T) {
	for name, tc := range map[string]struct {
		base uint8
		sign int
	}{"white on dark": {40, 1}, "black on light": {220, -1}} {
		t.Run(name, func(t *testing.T) {
			out, err := Stamp(solid(2000, 1500, color.Gray{tc.base}))
			if err != nil {
				t.Fatal(err)
			}
			area, strongest := changed(t, out, tc.base)
			if !area.In(image.Rect(300, 300, 1700, 1200)) || area.Min.Y < 750 {
				t.Errorf("mark at %v, want inside the middle and in its lower half", area)
			}
			if d := strongest * tc.sign; d < 15 || d > 26 {
				t.Errorf("strongest change %d, want about 10%% opacity", strongest)
			}
			if area.Dy() > 34 || area.Dx() < 200 || area.Dx() > 320 {
				t.Errorf("mark size %dx%d, want logo plus domain at 1.2%% of the width", area.Dx(), area.Dy())
			}
		})
	}
}

func TestStampDrawsTheLogoBeforeTheText(t *testing.T) {
	out, err := Stamp(solid(2000, 1500, color.Gray{40}))
	if err != nil {
		t.Fatal(err)
	}
	area, _ := changed(t, out, 40)
	img, _ := png.Decode(bytes.NewReader(out))
	gap := false
	for x := area.Min.X + 24; x < area.Min.X+40; x++ {
		blank := true
		for y := area.Min.Y; y < area.Max.Y; y++ {
			if r, _, _, _ := img.At(x, y).RGBA(); r>>8 != 40 {
				blank = false
			}
		}
		gap = gap || blank
	}
	if !gap {
		t.Error("want a small gap between the logo and the text")
	}
}

func TestStampKeepsGIFAndRejectsGarbage(t *testing.T) {
	var buf bytes.Buffer
	if err := gif.Encode(&buf, image.NewGray(image.Rect(0, 0, 400, 300)), nil); err != nil {
		t.Fatal(err)
	}
	if out, err := Stamp(buf.Bytes()); err != nil || !bytes.Equal(out, buf.Bytes()) {
		t.Errorf("gif changed or failed: %v", err)
	}
	if _, err := Stamp([]byte("not an image")); err == nil {
		t.Error("want an error for unreadable data")
	}
}
