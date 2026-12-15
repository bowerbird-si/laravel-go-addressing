// Package conformance provides helpers for replaying the shared PHP fixtures in tests.
package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type Case struct {
	ID       string
	Op       string
	Expected json.RawMessage
}

func Read[T any](t *testing.T, path string) T {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return Decode[T](t, data)
}

func Decode[T any](t *testing.T, data json.RawMessage) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

// Replay runs a named test for every case and returns the number executed.
func Replay[T any](t *testing.T, path string, check func(*testing.T, T)) int {
	t.Helper()
	file := Read[struct{ Cases []json.RawMessage }](t, path)
	seen := make(map[string]bool, len(file.Cases))
	for _, raw := range file.Cases {
		id := Decode[Case](t, raw).ID
		if id == "" || seen[id] {
			t.Fatalf("missing or duplicate fixture ID %q in %s", id, path)
		}
		seen[id] = true
		t.Run(id, func(t *testing.T) { check(t, Decode[T](t, raw)) })
	}
	return len(seen)
}

const TotalCases = 255

// CheckCount verifies one suite's replay count against its fixture file and
// verifies that the eight suites together account for the manifest's total.
func CheckCount(t *testing.T, dir, suite string, replayed int) {
	t.Helper()
	manifest := Read[struct {
		PHP   string
		Cases int
	}](t, filepath.Join(dir, "manifest.json"))
	if manifest.PHP != "8.5.12" || manifest.Cases != TotalCases {
		t.Fatalf("unexpected fixture manifest: %+v", manifest)
	}
	var total int
	for _, name := range []string{"locales", "countries", "address_formats", "subdivisions", "formatters", "zones", "validation", "laravel"} {
		file := Read[struct{ Cases []json.RawMessage }](t, filepath.Join(dir, name+".json"))
		count := len(file.Cases)
		if name == suite && replayed != count {
			t.Errorf("%s replayed %d cases, want %d", name, replayed, count)
		}
		total += count
	}
	if total != manifest.Cases {
		t.Errorf("found %d fixture cases, manifest says %d", total, manifest.Cases)
	}
}

// Equal compares the JSON representation so object key order is irrelevant and
// null, empty lists and empty objects are still distinct.
func Equal(t *testing.T, got any, want json.RawMessage) {
	t.Helper()
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(Decode[any](t, encoded), Decode[any](t, want)) {
		t.Errorf("got  %s\nwant %s", encoded, want)
	}
}

func Value[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %#v\nwant %#v", got, want)
	}
}

func NoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func Nullable[S ~string](s S) any {
	if s == "" {
		return nil
	}
	return s
}
