//go:build !(js && wasm)

package gallery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Cyenoch/mygostack/db"
	"github.com/Cyenoch/mygostack/db/persist"
	"github.com/egoist/mygo/ui"
)

func TestStackPrefsAppPersistence(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, home)
	}
	root, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if rel, err := filepath.Rel(home, root); err != nil || !filepath.IsLocal(rel) {
		t.Skip("no isolated config directory")
	}
	store, err := persist.OpenApp("mygoui")
	if err != nil {
		t.Fatal(err)
	}
	var dark *ui.Signal[bool]
	w := ui.NewTester(func() {
		dark = db.Persist(store, "gallery.dark", false)
	}, 120, 80)
	dark.Set(true)
	w.Close()
	if err := store.Close(t.Context()); err != nil {
		t.Fatalf("close file prefs store: %v", err)
	}

	reopened, err := persist.OpenFile(filepath.Join(root, "mygoui", "preferences"))
	if err != nil {
		t.Fatal(err)
	}
	w2 := ui.NewTester(func() {
		dark = db.Persist(reopened, "gallery.dark", false)
	}, 120, 80)
	if err := reopened.Flush(t.Context()); err != nil {
		t.Fatalf("flush reopened store: %v", err)
	}
	w2.Frame()
	if !dark.Peek() {
		w2.Close()
		_ = reopened.Close(t.Context())
		t.Fatal("expected persisted boolean preference to survive reopen")
	}
	w2.Close()
	if err := reopened.Close(t.Context()); err != nil {
		t.Fatalf("close reopened store: %v", err)
	}
}
