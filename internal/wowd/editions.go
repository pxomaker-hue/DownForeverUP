package wowd

import "strings"

// Edition groups builds of the same game or expansion in the catalogue.
type Edition string

const (
	Forever        Edition = "forever"
	ClassicEra     Edition = "classic-era"
	BurningCrusade Edition = "tbc"
	Wrath          Edition = "wrath"
	Cataclysm      Edition = "cataclysm"
	Pandaria       Edition = "pandaria"
	Draenor        Edition = "draenor"
	Legion         Edition = "legion"
	Azeroth        Edition = "bfa"
	Shadowlands    Edition = "shadowlands"
	Dragonflight   Edition = "dragonflight"
	WarWithin      Edition = "the-war-within"
	Midnight       Edition = "midnight"
)

type editionProduct struct {
	versionPrefix string
	product       string
	folder        string
}

func (e Edition) productFor(version string) (editionProduct, bool) {
	p, ok := editionProducts[e]
	return p, ok && strings.HasPrefix(version, p.versionPrefix)
}

var editionProducts = map[Edition]editionProduct{
	Forever:        {"1.60.", "wowf", "_forever_"},
	ClassicEra:     {"1.", "wow_classic_era", "_classic_era_"},
	BurningCrusade: {"2.", "wow_anniversary", "_anniversary_"},
	Wrath:          {"3.", "wow_classic", "_classic_"},
	Cataclysm:      {"4.", "wow_classic", "_classic_"},
	Pandaria:       {"5.", "wow_classic", "_classic_"},
	Draenor:        {"6.", "wow", "_retail_"},
	Legion:         {"7.", "wow", "_retail_"},
	Azeroth:        {"8.", "wow", "_retail_"},
	Shadowlands:    {"9.", "wow", "_retail_"},
	Dragonflight:   {"10.", "wow", "_retail_"},
	WarWithin:      {"11.", "wow", "_retail_"},
	Midnight:       {"12.", "wow", "_retail_"},
}
