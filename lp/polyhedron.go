// Package lp holds the linear program form of a ruleset: A*x <= b over
// binary variables.
package lp

import (
	"slices"

	"github.com/go-errors/errors"

	"github.com/ourstudio-se/puan-sdk-go/puanerror"
)

type Polyhedron struct {
	aMatrix SparseMatrix
	bVector []int
}

func NewPolyhedron(aMatrix SparseMatrix, bVector []int) (*Polyhedron, error) {
	oneBiasPerRow := len(bVector) == aMatrix.shape.nrOfRows
	if !oneBiasPerRow {
		return nil, errors.Errorf(
			"%w: b vector must have one bias per row in the A matrix",
			puanerror.InvalidArgument,
		)
	}

	return &Polyhedron{
		aMatrix: aMatrix,
		bVector: bVector,
	}, nil
}

func (p *Polyhedron) A() SparseMatrix {
	return p.aMatrix
}

func (p *Polyhedron) B() []int {
	return p.bVector
}

func (p *Polyhedron) AddEmptyColumn() {
	p.aMatrix.addEmptyColumn()
}

func (p *Polyhedron) Extend(row []int, bias int) {
	p.aMatrix.AddRow(row)
	p.bVector = append(p.bVector, bias)
}

func (p *Polyhedron) Copy() *Polyhedron {
	aMatrix := p.aMatrix.copy()
	bVector := slices.Clone(p.bVector)

	return &Polyhedron{
		aMatrix: aMatrix,
		bVector: bVector,
	}
}
