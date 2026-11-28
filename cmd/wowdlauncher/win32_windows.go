package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	ntdll    = syscall.NewLazyDLL("ntdll.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	createWindowEx         = user32.NewProc("CreateWindowExW")
	defaultProc            = user32.NewProc("DefWindowProcW")
	registerClass          = user32.NewProc("RegisterClassW")
	loadCursor             = user32.NewProc("LoadCursorW")
	loadIcon               = user32.NewProc("LoadIconW")
	getMessage             = user32.NewProc("GetMessageW")
	dialogMessage          = user32.NewProc("IsDialogMessageW")
	modalDialog            = user32.NewProc("DialogBoxIndirectParamW")
	endDialog              = user32.NewProc("EndDialog")
	translate              = user32.NewProc("TranslateMessage")
	dispatch               = user32.NewProc("DispatchMessageW")
	postQuit               = user32.NewProc("PostQuitMessage")
	destroyWindow          = user32.NewProc("DestroyWindow")
	showWindow             = user32.NewProc("ShowWindow")
	enableWindow           = user32.NewProc("EnableWindow")
	isWindowEnabled        = user32.NewProc("IsWindowEnabled")
	isWindowVisible        = user32.NewProc("IsWindowVisible")
	isIconic               = user32.NewProc("IsIconic")
	getControlID           = user32.NewProc("GetDlgCtrlID")
	redrawWindow           = user32.NewProc("RedrawWindow")
	sendMessage            = user32.NewProc("SendMessageW")
	getTextLength          = user32.NewProc("GetWindowTextLengthW")
	getWindowText          = user32.NewProc("GetWindowTextW")
	setWindowText          = user32.NewProc("SetWindowTextW")
	getModule              = kernel32.NewProc("GetModuleHandleW")
	adjustRect             = user32.NewProc("AdjustWindowRectEx")
	screenMetric           = user32.NewProc("GetSystemMetrics")
	setDPIAware            = user32.NewProc("SetProcessDPIAware")
	getDPI                 = user32.NewProc("GetDpiForSystem")
	setTimer               = user32.NewProc("SetTimer")
	killTimer              = user32.NewProc("KillTimer")
	messageBox             = user32.NewProc("MessageBoxW")
	fillRect               = user32.NewProc("FillRect")
	getClientRect          = user32.NewProc("GetClientRect")
	getFocus               = user32.NewProc("GetFocus")
	setFocus               = user32.NewProc("SetFocus")
	trackMouseEvent        = user32.NewProc("TrackMouseEvent")
	notifyWinEvent         = user32.NewProc("NotifyWinEvent")
	createBrush            = gdi32.NewProc("CreateSolidBrush")
	setDCBrushColor        = gdi32.NewProc("SetDCBrushColor")
	createFont             = gdi32.NewProc("CreateFontW")
	addMemoryFont          = gdi32.NewProc("AddFontMemResourceEx")
	removeMemoryFont       = gdi32.NewProc("RemoveFontMemResourceEx")
	deleteObject           = gdi32.NewProc("DeleteObject")
	setTextColor           = gdi32.NewProc("SetTextColor")
	setBkColor             = gdi32.NewProc("SetBkColor")
	initControls           = comctl32.NewProc("InitCommonControlsEx")
	copyMemory             = ntdll.NewProc("RtlMoveMemory")
	frameRect              = user32.NewProc("FrameRect")
	drawText               = user32.NewProc("DrawTextW")
	invalidate             = user32.NewProc("InvalidateRect")
	systemColor            = user32.NewProc("GetSysColor")
	systemParams           = user32.NewProc("SystemParametersInfoW")
	setBkMode              = gdi32.NewProc("SetBkMode")
	selectObject           = gdi32.NewProc("SelectObject")
	stretchDIBits          = gdi32.NewProc("StretchDIBits")
	setStretchMode         = gdi32.NewProc("SetStretchBltMode")
	dwmAttribute           = dwmapi.NewProc("DwmSetWindowAttribute")
	beginPaint             = user32.NewProc("BeginPaint")
	endPaint               = user32.NewProc("EndPaint")
	stockObject            = gdi32.NewProc("GetStockObject")
	fillPolygon            = gdi32.NewProc("Polygon")
	fillEllipse            = gdi32.NewProc("Ellipse")
	setSubclass            = comctl32.NewProc("SetWindowSubclass")
	defSubclass            = comctl32.NewProc("DefSubclassProc")
	removeSubclass         = comctl32.NewProc("RemoveWindowSubclass")
	getWindowRect          = user32.NewProc("GetWindowRect")
	clientToScreen         = user32.NewProc("ClientToScreen")
	getWindowDC            = user32.NewProc("GetWindowDC")
	getDC                  = user32.NewProc("GetDC")
	releaseDC              = user32.NewProc("ReleaseDC")
	updateLayeredWindow    = user32.NewProc("UpdateLayeredWindow")
	createCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	createCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	createDIBSection       = gdi32.NewProc("CreateDIBSection")
	setViewportOrigin      = gdi32.NewProc("SetViewportOrgEx")
	saveDC                 = gdi32.NewProc("SaveDC")
	restoreDC              = gdi32.NewProc("RestoreDC")
	intersectClipRect      = gdi32.NewProc("IntersectClipRect")
	bitBlt                 = gdi32.NewProc("BitBlt")
	gdiFlush               = gdi32.NewProc("GdiFlush")
	deleteDC               = gdi32.NewProc("DeleteDC")
	getScrollInfo          = user32.NewProc("GetScrollBarInfo")
	getWindowLong          = user32.NewProc("GetWindowLongW")
	setWindowLong          = user32.NewProc("SetWindowLongW")
	setWindowPos           = user32.NewProc("SetWindowPos")
)

const (
	wmDestroy     = 0x0002
	wmSize        = 0x0005
	wmSetFocus    = 0x0007
	wmKillFocus   = 0x0008
	wmEnable      = 0x000A
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmGetMinMax   = 0x0024
	wmDrawItem    = 0x002B
	wmSetFont     = 0x0030
	wmSetText     = 0x000C
	wmNCDestroy   = 0x0082
	wmNCPaint     = 0x0085
	wmKeyDown     = 0x0100
	wmSysKeyDown  = 0x0104
	wmCommand     = 0x0111
	wmNotify      = 0x004E
	wmTimer       = 0x0113
	wmVScroll     = 0x0115
	wmColorEdit   = 0x0133
	wmColorList   = 0x0134
	wmColorButton = 0x0135
	wmColorStatic = 0x0138
	wmCopy        = 0x0301
	wmMouseWheel  = 0x020A
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmMouseLeave  = 0x02A3
	wmPrint       = 0x0317
	wmPrintClient = 0x0318

	swpNoZOrder   = 0x0004
	swpNoRedraw   = 0x0008
	swpNoActivate = 0x0010
	swpShowWindow = 0x0040
	swpNoCopyBits = 0x0100

	rdwInvalidate  = 0x0001
	rdwErase       = 0x0004
	rdwAllChildren = 0x0080
	rdwUpdateNow   = 0x0100
	rdwFrame       = 0x0400

	wsChild      = 0x40000000
	wsVisible    = 0x10000000
	wsClipChild  = 0x02000000
	wsOverlapped = 0x00CF0000
	wsVScroll    = 0x00200000
	wsTabStop    = 0x00010000
	wsExEdge     = 0x00000200

	cbAddString     = 0x0143
	cbGetCurSel     = 0x0147
	cbSetCurSel     = 0x014E
	cbShowDropDown  = 0x014F
	cbResetContent  = 0x014B
	cbSetItemHeight = 0x0153
	cbGetDropped    = 0x0157
	cbnSelChange    = 1
	bsAutoCheckBox  = 3
	bsOwnerDraw     = 0xB
	bmGetCheck      = 0x00F0
	bmSetCheck      = 0x00F1
	esAutoHScroll   = 0x0080
	esReadOnly      = 0x0800
	esMultiLine     = 0x0004
	esAutoVScroll   = 0x0040
	emGetSel        = 0x00B0
	emSetSel        = 0x00B1
	emScrollCaret   = 0x00B7
	emReplaceSel    = 0x00C2
	emSetLimitText  = 0x00C5
	emSetMargins    = 0x00D3
	pbmSetPos       = 0x0402
	pbmSetRange32   = 0x0406
	pbmSetBarColor  = 0x0409
	pbmSetBkColor   = 0x2001
	pbmGetPos       = 0x0408
)

type rectangle struct{ left, top, right, bottom int32 }

type point struct{ x, y int32 }

type paintInfo struct {
	dc              uintptr
	erase           int32
	area            rectangle
	restore, update int32
	reserved        [32]byte
}

type scrollBarInfo struct {
	size                                    uint32
	area                                    rectangle
	button, thumbTop, thumbBottom, reserved int32
	state                                   [6]uint32
}

type minMaxInfo struct{ reserved, maxSize, maxPosition, minTrack, maxTrack point }

type drawItem struct {
	class, id, item, action, state uint32
	window, dc                     uintptr
	area                           rectangle
	data                           uintptr
}

type windowClass struct {
	style                         uint32
	procedure                     uintptr
	classExtra, windowExtra       int32
	instance, icon, cursor, brush uintptr
	menu, name                    *uint16
}

type message struct {
	window         uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	position       point
	private        uint32
}

func utf16(text string) *uint16 {
	ptr, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		ptr, _ = syscall.UTF16PtrFromString("Texte invalide")
	}
	return ptr
}

func setText(handle uintptr, text string) {
	setWindowText.Call(handle, uintptr(unsafe.Pointer(utf16(text))))
}

func textOf(handle uintptr) string {
	length, _, _ := getTextLength.Call(handle)
	buf := make([]uint16, length+1)
	getWindowText.Call(handle, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func send(handle uintptr, message, wParam, lParam uintptr) int {
	result, _, _ := sendMessage.Call(handle, message, wParam, lParam)
	return int(result)
}

func enable(handle uintptr, enabled bool) {
	var value uintptr
	if enabled {
		value = 1
	}
	enableWindow.Call(handle, value)
}

func (ui *window) tintCaption(handle uintptr) {
	if !ui.theme.contrast && dwmAttribute.Find() == nil {
		dark := uint32(1)
		dwmAttribute.Call(handle, 20, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark)) // DWMWA_USE_IMMERSIVE_DARK_MODE
	}
}

func alert(err error) {
	messageBox.Call(0, uintptr(unsafe.Pointer(utf16(err.Error()))), uintptr(unsafe.Pointer(utf16(appName))), 0x10)
}

func (ui *window) messageLoop() error {
	var msg message
	for {
		result, _, err := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		switch int32(result) {
		case 0:
			return nil
		case -1:
			return ui.lang.Error(textReadWindow, err)
		}
		ui.updateTabInput(msg.id)
		switch msg.id {
		case wmKeyDown, wmSysKeyDown, wmLButtonDown, wmMouseWheel:
			if msg.window != ui.tabs {
				ui.stopPageTransition()
			}
		}
		if ui.handleEditionKey(msg) {
			continue
		}
		if msg.id == wmKeyDown && msg.wParam == 13 { // VK_RETURN
			switch msg.window {
			case ui.help, ui.installButton, ui.cancelButton, ui.browseDest, ui.browseSource, ui.journalToggle, ui.copy:
				// Owner-drawn push buttons keep native Space handling, but need Enter in a modeless window.
				if enabled, _, _ := isWindowEnabled.Call(msg.window); enabled != 0 && msg.lParam&(1<<30) == 0 {
					id, _, _ := getControlID.Call(msg.window)
					ui.command(uint16(id), 0)
				}
				continue
			}
		}
		if handled, _, _ := dialogMessage.Call(ui.handle, uintptr(unsafe.Pointer(&msg))); handled == 0 {
			translate.Call(uintptr(unsafe.Pointer(&msg)))
			dispatch.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
}
