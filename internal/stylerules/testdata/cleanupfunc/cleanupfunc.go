// Package cleanupfunc holds one case per condition that decides whether a
// function's results break the STYLE rule against returning a cleanup func. A
// line the style check must flag ends in a "want" comment.
package cleanupfunc

import "io"

type resource struct{}

type cleanup func()

type closeFunc func() error

func (resource) Close() error { return nil }

func loneResult() func() { // want
	return func() {}
}

func lastResult() (int, func()) { // want
	return 0, func() {}
}

func firstResult() (func(), error) { // want
	return func() {}, nil
}

func middleResult() (int, func(), error) { // want
	return 0, func() {}, nil
}

func namedResult() (n int, done func()) { // want
	return 0, func() {}
}

func (resource) methodResult() func() { // want
	return func() {}
}

func namedFuncType() cleanup { // want
	return func() {}
}

func funcParameter(done func()) {
	done()
}

func errorReturningFunc() func() error { // want
	return func() error { return nil }
}

func funcWithParameter() func(int) {
	return func(int) {}
}

func closerResult() (io.Closer, error) {
	return resource{}, nil
}

func (resource) methodAmongResults() (int, func()) { // want
	return 0, func() {}
}

func (resource) methodNamedFuncType() cleanup { // want
	return func() {}
}

func errorReturningFuncAmongResults() (func() error, error) { // want
	return func() error { return nil }, nil
}

func namedErrorFuncType() closeFunc { // want
	return func() error { return nil }
}
