package pldag

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_newShapeFromDenseMatrix(t *testing.T) {
	tests := []struct {
		name   string
		matrix [][]int
		want   Shape
	}{
		{
			name: "populated matrix",
			matrix: [][]int{
				{1, 1},
			},
			want: Shape{1, 2},
		},
		{
			name:   "nil matrix",
			matrix: nil,
			want:   Shape{},
		},
		{
			name:   "empty matrix",
			matrix: [][]int{},
			want:   Shape{},
		},
		{
			name:   "empty rows in matrix",
			matrix: [][]int{{}, {}},
			want:   Shape{2, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newShapeFromDenseMatrix(tt.matrix)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewSparseMatrixFromDense(t *testing.T) {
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewSparseMatrixFromDense(tt.matrix)
			assert.Equal(t, tt.want, got)
		})
	}
}
