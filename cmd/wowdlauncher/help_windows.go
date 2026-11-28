package main

import (
	"strings"
	"syscall"
	"unsafe"
)

const (
	idGuideClose  = 1 // IDOK
	idGuideBody   = 1001
	idGuideAction = 1002
)

// The standard DLGTEMPLATE header, then three zero WORDs for the menu, default class, and caption.
// Controls are created during WM_INITDIALOG, so there are no item templates.
type helpDialogTemplate struct {
	style, exStyle    uint32
	items             uint16
	x, y, cx, cy      int16
	menu, class, text uint16
}

var helpDialogCallback = syscall.NewCallback(func(dialog uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	return guideDialogProc(dialog, msg, wParam, lParam, false)
})

var licensesDialogCallback uintptr

func init() {
	licensesDialogCallback = syscall.NewCallback(func(dialog uintptr, msg uint32, wParam, lParam uintptr) uintptr {
		return guideDialogProc(dialog, msg, wParam, lParam, true)
	})
}

func (ui *window) showHelp() {
	if !ui.showGuideDialog(ui.handle, helpDialogCallback) {
		ui.showError(ui.lang.Error(textCreateControl))
	}
	setFocus.Call(ui.help)
}

func (ui *window) showGuideDialog(owner, callback uintptr) bool {
	const popupCaption = 0x80C80000 // WS_POPUP | WS_CAPTION | WS_SYSMENU
	const centeredModal = 0x0880    // DS_CENTER | DS_MODALFRAME
	template := helpDialogTemplate{
		style: popupCaption | centeredModal | wsClipChild,
		cx:    346,
		cy:    282,
	}
	result, _, _ := modalDialog.Call(ui.instance, uintptr(unsafe.Pointer(&template)), owner, callback, 0)
	return result != ^uintptr(0)
}

func guideDialogProc(dialog uintptr, msg uint32, wParam, lParam uintptr, licenses bool) uintptr {
	ui := activeWindow
	if ui == nil {
		return 0
	}
	switch msg {
	case 0x0110: // WM_INITDIALOG
		ui.initGuideDialog(dialog, licenses)
		return 0 // initHelpDialog sets focus to the guide text.
	case wmClose:
		endDialog.Call(dialog, 0)
		return 1
	case wmCommand:
		switch uint16(wParam) {
		case idGuideClose, 2: // IDOK / IDCANCEL
			endDialog.Call(dialog, 0)
			return 1
		case idGuideAction:
			if licenses {
				ui.exportLicenses(dialog)
			} else if !ui.showGuideDialog(dialog, licensesDialogCallback) {
				ui.showLicenseError(dialog, ui.lang.String(textCreateControl))
			}
			if lParam != 0 {
				setFocus.Call(lParam)
			}
			return 1
		case idGuideBody:
			if code := uint16(wParam >> 16); code == 0x0100 || code == 0x0200 { // EN_SETFOCUS / EN_KILLFOCUS
				invalidate.Call(dialog, 0, 1)
			}
		}
	}
	if ui.theme.contrast {
		return 0
	}
	switch msg {
	case wmEraseBkgnd:
		ui.paintHelpDialog(dialog, wParam)
		return 1
	case wmColorStatic, wmColorEdit:
		id, _, _ := getControlID.Call(lParam)
		foreground, background := toneShine, tonePanel
		if id == idGuideBody {
			foreground, background = toneText, toneField
		}
		setTextColor.Call(wParam, ui.theme.colors[foreground])
		setBkColor.Call(wParam, ui.theme.colors[background])
		return ui.theme.brushes[background]

	}
	return 0
}

func (ui *window) initGuideDialog(dialog uintptr, licenses bool) {
	title := ui.lang.String(textHelpTitle)
	bodyText := ui.lang.String(textHelpGuide)
	actionLabel := ui.lang.String(textLicensesButton)
	bodyStyle, bodyFont := uintptr(wsTabStop|esReadOnly|esMultiLine), uintptr(fontLabel)
	if licenses {
		title = ui.lang.String(textLicensesTitle)
		bodyText = licenseNotices
		actionLabel = ui.lang.String(textLicensesExport)
		bodyStyle |= wsVScroll | esAutoVScroll
		bodyFont = fontBody
	}
	setText(dialog, appName+" · "+title)
	ui.tintCaption(dialog)
	var bounds rectangle
	getClientRect.Call(dialog, uintptr(unsafe.Pointer(&bounds)))
	p := func(n int) int32 { return int32(ui.px(n)) }
	bodyEdge := uintptr(0)
	if ui.theme.contrast {
		bodyEdge = wsExEdge // BS_DEFPUSHBUTTON
	}
	heading := ui.control(dialog, "STATIC", title, 0, 0x200, 0, fontDisplay) // SS_CENTERIMAGE
	bodyText = strings.ReplaceAll(strings.ReplaceAll(bodyText, "\r\n", "\n"), "\n", "\r\n")
	body := ui.control(dialog, "EDIT", bodyText, idGuideBody, bodyStyle, bodyEdge, bodyFont)
	action := ui.control(dialog, "BUTTON", actionLabel, idGuideAction, wsTabStop, 0, fontButton)
	closeButton := ui.control(dialog, "BUTTON", ui.lang.String(textHelpClose), idGuideClose, wsTabStop|1, 0, fontButton)
	if heading == 0 || body == 0 || action == 0 || closeButton == 0 {
		endDialog.Call(dialog, ^uintptr(0))
		return
	}
	place := func(child uintptr, area rectangle) {
		setWindowPos.Call(child, 0, uintptr(area.left), uintptr(area.top), uintptr(area.right-area.left), uintptr(area.bottom-area.top), swpNoZOrder|swpNoActivate)
	}
	place(heading, rectangle{p(26), p(10), bounds.right - p(26), p(57)})
	if !ui.theme.contrast && setSubclass.Find() == nil {
		// Keep native push-button semantics and paint only the face.
		setSubclass.Call(action, nativePainter, nativePainter, uintptr(lookGuideButton))
		setSubclass.Call(closeButton, nativePainter, nativePainter, uintptr(lookGuideButton))
		if licenses {
			setSubclass.Call(body, nativePainter, nativePainter, uintptr(lookScrollbar))
		}
	}
	place(body, ui.helpBodyArea(bounds).inset(p(12)))
	place(action, rectangle{p(26), bounds.bottom - p(54), p(216), bounds.bottom - p(20)})
	place(closeButton, rectangle{bounds.right - p(143), bounds.bottom - p(54), bounds.right - p(26), bounds.bottom - p(20)})
	send(dialog, 0x0401, idGuideClose, 0) // DM_SETDEFID
	setFocus.Call(body)
	send(body, emSetSel, 0, 0)
}

func (ui *window) helpBodyArea(bounds rectangle) rectangle {
	margin := int32(ui.px(25))
	return rectangle{margin, int32(ui.px(83)), bounds.right - margin, bounds.bottom - int32(ui.px(68))}
}

func (ui *window) paintHelpDialog(dialog, dc uintptr) {
	var bounds rectangle
	getClientRect.Call(dialog, uintptr(unsafe.Pointer(&bounds)))
	p := func(n int) int32 { return int32(ui.px(n)) }
	ui.paintFill(dc, bounds, toneBackground)
	ui.paintFill(dc, rectangle{0, 0, bounds.right, p(74)}, tonePanel)
	ui.paintCut(dc, rectangle{p(28), p(62), p(105), p(68)}, p(4), toneAccent)
	ui.paintCut(dc, rectangle{p(112), p(62), p(128), p(68)}, p(4), toneShine)
	ui.paintHalftone(dc, point{p(139), p(57)})
	outline := toneOutline
	focus, _, _ := getFocus.Call()
	if id, _, _ := getControlID.Call(focus); id == idGuideBody {
		outline = toneShine
	}
	ui.paintSlab(dc, ui.helpBodyArea(bounds), toneField, outline, false)
}
