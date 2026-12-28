package glpk

import (
	"slices"

	"github.com/ourstudio-se/puan-sdk-go/internal/weights"
	"github.com/ourstudio-se/puan-sdk-go/lp"
	"github.com/ourstudio-se/puan-sdk-go/puan"
)

const DefaultDirection = "maximize"

const maxObjectivesPerRequest = 70

func newSolveRequestFromQuery(
	query *puan.SolverQuery,
) SolveRequest {
	objective := Objective(query.Weights())

	request := newSolveRequest(
		query.Polyhedron(),
		query.Variables(),
		objective,
	)

	return request
}

func newSolveRequestsFromMultiQuery(
	query *puan.MultiWeightSolverQuery,
) []SolveRequest {
	objectives := toManyObjectives(query.WeightGroups())

	// Solver can time out if it has to solve with too many
	// objectives at once. Chunk them to prevent this.
	chunkedObjectives := slices.Chunk(objectives, maxObjectivesPerRequest)

	var requests []SolveRequest
	for objectiveChunk := range chunkedObjectives {
		request := newSolveRequest(
			query.Polyhedron(),
			query.Variables(),
			objectiveChunk...,
		)
		requests = append(requests, request)
	}

	return requests
}

func toManyObjectives(weightGroups []weights.Weights) []Objective {
	objectives := make([]Objective, len(weightGroups))
	for i, weightGroup := range weightGroups {
		objectives[i] = Objective(weightGroup)
	}

	return objectives
}

func newSolveRequest(
	polyhedron *lp.Polyhedron,
	variableIDs []string,
	objectives ...Objective,
) SolveRequest {
	A := toSparseMatrixPayload(polyhedron.A())
	b := polyhedron.B()
	variables := toBooleanVariables(variableIDs)

	request := SolveRequest{
		Polyhedron: Polyhedron{
			A:         A,
			B:         b,
			Variables: variables,
		},
		Objectives: objectives,
		Direction:  DefaultDirection,
	}

	return request
}
