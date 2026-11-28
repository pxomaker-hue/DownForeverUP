package main

import (
	"syscall"
	"unsafe"
)

const (
	drawCenter     = 0x0001
	drawMiddle     = 0x0004
	drawSingleLine = 0x0020
	drawNoPrefix   = 0x0800
	drawHidePrefix = 0x100000
)

type nativeLook uintptr

const (
	lookTitle nativeLook = iota
	lookCombo
	lookCheckbox
	lookProgress
	lookStatus
	lookScrollbar
	lookEditionTabs
	lookDiskEstimate
	lookOwnerButton
	lookGuideButton
)

var nativePainter = syscall.NewCallback(paintNativeControl)

func (ui *window) styleNativeControls() {
	if setSubclass.Find() != nil || defSubclass.Find() != nil || removeSubclass.Find() != nil {
		return
	}
	for _, border := range []struct{ index, mask uintptr }{
		{^uintptr(15), 0x00800000}, // GWL_STYLE / WS_BORDER
		{^uintptr(19), 0x00020200}, // GWL_EXSTYLE / WS_EX_CLIENTEDGE | WS_EX_STATICEDGE
	} {
		if style, _, _ := getWindowLong.Call(ui.progress, border.index); style&border.mask != 0 {
			setWindowLong.Call(ui.progress, border.index, style&^border.mask)
		}
	}
	setWindowPos.Call(ui.progress, 0, 0, 0, 0, 0, 0x37) // SWP_FRAMECHANGED, no move, size, Z-order or activation
	for _, item := range []struct {
		handle uintptr
		look   nativeLook
	}{
		{ui.banner, lookTitle}, {ui.build, lookCombo}, {ui.language, lookCombo}, {ui.interfaceMenu, lookCombo},
		{ui.reuse, lookCheckbox}, {ui.progress, lookProgress}, {ui.status, lookStatus}, {ui.journal, lookScrollbar},
		{ui.tabs, lookEditionTabs},
		{ui.diskEstimate, lookDiskEstimate},
		{ui.help, lookOwnerButton}, {ui.browseDest, lookOwnerButton}, {ui.browseSource, lookOwnerButton},
		{ui.installButton, lookOwnerButton}, {ui.cancelButton, lookOwnerButton},
		{ui.journalToggle, lookOwnerButton}, {ui.copy, lookOwnerButton},
	} {
		if item.look == lookTitle && len(ui.theme.wordmark.pixels) == 0 {
			continue
		}
		setSubclass.Call(item.handle, nativePainter, nativePainter, uintptr(item.look))
	}
}

// The original window procedure handles input, focus, accessibility and control state.
// Only painting of the closed control is replaced. The combo's list remains native.
func paintNativeControl(hwnd uintptr, msg uint32, wParam, lParam, subclassID, data uintptr) uintptr {
	ui := activeWindow
	if msg == wmNCDestroy {
		removeSubclass.Call(hwnd, subclassID, subclassID)
	}
	if nativeLook(data) == lookOwnerButton {
		if msg == wmEraseBkgnd {
			return 1 // WM_DRAWITEM paints the entire button in one copy.
		}
		result, _, _ := defSubclass.Call(hwnd, uintptr(msg), wParam, lParam)
		return result
	}
	if ui != nil && nativeLook(data) == lookEditionTabs {
		switch msg {
		case wmMouseMove:
			ui.trackTabHover(hwnd, lParam)
		case wmMouseLeave:
			ui.tabUI.tracking = false
			ui.setTabHover(-1)
		}
	}
	if ui != nil && nativeLook(data) == lookScrollbar {
		result, _, _ := defSubclass.Call(hwnd, uintptr(msg), wParam, lParam)
		switch msg {
		case wmPrint:
			if lParam&2 != 0 { // PRF_NONCLIENT
				ui.paintScrollBar(hwnd, wParam)
			}
		case wmPaint, wmNCPaint, wmVScroll, wmMouseWheel, emScrollCaret:
			dc, _, _ := getWindowDC.Call(hwnd)
			if dc != 0 {
				ui.paintScrollBar(hwnd, dc)
				releaseDC.Call(hwnd, dc)
			}
		}
		return result
	}
	if ui != nil {
		switch msg {
		case wmPaint:
			var paint paintInfo
			dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
			if dc != 0 {
				ui.paintControl(hwnd, dc, nativeLook(data))
				endPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
			}
			return 0
		case wmPrintClient:
			ui.paintControl(hwnd, wParam, nativeLook(data))
			return 0
		case wmEraseBkgnd:
			return 1
		}
	}
	result, _, _ := defSubclass.Call(hwnd, uintptr(msg), wParam, lParam)
	if nativeLook(data) == lookGuideButton && (msg == 0x00F3 || msg == 0x0128) { // BM_SETSTATE / WM_UPDATEUISTATE
		invalidate.Call(hwnd, 0, 0)
	}
	switch msg {
	case wmSetFocus, wmKillFocus, wmEnable, wmSetFont, wmSetText, cbSetCurSel, cbShowDropDown, bmSetCheck, pbmSetPos:
		invalidate.Call(hwnd, 0, 0)
	}
	return result
}

func (ui *window) paintControl(hwnd, dc uintptr, look nativeLook) {
	var area rectangle
	getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&area)))
	if dc == 0 || area.right <= 0 || area.bottom <= 0 {
		return
	}
	if look == lookGuideButton {
		paintBuffered(dc, area, func(buffer uintptr, bounds rectangle) {
			ui.paintWindowButton(hwnd, buffer, bounds)
		})
		return
	}
	if look == lookEditionTabs {
		paintBuffered(dc, area, func(buffer uintptr, bounds rectangle) {
			ui.paintFill(buffer, bounds, toneBackground)
			ui.paintEditionTabs(hwnd, buffer, bounds)
		})
		return
	}
	background := toneBackground
	if hwnd == ui.interfaceMenu {
		background = tonePanel
	}
	ui.paintFill(dc, area, background)
	switch look {
	case lookTitle:
		ui.theme.wordmark.drawWordmark(dc, area.inset(int32(ui.px(4))))
	case lookCombo:
		ui.paintComboFace(hwnd, dc, area)
	case lookCheckbox:
		ui.paintCheckbox(hwnd, dc, area)
	case lookProgress:
		ui.paintProgress(hwnd, dc, area)
	case lookStatus:
		ui.paintStatus(hwnd, dc, area)
	case lookDiskEstimate:
		face := ui.paintSlab(dc, area, toneCaption, toneAccent, false)
		ui.paintCaption(dc, face, textOf(hwnd), ui.fonts[fontLabel], toneAccentText,
			drawNoPrefix|drawCenter|drawMiddle|drawSingleLine)
	}
}

func paintBuffered(dc uintptr, area rectangle, paint func(uintptr, rectangle)) {
	if !drawIntoBuffer(dc, area, paint) {
		paint(dc, area)
	}
}

func drawIntoBuffer(dc uintptr, area rectangle, paint func(uintptr, rectangle)) bool {
	width, height := area.right-area.left, area.bottom-area.top
	if width <= 0 || height <= 0 {
		return false
	}
	buffer, _, _ := createCompatibleDC.Call(dc)
	if buffer == 0 {
		return false
	}
	defer deleteDC.Call(buffer)
	bitmap, _, _ := createCompatibleBitmap.Call(dc, uintptr(width), uintptr(height))
	if bitmap == 0 {
		return false
	}
	defer deleteObject.Call(bitmap)
	old, _, _ := selectObject.Call(buffer, bitmap)
	if old == 0 {
		return false
	}
	defer selectObject.Call(buffer, old)
	paint(buffer, rectangle{right: width, bottom: height})
	const copyPixels = 0x00CC0020 // SRCCOPY
	ok, _, _ := bitBlt.Call(dc, uintptr(area.left), uintptr(area.top), uintptr(width), uintptr(height), buffer, 0, 0, copyPixels)
	return ok != 0
}

func (ui *window) paintComboFace(hwnd, dc uintptr, area rectangle) {
	ink, rim := toneText, toneOutline
	if hasFocus(hwnd) {
		rim = toneShine
	}
	if enabled, _, _ := isWindowEnabled.Call(hwnd); enabled == 0 {
		ink = toneMuted
	}
	face := ui.paintSlab(dc, area, toneField, rim, false)
	id, _, _ := getControlID.Call(hwnd)
	caption := ui.comboCaption(id, send(hwnd, cbGetCurSel, 0, 0))
	slot := face.inset(int32(ui.px(4)))
	slot.left = slot.right - int32(ui.px(27))
	ui.paintCut(dc, slot, int32(ui.px(3)), toneButton)
	ui.paintChevron(dc, slot, send(hwnd, cbGetDropped, 0, 0) != 0, toneShine)
	face.left += int32(ui.px(12))
	face.right = slot.left - int32(ui.px(5))
	ui.paintCaption(dc, face, caption, ui.fonts[fontBody], ink, drawMiddle|drawSingleLine|drawNoPrefix|0x8000) // DT_END_ELLIPSIS
}

func (ui *window) paintCheckbox(hwnd, dc uintptr, area rectangle) {
	ink, surface, rim := toneText, toneField, toneOutline
	checked := send(hwnd, bmGetCheck, 0, 0) == 1
	if checked {
		surface, rim = toneAccent, toneShine
	}
	if enabled, _, _ := isWindowEnabled.Call(hwnd); enabled == 0 {
		ink, rim = toneMuted, toneOutline
	}
	if hasFocus(hwnd) {
		rim = toneShine
	}
	side := min(area.bottom, int32(ui.px(25)))
	top := (area.bottom - side) / 2
	face := ui.paintSlab(dc, rectangle{0, top, side, top + side}, surface, rim, false)
	if checked {
		x, y := face.left+int32(ui.px(4)), face.top+int32(ui.px(4))
		a, b, c, d := int32(ui.px(3)), int32(ui.px(5)), int32(ui.px(9)), int32(ui.px(13))
		ui.paintPolygon(dc, []point{{x, y + b}, {x + a, y + c}, {x + c, y + a}, {x + d, y + a}, {x + a, y + d}}, toneAccentText)
	}
	area.left = side + int32(ui.px(8))
	flags := uintptr(drawMiddle | drawSingleLine)
	if send(hwnd, 0x0129, 0, 0)&2 != 0 { // WM_QUERYUISTATE / UISF_HIDEACCEL
		flags |= drawHidePrefix
	}
	ui.paintCaption(dc, area, textOf(hwnd), ui.fonts[fontBody], ink, flags)
}

func (ui *window) paintProgress(hwnd, dc uintptr, area rectangle) {
	ui.paintCut(dc, area, int32(ui.px(4)), toneOutline)
	track := area.inset(int32(ui.px(2)))
	ui.paintCut(dc, track, int32(ui.px(3)), toneField)
	progress := min(100, max(0, send(hwnd, pbmGetPos, 0, 0)))
	if progress > 0 {
		track.right = track.left + (track.right-track.left)*int32(progress)/100
		ui.paintCut(dc, track, int32(ui.px(3)), toneAccent)
		track.left += int32(ui.px(4))
		track.right -= int32(ui.px(3))
		track.bottom = track.top + int32(ui.px(2))
		ui.paintFill(dc, track, toneShine)
	}
}

func (ui *window) paintScrollBar(hwnd, dc uintptr) {
	var bar scrollBarInfo
	bar.size = uint32(unsafe.Sizeof(bar))
	const invisible, unavailable = 0x8000, 1
	if ok, _, _ := getScrollInfo.Call(hwnd, ^uintptr(4), uintptr(unsafe.Pointer(&bar))); ok == 0 || bar.state[0]&invisible != 0 {
		return
	}
	var outer rectangle
	getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&outer)))
	a := rectangle{bar.area.left - outer.left, bar.area.top - outer.top, bar.area.right - outer.left, bar.area.bottom - outer.top}
	ui.paintFill(dc, a, toneInk)
	track := a.inset(int32(ui.px(1)))
	ui.paintFill(dc, track, toneField)
	if bar.thumbBottom > bar.thumbTop && bar.state[3]&(invisible|unavailable) == 0 {
		thumb := rectangle{track.left, a.top + bar.thumbTop, track.right, a.top + bar.thumbBottom}.inset(int32(ui.px(1)))
		ui.paintCut(dc, thumb, int32(ui.px(3)), toneOutline)
	}
	for _, index := range []int{1, 5} {
		ink := toneShine
		if bar.state[index]&unavailable != 0 {
			ink = toneOutline
		}
		arrow := rectangle{track.left, a.top, track.right, a.top + bar.button}
		if index == 5 {
			arrow.top, arrow.bottom = a.bottom-bar.button, a.bottom
		}
		ui.paintChevron(dc, arrow, index == 1, ink)
	}
}

func hasFocus(handle uintptr) bool {
	focus, _, _ := getFocus.Call()
	return handle == focus
}

func (r rectangle) inset(n int32) rectangle {
	return rectangle{r.left + n, r.top + n, r.right - n, r.bottom - n}
}

func (ui *window) paintFill(dc uintptr, area rectangle, color int) {
	if area.right > area.left && area.bottom > area.top {
		fillRect.Call(dc, uintptr(unsafe.Pointer(&area)), ui.theme.brushes[color])
	}
}

func (ui *window) paintCut(dc uintptr, area rectangle, corner int32, color int) {
	l, t, r, b := area.left, area.top, area.right, area.bottom
	if r <= l || b <= t {
		return
	}
	s := min(corner, (r-l)/2, (b-t)/2)
	ui.paintPolygon(dc, []point{{l, t}, {r - s, t}, {r, t + s}, {r, b}, {l + s, b}, {l, b - s}}, color)
}

func (ui *window) paintPolygon(dc uintptr, points []point, color int) {
	paintPolygon(dc, points, ui.theme.brushes[color])
}

func paintPolygon(dc uintptr, points []point, brush uintptr) {
	pen, _, _ := stockObject.Call(8) // NULL_PEN
	oldPen, _, _ := selectObject.Call(dc, pen)
	oldBrush, _, _ := selectObject.Call(dc, brush)
	fillPolygon.Call(dc, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
	selectObject.Call(dc, oldBrush)
	selectObject.Call(dc, oldPen)
}

// paintSlab draws the offset shadow, thick rim and face of a cut-corner tile.
func (ui *window) paintSlab(dc uintptr, area rectangle, surface, rim int, pressed bool) rectangle {
	drop := int32(ui.px(4))
	cut := int32(ui.px(7))
	face := rectangle{area.left, area.top, area.right - drop, area.bottom - drop}
	if pressed {
		offset := drop / 2
		face = rectangle{face.left + offset, face.top + offset, face.right + offset, face.bottom + offset}
	}
	shadow := rectangle{area.left + drop, area.top + drop, area.right, area.bottom}
	ui.paintCut(dc, shadow, cut, toneInk)
	ui.paintCut(dc, face, cut, rim)
	ui.paintCut(dc, face.inset(int32(ui.px(2))), cut-2, surface)
	return face
}

func (ui *window) paintChevron(dc uintptr, area rectangle, up bool, color int) {
	x, y := (area.left+area.right)/2, (area.top+area.bottom)/2
	w, h := int32(ui.px(6)), int32(ui.px(3))
	if up {
		h = -h
	}
	ui.paintPolygon(dc, []point{{x - w, y - h}, {x + w, y - h}, {x, y + h}}, color)
}

func (ui *window) paintCaption(dc uintptr, area rectangle, caption string, font uintptr, color int, flags uintptr) {
	paintCaption(dc, area, caption, font, ui.theme.colors[color], flags)
}

func paintCaption(dc uintptr, area rectangle, caption string, font, color, flags uintptr) {
	oldFont, _, _ := selectObject.Call(dc, font)
	oldInk, _, _ := setTextColor.Call(dc, color)
	oldMode, _, _ := setBkMode.Call(dc, 1)
	drawText.Call(dc, uintptr(unsafe.Pointer(utf16(caption))), ^uintptr(0), uintptr(unsafe.Pointer(&area)), flags)
	setBkMode.Call(dc, oldMode)
	setTextColor.Call(dc, oldInk)
	selectObject.Call(dc, oldFont)
}
