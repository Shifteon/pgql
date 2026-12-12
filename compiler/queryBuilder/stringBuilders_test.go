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
		{
			name: "Binary expression: subtract",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: internal.Subtract,
				Left:     &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
				Right:    &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "100"},
			},
			expected: "damage - 100",
		},
		{
			name: "Binary expression: multiply",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: internal.Multiply,
				Left:     &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
				Right:    &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "2"},
			},
			expected: "kills * 2",
		},
		{
			name: "Errors on unhandled operator",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: 999,
				Left:     &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
				Right:    &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "2"},
			},
			expectedErr: "query builder: unhandled operator: 999",
		},
		{
			name:        "Errors on unhandled expression type",
			expr:        queryplanner.Expression{Type: 999},
			expectedErr: "query builder: unhandled expression type: 999",
		},
		{
			name: "Errors on invalid left expression in binary op",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: internal.Add,
				Left:     &queryplanner.Expression{Type: 999},
				Right:    &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "2"},
			},
			expectedErr: "query builder: unhandled expression type: 999",
		},
		{
			name: "Errors on invalid right expression in binary op",
			expr: queryplanner.Expression{
				Type:     queryplanner.ExprBinaryOp,
				Operator: internal.Add,
				Left:     &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "2"},
				Right:    &queryplanner.Expression{Type: 999},
			},
			expectedErr: "query builder: unhandled expression type: 999",
		},
		{
			name: "Errors on invalid scope",
			expr: queryplanner.Expression{
				Type:  queryplanner.ExprScope,
				Scope: queryplanner.Scope{Aggregate: 999},
			},
			expectedErr: "query builder: unhandled aggregate: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			exprString, err := buildExpressionString(testCase.expr)
			if testCase.expected != "" && exprString != testCase.expected {
				t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expected, exprString)
			}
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
		{
			name: "Comparison predicate: greater",
			pred: queryplanner.Predicate{
				Type:               queryplanner.PredComparison,
				ComparisonOperator: queryplanner.GreaterThan,
				LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
				RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
			},
			expected: "kills > 5",
		},
		{
			name: "Comparison predicate: lesser equal",
			pred: queryplanner.Predicate{
				Type:               queryplanner.PredComparison,
				ComparisonOperator: queryplanner.LesserOrEqual,
				LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
				RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "200"},
			},
			expected: "damage <= 200",
		},
		{
			name: "Comparison predicate: equal",
			pred: queryplanner.Predicate{
				Type:               queryplanner.PredComparison,
				ComparisonOperator: queryplanner.Equal,
				LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "assists"},
				RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "3"},
			},
			expected: "assists = 3",
		},
		{
			name: "Not predicate",
			pred: queryplanner.Predicate{
				Type: queryplanner.PredNot,
				LeftPred: &queryplanner.Predicate{
					Type:               queryplanner.PredComparison,
					ComparisonOperator: queryplanner.GreaterThan,
					LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
					RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
				},
			},
			expected: "NOT kills > 5",
		},
		{
			name: "Not predicate with parens",
			pred: queryplanner.Predicate{
				Type:           queryplanner.PredNot,
				IsWithinParens: true,
				LeftPred: &queryplanner.Predicate{
					Type:               queryplanner.PredComparison,
					ComparisonOperator: queryplanner.Equal,
					IsWithinParens:     true,
					LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "assists"},
					RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "6"},
				},
			},
			expected: "(NOT (assists = 6))",
		},
		{
			name: "Errors on invalid left expression in comparison",
			pred: queryplanner.Predicate{
				Type:               queryplanner.PredComparison,
				ComparisonOperator: queryplanner.Equal,
				LeftExpr:           &queryplanner.Expression{Type: 999},
				RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
			},
			expectedErr: "query builder: unhandled expression type: 999",
		},
		{
			name: "Errors on invalid right expression in comparison",
			pred: queryplanner.Predicate{
				Type:               queryplanner.PredComparison,
				ComparisonOperator: queryplanner.Equal,
				LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
				RightExpr:          &queryplanner.Expression{Type: 999},
			},
			expectedErr: "query builder: unhandled expression type: 999",
		},
		{
			name: "Errors on invalid left predicate in logical",
			pred: queryplanner.Predicate{
				Type:            queryplanner.PredLogical,
				LogicalOperator: queryplanner.LogicalAnd,
				LeftPred:        &queryplanner.Predicate{Type: 999},
				RightPred:       &predicateLesser,
			},
			expectedErr: "query builder: unhandled predicate type: 999",
		},
		{
			name: "Errors on invalid right predicate in logical",
			pred: queryplanner.Predicate{
				Type:            queryplanner.PredLogical,
				LogicalOperator: queryplanner.LogicalOr,
				LeftPred:        &predicateLesser,
				RightPred:       &queryplanner.Predicate{Type: 999},
			},
			expectedErr: "query builder: unhandled predicate type: 999",
		},
		{
			name: "Errors on invalid predicate in not",
			pred: queryplanner.Predicate{
				Type:     queryplanner.PredNot,
				LeftPred: &queryplanner.Predicate{Type: 999},
			},
			expectedErr: "query builder: unhandled predicate type: 999",
		},
		{
			name: "Errors on unhandled comparison operator",
			pred: queryplanner.Predicate{
				Type:               queryplanner.PredComparison,
				ComparisonOperator: 999,
				LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
				RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "2"},
			},
			expectedErr: "query builder: unhandled comparison operator: 999",
		},
		{
			name: "Errors on unhandled logical operator",
			pred: queryplanner.Predicate{
				Type:            queryplanner.PredLogical,
				LogicalOperator: 999,
				LeftPred:        &predicateLesser,
				RightPred:       &predicateLesser,
			},
			expectedErr: "query builder: unhandled logical operator: 999",
		},
		{
			name:        "Errors on unhandled predicate type",
			pred:        queryplanner.Predicate{Type: 999},
			expectedErr: "query builder: unhandled predicate type: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			predString, err := buildPredicateString(testCase.pred)
			if testCase.expected != "" && testCase.expected != predString {
				t.Errorf("Test failed! Expected: %v, Got: %v", testCase.expected, predString)
			}
			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if err.Error() != testCase.expectedErr {
					t.Errorf("Test failed! Expected: %v, Got: %v", testCase.expectedErr, err.Error())
				}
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
		{
			name:     "Player max",
			scope:    queryplanner.Scope{EntityType: queryplanner.PlayerEntity, EntityValue: "ben", Measure: "kills", Aggregate: queryplanner.Max},
			expected: "MAX(CASE WHEN players.name = 'ben' THEN kills ELSE null END)",
		},
		{
			name:     "Player min",
			scope:    queryplanner.Scope{EntityType: queryplanner.PlayerEntity, EntityValue: "cody", Measure: "damage", Aggregate: queryplanner.Min},
			expected: "MIN(CASE WHEN players.name = 'cody' THEN damage ELSE null END)",
		},
		{
			name:     "Player explicit sum",
			scope:    queryplanner.Scope{EntityType: queryplanner.PlayerEntity, EntityValue: "ben", Measure: "kills", Aggregate: queryplanner.Sum},
			expected: "SUM(CASE WHEN players.name = 'ben' THEN kills ELSE 0 END)",
		},
		{
			name:     "Game average",
			scope:    queryplanner.Scope{EntityType: queryplanner.GameEntity, EntityValue: "g", Measure: "damage", Aggregate: queryplanner.Average},
			expected: "AVG(damage)",
		},
		{
			name:        "Errors on unhandled aggregate",
			scope:       queryplanner.Scope{EntityType: queryplanner.PlayerEntity, EntityValue: "ben", Measure: "kills", Aggregate: 999},
			expectedErr: "query builder: unhandled aggregate: 999",
		},
		{
			name:        "Errors on unhandled entity type",
			scope:       queryplanner.Scope{EntityType: 999, EntityValue: "ben", Measure: "kills"},
			expectedErr: "query builder: unhandled entity type: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			scopeString, err := buildScopeString(testCase.scope)
			if testCase.expected != "" && scopeString != testCase.expected {
				t.Errorf("Test failed! %v: Expected: %v, Got: %v", testCase.name, testCase.expected, scopeString)
			}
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

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Test failed! Expected: %v, Got: nil", testCase.expectedErr)
				} else if testCase.expectedErr != err.Error() {
					t.Errorf("Test failed! Expected: %v, Got: %v", testCase.expectedErr, err)
				}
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
			name:       "Player dimension, game refinement already present",
			inputGrain: analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			expected:   gameNumberCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'ben')",
		},
		{
			name:        "Errors on unhandled base dimension",
			inputGrain:  analyzer.Grain{BaseDimension: 999},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
		{
			name:        "Errors on invalid refinement dimension",
			inputGrain:  analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "ben", Refinements: []analyzer.Dimension{999}},
			expectedErr: "query builder: unhandled refinement dimension: 999",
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

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if testCase.expectedErr != err.Error() {
					t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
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
			name:           "Player dimension, game refinement already present",
			inputPredicate: gameScopePredicate,
			inputGrain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", Refinements: []analyzer.Dimension{analyzer.GameDimension}},
			expected:       qualifiedGamesCteBase + " " + playerDimensionGameFrom + "\n" + playerWhere + "'trenton'\n" + qualifiedGamesCteGroupBy + "\nHAVING SUM(damage) < 900)",
		},
		{
			name:        "Errors on invalid base dimension",
			inputGrain:  analyzer.Grain{BaseDimension: 999},
			expectedErr: "query builder: unhandled base dimension: 999",
		},
		{
			name:           "Errors on invalid refinement dimension",
			inputPredicate: gameScopePredicate,
			inputGrain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton", Refinements: []analyzer.Dimension{999}},
			expectedErr:    "query builder: unhandled refinement dimension: 999",
		},
		{
			name:           "Errors on invalid predicate",
			inputPredicate: queryplanner.Predicate{Type: 999},
			inputGrain:     analyzer.Grain{BaseDimension: analyzer.PlayerDimension, BaseDimensionValue: "trenton"},
			expectedErr:    "query builder: unhandled predicate type: 999",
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

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if testCase.expectedErr != err.Error() {
					t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
			}
		})
	}
}

type buildSelectStringTestCase struct {
	name        string
	projections []queryplanner.Projection
	expected    string
	expectedErr string
	expectErr   bool
}

func TestBuildSelectString(t *testing.T) {
	testCases := []buildSelectStringTestCase{
		{
			name: "Single measure",
			projections: []queryplanner.Projection{
				{Type: queryplanner.ProjMeasure, Measure: "kills"},
			},
			expected: "SELECT kills",
		},
		{
			name: "Single aggregate (Average)",
			projections: []queryplanner.Projection{
				{Type: queryplanner.ProjAggregate, Aggregate: queryplanner.Average, Measure: "damage"},
			},
			expected: "SELECT AVG(damage)",
		},
		{
			name: "Single aggregate (Sum)",
			projections: []queryplanner.Projection{
				{Type: queryplanner.ProjAggregate, Aggregate: queryplanner.Sum, Measure: "kills"},
			},
			expected: "SELECT SUM(kills)",
		},
		{
			name: "Errors on expression without name",
			projections: []queryplanner.Projection{
				{
					Type: queryplanner.ProjExpr,
					Expression: queryplanner.Expression{
						Type:     queryplanner.ExprBinaryOp,
						Operator: internal.Add,
						Left:     &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
						Right:    &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "8"},
					},
				},
			},
			expectedErr: "query builder: expression projection missing name",
		},
		{
			name: "Single expression with name",
			projections: []queryplanner.Projection{
				{
					Type: queryplanner.ProjExpr,
					Name: "damagePerKill",
					Expression: queryplanner.Expression{
						Type:     queryplanner.ExprBinaryOp,
						Operator: internal.Divide,
						Left:     &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
						Right:    &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
					},
				},
			},
			expected: "SELECT damage / kills as damagePerKill",
		},
		{
			name: "Errors on predicate without name",
			projections: []queryplanner.Projection{
				{
					Type: queryplanner.ProjPred,
					Predicate: queryplanner.Predicate{
						Type:               queryplanner.PredComparison,
						ComparisonOperator: queryplanner.GreaterThan,
						LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
						RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
					},
				},
			},
			expectedErr: "query builder: predicate projection missing name",
		},
		{
			name: "Single predicate with name",
			projections: []queryplanner.Projection{
				{
					Type: queryplanner.ProjPred,
					Name: "notTrue",
					Predicate: queryplanner.Predicate{
						Type:               queryplanner.PredComparison,
						ComparisonOperator: queryplanner.Equal,
						LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "7"},
						RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "5"},
					},
				},
			},
			expected: "SELECT 7 = 5 as notTrue",
		},
		{
			name: "Single scope (Player)",
			projections: []queryplanner.Projection{
				{
					Type: queryplanner.ProjScope,
					Scope: queryplanner.Scope{
						EntityType:  queryplanner.PlayerEntity,
						EntityValue: "ben",
						Measure:     "kills",
					},
				},
			},
			expected: "SELECT SUM(CASE WHEN players.name = 'ben' THEN kills ELSE 0 END)",
		},
		{
			name: "Single scope (Game)",
			projections: []queryplanner.Projection{
				{
					Type: queryplanner.ProjScope,
					Scope: queryplanner.Scope{
						EntityType:  queryplanner.GameEntity,
						EntityValue: "g",
						Measure:     "damage",
					},
				},
			},
			expected: "SELECT SUM(damage)",
		},
		{
			name: "Multiple measures",
			projections: []queryplanner.Projection{
				{Type: queryplanner.ProjMeasure, Measure: "kills"},
				{Type: queryplanner.ProjMeasure, Measure: "damage"},
				{Type: queryplanner.ProjMeasure, Measure: "rescues"},
			},
			expected: "SELECT kills, damage, rescues",
		},
		{
			name: "Mixed projection types",
			projections: []queryplanner.Projection{
				{Type: queryplanner.ProjMeasure, Measure: "kills"},
				{Type: queryplanner.ProjAggregate, Aggregate: queryplanner.Average, Measure: "damage"},
				{
					Type: queryplanner.ProjExpr,
					Name: "k1",
					Expression: queryplanner.Expression{
						Type:     queryplanner.ExprBinaryOp,
						Operator: internal.Add,
						Left:     &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
						Right:    &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "1"},
					},
				},
				{
					Type: queryplanner.ProjPred,
					Name: "hasKills",
					Predicate: queryplanner.Predicate{
						Type:               queryplanner.PredComparison,
						ComparisonOperator: queryplanner.GreaterThan,
						LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
						RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "0"},
					},
				},
				{
					Type: queryplanner.ProjScope,
					Scope: queryplanner.Scope{
						EntityType:  queryplanner.PlayerEntity,
						EntityValue: "ben",
						Measure:     "assists",
					},
				},
			},
			expected: "SELECT kills, AVG(damage), kills + 1 as k1, kills > 0 as hasKills, SUM(CASE WHEN players.name = 'ben' THEN assists ELSE 0 END)",
		},
		{
			name:        "Errors on empty projections",
			projections: []queryplanner.Projection{},
			expectedErr: "query builder: no projections provided",
		},
		{
			name: "Errors on unhandled projection type",
			projections: []queryplanner.Projection{
				{Type: 999},
			},
			expectedErr: "query builder: unhandled projection type: 999",
		},
		{
			name: "Errors on invalid aggregate",
			projections: []queryplanner.Projection{
				{Type: queryplanner.ProjAggregate, Aggregate: 999, Measure: "kills"},
			},
			expectedErr: "query builder: unhandled aggregate: 999",
		},
		{
			name: "Errors on invalid expression",
			projections: []queryplanner.Projection{
				{
					Type:       queryplanner.ProjExpr,
					Name:       "badExpr",
					Expression: queryplanner.Expression{Type: 999},
				},
			},
			expectedErr: "query builder: unhandled expression type: 999",
		},
		{
			name: "Errors on invalid predicate",
			projections: []queryplanner.Projection{
				{
					Type: queryplanner.ProjPred,
					Name: "badPred",
					Predicate: queryplanner.Predicate{
						Type:               queryplanner.PredComparison,
						ComparisonOperator: queryplanner.GreaterThan,
						LeftExpr:           &queryplanner.Expression{Type: 999},
						RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "0"},
					},
				},
			},
			expectedErr: "query builder: unhandled expression type: 999",
		},
		{
			name: "Errors on invalid scope",
			projections: []queryplanner.Projection{
				{
					Type:  queryplanner.ProjScope,
					Scope: queryplanner.Scope{Aggregate: 999},
				},
			},
			expectedErr: "query builder: unhandled aggregate: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			s, err := buildSelectString(testCase.projections)

			if !testCase.expectErr && testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected no error, but got: %v", err)
			}

			if testCase.expectErr && err == nil {
				t.Errorf("Expected an error, but got nil (output: %q)", s)
			}

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if err.Error() != testCase.expectedErr {
					t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
			}

			if testCase.expected != "" && testCase.expected != s {
				t.Errorf("Expected: %q, Got: %q", testCase.expected, s)
			}
		})
	}
}

type buildAggregateStringTestCase struct {
	name        string
	aggregate   queryplanner.Aggregate
	inner       string
	expected    string
	expectedErr string
}

func TestBuildAggregateString(t *testing.T) {
	testCases := []buildAggregateStringTestCase{
		{
			name:      "Average",
			aggregate: queryplanner.Average,
			inner:     "kills",
			expected:  "AVG(kills)",
		},
		{
			name:      "Sum",
			aggregate: queryplanner.Sum,
			inner:     "damage",
			expected:  "SUM(damage)",
		},
		{
			name:      "Max",
			aggregate: queryplanner.Max,
			inner:     "assists",
			expected:  "MAX(assists)",
		},
		{
			name:      "Min",
			aggregate: queryplanner.Min,
			inner:     "rescues",
			expected:  "MIN(rescues)",
		},
		{
			name:        "Errors on empty inner",
			aggregate:   queryplanner.Sum,
			inner:       "",
			expectedErr: "query builder: aggregate inner cannot be empty",
		},
		{
			name:        "Errors on unknown aggregate",
			aggregate:   queryplanner.UnkownAggregate,
			inner:       "kills",
			expectedErr: "query builder: unhandled aggregate: 0",
		},
		{
			name:        "Errors on invalid aggregate",
			aggregate:   999,
			inner:       "kills",
			expectedErr: "query builder: unhandled aggregate: 999",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			s, err := buildAggregateString(testCase.aggregate, testCase.inner)

			if testCase.expectedErr == "" && err != nil {
				t.Errorf("Expected no error, but got: %v", err)
			}

			if testCase.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error: %v, Got: nil", testCase.expectedErr)
				} else if err.Error() != testCase.expectedErr {
					t.Errorf("Expected error: %v, Got: %v", testCase.expectedErr, err)
				}
			}

			if testCase.expected != "" && testCase.expected != s {
				t.Errorf("Expected: %q, Got: %q", testCase.expected, s)
			}
		})
	}
}
