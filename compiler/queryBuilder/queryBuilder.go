package querybuilder

import (
	"fmt"
	"pubql/compiler/analyzer"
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

type cte struct {
	sql  string
	name string
}

type filter struct {
	whereString  string
	havingString string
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
	if qb.isAtGameGrain {
		qb.createGameNumberCte()
	}

	filter, err := qb.buildFilter()
	if err != nil {
		return "", err
	}

	selectString, err := buildSelectString(q.Projections)
	if err != nil {
		return "", err
	}

	from, err := qb.buildFrom()

	queryString := qb.buildQuery(filter, selectString, from)

	return queryString, nil
}

func (q *queryBuilder) buildQuery(filter filter, selectString string, fromString string) string {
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
	sb.WriteString(selectString)
	sb.WriteRune('\n')

	sb.WriteString(fromString)
	sb.WriteRune('\n')

	// TODO: This may belong in its own function
	// handle filtering the entitiy in the FOR clause
	if filter.whereString == "" {
		sb.WriteString("WHERE ")
	} else {
		sb.WriteString(filter.whereString)
		sb.WriteString(" AND ")
	}
	switch q.queryPlan.Grain.BaseDimension {
	case analyzer.PlayerDimension:
		sb.WriteString("")
	}
	sb.WriteString(q.queryPlan.Grain.BaseDimensionValue)

	// TODO: Do we need group by or order by or limit?

	return sb.String()
}

func (q *queryBuilder) buildFilter() (filter, error) {
	f := filter{}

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

	sql, err := buildGameNumberCteSql(q.queryPlan.Grain, q.queryPlan.IncludedMeasures)
	if err != nil {
		return err
	}
	cte.sql = sql

	q.ctes = append(q.ctes, cte)

	return nil
}

func (q *queryBuilder) createQualifiedGamesCte(predicate queryplanner.Predicate) error {
	cte := cte{name: qualifiedGamesCteName}

	sql, err := buildQualififedGamesCteSql(predicate, q.queryPlan.Grain, q.queryPlan.IncludedMeasures)
	if err != nil {
		return err
	}
	cte.sql = sql

	q.ctes = append(q.ctes, cte)

	return nil
}

func (q *queryBuilder) buildFrom() (string, error) {
	if len(q.ctes) > 0 {
		cteName := q.ctes[len(q.ctes)-1].name
		return "FROM " + cteName, nil
	}

	return buildFromString(q.queryPlan.Grain)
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
