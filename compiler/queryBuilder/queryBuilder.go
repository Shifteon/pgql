package querybuilder

import (
	"fmt"
	"grainql/compiler/analyzer"
	queryplanner "grainql/compiler/queryPlanner"
	"slices"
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

type cte struct {
	sql  string
	name string
}

type filter struct {
	whereString  string
	havingString string
	isEmpty      bool
}

type queryBuilder struct {
	queryPlan queryplanner.QueryPlan
	// if a cte is present, that is where we source our games
	ctes          []cte
	isAtGameGrain bool
}

func BuildQuery(q queryplanner.QueryPlan) (string, error) {
	/*
		So building a query should not be too hard. I just have to piece everything together in the right order.
		I start with anything that would create a CTE because if we have a cte that is what everything else will
		use in their from and such. So I have the game number CTE. Then I do the filters because these have a chance
		of creating a CTE and if they do I need to use it later on. After the filter I have all of the CTEs so I need
		to start building the real body of the query. I can probably just do this in normal SQL written order.
		First get the SELECT, then get the FROM along with any joins. Then I will get the WHERE if needed, then the
		GROUP BY, then the HAVING, then the ORDER BY. I do not have support for limit right now.
	*/

	qb := queryBuilder{
		queryPlan:     q,
		isAtGameGrain: q.Grain.GrainLevel == analyzer.GrainGame,
	}
	// this cte must always come first if it is included
	if slices.Contains(q.Grain.Refinements, analyzer.GameDimension) {
		if err := qb.createGameNumberCte(); err != nil {
			return "", err
		}
	}

	var filter filter
	if q.Predicate.GrainLevel != 0 {
		var err error
		filter, err = qb.buildFilter()
		if err != nil {
			return "", err
		}
	}

	selectString, err := buildSelectString(q.Projections)
	if err != nil {
		return "", err
	}

	from, err := qb.buildFrom(qb.queryPlan.Grain)
	if err != nil {
		return "", err
	}

	queryString, queryErr := qb.buildQuery(filter, selectString, from)
	if queryErr != nil {
		return "", queryErr
	}

	return queryString, nil
}

func (q *queryBuilder) buildQuery(filter filter, selectString string, fromString string) (string, error) {
	var sb strings.Builder
	if len(q.ctes) > 0 {
		sb.WriteString("WITH ")
		for i, cte := range q.ctes {
			sb.WriteString(cte.sql)
			if i < len(q.ctes)-1 {
				sb.WriteRune(',')
			}
			sb.WriteRune('\n')
		}
	}
	// TODO: Consider moving BY dimension projections into queryPlanner as a ProjDimension type
	if dimCols := buildDimensionSelectColumns(q.queryPlan.Grain.Refinements); dimCols != "" {
		sb.WriteString("SELECT ")
		sb.WriteString(dimCols)
		sb.WriteString(", ")
		sb.WriteString(strings.TrimPrefix(selectString, "SELECT "))
	} else {
		sb.WriteString(selectString)
	}
	sb.WriteRune('\n')

	sb.WriteString(fromString)
	sb.WriteRune('\n')

	sb.WriteString("WHERE ")
	switch q.queryPlan.Grain.BaseDimension {
	case analyzer.PlayerDimension:
		sb.WriteString("players.name = '")
		sb.WriteString(q.queryPlan.Grain.BaseDimensionValue)
		sb.WriteString("'")
	case analyzer.TeamDimension:
		sb.WriteString("teams.name = '")
		sb.WriteString(teamIdToFullTeam[q.queryPlan.Grain.BaseDimensionValue])
		sb.WriteString("'")
	default:
		return "", fmt.Errorf("query builder: Unsupported base dimension: %v", q.queryPlan.Grain.BaseDimension)
	}
	if filter.whereString != "" {
		sb.WriteString(" AND (")
		sb.WriteString(strings.TrimPrefix(filter.whereString, "WHERE "))
		sb.WriteRune(')')
	}

	// if it is not grain stat it is at an aggregate grain and we need a group by
	if q.queryPlan.Grain.GrainLevel != analyzer.GrainStat {
		sb.WriteString("\nGROUP BY ")
		switch q.queryPlan.Grain.BaseDimension {
		case analyzer.PlayerDimension:
			sb.WriteString("players.name")
		case analyzer.TeamDimension:
			sb.WriteString("teams.name")
		default:
			return "", fmt.Errorf("query builder: Unsupported base dimension: %v", q.queryPlan.Grain.BaseDimension)
		}
		for _, refinement := range q.queryPlan.Grain.Refinements {
			switch refinement {
			case analyzer.GameDimension:
				sb.WriteString(", games.id, numbered_games.game_number")
			case analyzer.PlayerDimension:
				sb.WriteString(", players.name")
			case analyzer.TeamDimension:
				sb.WriteString(", teams.name")
			}
		}
	}

	if filter.havingString != "" {
		sb.WriteRune('\n')
		sb.WriteString(filter.havingString)
	}

	if slices.Contains(q.queryPlan.Grain.Refinements, analyzer.GameDimension) {
		sb.WriteString("\nORDER BY numbered_games.game_number")
	}

	// TODO: Do we need or order by or limit?

	return sb.String(), nil
}

func buildDimensionSelectColumns(refinements []analyzer.Dimension) string {
	var cols []string
	for _, r := range refinements {
		switch r {
		case analyzer.PlayerDimension:
			cols = append(cols, "players.name as player")
		case analyzer.TeamDimension:
			cols = append(cols, "teams.name as team")
		case analyzer.GameDimension:
			cols = append(cols, "numbered_games.game_number")
		}
	}
	return strings.Join(cols, ", ")
}

func (q *queryBuilder) buildFilter() (filter, error) {
	f := filter{}
	// if both are nil then there is nothing in the predicate
	if q.queryPlan.Predicate.LeftExpr == nil && q.queryPlan.Predicate.LeftPred == nil {
		f.isEmpty = true
		return f, nil
	}

	// Game-grain queries aggregate per game, so all filters go in HAVING
	if q.isAtGameGrain {
		having, err := buildClauseFilter("HAVING ", q.queryPlan.Predicate)
		if err != nil {
			return f, err
		}
		f.havingString = having
		return f, nil
	}

	// Route game-scoped predicates to a CTE and keep any remaining predicate for the main query
	var basePred *queryplanner.Predicate
	switch q.queryPlan.Predicate.GrainLevel {
	case analyzer.GrainGame:
		if err := q.createQualifiedGamesCte(q.queryPlan.Predicate); err != nil {
			return f, err
		}
		return f, nil
	case analyzer.GrainMixed:
		cte, base, err := splitPredicate(q.queryPlan.Predicate)
		if err != nil {
			return f, err
		}
		if err := q.createQualifiedGamesCte(*cte); err != nil {
			return f, err
		}
		basePred = base
	case analyzer.GrainSummary, analyzer.GrainStat, analyzer.GrainAgnostic:
		pred := q.queryPlan.Predicate
		// Just set this to pred for the main query since there was no split
		basePred = &pred
	default:
		return f, fmt.Errorf("query builder: unhandled grain level: %v", q.queryPlan.Predicate.GrainLevel)
	}

	if basePred == nil {
		return f, nil
	}

	// Place the main query filter in HAVING (aggregated) or WHERE (row-level)
	switch q.queryPlan.Grain.GrainLevel {
	case analyzer.GrainSummary:
		having, err := buildClauseFilter("HAVING ", *basePred)
		if err != nil {
			return f, err
		}
		f.havingString = having
	case analyzer.GrainStat:
		where, err := buildClauseFilter("WHERE ", *basePred)
		if err != nil {
			return f, err
		}
		f.whereString = where
	default:
		return f, fmt.Errorf("query builder: unhandled grain level: %v", q.queryPlan.Grain.GrainLevel)
	}

	return f, nil
}

func buildClauseFilter(prefix string, pred queryplanner.Predicate) (string, error) {
	predString, err := buildPredicateString(pred)
	if err != nil {
		return "", err
	}
	return prefix + predString, nil
}

func (q *queryBuilder) createGameNumberCte() error {
	cte := cte{name: numberedGamesCteName}

	g := q.queryPlan.Grain
	// all ctes operate at the game grain
	if !slices.Contains(g.Refinements, analyzer.GameDimension) {
		g.Refinements = append(g.Refinements, analyzer.GameDimension)
	}

	fromString, fromStringErr := buildFromString(g, q.queryPlan.HasPlayerScope)
	if fromStringErr != nil {
		return fromStringErr
	}

	var sb strings.Builder

	sb.WriteString(numberedGamesCteName)
	sb.WriteString(" as (SELECT games.id as game_id, games.played_at, games.team_id, DENSE_RANK() OVER(ORDER BY games.played_at NULLS FIRST, games.team_sort_order, games.id) as game_number")

	body, bodyErr := buildCteBody(g, nil, fromString, true)
	if bodyErr != nil {
		return bodyErr
	}
	sb.WriteString(body)
	sb.WriteString("\nGROUP BY games.id")

	sb.WriteRune(')')

	cte.sql = sb.String()

	q.ctes = append(q.ctes, cte)

	return nil
}

func (q *queryBuilder) createQualifiedGamesCte(predicate queryplanner.Predicate) error {
	cte := cte{name: qualifiedGamesCteName}

	g := q.queryPlan.Grain
	// all ctes operate at the game grain
	if !slices.Contains(g.Refinements, analyzer.GameDimension) {
		g.Refinements = append(g.Refinements, analyzer.GameDimension)
	}

	fromString, fromStringErr := buildFromString(g, q.queryPlan.HasPlayerScope)
	if fromStringErr != nil {
		return fromStringErr
	}

	var sb strings.Builder
	sb.WriteString(qualifiedGamesCteName)
	sb.WriteString(" as (SELECT games.id as game_id")

	body, bodyErr := buildCteBody(g, nil, fromString, true)
	if bodyErr != nil {
		return bodyErr
	}
	sb.WriteString(body)

	sb.WriteString("\nGROUP BY games.id")

	sb.WriteString("\nHAVING ")
	predString, err := buildPredicateString(predicate)
	if err != nil {
		return err
	}
	sb.WriteString(predString)

	sb.WriteRune(')')

	cte.sql = sb.String()

	q.ctes = append(q.ctes, cte)

	return nil
}

func (q *queryBuilder) buildFrom(grain analyzer.Grain) (string, error) {
	fromString, err := buildFromString(grain, q.queryPlan.HasPlayerScope)
	if err != nil {
		return "", err
	}

	if len(q.ctes) == 0 {
		return fromString, nil
	}

	var sb strings.Builder
	sb.WriteString(fromString)
	for _, cte := range q.ctes {
		sb.WriteString("INNER JOIN ")
		sb.WriteString(cte.name)
		sb.WriteString(" ON game_player_stats.game_id = ")
		sb.WriteString(cte.name)
		sb.WriteString(".game_id ")
	}

	return sb.String(), nil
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
