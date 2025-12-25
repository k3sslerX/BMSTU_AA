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