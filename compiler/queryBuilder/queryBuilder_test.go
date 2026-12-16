package querybuilder

import (
	"grainql/compiler/analyzer"
	"grainql/compiler/internal/testutil"
	queryplanner "grainql/compiler/queryPlanner"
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
			name: "Valid player grain",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben"},
			},
			expectedCte: cte{
				name: numberedGamesCteName,
				sql:  gameNumberCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'ben'\nGROUP BY games.id)",
			},
		},
		{
			name: "Valid team grain",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.TeamDimension, BaseDimensionValue: "it"},
			},
			expectedCte: cte{
				name: numberedGamesCteName,
				sql:  gameNumberCteBase + " " + teamDimensionGameFrom + "\n" + teamWhere + "'Isaac, Trenton'\nGROUP BY games.id)",
			},
		},
		{
			name: "Player grain with game refinement already present",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			},
			expectedCte: cte{
				name: numberedGamesCteName,
				sql:  gameNumberCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'ben'\nGROUP BY games.id)",
			},
		},
		{
			name: "Errors on invalid base dimension",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: 999},
			},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
		{
			name: "Errors on invalid refinement dimension",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", Refinements: []analyzer.Dimension{999}},
			},
			expectedErr: "query builder: unhandled refinement dimension: 999",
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
	priorCtes   []cte
	predicate   queryplanner.Predicate
	expectedCte cte
	expectedErr string
}

func TestCreateQualifiedGamesCte(t *testing.T) {
	testCases := []createQualifiedGamesCteTestCase{
		{
			name: "Player grain",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton"},
			},
			predicate: gameScopePredicate,
			expectedCte: cte{
				name: qualifiedGamesCteName,
				sql:  qualifiedGamesCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'trenton'\n" + qualifiedGamesCteGroupBy + "\nHAVING SUM(damage) < 900)",
			},
		},
		{
			name: "Team grain and game player scope",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.TeamDimension, BaseDimensionValue: "icb"},
			},
			predicate: gamePlayerScopePredicate,
			expectedCte: cte{
				name: qualifiedGamesCteName,
				sql:  qualifiedGamesCteBase + " " + teamDimensionGameFrom + "\n" + teamWhere + "'Isaac, Cody, Ben'\n" + qualifiedGamesCteGroupBy + "\nHAVING 80 <= SUM(CASE WHEN players.name = 'ben' THEN damage ELSE 0 END))",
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
		{
			name: "Errors on invalid refinement dimension",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", Refinements: []analyzer.Dimension{999}},
			},
			predicate:   gameScopePredicate,
			expectedErr: "query builder: unhandled refinement dimension: 999",
		},
		{
			name: "Errors on invalid predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton"},
			},
			predicate:   queryplanner.Predicate{Type: 999},
			expectedErr: "query builder: unhandled predicate type: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			qb := queryBuilder{
				queryPlan: testCase.queryPlan,
				ctes:      append([]cte(nil), testCase.priorCtes...),
			}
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
				if len(qb.ctes) != len(testCase.priorCtes) {
					t.Errorf("Expected CTEs count %d on error, got %d", len(testCase.priorCtes), len(qb.ctes))
				}
				return
			}

			expectedLen := len(testCase.priorCtes) + 1
			if len(qb.ctes) != expectedLen {
				t.Fatalf("Expected %d CTE(s), got %d", expectedLen, len(qb.ctes))
			}
			gotCte := qb.ctes[len(qb.ctes)-1]
			if gotCte != testCase.expectedCte {
				t.Errorf("Expected CTE %+v, got %+v", testCase.expectedCte, gotCte)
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
			name:           "Empty predicate",
			queryPlan:      queryplanner.QueryPlan{Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary}},
			expectedFilter: filter{isEmpty: true},
			expectedCtes:   0,
		},
		{
			name: "Errors on unhandled predicate grain level",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: queryplanner.Predicate{
					GrainLevel: 999,
					LeftExpr:   &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
				},
			},
			expectedErr: "query builder: unhandled grain level: 999",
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
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: queryplanner.Predicate{
					Type:       queryplanner.PredComparison,
					GrainLevel: analyzer.GrainMixed,
					LeftExpr:   &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
				},
			},
			expectedErr: "query builder: Invalid state reached! Expected predicate with mixed grain to be logical and but got Type: 0 and Logical Operator: 0",
		},
		{
			name: "Errors on invalid base predicate",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: queryplanner.Predicate{
					Type:       999,
					GrainLevel: analyzer.GrainSummary,
					LeftExpr:   &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
				},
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

type buildFromTestCase struct {
	name        string
	queryPlan   queryplanner.QueryPlan
	ctes        []cte
	expected    string
	expectedErr string
}

func TestBuildFrom(t *testing.T) {
	testCases := []buildFromTestCase{
		{
			name: "No CTEs delegates to buildFromString",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension},
			},
			expected: playerDimensionFrom,
		},
		{
			name: "With qualified_games CTE",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension},
			},
			ctes: []cte{
				{name: qualifiedGamesCteName},
			},
			expected: playerDimensionFrom + "INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id ",
		},
		{
			name: "With numbered_games CTE",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.TeamDimension},
			},
			ctes: []cte{
				{name: numberedGamesCteName},
			},
			expected: teamDimensionFrom + "INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id ",
		},
		{
			name: "With multiple CTEs joins all CTEs",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension},
			},
			ctes: []cte{
				{name: numberedGamesCteName},
				{name: qualifiedGamesCteName},
			},
			expected: playerDimensionFrom + "INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id ",
		},
		{
			name: "Errors on invalid grain when no CTEs",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: 999},
			},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			qb := queryBuilder{
				queryPlan: testCase.queryPlan,
				ctes:      testCase.ctes,
			}
			got, err := qb.buildFrom(testCase.queryPlan.Grain)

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

			if got != testCase.expected {
				t.Errorf("Expected %q, got %q", testCase.expected, got)
			}
		})
	}
}

type buildQueryTestCase struct {
	name         string
	queryPlan    queryplanner.QueryPlan
	ctes         []cte
	filter       filter
	selectString string
	fromString   string
	expected     string
	expectedErr  string
}

func TestBuildQuery(t *testing.T) {
	testCases := []buildQueryTestCase{
		{
			name: "Summary grain, player dimension, no CTEs or filter",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
			},
			selectString: "SELECT SUM(kills)",
			fromString:   playerDimensionFrom,
			expected:     "SELECT SUM(kills)\n" + playerDimensionFrom + "\nWHERE players.name = 'ben'\nGROUP BY players.name",
		},
		{
			name: "Summary grain, team dimension, with CTE and HAVING",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.TeamDimension, BaseDimensionValue: "ic", GrainLevel: analyzer.GrainSummary},
			},
			ctes: []cte{
				{name: qualifiedGamesCteName, sql: "qualified_games as (SELECT 1)"},
			},
			filter:       filter{havingString: "HAVING SUM(damage) > 500"},
			selectString: "SELECT SUM(kills)",
			fromString:   teamDimensionFrom + "INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id ",
			expected:     "WITH qualified_games as (SELECT 1)\nSELECT SUM(kills)\n" + teamDimensionFrom + "INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id \nWHERE teams.name = 'Isaac, Cody'\nGROUP BY teams.name\nHAVING SUM(damage) > 500",
		},
		{
			name: "Stat grain, BY player and game, WHERE with OR",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{
					BaseDimension:      analyzer.PlayerDimension,
					BaseDimensionValue: "ben",
					GrainLevel:         analyzer.GrainStat,
					Refinements:        []analyzer.Dimension{analyzer.PlayerDimension, analyzer.GameDimension},
				},
			},
			ctes: []cte{
				{name: numberedGamesCteName, sql: "numbered_games as (SELECT 1)"},
			},
			filter:       filter{whereString: "WHERE kills > 5 OR damage < 100"},
			selectString: "SELECT kills",
			fromString:   playerDimensionGameFrom + "INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id ",
			expected:     "WITH numbered_games as (SELECT 1)\nSELECT players.name as player, numbered_games.game_number, kills\n" + playerDimensionGameFrom + "INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id \nWHERE players.name = 'ben' AND (kills > 5 OR damage < 100)\nORDER BY numbered_games.game_number",
		},
		{
			name: "Game grain, BY game",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{
					BaseDimension:      analyzer.TeamDimension,
					BaseDimensionValue: "ic",
					GrainLevel:         analyzer.GrainGame,
					Refinements:        []analyzer.Dimension{analyzer.GameDimension},
				},
			},
			ctes: []cte{
				{name: numberedGamesCteName, sql: "numbered_games as (SELECT 1)"},
			},
			selectString: "SELECT SUM(kills)",
			fromString:   teamDimensionGameFrom + "INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id ",
			expected:     "WITH numbered_games as (SELECT 1)\nSELECT numbered_games.game_number, SUM(kills)\n" + teamDimensionGameFrom + "INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id \nWHERE teams.name = 'Isaac, Cody'\nGROUP BY teams.name, games.id, numbered_games.game_number\nORDER BY numbered_games.game_number",
		},
		{
			name: "Player grain, BY team",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{
					BaseDimension:      analyzer.PlayerDimension,
					BaseDimensionValue: "ben",
					GrainLevel:         analyzer.GrainSummary,
					Refinements:        []analyzer.Dimension{analyzer.TeamDimension},
				},
			},
			selectString: "SELECT SUM(assists)",
			fromString:   playerDimensionTeamFrom,
			expected:     "SELECT teams.name as team, SUM(assists)\n" + playerDimensionTeamFrom + "\nWHERE players.name = 'ben'\nGROUP BY players.name, teams.name",
		},
		{
			name: "Multiple CTEs",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
			},
			ctes: []cte{
				{name: numberedGamesCteName, sql: "numbered_games as (SELECT 1)"},
				{name: qualifiedGamesCteName, sql: "qualified_games as (SELECT 2)"},
			},
			selectString: "SELECT SUM(kills)",
			fromString:   playerDimensionFrom,
			expected:     "WITH numbered_games as (SELECT 1),\nqualified_games as (SELECT 2)\nSELECT SUM(kills)\n" + playerDimensionFrom + "\nWHERE players.name = 'ben'\nGROUP BY players.name",
		},
		{
			name: "Errors on unsupported base dimension",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: 999, GrainLevel: analyzer.GrainSummary},
			},
			selectString: "SELECT SUM(kills)",
			fromString:   playerDimensionFrom,
			expectedErr:  "query builder: Unsupported base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			qb := queryBuilder{
				queryPlan: testCase.queryPlan,
				ctes:      testCase.ctes,
			}
			got, err := qb.buildQuery(testCase.filter, testCase.selectString, testCase.fromString)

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

			if got != testCase.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", testCase.expected, got)
			}
		})
	}
}

type buildQueryPublicTestCase struct {
	name        string
	queryPlan   queryplanner.QueryPlan
	expected    string
	expectedErr string
}

func TestBuildQueryPublic(t *testing.T) {
	testCases := []buildQueryPublicTestCase{
		{
			name: "No WHERE clause",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Projections: []queryplanner.Projection{
					{Type: queryplanner.ProjAggregate, Aggregate: queryplanner.Sum, Measure: "kills"},
				},
			},
			expected: "SELECT SUM(kills)\n" + playerDimensionFrom + "\nWHERE players.name = 'ben'\nGROUP BY players.name",
		},
		{
			name: "BY game with game-scoped filter creates both CTEs",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{
					BaseDimension:      analyzer.PlayerDimension,
					BaseDimensionValue: "trenton",
					GrainLevel:         analyzer.GrainStat,
					Refinements:        []analyzer.Dimension{analyzer.GameDimension},
				},
				Predicate: gameScopePredicate,
				Projections: []queryplanner.Projection{
					{Type: queryplanner.ProjMeasure, Measure: "kills"},
				},
			},
			expected: "WITH " + gameNumberCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'trenton'\nGROUP BY games.id),\n" +
				qualifiedGamesCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'trenton'\n" + qualifiedGamesCteGroupBy + "\nHAVING SUM(damage) < 900)\n" +
				"SELECT numbered_games.game_number, kills\n" +
				playerDimensionGameFrom + "INNER JOIN numbered_games ON game_player_stats.game_id = numbered_games.game_id INNER JOIN qualified_games ON game_player_stats.game_id = qualified_games.game_id \n" +
				"WHERE players.name = 'trenton'\n" +
				"ORDER BY numbered_games.game_number",
		},
		{
			name: "Errors in createGameNumberCte",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: 999, Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
		{
			name: "Errors in buildFilter",
			queryPlan: queryplanner.QueryPlan{
				Grain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Predicate: queryplanner.Predicate{Type: 999, GrainLevel: analyzer.GrainSummary, LeftExpr: &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"}},
			},
			expectedErr: "query builder: unhandled predicate type: 999",
		},
		{
			name: "Errors in buildSelectString",
			queryPlan: queryplanner.QueryPlan{
				Grain:       analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", GrainLevel: analyzer.GrainSummary},
				Projections: []queryplanner.Projection{},
			},
			expectedErr: "query builder: no projections provided",
		},
		{
			name: "Errors in buildFrom",
			queryPlan: queryplanner.QueryPlan{
				Grain: analyzer.Grain{BaseDimension: 999, GrainLevel: analyzer.GrainSummary},
				Projections: []queryplanner.Projection{
					{Type: queryplanner.ProjAggregate, Aggregate: queryplanner.Sum, Measure: "kills"},
				},
			},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := BuildQuery(testCase.queryPlan)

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

			if got != testCase.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", testCase.expected, got)
			}
		})
	}
}
