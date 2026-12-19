package archtest

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestImportTable parses the imports of every package in the module and
// fails on anything the table in docs/plan/design.md section 11 forbids.
func TestImportTable(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	root, err := findRoot(wd)
	if err != nil {
		t.Fatal(err)
	}
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	modPath, err := modulePath(string(gomod))
	if err != nil {
		t.Fatal(err)
	}
	res, err := scan(root, modPath)
	if err != nil {
		t.Fatal(err)
	}
	if res.packages == 0 {
		t.Fatalf("no Go package found under %s: the tree walk is broken", root)
	}
	for _, v := range res.violations {
		t.Error(v)
	}
}

// TestScanSynthetic runs the tree walk on a small module made in a temp
// directory: violations are found, skipped directories are not read, an
// unknown directory is reported once, and an external test package may
// import its own package.
func TestScanSynthetic(t *testing.T) {
	root := t.TempDir()
	const mod = "example.com/m"
	imp := func(name string) string {
		return "package x\n\nimport (\n\t\"fmt\"\n\t_ \"" + mod + "/" + name + "\"\n)\n\nvar _ = fmt.Sprint\n"
	}
	writeFile(t, root, "internal/model/a.go", imp("internal/validate"))
	writeFile(t, root, "internal/model/a_test.go", imp("internal/testkit"))
	writeFile(t, root, "internal/model/testdata/t.go", imp("internal/validate"))
	writeFile(t, root, "internal/testkit/k.go", imp("internal/model"))
	writeFile(t, root, "internal/state/s.go", imp("internal/testkit"))
	writeFile(t, root, "internal/mystery/x.go", imp("internal/model"))
	writeFile(t, root, "internal/mystery/y.go", imp("internal/model"))
	writeFile(t, root, "internal/proxy/p_test.go", imp("internal/proxy"))
	writeFile(t, root, "internal/proxy/q_test.go", imp("internal/model"))
	writeFile(t, root, "docs/ignored/z.go", imp("internal/validate"))
	writeFile(t, root, ".hidden/h.go", imp("internal/validate"))
	writeFile(t, root, "scripts/s.go", imp("internal/validate"))
	writeFile(t, root, "cmd/solace-proxy/main.go", imp("internal/model"))
	writeFile(t, root, "tools/labcapture/main.go", imp("internal/fakebroker"))
	writeFile(t, root, "internal/model/notes.txt", "not Go\n")
	writeFile(t, root, "internal/integration/i_test.go", imp("internal/fakebroker"))
	writeFile(t, root, "internal/archtest/rules_extra.go", imp("internal/model"))
	res, err := scan(root, mod)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if res.packages != 9 {
		t.Errorf("packages = %d, want 9", res.packages)
	}
	want := []string{
		"internal/model/a.go: internal/model imports internal/validate",
		"directory \"internal/mystery\" holds Go files but is not a package",
		"internal/state/s.go: internal/state imports internal/testkit",
	}
	if len(res.violations) != len(want) {
		t.Fatalf("violations = %q, want %d", res.violations, len(want))
	}
	for i, w := range want {
		if !strings.Contains(res.violations[i], w) {
			t.Errorf("violation %d = %q, want it to contain %q", i, res.violations[i], w)
		}
	}
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

// TestScanParseError checks that a file that does not parse stops the walk.
func TestScanParseError(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "internal", "model")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.go"), []byte("this is not Go\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := scan(root, "example.com/m"); err == nil {
		t.Fatal("scan accepted a file that does not parse")
	}
}

func TestModulePath(t *testing.T) {
	tests := []struct {
		name    string
		gomod   string
		want    string
		wantErr bool
	}{
		{name: "plain", gomod: "module example.com/m\n\ngo 1.27\n", want: "example.com/m"},
		{name: "quoted", gomod: "module \"example.com/m\"\n", want: "example.com/m"},
		{name: "comment", gomod: "// head\nmodule example.com/m // note\n", want: "example.com/m"},
		{name: "missing", gomod: "go 1.27\n", wantErr: true},
		{name: "empty", gomod: "", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := modulePath(tc.gomod)
			if (err != nil) != tc.wantErr {
				t.Fatalf("modulePath error = %v, wantErr %t", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("modulePath = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFindRoot(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/m\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	got, err := findRoot(sub)
	if err != nil {
		t.Fatalf("findRoot: %v", err)
	}
	if got != root {
		t.Errorf("findRoot = %q, want %q", got, root)
	}
}

func TestModuleRelative(t *testing.T) {
	tests := []struct {
		imp  string
		want string
		ok   bool
	}{
		{imp: "example.com/m", want: ".", ok: true},
		{imp: "example.com/m/internal/model", want: "internal/model", ok: true},
		{imp: "example.com/mx/internal/model"},
		{imp: "fmt"},
		{imp: "github.com/other/m/internal/model"},
	}
	for _, tc := range tests {
		got, ok := moduleRelative("example.com/m", tc.imp)
		if got != tc.want || ok != tc.ok {
			t.Errorf("moduleRelative(%q) = %q, %t; want %q, %t", tc.imp, got, ok, tc.want, tc.ok)
		}
	}
}

type checkCase struct {
	name  string
	pkg   string
	test  bool
	imp   string
	want  string // empty: allowed; otherwise a substring of the error
	hints []string
}

// TestCheck covers every row of the import table, allowed and forbidden.
func TestCheck(t *testing.T) {
	for _, tc := range checkCases() {
		t.Run(tc.name, func(t *testing.T) {
			err := Check(tc.pkg, tc.test, tc.imp)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("Check(%q, %t, %q) = %v, want nil", tc.pkg, tc.test, tc.imp, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Check(%q, %t, %q) = nil, want an error containing %q", tc.pkg, tc.test, tc.imp, tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err, tc.want)
			}
			for _, h := range tc.hints {
				if !strings.Contains(err.Error(), h) {
					t.Errorf("error = %q, want it to contain the hint %q", err, h)
				}
			}
		})
	}
}

func TestCheckPackage(t *testing.T) {
	known := []string{
		"cmd/solace-proxy", "deploy", "tools/labcapture", "tools/loadgen",
		"internal/model", "internal/validate", "internal/secret", "internal/config",
		"internal/probe", "internal/state", "internal/proxy", "internal/admin",
		"internal/metrics", "internal/sysinfo", "internal/fakebroker",
		"internal/testkit", "internal/app", "internal/archtest", "internal/integration",
	}
	for _, pkg := range known {
		if err := CheckPackage(pkg); err != nil {
			t.Errorf("CheckPackage(%q) = %v, want nil", pkg, err)
		}
	}
	unknown := []string{
		".", "", "internal", "internal/newthing", "internal/proxy/wire", "cmd", "cmd/other",
		"cmd/solace-proxy/sub", "tools", "tools/a/b", "deploy/dev", "docs", "pkg/model",
	}
	for _, pkg := range unknown {
		err := CheckPackage(pkg)
		if err == nil {
			t.Errorf("CheckPackage(%q) = nil, want an error", pkg)
			continue
		}
		for _, h := range []string{pkg, "docs/plan/design.md section 11", "internal/archtest/rules.go"} {
			if !strings.Contains(err.Error(), h) {
				t.Errorf("CheckPackage(%q) = %q, want it to contain %q", pkg, err, h)
			}
		}
	}
}

func ip(name string) string { return "internal/" + name }

func checkCases() []checkCase {
	var cs []checkCase
	add := func(pkg string, test bool, imp, want string, hints ...string) {
		cs = append(cs, checkCase{
			name:  fmt.Sprintf("%s test=%t imports %s", pkg, test, imp),
			pkg:   pkg,
			test:  test,
			imp:   imp,
			want:  want,
			hints: hints,
		})
	}

	// Rows with an explicit allow list: every other table package is
	// checked, in a non-test and a test file.
	all := []string{
		"model", "validate", "secret", "config", "probe", "state", "proxy", "admin",
		"metrics", "sysinfo", "fakebroker", "testkit", "app", "archtest", "integration",
	}
	allow := map[string][]string{
		"model":      nil,
		"validate":   nil,
		"secret":     nil,
		"config":     {"model", "validate", "secret"},
		"probe":      {"model", "secret"},
		"state":      {"model"},
		"proxy":      {"model"},
		"admin":      {"model"},
		"metrics":    {"model"},
		"sysinfo":    {"model"},
		"fakebroker": {"model"},
		"testkit":    {"model"},
		"app":        {"model", "validate", "secret", "config", "probe", "state", "proxy", "admin", "metrics", "sysinfo"},
	}
	for _, pkg := range all {
		list, found := allow[pkg]
		if !found {
			continue
		}
		for _, test := range []bool{false, true} {
			for _, imp := range all {
				if imp == pkg {
					continue
				}
				allowed := test && imp == "testkit"
				// Design 15: probe tests run against the fake broker.
				allowed = allowed || (test && pkg == "probe" && imp == "fakebroker")
				for _, a := range list {
					allowed = allowed || a == imp
				}
				want := "imports " + ip(imp)
				if allowed {
					want = ""
				}
				add(ip(pkg), test, ip(imp), want)
			}
		}
	}

	// Rows that may import anything, except what nothing may import and
	// what only test files may import.
	for _, pkg := range []string{"internal/archtest", "internal/integration", "tools/labcapture", "deploy"} {
		for _, imp := range all {
			if ip(imp) == pkg {
				continue
			}
			switch imp {
			case "archtest", "integration":
				add(pkg, true, ip(imp), "no package may import it")
			case "testkit":
				add(pkg, false, ip(imp), "test files only")
				add(pkg, true, ip(imp), "")
			default:
				add(pkg, false, ip(imp), "")
				add(pkg, true, ip(imp), "")
			}
		}
	}
	add("tools/labcapture", false, "tools/loadgen", "no package may import it")
	add("tools/labcapture", false, "deploy", "no package may import it")
	add("internal/archtest", true, "cmd/solace-proxy", "")
	add("internal/archtest", false, "internal/unknownpkg", "")

	// cmd/solace-proxy.
	for _, imp := range []string{"app", "config", "model"} {
		add("cmd/solace-proxy", false, ip(imp), "")
		add("cmd/solace-proxy", true, ip(imp), "")
	}
	for _, imp := range []string{"validate", "secret", "probe", "state", "proxy", "admin", "metrics", "sysinfo", "fakebroker"} {
		add("cmd/solace-proxy", false, ip(imp), "imports "+ip(imp))
		add("cmd/solace-proxy", true, ip(imp), "imports "+ip(imp))
	}
	add("cmd/solace-proxy", false, ip("testkit"), "test files only")
	add("cmd/solace-proxy", true, ip("testkit"), "")
	add("cmd/solace-proxy", true, "tools/labcapture", "no package may import it")

	// Nothing imports archtest, integration, tools/* or deploy.
	for _, imp := range []string{"internal/archtest", "internal/integration", "tools/labcapture", "deploy"} {
		add("internal/model", false, imp, "no package may import it")
		add("internal/model", true, imp, "no package may import it")
		add("internal/app", true, imp, "no package may import it")
	}

	// testkit from a non-test file, from every kind of package.
	add("internal/state", false, "internal/testkit", "test files only")
	add("internal/app", false, "internal/testkit", "test files only")
	add("internal/testkit", false, "internal/testkit", "test files only")

	// Self imports: allowed from an external test package only.
	add("internal/model", true, "internal/model", "")
	add("internal/probe", true, "internal/probe", "")
	add("cmd/solace-proxy", true, "cmd/solace-proxy", "")
	add("tools/labcapture", true, "tools/labcapture", "")
	add("internal/model", false, "internal/model", "imports internal/model")
	add("internal/app", false, "internal/app", "imports internal/app")

	// Test files follow the row of their package plus testkit, and no more:
	// only the probe tests also get fakebroker (design 15: golden tests
	// against the fake broker); a non-test file of probe, and the test files
	// of the other packages, do not.
	add("internal/probe", true, "internal/fakebroker", "")
	add("internal/probe", false, "internal/fakebroker", "imports internal/fakebroker",
		"row \"probe\"", "internal/model, internal/secret")
	add("internal/state", true, "internal/fakebroker", "imports internal/fakebroker")
	add("internal/proxy", true, "internal/fakebroker", "imports internal/fakebroker")
	add("internal/app", true, "internal/fakebroker", "imports internal/fakebroker")

	// A target outside the table is not in any allow list.
	add("internal/model", false, "internal/unknownpkg", "imports internal/unknownpkg")
	add("internal/app", false, "internal/unknownpkg", "imports internal/unknownpkg")
	add("internal/proxy", false, ".", "imports .")

	// A package that is not in the table.
	add("internal/newthing", false, "internal/model", "not a package of the import table")
	add("internal/proxy/wire", false, "internal/model", "not a package of the import table")
	add("internal/proxy/wire", true, "internal/proxy", "not a package of the import table")
	add("tools/x/y", false, "internal/model", "not a package of the import table")
	add("cmd/other", false, "internal/model", "not a package of the import table")
	add(".", false, "internal/model", "not a package of the import table")

	// Actionable text: the forbidden import, the row, the way out.
	add("internal/model", false, "internal/validate", "imports internal/validate",
		"row \"model, validate, secret\"", "it may import nothing",
		"move the shared type or seam to internal/model",
		"docs/plan/design.md section 11", "internal/archtest/rules.go")
	add("internal/probe", true, "internal/state", "imports internal/state",
		"row \"probe\"", "internal/model, internal/secret, internal/testkit, internal/fakebroker")
	add("internal/state", false, "internal/testkit", "test files only",
		"keep the import in a _test.go file", "docs/plan/design.md section 11")
	add("internal/model", false, "tools/labcapture", "no package may import it",
		"row \"archtest, integration, tools/*, deploy (tests)\"", "internal/archtest/rules.go")
	return cs
}

// skipDir reports whether the tree walk leaves a directory out.
func skipDir(name string) bool {
	switch name {
	case "dist", "graphify-out", "scripts", "docs", "testdata":
		return true
	}
	return strings.HasPrefix(name, ".")
}

// moduleRelative returns imp relative to the module path, "." for the
// module root itself, and false for an import of another module.
func moduleRelative(modPath, imp string) (string, bool) {
	if imp == modPath {
		return ".", true
	}
	rest, ok := strings.CutPrefix(imp, modPath+"/")
	if !ok {
		return "", false
	}
	return rest, true
}

// modulePath reads the module path from the text of a go.mod file.
func modulePath(gomod string) (string, error) {
	for _, line := range strings.Split(gomod, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], "\"`"), nil
		}
	}
	return "", errors.New("go.mod has no module line: cannot tell which imports belong to this module")
}

// findRoot walks up from start to the directory that holds go.mod.
func findRoot(start string) (string, error) {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found in %s or any parent directory: run the test inside the module", start)
		}
		dir = parent
	}
}

type scanResult struct {
	packages   int      // directories that hold Go files
	violations []string // one line each, ready to print
}

// scan parses the imports of every Go file below root and checks them
// against the import table. A directory that is not in the table is
// reported once.
func scan(root, modPath string) (scanResult, error) {
	var res scanResult
	seen := map[string]bool{}
	reported := map[string]bool{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		relFile, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relFile = filepath.ToSlash(relFile)
		pkg := filepath.ToSlash(filepath.Dir(filepath.FromSlash(relFile)))
		if !seen[pkg] {
			seen[pkg] = true
			res.packages++
		}
		if perr := CheckPackage(pkg); perr != nil {
			if !reported[pkg] {
				reported[pkg] = true
				res.violations = append(res.violations, perr.Error())
			}
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", relFile, err)
		}
		isTest := strings.HasSuffix(d.Name(), "_test.go")
		for _, spec := range f.Imports {
			imp, uerr := strconv.Unquote(spec.Path.Value)
			if uerr != nil {
				return fmt.Errorf("%s: import %s: %w", relFile, spec.Path.Value, uerr)
			}
			rel, ok := moduleRelative(modPath, imp)
			if !ok {
				continue
			}
			if cerr := Check(pkg, isTest, rel); cerr != nil {
				res.violations = append(res.violations, relFile+": "+cerr.Error())
			}
		}
		return nil
	})
	if err != nil {
		return scanResult{}, fmt.Errorf("walk %s: %w", root, err)
	}
	return res, nil
}
