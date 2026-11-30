// Package privacy validates every frame and can pixelate it before it is stored.
//
// The pixelation is off by default (block 0): bmatraffic frames are about
// 352x288, too small to read faces or plates. Set a block of 2 or more to
// pixelate the whole frame, which keeps traffic density, the road surface
// and standing water visible. Either way the bytes must decode as an image,
// so an error page is never stored as a frame.
package privacy

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // some cameras may answer with PNG
)

// ErrInvalidImage means the upstream bytes do not decode as an image.
var ErrInvalidImage = errors.New("not a decodable image")

// Result is a filtered JPEG and what was done to it.
type Result struct {
	JPEG          []byte
	Width, Height int
	Description   string
}

// Mosaic averages each block x block tile into one colour.
func Mosaic(src image.Image, block int) (*image.RGBA, error) {
	if block < 2 {
		return nil, fmt.Errorf("mosaic block must be at least 2, got %d", block)
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y0 := b.Min.Y; y0 < b.Max.Y; y0 += block {
		for x0 := b.Min.X; x0 < b.Max.X; x0 += block {
			y1, x1 := min(y0+block, b.Max.Y), min(x0+block, b.Max.X)
			var r, g, bl, n uint64
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					cr, cg, cb, _ := src.At(x, y).RGBA()
					r, g, bl, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), n+1
				}
			}
			c := color.RGBA{uint8(r / n >> 8), uint8(g / n >> 8), uint8(bl / n >> 8), 255}
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					dst.SetRGBA(x-b.Min.X, y-b.Min.Y, c)
				}
			}
		}
	}
	return dst, nil
}

// Filter checks that raw is a real image and, when block >= 2, pixelates it.
// block 0 keeps the original frame unchanged (only validated).
func Filter(raw []byte, block int) (Result, error) {
	if len(raw) == 0 {
		return Result{}, fmt.Errorf("%w: empty response", ErrInvalidImage)
	}
	if block == 0 {
		cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
		if err != nil {
			return Result{}, fmt.Errorf("%w: %v", ErrInvalidImage, err)
		}
		if cfg.Width == 0 || cfg.Height == 0 {
			return Result{}, fmt.Errorf("%w: zero-size image", ErrInvalidImage)
		}
		if format != "jpeg" { // frames are stored as .jpg
			img, _, err := image.Decode(bytes.NewReader(raw))
			if err != nil {
				return Result{}, fmt.Errorf("%w: %v", ErrInvalidImage, err)
			}
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
				return Result{}, fmt.Errorf("encode frame: %w", err)
			}
			raw = buf.Bytes()
		}
		return Result{JPEG: raw, Width: cfg.Width, Height: cfg.Height, Description: Describe(0)}, nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrInvalidImage, err)
	}
	if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
		return Result{}, fmt.Errorf("%w: zero-size image", ErrInvalidImage)
	}
	out, err := Mosaic(img, block)
	if err != nil {
		return Result{}, err
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 85}); err != nil {
		return Result{}, fmt.Errorf("encode filtered frame: %w", err)
	}
	return Result{
		JPEG:        buf.Bytes(),
		Width:       out.Bounds().Dx(),
		Height:      out.Bounds().Dy(),
		Description: Describe(block),
	}, nil
}

// Describe says what Filter does for a block size.
func Describe(block int) string {
	if block == 0 {
		return "none: original camera frame"
	}
	return fmt.Sprintf("mosaic block=%dpx, original frame discarded", block)
}

// ValidBlock reports whether block is a usable setting: 0 (off) or at least 2.
func ValidBlock(block int) bool { return block == 0 || block >= 2 }
