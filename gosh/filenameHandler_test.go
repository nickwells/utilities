package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/nickwells/filecheck.mod/filecheck"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestPopulateFilesToRead(t *testing.T) {
	apdm, cleanup := makeAddParamsDirMap().MakeDir(t)

	if cleanup != nil {
		defer cleanup()
	}

	if apdm == nil {
		t.Fatal("couldn't create the test files/directories")

		return
	}

	remainderOneFile := []string{apdm[testDataFile1].Filename}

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
			ID: testhelper.MkID("two files, duplicates, run-in-readloop"),
			files: []string{
				apdm[testDataFile1].Filename,
				apdm[testDataFile1].Filename,
			},
			g: mkTestGosh(runInReadLoop),
			expGosh: mkTestGosh(runInReadLoop,
				filesToRead,
				setArgs(apdm[testDataFile1].Filename),
				func(g *gosh) {
					g.addError("duplicate filename",
						errors.New(
							"filename \""+apdm[testDataFile1].Filename+"\""+
								" has been given more than once,"+
								" first at 0 and again at 1"))
				}),
		},

		{
			ID:    testhelper.MkID("one file with .orig, in-place-edit"),
			files: []string{apdm[testHasOrigFile].Filename},
			g:     mkTestGosh(runInReadLoop, inPlaceEdit),
			expGosh: mkTestGosh(runInReadLoop, inPlaceEdit,
				func(g *gosh) {
					g.addError("original file check",
						fmt.Errorf("path: %q: %w",
							apdm[testHasOrigFileOrig].Filename,
							filecheck.ErrShouldNotExistButDoes))
				}),
		},
	}

	for _, tc := range testCases {
		tc.g.populateFilesToRead(tc.files)

		testhelper.DiffAnyVal(t, tc.IDStr(), "gosh", *tc.g, *tc.expGosh)
	}
}
