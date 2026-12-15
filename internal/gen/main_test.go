// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestPHPTable(t *testing.T) {
	source := `function sample() {
  // A PHP associative table containing a duplicate key.
  return [
   'BE' => ['BEL', '056', null],
   'pattern' => '\d{4}',
   'template' => "%postalCode %locality\n%country",
   'quoted' => 'Rue de l\'Exemple',
   'empty' => [],
   'duplicate' => 'initial',
   'duplicate' => 'final',
  ];
 }`
	want := map[string]any{
		"BE":        []any{"BEL", "056", nil},
		"pattern":   `\d{4}`,
		"template":  "%postalCode %locality\n%country",
		"quoted":    "Rue de l'Exemple",
		"empty":     []any{},
		"duplicate": "final",
	}
	if got := phpTable(source, "function sample()", "return ["); !reflect.DeepEqual(got, want) {
		t.Errorf("parsed table = %#v", got)
	}
}

func TestOrderedObject(t *testing.T) {
	var keys []string
	orderedObject([]byte(`{"07":{"name":"Example"},"02":[],"01":{"name":"Other Example"}}`), func(key string, _ json.RawMessage) {
		keys = append(keys, key)
	})
	if !slices.Equal(keys, []string{"07", "02", "01"}) {
		t.Errorf("JSON object order = %v", keys)
	}
}

func TestWriteBundleDeterministic(t *testing.T) {
	dir := t.TempDir()
	const name = "test.json.gz"
	value := map[string]string{"BE": "Belgium", "AD": "Andorra"}
	first := writeBundle(dir, name, value)
	encoded, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 2, 255}; !bytes.HasPrefix(encoded, want) {
		t.Errorf("gzip header = %x", encoded[:10])
	}
	second := writeBundle(dir, name, value)
	if first != second || first != digest(encoded) {
		t.Errorf("file digest changed: %q, %q", first, second)
	}
	reader, err := gzip.NewReader(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	decoded, err := io.ReadAll(reader)
	if err != nil || string(decoded) != "{\"AD\":\"Andorra\",\"BE\":\"Belgium\"}\n" {
		t.Errorf("decoded = %q, %v", decoded, err)
	}
}

func TestTimezoneOrder(t *testing.T) {
	input := []byte("# Comment\nUS\t+00\tExample/Z\nUS\t+00\tExample/A\nUS\t+00\tExample/A\nBE\t+00\tEurope/Brussels\n")
	want := map[string][]string{"US": {"Example/A", "Example/Z"}, "BE": {"Europe/Brussels"}}
	if got := timezones(input); !reflect.DeepEqual(got, want) {
		t.Errorf("sorted timezones = %v", got)
	}
}
