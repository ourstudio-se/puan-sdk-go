package glpk

import (
	"testing"

	"github.com/ourstudio-se/puan-sdk-go/internal/fake"
	"github.com/ourstudio-se/puan-sdk-go/internal/pldag"
	"github.com/ourstudio-se/puan-sdk-go/internal/weights"
	"github.com/ourstudio-se/puan-sdk-go/puan"
	"github.com/stretchr/testify/assert"
)

func Test_newSolveRequest(t *testing.T) {
	polyhedron := pldag.NewFakePolyhedron()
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
	polyhedron := pldag.NewFakePolyhedron()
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

func Test_newSolveRequestFromMultiQuery(t *testing.T) {
	polyhedron := pldag.NewFakePolyhedron()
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

	got := newSolveRequestFromMultiQuery(query)

	want := SolveRequest{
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
	}
	assert.Equal(t, want, got)
}
