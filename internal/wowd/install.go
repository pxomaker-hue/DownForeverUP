package wowd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/cdn"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/install"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
)

type Request struct {
	Build               Build
	Locale, Destination string
	Language            localize.Language // interface language, separate from the game locale
	Source              string
	Log                 func(string)
	Progress            func(install.Progress)
}

// Installer runs against the two official Blizzard origins. Tests exercise the same installation path with a fake CDN.
func (r Request) Install(ctx context.Context) (string, error) {
	return r.install(ctx, officialCDN())
}

func officialCDN() *cdn.Client {
	client := cdn.New(append([]string(nil), cdnHosts...), cdnPath)
	client.HTTP.Transport.(*http.Transport).Proxy = nil
	client.HTTP.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return client
}

func (r Request) install(ctx context.Context, client *cdn.Client) (string, error) {
	p, err := r.Build.pin(r.Language)
	if err != nil {
		return "", err
	}
	region := "US"
	switch r.Locale {
	case "frFR", "esES", "deDE":
		region = "EU"
		p.Region = "eu"
	case "enUS":
	default:
		return "", r.Language.Error(textUnknownLocale, r.Locale)
	}
	if r.Log == nil {
		r.Log = func(string) {}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	log := func(format string, args ...any) {
		if message, ok := engineMessages[format]; ok {
			format = r.Language.String(message)
		}
		r.Log(fmt.Sprintf(format, args...))
	}
	if err := prepareTarget(ctx, &r, p.BuildConfig, p.CDNConfig); err != nil {
		return "", err
	}
	r.Log(r.Language.Format(textBuild, p.Version, r.Locale))
	r.Log(r.Language.Format(textTarget, r.Destination))
	report, err := install.Run(ctx, install.Options{
		Dir: r.Destination, ReuseFrom: r.Source, Pin: p, CDN: client,
		GameHosts: cdnHosts, Tags: []string{"Windows", "x86_64", r.Locale, region},
		SkipBundledAddons: true, FixedBuild: true, Log: log, Progress: r.Progress,
	})
	if errors.Is(err, cdn.ErrNotFound) {
		return "", r.Language.Error(textCDNMissing, p.Version, err)
	}
	if err != nil {
		return "", err
	}
	if report.Failed() {
		for _, object := range report.Missing[:min(len(report.Missing), 20)] {
			r.Log(r.Language.Format(textObjectMissing, object))
		}
		return "", r.Language.Error(textInstallIncomplete, p.Version, len(report.Missing), len(report.Bad))
	}
	return filepath.Join(r.Destination, p.GameFolder), nil
}
