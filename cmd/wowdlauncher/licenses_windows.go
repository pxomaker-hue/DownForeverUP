package main

import (
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/folderpick"
)

//go:embed assets/licenses/GPL-2.0.txt
var gplLicense string

//go:embed assets/fonts/OFL.txt
var robotoLicense string

//go:embed assets/licenses/Go.txt
var goLicense string

var licenseNotices = strings.Join([]string{
	appName + "\nhttps://github.com/pxomaker-hue/DownForeverUP/releases\n",
	"Project Everlake\nhttps://github.com/buildthehomelab/wow-everlake-launcher\n",
	gplLicense,
	"Roboto\n\n" + robotoLicense,
	"Go and golang.org/x/sys\n\n" + goLicense,
}, "\n")

func (ui *window) exportLicenses(owner uintptr) {
	path, err := folderpick.SaveTextPath(owner, ui.lang.String(textLicensesSave), "DownForeverUP-Licences.txt")
	if errors.Is(err, folderpick.ErrCancelled) {
		return
	}
	if err == nil {
		err = writeLicenseNotices(path)
	}
	if err != nil {
		ui.showLicenseError(owner, ui.lang.Format(textLicensesError, err))
	}
}

func (ui *window) showLicenseError(owner uintptr, message string) {
	const mbIconError = 0x10
	messageBox.Call(owner, uintptr(unsafe.Pointer(utf16(message))), uintptr(unsafe.Pointer(utf16(ui.lang.String(textLicensesTitle)))), mbIconError)
}

func writeLicenseNotices(path string) error {
	// Write in the destination directory so a failed export leaves any existing file intact.
	temp, err := os.CreateTemp(filepath.Dir(path), ".downforeverup-licenses-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())

	_, writeErr := temp.WriteString(licenseNotices)
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
