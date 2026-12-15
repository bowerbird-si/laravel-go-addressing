package addressing

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/bowerbird-si/laravel-go-addressing/internal/conformance"
)

func TestEmbeddedDataProvenance(t *testing.T) {
	manifest := conformance.Read[struct {
		SHA256 map[string]string
		Counts map[string]int
	}](t, "data/provenance.json")
	files, err := fs.Glob(embeddedData, "data/*.json.gz")
	conformance.NoError(t, err)
	conformance.Value(t, len(files), len(manifest.SHA256))
	for _, path := range files {
		data, err := embeddedData.ReadFile(path)
		conformance.NoError(t, err)
		if got, want := fmt.Sprintf("%x", sha256.Sum256(data)), manifest.SHA256[filepath.Base(path)]; got != want {
			t.Errorf("%s SHA-256 = %s, want %s", path, got, want)
		}
	}
	count := 0
	for _, values := range SubdivisionUpdateMap() {
		count += len(values)
	}
	conformance.Value(t, count, manifest.Counts["subdivision_updates"])
}
