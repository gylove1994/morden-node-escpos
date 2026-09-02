// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func init() {
	image.RegisterFormat("png", "png", png.Decode, png.DecodeConfig)
	image.RegisterFormat("jpeg", "jpeg", jpeg.Decode, jpeg.DecodeConfig)
	image.RegisterFormat("gif", "gif", gif.Decode, gif.DecodeConfig)
}

// Image is a 1-bit representation matching the TypeScript Image threshold:
// a pixel is "on" when alpha != 0 and r,g,b are all > 200.
type Image struct {
	width  int
	height int
	data   []bool
}

// RasterResult is the packed GS v 0 payload.
type RasterResult struct {
	Data   []byte
	Width  int
	Height int
}

// LoadImage reads a local path or http(s) URL.
func LoadImage(path string) (*Image, error) {
	var r io.ReadCloser
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		client := &http.Client{Timeout: 15 * time.Second}
		resp, err := client.Get(path)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode >= 400 {
			resp.Body.Close()
			return nil, fmt.Errorf("image url %s: HTTP %d", path, resp.StatusCode)
		}
		r = resp.Body
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		r = f
	}
	defer r.Close()
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	return imageFromGo(img), nil
}

func imageFromGo(src image.Image) *Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	data := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			// Convert from 16-bit to 8-bit.
			r8, g8, b8, a8 := uint8(r>>8), uint8(g>>8), uint8(bl>>8), uint8(a>>8)
			data[y*w+x] = a8 != 0 && r8 > 200 && g8 > 200 && b8 > 200
		}
	}
	return &Image{width: w, height: h, data: data}
}

// ToBitmap packs columns like the TypeScript Image.toBitmap.
func (img *Image) ToBitmap(density int) [][]byte {
	if density <= 0 {
		density = 24
	}
	c := density / 8
	n := (img.height + density - 1) / density
	result := make([][]byte, n)
	for y := 0; y < n; y++ {
		ld := []byte{}
		for x := 0; x < img.width; x++ {
			for b := 0; b < density; b++ {
				i := x*c + (b >> 3)
				for len(ld) <= i {
					ld = append(ld, 0)
				}
				l := y*density + b
				if l < img.height {
					if img.data[l*img.width+x] {
						ld[i] += 0x80 >> (b & 0x7)
					}
				}
			}
		}
		result[y] = ld
	}
	return result
}

// ToRaster packs rows like the TypeScript Image.toRaster.
func (img *Image) ToRaster() RasterResult {
	n := (img.width + 7) / 8
	out := make([]byte, img.height*n)
	for y := 0; y < img.height; y++ {
		for x := 0; x < n; x++ {
			for b := 0; b < 8; b++ {
				i := x*8 + b
				if i < img.width && img.data[y*img.width+i] {
					out[y*n+x] += 0x80 >> (b & 0x7)
				}
			}
		}
	}
	return RasterResult{Data: out, Width: n, Height: img.height}
}
