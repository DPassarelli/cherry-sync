//go:build ruleguard

// Package stylerules holds the ruleguard rules that enforce STYLE.md's mechanical
// rules through the project's style check. The build tag keeps it out of every
// build; only ruleguard loads it.
package stylerules

import "github.com/quasilyte/go-ruleguard/dsl"

// ifInit flags an if statement with an init clause, except the comma-ok forms STYLE
// allows: a map index, a type assertion, or a channel receive. ruleguard can't
// inspect the expression inside an init clause, so the exception matches its text.
// That is safe because a two-value assignment only compiles for these forms and
// calls: only a map index ends in "]", only a receive starts with "<-", and a type
// assertion ends in ".(T)" where a call ends in "(args)".
func ifInit(m dsl.Matcher) {
	m.Match(`if $init; $cond { $*_ }`, `if $init; $cond { $*_ } else { $*_ }`).
		Where(!m["init"].Text.Matches(`^\w+, \w+ := (<-.+|.+\]|.+\.\([^()]*\))$`)).
		Report(`lift the init statement above the if (STYLE.md: assignments inside if conditions)`)
}

// cleanupFuncResult flags a function or method that returns a bare func() or
// func() error, alone or among other results, named or not. The signature's type is matched rather than
// its syntax, because ruleguard cannot parse a pattern with named results. A lone
// result is also checked through its underlying type, to catch a named func type.
func cleanupFuncResult(m dsl.Matcher) {
	m.Match(`func $f($*_) $*_ { $*_ }`, `func ($*_) $f($*_) $*_ { $*_ }`).
		Where(m["f"].Type.Is(`func($*_) ($*_, func(), $*_)`) || m["f"].Type.Is(`func($*_) ($*_, func() error, $*_)`)).
		Report(`own the resource instead of returning a cleanup func (STYLE.md: returning many values)`)

	m.Match(`func $_($*_) $r { $*_ }`, `func ($*_) $_($*_) $r { $*_ }`).
		Where(m["r"].Type.Underlying().Is(`func()`) || m["r"].Type.Underlying().Is(`func() error`)).
		Report(`own the resource instead of returning a cleanup func (STYLE.md: returning many values)`)
}

// manyResultsLiteral flags a function literal returning three or more values.
// go-critic's tooManyResultsChecker covers declared functions and methods but not
// literals, and STYLE's cap applies to every function.
func manyResultsLiteral(m dsl.Matcher) {
	m.Match(`func($*_) $*_ { $*_ }`).
		Where(m["$$"].Type.Is(`func($*_) ($_, $_, $_, $*_)`)).
		Report(`bundle three or more results into a named struct (STYLE.md: returning many values)`)
}
