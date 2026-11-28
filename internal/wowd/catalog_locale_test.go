package wowd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
)

func TestEmbeddedCatalogFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "builds.json")
	builds, err := ReadBuilds(path, localize.French)
	if err != nil || len(builds) == 0 {
		t.Fatalf("embedded catalog = %+v, %v", builds, err)
	}
	for _, build := range builds {
		if build.Unavailable {
			continue
		}
		if _, err := build.pin(localize.French); err != nil {
			t.Fatalf("invalid embedded build %q: %v", build.Version, err)
		}
	}
	if err := os.WriteFile(path, []byte("invalid override"), 0o644); err != nil {
		t.Fatal(err)
	}
	if builds, err := ReadBuilds(path, localize.French); err == nil {
		t.Fatalf("invalid external catalog silently ignored: %+v", builds)
	}
}

func TestSpanishAndGermanGameLanguages(t *testing.T) {
	fake, req, client := fixture(t)
	for _, test := range []struct {
		locale     string
		windowsArt bool
	}{
		{"esES", true},
		{"deDE", false},
	} {
		t.Run(test.locale, func(t *testing.T) {
			req.Locale = test.locale
			req.Destination = filepath.Join(t.TempDir(), test.locale)
			if _, err := req.install(context.Background(), client); err != nil {
				t.Fatal(err)
			}
			assertStored(t, req.Destination, fake.Data["shared-art"], true)
			assertStored(t, req.Destination, fake.Data["windows-art"], test.windowsArt)
			data, err := os.ReadFile(filepath.Join(req.Destination, ".build.info"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "\neu|") || !strings.Contains(string(data), "EU? "+test.locale+" speech?") {
				t.Fatalf("wrong region or language in .build.info: %s", data)
			}
		})
	}
}
