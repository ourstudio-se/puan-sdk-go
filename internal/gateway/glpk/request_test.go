package glpk

import (
	"testing"

	"github.com/ourstudio-se/puan-sdk-go/internal/fake"
	"github.com/ourstudio-se/puan-sdk-go/internal/weights"
	"github.com/ourstudio-se/puan-sdk-go/puan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_newSolveRequest(t *testing.T) {
	polyhedron := fake.NewPolyhedron()
	variableIDs := []string{"x", "y"}
	objectives := fake.New[[]Objective]()

	got := newSolveRequest(polyhedron, variableIDs, objectives...)

	want := SolveRequest{
		Polyhedron: Polyhedron{
			A: toSparseMatrixPayload(polyhedron.A()),
			B: polyhedron.B(),
			Variables: []Variable{
				{ID: "x", Bound: [2]int{0, 1}},
				{ID: "y", Bound: [2]int{0, 1}},
			},
		},
		Objectives: objectives,
		Direction:  DefaultDirection,
	}
	assert.Equal(t, want, got)
}

func Test_newSolveRequestFromQuery_givenQuery_shouldReturnSolveRequest(t *testing.T) {
	polyhedron := fake.NewPolyhedron()
	variableIDs := []string{"x", "y"}
	objective := map[string]int{"x": 2, "y": 4}

	query := puan.NewSolverQuery(polyhedron, variableIDs, objective)

	got := newSolveRequestFromQuery(query)

	want := SolveRequest{
		Polyhedron: Polyhedron{
			A: toSparseMatrixPayload(polyhedron.A()),
			B: polyhedron.B(),
			Variables: []Variable{
				{
					ID:    "x",
					Bound: [2]int{0, 1},
				},
				{
					ID:    "y",
					Bound: [2]int{0, 1},
				},
			},
		},
		Objectives: []Objective{objective},
		Direction:  DefaultDirection,
	}
	assert.Equal(t, want, got)
}

func Test_newSolveRequestsFromMultiQuery(t *testing.T) {
	polyhedron := fake.NewPolyhedron()
	variableIDs := []string{"x", "y"}
	queryWeights := []weights.Weights{
		{"x": 3, "y": 4},
		{"x": 1, "y": 2},
	}

	query := puan.NewMultiWeightSolverQuery(
		polyhedron,
		variableIDs,
		queryWeights,
	)

	got := newSolveRequestsFromMultiQuery(query)

	want := []SolveRequest{
		{
			Polyhedron: Polyhedron{
				A: toSparseMatrixPayload(polyhedron.A()),
				B: polyhedron.B(),
				Variables: []Variable{
					{ID: "x", Bound: [2]int{0, 1}},
					{ID: "y", Bound: [2]int{0, 1}},
				},
			},
			Objectives: []Objective{
				{"x": 3, "y": 4},
				{"x": 1, "y": 2},
			},
			Direction: DefaultDirection,
		},
	}
	assert.Equal(t, want, got)
}

func Test_newSolveRequestsFromMultiQuery_givenTooManyObjectives_shouldChunk(t *testing.T) {
	weightGroups := make([]weights.Weights, maxObjectivesPerRequest+1)
	query := puan.NewMultiWeightSolverQuery(
		fake.NewPolyhedron(),
		fake.New[[]string](),
		weightGroups,
	)

	payloads := newSolveRequestsFromMultiQuery(query)

	require.Len(t, payloads, 2)
	assert.Len(t, payloads[0].Objectives, maxObjectivesPerRequest)
	assert.Len(t, payloads[1].Objectives, 1)
}
