package wowd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/buildthehomelab/wow-everlake-launcher/internal/casc"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/cdn"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/install"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/localize"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/tact"
	"github.com/buildthehomelab/wow-everlake-launcher/internal/tacttest"
)

func fixture(t *testing.T) (*tacttest.Build, Request, *cdn.Client) {
	t.Helper()
	fake := tacttest.NewBuild(t)
	p := fake.Pin
	request := Request{
		Build:  Build{Version: p.Version, BuildID: p.BuildID, BuildConfig: p.BuildConfig, CDNConfig: p.CDNConfig},
		Locale: "frFR", Destination: filepath.Join(t.TempDir(), "WoW Forever français"), Log: func(line string) { t.Log(line) },
	}
	client := cdn.New([]string{fake.CDN.Host()}, p.CDNPath)
	client.Tries = 1
	return fake, request, client
}

func TestCancelResumeRepairAndLocale(t *testing.T) {
	fake, req, client := fixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req.Progress = func(stage install.Progress) {
		if stage.Phase == "data" {
			cancel()
		}
	}
	if result, err := req.install(ctx, client); result != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled install = %q, %v", result, err)
	}
	if _, err := install.ReadState(req.Destination); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("cancelled install recorded as finished: %v", err)
	}
	exe := filepath.Join(req.Destination, "_forever_", "Wow.exe")
	before, err := os.Stat(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(exe, before.ModTime(), before.ModTime().AddDate(-1, 0, 0)); err != nil {
		t.Fatal(err)
	}
	before, err = os.Stat(exe)
	if err != nil {
		t.Fatal(err)
	}

	var last install.Progress
	req.Progress = func(p install.Progress) { last = p }
	result, err := req.install(context.Background(), client)
	if err != nil || result != filepath.Dir(exe) {
		t.Fatalf("resumed install = %q, %v", result, err)
	}
	if last.Phase != "data" || last.Total == 0 || last.Done != last.Total {
		t.Fatalf("final progress = %+v", last)
	}
	after, err := os.Stat(exe)
	if err != nil || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("verified executable was rewritten: %v (%v)", after, err)
	}
	if err := os.WriteFile(exe, []byte("damaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := req.install(context.Background(), client); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(exe); err != nil || !bytes.Equal(data, fake.Exe) {
		t.Fatalf("executable not repaired: %v", err)
	}
	key := fake.Data["windows-art"]
	assertStored(t, req.Destination, key, false)
	english := req
	english.Locale = "enUS"
	if _, err := english.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "réservé") {
		t.Fatalf("locale mismatch accepted: %v", err)
	}
	changedBuild := req
	changedBuild.Build.Version, changedBuild.Build.BuildID = "1.60.1.2", 2
	if _, err := changedBuild.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "réservé") {
		t.Fatalf("another build accepted in the same directory: %v", err)
	}
	english.Destination = filepath.Join(filepath.Dir(req.Destination), "WoW Forever English")
	if _, err := english.install(context.Background(), client); err != nil {
		t.Fatal(err)
	}
	assertStored(t, english.Destination, key, true)

	// A second launcher can replace Everlake's state without changing our reservation marker.
	state, err := install.ReadState(req.Destination)
	if err != nil {
		t.Fatal(err)
	}
	state.Pin.Version = "1.60.1.2"
	state.Pin.BuildID = 2
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(req.Destination, ".everlake", "install.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := req.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "autre version") {
		t.Fatalf("accepted a target modified by another launcher: %v", err)
	}
}

func assertStored(t *testing.T, dir string, key tact.Key, want bool) {
	t.Helper()
	storage, err := casc.OpenReadOnly(filepath.Join(dir, "Data", "data"))
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	_, found := storage.Lookup(key)
	if found != want {
		t.Fatalf("CASC %s in %s: present=%v, expected %v", key, dir, found, want)
	}
}

func TestReuseLeavesSourceUntouched(t *testing.T) {
	fake, req, client := fixture(t)
	source := req
	source.Locale = "enUS"
	source.Destination = filepath.Join(filepath.Dir(req.Destination), "Battle.net source")
	if _, err := source.install(context.Background(), client); err != nil {
		t.Fatal(err)
	}
	raw := []byte("Product|Version|Build Key|CDN Key|Active\nwow|old|old|old|1\n")
	if err := os.WriteFile(filepath.Join(source.Destination, ".build.info"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot := func() map[string][32]byte {
		t.Helper()
		hashes := make(map[string][32]byte)
		err := filepath.WalkDir(source.Destination, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if err == nil {
				hashes[path] = sha256.Sum256(data)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return hashes
	}
	before := snapshot()
	fake.CDN.Close() // Everything the French fixture needs is available in the English source.
	req.Source = source.Destination
	if _, err := req.install(context.Background(), client); err != nil {
		t.Fatal(err)
	}
	if after := snapshot(); !reflect.DeepEqual(before, after) {
		t.Fatal("source contents changed")
	}
}

func TestRefusesExistingAndLinkedTargets(t *testing.T) {
	_, req, client := fixture(t)
	parent := filepath.Dir(req.Destination)
	old := filepath.Join(parent, "Existing")
	if err := os.Mkdir(old, 0o755); err != nil {
		t.Fatal(err)
	}
	managed := req
	req.Destination = old
	if _, err := req.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "existe déjà") {
		t.Fatalf("accepted existing unmanaged directory: %v", err)
	}
	req.Destination, req.Source = filepath.Join(old, "subfolder"), old
	if _, err := req.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "séparés") {
		t.Fatalf("accepted nested destination: %v", err)
	}
	if _, err := os.Stat(req.Destination); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("created directory in existing source: %v", err)
	}
	if err := os.WriteFile(filepath.Join(old, ".build.info"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	req.Source = ""
	if _, err := req.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "autre installation") {
		t.Fatalf("accepted nested destination without a reuse source: %v", err)
	}
	if _, err := managed.install(context.Background(), client); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(old, "data.999")
	if err := os.WriteFile(shared, []byte("must remain untouched"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(managed.Destination, "Data", "data", "data.999")
	if err := os.Link(shared, link); err != nil {
		t.Skipf("filesystem cannot create a hardlink: %v", err)
	}
	if _, err := managed.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "lien physique") {
		t.Fatalf("accepted a shared CASC file: %v", err)
	}
}

func TestMissingCDNObject(t *testing.T) {
	_, req, _ := fixture(t)
	missing := tacttest.NewCDN()
	t.Cleanup(missing.Close)
	client := cdn.New([]string{missing.Host()}, "tpr/test")
	if result, err := req.install(context.Background(), client); result != "" || !errors.Is(err, cdn.ErrNotFound) || !strings.Contains(err.Error(), req.Build.BuildConfig) {
		t.Fatalf("missing object = %q, %v", result, err)
	}
}

func TestInterfaceTranslationKeepsGameLanguage(t *testing.T) {
	_, req, client := fixture(t)
	req.Language = localize.German
	var mu sync.Mutex
	var journal []string
	req.Log = func(line string) {
		mu.Lock()
		defer mu.Unlock()
		journal = append(journal, line)
	}
	if _, err := req.install(context.Background(), client); err != nil {
		t.Fatal(err)
	}
	output := strings.Join(journal, "\n")
	if !strings.Contains(output, "Installationsmanifest:") || !strings.Contains(output, "frFR EU") || strings.Contains(output, "%!") {
		t.Fatalf("wrong locale or malformed journal: %s", output)
	}
	req.Build.BuildConfig = ""
	if _, err := req.install(context.Background(), client); err == nil || !strings.Contains(err.Error(), "unvollständig") {
		t.Fatalf("expected the missing-key error in German, got %v", err)
	}
}

func TestOfficialCDNHostsAndRedirects(t *testing.T) {
	client := officialCDN()
	if want := []string{"level3.blizzard.com", "us.cdn.blizzard.com"}; !reflect.DeepEqual(client.Hosts, want) || client.Path != "tpr/wow" {
		t.Fatalf("unexpected origins: %v / %q", client.Hosts, client.Path)
	}
	transport := client.HTTP.Transport.(*http.Transport)
	if transport.Proxy != nil {
		t.Fatal("the production client must connect directly")
	}
	defer transport.CloseIdleConnections()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if !strings.HasPrefix(r.URL.Path, "/tpr/wow/config/") {
			t.Errorf("unexpected URL %q", r.URL.Path)
		}
		http.Redirect(w, r, "http://elsewhere.invalid/", http.StatusFound)
	}))
	defer server.Close()
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if address != "level3.blizzard.com:80" && address != "us.cdn.blizzard.com:80" {
			t.Errorf("attempted to connect to %s", address)
			return nil, errors.New("unexpected destination")
		}
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	client.Tries = 1
	_, err := client.Get(context.Background(), "config", tact.KeyOf([]byte("fixture")), "")
	if err == nil || !strings.Contains(err.Error(), "302") || requests.Load() != 2 {
		t.Fatalf("request result = %v, requests = %d", err, requests.Load())
	}
}

func TestCatalogWithMultipleBuildsAndAnIncompleteEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "builds.json")
	data := []byte(`[
	  {"version":"1.60.1.71037", "build_id":71037, "build_config":"", "cdn_config":"bc770ae1ebe031a20b2866af12988469"},
	  {"version":"1.60.1.123", "build_id":123, "build_config":"8a430e4169d433be7df0543ee37eb6b2", "cdn_config":"c9062a97d894e3a72b1fcc846bdf7eb3", "note":"Autre build"}
	]`)
	if err := os.WriteFile(path, append([]byte{0xEF, 0xBB, 0xBF}, data...), 0o644); err != nil {
		t.Fatal(err)
	}
	builds, err := ReadBuilds(path, localize.French)
	if err != nil || len(builds) != 2 {
		t.Fatalf("catalog = %v, %v", builds, err)
	}
	b := builds[0]
	if b.BuildID != 71037 || b.BuildConfig != "" || b.CDNConfig != "bc770ae1ebe031a20b2866af12988469" {
		t.Fatalf("incorrect example catalog: %+v", b)
	}
	if _, err := b.pin(localize.French); err == nil || !strings.Contains(err.Error(), "build_config") {
		t.Fatalf("expected a message about the incomplete pin: %v", err)
	}
	if p, err := builds[1].pin(localize.French); err != nil || p.BuildID != 123 || p.Product != "wowf" || builds[1].Note != "Autre build" {
		t.Fatalf("wrong second build: %+v, %v", p, err)
	}
}
