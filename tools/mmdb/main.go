// mmdb-build: generate a minimal MaxMind-format country database
// (chnroutes.mmdb) from plain-text per-country CIDR lists, e.g. the
// text lists published by Loyalsoldier/geoip.
//
// Each line holds one CIDR ("1.0.1.0/24"). Tokens are also split on
// commas, so a comma-separated line still parses instead of being
// skipped.
//
// Every network is mapped to its own country; any address not covered
// has no record. That makes Surge's GEOIP,<CC> rules match exactly the
// listed ranges of that country and nothing else.
//
// Usage: mmdb-build <out.mmdb> <ISO>:<cidr-list.txt> [<ISO>:<cidr-list.txt> ...]
// Example: mmdb-build chnroutes.mmdb CN:cn.txt MY:my.txt
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/inserter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
)

// countryInfo mirrors the GeoLite2-Country record layout so readers
// (Surge GEOIP rules, geoip2 libraries, ...) see a familiar structure.
// Only country.iso_code is actually used for GEOIP matching.
type countryInfo struct {
	geonameID uint32
	names     map[string]string
}

var countries = map[string]countryInfo{
	"CN": {
		geonameID: 1814991,
		names: map[string]string{
			"de": "China", "en": "China", "es": "China", "fr": "Chine",
			"ja": "中国", "pt-BR": "China", "ru": "China", "zh-CN": "中国",
		},
	},
	"MY": {
		geonameID: 1733045,
		names: map[string]string{
			"de": "Malaysia", "en": "Malaysia", "es": "Malasia", "fr": "Malaisie",
			"ja": "マレーシア", "pt-BR": "Malásia", "ru": "Малайзия", "zh-CN": "马来西亚",
		},
	},
}

func recordFor(iso string) mmdbtype.DataType {
	info := countries[iso]
	names := mmdbtype.Map{}
	for lang, name := range info.names {
		names[mmdbtype.String(lang)] = mmdbtype.String(name)
	}
	return mmdbtype.Map{
		"country": mmdbtype.Map{
			"geoname_id":           mmdbtype.Uint32(info.geonameID),
			"is_in_european_union": mmdbtype.Bool(false),
			"iso_code":             mmdbtype.String(iso),
			"names":                names,
		},
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

// insertList reads one CIDR list and inserts every network with the
// record for iso. It returns the number of networks inserted and fails
// the whole build if the list yields nothing: publishing a database
// silently missing a country would make every GEOIP rule for that
// country miss, with no error anywhere.
func insertList(writer *mmdbwriter.Tree, iso, path string) int {
	in, err := os.Open(path)
	if err != nil {
		fail("open input %s: %v", path, err)
	}
	defer in.Close()

	record := recordFor(iso) // immutable: safe to reuse for every insert
	inserted := 0
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Split on commas as tolerance: upstream publishes one CIDR
		// per line; a comma-separated line still parses instead of
		// being skipped.
		for _, tok := range strings.Split(line, ",") {
			tok = strings.TrimSpace(tok)
			if tok == "" || strings.HasPrefix(tok, "#") {
				continue
			}
			_, network, err := net.ParseCIDR(tok)
			if err != nil {
				fmt.Fprintln(os.Stderr, "skip invalid CIDR:", tok)
				continue
			}
			// ReplaceWith keeps the result deterministic when input
			// ranges overlap each other.
			if err := writer.InsertFunc(network, inserter.ReplaceWith(record)); err != nil {
				fail("insert %s: %v", network, err)
			}
			inserted++
		}
	}
	if err := scanner.Err(); err != nil {
		fail("read input %s: %v", path, err)
	}
	if inserted == 0 {
		fail("no networks inserted from %s (%s): refusing to write a database missing a country", path, iso)
	}
	return inserted
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: mmdb-build <out.mmdb> <ISO>:<cidr-list.txt> [<ISO>:<cidr-list.txt> ...]")
		os.Exit(2)
	}
	outPath := os.Args[1]

	type input struct{ iso, path string }
	var inputs []input
	var descParts []string
	for _, arg := range os.Args[2:] {
		iso, path, ok := strings.Cut(arg, ":")
		if !ok || path == "" {
			fail("bad input %q: want <ISO>:<cidr-list.txt>", arg)
		}
		iso = strings.ToUpper(strings.TrimSpace(iso))
		if _, known := countries[iso]; !known {
			fail("unknown country %q: add it to the countries table first", iso)
		}
		inputs = append(inputs, input{iso, path})
		descParts = append(descParts, fmt.Sprintf("%s (%s)", countries[iso].names["en"], iso))
	}

	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType: "GeoLite2-Country",
		RecordSize:   24,
		Languages:    []string{"de", "en", "es", "fr", "ja", "pt-BR", "ru", "zh-CN"},
		Description: map[string]string{
			"en": strings.Join(descParts, " + ") + " IP ranges database",
		},
	})
	if err != nil {
		fail("mmdbwriter.New: %v", err)
	}

	for _, in := range inputs {
		n := insertList(writer, in.iso, in.path)
		fmt.Printf("%s: inserted %d networks from %s\n", in.iso, n, in.path)
	}

	out, err := os.Create(outPath)
	if err != nil {
		fail("create output: %v", err)
	}
	if _, err := writer.WriteTo(out); err != nil {
		fail("write mmdb: %v", err)
	}
	if err := out.Close(); err != nil {
		fail("close output: %v", err)
	}

	fmt.Printf("wrote %s\n", outPath)
}
