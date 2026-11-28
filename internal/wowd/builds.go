package wowd

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/pin"
)

const cdnPath = "tpr/wow"

//go:embed builds.json
var defaultCatalog []byte

var cdnHosts = []string{"level3.blizzard.com", "us.cdn.blizzard.com"}
var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$`)

type Build struct {
	Edition     Edition           `json:"edition,omitempty"`
	Version     string            `json:"version"`
	BuildID     int               `json:"build_id"`
	BuildConfig string            `json:"build_config"`
	CDNConfig   string            `json:"cdn_config"`
	Note        string            `json:"note"`
	Unavailable bool              `json:"unavailable,omitempty"`
	DiskBytes   map[string]uint64 `json:"disk_bytes,omitempty"`
}

// GameEdition keeps legacy catalogues (which didn't specify an edition) on Forever.
func (b Build) GameEdition() Edition {
	if b.Edition == "" {
		return Forever
	}
	return b.Edition
}

func (b Build) Installable() bool {
	return !b.Unavailable && strings.TrimSpace(b.BuildConfig) != "" && strings.TrimSpace(b.CDNConfig) != ""
}

func ReadBuilds(path string, language localize.Language) ([]Build, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		data = defaultCatalog
	} else if err != nil {
		return nil, language.Error(textReadCatalog, path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
	dec.DisallowUnknownFields()
	var builds []Build
	if err := dec.Decode(&builds); err != nil {
		return nil, fmt.Errorf("builds.json : %w", err)
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, language.Error(textCatalogArray)
	}
	if len(builds) == 0 {
		return nil, language.Error(textCatalogEmpty)
	}
	type buildIdentity struct {
		edition Edition
		id      int
	}
	seen := make(map[buildIdentity]bool, len(builds))
	for i, build := range builds {
		if build.BuildID <= 0 || !versionPattern.MatchString(build.Version) || !strings.HasSuffix(build.Version, fmt.Sprintf(".%d", build.BuildID)) {
			return nil, language.Error(textBuildVersion, i+1)
		}
		if _, ok := build.GameEdition().productFor(build.Version); !ok {
			return nil, language.Error(textBuildEdition, i+1, build.GameEdition())
		}
		key := buildIdentity{build.GameEdition(), build.BuildID}
		if seen[key] {
			return nil, language.Error(textDuplicateBuild, build.BuildID)
		}
		seen[key] = true
	}
	return builds, nil
}

func (b Build) pin(language localize.Language) (pin.Pin, error) {
	if b.Unavailable {
		return pin.Pin{}, language.Error(textUnavailableBuild, b.Version)
	}
	product, ok := b.GameEdition().productFor(b.Version)
	if !ok {
		return pin.Pin{}, language.Error(textInvalidEdition, b.GameEdition(), b.Version)
	}
	p := pin.Pin{
		Product: product.product, Region: "us", GameFolder: product.folder, Flavor: product.product,
		Version: b.Version, BuildID: b.BuildID, CDNPath: cdnPath, CDNHosts: cdnHosts,
		BuildConfig: strings.ToLower(strings.TrimSpace(b.BuildConfig)),
		CDNConfig:   strings.ToLower(strings.TrimSpace(b.CDNConfig)),
	}
	if p.BuildConfig == "" || p.CDNConfig == "" {
		return p, language.Error(textIncompletePin, b.Version)
	}
	if err := p.Check(); err != nil {
		return p, language.Error(textInvalidPin, b.Version, err)
	}
	return p, nil
}
