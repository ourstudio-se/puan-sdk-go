package pldag

type Polyhedron struct {
	aMatrix [][]int
	bVector []int
}

func NewPolyhedron(aMatrix [][]int, bVector []int) *Polyhedron {
	return &Polyhedron{
		aMatrix: aMatrix,
		bVector: bVector,
	}
}

func (p *Polyhedron) A() [][]int {
	return p.aMatrix
}

func (p *Polyhedron) B() []int {
	return p.bVector
}

func (p *Polyhedron) IsEmpty() bool {
	return len(p.aMatrix) == 0
}

func (p *Polyhedron) AddEmptyColumn() {
	for i := range p.aMatrix {
		p.aMatrix[i] = append(p.aMatrix[i], 0)
	}
}

func (p *Polyhedron) Extend(row []int, bias Bias) {
	p.aMatrix = append(p.aMatrix, row)
	p.bVector = append(p.bVector, int(bias))
}

func (p *Polyhedron) SparseMatrix() SparseMatrix {
	return NewSparseMatrixFromDense(p.aMatrix)
}
