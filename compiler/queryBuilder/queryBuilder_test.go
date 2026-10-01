package querybuilder

import (
	"pubql/compiler/analyzer"
	"pubql/compiler/internal"
	"pubql/compiler/internal/testutil"
	queryplanner "pubql/compiler/queryPlanner"
	"testing"
)

type buildExpressionStringTestCase struct {
	name        string
	expr        queryplanner.Expression
	expected    string
	expectedErr string
}

func TestBuildExpressionString(t *testing.T) {
	testCases := []buildExpressionStringTestCase{
		{
			name: "Binary expression",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: internal.Add,
				Left:     &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
				Right:    &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "8"},
			},
			expected: "kills + 8",
		},
		{
			name:     "Literal value",
			expr:     queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
			expected: "5",
		},
		{
			name:     "Measure",
			expr:     queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
			expected: "damage",
		},
		{
			name:     "Aggregate",
			expr:     queryplanner.Expression{Type: queryplanner.ExprAggregate, Aggregate: queryplanner.Average, Measure: "kills"},
			expected: "AVG(kills)",
		},
		{
			name:     "Within parens",
			expr:     queryplanner.Expression{Type: queryplanner.ExprLiteral, IsWithinParens: true, LiteralValue: "4"},
			expected: "(4)",
		},
		{
			name: "One side with parens",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: internal.Divide,
				Left: &queryplanner.Expression{
					Type:           queryplanner.ExprBinaryOp,
					Operator:       internal.Add,
					IsWithinParens: true,
					Left:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
					Right:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "4"},
				},
				Right: &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
			},
			expected: "(kills + 4) / damage",
		},
		{
			name: "With scope",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: internal.Add,
				Left: &queryplanner.Expression{
					Type: queryplanner.ExprScope,
					Scope: queryplanner.Scope{
						EntityType:  queryplanner.PlayerEntity,
						EntityValue: "ben",
						Measure:     "kills",
					},
				},
				Right: &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "4"},
			},
			expected: "SUM(CASE WHEN players.name = 'ben' THEN kills ELSE 0 END) + 4",
		},
		{
			name: "Errors on unhandled aggregate",
			expr: queryplanner.Expression{
				Type:      queryplanner.ExprAggregate,
				Aggregate: 9999,
				Measure:   "kills",
			},
			expectedErr: "query builder: unhandled aggregate: 9999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			exprString, err := buildExpressionString(testCase.expr)
			if testCase.expected != "" && exprString != testCase.expected {
				t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expected, exprString)
			}
			if testCase.expectedErr != "" && err.Error() != testCase.expectedErr {
				t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expectedErr, err)
			}
		})
	}
}

type buildPredicateStringTestCase struct {
	name        string
	pred        queryplanner.Predicate
	expected    string
	expectedErr string
}

func TestBuildPredicateString(t *testing.T) {
	testCases := []buildPredicateStringTestCase{
		{
			name:     "Comparison predicate: lesser",
			pred:     predicateLesser,
			expected: "rescues < 8",
		},
		{
			name:     "Comparison predicate: greater equal",
			pred:     predicateGreaterEqual,
			expected: "9 >= kills",
		},
		{
			name:     "Comparison predicate: not equal",
			pred:     predicateNotEqual,
			expected: "damage <> 800",
		},
		{
			name:     "Logical and",
			pred:     logicalAndPredicate,
			expected: "rescues < 8 AND 9 >= kills",
		},
		{
			name:     "Logical or",
			pred:     logicalOrPredicate,
			expected: "damage <> 800 OR 9 >= kills",
		},
		{
			name:     "Parens",
			pred:     parensPredicate,
			expected: "(damage <> 800 OR 9 >= kills) AND rescues < 8",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			predString, err := buildPredicateString(testCase.pred)
			if testCase.expected != "" && testCase.expected != predString {
				t.Errorf("Test failed! Expected: %v, Got: %v", testCase.expected, predString)
			}
			if testCase.expectedErr != "" && err.Error() != testCase.expectedErr {
				t.Errorf("Test failed! Expected: %v, Got: %v", testCase.expectedErr, err.Error())
			} else if err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
		})
	}
}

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

type buildScopeTestCase struct {
	name        string
	scope       queryplanner.Scope
	expected    string
	expectedErr string
}

func TestBuildScope(t *testing.T) {
	testCases := []buildScopeTestCase{
		{
			name:     "Player scope",
			scope:    queryplanner.Scope{EntityType: queryplanner.PlayerEntity, EntityValue: "ben", Measure: "kills"},
			expected: "SUM(CASE WHEN players.name = 'ben' THEN kills ELSE 0 END)",
		},
		{
			name:     "Game scope",
			scope:    queryplanner.Scope{EntityType: queryplanner.GameEntity, EntityValue: "g", Measure: "damage"},
			expected: "SUM(damage)",
		},
		{
			name:     "Game player scope",
			scope:    queryplanner.Scope{EntityType: queryplanner.GamePlayerEntity, EntityValue: "ben", Measure: "assists"},
			expected: "SUM(CASE WHEN players.name = 'ben' THEN assists ELSE 0 END)",
		},
		{
			name:     "Player average",
			scope:    queryplanner.Scope{EntityType: queryplanner.PlayerEntity, EntityValue: "cody", Measure: "rescues", Aggregate: queryplanner.Average},
			expected: "AVG(CASE WHEN players.name = 'cody' THEN rescues ELSE null END)",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scopeString, err := buildScopeString(testCase.scope)
			if testCase.expected != "" && scopeString != testCase.expected {
				t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expected, scopeString)
			}
			if testCase.expectedErr != "" && err.Error() != testCase.expectedErr {
				t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expectedErr, err)
			}
		})
	}
}

type buildFromStringTestCase struct {
	name        string
	grain       analyzer.Grain
	expected    string
	expectedErr string
}

func TestBuildFromString(t *testing.T) {
	testCases := []buildFromStringTestCase{
		{
			name:     "Player dimension",
			grain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension},
			expected: "FROM game_player_stats INNER JOIN players ON game_player_stats.player_id = players.id ",
		},
		{
			name:     "Team dimension",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension},
			expected: "FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id ",
		},
		{
			name:     "Player dimension with game refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			expected: "FROM game_player_stats INNER JOIN players ON game_player_stats.player_id = players.id INNER JOIN games ON game_player_stats.game_id = games.id ",
		},
		{
			name:     "Player dimension with team refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, Refinements: []analyzer.Dimension{analyzer.TeamDimension}},
			expected: "FROM game_player_stats INNER JOIN players ON game_player_stats.player_id = players.id INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id ",
		},
		{
			name:     "Player dimension with game and team refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, Refinements: []analyzer.Dimension{analyzer.TeamDimension, analyzer.GameDimension}},
			expected: "FROM game_player_stats INNER JOIN players ON game_player_stats.player_id = players.id INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id ",
		},
		{
			name:     "Team dimension with player refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, Refinements: []analyzer.Dimension{analyzer.PlayerDimension}},
			expected: "FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN players ON game_player_stats.player_id = players.id ",
		},
		{
			name:     "Team dimension with player refinement and game",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, Refinements: []analyzer.Dimension{analyzer.PlayerDimension, analyzer.GameDimension}},
			expected: "FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id INNER JOIN players ON game_player_stats.player_id = players.id ",
		},
		{
			name:     "Team dimension with game refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			expected: "FROM game_player_stats INNER JOIN games ON game_player_stats.game_id = games.id INNER JOIN teams ON games.team_id = teams.id ",
		},
		{
			name:        "Errors on invalid base dimension",
			grain:       analyzer.Grain{BaseDimension: analyzer.GameDimension},
			expectedErr: "query builder: unhandled base dimension: 3",
		},
		{
			name:        "Errors on invalid refinement dimesion",
			grain:       analyzer.Grain{BaseDimension: analyzer.TeamDimension, Refinements: []analyzer.Dimension{9999}},
			expectedErr: "query builder: unhandled refinement dimension: 9999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fromString, err := buildFromString(testCase.grain)
			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Test failed! Expected no error, Got: %v", err)
			}

			if testCase.expected != "" && testCase.expected != fromString {
				t.Errorf("Test failed! Expected: %q, Got: %q", testCase.expected, fromString)
			}

			if testCase.expectedErr != "" && testCase.expectedErr != err.Error() {
				t.Errorf("Test failed! Expected: %v, Got: %v", testCase.expectedErr, err)
			}
		})
	}
}
