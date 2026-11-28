package main

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/wowd"
)

func TestEditionTabNavigation(t *testing.T) {
	builds, err := wowd.ReadBuilds(filepath.Join(t.TempDir(), "builds.json"), localize.French)
	if err != nil {
		t.Fatal(err)
	}
	builds = append(builds, wowd.Build{Edition: wowd.Midnight, Version: "12.0.1.1", BuildID: 1, Unavailable: true})
	ui := newEditionTestWindow(t, builds)
	ui.updateTabInput(wmKeyDown)
	if !ui.tabUI.keyboard {
		t.Fatal("keyboard input did not enable the focus cue")
	}
	ui.updateTabInput(wmLButtonDown)
	if ui.tabUI.keyboard {
		t.Fatal("pointer input kept the keyboard focus cue")
	}
	wantTabs := []string{"Forever", "Classic Era", "TBC", "Pandaria", "Midnight"}
	if result := send(ui.tabs, 0x1304, 0, 0); result != len(wantTabs) { // TCM_GETITEMCOUNT
		t.Fatalf("native tab count = %d", result)
	}
	var tabBounds rectangle
	getClientRect.Call(ui.tabs, uintptr(unsafe.Pointer(&tabBounds)))
	var rowTop int32
	for i, name := range wantTabs {
		var bounds rectangle
		send(ui.tabs, tcmGetItemRect, uintptr(i), uintptr(unsafe.Pointer(&bounds)))
		if bounds.right > tabBounds.right || bounds.bottom > tabBounds.bottom || bounds.right <= bounds.left {
			t.Fatalf("tab %d is clipped: %+v in %+v", i, bounds, tabBounds)
		}
		if i == 0 {
			rowTop = bounds.top
		} else if rowTop != bounds.top {
			t.Fatalf("tab %d should be in the first row, got %+v", i, bounds)
		}
		var buf [80]uint16
		item := tabItem{mask: 1, text: &buf[0], textMax: int32(len(buf))}
		if send(ui.tabs, 0x133C, uintptr(i), uintptr(unsafe.Pointer(&item))) == 0 || syscall.UTF16ToString(buf[:]) != name {
			t.Fatalf("tab %d should be %q, got %q", i, name, syscall.UTF16ToString(buf[:]))
		}
	}
	setText(ui.destination, "C:\\Clients\\Forever")
	key := func(key uintptr) { ui.handleEditionKey(message{window: ui.tabs, id: wmKeyDown, wParam: key}) }
	key(0x23) // End
	build, _ := ui.choice()
	if build.GameEdition() != wowd.Midnight || !build.Installable() || textOf(ui.destination) != "" {
		t.Fatalf("Midnight tab = %+v, destination %q", build, textOf(ui.destination))
	}
	send(ui.build, cbSetCurSel, uintptr(len(ui.builds)-1), 0)
	ui.command(idBuild, cbnSelChange)
	build, _ = ui.choice()
	if enabled, _, _ := isWindowEnabled.Call(ui.installButton); !build.Unavailable || enabled != 0 {
		t.Fatalf("unavailable Midnight build = %+v, install enabled = %d", build, enabled)
	}
	send(ui.build, cbSetCurSel, 0, 0)
	ui.command(idBuild, cbnSelChange)
	setText(ui.destination, "C:\\Clients\\Midnight")
	key(0x24) // Home
	if got := textOf(ui.destination); got != "C:\\Clients\\Forever" {
		t.Fatalf("Forever destination not restored: %q", got)
	}
	for range 3 {
		key(0x27) // Right
	}
	build, _ = ui.choice()
	if build.GameEdition() != wowd.Pandaria {
		t.Fatalf("Right should skip unavailable editions, got %+v", build)
	}
	key(0x23)
	if selected := send(ui.tabs, tcmGetCurSel, 0, 0); selected != len(wantTabs)-1 || textOf(ui.destination) != "C:\\Clients\\Midnight" {
		t.Fatalf("native selection = %d, destination %q", selected, textOf(ui.destination))
	}
}

func TestEditionLayoutMatchesForever(t *testing.T) {
	builds, err := wowd.ReadBuilds(filepath.Join(t.TempDir(), "builds.json"), localize.French)
	if err != nil {
		t.Fatal(err)
	}
	ui := newEditionTestWindow(t, builds)
	controls := []uintptr{ui.banner, ui.build, ui.language, ui.note, ui.destinationLabel, ui.diskEstimate,
		ui.destination, ui.browseDest, ui.reuse, ui.installButton, ui.cancelButton, ui.status}
	bounds := func(h uintptr) rectangle {
		t.Helper()
		var r rectangle
		if ok, _, err := getWindowRect.Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 {
			t.Fatalf("measure control: %v", err)
		}
		return r
	}
	for _, size := range []struct{ width, height uintptr }{
		{minWindowWidth, minWindowHeight}, {canvasWidth, canvasHeight},
	} {
		setWindowPos.Call(ui.handle, 0, 0, 0, size.width, size.height, swpNoZOrder|swpNoActivate)
		ui.switchEdition(0)
		want := make([]rectangle, len(controls))
		for i, control := range controls {
			want[i] = bounds(control)
		}
		for index := 1; index < len(ui.visibleEditions); index++ {
			ui.switchEdition(index)
			for i, control := range controls {
				if got := bounds(control); got != want[i] {
					t.Errorf("%s at %dx%d: control %d got %+v, want %+v",
						ui.visibleEditions[index].id, size.width, size.height, i, got, want[i])
				}
			}
		}
	}
}

func TestEditionSwitchKeepsTheJournalControlInPlace(t *testing.T) {
	builds, err := wowd.ReadBuilds(filepath.Join(t.TempDir(), "builds.json"), localize.French)
	if err != nil {
		t.Fatal(err)
	}
	ui := newEditionTestWindow(t, builds)
	var positionChanges int
	recorder := syscall.NewCallback(func(hwnd uintptr, msg uint32, wParam, lParam, id, data uintptr) uintptr {
		if msg == 0x0047 { // WM_WINDOWPOSCHANGED
			positionChanges++
		}
		result, _, _ := defSubclass.Call(hwnd, uintptr(msg), wParam, lParam)
		return result
	})
	if ok, _, err := setSubclass.Call(ui.journalToggle, recorder, 1, 0); ok == 0 {
		t.Fatalf("observe journal control: %v", err)
	}
	defer removeSubclass.Call(ui.journalToggle, recorder, 1)
	ui.switchEdition(len(ui.visibleEditions) - 1)
	ui.switchEdition(0)
	if positionChanges != 0 {
		t.Fatalf("journal control was moved or resized %d times while changing only the edition", positionChanges)
	}
}

func TestEditionRedrawLeavesArtworkOutOfTheUpdateRegion(t *testing.T) {
	builds, err := wowd.ReadBuilds(filepath.Join(t.TempDir(), "builds.json"), localize.French)
	if err != nil {
		t.Fatal(err)
	}
	ui := newEditionTestWindow(t, builds)
	showWindow.Call(ui.handle, 8)
	redrawWindow.Call(ui.handle, 0, 0, rdwInvalidate|rdwAllChildren|rdwUpdateNow)
	region, _, _ := gdi32.NewProc("CreateRectRgn").Call(0, 0, 0, 0)
	if region == 0 {
		t.Fatal("could not create an update region")
	}
	defer deleteObject.Call(region)
	ui.invalidateEdition()
	if kind, _, _ := user32.NewProc("GetUpdateRgn").Call(ui.handle, region, 0); kind < 2 {
		t.Fatalf("edition update region was empty: %d", kind)
	}
	inRegion := gdi32.NewProc("PtInRegion")
	artX, artY := ui.px(ui.artLeft+100), ui.px(ui.footerTop/2)
	if art, _, _ := inRegion.Call(region, uintptr(artX), uintptr(artY)); art != 0 {
		t.Fatal("changing edition invalidated the centre of the artwork")
	}
	if form, _, _ := inRegion.Call(region, uintptr(ui.pageBounds.left+2), uintptr(artY)); form == 0 {
		t.Fatal("changing edition did not invalidate the form")
	}
}

func TestEditionSwitchCoversTheFormBeforeRepopulatingControls(t *testing.T) {
	builds, err := wowd.ReadBuilds(filepath.Join(t.TempDir(), "builds.json"), localize.French)
	if err != nil {
		t.Fatal(err)
	}
	ui := newEditionTestWindow(t, builds)
	if !ui.editionAnimationEnabled() {
		t.Skip("Windows animations are disabled")
	}
	showWindow.Call(ui.handle, 8) // SW_SHOWNA
	redrawWindow.Call(ui.handle, 0, 0, rdwInvalidate|rdwErase|rdwAllChildren|rdwUpdateNow)
	getDlgItem := user32.NewProc("GetDlgItem")
	var repopulated, covered bool
	recorder := syscall.NewCallback(func(hwnd uintptr, msg uint32, wParam, lParam, id, data uintptr) uintptr {
		if msg == cbResetContent {
			repopulated = true
			layer, _, _ := getDlgItem.Call(ui.handle, idPageTransition)
			if layer != 0 {
				visible, _, _ := isWindowVisible.Call(layer)
				covered = visible != 0
			}
		}
		result, _, _ := defSubclass.Call(hwnd, uintptr(msg), wParam, lParam)
		return result
	})
	if ok, _, err := setSubclass.Call(ui.build, recorder, 1, 0); ok == 0 {
		t.Fatalf("observe build selector: %v", err)
	}
	defer removeSubclass.Call(ui.build, recorder, 1)
	ui.switchEdition(len(ui.visibleEditions) - 1)
	if !repopulated || !covered {
		t.Fatalf("repopulated = %t, covered by the old page = %t", repopulated, covered)
	}
}

func TestDiskEstimateFollowsGameLanguage(t *testing.T) {
	ui := newEditionTestWindow(t, []wowd.Build{{
		Version: "1.60.1.1", BuildID: 1,
		BuildConfig: "8a430e4169d433be7df0543ee37eb6b2",
		CDNConfig:   "c9062a97d894e3a72b1fcc846bdf7eb3",
		DiskBytes:   map[string]uint64{"frFR": 9_800_000_000, "enUS": 11_000_000_000},
	}, {
		Version: "1.60.1.2", BuildID: 2,
		BuildConfig: "8a430e4169d433be7df0543ee37eb6b2",
		CDNConfig:   "c9062a97d894e3a72b1fcc846bdf7eb3",
		DiskBytes:   map[string]uint64{"deDE": 12_000_000_000},
	}})
	for i, want := range []string{"≈ 10 Go sur disque", "≈ 11 Go sur disque", "Taille inconnue", "≈ 12 Go · autre build"} {
		send(ui.language, cbSetCurSel, uintptr(i+1), 0)
		ui.command(idLanguage, cbnSelChange)
		if got := textOf(ui.diskEstimate); got != want {
			t.Errorf("game language %s: got %q, want %q", gameLanguages[i].locale, got, want)
		}
	}
	send(ui.build, cbSetCurSel, 1, 0)
	ui.command(idBuild, cbnSelChange)
	if got := textOf(ui.diskEstimate); got != "≈ 12 Go sur disque" {
		t.Errorf("after switching build: got %q", got)
	}
}

func TestAutomaticGameLanguageAndManualPreference(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	path := filepath.Join(appData, "WoWDLauncher", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	// Previous releases stored only the interface language.
	if err := os.WriteFile(path, []byte("{\"interface_language\":\"en\"}"), 0600); err != nil {
		t.Fatal(err)
	}
	settingsPath, interfaceLanguage, saved := loadPreferences()
	if settingsPath != path || interfaceLanguage != localize.English || saved != "" || gameLanguageIndex(saved) != 0 {
		t.Fatalf("unexpected legacy settings: %q %v %q", settingsPath, interfaceLanguage, saved)
	}

	ui := newEditionTestWindow(t, []wowd.Build{{
		Version: "1.60.1.1", BuildID: 1,
		BuildConfig: "8a430e4169d433be7df0543ee37eb6b2",
		CDNConfig:   "c9062a97d894e3a72b1fcc846bdf7eb3",
		DiskBytes:   map[string]uint64{"frFR": 9_800_000_000, "enUS": 11_000_000_000},
	}})
	ui.settingsPath = path
	selectInterface := func(language localize.Language) {
		send(ui.interfaceMenu, cbSetCurSel, uintptr(language), 0)
		ui.command(idInterfaceLanguage, cbnSelChange)
	}
	assertGame := func(wantLocale, wantCaption string) {
		t.Helper()
		if _, locale := ui.choice(); locale != wantLocale {
			t.Errorf("game locale = %q, want %q", locale, wantLocale)
		}
		if caption := textOf(ui.language); caption != wantCaption {
			t.Errorf("game selector = %q, want %q", caption, wantCaption)
		}
	}
	assertGame("frFR", "Auto (frFR)")
	selectInterface(interfaceLanguage)
	assertGame("enUS", "Auto (enUS)")
	if caption := textOf(ui.diskEstimate); caption != "≈ 11 GB on disk" {
		t.Errorf("English estimate = %q", caption)
	}
	selectInterface(localize.Spanish)
	assertGame("esES", "Auto (esES)")
	selectInterface(localize.German)
	assertGame("deDE", "Autom. (deDE)")

	send(ui.language, cbSetCurSel, uintptr(gameLanguageIndex("enUS")), 0)
	ui.command(idLanguage, cbnSelChange)
	selectInterface(localize.French)
	assertGame("enUS", "English (enUS)")
	if _, uiLang, game := loadPreferences(); uiLang != localize.French || game != "enUS" {
		t.Errorf("saved preferences = %v %q", uiLang, game)
	}

	send(ui.language, cbSetCurSel, 0, 0)
	ui.command(idLanguage, cbnSelChange)
	assertGame("frFR", "Auto (frFR)")
	if _, _, game := loadPreferences(); game != "" {
		t.Errorf("automatic mode retained a manual setting: %q", game)
	}
	if gameLanguageIndex("xxXX") != 0 {
		t.Fatal("an unknown locale must fall back to automatic")
	}
}

func TestNoInstallableEditionTabs(t *testing.T) {
	ui := newEditionTestWindow(t, []wowd.Build{
		{Edition: wowd.Wrath, Version: "3.4.3.54261", BuildID: 54261, Unavailable: true},
		{Version: "1.60.1.71037", BuildID: 71037},
	})
	count := send(ui.tabs, 0x1304, 0, 0) // TCM_GETITEMCOUNT
	enabled, _, _ := isWindowEnabled.Call(ui.installButton)
	if count != 0 || enabled != 0 || textOf(ui.note) != ui.lang.String(textNoInstallableBuild) {
		t.Fatalf("tabs = %d, install enabled = %d, note = %q", count, enabled, textOf(ui.note))
	}
	if ui.handleEditionKey(message{window: ui.tabs, id: wmKeyDown, wParam: 0x27}) {
		t.Fatal("hidden tabs accepted keyboard navigation")
	}
}

func newEditionTestWindow(t *testing.T, builds []wowd.Build) *window {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	ui := &window{catalog: builds, editionBuilds: make(map[wowd.Edition][]wowd.Build),
		scale: 96, lang: localize.French, statusText: textPrompt, theme: newTheme()}
	activeWindow = ui
	t.Cleanup(func() {
		activeWindow = nil
		for _, brush := range ui.theme.brushes {
			deleteObject.Call(brush)
		}
	})
	t.Cleanup(ui.createFonts())
	controls := [2]uint32{8, 0x28}
	initControls.Call(uintptr(unsafe.Pointer(&controls[0])))
	ui.instance, _, _ = getModule.Call(0)
	name := utf16(t.Name())
	class := windowClass{procedure: syscall.NewCallback(windowProc), instance: ui.instance, name: name}
	if ok, _, err := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		t.Fatalf("register Win32 test window: %v", err)
	}
	handle, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(name)), 0, wsOverlapped|wsClipChild,
		0, 0, minWindowWidth, minWindowHeight, 0, 0, ui.instance, 0)
	if handle == 0 {
		t.Fatalf("create Win32 test window: %v", err)
	}
	ui.handle = handle
	t.Cleanup(func() { destroyWindow.Call(ui.handle) })
	if err := ui.createControls(0); err != nil {
		t.Fatal(err)
	}
	ui.layout()
	return ui
}

func TestEditionPaletteContrast(t *testing.T) {
	for _, edition := range editions {
		colors := editionColors(edition.accent)
		for _, pair := range []struct {
			text, fill int
			minimum    float64
		}{
			{toneText, toneButton, 4.5},
			{toneAccentText, toneAccent, 4.5},
			{toneAccentText, toneCaption, 4.5},
			{toneMuted, toneBackground, 4.5},
			{toneShine, toneBackground, 3},
			{toneOutline, toneButton, 3},
		} {
			fg, bg := luminance(colors[pair.text]), luminance(colors[pair.fill])
			ratio := (max(fg, bg) + 0.05) / (min(fg, bg) + 0.05)
			if ratio < pair.minimum {
				t.Errorf("%s tones %d/%d: contrast %.2f below %.1f", edition.id, pair.text, pair.fill, ratio, pair.minimum)
			}
		}
	}
}

func TestEditionTabsKeepTheirColorsAndContrast(t *testing.T) {
	faces := make(map[uintptr]wowd.Edition)
	for _, edition := range editions {
		idle := editionTabColors(edition.accent, false, false)
		hover := editionTabColors(edition.accent, false, true)
		active := editionTabColors(edition.accent, true, false)
		if other, exists := faces[idle.face]; exists {
			t.Errorf("%s and %s share the same tab face", edition.id, other)
		}
		faces[idle.face] = edition.id
		if active.face != editionColors(edition.accent)[toneAccent] || idle.face == active.face {
			t.Errorf("%s selection does not match the page accent", edition.id)
		}
		for _, pair := range []struct {
			part      string
			color, bg uintptr
			minimum   float64
		}{
			{"inactive label", idle.text, idle.face, 4.5},
			{"hovered label", hover.text, hover.face, 4.5},
			{"active label and focus", active.text, active.face, 4.5},
			{"outline", idle.edge, defaultColors[toneBackground], 3},
		} {
			fg, bg := luminance(pair.color), luminance(pair.bg)
			ratio := (max(fg, bg) + 0.05) / (min(fg, bg) + 0.05)
			if ratio < pair.minimum {
				t.Errorf("%s %s: contrast %.2f below %.1f", edition.id, pair.part, ratio, pair.minimum)
			}
		}
	}
}

func TestEditionTabMotionSettles(t *testing.T) {
	now := time.Unix(1, 0)
	motion := tabMotion{previous: 1, started: now}
	for _, check := range []struct {
		at   time.Duration
		want float64
	}{
		{0, 0},
		{tabMotionDuration / 2, 0.875},
		{tabMotionDuration, 1},
		{2 * tabMotionDuration, 1},
	} {
		if got := motion.phase(now.Add(check.at)); got != check.want {
			t.Errorf("motion after %s: got %f, want %f", check.at, got, check.want)
		}
	}
	if got := (tabMotion{}).phase(now); got != 1 {
		t.Errorf("without animation, phase = %f", got)
	}
}

func TestPageTransitionCapturesTheRenderedForm(t *testing.T) {
	builds, err := wowd.ReadBuilds(filepath.Join(t.TempDir(), "builds.json"), localize.French)
	if err != nil {
		t.Fatal(err)
	}
	ui := newEditionTestWindow(t, builds)
	if ui.theme.contrast {
		t.Skip("custom painting is disabled under high contrast")
	}
	showWindow.Call(ui.handle, 8)                                                    // SW_SHOWNA
	redrawWindow.Call(ui.handle, 0, 0, rdwInvalidate|rdwErase|rdwAllChildren|0x0100) // RDW_UPDATENOW
	page := ui.captureEditionPage()
	if page == nil {
		t.Fatal("could not capture the rendered client area")
	}
	defer page.release()
	var origin point
	user32.NewProc("ClientToScreen").Call(ui.handle, uintptr(unsafe.Pointer(&origin)))
	var badge rectangle
	getWindowRect.Call(ui.diskEstimate, uintptr(unsafe.Pointer(&badge)))
	// Sample the fill to the right of the disk estimate's text.
	x := badge.right - 12 - origin.x - page.bounds.left
	y := badge.top + 12 - origin.y - page.bounds.top
	pixel, _, _ := gdi32.NewProc("GetPixel").Call(page.dc, uintptr(x), uintptr(y))
	if want := ui.theme.colors[toneCaption]; pixel != want {
		t.Errorf("captured estimate fill = %#06x, want %#06x", pixel, want)
	}
}

func TestPageWipeRevealsDiagonallyInBothDirections(t *testing.T) {
	const width, height, original = 200, 120, 0xFF526E83
	old, frame, reverse := make([]uint32, width*height), make([]uint32, width*height), make([]uint32, width*height)
	for i := range old {
		old[i] = original
	}
	wipe := pageWipe{pixel: 1, diagonal: 40, ink: 0x121212, accent: 0x0099FF, rim: 0xBBFFFF}
	wipe.render(frame, old, width, height, 0)
	for i, pixel := range frame {
		if pixel != original {
			t.Fatalf("first frame changed pixel %d: %#x", i, pixel)
		}
	}
	wipe.render(frame, old, width, height, 0.5)
	if frame[130] != original || frame[(height-1)*width+130] != 0 {
		t.Fatal("middle frame did not have a diagonal reveal")
	}
	if got := frame[113]; got == 0 || got == original {
		t.Fatalf("middle frame has no coloured border: %#x", got)
	}
	wipe.reverse = true
	wipe.render(reverse, old, width, height, 0.5)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if reverse[y*width+x] != frame[(y+1)*width-x-1] {
				t.Fatalf("reverse frame is not mirrored at %d,%d", x, y)
			}
		}
	}
	wipe.render(frame, old, width, height, 1)
	for i, pixel := range frame {
		if pixel != 0 {
			t.Fatalf("last frame retained pixel %d: %#x", i, pixel)
		}
	}
}

func TestPageTransitionPhase(t *testing.T) {
	started := time.Unix(1, 0)
	for _, check := range []struct {
		offset time.Duration
		want   float64
	}{
		{-time.Millisecond, 0},
		{0, 0},
		{pageTransitionDuration / 4, 0.15625},
		{pageTransitionDuration / 2, 0.5},
		{3 * pageTransitionDuration / 4, 0.84375},
		{pageTransitionDuration, 1},
		{2 * pageTransitionDuration, 1},
	} {
		if got := pageTransitionPhase(started, started.Add(check.offset)); got != check.want {
			t.Errorf("progress after %s = %f, want %f", check.offset, got, check.want)
		}
	}
}

func luminance(color uintptr) float64 {
	var value float64
	for i, weight := range [...]float64{0.2126, 0.7152, 0.0722} {
		rgb := float64((color>>uint(8*i))&255) / 255
		if rgb <= 0.04045 {
			value += weight * rgb / 12.92
		} else {
			value += weight * math.Pow((rgb+0.055)/1.055, 2.4)
		}
	}
	return value
}
