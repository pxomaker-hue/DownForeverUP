package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

//go:embed assets/foreverup-wordmark.png
var wordmarkPNG []byte

func loadWordmark(background uintptr) bitmapArt {
	logo, err := png.Decode(bytes.NewReader(wordmarkPNG))
	if err != nil {
		return bitmapArt{}
	}

	// Use the artwork bounds so the PNG's transparent canvas margin doesn't shrink the title.
	canvas := logo.Bounds()
	bounds := image.Rectangle{Min: canvas.Max, Max: canvas.Min}
	for y := canvas.Min.Y; y < canvas.Max.Y; y++ {
		for x := canvas.Min.X; x < canvas.Max.X; x++ {
			_, _, _, alpha := logo.At(x, y).RGBA()
			if alpha >= 0x0808 {
				bounds.Min.X = min(bounds.Min.X, x)
				bounds.Min.Y = min(bounds.Min.Y, y)
				bounds.Max.X = max(bounds.Max.X, x+1)
				bounds.Max.Y = max(bounds.Max.Y, y+1)
			}
		}
	}
	if bounds.Empty() {
		return bitmapArt{}
	}

	// Composite onto the title control's background before presenting the bitmap with GDI.
	surface := image.NewRGBA(bounds)
	paper := color.RGBA{R: byte(background), G: byte(background >> 8), B: byte(background >> 16), A: 255}
	draw.Draw(surface, bounds, image.NewUniform(paper), image.Point{}, draw.Src)
	draw.Draw(surface, bounds, logo, bounds.Min, draw.Over)
	for i := 0; i < len(surface.Pix); i += 4 {
		surface.Pix[i], surface.Pix[i+2] = surface.Pix[i+2], surface.Pix[i] // DIB uses BGR byte order.
	}
	return bitmapArt{
		header: bitmapHeader{size: 40, width: int32(bounds.Dx()), height: -int32(bounds.Dy()), planes: 1, bits: 32},
		pixels: surface.Pix,
	}
}

func (a bitmapArt) drawWordmark(dc uintptr, area rectangle) {
	sourceWidth, sourceHeight := a.header.width, -a.header.height
	width := min(area.right-area.left, sourceWidth*(area.bottom-area.top)/sourceHeight)
	height := width * sourceHeight / sourceWidth
	a.draw(dc, area.left, (area.top+area.bottom-height)/2, width, height)
}
