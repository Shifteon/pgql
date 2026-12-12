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
	bothSidesCteGamePred := queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.GreaterThan,
		GrainLevel:         analyzer.GrainGame,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprScope, Scope: queryplanner.Scope{EntityType: queryplanner.GameEntity, EntityValue: "g", Measure: "kills"}},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
	}
	bothSidesCteGamePred2 := queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.GreaterThan,
		GrainLevel:         analyzer.GrainGame,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprScope, Scope: queryplanner.Scope{EntityType: queryplanner.GameEntity, EntityValue: "g", Measure: "damage"}},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "500"},
	}
	bothSidesBasePred := queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.GreaterThan,
		GrainLevel:         analyzer.GrainSummary,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "10"},
	}
	bothSidesCteInput := queryplanner.Predicate{
		Type:            queryplanner.PredLogical,
		LogicalOperator: queryplanner.LogicalAnd,
		GrainLevel:      analyzer.GrainMixed,
		LeftPred: &queryplanner.Predicate{
			Type:            queryplanner.PredLogical,
			LogicalOperator: queryplanner.LogicalAnd,
			GrainLevel:      analyzer.GrainMixed,
			LeftPred:        &bothSidesCteGamePred,
			RightPred:       &bothSidesBasePred,
		},
		RightPred: &bothSidesCteGamePred2,
	}
	bothSidesCteExpected := &queryplanner.Predicate{
		Type:            queryplanner.PredLogical,
		LogicalOperator: queryplanner.LogicalAnd,
		GrainLevel:      analyzer.GrainGame,
		LeftPred:        &bothSidesCteGamePred,
		RightPred:       &bothSidesCteGamePred2,
	}

	gameGrainPred := queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: analyzer.GrainGame}
	summaryGrainPred := queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: analyzer.GrainSummary}
	statGrainPred := queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: analyzer.GrainStat}
	agnosticGrainPred := queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: analyzer.GrainAgnostic}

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
			name:         "Both sides produce CTE predicates",
			pred:         bothSidesCteInput,
			expectedCte:  bothSidesCteExpected,
			expectedBase: &bothSidesBasePred,
		},
		{
			name:         "Game grain only",
			pred:         gameGrainPred,
			expectedCte:  &gameGrainPred,
			expectedBase: nil,
		},
		{
			name:         "Summary grain only",
			pred:         summaryGrainPred,
			expectedCte:  nil,
			expectedBase: &summaryGrainPred,
		},
		{
			name:         "Stat grain only",
			pred:         statGrainPred,
			expectedCte:  nil,
			expectedBase: &statGrainPred,
		},
		{
			name:         "Agnostic grain only",
			pred:         agnosticGrainPred,
			expectedCte:  nil,
			expectedBase: &agnosticGrainPred,
		},
		{
			name:        "Errors when mixed grain predicate is not a logical predicate",
			pred:        queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: analyzer.GrainMixed},
			expectedErr: "query builder: Invalid state reached! Expected predicate with mixed grain to be logical and but got Type: 0 and Logical Operator: 0",
		},
		{
			name:        "Errors on unhandled grain level",
			pred:        queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: 999},
			expectedErr: "query builder: unhandled grain level: 999",
		},
		{
			name: "Errors on invalid left predicate in mixed",
			pred: queryplanner.Predicate{
				Type:            queryplanner.PredLogical,
				LogicalOperator: queryplanner.LogicalAnd,
				GrainLevel:      analyzer.GrainMixed,
				LeftPred:        &queryplanner.Predicate{GrainLevel: 999},
				RightPred:       &summaryGrainPred,
			},
			expectedErr: "query builder: unhandled grain level: 999",
		},
		{
			name: "Errors on invalid right predicate in mixed",
			pred: queryplanner.Predicate{
				Type:            queryplanner.PredLogical,
				LogicalOperator: queryplanner.LogicalAnd,
				GrainLevel:      analyzer.GrainMixed,
				LeftPred:        &summaryGrainPred,
				RightPred:       &queryplanner.Predicate{GrainLevel: 999},
			},
			expectedErr: "query builder: unhandled grain level: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			cte, base, err := splitPredicate(testCase.pred)
			testutil.AssertEquality(t, testCase.expectedCte, cte)
			testutil.AssertEquality(t, testCase.expectedBase, base)
			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Test failed! %v: Expected no error, Got: %v", testCase.name, err)
			}
			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Test failed! %v: Expected: %v, Got: nil", testCase.name, testCase.expectedErr)
				} else if err.Error() != testCase.expectedErr {
					t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expectedErr, err)
				}
			}
		})
	}
}

type createGameNumberCteTestCase struct {
	name        string
	queryPlan   queryplanner.QueryPlan
	expectedCte cte
	expectedErr string
}

func TestCreateGameNumberCte(t *testing.T) {
	testCases := []createGameNumberCteTestCase{
		{
			name: "Valid player grain and measures",
			queryPlan: queryplanner.QueryPlan{
				Grain:            analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben"},
				IncludedMeasures: []string{"kills", "damage"},
			},
			expectedCte: cte{
				name: numberedGamesCteName,
				sql:  gameNumberCteBase + ", kills, damage " + playerDimensionGameFrom + "\n" + playerWhere + "'ben')",
			},
		},
		{
			name: "Errors on invalid base dimension",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: 999},
			},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			qb := queryBuilder{queryPlan: testCase.queryPlan}
			err := qb.createGameNumberCte()

			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected no error, but got: %v", err)
			}

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if err.Error() != testCase.expectedErr {
					t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
				if len(qb.ctes) != 0 {
					t.Errorf("Expected no CTEs to be added on error, got %d", len(qb.ctes))
				}
				return
			}

			if len(qb.ctes) != 1 {
				t.Fatalf("Expected 1 CTE, got %d", len(qb.ctes))
			}
			if qb.ctes[0] != testCase.expectedCte {
				t.Errorf("Expected CTE %+v, got %+v", testCase.expectedCte, qb.ctes[0])
			}
		})
	}
}

type createQualifiedGamesCteTestCase struct {
	name        string
	queryPlan   queryplanner.QueryPlan
	predicate   queryplanner.Predicate
	expectedCte cte
	expectedErr string
}

func TestCreateQualifiedGamesCte(t *testing.T) {
	testCases := []createQualifiedGamesCteTestCase{
		{
			name: "Valid predicate, grain, and measures",
			queryPlan: queryplanner.QueryPlan{
				Grain:            analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton"},
				IncludedMeasures: []string{"kills"},
			},
			predicate: gameScopePredicate,
			expectedCte: cte{
				name: qualifiedGamesCteName,
				sql:  qualifiedGamesCteBase + ", kills " + playerDimensionGameFrom + "\n" + playerWhere + "'trenton'\n" + qualifiedGamesCteGroupBy + "\nHAVING SUM(damage) < 900)",
			},
		},
		{
			name: "Errors on invalid base dimension",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: 999},
			},
			predicate:   gameScopePredicate,
			expectedErr: "query builder: unhandled base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			qb := queryBuilder{queryPlan: testCase.queryPlan}
			err := qb.createQualifiedGamesCte(testCase.predicate)

			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected no error, but got: %v", err)
			}

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if err.Error() != testCase.expectedErr {
					t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
				if len(qb.ctes) != 0 {
					t.Errorf("Expected no CTEs to be added on error, got %d", len(qb.ctes))
				}
				return
			}

			if len(qb.ctes) != 1 {
				t.Fatalf("Expected 1 CTE, got %d", len(qb.ctes))
			}
			if qb.ctes[0] != testCase.expectedCte {
				t.Errorf("Expected CTE %+v, got %+v", testCase.expectedCte, qb.ctes[0])
			}
		})
	}
}

type filterBuildTestCase struct {
	name           string
	queryPlan      queryplanner.QueryPlan
	expectedFilter filter
	expectedCtes   int
	expectedErr    string
}

func TestBuildFilter(t *testing.T) {
	summaryPred := queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.GreaterThan,
		GrainLevel:         analyzer.GrainSummary,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprAggregate, Aggregate: queryplanner.Sum, Measure: "kills"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
	}
	statPred := queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.GreaterThan,
		GrainLevel:         analyzer.GrainStat,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
	}
	agnosticPred := queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.Equal,
		GrainLevel:         analyzer.GrainAgnostic,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
	}
	mixedStatPred := queryplanner.Predicate{
		Type:            queryplanner.PredLogical,
		LogicalOperator: queryplanner.LogicalAnd,
		GrainLevel:      analyzer.GrainMixed,
		LeftPred:        &gameScopePredicate,
		RightPred:       &statPred,
	}

	testCases := []filterBuildTestCase{
		{
			name: "Game grain with game predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", GrainLevel: analyzer.GrainGame},
				Predicate: gameScopePredicate,
			},
			expectedFilter: filter{havingString: "HAVING SUM(damage) < 900"},
			expectedCtes:   0,
		},
		{
			name: "Summary grain with summary predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: summaryPred,
			},
			expectedFilter: filter{havingString: "HAVING SUM(kills) > 5"},
			expectedCtes:   0,
		},
		{
			name: "Stat grain with stat predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainStat},
				Predicate: statPred,
			},
			expectedFilter: filter{whereString: "WHERE kills > 5"},
			expectedCtes:   0,
		},
		{
			name: "Summary grain with agnostic predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: agnosticPred,
			},
			expectedFilter: filter{havingString: "HAVING 1 = 1"},
			expectedCtes:   0,
		},
		{
			name: "Stat grain with agnostic predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainStat},
				Predicate: agnosticPred,
			},
			expectedFilter: filter{whereString: "WHERE 1 = 1"},
			expectedCtes:   0,
		},
		{
			name: "Summary grain with game predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", GrainLevel: analyzer.GrainSummary},
				Predicate: gameScopePredicate,
			},
			expectedFilter: filter{},
			expectedCtes:   1,
		},
		{
			name: "Stat grain with game predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", GrainLevel: analyzer.GrainStat},
				Predicate: gameScopePredicate,
			},
			expectedFilter: filter{},
			expectedCtes:   1,
		},
		{
			name: "Summary grain with mixed predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", GrainLevel: analyzer.GrainSummary},
				Predicate: twoMixedInput,
			},
			expectedFilter: filter{havingString: "HAVING damage <= 200 AND 4 = rescues"},
			expectedCtes:   1,
		},
		{
			name: "Stat grain with mixed predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", GrainLevel: analyzer.GrainStat},
				Predicate: mixedStatPred,
			},
			expectedFilter: filter{whereString: "WHERE kills > 5"},
			expectedCtes:   1,
		},
		{
			name: "Errors on unhandled predicate grain level",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: queryplanner.Predicate{},
			},
			expectedErr: "query builder: unhandled grain level: 0",
		},
		{
			name: "Errors on unhandled statement grain level",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: 999},
				Predicate: summaryPred,
			},
			expectedErr: "query builder: unhandled grain level: 999",
		},
		{
			name: "Errors on invalid mixed predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: queryplanner.Predicate{Type: queryplanner.PredComparison, GrainLevel: analyzer.GrainMixed},
			},
			expectedErr: "query builder: Invalid state reached! Expected predicate with mixed grain to be logical and but got Type: 0 and Logical Operator: 0",
		},
		{
			name: "Errors on invalid base predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: queryplanner.Predicate{Type: 999, GrainLevel: analyzer.GrainSummary},
			},
			expectedErr: "query builder: unhandled predicate type: 999",
		},
		{
			name: "Errors on invalid base dimension when creating CTE",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: 999, GrainLevel: analyzer.GrainSummary},
				Predicate: gameScopePredicate,
			},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			qb := queryBuilder{
				queryPlan:     testCase.queryPlan,
				isAtGameGrain: testCase.queryPlan.Grain.GrainLevel == analyzer.GrainGame,
			}
			f, err := qb.buildFilter()

			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected no error, but got: %v", err)
			}

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if err.Error() != testCase.expectedErr {
					t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
				return
			}

			if f != testCase.expectedFilter {
				t.Errorf("Expected filter %+v, got %+v", testCase.expectedFilter, f)
			}
			if len(qb.ctes) != testCase.expectedCtes {
				t.Errorf("Expected %d CTE(s), got %d", testCase.expectedCtes, len(qb.ctes))
			}
		})
	}
}
