package cache

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/drumandbytes/momentarr/internal/model"
)

func TestPersistenceAndDomainSharing(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir, 1)
	if err != nil {
		t.Fatal(err)
	}
	cookies := []model.Cookie{{Name: "clearance", Value: "value"}}
	if err := store.Put("https://example.com/one", cookies, "ua"); err != nil {
		t.Fatal(err)
	}

	reopened, err := New(dir, 1)
	if err != nil {
		t.Fatal(err)
	}
	entry := reopened.Get("https://example.com/two")
	if entry == nil || len(entry.Cookies) != 1 || entry.Cookies[0].Value != "value" || entry.UserAgent != "ua" {
		t.Fatalf("unexpected entry: %+v", entry)
	}
}

func TestTTL(t *testing.T) {
	store, err := New(t.TempDir(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put("https://example.com", nil, "ua"); err != nil {
		t.Fatal(err)
	}
	path := store.pathFor("https://example.com")
	entry := Entry{SavedAt: time.Now().Add(-2 * time.Hour)}
	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if entry := store.Get("https://example.com"); entry != nil {
		t.Fatalf("expected expired entry, got %+v", entry)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected expired cache removal, got %v", err)
	}
}
