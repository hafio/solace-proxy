// Package archtest enforces the import table of docs/plan/design.md section
// 11. This file holds the table and the pure checking function; the tree
// walk that feeds it lives in archtest_test.go. Packages are named relative
// to the module root in slash form, for example "internal/model" or
// "cmd/solace-proxy"; imports are named the same way.
//
// Reading of the table: it names top-level packages only, so a directory
// below one of them (for example internal/proxy/wire) has no row and is
// refused until a row is added here and in design 11. "tools/*" matches one
// directory level. A package's test files follow its row plus
// internal/testkit, plus what its row lists in testAllow: the test files of
// internal/probe may also import internal/fakebroker (design 15: probes are
// tested by golden tests against the fake broker), and nothing wider.
package archtest

import (
	"fmt"
	"slices"
	"strings"
)

const (
	internalDir = "internal/"
	toolsDir    = "tools/"
	mainPkg     = "cmd/solace-proxy"
	deployPkg   = "deploy"
	testkitPkg  = "internal/testkit"
	anyRowName  = "archtest, integration, tools/*, deploy (tests)"

	fixHint = "change the import table in docs/plan/design.md section 11 " +
		"and in internal/archtest/rules.go in the same change"
)

// row is one line of the import table.
type row struct {
	name     string   // the row of design 11 the package belongs to
	allow    []string // module-relative paths the package may import
	anything bool     // may import any package
	noImport bool     // no package may import it
	testOnly bool     // only _test.go files may import it

	// testAllow lists what only the package's test files may import besides
	// internal/testkit (design 15).
	testAllow []string
}

// internalPaths turns short package names into module-relative paths.
func internalPaths(names ...string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, internalDir+n)
	}
	return out
}

// lookup returns the row of a package named relative to the module root.
func lookup(pkg string) (row, bool) {
	switch {
	case pkg == mainPkg:
		return row{name: "cmd/solace-proxy", allow: internalPaths("app", "config", "model")}, true
	case pkg == deployPkg, isToolPkg(pkg):
		return row{name: anyRowName, anything: true, noImport: true}, true
	}
	name, ok := strings.CutPrefix(pkg, internalDir)
	if !ok {
		return row{}, false
	}
	switch name {
	case "model", "validate", "secret":
		return row{name: "model, validate, secret"}, true
	case "config":
		return row{name: "config", allow: internalPaths("model", "validate", "secret")}, true
	case "probe":
		return row{
			name:      "probe",
			allow:     internalPaths("model", "secret"),
			testAllow: internalPaths("fakebroker"),
		}, true
	case "state", "proxy", "admin", "metrics", "sysinfo":
		return row{name: "state, proxy, admin, metrics, sysinfo", allow: internalPaths("model")}, true
	case "fakebroker":
		return row{name: "fakebroker", allow: internalPaths("model")}, true
	case "testkit":
		return row{name: "testkit", allow: internalPaths("model"), testOnly: true}, true
	case "app":
		all := internalPaths("model", "validate", "secret", "config", "probe",
			"state", "proxy", "admin", "metrics", "sysinfo")
		return row{name: "app", allow: all}, true
	case "archtest", "integration":
		return row{name: anyRowName, anything: true, noImport: true}, true
	}
	return row{}, false
}

// isToolPkg reports whether pkg is tools/<name>, one level deep.
func isToolPkg(pkg string) bool {
	rest, ok := strings.CutPrefix(pkg, toolsDir)
	return ok && rest != "" && !strings.Contains(rest, "/")
}

// CheckPackage returns an error when pkg, a directory that holds Go files,
// has no row in the import table.
func CheckPackage(pkg string) error {
	if _, ok := lookup(pkg); ok {
		return nil
	}
	return fmt.Errorf("directory %q holds Go files but is not a package of the import table: "+
		"add a row for it in docs/plan/design.md section 11 and in internal/archtest/rules.go "+
		"in the same change (sub-packages need their own row)", pkg)
}

// Check reports whether package pkg may import imp. Both are named relative
// to the module root in slash form; imp is an import of this module (use "."
// for the module root itself). isTest is true for a _test.go file.
func Check(pkg string, isTest bool, imp string) error {
	if err := CheckPackage(pkg); err != nil {
		return err
	}
	// An external test package (package x_test) may import x.
	if isTest && imp == pkg {
		return nil
	}
	from, _ := lookup(pkg)
	who := pkg
	if isTest {
		who += " (test file)"
	}
	if to, ok := lookup(imp); ok {
		if to.noImport {
			return fmt.Errorf("%s imports %s, but no package may import it (row %q of the import table): "+
				"remove the import, or %s", who, imp, to.name, fixHint)
		}
		if to.testOnly && !isTest {
			return fmt.Errorf("%s imports %s, which test files only may import (row %q of the import table): "+
				"keep the import in a _test.go file, or %s", who, imp, to.name, fixHint)
		}
	}
	if from.anything {
		return nil
	}
	for _, a := range from.allow {
		if a == imp {
			return nil
		}
	}
	if isTest && imp == testkitPkg {
		return nil
	}
	if isTest && slices.Contains(from.testAllow, imp) {
		return nil
	}
	return fmt.Errorf("%s imports %s, which its row %q of the import table does not allow (it may import %s): "+
		"move the shared type or seam to internal/model, or %s",
		who, imp, from.name, allowedText(from, isTest), fixHint)
}

// allowedText lists what a package's row allows, for error messages.
func allowedText(r row, isTest bool) string {
	list := append([]string(nil), r.allow...)
	if isTest {
		list = append(list, testkitPkg)
		list = append(list, r.testAllow...)
	}
	if len(list) == 0 {
		return "nothing"
	}
	return strings.Join(list, ", ")
}
