package pldag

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
	b := Bias(1)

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
	b := Bias(1)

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

func Test_Polyhedron_Copy_changingOriginalShouldNotChangeCopy(t *testing.T) {
	original := Polyhedron{
		aMatrix: SparseMatrix{
			rows:    []int{0},
			columns: []int{1},
			values:  []int{2},
			shape:   Shape{1, 2},
		},
		bVector: []int{2},
	}

	copy := original.Copy()
	original.Extend([]int{1, 0}, Bias(1))

	want := Polyhedron{
		aMatrix: SparseMatrix{
			rows:    []int{0},
			columns: []int{1},
			values:  []int{2},
			shape:   Shape{1, 2},
		},
		bVector: []int{2},
	}
	assert.Equal(t, want, *copy)
}

func Test_Polyhedron_Copy_changingCopyShouldNotChangeOriginal(t *testing.T) {
	original := Polyhedron{
		aMatrix: SparseMatrix{
			rows:    []int{0},
			columns: []int{1},
			values:  []int{2},
			shape:   Shape{1, 2},
		},
		bVector: []int{2},
	}

	copy := original.Copy()
	copy.Extend([]int{1, 0}, Bias(1))

	want := Polyhedron{
		aMatrix: SparseMatrix{
			rows:    []int{0},
			columns: []int{1},
			values:  []int{2},
			shape:   Shape{1, 2},
		},
		bVector: []int{2},
	}
	assert.Equal(t, want, original)
}

func TestNewPolyhedron_givenOneBiasPerRow_shouldReturnNoError(t *testing.T) {
	aMatrix := SparseMatrix{shape: Shape{2, 1}}

	_, err := NewPolyhedron(aMatrix, []int{1, 2})

	assert.NoError(t, err)
}

func TestNewPolyhedron_givenFewerBiasesThanRows_shouldReturnError(t *testing.T) {
	aMatrix := SparseMatrix{shape: Shape{2, 1}}

	_, err := NewPolyhedron(aMatrix, []int{1})

	assert.Error(t, err)
}
