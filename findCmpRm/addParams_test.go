package main

import (
	"errors"
	"os"
	"testing"

	"github.com/nickwells/errutil.mod/errutil"
	"github.com/nickwells/param.mod/v7/param"
	"github.com/nickwells/param.mod/v7/paramset"
	"github.com/nickwells/param.mod/v7/paramtest"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

// mkInitTestVals returns an initial ActVal, ExpVal and a PSet with the
// parameters added.
func mkInitTestVals() (*prog, *prog, *param.PSet) {
	actVal := newProg()
	ps := paramset.NewNoHelpNoExitNoErrRpt(
		addParams(actVal),
	)
	expVal := newProg()

	return actVal, expVal, ps
}

// TestParseParams will use the paramtest.Parser to make sure the
// behaviour of the parameter setting is as expected.
func TestParseParamsCmdProg(t *testing.T) {
	const badParam = "nonesuch"

	testCases := []paramtest.Parser{}

	{
		actVal, expVal, ps := mkInitTestVals()

		testCases = append(testCases, paramtest.Parser{
			ID:     testhelper.MkID("good: no params, no change"),
			Val:    actVal,
			Ps:     ps,
			ExpVal: expVal,
		})
	}

	{
		actVal, expVal, ps := mkInitTestVals()
		parseErrs := errutil.ErrMap{}
		parseErrs.AddError(
			paramNameCmpAction,
			errors.New(`value is not allowed: "`+badParam+`"`+"\n"+
				"At: [command line]:"+
				` Supplied Parameter:2: "-`+paramNameCmpAction+
				`" "`+badParam+`"`))

		testCases = append(testCases,
			paramtest.Parser{
				ID:             testhelper.MkID("bad: cmp-action"),
				ExpParseErrors: parseErrs,
				Ps:             ps,
				Val:            actVal,
				ExpVal:         expVal,
				Args:           []string{"-" + paramNameCmpAction, badParam},
			})
	}

	{
		actVal, expVal, ps := mkInitTestVals()
		expVal.cmpAction = caKeepAll

		testCases = append(testCases,
			paramtest.Parser{
				ID:     testhelper.MkID("good: cmp-action"),
				Ps:     ps,
				Val:    actVal,
				ExpVal: expVal,
				Args:   []string{"-" + paramNameCmpAction, string(caKeepAll)},
			})
	}

	{
		actVal, expVal, ps := mkInitTestVals()

		parseErrs := errutil.ErrMap{}
		parseErrs.AddError(
			paramNameDupAction,
			errors.New(`value is not allowed: "`+badParam+`"`+"\n"+
				"At: [command line]:"+
				` Supplied Parameter:2: "-`+paramNameDupAction+
				`" "`+badParam+`"`))

		testCases = append(testCases,
			paramtest.Parser{
				ID:             testhelper.MkID("bad: dup-action"),
				ExpParseErrors: parseErrs,
				Ps:             ps,
				Val:            actVal,
				ExpVal:         expVal,
				Args:           []string{"-" + paramNameDupAction, badParam},
			})
	}

	{
		actVal, expVal, ps := mkInitTestVals()
		expVal.dupAction = daKeep

		testCases = append(testCases,
			paramtest.Parser{
				ID:     testhelper.MkID("good: dup-action"),
				Ps:     ps,
				Val:    actVal,
				ExpVal: expVal,
				Args:   []string{"-" + paramNameDupAction, string(daKeep)},
			})
	}

	{
		const tmpDirTest = "_tmpdir.test"

		actVal, expVal, ps := mkInitTestVals()
		expVal.searchDir = tmpDirTest

		testCases = append(testCases,
			paramtest.Parser{
				ID:     testhelper.MkID("good: dir"),
				Ps:     ps,
				Val:    actVal,
				ExpVal: expVal,
				Pre:    func() error { return os.Mkdir(tmpDirTest, 0o700) },
				Post:   func() error { return os.Remove(tmpDirTest) },
				Args:   []string{"-" + paramNameDir, tmpDirTest},
			})
	}

	{
		actVal, expVal, ps := mkInitTestVals()

		parseErrs := errutil.ErrMap{}
		parseErrs.AddError(
			paramNameDir,
			errors.New(`path: "`+badParam+`": should exist but does not;`+
				` "." exists but "`+badParam+`" does not`+
				"\n"+
				"At: [command line]:"+
				` Supplied Parameter:2: "-`+paramNameDir+`" "`+badParam+`"`))

		testCases = append(testCases,
			paramtest.Parser{
				ID:             testhelper.MkID("bad: dir"),
				ExpParseErrors: parseErrs,
				Ps:             ps,
				Val:            actVal,
				ExpVal:         expVal,
				Args:           []string{"-" + paramNameDir, badParam},
			})
	}

	{
		actVal, expVal, ps := mkInitTestVals()
		expVal.searchSubDirs = false

		testCases = append(testCases,
			paramtest.Parser{
				ID:     testhelper.MkID("good: dont-recurse"),
				Ps:     ps,
				Val:    actVal,
				ExpVal: expVal,
				Args:   []string{"-" + paramNameNoRecurse},
			})
	}

	{
		actVal, expVal, ps := mkInitTestVals()
		expVal.fileExtension = ".pre"

		testCases = append(testCases,
			paramtest.Parser{
				ID:             testhelper.MkID("good: extension"),
				ExpParseErrors: nil,
				Ps:             ps,
				Val:            actVal,
				ExpVal:         expVal,
				Args:           []string{"-" + paramNameExtension, ".pre"},
			})
	}

	{
		actVal, expVal, ps := mkInitTestVals()

		parseErrs := errutil.ErrMap{}
		parseErrs.AddError(
			paramNameExtension,
			errors.New("the length of the string (0) is incorrect:"+
				" the value (0) must be greater than 0\n"+
				"At: [command line]:"+
				` Supplied Parameter:2: "-`+paramNameExtension+`" ""`))

		testCases = append(testCases,
			paramtest.Parser{
				ID:             testhelper.MkID("bad: extension"),
				ExpParseErrors: parseErrs,
				Ps:             ps,
				Val:            actVal,
				ExpVal:         expVal,
				Args:           []string{"-" + paramNameExtension, ""},
			})
	}

	for _, tc := range testCases {
		_ = tc.Test(t)
		testhelper.DiffAnyVal(t, tc.IDStr(), "prog", tc.Val, tc.ExpVal)
	}
}
