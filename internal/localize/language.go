package localize

import "fmt"

type Language uint8

const (
	French Language = iota
	English
	Spanish
	German
	Count
)

var codes = [Count]string{"fr", "en", "es", "de"}
var names = [Count]string{"Français", "English", "Español", "Deutsch"}

// Text lists translations in the order French, English, Spanish, German.
type Text [Count]string

func (l Language) index() Language {
	if l >= Count {
		return French
	}
	return l
}

func Parse(code string) Language {
	for language, value := range codes {
		if code == value {
			return Language(language)
		}
	}
	return French
}

func (l Language) Code() string { return codes[l.index()] }
func (l Language) Name() string { return names[l.index()] }

func (l Language) String(text Text) string {
	if translated := text[l.index()]; translated != "" {
		return translated
	}
	return text[French]
}

func (l Language) Format(text Text, args ...any) string {
	return fmt.Sprintf(l.String(text), args...)
}

func (l Language) Error(text Text, args ...any) error {
	return fmt.Errorf(l.String(text), args...)
}
