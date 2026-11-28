package wowd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/cdn"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/install"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/pin"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/tacttest"
)

func TestInstallEdition(t *testing.T) {
	for _, tc := range []struct {
		edition                  Edition
		version, product, folder string
	}{
		{Midnight, "12.0.7.1", "wow", "_retail_"},
		{ClassicEra, "1.15.9.1", "wow_classic_era", "_classic_era_"},
		{BurningCrusade, "2.5.6.1", "wow_anniversary", "_anniversary_"},
		{Pandaria, "5.5.4.1", "wow_classic", "_classic_"},
	} {
		t.Run(string(tc.edition), func(t *testing.T) {
			fake := tacttest.NewBuildForProduct(t, pin.Pin{Product: tc.product, Region: "us", Version: tc.version,
				BuildID: 1, CDNPath: "tpr/test", GameFolder: tc.folder, Flavor: tc.product})
			client := cdn.New([]string{fake.CDN.Host()}, fake.Pin.CDNPath)
			client.Tries = 1
			dest := filepath.Join(t.TempDir(), "destination")
			req := Request{Build: Build{Edition: tc.edition, Version: tc.version, BuildID: 1,
				BuildConfig: fake.Pin.BuildConfig, CDNConfig: fake.Pin.CDNConfig}, Locale: "frFR", Destination: dest}
			got, err := req.install(context.Background(), client)
			if err != nil || got != filepath.Join(dest, tc.folder) {
				t.Fatalf("install = %q, %v", got, err)
			}
			info, err := os.ReadFile(filepath.Join(got, ".flavor.info"))
			if err != nil || !strings.HasSuffix(string(info), "\n"+tc.product+"\n") {
				t.Fatalf("flavor = %q, %v", info, err)
			}
			state, err := install.ReadState(dest)
			if err != nil || state.Pin.Product != tc.product || state.Pin.Version != tc.version {
				t.Fatalf("state = %+v, %v", state, err)
			}
		})
	}
}

func TestEmbeddedCatalogueEditions(t *testing.T) {
	builds, err := ReadBuilds(filepath.Join(t.TempDir(), "no-catalog.json"), localize.English)
	if err != nil {
		t.Fatal(err)
	}
	counts := make(map[Edition]int)
	for _, b := range builds {
		counts[b.GameEdition()]++
		_, err := b.pin(localize.English)
		if b.Unavailable {
			if err == nil || b.Installable() {
				t.Errorf("%s is marked unavailable but can be installed", b.Version)
			}
		} else {
			if err != nil {
				t.Errorf("%s: %v", b.Version, err)
			}
			for _, locale := range []string{"frFR", "enUS", "esES", "deDE"} {
				if b.DiskBytes[locale] == 0 {
					t.Errorf("%s has no disk estimate for %s", b.Version, locale)
				}
			}
		}
	}
	for edition := range editionProducts {
		if counts[edition] == 0 {
			t.Errorf("empty embedded catalogue for %s", edition)
		}
	}
}
