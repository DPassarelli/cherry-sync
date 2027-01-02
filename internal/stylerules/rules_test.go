package stylerules

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// findingRE matches one line of the style check's report, capturing the file and
// line it names.
var findingRE = regexp.MustCompile(`^(?:\./)?(\S+\.go):(\d+):\d+: \w+: `)

// fixtureCase is one function of a fixture: its name, the lines it spans, and
// which of those lines carry a "want" marker.
type fixtureCase struct {
	name       string
	first      int
	last       int
	wantLines  map[int]bool
	sourceFile string
}

// Behavior: an if statement with an init clause is flagged, except the comma-ok
// forms STYLE allows (map index, type assertion, channel receive); for loops and
// type switches keep their init.
func TestIfInit(t *testing.T) {
	checkFixture(t, "ifinit")
}

// checkFixture runs the style check over one fixture package and reports, one
// subtest per fixture function, every line flagged without a "want" marker and
// every marked line left unflagged.
func checkFixture(t *testing.T, fixture string) {
	t.Helper()
	dir := filepath.Join("testdata", fixture)
	cases := fixtureCases(t, dir)
	flagged := runStyleCheck(t, "./internal/stylerules/"+filepath.ToSlash(dir))

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for line := c.first; line <= c.last; line++ {
				got := flagged[c.sourceFile][line]
				want := c.wantLines[line]
				if got != want {
					t.Errorf("%s:%d: flagged = %v, want %v", c.sourceFile, line, got, want)
				}
			}
		})
	}
}

// fixtureCases parses every file of a fixture package into its functions, noting
// the lines a "want" comment marks as ones the style check must flag.
func fixtureCases(t *testing.T, dir string) []fixtureCase {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}

	var cases []fixtureCase
	fset := token.NewFileSet()
	for _, path := range files {
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		wantLines := map[int]bool{}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if comment.Text == "// want" {
					wantLines[fset.Position(comment.Pos()).Line] = true
				}
			}
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			cases = append(cases, fixtureCase{
				name:       fn.Name.Name,
				first:      fset.Position(fn.Pos()).Line,
				last:       fset.Position(fn.End()).Line,
				wantLines:  wantLines,
				sourceFile: filepath.ToSlash(path),
			})
		}
	}
	return cases
}

// runStyleCheck runs the project's style check over one package, given relative to
// the repository root, and returns the lines it flagged, keyed by file path
// relative to this package. Any output that is not a finding (a rules file that
// fails to load, a package that fails to build) fails the test outright, since a
// check that reports nothing for that reason would look like a clean pass.
func runStyleCheck(t *testing.T, pkg string) map[string]map[int]bool {
	t.Helper()
	out, err := exec.Command("../../_scripts/go-critic.sh", pkg).CombinedOutput()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("style check did not run: %v", err)
	}

	flagged := map[string]map[int]bool{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		// go run reports the checker's own non-zero exit on a line of its own,
		// which only restates that there were findings.
		if line == "" || line == "exit status 1" {
			continue
		}
		m := findingRE.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("style check printed something other than a finding:\n%s", out)
		}
		file := strings.TrimPrefix(m[1], "internal/stylerules/")
		n, convErr := strconv.Atoi(m[2])
		if convErr != nil {
			t.Fatal(convErr)
		}
		if flagged[file] == nil {
			flagged[file] = map[int]bool{}
		}
		flagged[file][n] = true
	}
	return flagged
}

// Behavior: a function or method is flagged when any of its results is a bare
// func() or func() error, directly or through a named type; a func() parameter,
// a func with parameters, and a value with a Close method are all allowed.
func TestCleanupFunc(t *testing.T) {
	checkFixture(t, "cleanupfunc")
}

// Behavior: a function, method, or function literal returning three or more
// values is flagged, named or not; the (T, error) and comma-ok (T, bool) pairs
// are allowed.
func TestTooManyResults(t *testing.T) {
	checkFixture(t, "manyresults")
}
