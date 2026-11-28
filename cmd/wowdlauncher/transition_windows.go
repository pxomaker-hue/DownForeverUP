package main

import (
	"time"
	"unsafe"
)

const pageTransitionDuration = 340 * time.Millisecond

type pageTransition struct {
	handle, dc, bitmap, previousBitmap uintptr
	bounds                             rectangle
	pixels, frame, outgoing            []uint32
	wipe                               pageWipe
	started                            time.Time
}

// The animation draws over the new page without taking input or focus from its controls.
func (ui *window) captureEditionPage() *pageTransition {
	visible, _, _ := isWindowVisible.Call(ui.handle)
	iconic, _, _ := isIconic.Call(ui.handle)
	bounds := ui.pageBounds
	if visible == 0 || iconic != 0 || bounds.right <= bounds.left || bounds.bottom <= bounds.top {
		return nil
	}
	var client rectangle
	if ok, _, _ := getClientRect.Call(ui.handle, uintptr(unsafe.Pointer(&client))); ok == 0 ||
		bounds.left < 0 || bounds.top < 0 || bounds.right > client.right || bounds.bottom > client.bottom {
		return nil
	}
	screen, _, _ := getDC.Call(0)
	if screen == 0 {
		return nil
	}
	defer releaseDC.Call(0, screen)

	f := &pageTransition{bounds: bounds}
	width, height := bounds.right-bounds.left, bounds.bottom-bounds.top
	header := bitmapHeader{size: 40, width: width, height: -height, planes: 1, bits: 32}
	var pixels *uint32
	f.dc, _, _ = createCompatibleDC.Call(screen)
	f.bitmap, _, _ = createDIBSection.Call(screen, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if f.dc == 0 || f.bitmap == 0 || pixels == nil {
		f.release()
		return nil
	}
	f.previousBitmap, _, _ = selectObject.Call(f.dc, f.bitmap)
	if f.previousBitmap == 0 {
		f.release()
		return nil
	}
	if !ui.renderEditionForm(f.dc, bounds) {
		f.release()
		return nil
	}
	gdiFlush.Call()
	f.pixels = unsafe.Slice(pixels, int(width)*int(height))
	f.frame = make([]uint32, len(f.pixels))
	f.outgoing = make([]uint32, len(f.pixels))
	for i, color := range f.pixels {
		f.outgoing[i] = color | 0xFF000000
	}
	const exOverlay = 0x00080000 | 0x00000020 | 0x08000000 // LAYERED | TRANSPARENT | NOACTIVATE
	const overlayStyle = wsChild | 0x08000000              // WS_DISABLED
	f.handle, _, _ = createWindowEx.Call(exOverlay, uintptr(unsafe.Pointer(utf16("STATIC"))), 0,
		overlayStyle, uintptr(bounds.left), uintptr(bounds.top), uintptr(width), uintptr(height), ui.handle, idPageTransition, ui.instance, 0)
	if f.handle == 0 {
		f.release()
		return nil
	}
	return f
}

// Draw the clipped form directly into the transition bitmap. Printing the
// top-level window can redirect the live artwork and logo on some desktops.
func (ui *window) renderEditionForm(dc uintptr, bounds rectangle) bool {
	var origin point
	if ok, _, _ := clientToScreen.Call(ui.handle, uintptr(unsafe.Pointer(&origin))); ok == 0 {
		return false
	}
	if ok, _, _ := setViewportOrigin.Call(dc, uintptr(-bounds.left), uintptr(-bounds.top), 0); ok == 0 {
		return false
	}
	ui.paintFill(dc, bounds, toneBackground)
	ui.paintFieldFrames(dc)
	setViewportOrigin.Call(dc, 0, 0, 0)
	origin.x += bounds.left
	origin.y += bounds.top

	for _, control := range [...]uintptr{ui.buildLabel, ui.build, ui.languageLabel, ui.language, ui.note,
		ui.destinationLabel, ui.destination, ui.diskEstimate, ui.reuse, ui.sourceLabel, ui.source, ui.progress, ui.status} {
		ui.renderFormControl(dc, control, origin, false)
	}
	for _, button := range [...]uintptr{ui.browseDest, ui.browseSource, ui.installButton, ui.cancelButton} {
		ui.renderFormControl(dc, button, origin, true)
	}
	return true
}

func (ui *window) renderFormControl(dc, control uintptr, origin point, ownerButton bool) {
	visible, _, _ := isWindowVisible.Call(control)
	if visible == 0 {
		return
	}
	var area rectangle
	var at point
	if ok, _, _ := getClientRect.Call(control, uintptr(unsafe.Pointer(&area))); ok == 0 || area.right <= 0 || area.bottom <= 0 {
		return
	}
	if ok, _, _ := clientToScreen.Call(control, uintptr(unsafe.Pointer(&at))); ok == 0 {
		return
	}
	saved, _, _ := saveDC.Call(dc)
	if saved == 0 {
		return
	}
	defer restoreDC.Call(dc, saved)
	setViewportOrigin.Call(dc, uintptr(at.x-origin.x), uintptr(at.y-origin.y), 0)
	intersectClipRect.Call(dc, 0, 0, uintptr(area.right), uintptr(area.bottom))
	if ownerButton {
		id, _, _ := getControlID.Call(control)
		enabled, _, _ := isWindowEnabled.Call(control)
		const bmGetState, pushed = 0x00F2, 0x0004
		const wmQueryUIState, hideAccel = 0x0129, 0x0002
		ui.paintButton(drawItem{id: uint32(id), window: control, area: area, dc: dc}, enabled != 0,
			send(control, bmGetState, 0, 0)&pushed != 0, hasFocus(control), send(control, wmQueryUIState, 0, 0)&hideAccel != 0)
		return
	}
	const printClient = 0x04 | 0x08 // PRF_CLIENT | PRF_ERASEBKGND
	send(control, wmPrintClient, dc, printClient)
}

func (f *pageTransition) showOutgoing() bool {
	if !f.present(0) {
		return false
	}
	bounds := f.bounds
	ok, _, _ := setWindowPos.Call(f.handle, 0, uintptr(bounds.left), uintptr(bounds.top),
		uintptr(bounds.right-bounds.left), uintptr(bounds.bottom-bounds.top), swpNoActivate|swpShowWindow)
	return ok != 0
}

func (f *pageTransition) present(progress float64) bool {
	size := point{f.bounds.right - f.bounds.left, f.bounds.bottom - f.bounds.top}
	f.wipe.render(f.frame, f.outgoing, int(size.x), int(size.y), progress)
	copy(f.pixels, f.frame)
	var source point
	blend := [4]byte{0, 0, 255, 1} // AC_SRC_OVER | AC_SRC_ALPHA, using premultiplied pixels.
	const ulwAlpha = 2
	ok, _, _ := updateLayeredWindow.Call(f.handle, 0, 0, uintptr(unsafe.Pointer(&size)), f.dc,
		uintptr(unsafe.Pointer(&source)), 0, uintptr(unsafe.Pointer(&blend)), ulwAlpha)
	return ok != 0
}

func (f *pageTransition) release() {
	if f.handle != 0 {
		destroyWindow.Call(f.handle)
	}
	if f.previousBitmap != 0 {
		selectObject.Call(f.dc, f.previousBitmap)
	}
	if f.bitmap != 0 {
		deleteObject.Call(f.bitmap)
	}
	if f.dc != 0 {
		deleteDC.Call(f.dc)
	}
}

func (ui *window) stopPageTransition() {
	if f := ui.pageTransition; f != nil {
		ui.pageTransition = nil
		f.release()
	}
}

func pageTransitionPhase(started, now time.Time) float64 {
	portion := min(1, max(0, float64(now.Sub(started))/float64(pageTransitionDuration)))
	return portion * portion * (3 - 2*portion)
}
