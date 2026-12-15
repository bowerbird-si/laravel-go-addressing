package addressing

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"testing"
)

func TestCoreDependenciesAreStandardLibrary(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", "-json", ".")
	output, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("go list: %v\n%s", err, exit.Stderr)
		}
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var pkg struct {
			ImportPath string
			Standard   bool
			DepOnly    bool
		}
		if err := decoder.Decode(&pkg); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if pkg.DepOnly && !pkg.Standard {
			t.Errorf("core imports non-stdlib package %s", pkg.ImportPath)
		}
	}
}
