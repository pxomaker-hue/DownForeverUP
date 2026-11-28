package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/folderpick"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/install"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/winres"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/wowd"
)

const (
	idBuild = 100 + iota
	idLanguage
	idDestination
	idBrowseDestination
	idReuse
	idSource
	idBrowseSource
	idInstall
	idCancel
	idCopy
	idToggleJournal
	idInterfaceLanguage
	idHelp
	idEditionTabs
	idPageTransition
)

const canvasWidth, canvasHeight = 1016, 800
const minWindowWidth, minWindowHeight = 776, 742

const appName = "DownForeverUP!"

var gameLanguages = [localize.Count]struct {
	label, locale string
}{
	localize.French:  {"Français (frFR)", "frFR"},
	localize.English: {"English (enUS)", "enUS"},
	localize.Spanish: {"Español (esES)", "esES"},
	localize.German:  {"Deutsch (deDE)", "deDE"},
}

type window struct {
	handle, instance, scale       uintptr
	fonts                         [fontCount]uintptr
	theme                         theme
	fields                        []fieldFrame
	tabs                          uintptr
	tabUI                         editionTabUI
	pageTransition                *pageTransition
	pageBounds                    rectangle
	visibleEditions               []editionTab
	editionIndex                  int
	editionBuilds                 map[wowd.Edition][]wowd.Build
	editionForms                  [len(editions)]editionForm
	visitedEditions               [len(editions)]bool
	catalog                       []wowd.Build
	banner, subtitle, help        uintptr
	buildLabel, languageLabel     uintptr
	interfaceLabel, interfaceMenu uintptr
	build, language, note         uintptr
	destinationLabel, source      uintptr
	diskEstimate                  uintptr
	sourceLabel                   uintptr
	destination, browseDest       uintptr
	reuse, browseSource           uintptr
	installButton, cancelButton   uintptr
	progress, status              uintptr
	statusKind                    installStatus
	statusText                    localize.Text
	statusArgs                    []any
	settingsPath                  string
	lang                          localize.Language
	journalToggle, journal, copy  uintptr
	resultLabel, result           uintptr
	builds                        []wowd.Build
	job                           *job
	closing                       bool
	cancelling                    bool
	finished                      bool
	reuseVisible                  bool
	journalOpen                   bool
	compact                       bool
	artLeft, footerTop            int
	titleRule                     rectangle
}

type job struct {
	cancel context.CancelFunc
	mu     sync.Mutex
	lines  []string
	stage  install.Progress
	result string
	err    error
	done   bool
}

var activeWindow *window

func init() { runtime.LockOSThread() }

func main() {
	settingsPath, language, gameLocale := loadPreferences()
	exe, err := os.Executable()
	if err == nil {
		var builds []wowd.Build
		builds, err = wowd.ReadBuilds(filepath.Join(filepath.Dir(exe), "builds.json"), language)
		if err == nil {
			err = runWindow(builds, settingsPath, language, gameLocale)
		}
	}
	if err != nil {
		alert(err)
	}
}

func runWindow(builds []wowd.Build, settingsPath string, language localize.Language, gameLocale string) error {
	ui := &window{catalog: builds, editionBuilds: make(map[wowd.Edition][]wowd.Build), scale: 96,
		lang: language, settingsPath: settingsPath, statusText: textPrompt}
	activeWindow = ui
	defer func() { activeWindow = nil }()
	setDPIAware.Call()
	if getDPI.Find() == nil {
		if scale, _, _ := getDPI.Call(); scale > 0 {
			ui.scale = scale
		}
	}
	controls := [2]uint32{8, 0x08 | 0x20} // ICC_TAB_CLASSES | ICC_PROGRESS_CLASS
	initControls.Call(uintptr(unsafe.Pointer(&controls[0])))
	ui.instance, _, _ = getModule.Call(0)
	className := utf16("DownForeverUpWindow")
	icon, _, _ := loadIcon.Call(ui.instance, winres.IconID)
	cursor, _, _ := loadCursor.Call(0, 32512) // IDC_ARROW
	class := windowClass{procedure: syscall.NewCallback(windowProc), instance: ui.instance, icon: icon, cursor: cursor, name: className}
	if ok, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		return ui.lang.Error(textRegisterClass, err)
	}
	ui.theme = newTheme()
	releaseFonts := ui.createFonts()
	defer releaseFonts()
	defer func() {
		for _, handle := range ui.theme.brushes {
			deleteObject.Call(handle)
		}
	}()
	const style = wsOverlapped | wsClipChild
	rect := rectangle{right: int32(ui.px(canvasWidth)), bottom: int32(ui.px(canvasHeight))}
	adjustRect.Call(uintptr(unsafe.Pointer(&rect)), style, 0, 0)
	width, height := int(rect.right-rect.left), int(rect.bottom-rect.top)
	screenW, _, _ := screenMetric.Call(0)
	screenH, _, _ := screenMetric.Call(1)
	width = min(width, max(ui.px(minWindowWidth), int(screenW)-32))
	height = min(height, max(ui.px(minWindowHeight), int(screenH)-62))
	x, y := max(0, (int(screenW)-width)/2), max(0, (int(screenH)-height)/2)
	handle, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf16(appName))), style,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, ui.instance, 0)
	if handle == 0 {
		return ui.lang.Error(textCreateWindow, err)
	}
	ui.handle = handle
	ui.tintCaption(handle)
	if err := ui.createControls(gameLanguageIndex(gameLocale)); err != nil {
		destroyWindow.Call(handle)
		return err
	}
	if id, _, err := setTimer.Call(handle, 1, 120, 0); id == 0 {
		destroyWindow.Call(handle)
		return ui.lang.Error(textRefreshWindow, err)
	}
	ui.layout()
	showWindow.Call(handle, 5)
	if len(ui.visibleEditions) == 0 {
		setFocus.Call(ui.help)
	} else {
		setFocus.Call(ui.tabs)
	}
	return ui.messageLoop()
}

func (ui *window) px(n int) int { return (n*int(ui.scale) + 48) / 96 }

func (ui *window) control(parent uintptr, class, label string, id, style, exStyle, font uintptr) uintptr {
	h, _, _ := createWindowEx.Call(exStyle, uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(label))),
		wsChild|wsVisible|style, 0, 0, 0, 0, parent, id, ui.instance, 0)
	if h != 0 {
		send(h, wmSetFont, ui.fonts[font], 0)
	}
	return h
}

func (ui *window) createControls(gameLanguage int) error {
	label := func(text string, font uintptr) uintptr { return ui.control(ui.handle, "STATIC", text, 0, 0, 0, font) }
	edit := func(id, style, font uintptr) uintptr {
		var edge uintptr
		if ui.theme.contrast {
			edge = wsExEdge
		}
		return ui.control(ui.handle, "EDIT", "", id, wsTabStop|style, edge, font)
	}
	button := func(text string, id, style uintptr) uintptr {
		if style == 0 && !ui.theme.contrast {
			style = bsOwnerDraw
		}
		return ui.control(ui.handle, "BUTTON", text, id, wsTabStop|style, 0, fontButton)
	}
	combo := func(id uintptr) uintptr {
		style := uintptr(3) // CBS_DROPDOWNLIST
		if !ui.theme.contrast {
			style |= 0x0210 // CBS_OWNERDRAWFIXED | CBS_HASSTRINGS
		}
		return ui.control(ui.handle, "COMBOBOX", "", id, wsTabStop|wsVScroll|style, 0, fontBody)
	}
	ui.banner = label(appName, fontTitle)
	ui.subtitle = label("", fontBody)
	ui.tabs = ui.control(ui.handle, "SysTabControl32", "", idEditionTabs, wsTabStop|tcsEditionTabs, 0, fontButton)
	ui.help = button("", idHelp, 0)
	ui.buildLabel = label("", fontLabel)
	ui.build = combo(idBuild)
	ui.languageLabel = label("", fontLabel)
	ui.language = combo(idLanguage)
	ui.note = ui.control(ui.handle, "STATIC", "", 0, 0x0080, 0, fontBody) // SS_NOPREFIX, notes may contain ampersands
	ui.destinationLabel = label("", fontLabel)
	ui.destination = edit(idDestination, esAutoHScroll, fontBody)
	ui.diskEstimate = ui.control(ui.handle, "STATIC", "", 0, 1|0x0200, 0, fontLabel) // SS_CENTER | SS_CENTERIMAGE
	ui.browseDest = button("", idBrowseDestination, 0)
	ui.reuse = button("", idReuse, bsAutoCheckBox)
	ui.sourceLabel = label("", fontBody)
	ui.source = edit(idSource, esAutoHScroll, fontBody)
	ui.browseSource = button("", idBrowseSource, 0)
	ui.installButton = button("", idInstall, 0)
	ui.cancelButton = button("", idCancel, 0)
	ui.progress = ui.control(ui.handle, "msctls_progress32", "", 0, 1, 0, 0)
	ui.status = label("", fontLabel)
	ui.resultLabel = label("", fontLabel)
	ui.result = edit(0, esReadOnly|esAutoHScroll, fontBody)
	ui.journalToggle = button("", idToggleJournal, 0)
	ui.journal = edit(0, esMultiLine|esReadOnly|esAutoVScroll|wsVScroll, fontJournal)
	ui.copy = button("", idCopy, 0)
	ui.interfaceLabel = label("", fontLabel)
	ui.interfaceMenu = combo(idInterfaceLanguage)
	for _, handle := range []uintptr{ui.banner, ui.subtitle, ui.tabs, ui.help, ui.buildLabel, ui.build, ui.languageLabel, ui.language, ui.note,
		ui.destinationLabel, ui.destination, ui.diskEstimate, ui.browseDest, ui.reuse, ui.sourceLabel, ui.source, ui.browseSource, ui.installButton,
		ui.cancelButton, ui.progress, ui.status, ui.journalToggle, ui.journal, ui.copy, ui.resultLabel, ui.result,
		ui.interfaceLabel, ui.interfaceMenu} {
		if handle == 0 {
			return ui.lang.Error(textCreateControl)
		}
	}

	for lang := localize.French; lang < localize.Count; lang++ {
		sendMessage.Call(ui.interfaceMenu, cbAddString, 0, uintptr(unsafe.Pointer(utf16(lang.Name()))))
	}
	if !ui.initEditions() || !ui.fillGameLanguages(gameLanguage) ||
		send(ui.interfaceMenu, cbSetCurSel, uintptr(ui.lang), 0) < 0 {
		return ui.lang.Error(textInitLists)
	}
	for _, handle := range []uintptr{ui.build, ui.language, ui.interfaceMenu} {
		send(handle, cbSetItemHeight, ^uintptr(0), uintptr(ui.px(33)))
		send(handle, cbSetItemHeight, 0, uintptr(ui.px(32)))
	}
	for _, handle := range []uintptr{ui.destination, ui.source, ui.journal, ui.result} {
		margin := uintptr(ui.px(9))
		send(handle, emSetMargins, 3, margin|margin<<16)
	}
	send(ui.progress, pbmSetRange32, 0, 100)
	if !ui.theme.contrast {
		send(ui.progress, pbmSetBarColor, 0, ui.theme.colors[toneAccent])
		send(ui.progress, pbmSetBkColor, 0, ui.theme.colors[toneField])
		ui.styleNativeControls()
	}
	send(ui.journal, emSetLimitText, 8<<20, 0)
	ui.visibility(ui.progress, false)
	ui.setJournal(false)
	ui.updateForm()
	ui.applyLanguage(ui.lang)
	ui.showResult("")
	return nil
}

func (ui *window) layout() {
	var rect rectangle
	getClientRect.Call(ui.handle, uintptr(unsafe.Pointer(&rect)))
	w, h := int(rect.right)*96/int(ui.scale), int(rect.bottom)*96/int(ui.scale)
	if w < 700 || h < 590 {
		return
	}
	place := func(handle uintptr, left, top, width, height int) {
		setWindowPos.Call(handle, 0, uintptr(ui.px(left)), uintptr(ui.px(top)), uintptr(ui.px(width)), uintptr(ui.px(height)),
			swpNoZOrder|swpNoRedraw|swpNoActivate|swpNoCopyBits)
	}
	ui.fields = ui.fields[:0]
	edit := func(handle uintptr, left, top, width, height int, multiline bool) {
		if ui.theme.contrast {
			place(handle, left, top, width, height)
			return
		}
		area := rectangle{int32(ui.px(left)), int32(ui.px(top)), int32(ui.px(left + width)), int32(ui.px(top + height))}
		ui.fields = append(ui.fields, fieldFrame{handle, area})
		padding := 7
		if multiline {
			padding = 5
		}
		place(handle, left+4, top+padding, width-9, height-padding*2)
	}
	const inset, browseWidth = 45, 122
	fieldWidth := min(470, w/2-5)
	right := inset + fieldWidth
	ui.artLeft = right + 10
	compact := w < 870 || h < 750
	if compact != ui.compact || ui.footerTop == 0 {
		font := ui.fonts[fontTitle]
		if compact {
			font = ui.fonts[fontTitleCompact]
		}
		send(ui.banner, wmSetFont, font, 0)
		ui.compact = compact
	}
	titleTop, titleHeight, subtitleSpace := 21, 79, 50
	buildRow, destinationRow, sourceRow, actionHeight := 66, 105, 62, 54
	if compact {
		titleTop, titleHeight, subtitleSpace = 15, 61, 42
		buildRow, destinationRow, sourceRow, actionHeight = 62, 98, 57, 46
	}
	if count := len(ui.visibleEditions); count > 0 {
		const tabsInset, tabsTop, rowHeight = 27, 12, 32
		tabWidth := w - 2*tabsInset
		rows := (count + editionColumns - 1) / editionColumns
		place(ui.tabs, tabsInset, tabsTop, tabWidth, rows*rowHeight+3)
		// Leave space for Win32's margins and gaps between buttons.
		cellWidth := ui.px((tabWidth-14)/min(count, editionColumns) - 4)
		send(ui.tabs, tcmSetItemSize, 0, uintptr(cellWidth)|uintptr(ui.px(29))<<16)
		titleGap := 18
		if compact && rows > 1 {
			titleGap = 8
		}
		titleTop += rows*rowHeight + titleGap
	}
	y := titleTop + titleHeight
	place(ui.banner, inset-4, titleTop, fieldWidth+12, titleHeight)
	ruleStart := inset + 101
	if compact {
		ruleStart = inset + 83
	}
	ui.titleRule = rectangle{int32(ui.px(ruleStart)), int32(ui.px(y + 3)), int32(ui.px(ruleStart + 83)), int32(ui.px(y + 10))}
	place(ui.subtitle, inset, y+13, fieldWidth, 23)
	place(ui.help, w-136, titleTop+5, 108, 34)
	y += subtitleSpace
	formTop := y
	languageWidth := min(171, fieldWidth*45/100)
	buildWidth := fieldWidth - languageWidth - 12
	place(ui.buildLabel, inset, y, buildWidth, 21)
	place(ui.build, inset, y+24, buildWidth, 235)
	place(ui.languageLabel, right-languageWidth, y, languageWidth, 21)
	place(ui.language, right-languageWidth, y+24, languageWidth, 195)
	y += buildRow
	// Reserve the same two-line note area as Forever, even when a build has no note.
	const noteHeight = 38
	place(ui.note, inset, y-4, fieldWidth, noteHeight)
	y += noteHeight + 5
	const estimateWidth = 186
	place(ui.destinationLabel, inset, y, fieldWidth-estimateWidth-8, 21)
	place(ui.diskEstimate, right-estimateWidth, y-7, estimateWidth, 30)
	edit(ui.destination, inset, y+24, fieldWidth-browseWidth-12, 34, false)
	place(ui.browseDest, right-browseWidth, y+24, browseWidth, 34)
	place(ui.reuse, inset, y+68, fieldWidth, 27)
	y += destinationRow
	if ui.reuseVisible {
		place(ui.sourceLabel, inset, y-6, fieldWidth, 20)
		edit(ui.source, inset, y+15, fieldWidth-browseWidth-12, 34, false)
		place(ui.browseSource, right-browseWidth, y+15, browseWidth, 34)
		y += sourceRow
	}
	place(ui.installButton, inset, y, fieldWidth-114, actionHeight)
	place(ui.cancelButton, right-102, y, 102, actionHeight)
	place(ui.progress, inset, y+actionHeight+12, fieldWidth, 14)
	place(ui.status, inset, y+actionHeight+30, fieldWidth, 44)
	y += actionHeight + 74
	const footerRow, footerInset = 48, 28
	resultHeight, journalHeight := 0, 0
	if ui.finished {
		resultHeight = 47
	}
	if ui.journalOpen {
		journalHeight = min(153, max(30, h-y-footerRow-resultHeight))
	}
	ui.footerTop = h - footerRow - resultHeight - journalHeight
	formBottom := y
	if !ui.reuseVisible {
		formBottom += sourceRow
	}
	ui.pageBounds = rectangle{
		left: int32(ui.px(inset - 8)), top: int32(ui.px(formTop - 4)),
		right: int32(ui.px(right + 8)), bottom: int32(ui.px(min(ui.footerTop, formBottom+4))),
	}
	y = ui.footerTop
	if ui.finished {
		place(ui.resultLabel, footerInset, y+14, 175, 22)
		edit(ui.result, footerInset+181, y+7, w-footerInset*2-181, 34, false)
		y += resultHeight
	}
	const interfaceWidth, interfaceLabelWidth = 139, 105
	interfaceLeft := w - footerInset - interfaceWidth
	place(ui.journalToggle, footerInset, y+8, 214, 32)
	place(ui.interfaceLabel, interfaceLeft-interfaceLabelWidth, y+15, interfaceLabelWidth-8, 20)
	place(ui.interfaceMenu, interfaceLeft, y+4, interfaceWidth, 160)
	if ui.journalOpen {
		place(ui.copy, interfaceLeft-interfaceLabelWidth-172, y+8, 160, 32)
		edit(ui.journal, footerInset, y+footerRow, w-footerInset*2, journalHeight-8, true)
	}
	// Paint the background and all child controls after their final positions are set.
	redrawWindow.Call(ui.handle, 0, 0, rdwInvalidate|rdwErase|rdwAllChildren|rdwFrame)
}

func windowProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	ui := activeWindow
	if ui == nil {
		result, _, _ := defaultProc.Call(hwnd, uintptr(msg), wParam, lParam)
		return result
	}
	switch msg {
	case wmGetMinMax:
		var info minMaxInfo
		copyMemory.Call(uintptr(unsafe.Pointer(&info)), lParam, unsafe.Sizeof(info))
		info.minTrack = point{int32(ui.px(minWindowWidth)), int32(ui.px(minWindowHeight))}
		copyMemory.Call(lParam, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
		return 0
	case wmEraseBkgnd:
		return 1 // The buffered WM_PAINT already supplies the entire background.
	case wmPaint:
		var paint paintInfo
		dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		if dc != 0 {
			var area rectangle
			getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&area)))
			paintBuffered(dc, area, func(buffer uintptr, bounds rectangle) {
				ui.paint(buffer, bounds.right, bounds.bottom)
			})
			endPaint.Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		}
		return 0
	case wmPrintClient:
		var rect rectangle
		getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
		ui.paint(wParam, rect.right, rect.bottom)
		return 0
	case wmColorEdit, wmColorStatic, wmColorList, wmColorButton:
		if lParam != 0 {
			return ui.controlColor(wParam, lParam, msg)
		}
	case wmDrawItem:
		var item drawItem
		copyMemory.Call(uintptr(unsafe.Pointer(&item)), lParam, unsafe.Sizeof(item))
		if ui.drawControl(item) {
			return 1
		}
	case wmSize:
		ui.stopPageTransition()
		if ui.journal != 0 {
			ui.layout()
		}
		return 0
	case wmCommand:
		if ui.journal != 0 {
			ui.stopPageTransition()
			ui.command(uint16(wParam), uint16(wParam>>16))
		}
		return 0
	case wmNotify:
		if lParam != 0 && wParam == idEditionTabs && ui.journal != 0 {
			var notice notifyHeader
			copyMemory.Call(uintptr(unsafe.Pointer(&notice)), lParam, unsafe.Sizeof(notice))
			if notice.from == ui.tabs && notice.code == tcnSelChange {
				ui.switchEdition(send(ui.tabs, tcmGetCurSel, 0, 0))
				return 0
			}
		}
	case wmTimer:
		switch wParam {
		case 1:
			ui.poll()
		case tabMotionTimer:
			ui.tickTabMotion()
		}
		return 0
	case wmClose:
		if ui.job != nil {
			ui.closing = true
			ui.stopJob()
		} else {
			destroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroy:
		ui.stopPageTransition()
		killTimer.Call(hwnd, 1)
		killTimer.Call(hwnd, tabMotionTimer)
		postQuit.Call(0)
		return 0
	}
	result, _, _ := defaultProc.Call(hwnd, uintptr(msg), wParam, lParam)
	return result
}

func (ui *window) command(id, code uint16) {
	if code == 0x0100 || code == 0x0200 { // EN_SETFOCUS / EN_KILLFOCUS
		invalidate.Call(ui.handle, 0, 1)
	}
	switch id {
	case 2: // IDCANCEL from Escape in IsDialogMessage.
		if ui.journalOpen {
			ui.setJournal(false)
		}
	case idBuild, idLanguage:
		if code == cbnSelChange {
			if id == idLanguage {
				ui.saveLanguages()
			}
			ui.resetResult()
			ui.updateNote()
			ui.updateForm()
		}
	case idInterfaceLanguage:
		if code == cbnSelChange {
			selection := send(ui.interfaceMenu, cbGetCurSel, 0, 0)
			if selection >= 0 && selection < int(localize.Count) {
				ui.applyLanguage(localize.Language(selection))
				ui.saveLanguages()
			}
		}
	case idDestination:
		if code == 0x0300 { // EN_CHANGE
			ui.resetResult()
		}
	case idBrowseDestination, idBrowseSource:
		if code == 0 && ui.job == nil {
			ui.browse(id == idBrowseDestination)
		}
	case idHelp:
		if code == 0 {
			ui.showHelp()
		}
	case idReuse:
		if code == 0 {
			ui.updateForm()
		}
	case idInstall:
		if code == 0 && ui.job == nil {
			ui.startJob()
		}
	case idCancel:
		if code == 0 && ui.job != nil {
			ui.stopJob()
		}
	case idToggleJournal:
		if code == 0 {
			ui.setJournal(!ui.journalOpen)
		}
	case idCopy:
		if code == 0 {
			var start, end uint32
			sendMessage.Call(ui.journal, emGetSel, uintptr(unsafe.Pointer(&start)), uintptr(unsafe.Pointer(&end)))
			send(ui.journal, emSetSel, 0, ^uintptr(0))
			send(ui.journal, wmCopy, 0, 0)
			send(ui.journal, emSetSel, uintptr(start), uintptr(end))
		}
	}
}

func (ui *window) choice() (wowd.Build, string) {
	locale := ui.gameLocale()
	index := send(ui.build, cbGetCurSel, 0, 0)
	if index < 0 || index >= len(ui.builds) {
		return wowd.Build{}, locale
	}
	return ui.builds[index], locale
}

func (ui *window) updateNote() {
	build, locale := ui.choice()
	ui.updateDiskEstimate(build, locale)
	note := strings.TrimSpace(build.Note)
	var missing []string
	if strings.TrimSpace(build.BuildConfig) == "" {
		missing = append(missing, "build_config")
	}
	if strings.TrimSpace(build.CDNConfig) == "" {
		missing = append(missing, "cdn_config")
	}
	switch {
	case build.BuildID == 0:
		note = ui.lang.String(textNoInstallableBuild)
	case build.Unavailable:
		note = ui.lang.String(textEditionBuildUnavailable)
	case len(missing) > 0:
		note = ui.lang.Format(textMissingKeys, strings.Join(missing, " "+ui.lang.String(textAnd)+" "))
	}
	ui.visibility(ui.note, note != "")
	setText(ui.note, note)
}

func (ui *window) updateDiskEstimate(build wowd.Build, locale string) {
	ui.visibility(ui.diskEstimate, build.Installable())
	if !build.Installable() {
		return
	}
	caption := ui.lang.String(textDiskUnknown)
	size, format := build.DiskBytes[locale], textDiskEstimate
	if size == 0 {
		format = textDiskReference
		for _, candidate := range ui.builds {
			if candidate.Installable() {
				size = max(size, candidate.DiskBytes[locale])
			}
		}
	}
	if size != 0 {
		const bytesPerGB = 1_000_000_000
		caption = ui.lang.Format(format, 1+(size-1)/bytesPerGB)
	}
	setText(ui.diskEstimate, caption)
}

func (ui *window) browse(destination bool) {
	if len(ui.visibleEditions) == 0 {
		return
	}
	field := ui.source
	title := ui.lang.String(textChooseSource)
	start := textOf(field)
	if destination {
		field = ui.destination
		title = ui.lang.String(textChooseDestination)
		start = ""
		if path := textOf(field); filepath.IsAbs(path) {
			start = filepath.Dir(path)
		}
	}
	path, err := folderpick.Pick(title, start)
	if errors.Is(err, folderpick.ErrCancelled) {
		return
	}
	if err != nil {
		ui.showError(err)
		return
	}
	if destination {
		build, locale := ui.choice()
		path = filepath.Join(path, ui.visibleEditions[ui.editionIndex].folder+" "+build.Version+" "+locale)
	}
	setText(field, path)
}

func (ui *window) updateForm() {
	ui.applyFormState()
	ui.layout()
}

func (ui *window) applyFormState() {
	idle := ui.job == nil
	build, _ := ui.choice()
	enable(ui.tabs, idle)
	enable(ui.build, idle && len(ui.builds) > 0)
	for _, h := range []uintptr{ui.language, ui.destination, ui.browseDest, ui.reuse, ui.installButton} {
		enable(h, idle && build.Installable())
	}
	ui.reuseVisible = send(ui.reuse, bmGetCheck, 0, 0) == 1
	for _, h := range []uintptr{ui.sourceLabel, ui.source, ui.browseSource} {
		ui.visibility(h, ui.reuseVisible)
	}
	enable(ui.source, idle && build.Installable() && ui.reuseVisible)
	enable(ui.browseSource, idle && build.Installable() && ui.reuseVisible)
	enable(ui.cancelButton, !idle)
	ui.refreshStatus()
}

func (ui *window) visibility(handle uintptr, visible bool) {
	var show uintptr
	if visible {
		show = 8 // SW_SHOWNA
	}
	showWindow.Call(handle, show)
}

func (ui *window) resetResult() {
	if ui.finished {
		ui.showResult("")
		send(ui.progress, pbmSetPos, 0, 0)
		ui.visibility(ui.progress, false)
		ui.setStatus(statusIdle, textPrompt)
	}
}

func (ui *window) showResult(path string) {
	ui.setResult(path)
	ui.layout()
}

func (ui *window) setResult(path string) {
	ui.finished = path != ""
	setText(ui.result, path)
	ui.visibility(ui.resultLabel, ui.finished)
	ui.visibility(ui.result, ui.finished)
}

func (ui *window) setJournal(open bool) {
	ui.journalOpen = open
	if focus, _, _ := getFocus.Call(); !open && (focus == ui.journal || focus == ui.copy) {
		setFocus.Call(ui.journalToggle)
	}
	ui.updateJournalCaption()
	ui.visibility(ui.journal, open)
	ui.visibility(ui.copy, open)
	ui.layout()
}

func (ui *window) updateJournalCaption() {
	caption := textShowJournal
	if ui.journalOpen {
		caption = textHideJournal
	}
	setText(ui.journalToggle, ui.lang.String(caption))
}

func (ui *window) appendLog(text string) {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
	length, _, _ := getTextLength.Call(ui.journal)
	send(ui.journal, emSetSel, length, length)
	sendMessage.Call(ui.journal, emReplaceSel, 0, uintptr(unsafe.Pointer(utf16(text+"\r\n"))))
	send(ui.journal, emScrollCaret, 0, 0)
}

func (ui *window) showError(err error) {
	ui.setStatus(statusError, textErrorStatus)
	ui.appendLog(ui.lang.Format(textError, err))
	if !ui.journalOpen {
		ui.setJournal(true)
	}
}

func (ui *window) startJob() {
	build, locale := ui.choice()
	if !build.Installable() {
		return
	}
	ui.showResult("")
	setText(ui.journal, "")
	send(ui.progress, pbmSetPos, 0, 0)
	request := wowd.Request{Build: build, Locale: locale, Language: ui.lang, Destination: textOf(ui.destination)}
	if send(ui.reuse, bmGetCheck, 0, 0) == 1 {
		request.Source = strings.TrimSpace(textOf(ui.source))
		if request.Source == "" {
			ui.showError(ui.lang.Error(textSourceMissing))
			return
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	work := &job{cancel: cancel}
	request.Log = func(line string) {
		work.mu.Lock()
		work.lines = append(work.lines, line)
		work.mu.Unlock()
	}
	request.Progress = func(stage install.Progress) {
		work.mu.Lock()
		work.stage = stage
		work.mu.Unlock()
	}
	ui.job = work
	ui.cancelling = false
	ui.visibility(ui.progress, true)
	ui.updateForm()
	setFocus.Call(ui.cancelButton)
	ui.setStatus(statusWorking, textPreparing)
	go func() {
		defer cancel()
		path, err := request.Install(ctx)
		work.mu.Lock()
		work.result, work.err, work.done = path, err, true
		work.mu.Unlock()
	}()
}

func (ui *window) stopJob() {
	ui.job.cancel()
	ui.cancelling = true
	enable(ui.cancelButton, false)
	ui.setStatus(statusStopped, textCancelling)
}

func (ui *window) poll() {
	if ui.job == nil {
		return
	}
	work := ui.job
	work.mu.Lock()
	lines, stage, done, result, err := work.lines, work.stage, work.done, work.result, work.err
	work.lines, work.stage = nil, install.Progress{}
	work.mu.Unlock()
	if len(lines) > 0 {
		ui.appendLog(strings.Join(lines, "\n"))
	}
	if !done {
		if stage.Total > 0 && !ui.cancelling {
			message := textLooseProgress
			if stage.Phase == "data" {
				message = textDataProgress
			}
			send(ui.progress, pbmSetPos, uintptr(stage.Done*100/stage.Total), 0)
			ui.setStatus(statusWorking, message, stage.Done, stage.Total)
		}
		return
	}
	ui.job = nil
	if ui.closing {
		destroyWindow.Call(ui.handle)
		return
	}
	ui.updateForm()
	setFocus.Call(ui.installButton)
	switch {
	case errors.Is(err, context.Canceled):
		ui.setStatus(statusStopped, textCancelled)
		ui.appendLog(ui.lang.String(textCancelledLog))
	case err != nil:
		ui.showError(err)
	default:
		send(ui.progress, pbmSetPos, 100, 0)
		ui.setStatus(statusSuccess, textFinished)
		ui.showResult(result)
		ui.appendLog(ui.lang.Format(textSelectFolder, result))
	}
}
