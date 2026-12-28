package watermark

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"

	"github.com/kovidgoyal/imaging"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/u-huey/elc-go/internal/platform/media"
)

const (
	domainText  = "dienmayelc.com.vn"
	sizeRatio   = 0.012
	minSize     = 13
	alpha       = 26
	webpQuality = 85
	jpegQuality = 90
)

//go:embed mark.png
var markPNG []byte

func Stamp(data []byte) ([]byte, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("watermark: %w", err)
	}
	if format == "gif" {
		return data, nil
	}
	src, err := imaging.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("watermark: %w", err)
	}
	img := imaging.Clone(src)
	mask, err := label(img.Bounds().Dx())
	if err != nil {
		return nil, fmt.Errorf("watermark: %w", err)
	}
	spot, light, ok := quietSpot(img, mask.Bounds().Size())
	if !ok {
		return data, nil
	}
	ink := color.NRGBA{255, 255, 255, alpha}
	if light {
		ink = color.NRGBA{0, 0, 0, alpha}
	}
	draw.DrawMask(img, mask.Bounds().Add(spot), image.NewUniform(ink), image.Point{}, mask, image.Point{}, draw.Over)
	return encode(img, format)
}

func label(imageWidth int) (*image.Alpha, error) {
	size := max(minSize, int(math.Round(float64(imageWidth)*sizeRatio)))
	parsed, err := opentype.Parse(gomedium.TTF)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: float64(size), DPI: 72})
	if err != nil {
		return nil, err
	}
	defer face.Close()
	logo, err := png.Decode(bytes.NewReader(markPNG))
	if err != nil {
		return nil, err
	}
	mark := imaging.Resize(logo, 0, size, imaging.Lanczos)
	textLeft := mark.Bounds().Dx() + int(math.Round(float64(size)*0.35))
	height := int(math.Ceil(float64(size) * 1.4))
	out := image.NewAlpha(image.Rect(0, 0, textLeft+font.MeasureString(face, domainText).Ceil(), height))
	draw.Draw(out, mark.Bounds().Add(image.Pt(0, (height-size)/2)), mark, image.Point{}, draw.Src)
	metrics := face.Metrics()
	baseline := (fixed.I(height) + metrics.Ascent - metrics.Descent) / 2
	drawer := font.Drawer{Dst: out, Src: image.Opaque, Face: face, Dot: fixed.Point26_6{X: fixed.I(textLeft), Y: baseline}}
	drawer.DrawString(domainText)
	return out, nil
}

func quietSpot(img *image.NRGBA, box image.Point) (spot image.Point, light, ok bool) {
	width, height := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	best := math.Inf(1)
	stepX, stepY := (box.X+5)/6, (box.Y+1)/2
	for y := int(math.Round(height * 0.2)); float64(y) < height*0.8-float64(box.Y); y += stepY {
		for x := int(math.Round(width * 0.15)); float64(x) < width*0.85-float64(box.X); x += stepX {
			mean, deviation := luminance(img, image.Rectangle{image.Pt(x, y), image.Pt(x+box.X, y+box.Y)})
			if score := deviation + (1-float64(y)/height)*4; score < best {
				best, spot, light, ok = score, image.Pt(x, y), mean > 140, true
			}
		}
	}
	return spot, light, ok
}

func luminance(img *image.NRGBA, area image.Rectangle) (mean, deviation float64) {
	var sum, squares, count float64
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x += 4 {
			c := img.NRGBAAt(x, y)
			l := 0.21*float64(c.R) + 0.72*float64(c.G) + 0.07*float64(c.B)
			sum, squares, count = sum+l, squares+l*l, count+1
		}
	}
	mean = sum / count
	return mean, math.Sqrt(max(0, squares/count-mean*mean))
}

func encode(img image.Image, format string) ([]byte, error) {
	var buf bytes.Buffer
	if format == "jpeg" {
		err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality})
		return buf.Bytes(), err
	}
	if err := png.Encode(&buf, img); err != nil || format == "png" {
		return buf.Bytes(), err
	}
	return media.EncodeWebP(buf.Bytes(), webpQuality)
}
