package matrix

import (
	"bufio"
	"strconv"
)

type Error string

func (e Error) Error() string { return string(e) }

const MismatchRowsAndColumns = Error("Rows of 1st matrix and columns of 2nd must have same length")

type Matrix struct {
	Rows, Cols int
	Matrix     [][]int
}

func Alloc(rows, cols int) (matrix *Matrix) {
	matrix = &Matrix{Rows: rows, Cols: cols}
	matrix.Matrix = make([][]int, rows)
	for i := range matrix.Matrix {
		matrix.Matrix[i] = make([]int, cols)
	}

	return
}

func Write(matrix *Matrix, writer *bufio.Writer) {
	for i := 0; i < matrix.Rows; i++ {
		buf := ""
		for j := 0; j < matrix.Cols; j++ {
			buf += strconv.Itoa(matrix.Matrix[i][j]) + " "
		}
		_, _ = writer.WriteString(buf + "\n")
	}
	// _ = writer.Flush()
}

func Read(scanner *bufio.Scanner, writer *bufio.Writer) (*Matrix, error) {
	_, _ = writer.WriteString("Enter number of columns: ")
	writer.Flush()

	scanner.Scan()
	cols, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return nil, err
	}

	_, _ = writer.WriteString("Enter number of rows: ")
	writer.Flush()

	scanner.Scan()
	rows, err := strconv.Atoi(scanner.Text())
	if err != nil {
		return nil, err
	}

	matrix := Alloc(rows, cols)

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			writer.WriteString("Row " + strconv.Itoa(i+1) + " Column " + strconv.Itoa(j+1) + ": ")
			writer.Flush()

			scanner.Scan()
			num, err := strconv.Atoi(scanner.Text())
			if err != nil {
				return nil, err
			}

			matrix.Matrix[i][j] = num
		}
	}

	return matrix, nil
}

func Transpose(matrix *Matrix) (transposed *Matrix) {
	transposed = Alloc(matrix.Cols, matrix.Rows)

	for i := 0; i < matrix.Rows; i++ {
		for j := 0; j < matrix.Cols; j++ {
			transposed.Matrix[j][i] = matrix.Matrix[i][j]
		}
	}

	return
}
