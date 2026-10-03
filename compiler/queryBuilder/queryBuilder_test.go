package querybuilder

import (
	"pubql/compiler/analyzer"
	"pubql/compiler/internal/testutil"
	queryplanner "pubql/compiler/queryPlanner"
	"testing"
)

type splitPredicateTestCase struct {
	name         string
	pred         queryplanner.Predicate
	expectedCte  *queryplanner.Predicate
	expectedBase *queryplanner.Predicate
	expectedErr  string
}

func TestSplitPredicate(t *testing.T) {
	testCases := []splitPredicateTestCase{
		{
			name:         "One mixed",
			pred:         oneMixedInput,
			expectedCte:  oneMixedExpectedCte,
			expectedBase: oneMixedExpectedBase,
		},
		{
			name:         "Two mixed",
			pred:         twoMixedInput,
			expectedCte:  twoMixedExpectedCte,
			expectedBase: twoMixedExpectedBase,
		},
		{
			name:         "Mixed with OR in parens",
			pred:         mixedWithOrInParens,
			expectedCte:  mixedWithOrInParensCte,
			expectedBase: mixedWithOrInParensBase,
		},
		{
			name:         "With game player scope",
			pred:         logicalAndGamePlayerScopePred,
			expectedCte:  &gamePlayerScopePredicate,
			expectedBase: &predicateNotEqual,
		},
		{
			name:        "Errors when mixed grain predicate is not a logical predicate",
			pred:        queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: analyzer.GrainMixed},
			expectedErr: "query builder: Invalid state reached! Expected predicate with mixed grain to be logical and but got Type: 0 and Logical Operator: 0",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			cte, base, err := splitPredicate(testCase.pred)
			if testCase.expectedCte != nil {
				testutil.AssertEquality(t, testCase.expectedCte, cte)
			}
			if testCase.expectedBase != nil {
				testutil.AssertEquality(t, testCase.expectedBase, base)
			}
			if err != nil && err.Error() != testCase.expectedErr {
				t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expectedErr, err)
			}
		})
	}
}
