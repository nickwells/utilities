package main

import (
	"testing"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestMakeParamSet(t *testing.T) {
	g := newGosh()
	slp := &snippetListParams{}
	pi := testhelper.PanicSafe(func() {
		_ = makeParamSet(g, slp)
	})
	testhelper.CheckNoPanic(t, "makeParamSet", pi)
}
