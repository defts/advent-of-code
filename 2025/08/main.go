package main

import (
	"fmt"
	"math"

	"github.com/defts/advent-of-code/utils"
)

func Distance(p1, p2 position3D) int {
	dist := math.Sqrt(float64((p1.X-p2.X)*(p1.X-p2.X) +
		(p1.Y-p2.Y)*(p1.Y-p2.Y) + (p1.Z-p2.Z)*(p1.Z-p2.Z)))
	return int(dist)
}

type edge struct {
	i, j int
	dist float64
}

type UnionFind struct {
	parent []int
	size   []int
}

func NewUnionFind(n int) *UnionFind {
	uf := &UnionFind{
		parent: make([]int, n),
		size:   make([]int, n),
	}
	for i := 0; i < n; i++ {
		uf.parent[i] = i
		uf.size[i] = 1
	}
	return uf
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) bool {
	rootX := uf.Find(x)
	rootY := uf.Find(y)

	if rootX == rootY {
		return false
	}

	if uf.size[rootX] < uf.size[rootY] {
		rootX, rootY = rootY, rootX
	}

	uf.parent[rootY] = rootX
	uf.size[rootX] += uf.size[rootY]
	return true
}

func (uf *UnionFind) GetCircuitSizes() []int {
	circuits := make(map[int]int)
	for i := 0; i < len(uf.parent); i++ {
		root := uf.Find(i)
		circuits[root] = uf.size[root]
	}

	sizes := make([]int, 0, len(circuits))
	for _, size := range circuits {
		sizes = append(sizes, size)
	}
	return sizes
}

func distanceSquared(p1, p2 position3D) float64 {
	dx := float64(p1.X - p2.X)
	dy := float64(p1.Y - p2.Y)
	dz := float64(p1.Z - p2.Z)
	return dx*dx + dy*dy + dz*dz
}

func solve(input arg, numConnections int) int {
	n := len(input.boxes)

	// Calculate all pairwise distances
	edges := make([]edge, 0, n*(n-1)/2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dist := distanceSquared(input.boxes[i], input.boxes[j])
			edges = append(edges, edge{i, j, dist})
		}
	}

	// Sort edges by distance
	for i := 0; i < len(edges)-1; i++ {
		for j := i + 1; j < len(edges); j++ {
			if edges[j].dist < edges[i].dist {
				edges[i], edges[j] = edges[j], edges[i]
			}
		}
	}

	// Connect the shortest pairs
	uf := NewUnionFind(n)
	connections := 0
	for _, e := range edges {
		if connections >= numConnections {
			break
		}
		uf.Union(e.i, e.j)
		connections++
	}

	// Get circuit sizes
	sizes := uf.GetCircuitSizes()

	// Sort to find the 3 largest
	for i := 0; i < len(sizes)-1; i++ {
		for j := i + 1; j < len(sizes); j++ {
			if sizes[j] > sizes[i] {
				sizes[i], sizes[j] = sizes[j], sizes[i]
			}
		}
	}

	// Multiply the 3 largest
	if len(sizes) < 3 {
		return 0
	}
	return sizes[0] * sizes[1] * sizes[2]
}

func part1(input arg) int {
	defer utils.Timer("part1")()
	return solve(input, 1000)
}

func part2(input arg) int {
	defer utils.Timer("part2")()
	res := 0

	return res
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
