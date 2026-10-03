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

type FilterType int

const (
	FilterHaving FilterType = iota
	FilterWhere
	FilterCte
	FilterMixed
)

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
		isAtGameGrain: q.Grain.GrainLevel == analyzer.GrainGame,
	}
	// this cte must always come first if it is included
	if qb.isAtGameGrain {
		qb.createGameNumberCte()
	}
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

		err := q.createQualifiedGamesCte(pred)
		if err != nil {
			return filter, err
		}
	}

	filter.sql = sb.String()

	// TODO: maybe don't prepend where or having here?
	return filter, nil
}

func (q *queryBuilder) createGameNumberCte() error {
	cte := cte{Name: numberedGamesCteName}

	sql, err := buildGameNumberCteSql(q.queryPlan.Grain, q.queryPlan.IncludedMeasures)
	if err != nil {
		return err
	}
	cte.Sql = sql

	q.ctes = append(q.ctes, cte)

	return nil
}

func (q *queryBuilder) createQualifiedGamesCte(predicate queryplanner.Predicate) error {
	cte := cte{Name: qualifiedGamesCteName}

	sql, err := buildQualififedGamesCteSql(predicate, q.queryPlan.Grain, q.queryPlan.IncludedMeasures)
	if err != nil {
		return err
	}
	cte.Sql = sql

	q.ctes = append(q.ctes, cte)

	return nil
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
