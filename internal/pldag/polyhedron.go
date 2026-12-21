package pldag

import "slices"

type Polyhedron struct {
	aMatrix SparseMatrix
	bVector []int
}

func NewPolyhedron(aMatrix SparseMatrix, bVector []int) *Polyhedron {
	return &Polyhedron{
		aMatrix: aMatrix,
		bVector: bVector,
	}
}

func (p *Polyhedron) A() SparseMatrix {
	return p.aMatrix
}

func (p *Polyhedron) B() []int {
	return p.bVector
}

func (p *Polyhedron) IsEmpty() bool {
	return p.aMatrix.shape.nrOfRows == 0
}

func (p *Polyhedron) AddEmptyColumn() {
	p.aMatrix.addEmptyColumn()
}

func (p *Polyhedron) Extend(row []int, bias Bias) {
	p.aMatrix.addRow(row)
	p.bVector = append(p.bVector, int(bias))
}

func (p *Polyhedron) Copy() *Polyhedron {
	aMatrix := p.aMatrix.copy()
	bVector := slices.Clone(p.bVector)

	return NewPolyhedron(aMatrix, bVector)
}
