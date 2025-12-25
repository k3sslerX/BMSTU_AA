package matrix

func Multiply(matrixA, matrixB *Matrix) (matrixOut *Matrix, err error) {
	if matrixA.Cols != matrixB.Rows {
		return nil, MismatchRowsAndColumns
	}

	matrixOut = Alloc(matrixA.Rows, matrixB.Cols)
	for i := 0; i < matrixA.Rows; i++ {
		for j := 0; j < matrixB.Cols; j++ {
			for k := 0; k < matrixA.Cols; k++ {
				matrixOut.Matrix[i][j] += matrixA.Matrix[i][k] * matrixB.Matrix[k][j]
			}
		}
	}

	return
}

func WindogradMultiply(matrixA, matrixB *Matrix) (matrixOut *Matrix, err error) {
	if matrixA.Cols != matrixB.Rows {
		return nil, MismatchRowsAndColumns
	}

	m := matrixA.Rows
	n := matrixA.Cols
	p := matrixB.Cols

	matrixOut = Alloc(m, p)

	rowFactor := make([]int, m)
	for i := 0; i < m; i++ {
		rowFactor[i] = 0
		for j := 0; j < n/2; j++ {
			rowFactor[i] += matrixA.Matrix[i][2*j] * matrixA.Matrix[i][2*j+1]
		}
	}

	colFactor := make([]int, p)
	for i := 0; i < p; i++ {
		colFactor[i] = 0
		for j := 0; j < n/2; j++ {
			colFactor[i] += matrixB.Matrix[2*j][i] * matrixB.Matrix[2*j+1][i]
		}
	}

	for i := 0; i < m; i++ {
		for j := 0; j < p; j++ {
			matrixOut.Matrix[i][j] = -rowFactor[i] - colFactor[j]
			for k := 0; k < n/2; k++ {
				matrixOut.Matrix[i][j] += (matrixA.Matrix[i][2*k] + matrixB.Matrix[2*k+1][j]) *
					(matrixA.Matrix[i][2*k+1] + matrixB.Matrix[2*k][j])
			}
		}
	}

	if n%2 == 1 {
		for i := 0; i < m; i++ {
			for j := 0; j < p; j++ {
				matrixOut.Matrix[i][j] += matrixA.Matrix[i][n-1] * matrixB.Matrix[n-1][j]
			}
		}
	}

	return
}

func WindogradOptimizedMultiply(matrixA, matrixB *Matrix) (matrixOut *Matrix, err error) {
	if matrixA.Cols != matrixB.Rows {
		return nil, MismatchRowsAndColumns
	}

	m := matrixA.Rows
	n := matrixA.Cols
	p := matrixB.Cols

	matrixBT := Transpose(matrixB)
	matrixOut = Alloc(m, p)

	rowFactor := make([]int, m)
	for i := 0; i < m; i++ {
		rowFactor[i] = 0
		for j := 0; j < n-1; j += 2 {
			rowFactor[i] += matrixA.Matrix[i][j] * matrixA.Matrix[i][j+1]
		}
	}

	colFactor := make([]int, p)
	for j := 0; j < p; j++ {
		colFactor[j] = 0
		for i := 0; i < n-1; i += 2 {
			colFactor[j] += matrixBT.Matrix[j][i] * matrixBT.Matrix[j][i+1]
		}
	}

	for i := 0; i < m; i++ {
		for j := 0; j < p; j++ {
			sum := -rowFactor[i] - colFactor[j]
			for k := 0; k < n-1; k += 2 {
				sum += (matrixA.Matrix[i][k] + matrixBT.Matrix[j][k+1]) *
					(matrixA.Matrix[i][k+1] + matrixBT.Matrix[j][k])
			}
			matrixOut.Matrix[i][j] = sum
		}
	}

	if n%2 == 1 {
		lastIndex := n - 1
		for i := 0; i < m; i++ {
			aLast := matrixA.Matrix[i][lastIndex]
			for j := 0; j < p; j++ {
				matrixOut.Matrix[i][j] += aLast * matrixBT.Matrix[j][lastIndex]
			}
		}
	}

	return
}
