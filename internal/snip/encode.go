package snip

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"strings"
)

// The file formats of a snip.
const (
	FormatPNG  = "png"
	FormatJPEG = "jpeg"
)

// JPEGQuality is the quality of a JPEG file.
const JPEGQuality = 90

// FormatOf returns the format that goes with the name of a file: JPEG for
// a name that ends in .jpg or .jpeg, and PNG for every other name.
func FormatOf(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".jpe":
		return FormatJPEG
	}
	return FormatPNG
}

// Encode makes a file of a picture: a PNG file, or a JPEG file when the
// format is "jpeg". PNG keeps every pixel. JPEG is smaller and blurs text
// a little.
func Encode(img *image.RGBA, format string) ([]byte, error) {
	var buf bytes.Buffer
	var err error
	if format == FormatJPEG {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: JPEGQuality})
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DIB makes of a picture what the clipboard of Windows holds as CF_DIB: a
// header and the pixels, three bytes each with blue first, the rows from
// the bottom up and filled to a multiple of four bytes.
func DIB(img *image.RGBA) []byte {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	stride := (w*3 + 3) &^ 3
	const header = 40
	out := make([]byte, header+stride*h)
	le := binary.LittleEndian
	le.PutUint32(out[0:], header)
	le.PutUint32(out[4:], uint32(w))
	le.PutUint32(out[8:], uint32(h))
	le.PutUint16(out[12:], 1)  // planes
	le.PutUint16(out[14:], 24) // bits per pixel
	le.PutUint32(out[20:], uint32(stride*h))
	le.PutUint32(out[24:], 3780) // 96 dots per inch, in pixels per metre
	le.PutUint32(out[28:], 3780)
	for y := 0; y < h; y++ {
		src := img.Pix[img.PixOffset(img.Rect.Min.X, img.Rect.Min.Y+y):]
		dst := out[header+(h-1-y)*stride:]
		for x := 0; x < w; x++ {
			dst[x*3], dst[x*3+1], dst[x*3+2] = src[x*4+2], src[x*4+1], src[x*4]
		}
	}
	return out
}
