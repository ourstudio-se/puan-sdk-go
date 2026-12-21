package pldag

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
	var row []int
	var column []int
	var value []int

	for rowIndex := range matrix {
		for columIndex := range matrix[rowIndex] {
			if matrix[rowIndex][columIndex] != 0 {
				row = append(row, rowIndex)
				column = append(column, columIndex)
				value = append(value, matrix[rowIndex][columIndex])
			}
		}
	}

	shape := newShapeFromDenseMatrix(matrix)

	return NewSparseMatrix(row, column, value, shape)
}

func newShapeFromDenseMatrix(matrix [][]int) Shape {
	if len(matrix) == 0 {
		return Shape{}
	}

	nrOfRows := len(matrix)
	nrOfColumns := len(matrix[0])

	return NewShape(nrOfRows, nrOfColumns)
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
