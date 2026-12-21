package puan

import "github.com/ourstudio-se/puan-sdk-go/internal/pldag"

type SparseMatrix = pldag.SparseMatrix

func NewSparseMatrix(rows, columns, values []int, shape Shape) (SparseMatrix, error) {
	return pldag.NewSparseMatrix(rows, columns, values, shape)
}

type Shape = pldag.Shape

func NewShape(nrOfRows, nrOfColumns int) (Shape, error) {
	return pldag.NewShape(nrOfRows, nrOfColumns)
}

func NewSparseMatrixFromDense(dense [][]int) SparseMatrix {
	return pldag.NewSparseMatrixFromDense(dense)
}
