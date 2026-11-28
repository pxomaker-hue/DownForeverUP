package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestBundledRobotoFaces(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ui := window{scale: 96}
	release := ui.createFonts()
	defer release()

	dc, _, err := gdi32.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		t.Fatalf("create font measurement DC: %v", err)
	}
	defer gdi32.NewProc("DeleteDC").Call(dc)
	getFace := gdi32.NewProc("GetTextFaceW")
	getMetrics := gdi32.NewProc("GetTextMetricsW")

	for _, test := range []struct {
		font   int
		face   string
		weight int32
	}{
		{fontBody, "Roboto", 400},
		{fontButton, "Roboto Medium", 500},
		{fontLabel, "Roboto", 700},
	} {
		oldFont, _, _ := selectObject.Call(dc, ui.fonts[test.font])
		var face [32]uint16
		faceOK, _, _ := getFace.Call(dc, uintptr(len(face)), uintptr(unsafe.Pointer(&face[0])))
		// The beginning of TEXTMETRICW contains eleven LONG fields, including tmWeight at index 7.
		var metrics [16]int32
		metricsOK, _, _ := getMetrics.Call(dc, uintptr(unsafe.Pointer(&metrics[0])))
		selectObject.Call(dc, oldFont)
		if faceOK == 0 || metricsOK == 0 {
			t.Fatalf("GDI did not measure %s %d", test.face, test.weight)
		}
		if name := syscall.UTF16ToString(face[:]); name != test.face || metrics[7] != test.weight {
			t.Errorf("font %s %d rendered as %s %d", test.face, test.weight, name, metrics[7])
		}
	}
}
