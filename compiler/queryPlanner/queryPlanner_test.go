package queryplanner

import (
	"grainql/compiler/analyzer"
	"grainql/compiler/internal"
	"grainql/compiler/parser"
	"testing"

	"github.com/antlr4-go/antlr/v4"
	"github.com/google/go-cmp/cmp"
)

// TODO: Put this somewhere both tests can access it
func buildStream(input string) *antlr.CommonTokenStream {
	inputStream := antlr.NewInputStream(input)
	lexer := parser.NewpgqlLexer(inputStream)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	return stream
}

func assertEquality(t *testing.T, expected any, got any, opts cmp.Options) {
	t.Helper()
	if diff := cmp.Diff(expected, got, opts); diff != "" {
		t.Errorf("Expression mismatch (-expected +got):\n%s", diff)
	}
}

// TODO: Add tests for PlanQuery

type predicateTestCase struct {
	name              string
	input             *parser.WhereClauseContext
	expectedPredicate Predicate
	expectedMeasures  []string
}

func createWhereContext(input string) *parser.WhereClauseContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.WhereClause()
	whereCtx, _ := ctx.(*parser.WhereClauseContext)
	return whereCtx
}

func createPredicateContext(input string) *parser.PredicateContext {
	stream := buildStream(input)
	p := parser.NewpgqlParser(stream)
	ctx := p.Predicate()
	predCtx, _ := ctx.(*parser.PredicateContext)
	return predCtx
}

func TestPredicate(t *testing.T) {
	singlePredicateStatement := createWhereContext("where kills > 2")
	singlePredicateWant := Predicate{
		Type:               PredComparison,
		LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainSummary},
		RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "2", GrainLevel: analyzer.GrainAgnostic},
		ComparisonOperator: GreaterThan,
		GrainLevel:         analyzer.GrainSummary,
	}

	logicalPredicate := createWhereContext("where kills > 2 or damage < 100")
	logicalPredicateWant := Predicate{
		Type: PredLogical,
		LeftPred: &Predicate{
			Type:               PredComparison,
			LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainSummary},
			RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "2", GrainLevel: analyzer.GrainAgnostic},
			ComparisonOperator: GreaterThan,
			GrainLevel:         analyzer.GrainSummary,
		},
		RightPred: &Predicate{
			Type:               PredComparison,
			LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "damage", GrainLevel: analyzer.GrainSummary},
			RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "100", GrainLevel: analyzer.GrainAgnostic},
			ComparisonOperator: LesserThan,
			GrainLevel:         analyzer.GrainSummary,
		},
		LogicalOperator: LogicalOr,
		GrainLevel:      analyzer.GrainSummary,
	}

	notPredicate := createWhereContext("where not assists = 6")
	notPredicateWant := Predicate{
		Type: PredNot,
		LeftPred: &Predicate{
			Type:               PredComparison,
			LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "assists", GrainLevel: analyzer.GrainSummary},
			RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "6", GrainLevel: analyzer.GrainAgnostic},
			ComparisonOperator: Equal,
			GrainLevel:         analyzer.GrainSummary,
		},
		GrainLevel: analyzer.GrainSummary,
	}

	parenPredicate := createWhereContext("where (rescues != 2 or damage >= 900) and kills <= 3")
	parenPredicateWant := Predicate{
		Type:            PredLogical,
		LogicalOperator: LogicalAnd,
		LeftPred: &Predicate{
			Type:            PredLogical,
			LogicalOperator: LogicalOr,
			IsWithinParens:  true,
			LeftPred: &Predicate{
				Type:               PredComparison,
				LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "rescues", GrainLevel: analyzer.GrainSummary},
				RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "2", GrainLevel: analyzer.GrainAgnostic},
				ComparisonOperator: NotEqual,
				GrainLevel:         analyzer.GrainSummary,
			},
			RightPred: &Predicate{
				Type:               PredComparison,
				LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "damage", GrainLevel: analyzer.GrainSummary},
				RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "900", GrainLevel: analyzer.GrainAgnostic},
				ComparisonOperator: GreaterOrEqual,
				GrainLevel:         analyzer.GrainSummary,
			},
			GrainLevel: analyzer.GrainSummary,
		},
		RightPred: &Predicate{
			Type:               PredComparison,
			LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainSummary},
			RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "3", GrainLevel: analyzer.GrainAgnostic},
			ComparisonOperator: LesserOrEqual,
			GrainLevel:         analyzer.GrainSummary,
		},
		GrainLevel: analyzer.GrainSummary,
	}

	logicalAndMultipleGrain := createWhereContext("where ben:kills > 5 and g:damage < 6")
	logicalAndMultipleGrainWant := Predicate{
		Type:            PredLogical,
		LogicalOperator: LogicalAnd,
		LeftPred: &Predicate{
			Type:               PredComparison,
			ComparisonOperator: GreaterThan,
			LeftExpr: &Expression{
				Type: ExprScope,
				Scope: Scope{
					EntityType:  PlayerEntity,
					EntityValue: "ben",
					Measure:     "kills",
				},
				GrainLevel: analyzer.GrainSummary,
			},
			RightExpr:  &Expression{Type: ExprLiteral, LiteralValue: "5", GrainLevel: analyzer.GrainAgnostic},
			GrainLevel: analyzer.GrainSummary,
		},
		RightPred: &Predicate{
			Type:               PredComparison,
			ComparisonOperator: LesserThan,
			LeftExpr: &Expression{
				Type: ExprScope,
				Scope: Scope{
					EntityType:  GameEntity,
					EntityValue: "g",
					Measure:     "damage",
				},
				GrainLevel: analyzer.GrainGame,
			},
			RightExpr:  &Expression{Type: ExprLiteral, LiteralValue: "6", GrainLevel: analyzer.GrainAgnostic},
			GrainLevel: analyzer.GrainGame,
		},
		GrainLevel: analyzer.GrainMixed,
	}

	testCases := []predicateTestCase{
		{"Single predicate", singlePredicateStatement, singlePredicateWant, []string{"kills"}},
		{"logical predicate", logicalPredicate, logicalPredicateWant, []string{"kills", "damage"}},
		{"not predicate", notPredicate, notPredicateWant, []string{"assists"}},
		{"paren predicate", parenPredicate, parenPredicateWant, []string{"rescues", "damage", "kills"}},
		{"logical and multiple grain", logicalAndMultipleGrain, logicalAndMultipleGrainWant, []string{"kills", "damage"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			q := QueryPlanner{Analyzer: analyzer.Analyzer{Grain: analyzer.Grain{GrainLevel: analyzer.GrainSummary}}}
			got := q.VisitWhereClause(testCase.input)

			assertEquality(t, testCase.expectedPredicate, got, nil)
			assertEquality(t, testCase.expectedMeasures, q.QueryPlan.IncludedMeasures, nil)
		})
	}
}

func createExprContext(expr string) *parser.ExprContext {
	stream := buildStream(expr)
	p := parser.NewpgqlParser(stream)
	ctx := p.Expr()
	exprCtx, _ := ctx.(*parser.ExprContext)
	return exprCtx
}

type exprTestCase struct {
	name             string
	input            parser.ExprContext
	expected         Expression
	a                analyzer.Analyzer
	expectedMeasures []string
}

func TestExpression(t *testing.T) {
	binaryOp := createExprContext("kills + 1")
	binaryOpWant := Expression{
		Type:       ExprBinaryOp,
		Operator:   internal.Add,
		Left:       &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainSummary},
		Right:      &Expression{Type: ExprLiteral, LiteralValue: "1", GrainLevel: analyzer.GrainAgnostic},
		GrainLevel: analyzer.GrainSummary,
	}

	binaryOpGameWant := Expression{
		Type:       ExprBinaryOp,
		Operator:   internal.Add,
		Left:       &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainGame},
		Right:      &Expression{Type: ExprLiteral, LiteralValue: "1", GrainLevel: analyzer.GrainGame},
		GrainLevel: analyzer.GrainGame,
	}

	binaryOpStatWant := Expression{
		Type:       ExprBinaryOp,
		Operator:   internal.Add,
		Left:       &Expression{Type: ExprMeasure, Measure: "kills", GrainLevel: analyzer.GrainStat},
		Right:      &Expression{Type: ExprLiteral, LiteralValue: "1", GrainLevel: analyzer.GrainAgnostic},
		GrainLevel: analyzer.GrainStat,
	}

	aggregate := createExprContext("average kills")
	aggregateWant := Expression{Type: ExprAggregate, Aggregate: Average, Measure: "kills", GrainLevel: analyzer.GrainSummary}

	aggregateSum := createExprContext("total kills")
	aggregateSumWant := Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainSummary}

	aggregateMax := createExprContext("max kills")
	aggregateMaxWant := Expression{Type: ExprAggregate, Aggregate: Max, Measure: "kills", GrainLevel: analyzer.GrainSummary}

	aggregateMin := createExprContext("min kills")
	aggregateMinWant := Expression{Type: ExprAggregate, Aggregate: Min, Measure: "kills", GrainLevel: analyzer.GrainSummary}

	parens := createExprContext("(rescues - 2) * 3")
	parensWant := Expression{
		Type:     ExprBinaryOp,
		Operator: internal.Multiply,
		Left: &Expression{
			Type:           ExprBinaryOp,
			IsWithinParens: true,
			Operator:       internal.Subtract,
			Left:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "rescues", GrainLevel: analyzer.GrainSummary},
			Right:          &Expression{Type: ExprLiteral, LiteralValue: "2", GrainLevel: analyzer.GrainAgnostic},
			GrainLevel:     analyzer.GrainSummary,
		},
		Right:      &Expression{Type: ExprLiteral, LiteralValue: "3", GrainLevel: analyzer.GrainAgnostic},
		GrainLevel: analyzer.GrainSummary,
	}

	identifiers := createExprContext("ident / kills")
	identifiersWant := Expression{
		Type:     ExprBinaryOp,
		Operator: internal.Divide,
		Left: &Expression{
			Type:       ExprBinaryOp,
			Operator:   internal.Add,
			Identifier: "ident",
			Left:       &Expression{Type: ExprLiteral, LiteralValue: "3", GrainLevel: analyzer.GrainAgnostic},
			Right:      &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "recalls", GrainLevel: analyzer.GrainSummary},
			GrainLevel: analyzer.GrainSummary,
		},
		Right:      &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainSummary},
		GrainLevel: analyzer.GrainSummary,
	}
	identifiersAnalyzer := analyzer.Analyzer{
		Identifiers: map[string]analyzer.IdentifierValue{
			"ident": {Expr: analyzer.Expression{ExprCtx: createExprContext("3 + recalls")}},
		},
		Grain: analyzer.Grain{GrainLevel: analyzer.GrainSummary},
	}

	scope := createExprContext("ben:kills / .5")
	scopeWant := Expression{
		Type:     ExprBinaryOp,
		Operator: internal.Divide,
		Left: &Expression{
			Type: ExprScope,
			Scope: Scope{
				EntityType:  PlayerEntity,
				EntityValue: "ben",
				Measure:     "kills",
			},
			GrainLevel: analyzer.GrainSummary,
		},
		Right:      &Expression{Type: ExprLiteral, LiteralValue: ".5", GrainLevel: analyzer.GrainAgnostic},
		GrainLevel: analyzer.GrainSummary,
	}

	defaultAnalyzer := analyzer.Analyzer{Grain: analyzer.Grain{GrainLevel: analyzer.GrainSummary}}
	gameAnalyzer := analyzer.Analyzer{Grain: analyzer.Grain{GrainLevel: analyzer.GrainGame}}
	statAnalyzer := analyzer.Analyzer{Grain: analyzer.Grain{GrainLevel: analyzer.GrainStat}}
	testCases := []exprTestCase{
		{"binary op", *binaryOp, binaryOpWant, defaultAnalyzer, []string{"kills"}},
		{"binary op (game grain)", *binaryOp, binaryOpGameWant, gameAnalyzer, []string{"kills"}},
		{"binary op (stat grain)", *binaryOp, binaryOpStatWant, statAnalyzer, []string{"kills"}},
		{"aggregate", *aggregate, aggregateWant, defaultAnalyzer, []string{"kills"}},
		{"aggregate sum", *aggregateSum, aggregateSumWant, defaultAnalyzer, []string{"kills"}},
		{"aggregate max", *aggregateMax, aggregateMaxWant, defaultAnalyzer, []string{"kills"}},
		{"aggregate min", *aggregateMin, aggregateMinWant, defaultAnalyzer, []string{"kills"}},
		{"parens", *parens, parensWant, defaultAnalyzer, []string{"rescues"}},
		{"identifiers", *identifiers, identifiersWant, identifiersAnalyzer, []string{"recalls", "kills"}},
		{"scope", *scope, scopeWant, defaultAnalyzer, []string{"kills"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			q := QueryPlanner{
				Analyzer: testCase.a,
			}
			expr := q.VisitExpr(&testCase.input).(Expression)
			assertEquality(t, testCase.expected, expr, nil)
			assertEquality(t, testCase.expectedMeasures, q.QueryPlan.IncludedMeasures, nil)
		})
	}
}

func createScopeContext(scope string) *parser.ScopeContext {
	stream := buildStream(scope)
	p := parser.NewpgqlParser(stream)
	ctx := p.Scope()
	scopeCtx, _ := ctx.(*parser.ScopeContext)
	return scopeCtx
}

type scopeTestCase struct {
	name             string
	input            parser.ScopeContext
	expected         Scope
	a                analyzer.Analyzer
	expectedMeasures []string
}

func TestScope(t *testing.T) {
	game := createScopeContext("g:damage")
	gameWant := Scope{EntityType: GameEntity, EntityValue: "g", Measure: "damage"}

	aggregateGameWant := Scope{EntityType: GameEntity, EntityValue: "g", Measure: "damage"}
	aggregateGameAnalyzer := analyzer.Analyzer{
		Grain: analyzer.Grain{BaseDimension: analyzer.TeamDimension},
	}

	player := createScopeContext("cody:assists")
	playerWant := Scope{EntityType: PlayerEntity, EntityValue: "cody", Measure: "assists"}

	average := createScopeContext("ben:average kills")
	averageWant := Scope{EntityType: PlayerEntity, EntityValue: "ben", Aggregate: Average, Measure: "kills"}

	// TODO: Should we enforce this only being in for team during query planning?
	sum := createScopeContext("g: total damage")
	sumWant := Scope{EntityType: GameEntity, EntityValue: "g", Aggregate: Sum, Measure: "damage"}

	max := createScopeContext("trenton: max damage")
	maxWant := Scope{EntityType: PlayerEntity, EntityValue: "trenton", Aggregate: Max, Measure: "damage"}

	min := createScopeContext("isaac: min kills")
	minWant := Scope{EntityType: PlayerEntity, EntityValue: "isaac", Aggregate: Min, Measure: "kills"}

	gamePlayerScope := createScopeContext("g:ben:kills")
	gamePlayerScopeWant := Scope{EntityType: GamePlayerEntity, EntityValue: "ben", Measure: "kills"}

	testCases := []scopeTestCase{
		{"Game", *game, gameWant, analyzer.Analyzer{}, []string{"damage"}},
		{"Aggregate game", *game, aggregateGameWant, aggregateGameAnalyzer, []string{"damage"}},
		{"Player", *player, playerWant, analyzer.Analyzer{}, []string{"assists"}},
		{"Average aggregate", *average, averageWant, analyzer.Analyzer{}, []string{"kills"}},
		{"Sum aggregate", *sum, sumWant, analyzer.Analyzer{}, []string{"damage"}},
		{"Max aggregate", *max, maxWant, analyzer.Analyzer{}, []string{"damage"}},
		{"Min aggregate", *min, minWant, analyzer.Analyzer{}, []string{"kills"}},
		{"Game player scope", *gamePlayerScope, gamePlayerScopeWant, analyzer.Analyzer{}, []string{"kills"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			q := QueryPlanner{
				Analyzer: testCase.a,
			}
			scope := q.VisitScope(&testCase.input).(Scope)
			assertEquality(t, testCase.expected, scope, nil)
			assertEquality(t, testCase.expectedMeasures, q.QueryPlan.IncludedMeasures, nil)
		})
	}
}

type createProjectionTestCase struct {
	name                string
	a                   analyzer.Analyzer
	expectedProjections []Projection
	expectedMeasure     []string
}

func TestCreateProjections(t *testing.T) {
	measureProj := analyzer.Analyzer{
		Projections: []analyzer.Projection{
			{Measure: "kills"},
		},
	}
	measureProjWant := []Projection{{Type: ProjAggregate, Aggregate: Sum, Measure: "kills"}}

	measureProjGame := analyzer.Analyzer{
		Grain: analyzer.Grain{GrainLevel: analyzer.GrainGame},
		Projections: []analyzer.Projection{
			{Measure: "kills"},
		},
	}
	measureProjGameWant := []Projection{{Type: ProjAggregate, Aggregate: Sum, Measure: "kills"}}

	measureProjStat := analyzer.Analyzer{
		Grain: analyzer.Grain{GrainLevel: analyzer.GrainStat},
		Projections: []analyzer.Projection{
			{Measure: "kills"},
		},
	}
	measureProjStatWant := []Projection{{Type: ProjMeasure, Measure: "kills"}}

	scopeProj := analyzer.Analyzer{
		Projections: []analyzer.Projection{
			{Scope: createScopeContext("ben:damage")},
		},
	}
	scopeWant := []Projection{
		{
			Type:  ProjScope,
			Scope: Scope{EntityType: PlayerEntity, EntityValue: "ben", Measure: "damage"},
		},
	}

	aggregateProj := analyzer.Analyzer{
		Projections: []analyzer.Projection{
			{Aggregate: "max", Measure: "assists"},
		},
	}
	aggregateWant := []Projection{{Type: ProjAggregate, Aggregate: Max, Measure: "assists"}}

	expressionProj := analyzer.Analyzer{
		Projections: []analyzer.Projection{
			{Expression: analyzer.Expression{ExprCtx: createExprContext("kills + 2"), GrainLevel: analyzer.GrainSummary}, Identifier: "test"},
		},
	}
	expressionProjWant := []Projection{
		{
			Type: ProjExpr,
			Name: "test",
			Expression: Expression{
				Type:       ExprBinaryOp,
				Operator:   internal.Add,
				Left:       &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "kills", GrainLevel: analyzer.GrainSummary},
				Right:      &Expression{Type: ExprLiteral, LiteralValue: "2", GrainLevel: analyzer.GrainAgnostic},
				GrainLevel: analyzer.GrainSummary,
			},
		},
	}

	predicateProj := analyzer.Analyzer{
		Projections: []analyzer.Projection{
			{Predicate: analyzer.Predicate{PredCtx: createPredicateContext("damage > 300")}, Identifier: "test"},
		},
	}
	predicateProjWant := []Projection{
		{
			Type: ProjPred,
			Name: "test",
			Predicate: Predicate{
				Type:               PredComparison,
				ComparisonOperator: GreaterThan,
				LeftExpr:           &Expression{Type: ExprAggregate, Aggregate: Sum, Measure: "damage", GrainLevel: analyzer.GrainSummary},
				RightExpr:          &Expression{Type: ExprLiteral, LiteralValue: "300", GrainLevel: analyzer.GrainAgnostic},
				GrainLevel:         analyzer.GrainSummary,
			},
		},
	}

	multipleProjections := analyzer.Analyzer{
		Projections: []analyzer.Projection{
			{Measure: "kills"},
			{Aggregate: "min", Measure: "damage"},
		},
	}
	multipleProjectionsWant := []Projection{
		{Type: ProjAggregate, Aggregate: Sum, Measure: "kills"},
		{Type: ProjAggregate, Aggregate: Min, Measure: "damage"},
	}

	testCases := []createProjectionTestCase{
		{"Measure projection", measureProj, measureProjWant, []string{"kills"}},
		{"Measure projection (game grain)", measureProjGame, measureProjGameWant, []string{"kills"}},
		{"Measure projection (stat grain)", measureProjStat, measureProjStatWant, []string{"kills"}},
		{"Scope projection", scopeProj, scopeWant, []string{"damage"}},
		{"Aggregate projection", aggregateProj, aggregateWant, []string{"assists"}},
		{"Expression projection", expressionProj, expressionProjWant, []string{"kills"}},
		{"Predicate projection", predicateProj, predicateProjWant, []string{"damage"}},
		{"Multiple projections", multipleProjections, multipleProjectionsWant, []string{"kills", "damage"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.a.Grain.GrainLevel == 0 {
				testCase.a.Grain.GrainLevel = analyzer.GrainSummary
			}
			q := QueryPlanner{
				Analyzer: testCase.a,
				QueryPlan: QueryPlan{
					Projections: make([]Projection, 0),
				},
			}
			q.createProjections()
			assertEquality(t, testCase.expectedProjections, q.QueryPlan.Projections, nil)
			assertEquality(t, testCase.expectedMeasure, q.QueryPlan.IncludedMeasures, nil)
		})
	}
}
