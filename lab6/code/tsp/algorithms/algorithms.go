package algorithms

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"tsp/io"
)

const MinPheromone = 0.01

type Path struct {
	Vertices []int
	Length   int
}

func CompleteSearch(start int, vertices []int, edges [][3]int) Path {
	answers := []Path{}

	adjList := make(map[int][][2]int)
	for _, edge := range edges {
		adjList[edge[0]] = append(adjList[edge[0]], [2]int{edge[1], edge[2]})
	}

	var openRoute func(int, int, []int, []bool)
	openRoute = func(curV, length int, path []int, used []bool) {
		if len(path) == len(vertices) {
			newPath := make([]int, len(path))
			copy(newPath, path)
			answers = append(answers, Path{newPath, length})
			return
		}

		for _, neighbor := range adjList[curV] {
			nextV, weight := neighbor[0], neighbor[1]

			idx := -1
			for i, v := range vertices {
				if v == nextV {
					idx = i
					break
				}
			}

			if idx != -1 && !used[idx] {
				newPath := append(path, nextV)
				newLength := length + weight
				newUsed := make([]bool, len(used))
				copy(newUsed, used)
				newUsed[idx] = true

				openRoute(nextV, newLength, newPath, newUsed)
			}
		}
	}

	startIdx := -1
	for i, v := range vertices {
		if v == start {
			startIdx = i
			break
		}
	}

	if startIdx == -1 {
		return Path{}
	}

	used := make([]bool, len(vertices))
	used[startIdx] = true
	openRoute(start, 0, []int{start}, used)

	if len(answers) == 0 {
		return Path{}
	}

	shortest := answers[0]
	for _, ans := range answers {
		if ans.Length < shortest.Length {
			shortest = ans
		}
	}
	return shortest
}

func calcQ(matrix [][]int, size int) float64 {
	sum := 0
	count := 0
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			if i != j && matrix[i][j] > 0 {
				sum += matrix[i][j]
				count++
			}
		}
	}
	if count == 0 {
		return 0.0
	}
	return float64(sum) / float64(count)
}

func getPheromones(size int) [][]float64 {
	pheromones := make([][]float64, size)
	for i := range pheromones {
		pheromones[i] = make([]float64, size)
		for j := range pheromones[i] {
			if i != j {
				pheromones[i][j] = 1.0
			}
		}
	}
	return pheromones
}

func getVisibility(matrix [][]int, size int) [][]float64 {
	visibility := make([][]float64, size)
	for i := range visibility {
		visibility[i] = make([]float64, size)
		for j := range visibility[i] {
			if i != j && matrix[i][j] > 0 {
				visibility[i][j] = 1.0 / float64(matrix[i][j])
			} else {
				visibility[i][j] = 0
			}
		}
	}
	return visibility
}

func calcLength(matrix [][]int, route []int) int {
	length := 0
	for i := 1; i < len(route); i++ {
		from := route[i-1]
		to := route[i]
		if matrix[from][to] > 0 {
			length += matrix[from][to]
		} else {
			return math.MaxInt32
		}
	}
	return length
}

func updatePheromones(matrix [][]int, places int, visited [][]int, pheromones [][]float64, q float64, kEvaporation float64) [][]float64 {
	ants := places
	for i := 0; i < places; i++ {
		for j := 0; j < places; j++ {
			if i != j {
				pheromones[i][j] *= (1 - kEvaporation)
				if pheromones[i][j] < MinPheromone {
					pheromones[i][j] = MinPheromone
				}
			}
		}
	}

	for ant := 0; ant < ants; ant++ {
		length := calcLength(matrix, visited[ant])
		if length == math.MaxInt32 {
			continue
		}

		deltaPheromone := q / float64(length)

		for i := 1; i < len(visited[ant]); i++ {
			from := visited[ant][i-1]
			to := visited[ant][i]
			if from != to {
				pheromones[from][to] += deltaPheromone
			}
		}
	}

	return pheromones
}

func findProbabilities(pheromones [][]float64, visibility [][]float64, visited [][]int, places int, ant int, alpha float64, beta float64) []float64 {
	pk := make([]float64, places)
	currentPlace := visited[ant][len(visited[ant])-1]

	sum := 0.0
	for place := 0; place < places; place++ {
		if !contains(visited[ant], place) && visibility[currentPlace][place] > 0 {
			pk[place] = math.Pow(pheromones[currentPlace][place], alpha) *
				math.Pow(visibility[currentPlace][place], beta)
			sum += pk[place]
		}
	}

	if sum == 0 {
		for place := 0; place < places; place++ {
			if !contains(visited[ant], place) {
				pk[place] = 1.0 / float64(places-len(visited[ant]))
				sum += pk[place]
			}
		}
	}

	if sum > 0 {
		for place := 0; place < places; place++ {
			pk[place] /= sum
		}
	}

	return pk
}

func chooseNextPlace(pk []float64) int {
	r := rand.Float64()
	sum := 0.0
	for i, prob := range pk {
		sum += prob
		if sum >= r {
			return i
		}
	}

	for i, prob := range pk {
		if prob > 0 {
			return i
		}
	}
	return 0
}

func AntAlgorithm(matrix [][]int, places int, days int, alpha float64, beta float64, kEvaporation float64) Path {
	if len(matrix) != places || (places > 0 && len(matrix[0]) != places) {
		return Path{nil, math.MaxInt32}
	}

	q := calcQ(matrix, places)
	pheromones := getPheromones(places)
	visibility := getVisibility(matrix, places)

	bestWay := []int{}
	minLength := math.MaxInt32

	for day := 0; day < days; day++ {
		visited := make([][]int, places)
		for i := range visited {
			visited[i] = []int{i}
		}

		for ant := 0; ant < places; ant++ {
			for len(visited[ant]) < places {
				pk := findProbabilities(pheromones, visibility, visited, places, ant, alpha, beta)
				nextPlace := chooseNextPlace(pk)
				visited[ant] = append(visited[ant], nextPlace)
			}

			currentLength := calcLength(matrix, visited[ant])
			if currentLength < minLength && currentLength < math.MaxInt32 {
				minLength = currentLength
				bestWay = make([]int, len(visited[ant]))
				copy(bestWay, visited[ant])
			}
		}
		pheromones = updatePheromones(matrix, places, visited, pheromones, q, kEvaporation)
	}

	if minLength == math.MaxInt32 || len(bestWay) == 0 {
		return Path{nil, math.MaxInt32}
	}

	return Path{bestWay, minLength}
}

func contains(slice []int, item int) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func ParseFromMatrix(matrix [][]int) ([]int, [][3]int) {
	size := len(matrix)
	vertices := make([]int, size)
	for i := 0; i < size; i++ {
		vertices[i] = i
	}

	var edges [][3]int
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			if i != j && matrix[i][j] > 0 {
				edges = append(edges, [3]int{i, j, matrix[i][j]})
			}
		}
	}
	return vertices, edges
}

func ParseToMatrix(vertices []int, edges [][3]int) [][]int {
	size := len(vertices)
	matrix := make([][]int, size)
	for i := range matrix {
		matrix[i] = make([]int, size)
	}

	vertexIndex := make(map[int]int)
	for i, v := range vertices {
		vertexIndex[v] = i
	}

	for _, edge := range edges {
		from, to, weight := edge[0], edge[1], edge[2]

		if fromIdx, ok := vertexIndex[from]; ok {
			if toIdx, ok := vertexIndex[to]; ok {
				matrix[fromIdx][toIdx] = weight
			}
		}
	}
	return matrix
}

func Parametrization(pType string) {
	alphaArr := []float64{}
	for num := 1; num <= 9; num++ {
		alphaArr = append(alphaArr, float64(num)/10.0)
	}

	kEvaArr := []float64{}
	for num := 1; num <= 8; num++ {
		kEvaArr = append(kEvaArr, float64(num)/10.0)
	}

	daysArr := []int{1, 3, 5, 10, 50, 100, 300, 500}

	matrix := io.ReadFileMatrix("../data/param_matrix1.txt")
	if len(matrix) == 0 {
		fmt.Println("Failed to read matrix")
		return
	}

	vertices, edges := ParseFromMatrix(matrix)
	optimal := CompleteSearch(vertices[0], vertices, edges)
	fmt.Printf("Optimal solution found: length = %d\n", optimal.Length)

	file, err := os.Create("../data/latex_table.txt")
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer func() {
		_ = file.Close()
	}()

	var sep, ender string
	switch pType {
	case "LATEX":
		sep = " & "
		ender = " \\\\"
		_, _ = file.WriteString("alpha & k_eva & days & optimal & difference" + ender + "\n")
	case "CSV":
		sep = ", "
		ender = ""
		_, _ = file.WriteString("alpha, k_eva, days, optimal, difference\n")
	default:
		sep = " | "
		ender = ""
		_, _ = file.WriteString("alpha | k_eva | days | optimal | difference\n")
	}

	totalCombinations := len(alphaArr) * len(kEvaArr)
	completed := 0

	for _, alpha := range alphaArr {
		beta := 1.0 - alpha

		for _, kEva := range kEvaArr {
			for _, days := range daysArr {
				result := AntAlgorithm(matrix, len(matrix), days, alpha, beta, kEva)

				difference := result.Length - optimal.Length

				var line string
				switch pType {
				case "LATEX":
					line = fmt.Sprintf("%4.1f%s%4.1f%s%4d%s%5d%s%5d%s\n",
						alpha, sep, kEva, sep, days, sep, optimal.Length, sep, difference, ender)
				case "CSV":
					line = fmt.Sprintf("%4.1f%s%4.1f%s%4d%s%5d%s%5d%s\n",
						alpha, sep, kEva, sep, days, sep, optimal.Length, sep, difference, ender)
				default:
					line = fmt.Sprintf("%4.1f%s%4.1f%s%4d%s%5d%s%5d%s\n",
						alpha, sep, kEva, sep, days, sep, optimal.Length, sep, difference, ender)
				}

				_, _ = file.WriteString(line)
			}

			completed++
			progress := float64(completed) / float64(totalCombinations) * 100
			fmt.Printf("Progress: %.1f%%\n", progress)
		}
	}

	fmt.Println("Parametrization completed.")
}
