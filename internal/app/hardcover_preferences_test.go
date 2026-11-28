package app

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestHardcoverProgressDefaultAndOverrides(t *testing.T) {
	f := &progFake{hasRead: true, status: 2, ub: 68, readID: 90, edPages: 300}
	a, b, id := progApp(t, f, "reading")
	switches := func(on bool) {
		t.Helper()
		b.request("GET", "/hardcover", nil)
		form := url.Values{}
		if on {
			form.Set("progress", "on")
		}
		expect(t, b.request("POST", "/hardcover/switches", form), 303)
	}
	choice := func(form url.Values) {
		t.Helper()
		b.request("GET", bookPath(id), nil)
		expect(t, b.request("POST", bookPath(id)+"/hardcover/progress-sync", form), 303)
	}
	check := func(value string, want bool) {
		t.Helper()
		before := len(f.mutations)
		saveProgress(t, a, b, id, "page", value)
		if got := len(f.mutations) > before; got != want {
			t.Fatalf("progress %s sent=%v, want %v", value, got, want)
		}
		data, err := a.bookPageData(id)
		if err != nil {
			t.Fatal(err)
		}
		if data["HardcoverProgressSync"] != want {
			t.Fatalf("book page setting: %v", data["HardcoverProgressSync"])
		}
	}
	check("10", false)
	switches(true)
	if len(f.mutations) != 0 {
		t.Fatal("saving default sent progress")
	}
	check("20", true)
	choice(url.Values{}) // Explicit off overrides global on.
	check("30", false)
	switches(false)
	switches(true)
	check("40", false)
	choice(url.Values{"use_default": {"1"}, "enabled": {"1"}})
	check("50", true)
	switches(false)
	check("60", false)
	choice(url.Values{"enabled": {"1"}})
	check("70", true)
	switches(true)
	switches(false)
	check("80", true)
	// A newly linked book follows the current default too.
	choice(url.Values{"use_default": {"1"}})
	switches(true)
	if err := saveBookLink(a.store.DB, id, hcCandidate{BookID: 501}, "t"); err != nil {
		t.Fatal(err)
	}
	link, err := getBookLink(a.store.DB, id)
	if err != nil || !link.progressSyncEnabled(true) || link.ProgressSyncOverride {
		t.Fatalf("new link: %+v %v", link, err)
	}
	// An explicit off and the global default survive JSON export and restore.
	choice(url.Values{})
	var exported exportFile
	if err := a.store.Write(func(tx *sql.Tx) error { var err error; exported, err = exportLibrary(tx); return err }); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(exported)
	if err != nil {
		t.Fatal(err)
	}
	decoded, problems, err := decodeExport(raw)
	if err != nil || len(problems) > 0 {
		t.Fatal(err, problems)
	}
	target := testApp(t, true)
	if err := target.store.Write(func(tx *sql.Tx) error { _, err := restoreExport(tx, decoded); return err }); err != nil {
		t.Fatal(err)
	}
	links, err := loadBookLinks(target.store.DB)
	if err != nil || len(links) != 1 || !links[0].ProgressSyncOverride || links[0].progressSyncEnabled(true) {
		t.Fatalf("restored links: %+v %v", links, err)
	}
	prefs, err := readMeta(target.store.DB, "preferences", defaultPreferences)
	if err != nil || !prefs.HardcoverProgressSync {
		t.Fatal("lost global default", err)
	}
	response := b.request("GET", "/hardcover", nil)
	expect(t, response, 200)
	if !strings.Contains(response.Body.String(), `name="progress" checked`) {
		t.Fatal("default missing from settings")
	}
}

func TestMigrateHardcoverProgressOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.sqlite3")
	if err := migrateFile(path, migrations[:30]); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`INSERT INTO books(id,title,author,identity,position,added_at,source) VALUES(1,'On','Author','on|author',0,'2026-01-01','manual'),(2,'Off','Author','off|author',1,'2026-01-01','manual')`,
		`INSERT INTO book_hardcover(book_id,hardcover_book_id,linked_at,progress_sync) VALUES(1,500,'t',1),(2,501,'t',0)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	if err := migrateFile(path, migrations); err != nil {
		t.Fatal(err)
	}
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	links, err := loadBookLinks(db)
	if err != nil || len(links) != 2 {
		t.Fatal(links, err)
	}
	if !links[0].progressSyncEnabled(false) || links[1].progressSyncEnabled(false) || !links[1].progressSyncEnabled(true) {
		t.Fatalf("migration changed choices: %+v", links)
	}
}
