package lp

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_NewSparseMatrixFromDense(t *testing.T) {
	tests := []struct {
		name   string
		matrix [][]int
		want   SparseMatrix
	}{
		{
			name: "single row",
			matrix: [][]int{
				{1, 1},
			},
			want: SparseMatrix{
				rows:    []int{0, 0},
				columns: []int{0, 1},
				values:  []int{1, 1},
				shape:   Shape{1, 2},
			},
		},
		{
			name: "many rows",
			matrix: [][]int{
				{1, 1, 2},
				{1, 1, 0},
			},
			want: SparseMatrix{
				rows:    []int{0, 0, 0, 1, 1},
				columns: []int{0, 1, 2, 0, 1},
				values:  []int{1, 1, 2, 1, 1},
				shape:   Shape{2, 3},
			},
		},
		{
			name:   "nil matrix",
			matrix: nil,
			want:   SparseMatrix{},
		},
		{
			name:   "empty matrix",
			matrix: [][]int{},
			want:   SparseMatrix{},
		},
		{
			name:   "empty rows in matrix",
			matrix: [][]int{{}, {}},
			want: SparseMatrix{
				shape: Shape{2, 0},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewSparseMatrixFromDense(tt.matrix)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_SparseMatrix_AsDense(t *testing.T) {
	sparseMatrix := SparseMatrix{
		rows:    []int{0, 0, 1},
		columns: []int{0, 2, 1},
		values:  []int{1, 2, 3},
		shape:   Shape{2, 3},
	}

	got := sparseMatrix.AsDense()

	want := [][]int{
		{1, 0, 2},
		{0, 3, 0},
	}
	assert.Equal(t, want, got)
}

func Test_SparseMatrix_copy_givenExtendedOriginal_shouldNotChangeCopy(t *testing.T) {
	original := SparseMatrix{
		rows:    []int{0},
		columns: []int{1},
		values:  []int{2},
		shape:   Shape{1, 2},
	}

	sparseMatrixCopy := original.copy()
	original.AddRow([]int{1, 0})

	assert.Equal(
		t,
		SparseMatrix{
			rows:    []int{0},
			columns: []int{1},
			values:  []int{2},
			shape:   Shape{1, 2},
		},
		sparseMatrixCopy,
	)
}

func Test_SparseMatrix_copy_givenExtendedCopy_shouldNotChangeOriginal(t *testing.T) {
	original := SparseMatrix{
		rows:    []int{0},
		columns: []int{1},
		values:  []int{2},
		shape:   Shape{1, 2},
	}

	sparseMatrixCopy := original.copy()
	sparseMatrixCopy.AddRow([]int{1, 0})

	assert.Equal(
		t,
		SparseMatrix{
			rows:    []int{0},
			columns: []int{1},
			values:  []int{2},
			shape:   Shape{1, 2},
		},
		original,
	)
}

func Test_NewSparseMatrix_givenValidEntries_shouldReturnNoError(t *testing.T) {
	_, err := NewSparseMatrix([]int{0, 1}, []int{1, 0}, []int{1, 2}, Shape{2, 2})

	assert.NoError(t, err)
}

func Test_NewSparseMatrix_givenInvalidEntries_shouldReturnError(t *testing.T) {
	tests := []struct {
		name    string
		rows    []int
		columns []int
		values  []int
		shape   Shape
	}{
		{
			name:    "mismatched row length",
			rows:    []int{0, 1},
			columns: []int{0},
			values:  []int{1},
			shape:   Shape{1, 2},
		},
		{
			name:    "mismatched column length",
			rows:    []int{0},
			columns: []int{0, 1},
			values:  []int{1},
			shape:   Shape{1, 2},
		},
		{
			name:    "mismatched value length",
			rows:    []int{0},
			columns: []int{0},
			values:  []int{1, 2},
			shape:   Shape{1, 2},
		},
		{
			name:    "row index outside shape",
			rows:    []int{1},
			columns: []int{0},
			values:  []int{1},
			shape:   Shape{1, 1},
		},
		{
			name:    "column index outside shape",
			rows:    []int{0},
			columns: []int{1},
			values:  []int{1},
			shape:   Shape{1, 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSparseMatrix(tt.rows, tt.columns, tt.values, tt.shape)

			assert.Error(t, err)
		})
	}
}

func Test_allInRange_givenIndicesWithinSize_shouldReturnTrue(t *testing.T) {
	got := allInRange([]int{0, 1, 2}, 3)

	assert.True(t, got)
}

func Test_allInRange_givenIndexEqualToSize_shouldReturnFalse(t *testing.T) {
	got := allInRange([]int{0, 3}, 3)

	assert.False(t, got)
}

func Test_allInRange_givenNegativeIndex_shouldReturnFalse(t *testing.T) {
	got := allInRange([]int{-1, 0}, 3)

	assert.False(t, got)
}

func Test_NewShape_givenNonNegativeCounts_shouldReturnNoError(t *testing.T) {
	_, err := NewShape(0, 2)
	assert.NoError(t, err)
}

func Test_NewShape_givenNegativeRows_shouldReturnError(t *testing.T) {
	_, err := NewShape(-1, 2)
	assert.Error(t, err)
}

func Test_SparseMatrix_AddRow(t *testing.T) {
	tests := []struct {
		name         string
		sparseMatrix SparseMatrix
		row          []int
		want         SparseMatrix
	}{
		{
			name:         "empty row to empty matrix",
			sparseMatrix: SparseMatrix{},
			row:          []int{},
			want: SparseMatrix{
				shape: Shape{1, 0},
			},
		},
		{
			name:         "zero row to empty matrix",
			sparseMatrix: SparseMatrix{},
			row:          []int{0, 0},
			want: SparseMatrix{
				shape: Shape{1, 2},
			},
		},
		{
			name:         "row with positive and negative values to empty matrix",
			sparseMatrix: SparseMatrix{},
			row:          []int{1, 0, -2},
			want: SparseMatrix{
				rows:    []int{0, 0},
				columns: []int{0, 2},
				values:  []int{1, -2},
				shape:   Shape{1, 3},
			},
		},
		{
			name: "row to matrix with rows",
			sparseMatrix: SparseMatrix{
				rows:    []int{0},
				columns: []int{1},
				values:  []int{3},
				shape:   Shape{1, 2},
			},
			row: []int{4, 0},
			want: SparseMatrix{
				rows:    []int{0, 1},
				columns: []int{1, 0},
				values:  []int{3, 4},
				shape:   Shape{2, 2},
			},
		},
		{
			name: "row shorter than number of columns, should not change column count",
			sparseMatrix: SparseMatrix{
				shape: Shape{0, 3},
			},
			row: []int{5},
			want: SparseMatrix{
				rows:    []int{0},
				columns: []int{0},
				values:  []int{5},
				shape:   Shape{1, 3},
			},
		},
		{
			name: "row longer than number of columns, should change column count",
			sparseMatrix: SparseMatrix{
				rows:    []int{0},
				columns: []int{0},
				values:  []int{1},
				shape:   Shape{1, 1},
			},
			row: []int{0, 0, 6},
			want: SparseMatrix{
				rows:    []int{0, 1},
				columns: []int{0, 2},
				values:  []int{1, 6},
				shape:   Shape{2, 3},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sparseMatrix := tt.sparseMatrix

			sparseMatrix.AddRow(tt.row)

			assert.Equal(t, tt.want, sparseMatrix)
		})
	}
}
