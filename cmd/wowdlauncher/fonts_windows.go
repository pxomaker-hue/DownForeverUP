package main

import (
	_ "embed"
	"unsafe"
)

const (
	fontBody = iota
	fontLabel
	fontTitle
	fontJournal
	fontTitleCompact
	fontDisplay
	fontDisplaySmall
	fontButton
	fontCount
)

//go:embed assets/fonts/Roboto-Regular.ttf
var robotoRegular []byte

//go:embed assets/fonts/Roboto-Medium.ttf
var robotoMedium []byte

//go:embed assets/fonts/Roboto-Bold.ttf
var robotoBold []byte

func (ui *window) createFonts() func() {
	// Memory fonts are private to this process and require no Windows font installation.
	resources := [...][]byte{robotoRegular, robotoMedium, robotoBold}
	var handles [len(resources)]uintptr
	loaded := true
	for i, data := range resources {
		var count uint32
		handles[i], _, _ = addMemoryFont.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&count)))
		loaded = loaded && handles[i] != 0 && count != 0
	}

	body, medium := "Segoe UI", "Segoe UI"
	if loaded {
		body, medium = "Roboto", "Roboto Medium" // The static medium face has its own legacy GDI family name.
	}
	specs := [fontCount]struct {
		face   string
		size   int
		weight uintptr
		italic uintptr
	}{
		fontBody:         {body, 16, 400, 0},
		fontLabel:        {body, 16, 700, 0},
		fontTitle:        {"Impact", 56, 700, 0},
		fontJournal:      {"Consolas", 14, 400, 0},
		fontTitleCompact: {"Impact", 47, 700, 0},
		fontDisplay:      {"Impact", 33, 700, 1},
		fontDisplaySmall: {"Impact", 23, 700, 1},
		fontButton:       {medium, 16, 500, 0},
	}
	for i, spec := range specs {
		ui.fonts[i], _, _ = createFont.Call(uintptr(-ui.px(spec.size)), 0, 0, 0, spec.weight, spec.italic, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16(spec.face))))
	}
	return func() {
		for _, handle := range ui.fonts {
			deleteObject.Call(handle)
		}
		for _, handle := range handles {
			if handle != 0 {
				removeMemoryFont.Call(handle)
			}
		}
	}
}
