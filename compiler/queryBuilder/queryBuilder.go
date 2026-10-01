package querybuilder

import (
	"fmt"
	"pubql/compiler/analyzer"
	"pubql/compiler/internal"
	queryplanner "pubql/compiler/queryPlanner"
	"strings"
)

/*
For query building, there are just a couple things to get right, and then this is pretty simple.
1. The order. We need to make sure to process things in the right order
2. Scopes. Scopes introduce the need for certain CTEs and conditionals in the SELECT in certain situations

We need to handle predicates first. This will set up a qualifying_games CTE that will be used in joins later on.
Then we use the grain to set up the joins. Joins will have to be set in either the CTE or in the base SELECT.
*/

const (
	numberedGamesCteName  = "numbered_games"
	qualifiedGamesCteName = "qualified_games"
)

type FilterType int

const (
	FilterHaving FilterType = iota
	FilterWhere
	FilterCte
	FilterMixed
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

type cte struct {
	Sql  string
	Name string
}

type filter struct {
	filterType FilterType
	sql        string
	cte        cte
}

type queryBuilder struct {
	queryPlan queryplanner.QueryPlan
	// if a cte is present, that is where we source our games
	ctes          []cte
	isAtGameGrain bool
}

func BuildQuery(q queryplanner.QueryPlan) {
	qb := queryBuilder{
		queryPlan:     q,
		isAtGameGrain: determineIsAtGameGrain(q.Grain),
	}
	// this cte must always come first if it is included
	if qb.isAtGameGrain {
		qb.createGameNumberCte()
	}
}

func determineIsAtGameGrain(g analyzer.Grain) bool {
	if g.GrainLevel == analyzer.GrainGame {
		return true
	}
	return false
}

func (q *queryBuilder) createGameNumberCte() {
	cte := cte{Name: numberedGamesCteName}
	// TODO: do something with this error
	cte.Sql, _ = buildGameNumberCteSql(q.queryPlan.Grain)
	q.ctes = append(q.ctes, cte)
}

func buildGameNumberCteSql(g analyzer.Grain) (string, error) {
	var sb strings.Builder

	sb.WriteString("WITH ")
	sb.WriteString(numberedGamesCteName)
	sb.WriteString(` as (
    SELECT 
        games.id as game_id,
        games.played_at,
        games.team_id,
        DENSE_RANK() OVER (
           ORDER BY
               games.played_at NULLS FIRST,
               games.team_sort_order,
               games.id      
        ) as game_number`)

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
	sb.WriteString("\nORDER BY game_number\n)")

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

/*
Builds the filter strings needed for the query.
Returns whereString, then havingString
*/
func (q *queryBuilder) buildFilter() (filter, error) {
	var sb strings.Builder
	filter := filter{}

	/*
		If the predicate is mixed, then we always have a CTE and the base, so first we split it into those two groups.
		If the predicate grain is game and the statement grain is not, then eveything goes into a CTE.
		If the statement grain is GrainStat then everything goes into the WHERE, otherwise it goes into the HAVING.
		Everything goes into the HAVING in the CTE
	*/

	var base *queryplanner.Predicate = nil
	var cte *queryplanner.Predicate = nil

	if !q.isAtGameGrain && q.queryPlan.Predicate.GrainLevel == analyzer.GrainMixed {
		c, b, err := splitPredicate(q.queryPlan.Predicate)
		if err != nil {
			return filter, err
		}
		cte = c
		base = b
	}

	// no cte needed
	if q.queryPlan.Grain.GrainLevel == q.queryPlan.Predicate.GrainLevel || base != nil {
		// We use WHERE
		if q.queryPlan.Grain.GrainLevel == analyzer.GrainStat {
			if base != nil {
				filter.filterType = FilterMixed
			} else {
				filter.filterType = FilterWhere
			}
			sb.WriteString("WHERE ")
		} else { // We use HAVING
			if base != nil {
				filter.filterType = FilterMixed
			} else {
				filter.filterType = FilterHaving
			}
			sb.WriteString("HAVING ")
		}
		var pred queryplanner.Predicate
		if base != nil {
			pred = *base
		} else {
			pred = q.queryPlan.Predicate
		}
		predicateString, err := buildPredicateString(pred)
		if err != nil {
			return filter, err
		}

		sb.WriteString(predicateString)
	} else { // we need a cte
		var pred queryplanner.Predicate
		if cte != nil {
			filter.filterType = FilterMixed
			pred = *cte
		} else {
			filter.filterType = FilterCte
			pred = q.queryPlan.Predicate
		}

		qgCte, err := buildQualififedGamesCte(pred)
		if err != nil {
			return filter, err
		}

		q.ctes = append(q.ctes, qgCte)
	}

	filter.sql = sb.String()

	// TODO: maybe don't prepend where or having here?
	return filter, nil
}

func buildQualififedGamesCte(p queryplanner.Predicate) (cte, error) {
	cte := cte{Name: qualifiedGamesCteName}

	var sb strings.Builder
	sb.WriteString("WITH ")
	sb.WriteString(qualifiedGamesCteName)
	sb.WriteString(" as (")
	// TODO: Write select and joins

	sb.WriteString("HAVING ")
	predString, err := buildPredicateString(p)
	if err != nil {
		return cte, err
	}
	sb.WriteString(predString)

	sb.WriteRune(')')

	return cte, nil
}

func splitPredicate(p queryplanner.Predicate) (*queryplanner.Predicate, *queryplanner.Predicate, error) {
	switch p.GrainLevel {
	case analyzer.GrainMixed:
		// only a LOGICAL AND predicate can be mixed
		if p.Type != queryplanner.PredLogical || p.LogicalOperator != queryplanner.LogicalAnd {
			return nil, nil, fmt.Errorf("query builder: Invalid state reached! Expected predicate with mixed grain to be logical and but got Type: %v and Logical Operator: %v", p.Type, p.LogicalOperator)
		}

		var cte *queryplanner.Predicate = nil
		var base *queryplanner.Predicate = nil

		leftCte, leftBase, leftErr := splitPredicate(*p.LeftPred)
		if leftErr != nil {
			return nil, nil, leftErr
		}
		rightCte, rightBase, rightErr := splitPredicate(*p.RightPred)
		if rightErr != nil {
			return nil, nil, rightErr
		}

		if leftCte != nil && rightCte != nil {
			cte = &queryplanner.Predicate{
				Type:            queryplanner.PredLogical,
				LogicalOperator: queryplanner.LogicalAnd,
				GrainLevel:      analyzer.GrainGame,
				LeftPred:        leftCte,
				RightPred:       rightCte,
			}
		} else if leftCte != nil {
			cte = leftCte
		} else if rightCte != nil {
			cte = rightCte
		}

		if leftBase != nil && rightBase != nil {
			base = &queryplanner.Predicate{
				Type:            queryplanner.PredLogical,
				LogicalOperator: queryplanner.LogicalAnd,
				// TODO: Should this be the statment grain level explicitly
				GrainLevel: leftBase.GrainLevel,
				LeftPred:   leftBase,
				RightPred:  rightBase,
			}
		} else if leftBase != nil {
			base = leftBase
		} else if rightBase != nil {
			base = rightBase
		}

		return cte, base, nil
	case analyzer.GrainGame:
		// cte
		return &p, nil, nil
	case analyzer.GrainSummary, analyzer.GrainStat, analyzer.GrainAgnostic:
		// base
		return nil, &p, nil
	default:
		return nil, nil, fmt.Errorf("query builder: unhandled grain level: %v", p.GrainLevel)
	}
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
		if s.Aggregate == queryplanner.Average {
			sb.WriteString("null ")
		} else {
			sb.WriteString("0 ")
		}
		sb.WriteString("END")
	case queryplanner.GameEntity:
		sb.WriteString(s.Measure)
	}

	sb.WriteRune(')')

	return sb.String(), nil
}

func buildAggregateString(a queryplanner.Aggregate, inner string) (string, error) {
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

func buildSelectString(projections []queryplanner.Projection) (string, error) {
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
			exprString, err := buildExpressionString(p.Expression)
			if err != nil {
				return "", err
			}
			sb.WriteString(exprString)
		case queryplanner.ProjPred:
			predString, err := buildPredicateString(p.Predicate)
			if err != nil {
				return "", err
			}
			sb.WriteString(predString)
		case queryplanner.ProjScope:
			scopeString, err := buildScopeString(p.Scope)
			if err != nil {
				return "", err
			}
			sb.WriteString(scopeString)
		default:
			return "", fmt.Errorf("query builder: unhandled projection type: %v", p.Type)
		}
		if i != pLen {
			sb.WriteString(", ")
		}
	}

	return sb.String(), nil
}
