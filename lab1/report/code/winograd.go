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