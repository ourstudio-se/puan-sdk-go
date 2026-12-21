package pldag

import (
	"github.com/go-faker/faker/v4/pkg/interfaces"
	"github.com/go-faker/faker/v4/pkg/options"
	"github.com/ourstudio-se/puan-sdk-go/internal/fake"
)

func NewFakeSparseMatrix() SparseMatrix {
	matrix := fake.New[[][]int](
		func(oo *options.Options) {
			oo.RandomIntegerBoundary = &interfaces.RandomIntegerBoundary{
				Start: -3,
				End:   3,
			}
		},
	)

	return NewSparseMatrixFromDense(matrix)
}

func NewFakePolyhedron() *Polyhedron {
	aMatrix := NewFakeSparseMatrix()
	bVector := fake.New[[]int](
		func(oo *options.Options) {
			oo.RandomMinSliceSize = aMatrix.shape.nrOfRows
			oo.RandomMaxSliceSize = aMatrix.shape.nrOfRows
		},
	)

	return &Polyhedron{
		aMatrix: aMatrix,
		bVector: bVector,
	}
}
