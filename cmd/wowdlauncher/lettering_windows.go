package main

import "github.com/buildthehomelab/wow-everlake-launcher/internal/localize"

type installStatus uint8

const (
	statusIdle installStatus = iota
	statusWorking
	statusSuccess
	statusError
	statusStopped
)

func (ui *window) setStatus(kind installStatus, message localize.Text, args ...any) {
	ui.statusKind = kind
	ui.statusText, ui.statusArgs = message, args
	ui.refreshStatus()
}

func (ui *window) refreshStatus() {
	build, _ := ui.choice()
	if ui.statusKind == statusIdle && !build.Installable() {
		ui.visibility(ui.status, false)
		return
	}
	setText(ui.status, ui.lang.Format(ui.statusText, ui.statusArgs...))
	ui.visibility(ui.status, true)
}

func (r rectangle) shift(x, y int32) rectangle {
	return rectangle{r.left + x, r.top + y, r.right + x, r.bottom + y}
}

func (ui *window) paintLettering(dc uintptr, area rectangle, caption string, font, flags uintptr, depth int32) {
	stroke := max(1, depth/2)
	ui.paintCaption(dc, area.shift(depth, depth), caption, font, toneTitleShadow, flags)
	for _, direction := range [...]point{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
		ui.paintCaption(dc, area.shift(direction.x*stroke, direction.y*stroke), caption, font, toneInk, flags)
	}
	ui.paintCaption(dc, area, caption, font, toneText, flags)
}

func (ui *window) paintInstallBurst(dc uintptr, bounds rectangle, caption string, pressed, focused, hideAccelerator bool) {
	drop := int32(ui.px(4))
	face := rectangle{bounds.left, bounds.top, bounds.right - drop, bounds.bottom - drop}
	ui.paintFill(dc, bounds, toneBackground)
	ui.paintBurst(dc, face.shift(drop, drop), toneInk)
	surface := toneAccent
	if pressed {
		face = face.shift(drop/2, drop/2)
		surface = tonePressed
	}
	ui.paintBurst(dc, face, toneShine)
	ui.paintBurst(dc, face.inset(int32(ui.px(2))), toneInk)
	radius := int32(ui.px(4))
	if focused {
		ui.paintBurst(dc, face.inset(radius), toneCaption)
		radius += int32(ui.px(2))
	}
	ui.paintBurst(dc, face.inset(radius), surface)
	ui.paintSpeedLines(dc, face)
	flags := uintptr(drawCenter | drawMiddle | drawSingleLine)
	if hideAccelerator {
		flags |= drawHidePrefix
	}
	ui.paintLettering(dc, face, caption, ui.fonts[fontDisplay], flags, drop)
}

func (ui *window) paintBurst(dc uintptr, area rectangle, color int) {
	w, h := area.right-area.left, area.bottom-area.top
	if w <= 0 || h <= 0 {
		return
	}
	var edges = [...]point{
		{0, 63}, {4, 49}, {1, 23}, {9, 24}, {12, 2}, {22, 10},
		{71, 8}, {79, 0}, {84, 13}, {96, 8}, {95, 32}, {100, 39},
		{96, 61}, {98, 83}, {90, 86}, {88, 100}, {74, 92},
		{23, 93}, {11, 100}, {8, 81}, {1, 80},
	}
	for i, edge := range edges {
		edges[i] = point{area.left + w*edge.x/100, area.top + h*edge.y/100}
	}
	ui.paintPolygon(dc, edges[:], color)
}

func (ui *window) paintSpeedLines(dc uintptr, face rectangle) {
	center := (face.top + face.bottom) / 2
	span := min(int32(ui.px(28)), (face.right-face.left)/11)
	for _, direction := range []int32{1, -1} {
		x := face.left + int32(ui.px(26))
		if direction < 0 {
			x = face.right - int32(ui.px(26))
		}
		upper := center - int32(ui.px(7))
		lower := center + int32(ui.px(8))
		ui.paintPolygon(dc, []point{{x, upper - 3}, {x + direction*span, upper + 2}, {x, upper + 2}}, toneInk)
		ui.paintPolygon(dc, []point{{x, lower}, {x + direction*span*3/4, lower - 2}, {x, lower + 4}}, toneShine)
	}
}

func (ui *window) paintHalftone(dc uintptr, origin point) {
	pen, _, _ := stockObject.Call(8) // NULL_PEN
	oldPen, _, _ := selectObject.Call(dc, pen)
	oldBrush, _, _ := selectObject.Call(dc, ui.theme.brushes[toneTitleShadow])
	step := int32(ui.px(8))
	for row := int32(0); row < 3; row++ {
		for col := int32(0); col < 11-row; col++ {
			x, y := origin.x+col*step+row*step/2, origin.y+row*step
			size := int32(ui.px(5)) - col/3 - row/2
			fillEllipse.Call(dc, uintptr(x), uintptr(y), uintptr(x+size), uintptr(y+size))
		}
	}
	selectObject.Call(dc, oldBrush)
	selectObject.Call(dc, oldPen)
}

func (ui *window) paintStatus(hwnd, dc uintptr, area rectangle) {
	var exclamation string
	switch ui.statusKind {
	case statusWorking:
		exclamation = ui.lang.String(textWorkingBadge)
	case statusSuccess:
		exclamation = ui.lang.String(textSuccessBadge)
	case statusError:
		exclamation = ui.lang.String(textErrorBadge)
	case statusStopped:
		exclamation = ui.lang.String(textStoppedBadge)
	}
	off := int32(ui.px(3))
	box := rectangle{area.left + int32(ui.px(10)), area.top, area.right - off, area.bottom - off}
	ui.paintCut(dc, box.shift(off, off), int32(ui.px(6)), toneTitleShadow)
	ui.paintCut(dc, box, int32(ui.px(6)), toneInk)
	inner := box.inset(int32(ui.px(2)))
	middle := (box.top + box.bottom) / 2
	ui.paintCut(dc, inner, int32(ui.px(4)), toneCaption)
	ui.paintPolygon(dc, []point{{inner.left + 2, middle - 5}, {inner.left + 2, middle + 6}, {area.left + 2, middle + 6}}, toneCaption)
	text := rectangle{inner.left + int32(ui.px(12)), inner.top + int32(ui.px(3)), inner.right - int32(ui.px(8)), inner.bottom}
	if exclamation == "" {
		ui.paintCaption(dc, text, textOf(hwnd), ui.fonts[fontLabel], toneAccentText, drawNoPrefix|drawMiddle|drawSingleLine)
		return
	}
	badge := rectangle{inner.left + int32(ui.px(3)), inner.top + 2, inner.left + int32(ui.px(91)), inner.bottom - 2}
	ui.paintBurst(dc, badge, toneAccent)
	ui.paintCaption(dc, badge, exclamation, ui.fonts[fontDisplaySmall], toneAccentText, drawCenter|drawMiddle|drawSingleLine|drawNoPrefix)
	text.left = badge.right + int32(ui.px(9))
	ui.paintCaption(dc, text, textOf(hwnd), ui.fonts[fontBody], toneAccentText, drawNoPrefix|0x10) // DT_WORDBREAK
}
