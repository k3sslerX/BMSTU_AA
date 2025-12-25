package io

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

func ReadFileMatrix(filename string) [][]int {
	file, err := os.Open("../data/" + filename)
	if err != nil {
		log.Fatal("Error opening file:", err)
	}
	defer func() {
		_ = file.Close()
	}()

	var matrix [][]int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.Fields(scanner.Text())
		row := make([]int, len(line))
		for i, numStr := range line {
			row[i], _ = strconv.Atoi(numStr)
		}
		matrix = append(matrix, row)
	}
	return matrix
}

func ReadFileEdgesList(filename string) ([]int, [][3]int) {
	file, err := os.Open("../data/" + filename)
	if err != nil {
		log.Fatal("Error opening file:", err)
	}
	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	verticesStr := strings.Fields(scanner.Text())
	vertices := make([]int, len(verticesStr))
	for i, v := range verticesStr {
		vertices[i], _ = strconv.Atoi(v)
	}

	var edges [][3]int
	for scanner.Scan() {
		edgeStr := strings.Fields(scanner.Text())
		var edge [3]int
		for i := 0; i < 3; i++ {
			edge[i], _ = strconv.Atoi(edgeStr[i])
		}
		edges = append(edges, edge)
	}
	return vertices, edges
}
