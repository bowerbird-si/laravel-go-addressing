// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
package addressing

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed data/*.json.gz
var embeddedData embed.FS

func readBundle[T any](name string) T {
	file, err := embeddedData.Open("data/" + name)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		panic(err)
	}
	defer reader.Close()
	var result T
	if err := json.NewDecoder(reader).Decode(&result); err != nil {
		panic(fmt.Errorf("decode embedded %s: %w", name, err))
	}
	return result
}
