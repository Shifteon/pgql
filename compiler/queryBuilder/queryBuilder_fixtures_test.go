package querybuilder

import (
	"pubql/compiler/analyzer"
	queryplanner "pubql/compiler/queryPlanner"
)

var oneMixedInput = queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalAnd,
	GrainLevel:      analyzer.GrainMixed,
	LeftPred:        &queryplanner.Predicate{GrainLevel: analyzer.GrainGame},
	RightPred:       &queryplanner.Predicate{GrainLevel: analyzer.GrainSummary},
}

var oneMixedExpectedCte = &queryplanner.Predicate{GrainLevel: analyzer.GrainGame}
var oneMixedExpectedBase = &queryplanner.Predicate{GrainLevel: analyzer.GrainSummary}

// g:kills > 8 and damage <= 200 and 4 = rescues
var twoMixedInput = queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalAnd,
	GrainLevel:      analyzer.GrainMixed,
	LeftPred: &queryplanner.Predicate{
		Type:            queryplanner.PredLogical,
		LogicalOperator: queryplanner.LogicalAnd,
		GrainLevel:      analyzer.GrainMixed,
		LeftPred: &queryplanner.Predicate{
			Type:               queryplanner.PredComparison,
			ComparisonOperator: queryplanner.GreaterThan,
			GrainLevel:         analyzer.GrainGame,
			LeftExpr: &queryplanner.Expression{
				Type: queryplanner.ExprScope,
				Scope: queryplanner.Scope{
					EntityType:  queryplanner.GameEntity,
					EntityValue: "g",
					Measure:     "kills",
				},
			},
			RightExpr: &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "8"},
		},
		RightPred: &queryplanner.Predicate{
			Type:               queryplanner.PredComparison,
			ComparisonOperator: queryplanner.LesserOrEqual,
			GrainLevel:         analyzer.GrainSummary,
			LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
			RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "200"},
		},
	},
	RightPred: &queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.Equal,
		GrainLevel:         analyzer.GrainSummary,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "4"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "rescues"},
	},
}

var twoMixedExpectedCte = &queryplanner.Predicate{
	Type:               queryplanner.PredComparison,
	ComparisonOperator: queryplanner.GreaterThan,
	GrainLevel:         analyzer.GrainGame,
	LeftExpr: &queryplanner.Expression{
		Type: queryplanner.ExprScope,
		Scope: queryplanner.Scope{
			EntityType:  queryplanner.GameEntity,
			EntityValue: "g",
			Measure:     "kills",
		},
	},
	RightExpr: &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "8"},
}

var twoMixedExpectedBase = &queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalAnd,
	GrainLevel:      analyzer.GrainSummary,
	LeftPred: &queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.LesserOrEqual,
		GrainLevel:         analyzer.GrainSummary,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "200"},
	},
	RightPred: &queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.Equal,
		GrainLevel:         analyzer.GrainSummary,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "4"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "rescues"},
	},
}

// (kills > 8 or assists <= 9) and g:damage != 500
var mixedWithOrInParens = queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalAnd,
	GrainLevel:      analyzer.GrainMixed,
	LeftPred: &queryplanner.Predicate{
		Type:            queryplanner.PredLogical,
		LogicalOperator: queryplanner.LogicalOr,
		GrainLevel:      analyzer.GrainSummary,
		IsWithinParens:  true,
		LeftPred: &queryplanner.Predicate{
			Type:               queryplanner.PredComparison,
			ComparisonOperator: queryplanner.GreaterThan,
			GrainLevel:         analyzer.GrainSummary,
			LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
			RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "8"},
		},
		RightPred: &queryplanner.Predicate{
			Type:               queryplanner.PredComparison,
			ComparisonOperator: queryplanner.LesserOrEqual,
			GrainLevel:         analyzer.GrainSummary,
			LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "assists"},
			RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "9"},
		},
	},
	RightPred: &queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.NotEqual,
		GrainLevel:         analyzer.GrainGame,
		LeftExpr: &queryplanner.Expression{
			Type:  queryplanner.ExprScope,
			Scope: queryplanner.Scope{EntityType: queryplanner.GameEntity, EntityValue: "g", Measure: "damage"},
		},
		RightExpr: &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "500"},
	},
}

var mixedWithOrInParensBase = &queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalOr,
	GrainLevel:      analyzer.GrainSummary,
	IsWithinParens:  true,
	LeftPred: &queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.GreaterThan,
		GrainLevel:         analyzer.GrainSummary,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "8"},
	},
	RightPred: &queryplanner.Predicate{
		Type:               queryplanner.PredComparison,
		ComparisonOperator: queryplanner.LesserOrEqual,
		GrainLevel:         analyzer.GrainSummary,
		LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "assists"},
		RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "9"},
	},
}

var mixedWithOrInParensCte = &queryplanner.Predicate{
	Type:               queryplanner.PredComparison,
	ComparisonOperator: queryplanner.NotEqual,
	GrainLevel:         analyzer.GrainGame,
	LeftExpr: &queryplanner.Expression{
		Type:  queryplanner.ExprScope,
		Scope: queryplanner.Scope{EntityType: queryplanner.GameEntity, EntityValue: "g", Measure: "damage"},
	},
	RightExpr: &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "500"},
}

// predicates

// resuces < 8
var predicateLesser = queryplanner.Predicate{
	Type:               queryplanner.PredComparison,
	ComparisonOperator: queryplanner.LesserThan,
	LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "rescues"},
	RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "8"},
}

// 9 >= kills
var predicateGreaterEqual = queryplanner.Predicate{
	Type:               queryplanner.PredComparison,
	ComparisonOperator: queryplanner.GreaterOrEqual,
	LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "9"},
	RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "kills"},
}

// resuces < 8 and 9 >= kills
var logicalAndPredicate = queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalAnd,
	LeftPred:        &predicateLesser,
	RightPred:       &predicateGreaterEqual,
}

// damage != 800
var predicateNotEqual = queryplanner.Predicate{
	Type:               queryplanner.PredComparison,
	ComparisonOperator: queryplanner.NotEqual,
	LeftExpr:           &queryplanner.Expression{Type: queryplanner.ExprMeasure, Measure: "damage"},
	RightExpr:          &queryplanner.Expression{Type: queryplanner.ExprLiteral, LiteralValue: "800"},
}

// damage != 800 or 9 >= kills
var logicalOrPredicate = queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalOr,
	LeftPred:        &predicateNotEqual,
	RightPred:       &predicateGreaterEqual,
}

// (damage != 800 or 9 >= kills)
var logicalOrPredicateParens = func(p queryplanner.Predicate) queryplanner.Predicate { p.IsWithinParens = true; return p }(logicalOrPredicate)

// (damage != 800 or 9 >= kills) and resuces < 8
var parensPredicate = queryplanner.Predicate{
	Type:            queryplanner.PredLogical,
	LogicalOperator: queryplanner.LogicalAnd,
	LeftPred:        &logicalOrPredicateParens,
	RightPred:       &predicateLesser,
}
