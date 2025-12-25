package main

import (
	"bufio"
	"matrix/matrix"
	"os"
	"strconv"
)

const MatrixDefaultRows = 5
const MatrixDefaultCols = 5

func main() {
	writer := bufio.NewWriter(os.Stdout)
	scanner := bufio.NewScanner(os.Stdin)

	mode := -1

	for mode != 0 {
		_, _ = writer.WriteString("Program modes:\n - 1. Single multiplication\n - 2. Massive measurements\n - 0. Exit program\n")
		_ = writer.Flush()
		scanner.Scan()

		var err error
		mode, err = strconv.Atoi(scanner.Text())

		if err != nil {
			_, _ = writer.WriteString("Not int value passed\n")
			_ = writer.Flush()
		} else if mode < 0 || mode > 2 {
			_, _ = writer.WriteString("Wrong value passed\n")
			_ = writer.Flush()
		} else if mode == 2 {
			err = matrix.MeasureData("./mes/data.txt")
			if err != nil {
				_, _ = writer.WriteString("\nError: " + err.Error() + "\n")
				_ = writer.Flush()
			} else {
				_, _ = writer.WriteString("\nDone\n")
				_ = writer.Flush()
			}
		} else if mode == 1 {
			_, _ = writer.WriteString("Enter matrix 1\n")
			writer.Flush()
			matrixA, err := matrix.Read(scanner, writer)
			if err != nil {
				_, _ = writer.WriteString("Error while reading matrix; using default\n")
				_ = writer.Flush()
				matrixA = fillMatrixDefault()
			}
			_, _ = writer.WriteString("Enter matrix 2\n")
			writer.Flush()
			matrixB, err := matrix.Read(scanner, writer)
			if err != nil {
				_, _ = writer.WriteString("Error while reading matrix; using default\n")
				_ = writer.Flush()
				matrixB = fillMatrixDefault()
			}

			_, _ = writer.WriteString("Choose the method:\n - 1. Standart\n - 2. Winograd\n - 3. Optimized Winograd\n")
			_ = writer.Flush()
			scanner.Scan()
			mulMode, err := strconv.Atoi(scanner.Text())
			if err != nil {
				_, _ = writer.WriteString("Invalid value passed. Using standart method.\n")
				_ = writer.Flush()
				mulMode = 1
			} else if mulMode < 1 || mulMode > 3 {
				_, _ = writer.WriteString("-_-\nUsing standart method.\n")
				_ = writer.Flush()
			}

			var resultMatrix *matrix.Matrix

			switch mulMode {
			case 2:
				resultMatrix, err = matrix.WindogradMultiply(matrixA, matrixB)
			case 3:
				resultMatrix, err = matrix.WindogradOptimizedMultiply(matrixA, matrixB)
			default:
				resultMatrix, err = matrix.Multiply(matrixA, matrixB)
			}
			if err != nil {
				_, _ = writer.WriteString("\nError: " + err.Error() + "\n")
				_ = writer.Flush()
			} else {
				_, _ = writer.WriteString("\nResult matrix:\n\n")
				matrix.Write(resultMatrix, writer)
				_ = writer.Flush()
			}
			scanner.Scan()
		}
	}
}

func fillMatrixDefault() *matrix.Matrix {
	matr := matrix.Alloc(MatrixDefaultRows, MatrixDefaultCols)

	for i := 0; i < matr.Rows; i++ {
		for j := 0; j < matr.Cols; j++ {
			matr.Matrix[i][j] = i + j
		}
	}

	return matr
}
