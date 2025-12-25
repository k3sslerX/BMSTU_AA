package measurements

import (
	"fmt"
	"math/rand"
	"time"
	"tsp/algorithms"
)

func generateMatrix(size int) [][]int {
	matrix := make([][]int, size)
	for i := range matrix {
		matrix[i] = make([]int, size)
		for j := 0; j < size; j++ {
			if i == j {
				matrix[i][j] = 0
			} else {
				num := rand.Intn(25) + 1
				matrix[i][j] = num
			}
		}
	}
	return matrix
}

func TimeMeasurements(loops, startSize, stopSize int) {
	timesCsearch := make([]float64, stopSize-startSize+1)
	timesAnt := make([]float64, stopSize-startSize+1)
	sizes := make([]int, stopSize-startSize+1)

	for size := startSize; size <= stopSize; size++ {
		index := size - startSize
		sizes[index] = size
		matrix := generateMatrix(size)
		vertices, edges := algorithms.ParseFromMatrix(matrix)

		var totalTimeCsearch time.Duration
		var totalTimeAnt time.Duration

		for i := 0; i < loops; i++ {
			start := time.Now()
			algorithms.CompleteSearch(vertices[0], vertices, edges)
			totalTimeCsearch += time.Since(start)

			start = time.Now()
			algorithms.AntAlgorithm(matrix, size, 100, 0.5, 0.5, 0.5)
			totalTimeAnt += time.Since(start)
		}

		timesCsearch[index] = totalTimeCsearch.Seconds() / float64(loops)
		timesAnt[index] = totalTimeAnt.Seconds() / float64(loops)
	}

	fmt.Println("Size | Complete Search | Ant Algorithm")
	for i, size := range sizes {
		fmt.Printf("%4d | %15.4f | %12.4f\n", size, timesCsearch[i], timesAnt[i])
	}
}
