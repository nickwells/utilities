package main

import (
	"testing"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestMakeParamSet(t *testing.T) {
	prog := newProg()
	panicked, panicVal, stack := testhelper.PanicSafe(func() {
		_ = makeParamSet(prog)
	})
	testhelper.PanicCheckError(t, "makeParamSet",
		panicked, false,
		panicVal, []string{},
		stack)
}
