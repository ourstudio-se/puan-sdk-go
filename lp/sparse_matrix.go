package lp

import (
	"slices"

	"github.com/go-errors/errors"

	"github.com/ourstudio-se/puan-sdk-go/puanerror"
)

type SparseMatrix struct {
	rows    []int
	columns []int
	values  []int
	shape   Shape
}

type Shape struct {
	nrOfRows, nrOfColumns int
}

func NewSparseMatrix(rows, columns, values []int, shape Shape) (SparseMatrix, error) {
	err := validateSparseMatrix(rows, columns, values, shape)
	if err != nil {
		return SparseMatrix{}, err
	}

	return SparseMatrix{
		rows:    rows,
		columns: columns,
		values:  values,
		shape:   shape,
	}, nil
}

func validateSparseMatrix(rows, columns, values []int, shape Shape) error {
	sameLength := len(rows) == len(columns) && len(rows) == len(values)
	if !sameLength {
		return errors.Errorf(
			"%w: rows, columns and values must have the same length",
			puanerror.InvalidArgument,
		)
	}

	rowsInShape := allInRange(rows, shape.nrOfRows)
	if !rowsInShape {
		return errors.Errorf(
			"%w: row indices must be within the number of rows",
			puanerror.InvalidArgument,
		)
	}

	columnsInShape := allInRange(columns, shape.nrOfColumns)
	if !columnsInShape {
		return errors.Errorf(
			"%w: column indices must be within the number of columns",
			puanerror.InvalidArgument,
		)
	}

	return nil
}

func allInRange(indices []int, size int) bool {
	for _, index := range indices {
		notInRange := index < 0 || index >= size
		if notInRange {
			return false
		}
	}

	return true
}

func NewSparseMatrixFromDense(matrix [][]int) SparseMatrix {
	sparseMatrix := SparseMatrix{}
	for _, row := range matrix {
		sparseMatrix.AddRow(row)
	}

	return sparseMatrix
}

func (s *SparseMatrix) AddRow(row []int) {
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

	return SparseMatrix{
		rows:    rows,
		columns: columns,
		values:  values,
		shape:   s.shape,
	}
}

func (s SparseMatrix) AsDense() [][]int {
	dense := make([][]int, s.shape.nrOfRows)
	for i := range dense {
		dense[i] = make([]int, s.shape.nrOfColumns)
	}

	for i, value := range s.values {
		row := s.rows[i]
		column := s.columns[i]
		dense[row][column] = value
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

func NewShape(rows, columns int) (Shape, error) {
	negativeInput := rows < 0 || columns < 0
	if negativeInput {
		return Shape{}, errors.Errorf(
			"%w: number of rows and columns cannot be negative. Got rows=%d, columns=%d",
			puanerror.InvalidArgument,
			rows,
			columns,
		)
	}

	return Shape{
		nrOfRows:    rows,
		nrOfColumns: columns,
	}, nil
}

func (s Shape) NrOfRows() int {
	return s.nrOfRows
}

func (s Shape) NrOfColumns() int {
	return s.nrOfColumns
}
