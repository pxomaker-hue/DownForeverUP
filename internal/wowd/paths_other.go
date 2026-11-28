//go:build linux || darwin

package wowd

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
)

func requireLocalPath(path string, language localize.Language) error {
	if !filepath.IsAbs(path) {
		return language.Error(textAbsolutePath, path)
	}
	return nil
}

func isRedirect(info fs.FileInfo) bool { return info.Mode()&fs.ModeSymlink != 0 }

func rejectHardLinks(path string, language localize.Language) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok && stat.Nlink > 1 {
		return language.Error(textHardLink, path)
	}
	return nil
}
