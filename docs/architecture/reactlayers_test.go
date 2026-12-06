package architecture

// The React half of the structural view (V1).
//
// dependency-rules.md and layers_test.go cover the Go packages. This file
// covers web/src/app, which viewpoints.md recorded as gap G3: "the React tree
// has no declared module rule, so C10 is half answered."
//
// The rule is the same shape as the Go one — an import may point sideways at
// the cross-cutting kit, or outward at a wider area, but the kit may not know
// about a feature:
//
//	core     cross-cutting. May import core. Imported by anything.
//	feature  a user-facing area. May import core and other features.
//	outer    the composition root and the dev harness. May import anything.
//
// So the only drift this catches is a core file reaching into a feature or the
// root — the one thing that would stop the kit being reusable.
//
// Run it with the Go half:
//
//	go test ./docs/architecture/

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// reactRoot is the tree this rule governs, relative to the repository root.
const reactRoot = "web/src/app"

// reactRank orders the layers, most widely reused first.
var reactRank = map[string]int{
	"core":    0,
	"feature": 1,
	"outer":   2,
}

// reactLayers is the declared membership, keyed by layer. Entries are top-level
// names under web/src/app; a sub-directory inherits the layer of the entry that
// contains it, exactly as the Go table does.
var reactLayers = map[string][]string{
	"core": {
		"actions", "config", "details", "dialogs", "documentation", "editor",
		"env.ts", "error-pages", "forms", "icons", "links", "lists", "loading",
		"reducers", "selection", "styles", "theme", "ui", "util", "worker",
	},
	"feature": {
		"admin", "alerts", "escalation-policies", "localdev", "public",
		"rotations", "schedules", "services", "users", "wizard",
	},
	"outer": {
		"apollo.js", "index.tsx", "main", "NewVersionCheck.tsx", "reduxStore.ts",
		"storybook", "urql.ts",
	},
}

// reactDeviation is an outward import that is allowed, with the reason recorded
// in react-dependency-rules.md. As in the Go table, an entry that matches no
// import fails the test, so resolving one is a two-file change.
type reactDeviation struct {
	id   string
	from string
	to   string
}

var reactDeviations = []reactDeviation{
	{"RD1", "util", "schedules"},
	{"RD2", "dialogs", "main"},
}

// reactSourceRe matches a relative import or a dynamic import specifier.
var reactSourceRe = regexp.MustCompile(`(?:from\s+|import\s*\()\s*['"](\.[^'"]+)['"]`)

// reactSkipRe matches the files that sit at the outer edge — the React analogue
// of gap G4: a story or a test may reach anywhere without being drift.
var reactSkipRe = regexp.MustCompile(`\.(stories|test)\.`)

// reactLayerOf resolves a top-level name under web/src/app to its layer,
// following the sub-directory-inherits-the-parent rule.
func reactLayerOf(name string) (string, bool) {
	for layer, members := range reactLayers {
		for _, m := range members {
			if name == m || strings.HasPrefix(name, m+"/") {
				return layer, true
			}
		}
	}

	return "", false
}

// relToReactRoot returns the path of a walked file relative to web/src/app,
// with forward slashes.
func relToReactRoot(t *testing.T, path string) string {
	t.Helper()

	rel, err := filepath.Rel(filepath.Join(repoRoot(t), filepath.FromSlash(reactRoot)), path)
	if err != nil {
		t.Fatalf("relative path %s: %v", path, err)
	}

	return filepath.ToSlash(rel)
}

// reactImports walks dir and returns the top-level names under web/src/app that
// its source files import. Stories and tests are skipped (see reactSkipRe).
func reactImports(t *testing.T, dir string) map[string]bool {
	t.Helper()

	out := map[string]bool{}

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}

			return nil
		}

		base := filepath.Base(path)
		if strings.HasSuffix(base, ".d.ts") || reactSkipRe.MatchString(base) {
			return nil
		}
		switch filepath.Ext(base) {
		case ".ts", ".tsx", ".js", ".jsx":
		default:
			return nil
		}

		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		parts := strings.Split(relToReactRoot(t, path), "/")
		dirParts := parts[:len(parts)-1]

		for _, m := range reactSourceRe.FindAllStringSubmatch(string(b), -1) {
			// Resolve the specifier against the importing file's directory,
			// then take the first segment under web/src/app.
			seg := make([]string, 0, len(dirParts)+2)
			for _, s := range append(append([]string{}, dirParts...), strings.Split(m[1], "/")...) {
				switch s {
				case "", ".":
					continue
				case "..":
					if len(seg) > 0 {
						seg = seg[:len(seg)-1]
					}
				default:
					seg = append(seg, s)
				}
			}
			if len(seg) == 0 {
				continue // resolved outside web/src/app
			}

			out[seg[0]] = true
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}

	return out
}

// hasReactSource reports whether dir holds any React source file.
func hasReactSource(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}

			return nil
		}
		switch filepath.Ext(path) {
		case ".ts", ".tsx", ".js", ".jsx":
			found = true
		}

		return nil
	})

	return found
}

func TestReactLayerDeclarations(t *testing.T) {
	root := filepath.Join(repoRoot(t), filepath.FromSlash(reactRoot))

	if _, err := os.Stat(root); err != nil {
		t.Fatalf("%s: %v", reactRoot, err)
	}

	seen := map[string]string{}
	for layer, members := range reactLayers {
		for _, m := range members {
			if prev, dup := seen[m]; dup {
				t.Errorf("%s is declared in both %s and %s", m, prev, layer)
			}
			seen[m] = layer

			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(m))); err != nil {
				t.Errorf("declared %s entry %q (%s) is not on disk", reactRoot, m, layer)
			}
		}
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if _, ok := seen[e.Name()]; ok {
			continue
		}
		if !hasReactSource(filepath.Join(root, e.Name())) {
			continue // nothing to declare
		}
		t.Errorf("%s/%s is not declared in any layer; add it to reactLayers here and to react-dependency-rules.md", reactRoot, e.Name())
	}
}

func TestReactImportsPointInward(t *testing.T) {
	root := filepath.Join(repoRoot(t), filepath.FromSlash(reactRoot))

	allowed := map[string]bool{}
	for _, d := range reactDeviations {
		allowed[d.from+"->"+d.to] = true
	}
	used := map[string]bool{}

	type finding struct{ msg string }
	var findings []finding

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if layer, ok := reactLayerOf(e.Name()); !ok || layer != "core" {
			// An undeclared entry is reported by TestReactLayerDeclarations.
			// Only core is constrained here: a feature may import a feature,
			// and the root may import anything.
			continue
		}

		for target := range reactImports(t, filepath.Join(root, filepath.FromSlash(e.Name()))) {
			if target == e.Name() {
				continue
			}
			toLayer, ok := reactLayerOf(target)
			if !ok {
				continue // not part of the React tree
			}
			if reactRank[toLayer] <= reactRank["core"] {
				continue
			}

			key := e.Name() + "->" + target
			if allowed[key] {
				used[key] = true

				continue
			}
			findings = append(findings, finding{
				msg: reactRoot + "/" + e.Name() + " (core) imports " + target +
					" (" + toLayer + "): outward. Move the target into core, or " +
					"record the deviation in react-dependency-rules.md and here.",
			})
		}
	}

	sort.Slice(findings, func(i, j int) bool { return findings[i].msg < findings[j].msg })
	for _, f := range findings {
		t.Error(f.msg)
	}

	for key := range allowed {
		if used[key] {
			continue
		}
		parts := strings.SplitN(key, "->", 2)
		t.Errorf("deviation %s -> %s matches no import; delete it from reactlayers_test.go and from react-dependency-rules.md", parts[0], parts[1])
	}
}
