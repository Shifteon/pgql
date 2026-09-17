package analyzer

import (
	"pubql/compiler/internal/testutil"
	"pubql/compiler/parser"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp/cmpopts"
)

func assertResult(t *testing.T, res any, expectedMsg string) {
	t.Helper()
	r, ok := res.(result)
	if !ok {
		t.Fatalf("Expected result type, got %T", res)
	}
	if expectedMsg == "" {
		if r.err != nil {
			t.Fatalf("Expected no error, got %v", r.err)
		}
		return
	}
	if r.err == nil {
		t.Fatalf("Expected error containing %q, got nil", expectedMsg)
	}
	if !strings.Contains(r.err.Error(), expectedMsg) {
		t.Fatalf("Expected error containing %q, got %q", expectedMsg, r.err.Error())
	}
}

type forTestCase struct {
	name            string
	input           *parser.ForClauseContext
	expectedGrain   Grain
	expectedMessage string
}

func TestForClause(t *testing.T) {
	testCases := []forTestCase{
		{
			name:            "valid team",
			input:           testutil.CreateForContext("for team ic"),
			expectedGrain:   Grain{BaseDimension: TeamDimension, BaseDimensionValue: "ic"},
			expectedMessage: "",
		},
		{
			name:            "valid player",
			input:           testutil.CreateForContext("for player ben"),
			expectedGrain:   Grain{BaseDimension: PlayerDimension, BaseDimensionValue: "ben"},
			expectedMessage: "",
		},
		{
			name:            "invalid dimension",
			input:           testutil.CreateForContext("for win ic"),
			expectedMessage: "Invalid dimension used in the FOR clause!",
		},
		{
			name:            "invalid team",
			input:           testutil.CreateForContext("for team i"),
			expectedMessage: "Unrecognized team i. Expected one of",
		},
		{
			name:            "invalid player",
			input:           testutil.CreateForContext("for player p"),
			expectedMessage: "Unrecognized player p. Expected one of",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := Analyzer{}
			res := a.VisitForClause(tc.input)
			assertResult(t, res, tc.expectedMessage)
			if tc.expectedMessage == "" {
				testutil.AssertEquality(t, tc.expectedGrain, a.Grain)
			}
		})
	}
}

type byTestCase struct {
	name            string
	input           *parser.ByClauseContext
	a               Analyzer
	expectedGrain   Grain
	expectedScalar  bool
	expectedMessage string
}

func TestByClause(t *testing.T) {
	testCases := []byTestCase{
		{
			name:  "valid single dimension",
			input: testutil.CreateByContext("by player"),
			a: Analyzer{
				Grain: Grain{BaseDimension: TeamDimension, BaseDimensionValue: "ic"},
			},
			expectedGrain: Grain{
				BaseDimension:      TeamDimension,
				BaseDimensionValue: "ic",
				Refinements:        []Dimension{PlayerDimension},
			},
			expectedScalar:  false,
			expectedMessage: "",
		},
		{
			name:  "valid two dimensions",
			input: testutil.CreateByContext("by player, game"),
			a: Analyzer{
				Grain: Grain{BaseDimension: TeamDimension, BaseDimensionValue: "ic"},
			},
			expectedGrain: Grain{
				BaseDimension:      TeamDimension,
				BaseDimensionValue: "ic",
				Refinements:        []Dimension{GameDimension, PlayerDimension},
			},
			expectedScalar:  true,
			expectedMessage: "",
		},
		{
			name:  "valid player with game refinement",
			input: testutil.CreateByContext("by game"),
			a: Analyzer{
				Grain: Grain{BaseDimension: PlayerDimension, BaseDimensionValue: "ben"},
			},
			expectedGrain: Grain{
				BaseDimension:      PlayerDimension,
				BaseDimensionValue: "ben",
				Refinements:        []Dimension{GameDimension},
			},
			expectedScalar:  true,
			expectedMessage: "",
		},
		{
			name:  "invalid dimension",
			input: testutil.CreateByContext("by date"),
			a: Analyzer{
				Grain: Grain{BaseDimension: TeamDimension, BaseDimensionValue: "ic"},
			},
			expectedMessage: "Invalid dimension used in the BY clause! Got date. Expected one of 'team' or 'player'",
		},
		{
			name:  "team already in for",
			input: testutil.CreateByContext("by team"),
			a: Analyzer{
				Grain: Grain{BaseDimension: TeamDimension, BaseDimensionValue: "ic"},
			},
			expectedMessage: "'team' dimension already used in FOR clause!",
		},
		{
			name:  "player already in for",
			input: testutil.CreateByContext("by player"),
			a: Analyzer{
				Grain: Grain{BaseDimension: PlayerDimension, BaseDimensionValue: "ben"},
			},
			expectedMessage: "'player' dimension already used in FOR clause!",
		},
		{
			name:  "game used twice",
			input: testutil.CreateByContext("by game, game"),
			a: Analyzer{
				Grain: Grain{BaseDimension: TeamDimension, BaseDimensionValue: "ic"},
			},
			expectedMessage: "Used the same dimension 'game' more than once!",
		},
		{
			name:  "team used twice",
			input: testutil.CreateByContext("by team, team"),
			a: Analyzer{
				Grain: Grain{BaseDimension: PlayerDimension, BaseDimensionValue: "ben"},
			},
			expectedMessage: "Used the same dimension 'team' more than once!",
		},
		{
			name:  "player used twice",
			input: testutil.CreateByContext("by player, player"),
			a: Analyzer{
				Grain: Grain{BaseDimension: TeamDimension, BaseDimensionValue: "ic"},
			},
			expectedMessage: "Used the same dimension 'player' more than once!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := tc.a
			res := a.VisitByClause(tc.input)
			assertResult(t, res, tc.expectedMessage)
			if tc.expectedMessage == "" {
				testutil.AssertEquality(t, tc.expectedGrain, a.Grain)
				testutil.AssertEquality(t, tc.expectedScalar, a.IsScalar)
			}
		})
	}
}

type showTestCase struct {
	name                string
	input               *parser.ShowClauseContext
	a                   Analyzer
	expectedSequential  bool
	expectedProjections []Projection
	checkIdentifiers    func(t *testing.T, a *Analyzer)
	expectedMessage     string
}

func TestShowClause(t *testing.T) {
	testCases := []showTestCase{
		{
			name:  "valid show simple measure",
			input: testutil.CreateShowContext("show kills"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedSequential: false,
			expectedProjections: []Projection{
				{Measure: "kills"},
			},
			expectedMessage: "",
		},
		{
			name:  "sequential function",
			input: testutil.CreateShowContext("show running kills"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedSequential: true,
			expectedProjections: []Projection{
				{Measure: "kills"},
			},
			expectedMessage: "",
		},
		{
			name:  "aggregate in non-scalar",
			input: testutil.CreateShowContext("show max kills"),
			a: Analyzer{
				IsScalar:    false,
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedProjections: []Projection{
				{Aggregate: "max", Measure: "kills"},
			},
			expectedMessage: "",
		},
		{
			name:  "aggregate in scalar",
			input: testutil.CreateShowContext("show average kills"),
			a: Analyzer{
				IsScalar:    true,
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedMessage: "Cannot use aggregate functions in a scalar statement!",
		},
		{
			name:  "identifiers defined in show",
			input: testutil.CreateShowContext("show (5 + 5) yep"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedProjections: []Projection{
				{Identifier: "yep"},
			},
			checkIdentifiers: func(t *testing.T, a *Analyzer) {
				val, exists := a.Identifiers["yep"]
				if !exists {
					t.Fatalf("Expected identifier 'yep' in Identifiers map")
				}
				if val.Type != IdenitifierExpr {
					t.Fatalf("Expected identifier 'yep' to have IdentifierExpr type")
				}
			},
			expectedMessage: "",
		},
		{
			name:  "duplicate identifier",
			input: testutil.CreateShowContext("show (5 + 5) yep, (2 - 3) yep"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedMessage: "Identifier \"yep\" already used!",
		},
		{
			name:  "predicate defined in show",
			input: testutil.CreateShowContext("show (5 > 5) yep"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedProjections: []Projection{
				{Identifier: "yep"},
			},
			checkIdentifiers: func(t *testing.T, a *Analyzer) {
				val, exists := a.Identifiers["yep"]
				if !exists {
					t.Fatalf("Expected identifier 'yep' in Identifiers map")
				}
				if val.Type != IdenitifierPred {
					t.Fatalf("Expected identifier 'yep' to have IdentifierPred type")
				}
			},
			expectedMessage: "",
		},
		{
			name:  "scope in show fragment",
			input: testutil.CreateShowContext("show ben:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
				},
				Identifiers: make(map[string]IdentifierValue),
			},
			checkIdentifiers: func(t *testing.T, a *Analyzer) {
				if len(a.Projections) != 1 {
					t.Fatalf("Expected 1 projection, got %d", len(a.Projections))
				}
				if a.Projections[0].Scope == nil {
					t.Fatalf("Expected non-nil Scope on projection")
				}
			},
			expectedMessage: "",
		},
		{
			name:  "reference existing identifier in show",
			input: testutil.CreateShowContext("show yep"),
			a: Analyzer{
				Identifiers: map[string]IdentifierValue{
					"yep": {Expr: Expression{ExprCtx: testutil.CreateExprContext("5 + 5")}, Type: IdenitifierExpr},
				},
			},
			checkIdentifiers: func(t *testing.T, a *Analyzer) {
				if len(a.Projections) != 1 {
					t.Fatalf("Expected 1 projection, got %d", len(a.Projections))
				}
				if a.Projections[0].Expression.ExprCtx == nil {
					t.Fatalf("Expected non-nil Expression on resolved projection")
				}
			},
			expectedMessage: "",
		},
		{
			name:  "reference undeclared identifier in show",
			input: testutil.CreateShowContext("show nope"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedMessage: "Undeclared identifer: \"nope\"",
		},
		{
			name:  "invalid expression with undeclared identifier",
			input: testutil.CreateShowContext("show (nope > 5) yep"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedMessage: "Undeclared identifer: \"nope\"",
		},
		{
			name:  "invalid expression with aggregate in scalar",
			input: testutil.CreateShowContext("show (average kills / 5) avg"),
			a: Analyzer{
				IsScalar:    true,
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedMessage: "Cannot use aggregate functions in a scalar statement!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := tc.a
			res := a.VisitShowClause(tc.input)
			assertResult(t, res, tc.expectedMessage)
			if tc.expectedMessage == "" {
				testutil.AssertEquality(t, tc.expectedSequential, a.IsSequential)
				if len(tc.expectedProjections) > 0 {
					ignoreContexts := cmpopts.IgnoreFields(Projection{}, "Expression", "Predicate", "Scope")
					testutil.AssertEquality(t, tc.expectedProjections, a.Projections, ignoreContexts)
				}
				if tc.checkIdentifiers != nil {
					tc.checkIdentifiers(t, &a)
				}
			}
		})
	}
}

type exprTestCase struct {
	name            string
	input           *parser.ExprContext
	a               Analyzer
	expectedMessage string
}

func TestExpr(t *testing.T) {
	testCases := []exprTestCase{
		{
			name:            "valid binary arithmetic",
			input:           testutil.CreateExprContext("kills / damage"),
			a:               Analyzer{},
			expectedMessage: "",
		},
		{
			name:  "declared identifier in expr",
			input: testutil.CreateExprContext("yep + 10"),
			a: Analyzer{
				Identifiers: map[string]IdentifierValue{
					"yep": {Expr: Expression{ExprCtx: testutil.CreateExprContext("5 + 5")}},
				},
			},
			expectedMessage: "",
		},
		{
			name:  "undeclared identifier in expr",
			input: testutil.CreateExprContext("nope + 10"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedMessage: "Undeclared identifer: \"nope\"",
		},
		{
			name:  "aggregate in scalar mode",
			input: testutil.CreateExprContext("average damage"),
			a: Analyzer{
				IsScalar: true,
			},
			expectedMessage: "Cannot use aggregate functions in a scalar statement!",
		},
		{
			name:  "aggregate in non-scalar mode",
			input: testutil.CreateExprContext("average damage"),
			a: Analyzer{
				IsScalar: false,
			},
			expectedMessage: "",
		},
		{
			name:  "valid scope in expr",
			input: testutil.CreateExprContext("ben:kills + 1"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
				},
			},
			expectedMessage: "",
		},
		{
			name:  "invalid scope in expr",
			input: testutil.CreateExprContext("ben:kills + 1"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ic",
				},
			},
			expectedMessage: "Player \"ben\" is not on Team \"ic\"!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := tc.a
			res := a.VisitExpr(tc.input)
			assertResult(t, res, tc.expectedMessage)
		})
	}
}

type scopeTestCase struct {
	name            string
	input           *parser.ScopeContext
	a               Analyzer
	expectedScalar  bool
	expectedMessage string
}

func TestScope(t *testing.T) {
	testCases := []scopeTestCase{
		{
			name:  "valid team scope player on team",
			input: testutil.CreateScopeContext("ben:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
				},
			},
			expectedMessage: "",
		},
		{
			name:  "valid team scope with g identifier",
			input: testutil.CreateScopeContext("g:damage"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
				},
			},
			expectedMessage: "",
		},
		{
			name:  "team and team invalid player identifier",
			input: testutil.CreateScopeContext("ib:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ic",
				},
			},
			expectedMessage: "Identifier in scope cannot be mapped to a player! Got: ib. Expected one of",
		},
		{
			name:  "invalid player identifier",
			input: testutil.CreateScopeContext("nope:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ic",
				},
			},
			expectedMessage: "Identifier in scope cannot be mapped to a player! Got: nope. Expected one of",
		},
		{
			name:  "team does not have player",
			input: testutil.CreateScopeContext("ben:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ic",
				},
			},
			expectedMessage: "Player \"ben\" is not on Team \"ic\"!",
		},
		{
			name:  "player statement with scope in show clause",
			input: testutil.CreateScopeContext("g:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      PlayerDimension,
					BaseDimensionValue: "isaac",
				},
				currentClause: ShowClause,
			},
			expectedMessage: "Scope cannot be used in the SHOW clause of a statement with \"FOR player\"",
		},
		{
			name:  "player statement with invalid scope type",
			input: testutil.CreateScopeContext("ic:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      PlayerDimension,
					BaseDimensionValue: "ben",
				},
				currentClause: WhereClause,
			},
			expectedMessage: "Invalid scope type used in a statement with \"FOR player\". Got ic.",
		},
		{
			name:  "player statement with valid g scope in where clause",
			input: testutil.CreateScopeContext("g:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      PlayerDimension,
					BaseDimensionValue: "ben",
				},
				currentClause: WhereClause,
			},
			expectedMessage: "",
		},
		{
			name:  "player statement with aggregate in scope",
			input: testutil.CreateScopeContext("g:average kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      PlayerDimension,
					BaseDimensionValue: "ben",
				},
				currentClause: WhereClause,
			},
			expectedMessage: "Cannot use aggregates in a scope in a statement with \"FOR player\"!",
		},
		{
			name:  "aggregate in scalar outside g scope",
			input: testutil.CreateScopeContext("ben:average kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
				},
				IsScalar: true,
			},
			expectedMessage: "Cannot use an aggregate function within a scalar statement outside of the \"g:\" scope!",
		},
		{
			name:  "scope in show with game dimension sets scalar",
			input: testutil.CreateScopeContext("ben:kills"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
					Refinements:        []Dimension{GameDimension},
				},
				currentClause: ShowClause,
				IsScalar:      false,
			},
			expectedScalar:  true,
			expectedMessage: "",
		},
		{
			name:            "unknown base dimension fatal error",
			input:           testutil.CreateScopeContext("g:kills"),
			a:               Analyzer{},
			expectedMessage: "Fatal error! Somehow there is no dimension in the FOR!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := tc.a
			res := a.VisitScope(tc.input)
			assertResult(t, res, tc.expectedMessage)
			if tc.expectedMessage == "" && tc.expectedScalar {
				testutil.AssertEquality(t, true, a.IsScalar)
			}
		})
	}
}

type predicateTestCase struct {
	name            string
	input           *parser.PredicateContext
	a               Analyzer
	expectedMessage string
}

func TestPredicate(t *testing.T) {
	testCases := []predicateTestCase{
		{
			name:            "comparison predicate",
			input:           testutil.CreatePredicateContext("kills > 2"),
			a:               Analyzer{},
			expectedMessage: "",
		},
		{
			name:  "comparison predicate with undeclared identifier",
			input: testutil.CreatePredicateContext("nope > 2"),
			a: Analyzer{
				Identifiers: make(map[string]IdentifierValue),
			},
			expectedMessage: "Undeclared identifer: \"nope\"",
		},
		{
			name:            "logical not predicate",
			input:           testutil.CreatePredicateContext("not assists = 6"),
			a:               Analyzer{},
			expectedMessage: "",
		},
		{
			name:            "parenthesized logical predicate",
			input:           testutil.CreatePredicateContext("(rescues != 2 or damage >= 900) and kills <= 3"),
			a:               Analyzer{},
			expectedMessage: "",
		},
		{
			name:            "logical and predicate",
			input:           testutil.CreatePredicateContext("kills > 2 and damage < 100"),
			a:               Analyzer{},
			expectedMessage: "",
		},
		{
			name:  "logical or same grain aggregate level",
			input: testutil.CreatePredicateContext("kills > 2 or damage < 100"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
					Refinements:        []Dimension{},
				},
			},
			expectedMessage: "",
		},
		{
			name:  "logical or mismatched grain level without game dimension",
			input: testutil.CreatePredicateContext("ben:kills > 2 or damage < 100"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
					Refinements:        []Dimension{},
				},
			},
			expectedMessage: "Both sides of an OR must share the same grain level!",
		},
		{
			name:  "logical or same grain scalar level without game dimension",
			input: testutil.CreatePredicateContext("ben:kills > 2 or isaac:damage < 100"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
					Refinements:        []Dimension{},
				},
			},
			expectedMessage: "",
		},
		{
			name:  "logical or same grain scalar level with g scope without game dimension",
			input: testutil.CreatePredicateContext("ben:kills > 2 or g:damage < 100"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
					Refinements:        []Dimension{},
				},
			},
			expectedMessage: "",
		},
		{
			name:  "logical or mismatched grain level with game dimension permitted",
			input: testutil.CreatePredicateContext("ben:kills > 2 or damage < 100"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
					Refinements:        []Dimension{GameDimension},
				},
			},
			expectedMessage: "",
		},
		{
			name:  "logical or nested mismatched grains",
			input: testutil.CreatePredicateContext("ben: kills > 4 and damage < 200 or damage > 3 or ben:kills < 3"),
			a: Analyzer{
				Grain: Grain{
					BaseDimension:      TeamDimension,
					BaseDimensionValue: "ib",
					Refinements:        []Dimension{},
				},
			},
			expectedMessage: "Both sides of an OR must share the same grain level!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := tc.a
			res := a.VisitPredicate(tc.input)
			assertResult(t, res, tc.expectedMessage)
		})
	}
}

func TestWhereClause(t *testing.T) {
	t.Run("valid where clause sets current clause", func(t *testing.T) {
		a := Analyzer{}
		res := a.VisitWhereClause(testutil.CreateWhereContext("where kills > 2"))
		assertResult(t, res, "")
	})

	t.Run("where clause propagates predicate error", func(t *testing.T) {
		a := Analyzer{
			Identifiers: make(map[string]IdentifierValue),
		}
		res := a.VisitWhereClause(testutil.CreateWhereContext("where nope > 2"))
		assertResult(t, res, "Undeclared identifer: \"nope\"")
	})
}

func TestSortByClause(t *testing.T) {
	t.Run("valid sort by", func(t *testing.T) {
		a := Analyzer{}
		res := a.VisitSortByClause(testutil.CreateSortByContext("sort by kills desc"))
		assertResult(t, res, "")
	})

	t.Run("valid multiple sort by", func(t *testing.T) {
		a := Analyzer{}
		res := a.VisitSortByClause(testutil.CreateSortByContext("sort by kills desc, damage asc"))
		assertResult(t, res, "")
	})

	t.Run("undeclared identifier in sort by", func(t *testing.T) {
		a := Analyzer{
			Identifiers: make(map[string]IdentifierValue),
		}
		res := a.VisitSortByClause(testutil.CreateSortByContext("sort by nope desc"))
		assertResult(t, res, "Undeclared identifer: \"nope\"")
	})
}

type expressionGrainTestCase struct {
	expected GrainLevel
	input    string
	a        Analyzer
	name     string
}

func TestGetExpressionGrainLevel(t *testing.T) {

	testCases := []expressionGrainTestCase{
		{
			name:     "Simple aggregate",
			input:    "kills + 1",
			expected: GrainAggregate,
		},
		{
			name:     "Simple scope",
			input:    "ben:kills",
			expected: GrainScalar,
		},
		{
			name:     "Scope with literal value on right",
			input:    "ben:kills + 2",
			expected: GrainScalar,
		},
		{
			name:     "Scope with literal value on left",
			input:    "2 + ben:kills",
			expected: GrainScalar,
		},
		{
			name:     "Nested scope",
			input:    "(ben: kills + 1) * 2",
			expected: GrainScalar,
		},
		{
			name:     "Deeply parentheszied scope",
			input:    "((ben:kills))",
			expected: GrainScalar,
		},
		{
			name:     "Aggregate function",
			input:    "average kills",
			expected: GrainAggregate,
		},
		{
			name:  "Coarse grain identifier",
			input: "coarse",
			a: Analyzer{
				Grain:       Grain{BaseDimension: TeamDimension},
				Identifiers: map[string]IdentifierValue{"coarse": {Expr: Expression{ExprCtx: testutil.CreateExprContext("ben:kills + 30")}}},
			},
			expected: GrainAggregate,
		},
		{
			name:  "Fine grain identifier",
			input: "fine",
			a: Analyzer{
				Grain:       Grain{BaseDimension: TeamDimension, Refinements: []Dimension{GameDimension}},
				Identifiers: map[string]IdentifierValue{"fine": {Expr: Expression{ExprCtx: testutil.CreateExprContext("ben:kills / 2")}}},
			},
			expected: GrainScalar,
		},
		{
			name:     "Scope with aggregate function",
			input:    "ben:average damage",
			expected: GrainAggregate,
		},
		{
			name:     "Scope with unscoped measure",
			input:    "ben:damage / damage",
			expected: GrainAggregate,
		},
		{
			name:     "Aggregate scope with  unscoped measure",
			input:    "cody:max damage / damage",
			expected: GrainAggregate,
		},
		{
			name:  "Scope with unscoped measure in game level statement",
			input: "cody:assists * damage",
			a: Analyzer{
				Grain: Grain{BaseDimension: PlayerDimension, Refinements: []Dimension{GameDimension}},
			},
			expected: GrainScalar,
		},
	}

	for _, testCase := range testCases {
		got := testCase.a.GetExpressionGrainLevel(testutil.CreateExprContext(testCase.input))
		if got != testCase.expected {
			t.Errorf("Test Failed: %v. Expected %v, got %v", testCase.name, testCase.expected, got)
		}
	}
}

type predicateGrainTestCase struct {
	expected GrainLevel
	input    string
	a        Analyzer
	name     string
}

func TestGetPredicateGrainLevel(t *testing.T) {
	testCases := []predicateGrainTestCase{
		{
			name:     "Aggregate",
			input:    "kills > 2",
			expected: GrainAggregate,
		},
		{
			name:     "Scalar for left-hand side scope comparison",
			input:    "ben:kills > 2",
			expected: GrainScalar,
		},
		{
			name:     "Unscoped and scoped measure",
			input:    "kills > ben:kills",
			expected: GrainAggregate,
		},
		{
			name:     "Aggregate AND",
			input:    "kills > 2 and damage < 100",
			expected: GrainAggregate,
		},
		{
			name:     "Mixed left-hand side scalar AND",
			input:    "ben:kills > 2 and damage < 100",
			expected: GrainMixed,
		},
		{
			name:     "Mixed right-hand side scalar AND",
			input:    "kills > 2 and ben:damage < 100",
			expected: GrainMixed,
		},
		{
			name:     "Both sides of AND mixed",
			input:    "kills < 3 and ben:damage = 400 and damage < 300 and ben:kills > 5",
			expected: GrainMixed,
		},
		{
			name:     "One side of AND mixed",
			input:    "kills < 3 and ben:damage = 400 and damage < 300 and assists >= 4",
			expected: GrainMixed,
		},
		{
			name:     "Aggregate for left-hand side scalar OR",
			input:    "ben:kills > 2 or damage < 100",
			expected: GrainAggregate,
		},
		{
			name:     "Aggregate for right-hand side scalar OR",
			input:    "damage < 100 or ben:kills > 2",
			expected: GrainAggregate,
		},
		{
			name:     "Scalar for NOT scoped comparison",
			input:    "not (ben:kills > 2)",
			expected: GrainScalar,
		},
		{
			name:  "Idenitifier in game level statement",
			input: "scalarstat > 2",
			a: Analyzer{
				Identifiers: map[string]IdentifierValue{
					"aggstat": {Expr: Expression{ExprCtx: testutil.CreateExprContext("damage")}},
				},
				Grain: Grain{BaseDimension: TeamDimension, Refinements: []Dimension{GameDimension}},
			},
			expected: GrainScalar,
		},
		{
			name:  "Identifier in aggregate statement",
			input: "aggstat > 2",
			a: Analyzer{
				Identifiers: map[string]IdentifierValue{
					"aggstat": {Expr: Expression{ExprCtx: testutil.CreateExprContext("damage")}},
				},
			},
			expected: GrainAggregate,
		},
	}

	for _, testCase := range testCases {
		got := testCase.a.GetPredicateGrainLevel(testutil.CreatePredicateContext(testCase.input))
		if got != testCase.expected {
			t.Errorf("Test Failed: %v. Expected %v, got %v", testCase.name, testCase.expected, got)
		}
	}
}

type statementTestCase struct {
	name            string
	input           string
	expectedMessage string
}

func TestAnalyzeStatements(t *testing.T) {
	testCases := []statementTestCase{
		{
			name: "valid full query",
			input: `show kills
for team ic
by player, game
where kills > 2
sort by kills desc`,
			expectedMessage: "",
		},
		{
			name: "valid query with declared identifier and scope",
			input: `show (5 + 5) yep, yep, ben:kills
for team ib
where kills > 2`,
			expectedMessage: "",
		},
		{
			name: "invalid query duplicate identifier in show",
			input: `show (5 + 5) yep, (2 - 3) yep
for team it`,
			expectedMessage: "Identifier \"yep\" already used!",
		},
		{
			name: "invalid query undeclared identifier in where",
			input: `show kills
for team ic
where nope > 5`,
			expectedMessage: "Undeclared identifer: \"nope\"",
		},
		{
			name: "invalid query player dimension mismatch",
			input: `show kills
for player p`,
			expectedMessage: "Unrecognized player p. Expected one of",
		},
		{
			name: "invalid query aggregate in scalar",
			input: `show average kills
for player ben
by game`,
			expectedMessage: "Cannot use aggregate functions in a scalar statement!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			stmt := testutil.CreateStatementContext(tc.input)
			a, err := Analyze(stmt)
			if tc.expectedMessage == "" {
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}
				if a.Grain.BaseDimension == UnkownDimension {
					t.Errorf("Expected valid BaseDimension, got UnkownDimension")
				}
			} else {
				if err == nil {
					t.Fatalf("Expected error containing %q, got nil", tc.expectedMessage)
				}
				if !strings.Contains(err.Error(), tc.expectedMessage) {
					t.Fatalf("Expected error containing %q, got %q", tc.expectedMessage, err.Error())
				}
			}
		})
	}
}
