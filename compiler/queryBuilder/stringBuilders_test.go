package querybuilder

import (
	"pubql/compiler/analyzer"
	"pubql/compiler/internal"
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
			expected: playerDimensionFrom,
		},
		{
			name:     "Team dimension",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension},
			expected: teamDimensionFrom,
		},
		{
			name:     "Player dimension with game refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			expected: playerDimensionGameFrom,
		},
		{
			name:     "Player dimension with team refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, Refinements: []analyzer.Dimension{analyzer.TeamDimension}},
			expected: playerDimensionTeamFrom,
		},
		{
			name:     "Player dimension with game and team refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, Refinements: []analyzer.Dimension{analyzer.TeamDimension, analyzer.GameDimension}},
			expected: playerDimensionTeamGameFrom,
		},
		{
			name:     "Team dimension with player refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, Refinements: []analyzer.Dimension{analyzer.PlayerDimension}},
			expected: teamDimensionPlayerFrom,
		},
		{
			name:     "Team dimension with player refinement and game",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, Refinements: []analyzer.Dimension{analyzer.PlayerDimension, analyzer.GameDimension}},
			expected: teamDimensionPlayerGameFrom,
		},
		{
			name:     "Team dimension with game refinement",
			grain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			expected: teamDimensionGameFrom,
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

type buildRequestedMeasuresStringTestCase struct {
	name     string
	input    []string
	expected string
}

func TestBuildRequestedMeasuresString(t *testing.T) {
	testCases := []buildRequestedMeasuresStringTestCase{
		{
			name:     "One measure",
			input:    []string{"recalls"},
			expected: "recalls",
		},
		{
			name:     "Multiple measures",
			input:    []string{"damage", "rescues"},
			expected: "damage, rescues",
		},
		{
			name:     "No measures",
			input:    []string{},
			expected: "",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			s := buildRequestedMeasuresString(testCase.input)
			if testCase.expected != s {
				t.Errorf("Expected: %q, Got: %q", testCase.expected, s)
			}
		})
	}
}

type buildGameNumberCteSqlTestCase struct {
	name          string
	inputGrain    analyzer.Grain
	inputMeasures []string
	expected      string
	expectedErr   string
}

func TestBuildGameNumberCteSql(t *testing.T) {
	testCases := []buildGameNumberCteSqlTestCase{
		{
			name:       "No measures, player dimension",
			inputGrain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben"},
			expected:   gameNumberCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'ben')",
		},
		{
			name:       "No measures, team dimension",
			inputGrain: analyzer.Grain{BaseDimension: analyzer.TeamDimension, BaseDimensionValue: "it"},
			expected:   gameNumberCteBase + " " + teamDimensionGameFrom + "\n" + teamWhere + "'Isaac, Trenton')",
		},
		{
			name:          "One measure, player dimension",
			inputGrain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "cody"},
			inputMeasures: []string{"damage"},
			expected:      gameNumberCteBase + ", damage " + playerDimensionGameFrom + "\n" + playerWhere + "'cody')",
		},
		{
			name:          "One measure, team dimension",
			inputGrain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, BaseDimensionValue: "ic"},
			inputMeasures: []string{"rescues"},
			expected:      gameNumberCteBase + ", rescues " + teamDimensionGameFrom + "\n" + teamWhere + "'Isaac, Cody')",
		},
		{
			name:          "Multiple measures, player dimension",
			inputGrain:    analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "isaac"},
			inputMeasures: []string{"kills", "assists", "damage"},
			expected:      gameNumberCteBase + ", kills, assists, damage " + playerDimensionGameFrom + "\n" + playerWhere + "'isaac')",
		},
		{
			name:          "Multiple measures, team dimension",
			inputGrain:    analyzer.Grain{BaseDimension: analyzer.TeamDimension, BaseDimensionValue: "icb"},
			inputMeasures: []string{"recalls", "kills"},
			expected:      gameNumberCteBase + ", recalls, kills " + teamDimensionGameFrom + "\n" + teamWhere + "'Isaac, Cody, Ben')",
		},
		{
			name:        "Errors on unhandled base dimension",
			inputGrain:  analyzer.Grain{BaseDimension: 999},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			s, err := buildGameNumberCteSql(testCase.inputGrain, testCase.inputMeasures)

			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected not error, but got: %v", err)
			}

			if testCase.expected != "" && testCase.expected != s {
				t.Errorf("Expected: %q, Got: %q", testCase.expected, s)
			}

			if testCase.expectedErr != "" && testCase.expectedErr != err.Error() {
				t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
			}
		})
	}
}

type buildQualififedGamesCteSqlTestCase struct {
	name           string
	inputPredicate queryplanner.Predicate
	inputGrain     analyzer.Grain
	inputMeasures  []string
	expected       string
	expectedErr    string
}

func TestBuildQualifedGamesCteSql(t *testing.T) {
	testCases := []buildQualififedGamesCteSqlTestCase{
		{
			name:           "Player dimension, game scope",
			inputPredicate: gameScopePredicate,
			inputGrain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton"},
			expected:       qualifiedGamesCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'trenton'\n" + qualifiedGamesCteGroupBy + "\nHAVING SUM(damage) < 900)",
		},
		{
			name:           "Team dimension, game player scope",
			inputPredicate: gamePlayerScopePredicate,
			inputGrain:     analyzer.Grain{BaseDimension: analyzer.TeamDimension, BaseDimensionValue: "icb"},
			expected:       qualifiedGamesCteBase + " " + teamDimensionGameFrom + "\n" + teamWhere + "'Isaac, Cody, Ben'\n" + qualifiedGamesCteGroupBy + "\nHAVING 80 <= SUM(CASE WHEN players.name = 'ben' THEN damage ELSE 0 END))",
		},
		{
			name:           "Player dimension, with measures",
			inputPredicate: gameScopePredicate,
			inputGrain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "cody"},
			inputMeasures:  []string{"kills", "assists"},
			expected:       qualifiedGamesCteBase + ", kills, assists " + playerDimensionGameFrom + "\n" + playerWhere + "'cody'\n" + qualifiedGamesCteGroupBy + "\nHAVING SUM(damage) < 900)",
		},
		{
			name:        "Errors on invalid base dimension",
			inputGrain:  analyzer.Grain{BaseDimension: 999},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			s, err := buildQualififedGamesCteSql(testCase.inputPredicate, testCase.inputGrain, testCase.inputMeasures)

			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected not error, but got: %v", err)
			}

			if testCase.expected != "" && testCase.expected != s {
				t.Errorf("Expected: %q, Got: %q", testCase.expected, s)
			}

			if testCase.expectedErr != "" && testCase.expectedErr != err.Error() {
				t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
			}
		})
	}
}
