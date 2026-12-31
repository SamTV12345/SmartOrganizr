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

// contexts are the parts of the backend, each built in the same layers.
var contexts = []string{"archive", "assistant", "clubs", "identity", "library", "messaging", "schedule", "sheets"}

// shared may be used by every layer. It knows nothing about any context.
var shared = []string{"kernel", "platform/fault"}

// adapters are the layers that talk to the outside, with what they need for it. The
// persistence of every context is one, see allowed.
var adapters = map[string][]string{
	"assistant/provider":    {"assistant/services", "net/http"},
	"clubs/mail":            {"platform/mail"},
	"identity/keycloak":     {"github.com/Nerzal/gocloak/"},
	"library/wikidata":      {"net/http"},
	"messaging/live":        {},
	"messaging/persistence": {"messaging/webpush"}, // stores the keys that webpush makes
	"messaging/webpush":     {"github.com/SherClockHolmes/webpush-go", "net/http"},
	"schedule/ical":         {"github.com/arran4/golang-ical", "net/http"},
	"schedule/mail":         {"platform/mail"},
	"sheets/pdf":            {"github.com/pdfcpu/pdfcpu"},
	"sheets/recognition":    {"omr", "omr/nn"},
}

// sharedTables are read by a context that does not own them, because the data lies in the
// wrong table: the PDF of a piece belongs to the sheets, but is a column of the library.
var sharedTables = map[string][]string{"elements": {"library", "sheets"}}

// inside is all that rules and use cases may know besides the standard library.
var inside = []string{"github.com/google/uuid"}

// outside is the part of the standard library that they may not know.
var outside = []string{"database/sql", "net/http"}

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

func isStandard(name string) bool {
	first, _, _ := strings.Cut(name, "/")
	return !strings.Contains(first, ".") && !strings.HasPrefix(name, module)
}

// allowed tells whether a package of a context may import another package.
func allowed(context, from, to string) bool {
	own, isOurs := strings.CutPrefix(to, module)
	if isOurs && (isIn(own, shared) || own == context+"/domain") {
		return true
	}
	layer := strings.TrimPrefix(from, context+"/")
	switch layer {
	case "domain", "services":
		return isIn(to, inside) || isStandard(to) && !startsWith(to, outside)
	case "persistence/sqlc":
		return isStandard(to)
	}
	needs, known := adapters[from]
	if layer == "persistence" {
		needs, known = append([]string{"github.com/google/uuid", "platform/mysqltx", "platform/sqlnull", from + "/sqlc", "database/sql"}, needs...), true
	}
	if !known {
		return false // a new layer has to be named above
	}
	if isOurs {
		return isIn(own, needs)
	}
	return startsWith(to, needs) || isStandard(to) && !startsWith(to, outside)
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
		if own, isOurs := strings.CutPrefix(i.to, module); isOurs && contextOf(own) != "" {
			t.Errorf("%s must not import %s", i.file, i.to)
		}
	}
}

// Only the wiring builds adapters. The API also passes on what two of them write: the
// stream of news and calendars.
func TestOnlyWiringKnowsAdapters(t *testing.T) {
	passedOn := []string{"messaging/live", "schedule/ical"}
	for _, i := range imports(t) {
		own, _ := strings.CutPrefix(i.to, module)
		_, isAdapter := adapters[own]
		isAdapter = isAdapter || contextOf(own) != "" && strings.Contains(own, "/persistence")
		if !isAdapter || i.from == "wiring" || contextOf(i.from) != "" || i.from == "controllers" && isIn(own, passedOn) {
			continue
		}
		t.Errorf("%s must not import %s", i.file, i.to)
	}
}

// Whoever needs data of another context asks it instead of reading its tables.
func TestTablesHaveOneOwner(t *testing.T) {
	files, err := filepath.Glob("*/persistence/queries/*.sql")
	if err != nil || len(files) < len(contexts) {
		t.Fatalf("queries: %v %v", files, err)
	}
	comment := regexp.MustCompile(`(?m)^\s*--.*$`)
	table := regexp.MustCompile("(?i)\\b(?:from|join|into|update)\\s+`?(\\w+)")
	users := map[string][]string{}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		context := contextOf(filepath.ToSlash(file))
		for _, found := range table.FindAllStringSubmatch(comment.ReplaceAllString(string(raw), ""), -1) {
			if name := strings.ToLower(found[1]); !isIn(context, users[name]) {
				users[name] = append(users[name], context)
			}
		}
	}
	for name, contexts := range users {
		slices.Sort(contexts)
		if len(contexts) > 1 && !slices.Equal(contexts, sharedTables[name]) {
			t.Errorf("the table %s is used by %v", name, contexts)
		}
	}
}
