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
