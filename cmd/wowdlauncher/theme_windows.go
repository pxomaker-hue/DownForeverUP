package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"strings"
	"unsafe"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
)

const (
	toneBackground = iota
	tonePanel
	toneField
	toneOutline
	toneText
	toneMuted
	toneAccent
	toneAccentText
	tonePressed
	toneInk
	toneShine
	toneButton
	toneTitleShadow
	toneCaption
	toneCount
)

type theme struct {
	colors, brushes [toneCount]uintptr
	contrast        bool
	art, wordmark   bitmapArt
}

type fieldFrame struct {
	control uintptr
	area    rectangle
}

var defaultColors = [toneCount]uintptr{
	toneBackground:  0x181119,
	tonePanel:       0x2B1B29,
	toneField:       0x2A1927,
	toneOutline:     0x896BA8,
	toneText:        0xE5F4FF,
	toneMuted:       0xCAB7D0,
	toneAccent:      0x3A8AFF,
	toneAccentText:  0x180E22,
	tonePressed:     0x3973EF,
	toneInk:         0x100A12,
	toneShine:       0x8DD8FF,
	toneButton:      0x3D2540,
	toneTitleShadow: 0x2D4D85,
	toneCaption:     0xC0EAFE,
}

func editionColors(rgb uintptr) [toneCount]uintptr {
	c := defaultColors
	if rgb == 0 {
		return c
	}
	accent := (rgb&0xFF)<<16 | rgb&0xFF00 | (rgb>>16)&0xFF
	c[toneAccent] = accent
	c[tonePanel] = mixColors(c[toneBackground], accent, 10)
	c[toneField] = mixColors(c[toneBackground], accent, 8)
	c[toneButton] = mixColors(c[toneBackground], accent, 15)
	c[toneOutline] = mixColors(c[toneBackground], accent, 70)
	c[toneShine] = mixColors(accent, 0xFFFFFF, 37)
	c[tonePressed] = mixColors(accent, c[toneInk], 10)
	c[toneTitleShadow] = mixColors(c[toneInk], accent, 36)
	c[toneCaption] = mixColors(accent, 0xFFFFFF, 65)
	return c
}

func mixColors(from, to uintptr, percent uintptr) uintptr {
	var color uintptr
	for _, shift := range [...]uint{0, 8, 16} {
		a, b := from>>shift&255, to>>shift&255
		color |= ((a*(100-percent) + b*percent) / 100) << shift
	}
	return color
}

func newTheme() theme {
	contrast := struct {
		size, flags uint32
		scheme      uintptr
	}{}
	contrast.size = uint32(unsafe.Sizeof(contrast))
	systemParams.Call(0x42, uintptr(contrast.size), uintptr(unsafe.Pointer(&contrast)), 0) // SPI_GETHIGHCONTRAST
	t := theme{colors: defaultColors, contrast: contrast.flags&1 != 0}
	if t.contrast {
		for i, color := range [toneCount]uintptr{5, 5, 5, 8, 8, 8, 13, 14, 13, 8, 13, 5, 8, 5} {
			t.colors[i], _, _ = systemColor.Call(color)
		}
	} else {
		t.art = loadBanner(t.colors[toneBackground])
		t.wordmark = loadWordmark(t.colors[toneBackground])
	}
	for i, color := range t.colors {
		t.brushes[i], _, _ = createBrush.Call(color)
	}
	return t
}

func (ui *window) applyEditionColor() {
	if ui.theme.contrast {
		return
	}
	for tone, color := range editionColors(ui.visibleEditions[ui.editionIndex].accent) {
		if color == ui.theme.colors[tone] {
			continue
		}
		if brush, _, _ := createBrush.Call(color); brush != 0 {
			deleteObject.Call(ui.theme.brushes[tone])
			ui.theme.brushes[tone], ui.theme.colors[tone] = brush, color
		}
	}
	send(ui.progress, pbmSetBarColor, 0, ui.theme.colors[toneAccent])
	send(ui.progress, pbmSetBkColor, 0, ui.theme.colors[toneField])
}

func (ui *window) paint(dc uintptr, width, height int32) {
	t := ui.theme
	background := rectangle{right: width, bottom: height}
	fillRect.Call(dc, uintptr(unsafe.Pointer(&background)), t.brushes[toneBackground])
	if !t.contrast {
		t.art.drawBanner(dc, width, int32(ui.px(ui.footerTop)), int32(ui.px(ui.artLeft)))
		ui.paintCut(dc, ui.titleRule, int32(ui.px(6)), toneAccent)
		mark := ui.titleRule
		mark.left = mark.right + int32(ui.px(7))
		mark.right = mark.left + int32(ui.px(18))
		ui.paintCut(dc, mark, int32(ui.px(6)), toneShine)
		ui.paintHalftone(dc, point{mark.right + int32(ui.px(11)), mark.top - int32(ui.px(4))})
	}
	if ui.footerTop > 0 {
		top := int32(ui.px(ui.footerTop))
		footer := rectangle{0, top, width, height}
		line := rectangle{0, top, width, top + int32(ui.px(2))}
		fillRect.Call(dc, uintptr(unsafe.Pointer(&footer)), t.brushes[tonePanel])
		fillRect.Call(dc, uintptr(unsafe.Pointer(&line)), t.brushes[toneOutline])
	}
	ui.paintFieldFrames(dc)
}

func (ui *window) paintFieldFrames(dc uintptr) {
	focus, _, _ := getFocus.Call()
	for _, field := range ui.fields {
		area := field.area
		outline := toneOutline
		if focus == field.control {
			outline = toneShine
		}
		ui.paintCut(dc, area, int32(ui.px(6)), outline)
		ui.paintCut(dc, area.inset(int32(ui.px(2))), int32(ui.px(4)), toneInk)
		ui.paintCut(dc, area.inset(int32(ui.px(4))), int32(ui.px(2)), toneField)
	}
}

func (ui *window) controlColor(dc, control uintptr, msg uint32) uintptr {
	t := ui.theme
	foreground, background := toneText, toneBackground
	switch control {
	case ui.buildLabel, ui.languageLabel, ui.destinationLabel, ui.diskEstimate:
		if !t.contrast {
			foreground = toneShine
		}
	case ui.note, ui.sourceLabel, ui.status:
		foreground = toneMuted
	case ui.journal, ui.result, ui.destination, ui.source:
		background = toneField
	case ui.resultLabel, ui.interfaceLabel:
		background = tonePanel
	}
	if msg == wmColorList {
		background = toneField
	}
	setTextColor.Call(dc, t.colors[foreground])
	setBkColor.Call(dc, t.colors[background])
	return t.brushes[background]
}

func (ui *window) drawControl(item drawItem) bool {
	const selected, disabled, focused, noAccelerator = 1, 4, 16, 0x100
	active := item.state&disabled == 0
	area := item.area
	switch item.class {
	case 3: // ODT_COMBOBOX
		if item.item == ^uint32(0) {
			return true
		}
		ink, surface := toneText, toneField
		// ODS_COMBOBOXEDIT marks the closed combo. Keep its dark field fill,
		// reserving the active highlight for rows in the open list.
		if active && item.state&selected != 0 && item.state&0x1000 == 0 {
			ink, surface = toneAccentText, toneAccent
		}
		if !active {
			ink = toneMuted
		}
		ui.paintFill(item.dc, area, surface)
		area.left += int32(ui.px(9))
		ui.paintCaption(item.dc, area, ui.comboCaption(uintptr(item.id), int(item.item)), ui.fonts[fontBody], ink,
			drawNoPrefix|drawMiddle|drawSingleLine)
	case 4: // ODT_BUTTON
		paintBuffered(item.dc, item.area, func(buffer uintptr, bounds rectangle) {
			item.dc, item.area = buffer, bounds
			ui.paintButton(item, active, item.state&selected != 0, item.state&focused != 0, item.state&noAccelerator != 0)
		})
	default:
		return false
	}
	return true
}

func (ui *window) comboCaption(id uintptr, index int) string {
	if id == idBuild && index >= 0 && index < len(ui.builds) {
		return ui.builds[index].Version
	}
	if id == idLanguage {
		if index == 0 {
			return ui.lang.Format(textAutomaticGameLanguage, gameLanguages[ui.lang].locale)
		}
		if index > 0 && index <= len(gameLanguages) {
			return gameLanguages[index-1].label
		}
	}
	if id == idInterfaceLanguage && index >= 0 && index < int(localize.Count) {
		return localize.Language(index).Name()
	}
	return ""
}

func (ui *window) paintWindowButton(hwnd, dc uintptr, area rectangle) {
	id, _, _ := getControlID.Call(hwnd)
	enabled, _, _ := isWindowEnabled.Call(hwnd)
	const bmGetState, pushed = 0x00F2, 0x0004
	const wmQueryUIState, hideAccel = 0x0129, 0x0002
	ui.paintButton(drawItem{id: uint32(id), window: hwnd, dc: dc, area: area}, enabled != 0,
		send(hwnd, bmGetState, 0, 0)&pushed != 0, hasFocus(hwnd), send(hwnd, wmQueryUIState, 0, 0)&hideAccel != 0)
}

func (ui *window) paintButton(item drawItem, active, pressed, focused, hideAccelerator bool) {
	ink, surface, rim, background := toneText, toneButton, toneOutline, toneBackground
	font, caption := ui.fonts[fontButton], textOf(item.window)
	if item.id == idToggleJournal || item.id == idCopy {
		background = tonePanel
	}
	if item.id == idInstall {
		font, caption = ui.fonts[fontDisplay], strings.ToUpper(caption)
		if active {
			ui.paintInstallBurst(item.dc, item.area, caption, pressed, focused, hideAccelerator)
			return
		}
	}
	if !active {
		ink, surface, rim = toneMuted, tonePanel, toneOutline
	}
	if focused && active {
		rim = toneShine
	}
	ui.paintFill(item.dc, item.area, background)
	face := ui.paintSlab(item.dc, item.area, surface, rim, active && pressed)
	if focused && active {
		inner := face.inset(int32(ui.px(4)))
		frameRect.Call(item.dc, uintptr(unsafe.Pointer(&inner)), ui.theme.brushes[ink])
	}
	if item.id == idToggleJournal {
		icon := face.inset(int32(ui.px(5)))
		icon.left = icon.right - int32(ui.px(19))
		ui.paintChevron(item.dc, icon, ui.journalOpen, toneShine)
		face.right = icon.left
	}
	flags := uintptr(drawCenter | drawMiddle | drawSingleLine)
	if hideAccelerator {
		flags |= drawHidePrefix
	}
	ui.paintCaption(item.dc, face, caption, font, ink, flags)
}

//go:embed assets/gate.png
var bannerPNG []byte

// bitmapHeader is a 32-bit top-down Windows DIB with no color table.
type bitmapHeader struct {
	size          uint32
	width, height int32
	planes, bits  uint16
	reserved      [6]uint32
}

type bitmapArt struct {
	header bitmapHeader
	pixels []byte
}

func loadBanner(background uintptr) bitmapArt {
	img, err := png.Decode(bytes.NewReader(bannerPNG))
	if err != nil {
		return bitmapArt{}
	}
	bounds := img.Bounds()
	width := bounds.Dx() * 53 / 100
	height := bounds.Dy()
	left := bounds.Max.X - width
	pixels := make([]byte, width*height*4)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(left+x, bounds.Min.Y+y).RGBA()
			leftFade := 255 * x / max(1, width/4)
			topFade := 255 * y / max(1, height/11)
			bottomFade := 255 * (height - 1 - y) / max(1, height/6)
			opacity := min(255, leftFade, topFade, bottomFade)
			pos := (y*width + x) * 4
			for i, channel := range [3]uint32{b, g, r} {
				base := int(background>>uint(8*(2-i))) & 255
				pixels[pos+i] = byte((int(channel>>8)*opacity + base*(255-opacity)) / 255)
			}
		}
	}
	return bitmapArt{bitmapHeader{size: 40, width: int32(width), height: -int32(height), planes: 1, bits: 32}, pixels}
}

func (a bitmapArt) drawBanner(dc uintptr, width, height, left int32) {
	if len(a.pixels) == 0 || width <= left || height < 1 {
		return
	}
	artWidth := min(width-left, a.header.width*height/-a.header.height)
	artHeight := artWidth * -a.header.height / a.header.width
	a.draw(dc, width-artWidth, (height-artHeight)/2, artWidth, artHeight)
}

func (a bitmapArt) draw(dc uintptr, x, y, width, height int32) {
	mode, _, _ := setStretchMode.Call(dc, 4) // HALFTONE
	stretchDIBits.Call(dc, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, uintptr(a.header.width), uintptr(-a.header.height),
		uintptr(unsafe.Pointer(&a.pixels[0])), uintptr(unsafe.Pointer(&a.header)), 0, 0x00CC0020) // DIB_RGB_COLORS, SRCCOPY
	setStretchMode.Call(dc, mode)
}
