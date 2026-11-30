package privacy

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func checker(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if (x+y)%2 == 0 {
				img.Set(x, y, color.White)
			} else {
				img.Set(x, y, color.Black)
			}
		}
	}
	return img
}

func TestMosaicAveragesEachBlock(t *testing.T) {
	out, err := Mosaic(checker(8, 8), 4)
	if err != nil {
		t.Fatal(err)
	}
	// A 4x4 black/white checker averages to mid grey, and every pixel in the block is equal.
	first := out.RGBAAt(0, 0)
	if first.R < 120 || first.R > 135 {
		t.Fatalf("block colour = %v, want mid grey", first)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if out.RGBAAt(x, y) != first {
				t.Fatalf("pixel %d,%d differs inside one block", x, y)
			}
		}
	}
}

func TestMosaicHandlesEdgeBlocks(t *testing.T) {
	out, err := Mosaic(checker(10, 7), 4)
	if err != nil {
		t.Fatal(err)
	}
	if out.Bounds().Dx() != 10 || out.Bounds().Dy() != 7 {
		t.Fatalf("size changed to %v", out.Bounds())
	}
}

func TestMosaicRejectsBlockBelowTwo(t *testing.T) {
	if _, err := Mosaic(checker(4, 4), 1); err == nil {
		t.Fatal("block 1 would leave the frame raw; want an error")
	}
	if ValidBlock(1) || !ValidBlock(0) || !ValidBlock(2) {
		t.Fatal("ValidBlock must accept 0 and 2+, refuse 1")
	}
}

func TestFilterOffKeepsOriginalJPEG(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, checker(20, 10), nil); err != nil {
		t.Fatal(err)
	}
	res, err := Filter(buf.Bytes(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(res.JPEG, buf.Bytes()) || res.Width != 20 || res.Height != 10 {
		t.Fatalf("block 0 must keep the original bytes, got %d bytes %dx%d", len(res.JPEG), res.Width, res.Height)
	}
	if _, err := Filter([]byte("<html>offline</html>"), 0); !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("block 0 must still refuse non-images, err = %v", err)
	}
}

func TestFilterOffConvertsPNG(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, checker(6, 6)); err != nil {
		t.Fatal(err)
	}
	res, err := Filter(buf.Bytes(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(res.JPEG)); err != nil {
		t.Fatalf("PNG must be stored as JPEG: %v", err)
	}
}

func TestFilterRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, checker(32, 24), nil); err != nil {
		t.Fatal(err)
	}
	res, err := Filter(buf.Bytes(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if res.Width != 32 || res.Height != 24 || len(res.JPEG) == 0 {
		t.Fatalf("unexpected result %dx%d %d bytes", res.Width, res.Height, len(res.JPEG))
	}
	if _, err := jpeg.Decode(bytes.NewReader(res.JPEG)); err != nil {
		t.Fatalf("output is not a JPEG: %v", err)
	}
}

func TestFilterRejectsBadInput(t *testing.T) {
	for name, in := range map[string][]byte{"empty": nil, "html": []byte("<html>error</html>")} {
		if _, err := Filter(in, 4); !errors.Is(err, ErrInvalidImage) {
			t.Errorf("%s: err = %v, want ErrInvalidImage", name, err)
		}
	}
}
