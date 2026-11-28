package main

import (
	"slices"
	"time"
	"unsafe"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/wowd"
)

const editionColumns = 7
const tabMotionTimer = 2
const tabMotionDuration = 160 * time.Millisecond

type editionTabUI struct {
	hovered            int
	keyboard, tracking bool
	motion             tabMotion
}

type tabMotion struct {
	previous int
	started  time.Time
}

func (m tabMotion) phase(now time.Time) float64 {
	if m.started.IsZero() {
		return 1
	}
	remaining := 1 - min(1, max(0, float64(now.Sub(m.started))/float64(tabMotionDuration)))
	return 1 - remaining*remaining*remaining
}

type editionTab struct {
	id     wowd.Edition
	label  localize.Text
	folder string
	accent uintptr // RGB
}

var editions = [...]editionTab{
	{wowd.Forever, localize.Text{"Forever", "Forever", "Forever", "Forever"}, "WoW Forever", 0},
	{wowd.ClassicEra, localize.Text{"Classic Era", "Classic Era", "Classic Era", "Classic Era"}, "WoW Classic Era", 0xF2C479},
	{wowd.BurningCrusade, localize.Text{"TBC", "TBC", "TBC", "TBC"}, "WoW TBC Anniversary", 0xA0E676},
	{wowd.Wrath, localize.Text{"WotLK", "WotLK", "WotLK", "WotLK"}, "WoW WotLK Classic", 0x83D9FA},
	{wowd.Cataclysm, localize.Text{"Cataclysme", "Cataclysm", "Cataclysm", "Cataclysm"}, "WoW Cataclysm Classic", 0xFF7559},
	{wowd.Pandaria, localize.Text{"Pandaria", "Pandaria", "Pandaria", "Pandaria"}, "WoW MoP Classic", 0x6ED8AD},
	{wowd.Draenor, localize.Text{"Draenor", "Draenor", "Draenor", "Draenor"}, "WoW Warlords of Draenor", 0xDCA270},
	{wowd.Legion, localize.Text{"Legion", "Legion", "Legion", "Legion"}, "WoW Legion", 0xD5EE63},
	{wowd.Azeroth, localize.Text{"BfA", "BfA", "BfA", "BfA"}, "WoW Battle for Azeroth", 0x829DF8},
	{wowd.Shadowlands, localize.Text{"Shadowlands", "Shadowlands", "Shadowlands", "Shadowlands"}, "WoW Shadowlands", 0xC5B6F2},
	{wowd.Dragonflight, localize.Text{"Dragonflight", "Dragonflight", "Dragonflight", "Dragonflight"}, "WoW Dragonflight", 0xFE9797},
	{wowd.WarWithin, localize.Text{"The War Within", "The War Within", "The War Within", "The War Within"}, "WoW The War Within", 0xF7AF55},
	{wowd.Midnight, localize.Text{"Midnight", "Midnight", "Midnight", "Midnight"}, "WoW Midnight", 0xDA9EF9},
}

type editionForm struct {
	build               int
	destination, source string
	reuse               bool
}

func (ui *window) initEditions() bool {
	ui.tabUI.hovered = -1
	for _, build := range ui.catalog {
		ui.editionBuilds[build.GameEdition()] = append(ui.editionBuilds[build.GameEdition()], build)
	}
	for _, entry := range editions {
		if !slices.ContainsFunc(ui.editionBuilds[entry.id], wowd.Build.Installable) {
			continue
		}
		item := tabItem{mask: 1, text: utf16(ui.lang.String(entry.label))} // TCIF_TEXT
		if send(ui.tabs, tcmInsertItem, uintptr(len(ui.visibleEditions)), uintptr(unsafe.Pointer(&item))) < 0 {
			return false
		}
		ui.visibleEditions = append(ui.visibleEditions, entry)
	}
	if len(ui.visibleEditions) == 0 {
		ui.visibility(ui.tabs, false)
		return true
	}
	send(ui.tabs, tcmSetCurSel, 0, 0)
	ui.applyEditionColor()
	return ui.fillBuilds(-1)
}

func (ui *window) fillBuilds(selection int) bool {
	ui.builds = ui.editionBuilds[ui.visibleEditions[ui.editionIndex].id]
	send(ui.build, cbResetContent, 0, 0)
	for _, b := range ui.builds {
		if send(ui.build, cbAddString, 0, uintptr(unsafe.Pointer(utf16(b.Version)))) < 0 {
			return false
		}
	}
	if len(ui.builds) == 0 {
		return true
	}
	if selection < 0 || selection >= len(ui.builds) {
		selection = 0
		for i, b := range ui.builds {
			if b.Installable() {
				selection = i
				break
			}
		}
	}
	return send(ui.build, cbSetCurSel, uintptr(selection), 0) >= 0
}

func (ui *window) switchEdition(index int) {
	if ui.job != nil || index < 0 || index >= len(ui.visibleEditions) || index == ui.editionIndex {
		return
	}
	ui.stopPageTransition()
	animate := ui.editionAnimationEnabled()
	var page *pageTransition
	if animate && ui.tabUI.motion.phase(time.Now()) == 1 {
		page = ui.captureEditionPage()
		if page != nil && !page.showOutgoing() {
			page.release()
			page = nil
		}
	}
	ui.editionForms[ui.editionIndex] = editionForm{
		build:       send(ui.build, cbGetCurSel, 0, 0),
		destination: textOf(ui.destination),
		source:      textOf(ui.source),
		reuse:       send(ui.reuse, bmGetCheck, 0, 0) == 1,
	}
	ui.visitedEditions[ui.editionIndex] = true
	previous := ui.editionIndex
	ui.editionIndex = index
	state := ui.editionForms[index]
	if !ui.visitedEditions[index] {
		state.build = -1
	}
	reused, hadResult := ui.reuseVisible, ui.finished
	ui.applyEditionColor()
	filled := ui.fillBuilds(state.build)
	if hadResult {
		ui.setResult("")
	}
	send(ui.progress, pbmSetPos, 0, 0)
	ui.visibility(ui.progress, false)
	ui.setStatus(statusIdle, textPrompt)
	setText(ui.destination, state.destination)
	setText(ui.source, state.source)
	var checked uintptr
	if state.reuse {
		checked = 1
	}
	send(ui.reuse, bmSetCheck, checked, 0)
	ui.updateNote()
	ui.applyFormState()
	if reused != ui.reuseVisible || hadResult {
		ui.layout()
	} else {
		ui.invalidateEdition()
	}
	// Paint the complete new palette behind the old page before the first reveal.
	if page != nil {
		redrawWindow.Call(ui.handle, 0, 0, rdwAllChildren|rdwUpdateNow)
	}
	ui.startTabMotion(previous, animate, page)
	if !filled {
		ui.showError(ui.lang.Error(textInitLists))
	}
}

func (ui *window) invalidateEdition() {
	var client rectangle
	getClientRect.Call(ui.handle, uintptr(unsafe.Pointer(&client)))
	form := ui.pageBounds
	form.top = min(form.top, ui.titleRule.top-int32(ui.px(8)))
	footer := rectangle{top: int32(ui.px(ui.footerTop)), right: client.right, bottom: client.bottom}
	for _, area := range [...]rectangle{form, footer} {
		redrawWindow.Call(ui.handle, uintptr(unsafe.Pointer(&area)), 0, rdwInvalidate|rdwAllChildren)
	}
	invalidate.Call(ui.tabs, 0, 0)
	invalidate.Call(ui.help, 0, 0)
}

func (ui *window) localizeEditions() {
	for i, edition := range ui.visibleEditions {
		item := tabItem{mask: 1, text: utf16(ui.lang.String(edition.label))}
		send(ui.tabs, tcmSetItem, uintptr(i), uintptr(unsafe.Pointer(&item)))
	}
}

func (ui *window) handleEditionKey(msg message) bool {
	count := len(ui.visibleEditions)
	if msg.window != ui.tabs || msg.id != wmKeyDown || ui.job != nil || count == 0 {
		return false
	}
	i := ui.editionIndex
	switch msg.wParam {
	case 0x25: // Left
		i = (i + count - 1) % count
	case 0x27: // Right
		i = (i + 1) % count
	case 0x26, 0x28: // Up, Down
		if count <= editionColumns {
			return true
		} else if i >= editionColumns {
			i -= editionColumns
		} else {
			i = min(i+editionColumns, count-1)
		}
	case 0x24: // Home
		i = 0
	case 0x23: // End
		i = count - 1
	default:
		return false
	}
	if i != ui.editionIndex {
		send(ui.tabs, tcmSetCurSel, uintptr(i), 0)
		send(ui.tabs, tcmSetCurFocus, uintptr(i), 0)
		ui.switchEdition(i)
		// Programmatic tab selection doesn't send TCN_SELCHANGE.
		notifyWinEvent.Call(0x8006, ui.tabs, uintptr(0xFFFFFFFC), uintptr(i+1)) // EVENT_OBJECT_SELECTION, OBJID_CLIENT
	}
	return true
}

func (ui *window) updateTabInput(msg uint32) {
	keyboard := ui.tabUI.keyboard
	switch msg {
	case wmKeyDown, wmSysKeyDown:
		keyboard = true
	case wmLButtonDown:
		keyboard = false
	}
	if keyboard != ui.tabUI.keyboard {
		ui.tabUI.keyboard = keyboard
		invalidate.Call(ui.tabs, 0, 0)
	}
}

func (ui *window) trackTabHover(hwnd, position uintptr) {
	hit := struct {
		at    point
		flags uint32
	}{at: point{int32(int16(position)), int32(int16(position >> 16))}}
	ui.setTabHover(send(hwnd, tcmHitTest, 0, uintptr(unsafe.Pointer(&hit))))
	if ui.tabUI.tracking {
		return
	}
	tracker := struct {
		size, flags uint32
		window      uintptr
		hoverTime   uint32
	}{flags: 2, window: hwnd} // TME_LEAVE
	tracker.size = uint32(unsafe.Sizeof(tracker))
	ok, _, _ := trackMouseEvent.Call(uintptr(unsafe.Pointer(&tracker)))
	ui.tabUI.tracking = ok != 0
}

func (ui *window) setTabHover(index int) {
	if index != ui.tabUI.hovered {
		ui.tabUI.hovered = index
		invalidate.Call(ui.tabs, 0, 0)
	}
}

func (ui *window) editionAnimationEnabled() bool {
	if ui.theme.contrast {
		return false
	}
	var enabled uint32
	ok, _, _ := systemParams.Call(0x1042, 0, uintptr(unsafe.Pointer(&enabled)), 0) // SPI_GETCLIENTAREAANIMATION
	return ok != 0 && enabled != 0
}

func (ui *window) startTabMotion(previous int, animate bool, page *pageTransition) {
	var timer uintptr
	if animate {
		timer, _, _ = setTimer.Call(ui.handle, tabMotionTimer, 16, 0)
	}
	if timer == 0 {
		ui.tabUI.motion = tabMotion{}
		killTimer.Call(ui.handle, tabMotionTimer)
		if page != nil {
			page.release()
		}
		return
	}
	started := time.Now()
	ui.tabUI.motion = tabMotion{previous: previous, started: started}
	if page != nil {
		page.wipe = pageWipe{
			reverse: ui.editionIndex > previous, pixel: ui.px(1), diagonal: ui.px(92),
			ink: ui.theme.colors[toneInk], accent: ui.theme.colors[toneAccent], rim: ui.theme.colors[toneShine],
		}
		page.started = started
		ui.pageTransition = page
	}
}

func (ui *window) tickTabMotion() {
	now := time.Now()
	if !ui.tabUI.motion.started.IsZero() {
		if ui.tabUI.motion.phase(now) == 1 {
			ui.tabUI.motion = tabMotion{}
		}
		invalidate.Call(ui.tabs, 0, 0)
	}
	if f := ui.pageTransition; f != nil {
		if progress := pageTransitionPhase(f.started, now); progress == 1 || !f.present(progress) {
			ui.stopPageTransition()
		}
	}
	if ui.tabUI.motion.started.IsZero() && ui.pageTransition == nil {
		killTimer.Call(ui.handle, tabMotionTimer)
	}
}

type tabColors struct{ text, face, edge, glint, shade uintptr }

func editionTabColors(accent uintptr, selected, hovered bool) tabColors {
	colors := editionColors(accent)
	background, pigment := colors[toneBackground], colors[toneAccent]
	if selected {
		return tabColors{
			text:  colors[toneAccentText],
			face:  pigment,
			edge:  colors[toneShine],
			glint: mixColors(pigment, 0xFFFFFF, 42),
			shade: mixColors(pigment, colors[toneInk], 12),
		}
	}
	faceWeight, edgeWeight, glintWeight := uintptr(22), uintptr(81), uintptr(28)
	if hovered {
		faceWeight, edgeWeight, glintWeight = 34, 100, 45
	}
	face := mixColors(background, pigment, faceWeight)
	return tabColors{
		text:  colors[toneCaption],
		face:  face,
		edge:  mixColors(background, pigment, edgeWeight),
		glint: mixColors(face, colors[toneShine], glintWeight),
		shade: mixColors(face, background, 36),
	}
}

func (ui *window) paintEditionTabs(hwnd, dc uintptr, bounds rectangle) {
	p := func(n int) int32 { return int32(ui.px(n)) }
	seam := rectangle{bounds.left, bounds.bottom - p(2), bounds.right, bounds.bottom}
	tabBrush, _, _ := stockObject.Call(18) // DC_BRUSH
	motion := ui.tabUI.motion
	phase := motion.phase(time.Now())
	seamColor := ui.theme.colors[toneAccent]
	if phase < 1 {
		prior := editionColors(ui.visibleEditions[motion.previous].accent)
		seamColor = mixColors(prior[toneAccent], seamColor, uintptr(phase*100))
	}
	fillTabRect(dc, tabBrush, seamColor, seam)
	focus, _, _ := getFocus.Call()
	for i, edition := range ui.visibleEditions {
		var area rectangle
		if send(hwnd, tcmGetItemRect, uintptr(i), uintptr(unsafe.Pointer(&area))) == 0 {
			continue
		}
		selected := i == ui.editionIndex
		hovered := i == ui.tabUI.hovered && ui.job == nil
		colors := editionTabColors(edition.accent, selected, hovered)
		area.left += p(1)
		area.right -= p(3)
		if area.bottom >= seam.top-p(6) {
			area.bottom = seam.top
			if selected {
				area.bottom = seam.bottom
			}
		}
		offset := float64(p(5))
		switch {
		case selected:
			offset *= 1 - phase
		case i == motion.previous && phase < 1:
			offset *= phase
		}
		if hovered && !selected {
			offset = max(0, offset-float64(p(1)))
		}
		area.top += int32(offset + 0.5)
		paintTabShape(dc, tabBrush, colors.edge, area, p(10))
		face := rectangle{area.left + p(2), area.top + p(2), area.right - p(2), area.bottom}
		paintTabShape(dc, tabBrush, colors.face, face, p(8))
		label := face
		if selected {
			label.bottom = min(label.bottom, seam.top)
		}
		fillTabRect(dc, tabBrush, colors.shade, rectangle{face.left, label.bottom - p(3), face.right, label.bottom})
		fillTabRect(dc, tabBrush, colors.glint, rectangle{face.left + p(7), face.top + p(1), face.right - p(11), face.top + p(2)})
		label.top = area.top
		label.bottom -= p(1)
		font := ui.fonts[fontButton]
		if selected {
			font = ui.fonts[fontLabel]
			if hwnd == focus && ui.tabUI.keyboard {
				middle := (label.left + label.right) / 2
				fillTabRect(dc, tabBrush, colors.text, rectangle{middle - p(16), label.bottom - p(3), middle + p(16), label.bottom - p(1)})
				label.bottom -= p(4)
			}
		}
		paintCaption(dc, label, ui.lang.String(edition.label), font, colors.text,
			drawNoPrefix|drawCenter|drawMiddle|drawSingleLine)
	}
}

func fillTabRect(dc, brush, color uintptr, area rectangle) {
	oldColor, _, _ := setDCBrushColor.Call(dc, color)
	fillRect.Call(dc, uintptr(unsafe.Pointer(&area)), brush)
	setDCBrushColor.Call(dc, oldColor)
}

func paintTabShape(dc, brush, color uintptr, area rectangle, corner int32) {
	l, t, r, b := area.left, area.top, area.right, area.bottom
	if r-l < 2*corner || b-t < corner {
		return
	}
	leading := corner / 2
	points := [...]point{{l, b}, {l, t + leading}, {l + leading, t}, {r - corner, t}, {r, t + corner}, {r, b}}
	oldColor, _, _ := setDCBrushColor.Call(dc, color)
	paintPolygon(dc, points[:], brush)
	setDCBrushColor.Call(dc, oldColor)
}

type tabItem struct {
	mask, state, stateMask uint32
	text                   *uint16
	textMax, image         int32
	param                  uintptr
}

type notifyHeader struct {
	from, id uintptr
	code     int32
}

const (
	tcsEditionTabs = 0x1000 | 0x0100 | 0x0200 | 0x0400 | 0x0800 // FOCUSONBUTTONDOWN, BUTTONS, MULTILINE, FIXEDWIDTH, RAGGEDRIGHT
	tcmGetItemRect = 0x130A
	tcmGetCurSel   = 0x130B
	tcmSetCurSel   = 0x130C
	tcmHitTest     = 0x130D
	tcmSetItemSize = 0x1329
	tcmSetCurFocus = 0x1330
	tcmSetItem     = 0x133D // Unicode
	tcmInsertItem  = 0x133E // Unicode
	tcnSelChange   = -551
)
