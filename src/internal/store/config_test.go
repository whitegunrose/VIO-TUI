package store

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// keyFor stands in for machineSecret: a different name is like a different
// user or host name, so a file saved with one can't be decrypted with another.
func keyFor(name string) func() ([]byte, error) {
	return func() ([]byte, error) {
		sum := sha256.Sum256([]byte("vio-canvas-config|test|" + name))
		return sum[:], nil
	}
}

func tempConfigPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "vio", configFileName)
}

const fakeToken = "fake-test-token-not-real"

func TestLoadCanvasConfigRoundTrip(t *testing.T) {
	path := tempConfigPath(t)
	want := CanvasConfig{Domain: "school.instructure.com", Token: fakeToken, PollMinutes: 7}
	if err := saveCanvasConfigTo(path, want, keyFor("laptop")); err != nil {
		t.Fatal(err)
	}

	got, exists, err := loadCanvasConfigFrom(path, keyFor("laptop"))
	if err != nil || !exists {
		t.Fatalf("load: exists=%v err=%v", exists, err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLoadCanvasConfigMissingFile(t *testing.T) {
	got, exists, err := loadCanvasConfigFrom(tempConfigPath(t), keyFor("laptop"))
	if err != nil || exists || got != (CanvasConfig{}) {
		t.Fatalf("missing file: cfg=%+v exists=%v err=%v", got, exists, err)
	}
}

// US-37 regression: a config saved under another key (e.g. the computer's
// host name changed) used to make main.go panic. It must load, keep the
// domain and poll minutes, report UnreadableConfigError, and leave the file
// alone.
func TestLoadCanvasConfigDifferentKeyUS37(t *testing.T) {
	path := tempConfigPath(t)
	saved := CanvasConfig{Domain: "school.instructure.com", Token: fakeToken, PollMinutes: 12}
	if err := saveCanvasConfigTo(path, saved, keyFor("old-hostname")); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}

	got, exists, err := loadCanvasConfigFrom(path, keyFor("new-hostname"))

	var unreadable *UnreadableConfigError
	if !errors.As(err, &unreadable) || !IsUnreadableConfig(err) {
		t.Fatalf("err = %v, want *UnreadableConfigError", err)
	}
	if !unreadable.TokenOnly {
		t.Errorf("TokenOnly = false, want true (only the token was unreadable)")
	}
	if !exists {
		t.Errorf("exists = false, want true")
	}
	if got.Domain != saved.Domain || got.PollMinutes != saved.PollMinutes {
		t.Errorf("domain/poll not kept: got %+v", got)
	}
	if got.Token != "" || got.HasCredentials() {
		t.Errorf("token should be empty, got %+v", got)
	}
	if strings.Contains(err.Error(), fakeToken) {
		t.Errorf("error message leaks the token: %v", err)
	}
	assertConfigUntouched(t, path, before, old)
}

func TestLoadCanvasConfigBadJSONUS37(t *testing.T) {
	path := tempConfigPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	before := []byte(`{"canvas_domain": "school.instructure.com", "canvas_token_enc": "sec`)
	if err := os.WriteFile(path, before, 0o600); err != nil { // test fixture, not an app write
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}

	got, exists, err := loadCanvasConfigFrom(path, keyFor("laptop"))

	var unreadable *UnreadableConfigError
	if !errors.As(err, &unreadable) {
		t.Fatalf("err = %v, want *UnreadableConfigError", err)
	}
	if unreadable.TokenOnly {
		t.Errorf("TokenOnly = true for a file that isn't JSON")
	}
	if !exists || got.HasCredentials() {
		t.Errorf("exists=%v cfg=%+v", exists, got)
	}
	assertConfigUntouched(t, path, before, old)
}

func TestOtherConfigErrorsAreNotUnreadable(t *testing.T) {
	// A directory where the file should be: a read error, not US-37's case
	path := tempConfigPath(t)
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	_, _, err := loadCanvasConfigFrom(path, keyFor("laptop"))
	if err == nil || IsUnreadableConfig(err) {
		t.Fatalf("err = %v, want a plain read error", err)
	}
}

func assertConfigUntouched(t *testing.T, path string, before []byte, mtime time.Time) {
	t.Helper()
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("config.json was rewritten on load")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(mtime) {
		t.Errorf("config.json mtime changed: %v -> %v", mtime, info.ModTime())
	}
	matches, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*"))
	if len(matches) != 1 {
		t.Errorf("extra files next to config.json: %v", matches)
	}
}
