package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The rules of docs/architecture.md. Do not widen them to make a test pass: whoever needs
// another dependency changes the architecture and says so in the pull request.

const module = "api_go/"

// contexts are the parts of the backend that are built in layers. Everything else is
// older code that moves into a context bit by bit.
var contexts = []string{"sheets"}

// ownedTables may only appear in the queries of their context.
var ownedTables = map[string][]string{
	"sheets": {"note_score", "sheet_annotation", "note_tempo"},
}

// shared may be used by every layer. It knows nothing about any context.
var shared = []string{"kernel", "platform/fault"}

// adapters are the layers that talk to the outside, with what they need for it.
var adapters = map[string][]string{
	"sheets/persistence": {"platform/mysqltx", "sheets/persistence/sqlc"},
	"sheets/pdf":         {"github.com/pdfcpu/pdfcpu"},
	"sheets/recognition": {"omr", "omr/nn"},
}

// outside is what neither rules nor use cases may know.
var outside = []string{"database/sql", "net/http", "github.com/", "go.uber.org/"}

type importing struct{ file, from, to string }

// imports returns who imports what, without tests and generated code.
func imports(t *testing.T) []importing {
	t.Helper()
	var result []importing
	err := filepath.WalkDir(".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range parsed.Imports {
			to, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			result = append(result, importing{file, path.Dir(filepath.ToSlash(file)), to})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func isIn(name string, list []string) bool { return slices.Contains(list, name) }

func startsWith(name string, prefixes []string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}

func contextOf(dir string) string {
	first, _, _ := strings.Cut(dir, "/")
	if isIn(first, contexts) {
		return first
	}
	return ""
}

// allowed tells whether a package of a context may import another package.
func allowed(context, from, to string) bool {
	own, isOurs := strings.CutPrefix(to, module)
	if isOurs && (isIn(own, shared) || own == context+"/domain") {
		return true
	}
	switch strings.TrimPrefix(from, context+"/") {
	case "domain", "services":
		return !isOurs && !startsWith(to, outside)
	case "persistence/sqlc":
		return !isOurs
	}
	needs, known := adapters[from]
	if !known {
		return false // a new layer has to be named above
	}
	if isOurs {
		return isIn(own, needs)
	}
	return !strings.Contains(to, ".") || startsWith(to, needs)
}

func TestContextsPointInwards(t *testing.T) {
	seen := map[string]bool{}
	for _, i := range imports(t) {
		if context := contextOf(i.from); context != "" {
			seen[context] = true
			if !allowed(context, i.from, i.to) {
				t.Errorf("%s must not import %s", i.file, i.to)
			}
		}
	}
	for _, context := range contexts {
		if !seen[context] {
			t.Errorf("no code found for the context %s", context)
		}
	}
}

func TestSharedCodeKnowsNoContext(t *testing.T) {
	for _, i := range imports(t) {
		if i.from != "kernel" && !strings.HasPrefix(i.from, "platform/") {
			continue
		}
		if own, isOurs := strings.CutPrefix(i.to, module); isOurs && !isIn(own, shared) {
			t.Errorf("%s must not import %s", i.file, i.to)
		}
	}
}

// Only the wiring builds adapters; the PDF tool is also used by the export of folders.
func TestOnlyWiringKnowsAdapters(t *testing.T) {
	exceptions := []importing{{"service/pdfService.go", "service", module + "sheets/pdf"}}
	for _, i := range imports(t) {
		own, _ := strings.CutPrefix(i.to, module)
		if _, isAdapter := adapters[own]; !isAdapter || i.from == "wiring" || slices.Contains(exceptions, i) {
			continue
		}
		t.Errorf("%s must not import %s", i.file, i.to)
	}
}

func TestTablesHaveOneOwner(t *testing.T) {
	files, err := filepath.Glob("*/persistence/queries/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range append(files, "data/sql/queries/query.sql") {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		queries := regexp.MustCompile(`(?m)^\s*--.*$`).ReplaceAllString(string(raw), "")
		for owner, tables := range ownedTables {
			for _, table := range tables {
				if contextOf(filepath.ToSlash(file)) != owner && regexp.MustCompile(`\b`+table+`\b`).MatchString(queries) {
					t.Errorf("%s uses the table %s of the context %s", file, table, owner)
				}
			}
		}
	}
}
