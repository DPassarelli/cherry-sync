// Package manyresults holds one case per condition that decides whether a
// function's results break the STYLE rule against returning three or more values.
// A line the style check must flag ends in a "want" comment.
package manyresults

type thing struct{}

func noResults() {}

func oneResult() int { return 0 }

func valueAndError() (int, error) { return 0, nil }

func commaOk() (int, bool) { return 0, true }

func threeResults() (int, string, error) { return 0, "", nil } // want

func threeNamedResults() (n, m int, err error) { return 0, 0, nil } // want

func (thing) methodThreeResults() (int, string, error) { return 0, "", nil } // want

func literalThreeResults() {
	f := func() (int, string, error) { return 0, "", nil } // want
	_, _, _ = f()
}

func literalValueAndError() {
	f := func() (int, error) { return 0, nil }
	_, _ = f()
}
