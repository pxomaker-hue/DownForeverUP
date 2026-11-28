package wowd

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
)

var getDriveType = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDriveTypeW")

func requireLocalPath(path string, language localize.Language) error {
	volume := filepath.VolumeName(path)
	if !filepath.IsAbs(path) || len(volume) != 2 || volume[1] != ':' {
		return language.Error(textLocalPath, path)
	}
	for _, name := range strings.Split(strings.TrimPrefix(path[len(volume):], `\`), `\`) {
		if name != "" && (!filepath.IsLocal(name) || strings.ContainsAny(name, `:<>"|?*`) || strings.TrimRight(name, " .") != name) {
			return language.Error(textInvalidFolder, name)
		}
	}
	root, _ := syscall.UTF16PtrFromString(volume + `\`)
	drive, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(root)))
	switch drive {
	case 2, 3, 6: // removable disk, fixed disk, RAM disk
		return nil
	default:
		return language.Error(textLocalDisk, volume)
	}
}

func isRedirect(info fs.FileInfo) bool {
	data, _ := info.Sys().(*syscall.Win32FileAttributeData)
	return info.Mode()&fs.ModeSymlink != 0 || data != nil && data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

func rejectHardLinks(path string, language localize.Language) error {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := syscall.CreateFile(name, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return fmt.Errorf("%s : %w", path, err)
	}
	defer syscall.CloseHandle(handle)
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		return fmt.Errorf("%s : %w", path, err)
	}
	if info.NumberOfLinks > 1 {
		return language.Error(textHardLink, path)
	}
	return nil
}
