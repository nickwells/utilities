package main

import (
	"testing"
	"time"

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestSleepCalc(t *testing.T) {
	now := time.Date(2020, time.June, 19, 1, 2, 3, 123000000, time.UTC)
	testCases := []struct {
		testhelper.ID
		durationSeconds int64
		offset          int64
		expVal          time.Duration
	}{
		{
			ID:              testhelper.MkID("10 secs, no offset"),
			durationSeconds: 10,
			offset:          0,
			expVal:          time.Duration(6877000000),
		},
		{
			ID:              testhelper.MkID("10 secs, offset: 2"),
			durationSeconds: 10,
			offset:          2,
			expVal:          time.Duration(8877000000),
		},
		{
			ID:              testhelper.MkID("10 secs, offset: -2"),
			durationSeconds: 10,
			offset:          -2,
			expVal:          time.Duration(4877000000),
		},
		{
			ID: testhelper.MkID(
				"10 secs, offset: 22 (bigger than duration)"),
			durationSeconds: 10,
			offset:          22,
			expVal:          time.Duration(8877000000),
		},
		{
			ID: testhelper.MkID(
				"10 secs, offset: -22 (smaller than duration)"),
			durationSeconds: 10,
			offset:          -22,
			expVal:          time.Duration(4877000000),
		},
	}

	for _, tc := range testCases {
		val := sleepCalc(tc.durationSeconds, tc.offset, now)
		testhelper.DiffDuration(t, tc.IDStr(), "sleep nsecs", val, tc.expVal)
	}
}
