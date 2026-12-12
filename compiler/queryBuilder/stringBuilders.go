package querybuilder

import (
	"fmt"
	"pubql/compiler/analyzer"
	"pubql/compiler/internal"
	queryplanner "pubql/compiler/queryPlanner"
	"slices"
	"strings"
)

var teamIdToFullTeam = map[string]string{
	"ictb": "Isaac, Cody, Trenton, Ben",
	"itb":  "Isaac, Trenton, Ben",
	"icb":  "Isaac, Cody, Ben",
	"ctb":  "Cody, Trenton, Ben",
	"ict":  "Isaac, Cody, Trenton",
	"ib":   "Isaac, Ben",
	"ic":   "Isaac, Cody",
	"it":   "Isaac, Trenton",
}

func buildGameNumberCteSql(g analyzer.Grain, measures []string) (string, error) {
	var sb strings.Builder

	sb.WriteString(numberedGamesCteName)
	sb.WriteString(" as (SELECT games.id as game_id, games.played_at, games.team_id, DENSE_RANK() OVER(ORDER BY games.played_at NULLS FIRST, games.team_sort_order, games.id) as game_number")

	if len(measures) > 0 {
		sb.WriteString(", ")
		sb.WriteString(buildRequestedMeasuresString(measures))
	}

	sb.WriteRune(' ')
	// all ctes operate at the game grain
	if !slices.Contains(g.Refinements, analyzer.GameDimension) {
		g.Refinements = append(g.Refinements, analyzer.GameDimension)
	}
	fromString, err := buildFromString(g)
	if err != nil {
		return "", err
	}
	sb.WriteString(fromString)

	switch g.BaseDimension {
	case analyzer.TeamDimension:
		sb.WriteString("\nWHERE teams.name = ")
		sb.WriteString("'")
		sb.WriteString(teamIdToFullTeam[g.BaseDimensionValue])
		sb.WriteString("'")
	case analyzer.PlayerDimension:
		sb.WriteString("\nWHERE players.name = ")
		sb.WriteString("'")
		sb.WriteString(g.BaseDimensionValue)
		sb.WriteString("'")
	default:
		return "", fmt.Errorf("query builder: unhandled base dimension: %v", g.BaseDimension)
	}

	sb.WriteRune(')')

	return sb.String(), nil
}

func buildQualififedGamesCteSql(p queryplanner.Predicate, g analyzer.Grain, measures []string) (string, error) {
	var sb strings.Builder
	sb.WriteString(qualifiedGamesCteName)
	sb.WriteString(" as (SELECT games.id as game_id")

	if len(measures) > 0 {
		sb.WriteString(", ")
		sb.WriteString(buildRequestedMeasuresString(measures))
	}

	sb.WriteRune(' ')
	// all ctes operate at the game grain
	if !slices.Contains(g.Refinements, analyzer.GameDimension) {
		g.Refinements = append(g.Refinements, analyzer.GameDimension)
	}
	fromString, err := buildFromString(g)
	if err != nil {
		return "", err
	}
	sb.WriteString(fromString)

	switch g.BaseDimension {
	case analyzer.TeamDimension:
		sb.WriteString("\nWHERE teams.name = ")
		sb.WriteString("'")
		sb.WriteString(teamIdToFullTeam[g.BaseDimensionValue])
		sb.WriteString("'")
	case analyzer.PlayerDimension:
		sb.WriteString("\nWHERE players.name = ")
		sb.WriteString("'")
		sb.WriteString(g.BaseDimensionValue)
		sb.WriteString("'")
	default:
		return "", fmt.Errorf("query builder: unhandled base dimension: %v", g.BaseDimension)
	}

	sb.WriteString("\nGROUP BY games.id")

	sb.WriteString("\nHAVING ")
	predString, err := buildPredicateString(p)
	if err != nil {
		return "", err
	}
	sb.WriteString(predString)

	sb.WriteRune(')')

	return sb.String(), nil
}

func buildSelectString(projections []queryplanner.Projection) (string, error) {
	if len(projections) == 0 {
		return "", fmt.Errorf("query builder: no projections provided")
	}

	var sb strings.Builder

	sb.WriteString("SELECT ")

	pLen := len(projections)
	for i, p := range projections {
		switch p.Type {
		case queryplanner.ProjMeasure:
			sb.WriteString(p.Measure)
		case queryplanner.ProjAggregate:
			aggrString, err := buildAggregateString(p.Aggregate, p.Measure)
			if err != nil {
				return "", err
			}
			sb.WriteString(aggrString)
		case queryplanner.ProjExpr:
			if p.Name == "" {
				return "", fmt.Errorf("query builder: expression projection missing name")
			}
			exprString, err := buildExpressionString(p.Expression)
			if err != nil {
				return "", err
			}
			sb.WriteString(exprString)
			sb.WriteString(" as ")
			sb.WriteString(p.Name)
		case queryplanner.ProjPred:
			if p.Name == "" {
				return "", fmt.Errorf("query builder: predicate projection missing name")
			}
			predString, err := buildPredicateString(p.Predicate)
			if err != nil {
				return "", err
			}
			sb.WriteString(predString)
			sb.WriteString(" as ")
			sb.WriteString(p.Name)
		case queryplanner.ProjScope:
			scopeString, err := buildScopeString(p.Scope)
			if err != nil {
				return "", err
			}
			sb.WriteString(scopeString)
		default:
			return "", fmt.Errorf("query builder: unhandled projection type: %v", p.Type)
		}
		if i != pLen-1 {
			sb.WriteString(", ")
		}
	}

	return sb.String(), nil
}

func buildFromString(grain analyzer.Grain) (string, error) {
	var sb strings.Builder

	playersJoin := "INNER JOIN players ON game_player_stats.player_id = players.id "
	// a teams join most always be preceded by a games join
	teamsJoin := "INNER JOIN teams ON games.team_id = teams.id "
	gamesJoin := "INNER JOIN games ON game_player_stats.game_id = games.id "

	usesPlayersJoin := false
	usesTeamsJoin := false
	usesGamesJoin := false

	sb.WriteString("FROM game_player_stats ")
	switch grain.BaseDimension {
	case analyzer.PlayerDimension:
		sb.WriteString(playersJoin)
		usesPlayersJoin = true
	case analyzer.TeamDimension:
		sb.WriteString(gamesJoin)
		sb.WriteString(teamsJoin)
		usesTeamsJoin = true
		usesGamesJoin = true
	default:
		return "", fmt.Errorf("query builder: unhandled base dimension: %v", grain.BaseDimension)
	}

	for _, r := range grain.Refinements {
		switch r {
		case analyzer.GameDimension:
			if !usesGamesJoin {
				sb.WriteString(gamesJoin)
				usesGamesJoin = true
			}
		case analyzer.PlayerDimension:
			if !usesPlayersJoin {
				sb.WriteString(playersJoin)
				usesPlayersJoin = true
			}
		case analyzer.TeamDimension:
			if !usesGamesJoin {
				sb.WriteString(gamesJoin)
				usesGamesJoin = true
			}
			if !usesTeamsJoin {
				sb.WriteString(teamsJoin)
				usesTeamsJoin = true
			}
		default:
			return "", fmt.Errorf("query builder: unhandled refinement dimension: %v", r)
		}
	}
	// TODO: Remove the trailing space?

	return sb.String(), nil
}

func buildPredicateString(p queryplanner.Predicate) (string, error) {
	var sb strings.Builder

	if p.IsWithinParens {
		sb.WriteRune('(')
	}

	switch p.Type {
	case queryplanner.PredComparison:
		left, leftErr := buildExpressionString(*p.LeftExpr)
		if leftErr != nil {
			return "", leftErr
		}
		right, rightErr := buildExpressionString(*p.RightExpr)
		if rightErr != nil {
			return "", rightErr
		}

		sb.WriteString(left)
		sb.WriteByte(' ')
		switch p.ComparisonOperator {
		case queryplanner.GreaterThan:
			sb.WriteRune('>')
		case queryplanner.GreaterOrEqual:
			sb.WriteString(">=")
		case queryplanner.LesserThan:
			sb.WriteRune('<')
		case queryplanner.LesserOrEqual:
			sb.WriteString("<=")
		case queryplanner.Equal:
			sb.WriteRune('=')
		case queryplanner.NotEqual:
			sb.WriteString("<>")
		default:
			return "", fmt.Errorf("query builder: unhandled comparison operator: %v", p.ComparisonOperator)
		}
		sb.WriteByte(' ')
		sb.WriteString(right)
	case queryplanner.PredLogical:
		left, leftErr := buildPredicateString(*p.LeftPred)
		if leftErr != nil {
			return "", leftErr
		}
		right, rightErr := buildPredicateString(*p.RightPred)
		if rightErr != nil {
			return "", rightErr
		}
		sb.WriteString(left)
		sb.WriteByte(' ')
		switch p.LogicalOperator {
		case queryplanner.LogicalOr:
			sb.WriteString("OR")
		case queryplanner.LogicalAnd:
			sb.WriteString("AND")
		default:
			return "", fmt.Errorf("query builder: unhandled logical operator: %v", p.LogicalOperator)
		}
		sb.WriteByte(' ')
		sb.WriteString(right)
	case queryplanner.PredNot:
		left, err := buildPredicateString(*p.LeftPred)
		if err != nil {
			return "", err
		}
		sb.WriteString("NOT ")
		sb.WriteString(left)
	default:
		return "", fmt.Errorf("query builder: unhandled predicate type: %v", p.Type)
	}

	// should always be last I think
	if p.IsWithinParens {
		sb.WriteRune(')')
	}

	return sb.String(), nil
}

func buildExpressionString(e queryplanner.Expression) (string, error) {
	var sb strings.Builder

	if e.IsWithinParens {
		sb.WriteRune('(')
	}

	switch e.Type {
	case queryplanner.ExprLiteral:
		sb.WriteString(e.LiteralValue)
	case queryplanner.ExprMeasure:
		sb.WriteString(e.Measure)
	case queryplanner.ExprAggregate:
		aggrString, err := buildAggregateString(e.Aggregate, e.Measure)
		if err != nil {
			return "", err
		}
		sb.WriteString(aggrString)
	case queryplanner.ExprScope:
		scopeString, err := buildScopeString(e.Scope)
		if err != nil {
			return "", err
		}
		sb.WriteString(scopeString)
	case queryplanner.ExprBinaryOp:
		left, leftErr := buildExpressionString(*e.Left)
		if leftErr != nil {
			return "", leftErr
		}
		right, rightErr := buildExpressionString(*e.Right)
		if rightErr != nil {
			return "", rightErr
		}
		sb.WriteString(left)
		sb.WriteByte(' ')
		switch e.Operator {
		case internal.Add:
			sb.WriteRune('+')
		case internal.Subtract:
			sb.WriteRune('-')
		case internal.Multiply:
			sb.WriteRune('*')
		case internal.Divide:
			sb.WriteRune('/')
		default:
			return "", fmt.Errorf("query builder: unhandled operator: %v", e.Operator)
		}
		sb.WriteByte(' ')
		sb.WriteString(right)
	default:
		return "", fmt.Errorf("query builder: unhandled expression type: %v", e.Type)
	}

	if e.IsWithinParens {
		sb.WriteRune(')')
	}

	return sb.String(), nil
}

func buildScopeString(s queryplanner.Scope) (string, error) {
	var sb strings.Builder

	/*
		To build a scope string I need to handle
		player:measure
		g:measuer
		g:player:measure

		Though maybe I don't really need to worry about g:player:measure
		All that really does is tell us to put that in the game cte and it can only show up in a WHERE.
		Once it is in the CTE, it would operate the same as the player:measure scope. And by the time it gets here
		the predicate it is part of will already be marked as GrainGame, so the whole thing is moved to the CTE anyway
	*/

	switch s.Aggregate {
	case queryplanner.Average:
		sb.WriteString("AVG(")
	case queryplanner.Max:
		sb.WriteString("MAX(")
	case queryplanner.Min:
		sb.WriteString("MIN(")
	// Even if there is no aggregate, we will use SUM
	case queryplanner.UnkownAggregate, queryplanner.Sum:
		sb.WriteString("SUM(")
	default:
		return "", fmt.Errorf("query builder: unhandled aggregate: %v", s.Aggregate)
	}

	switch s.EntityType {
	// we can treat these entities as the same since the resulting SQL should be the same for both
	// it just matters when deciding if to put the scope in a CTE or not
	case queryplanner.PlayerEntity, queryplanner.GamePlayerEntity:
		sb.WriteString("CASE WHEN players.name = ")
		sb.WriteString("'")
		sb.WriteString(s.EntityValue)
		sb.WriteString("'")
		sb.WriteString(" THEN ")
		sb.WriteString(s.Measure)
		sb.WriteString(" ELSE ")
		if s.Aggregate == queryplanner.Average || s.Aggregate == queryplanner.Max || s.Aggregate == queryplanner.Min {
			sb.WriteString("null ")
		} else {
			sb.WriteString("0 ")
		}
		sb.WriteString("END")
	case queryplanner.GameEntity:
		sb.WriteString(s.Measure)
	default:
		return "", fmt.Errorf("query builder: unhandled entity type: %v", s.EntityType)
	}

	sb.WriteRune(')')

	return sb.String(), nil
}

func buildAggregateString(a queryplanner.Aggregate, inner string) (string, error) {
	if inner == "" {
		return "", fmt.Errorf("query builder: aggregate inner cannot be empty")
	}

	var sb strings.Builder

	switch a {
	case queryplanner.Average:
		sb.WriteString("AVG(")
	case queryplanner.Sum:
		sb.WriteString("SUM(")
	case queryplanner.Max:
		sb.WriteString("MAX(")
	case queryplanner.Min:
		sb.WriteString("MIN(")
	default:
		return "", fmt.Errorf("query builder: unhandled aggregate: %v", a)
	}
	sb.WriteString(inner)
	sb.WriteRune(')')

	return sb.String(), nil
}

func buildRequestedMeasuresString(requestedMeasures []string) string {
	var sb strings.Builder

	for i, m := range requestedMeasures {
		sb.WriteString(m)
		if i+1 < len(requestedMeasures) {
			sb.WriteString(", ")
		}
	}

	return sb.String()
}
