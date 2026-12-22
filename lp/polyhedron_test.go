package lp

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_AddEmptyColumn_shouldIncrementNrOfColumns(t *testing.T) {
	polyhedron := Polyhedron{
		aMatrix: SparseMatrix{
			rows:    []int{0, 0},
			columns: []int{0, 1},
			values:  []int{1, 1},
			shape:   Shape{1, 2},
		},
	}

	polyhedron.AddEmptyColumn()

	want := SparseMatrix{
		rows:    []int{0, 0},
		columns: []int{0, 1},
		values:  []int{1, 1},
		shape:   Shape{1, 3},
	}
	assert.Equal(t, want, polyhedron.aMatrix)
}

func Test_Extend_extendToPopulatedPolyhedron(t *testing.T) {
	row := []int{0, 0, 1}
	b := 1

	polyhedron := Polyhedron{
		aMatrix: SparseMatrix{
			rows:    []int{0, 0},
			columns: []int{0, 1},
			values:  []int{1, 1},
			shape:   Shape{1, 3},
		},
		bVector: []int{1},
	}

	polyhedron.Extend(row, b)

	want := SparseMatrix{
		rows:    []int{0, 0, 1},
		columns: []int{0, 1, 2},
		values:  []int{1, 1, 1},
		shape:   Shape{2, 3},
	}
	assert.Equal(t, want, polyhedron.aMatrix)
	assert.Equal(t, []int{1, 1}, polyhedron.bVector)
}

func Test_Extend_extendToEmptyPolyhedron(t *testing.T) {
	row := []int{0, 1}
	b := 1

	polyhedron := Polyhedron{}

	polyhedron.Extend(row, b)

	want := SparseMatrix{
		rows:    []int{0},
		columns: []int{1},
		values:  []int{1},
		shape:   Shape{1, 2},
	}
	assert.Equal(t, want, polyhedron.aMatrix)
	assert.Equal(t, []int{1}, polyhedron.bVector)
}

func Test_Polyhedron_Copy_givenExtendedOriginal_shouldNotChangeCopy(t *testing.T) {
	original := Polyhedron{
		bVector: []int{2},
	}

	polyhedronCopy := original.Copy()
	original.Extend([]int{0, 1}, 2)

	assert.Equal(
		t,
		Polyhedron{
			bVector: []int{2},
		},
		*polyhedronCopy,
	)
}

func Test_Polyhedron_Copy_givenExtendedCopy_shouldNotChangeOriginal(t *testing.T) {
	original := Polyhedron{
		bVector: []int{2},
	}

	polyhedronCopy := original.Copy()
	polyhedronCopy.Extend([]int{0, 1}, 2)

	assert.Equal(
		t,
		Polyhedron{
			bVector: []int{2},
		},
		original,
	)
}

func Test_NewPolyhedron_givenOneBiasPerRow_shouldReturnNoError(t *testing.T) {
	aMatrix := SparseMatrix{shape: Shape{2, 1}}

	_, err := NewPolyhedron(aMatrix, []int{1, 2})

	assert.NoError(t, err)
}

func Test_NewPolyhedron_givenFewerBiasesThanRows_shouldReturnError(t *testing.T) {
	aMatrix := SparseMatrix{shape: Shape{2, 1}}

	_, err := NewPolyhedron(aMatrix, []int{1})

	assert.Error(t, err)
}
