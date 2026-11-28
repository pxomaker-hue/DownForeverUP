package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLicenseNotices(t *testing.T) {
	gpl, err := os.ReadFile(filepath.Join("..", "..", "LICENSE"))
	if err != nil {
		t.Fatal(err)
	}
	normalize := func(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }
	if got := normalize(gplLicense); got != normalize(string(gpl)) {
		t.Fatal("the embedded GPL text differs from the repository's LICENSE")
	}
	for _, text := range []string{"GNU GENERAL PUBLIC LICENSE", "Copyright 2011 The Roboto Project Authors", "SIL OPEN FONT LICENSE", "Copyright 2009 The Go Authors."} {
		if !strings.Contains(licenseNotices, text) {
			t.Fatalf("missing license notice %q", text)
		}
	}

	path := filepath.Join(t.TempDir(), "Licences.txt")
	if err := os.WriteFile(path, []byte("existing content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeLicenseNotices(path); err != nil {
		t.Fatal(err)
	}
	exported, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(exported) != licenseNotices {
		t.Fatal("the exported file differs from the licenses shown in the application")
	}
}
