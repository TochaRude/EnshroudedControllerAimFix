package aimfix_test

import (
	"testing"

	"github.com/TochaRude/EnshroudedControllerAimFix/mod/aimfix"
	"github.com/TochaRude/EnshroudedControllerAimFix/testing/sigtest"
)

func TestSignatures(t *testing.T) {
	sigtest.RunCases(t, []sigtest.Case{
		{
			Name:    "SUCCESS_IsGameplayActionActive",
			Pattern: aimfix.IsGameplayActionActivePattern,
			Err:     nil,
		},
	})
}
