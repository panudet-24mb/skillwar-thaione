package privacy

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
)

// Shrink returns a JPEG whose longer side is at most maxSide pixels.
// Frames already small enough are returned unchanged. A local vision model
// spends time per pixel, so frames sent to it are kept small.
func Shrink(jpg []byte, maxSide int) ([]byte, int, int, error) {
	if maxSide < 16 {
		return nil, 0, 0, fmt.Errorf("max side must be at least 16, got %d", maxSide)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(jpg))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("%w: %v", ErrInvalidImage, err)
	}
	if cfg.Width <= maxSide && cfg.Height <= maxSide {
		return jpg, cfg.Width, cfg.Height, nil
	}
	src, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("%w: %v", ErrInvalidImage, err)
	}
	w, h := cfg.Width, cfg.Height
	nw, nh := maxSide, h*maxSide/w
	if h > w {
		nw, nh = w*maxSide/h, maxSide
	}
	nw, nh = max(nw, 1), max(nh, 1)
	dst := boxResize(src, nw, nh)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 85}); err != nil {
		return nil, 0, 0, fmt.Errorf("encode resized frame: %w", err)
	}
	return buf.Bytes(), nw, nh, nil
}

// boxResize averages the source pixels that fall inside each target pixel.
func boxResize(src image.Image, nw, nh int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		y0, y1 := y*h/nh, max((y+1)*h/nh, y*h/nh+1)
		for x := 0; x < nw; x++ {
			x0, x1 := x*w/nw, max((x+1)*w/nw, x*w/nw+1)
			var r, g, bl, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, _ := src.At(b.Min.X+sx, b.Min.Y+sy).RGBA()
					r, g, bl, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), n+1
				}
			}
			dst.SetRGBA(x, y, color.RGBA{uint8(r / n >> 8), uint8(g / n >> 8), uint8(bl / n >> 8), 255})
		}
	}
	return dst
}
