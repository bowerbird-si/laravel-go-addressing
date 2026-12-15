// Ported from commerceguys/addressing v2.4.0 (commit 164051e14fde8e2805096035c83964f36af22e62, MIT).
// Command gen builds the embedded address datasets from the pinned PHP sources.
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	repository = "https://github.com/commerceguys/addressing"
	version    = "v2.4.0"
	commit     = "164051e14fde8e2805096035c83964f36af22e62"
	license    = "MIT"
	provenance = "commerceguys/addressing " + version + " (commit " + commit + ", " + license + ")"
)

func main() {
	upstream := flag.String("upstream", "", "pinned commerceguys/addressing source directory")
	zonetab := flag.String("zonetab", "/usr/share/zoneinfo/zone.tab", "IANA zone.tab path")
	out := flag.String("out", "data", "output directory")
	flag.Parse()
	if *upstream == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := generate(*upstream, *zonetab, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(upstream, zonetab, out string) (err error) {
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("generate addressing data: %v", failure)
		}
	}()
	zoneData := read(zonetab)
	countries := countryData(upstream, zoneData)
	formats := phpTable(string(read(filepath.Join(upstream, "src/AddressFormat/AddressFormatRepository.php"))), "function getDefinitions()", "return [").(map[string]any)
	for key, definition := range formats {
		if empty, ok := definition.([]any); ok && len(empty) == 0 {
			formats[key] = map[string]any{}
		}
	}
	subdivisions, count := subdivisionData(upstream)
	updates, updateCount := subdivisionUpdates(upstream)
	must(os.MkdirAll(out, 0755))
	hashes := map[string]string{
		"countries.json.gz": writeBundle(out, "countries.json.gz", countries),
		"formats.json.gz": writeBundle(out, "formats.json.gz", struct {
			Provenance  string
			Definitions map[string]any
		}{provenance, formats}),
		"subdivisions.json.gz":        writeBundle(out, "subdivisions.json.gz", subdivisions),
		"subdivision_updates.json.gz": writeBundle(out, "subdivision_updates.json.gz", updates),
	}
	manifest := struct {
		Upstream      string            `json:"upstream"`
		Version       string            `json:"version"`
		Commit        string            `json:"commit"`
		License       string            `json:"license"`
		Source        string            `json:"source"`
		ZoneTabSHA256 string            `json:"zone_tab_sha256"`
		Counts        map[string]int    `json:"counts"`
		SHA256        map[string]string `json:"sha256"`
	}{
		repository, version, commit, license, provenance, digest(zoneData),
		map[string]int{
			"locales": len(countries.Names), "countries": len(countries.Metadata), "formats": len(formats),
			"subdivision_groups": len(subdivisions.Groups), "subdivisions": count, "subdivision_updates": updateCount,
		},
		hashes,
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	must(err)
	return os.WriteFile(filepath.Join(out, "provenance.json"), append(data, '\n'), 0644)
}

func countryData(upstream string, zoneData []byte) countries {
	source := string(read(filepath.Join(upstream, "src/Country/CountryRepository.php")))
	base := phpTable(source, "function getBaseDefinitions()", "return [").(map[string]any)
	zones := timezones(zoneData)
	result := countries{Provenance: provenance, Metadata: make(map[string]countryMetadata), Names: make(map[string][]countryName)}
	for code, row := range base {
		fields := row.([]any)
		text := func(index int) string {
			if fields[index] == nil {
				return ""
			}
			return fields[index].(string)
		}
		result.Metadata[code] = countryMetadata{
			ThreeLetterCode: text(0), NumericCode: text(1), CurrencyCode: text(2), Timezones: zones[code],
		}
	}
	for _, locale := range phpTable(source, "$availableLocales =", "[").([]any) {
		result.AvailableLocales = append(result.AvailableLocales, locale.(string))
	}
	for _, path := range jsonFiles(upstream, "country") {
		locale := strings.TrimSuffix(filepath.Base(path), ".json")
		var names []countryName
		orderedObject(read(path), func(code string, data json.RawMessage) {
			var name string
			must(json.Unmarshal(data, &name))
			if _, ok := result.Metadata[code]; !ok {
				panic(fmt.Errorf("%s: missing metadata for %s", path, code))
			}
			names = append(names, countryName{Code: code, Name: name})
		})
		result.Names[locale] = names
	}
	if len(result.AvailableLocales) != len(result.Names) {
		panic(fmt.Errorf("country locale count differs from the PHP table"))
	}
	for _, locale := range result.AvailableLocales {
		if len(result.Names[locale]) != len(result.Metadata) {
			panic(fmt.Errorf("incomplete country data for %s", locale))
		}
	}
	return result
}

func timezones(data []byte) map[string][]string {
	zones := make(map[string][]string)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		columns := strings.Fields(line)
		if len(columns) < 3 {
			panic(fmt.Errorf("invalid zone.tab line %q", line))
		}
		code := strings.ToUpper(columns[0])
		zones[code] = append(zones[code], columns[2])
	}
	must(scanner.Err())
	for code, names := range zones {
		slices.Sort(names)
		zones[code] = slices.Compact(names)
	}
	return zones
}

func subdivisionData(upstream string) (subdivisions, int) {
	result := subdivisions{Provenance: provenance, Groups: make(map[string]subdivisionGroup)}
	count := 0
	for _, path := range jsonFiles(upstream, "subdivision") {
		var row struct {
			CountryCode  string          `json:"country_code"`
			Locale       *string         `json:"locale"`
			Parents      []string        `json:"parents"`
			Subdivisions json.RawMessage `json:"subdivisions"`
		}
		must(json.Unmarshal(read(path), &row))
		if len(row.Parents) == 0 {
			row.Parents = []string{row.CountryCode}
		}
		group := subdivisionGroup{CountryCode: row.CountryCode, Locale: row.Locale}
		orderedObject(row.Subdivisions, func(id string, data json.RawMessage) {
			var entry subdivision
			if string(data) != "[]" {
				must(json.Unmarshal(data, &entry))
			}
			entry.ID = id
			group.Subdivisions = append(group.Subdivisions, entry)
			count++
		})
		key := strings.Join(row.Parents, "\x00")
		if _, exists := result.Groups[key]; exists {
			panic(fmt.Errorf("duplicate subdivision group %q", row.Parents))
		}
		result.Groups[key] = group
	}
	return result, count
}

func subdivisionUpdates(upstream string) (map[string]map[string]string, int) {
	source := string(read(filepath.Join(upstream, "src/Subdivision/SubdivisionUpdater.php")))
	table := phpTable(source, "function getUpdateMap()", "return [").(map[string]any)
	updates := make(map[string]map[string]string, len(table))
	count := 0
	for country, rows := range table {
		values := rows.(map[string]any)
		updates[country] = make(map[string]string, len(values))
		for old, newValue := range values {
			updates[country][old] = newValue.(string)
		}
		count += len(values)
	}
	return updates, count
}

func orderedObject(data []byte, visit func(string, json.RawMessage)) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	start, err := decoder.Token()
	must(err)
	if start != json.Delim('{') {
		panic(fmt.Errorf("expected a JSON object, got %v", start))
	}
	for decoder.More() {
		key, err := decoder.Token()
		must(err)
		var value json.RawMessage
		must(decoder.Decode(&value))
		visit(key.(string), value)
	}
	_, err = decoder.Token()
	must(err)
}

func jsonFiles(root, group string) []string {
	files, err := filepath.Glob(filepath.Join(root, "resources", group, "*.json"))
	must(err)
	if len(files) == 0 {
		panic(fmt.Errorf("no JSON files in resources/%s", group))
	}
	return files
}

func read(path string) []byte {
	data, err := os.ReadFile(path)
	must(err)
	return data
}

func writeBundle(out, name string, value any) string {
	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	must(err)
	writer.Header = gzip.Header{ModTime: time.Time{}, Name: "", OS: 255}
	encoder := json.NewEncoder(writer)
	encoder.SetEscapeHTML(false)
	must(encoder.Encode(value))
	must(writer.Close())
	must(os.WriteFile(filepath.Join(out, name), compressed.Bytes(), 0644))
	return digest(compressed.Bytes())
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func must(err error) {
	if err != nil {
		panic(err)
	}
}
