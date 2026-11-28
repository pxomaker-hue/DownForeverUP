package wowd

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/casc"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
)

const ownerFile = ".wowd-build.json"

type targetOwner struct {
	Version     string `json:"version"`
	BuildID     int    `json:"build_id"`
	BuildConfig string `json:"build_config"`
	CDNConfig   string `json:"cdn_config"`
	Locale      string `json:"locale"`
}

func prepareTarget(ctx context.Context, r *Request, buildConfig, cdnConfig string) error {
	destination := filepath.Clean(strings.TrimSpace(r.Destination))
	lang := r.Language
	if err := requireLocalPath(destination, lang); err != nil {
		return lang.Error(textDestinationError, err)
	}
	parent := filepath.Dir(destination)
	if parent == destination {
		return lang.Error(textRootDestination)
	}
	parent, err := existingDirectory(parent, lang)
	if err != nil {
		return lang.Error(textParentError, err)
	}
	destination = filepath.Join(parent, filepath.Base(destination))
	if r.Source != "" {
		source, err := existingDirectory(filepath.Clean(strings.TrimSpace(r.Source)), lang)
		if err != nil {
			return lang.Error(textSourceError, err)
		}
		if inside(source, destination) || inside(destination, source) {
			return lang.Error(textSeparateFolders)
		}
		r.Source = source
	}
	for dir := parent; ; dir = filepath.Dir(dir) {
		for _, name := range []string{".build.info", ownerFile} {
			if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
				return lang.Error(textNestedInstallation, dir)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.Destination = destination
	want := targetOwner{r.Build.Version, r.Build.BuildID, buildConfig, cdnConfig, r.Locale}
	marker := filepath.Join(destination, ownerFile)
	if err := os.Mkdir(destination, 0o755); err == nil {
		data, err := json.MarshalIndent(want, "", "  ")
		if err != nil {
			return err
		}
		if err := casc.WriteFile(marker, append(data, '\n'), 0o644); err != nil {
			_ = os.Remove(destination) // Only removes an empty directory.
			return err
		}
		return nil
	} else if !errors.Is(err, fs.ErrExist) {
		return err
	}
	info, err := os.Lstat(destination)
	if err != nil {
		return err
	}
	if !info.IsDir() || isRedirect(info) {
		return lang.Error(textRefusedDestination, destination)
	}
	info, err = os.Lstat(marker)
	if err != nil || !info.Mode().IsRegular() || isRedirect(info) {
		return lang.Error(textExistingDestination, destination)
	}
	var found targetOwner
	data, err := os.ReadFile(marker)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &found); err != nil {
		return lang.Error(textInvalidMarker, destination, err)
	}
	if found != want {
		return lang.Error(textReservedTarget, destination, found.Version, found.Locale)
	}
	return filepath.WalkDir(destination, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if isRedirect(info) || !info.IsDir() && !info.Mode().IsRegular() {
			return lang.Error(textLinkedFile, path)
		}
		// The CASC store can mend existing archive headers directly.
		if !entry.IsDir() && inside(filepath.Join(destination, "Data", "data"), path) {
			return rejectHardLinks(path, lang)
		}
		return nil
	})
}

func existingDirectory(path string, language localize.Language) (string, error) {
	if err := requireLocalPath(path, language); err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if err := requireLocalPath(resolved, language); err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", language.Error(textNotFolder, path)
	}
	return resolved, nil
}

func inside(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}
