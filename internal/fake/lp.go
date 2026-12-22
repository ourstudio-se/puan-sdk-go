package fake

import (
	"github.com/go-faker/faker/v4/pkg/interfaces"
	"github.com/go-faker/faker/v4/pkg/options"

	"github.com/ourstudio-se/puan-sdk-go/lp"
)

func NewSparseMatrix() lp.SparseMatrix {
	matrix := New[[][]int](
		func(oo *options.Options) {
			oo.RandomIntegerBoundary = &interfaces.RandomIntegerBoundary{
				Start: -3,
				End:   3,
			}
		},
	)

	return lp.NewSparseMatrixFromDense(matrix)
}

func NewPolyhedron() *lp.Polyhedron {
	aMatrix := NewSparseMatrix()
	nrOfRows := aMatrix.Shape().NrOfRows()
	bVector := New[[]int](
		func(oo *options.Options) {
			oo.RandomMinSliceSize = nrOfRows
			oo.RandomMaxSliceSize = nrOfRows
		},
	)

	polyhedron, err := lp.NewPolyhedron(aMatrix, bVector)
	if err != nil {
		panic(err)
	}

	return polyhedron
}
