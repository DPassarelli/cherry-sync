// Package ifinit holds one case per condition that decides whether an if
// statement's init clause breaks the STYLE rule against assignments inside an if
// condition. A line the style check must flag ends in a "want" comment.
package ifinit

func value() (int, error) { return 0, nil }

func found() (int, bool) { return 0, true }

func use(int) {}

func callResult() {
	if v, err := value(); err != nil { // want
		use(v)
	}
}

func ordinaryCommaOkCall() {
	if v, ok := found(); ok { // want
		use(v)
	}
}

func singleAssignment(m map[string]int) {
	if n := len(m); n > 0 { // want
		use(n)
	}
}

func plainAssignment() {
	var err error
	if _, err = value(); err != nil { // want
		use(0)
	}
}

func withElse(m map[string]int) {
	if n := len(m); n > 0 { // want
		use(n)
	} else {
		use(0)
	}
}

func elseIfInit(flag bool) {
	if flag {
		use(1)
	} else if v, err := value(); err != nil { // want
		use(v)
	}
}

func mapLookup(m map[string]int) {
	if _, ok := m["k"]; !ok {
		use(0)
	}
}

func mapLookupOtherName(m map[string]int) {
	if v, present := m["k"]; present {
		use(v)
	}
}

func typeAssertion(x any) {
	if n, ok := x.(int); ok {
		use(n)
	}
}

func channelReceive(ch chan int) {
	if v, ok := <-ch; ok {
		use(v)
	}
}

func liftedInit() {
	v, err := value()
	if err != nil {
		use(v)
	}
}

func forLoop() {
	for i := 0; i < 3; i++ {
		use(i)
	}
}

func typeSwitch(x any) {
	switch v := x.(type) {
	case int:
		use(v)
	}
}

func singleValueReceive(ch chan int) {
	if v := <-ch; v > 0 { // want
		use(v)
	}
}

func singleValueTypeAssertion(x any) {
	if n := x.(int); n > 0 { // want
		use(n)
	}
}

func callStatementInit(flag bool) {
	if use(0); flag { // want
		use(1)
	}
}
