package pldag

import "slices"

type SparseMatrix struct {
	rows    []int
	columns []int
	values  []int
	shape   Shape
}

type Shape struct {
	nrOfRows, nrOfColumns int
}

func NewSparseMatrix(rows, columns, values []int, shape Shape) SparseMatrix {
	return SparseMatrix{
		rows:    rows,
		columns: columns,
		values:  values,
		shape:   shape,
	}
}

func NewSparseMatrixFromDense(matrix [][]int) SparseMatrix {
	sparseMatrix := SparseMatrix{}
	for _, row := range matrix {
		sparseMatrix.addRow(row)
	}

	return sparseMatrix
}

func (s *SparseMatrix) addRow(row []int) {
	rowIndex := s.shape.nrOfRows
	for columnIndex, value := range row {
		isZero := value == 0
		if isZero {
			continue
		}

		s.rows = append(s.rows, rowIndex)
		s.columns = append(s.columns, columnIndex)
		s.values = append(s.values, value)
	}

	s.shape.nrOfRows++
	s.shape.nrOfColumns = max(s.shape.nrOfColumns, len(row))
}

func (s *SparseMatrix) addEmptyColumn() {
	s.shape.nrOfColumns++
}

func (s SparseMatrix) copy() SparseMatrix {
	rows := slices.Clone(s.rows)
	columns := slices.Clone(s.columns)
	values := slices.Clone(s.values)

	return NewSparseMatrix(rows, columns, values, s.shape)
}

func (s SparseMatrix) asDense() [][]int {
	dense := make([][]int, s.shape.nrOfRows)
	for i := range dense {
		dense[i] = make([]int, s.shape.nrOfColumns)
	}

	for i, value := range s.values {
		dense[s.rows[i]][s.columns[i]] = value
	}

	return dense
}

func (s SparseMatrix) Rows() []int {
	return s.rows
}

func (s SparseMatrix) Columns() []int {
	return s.columns
}

func (s SparseMatrix) Values() []int {
	return s.values
}

func (s SparseMatrix) Shape() Shape {
	return s.shape
}

func NewShape(rows, columns int) Shape {
	return Shape{
		nrOfRows:    rows,
		nrOfColumns: columns,
	}
}

func (s Shape) NrOfRows() int {
	return s.nrOfRows
}

func (s Shape) NrOfColumns() int {
	return s.nrOfColumns
}
