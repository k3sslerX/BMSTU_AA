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
