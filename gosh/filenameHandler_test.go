package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/nickwells/filecheck.mod/filecheck"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestPopulateFilesToRead(t *testing.T) {
	remainderOneFile := []string{testDataFile1}

	runInReadLoop := func(g *gosh) { g.runInReadLoop = true }
	inPlaceEdit := func(g *gosh) { g.inPlaceEdit = true }
	filesToRead := func(g *gosh) { g.filesToRead = true }
	setArgs := func(args ...string) func(*gosh) {
		return func(g *gosh) { g.args = args }
	}

	testCases := []struct {
		testhelper.ID
		files   []string
		g       *gosh
		expGosh *gosh
	}{
		{
			ID:      testhelper.MkID("no remainder, run-in-readloop"),
			files:   []string{},
			g:       mkTestGosh(runInReadLoop),
			expGosh: mkTestGosh(runInReadLoop),
		},

		{
			ID:    testhelper.MkID("one file, run-in-readloop"),
			files: remainderOneFile,
			g:     mkTestGosh(runInReadLoop, inPlaceEdit),
			expGosh: mkTestGosh(runInReadLoop, inPlaceEdit, filesToRead,
				func(g *gosh) { g.args = remainderOneFile },
			),
		},

		{
			ID:    testhelper.MkID("two files, duplicates, run-in-readloop"),
			files: []string{testDataFile1, testDataFile1},
			g:     mkTestGosh(runInReadLoop),
			expGosh: mkTestGosh(runInReadLoop,
				filesToRead,
				setArgs(testDataFile1),
				func(g *gosh) {
					g.addError("duplicate filename",
						errors.New("filename \""+testDataFile1+"\""+
							" has been given more than once,"+
							" first at 0 and again at 1"))
				}),
		},

		{
			ID:    testhelper.MkID("one file with .orig, in-place-edit"),
			files: []string{testHasOrigFile},
			g:     mkTestGosh(runInReadLoop, inPlaceEdit),
			expGosh: mkTestGosh(runInReadLoop, inPlaceEdit,
				func(g *gosh) {
					g.addError("original file check",
						fmt.Errorf("path: %q: %w",
							testHasOrigFile+".orig",
							filecheck.ErrShouldNotExistButDoes))
				}),
		},
	}

	for _, tc := range testCases {
		tc.g.populateFilesToRead(tc.files)

		testhelper.DiffAnyVal(t, tc.IDStr(), "gosh", *tc.g, *tc.expGosh)
	}
}
