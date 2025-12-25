package main

import (
	"fmt"
	"tsp/algorithms"
	"tsp/io"
	"tsp/measurements"
)

func main() {
	mode := -1
	for mode != 0 {
		fmt.Println("Available program modes:\n - 1. Complete search\n - 2. Ant algorithm\n" +
			" - 3. Ant alg. parametrization\n - 4. Time measurements\n - 0. Exit")
		fmt.Print("Enter program mode: ")
		_, err := fmt.Scan(&mode)
		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			continue
		}

		switch mode {
		case 1, 2:
			var dataType int
			fmt.Print("Enter file structure (1 - matrix, 2 - list of edges): ")
			_, err := fmt.Scan(&dataType)
			if err != nil {
				fmt.Println("Invalid input.")
				continue
			}

			var filename string
			fmt.Print("Enter filename (without path, 'test.txt' by default): ")
			_, _ = fmt.Scan(&filename)
			if len(filename) < 3 {
				filename = "test.txt"
			}

			var answer algorithms.Path
			if dataType == 1 {
				matrix := io.ReadFileMatrix(filename)
				if mode == 1 {
					vertices, edges := algorithms.ParseFromMatrix(matrix)
					answer = algorithms.CompleteSearch(vertices[0], vertices, edges)
				} else {
					answer = algorithms.AntAlgorithm(matrix, len(matrix), 150, 0.5, 0.5, 0.5)
				}
			} else {
				vertices, edges := io.ReadFileEdgesList(filename)
				if mode == 1 {
					answer = algorithms.CompleteSearch(vertices[0], vertices, edges)
				} else {
					matrix := algorithms.ParseToMatrix(vertices, edges)
					answer = algorithms.AntAlgorithm(matrix, len(matrix), 150, 0.5, 0.5, 0.5)
				}
			}
			fmt.Println(parseAnswer(answer))
		case 3:
			algorithms.Parametrization("LATEX")
		case 4:
			measurements.TimeMeasurements(10, 3, 10)
		case 0:
			fmt.Println("Exit.")
		default:
			fmt.Println("Invalid mode selected.")
		}
	}
}

func parseAnswer(answer algorithms.Path) string {
	return fmt.Sprintf("Result path: %v\nLength: %d", answer.Vertices, answer.Length)
}
