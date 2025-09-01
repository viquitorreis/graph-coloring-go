package main

import (
	"fmt"
	"sort"
)

func main() {
	graph1 := NewGraph()
	graph1.AddVertex(1).AddVertex(2).AddVertex(3).AddVertex(4)
	graph1.AddEdge(1, 2, 5)
	graph1.AddEdge(2, 4, 5)
	// println(graph1.BacktrackColoring(3))
	// println(graph1.GreedyColoring(3))
	println(graph1.GreedyColoringByDegree(3))

	// triangle (all connected)
	graph2 := NewGraph()
	graph2.AddVertex(1).AddVertex(2).AddVertex(3)
	graph2.AddEdge(1, 2, 10)
	graph2.AddEdge(2, 3, 20)
	graph2.AddEdge(1, 3, 12)
	// println(graph2.BacktrackColoring(2))
	// println(graph2.GreedyColoring(3))
	println(graph2.GreedyColoringByDegree(2))
}

type IGraph interface {
	AddVertex(val int) *Graph
	AddEdge(from, to, weight int) bool
	GetVertex(val int) *Vertex
	GetNeighbors(n int) []int
	BacktrackColoring(n int) bool
	GreedyColoring(n int) bool
	GreedyColoringByDegree(n int) bool
}

// vertex value -> color
type coloredMap map[int]int

type Graph struct {
	Vertices map[int]*Vertex
	Len      int
	EdgesLen int
}

type Vertex struct {
	val   int
	edges map[int]*Edge
}

type Edge struct {
	weight int
	dest   *Vertex
}

func NewGraph() IGraph {
	return &Graph{
		Vertices: make(map[int]*Vertex),
		Len:      0,
		EdgesLen: 0,
	}
}

func (g *Graph) GetVertex(val int) *Vertex {
	if vertex, exists := g.Vertices[val]; exists {
		return vertex
	}

	return nil
}

func (g *Graph) AddVertex(val int) *Graph {
	vertex := g.GetVertex(val)
	if vertex != nil {
		return g
	}

	vertex = &Vertex{
		val:   val,
		edges: make(map[int]*Edge),
	}

	g.Vertices[val] = vertex
	g.Len++

	return g
}

// undirected graph
func (g *Graph) AddEdge(from, to, weight int) bool {
	fromVertex := g.GetVertex(from)
	toVertex := g.GetVertex(to)
	if fromVertex == nil || toVertex == nil {
		return false
	}

	var toEdge *Edge
	if oldEdge, exists := fromVertex.edges[to]; exists {
		toEdge = &Edge{
			weight: weight,
			dest:   oldEdge.dest,
		}
	} else {
		toEdge = &Edge{
			weight: weight,
			dest:   toVertex,
		}
	}

	fromEdge := &Edge{
		weight: weight,
		dest:   fromVertex,
	}

	fromVertex.edges[to] = toEdge
	toVertex.edges[from] = fromEdge
	g.EdgesLen++

	return true
}

func (g *Graph) GetNeighbors(n int) []int {
	vertex := g.GetVertex(n)
	if vertex == nil {
		return []int{}
	}

	var neighbors []int
	for dest := range vertex.edges {
		neighbors = append(neighbors, dest)
	}

	return neighbors
}

func (g *Graph) BacktrackColoring(n int) bool {
	coloredMap, vertices := g.makeColorMapAndVerticesList()
	if g.doColor(vertices, 0, n, coloredMap) {
		g.printColors(coloredMap)
		return true
	} else {
		return false
	}
}

func (g *Graph) GreedyColoring(n int) bool {
	coloredMap, vertices := g.makeColorMapAndVerticesList()
	sort.Ints(vertices) // sort ints in asc

	for _, v := range vertices {
		availableColor := g.availableColor(n, v, coloredMap)
		if availableColor == -1 {
			return false
		}

		(*coloredMap)[v] = availableColor
	}

	g.printColors(coloredMap)
	return true
}

func (g *Graph) GreedyColoringByDegree(n int) bool {
	coloredMap, vertices := g.makeColorMapAndVerticesList()
	ordered := g.sortByDegree(vertices)

	for _, v := range ordered {
		availableColor := g.availableColor(n, v, coloredMap)
		if availableColor == -1 {
			return false
		}

		(*coloredMap)[v] = availableColor
	}

	g.printColors(coloredMap)
	return true
}

// helpers funcions
func (g *Graph) makeColorMapAndVerticesList() (*coloredMap, []int) {
	coloredMap := make(coloredMap, 0)
	var vertices []int

	for _, v := range g.Vertices {
		coloredMap[v.val] = -1 // its not colored yet
		vertices = append(vertices, v.val)
	}

	return &coloredMap, vertices
}

func (g *Graph) doColor(vertices []int, vertexIdx, maxcolors int, coloredMap *coloredMap) bool {
	// base case: all vertices are colored
	if vertexIdx >= len(vertices) {
		return true
	}

	currentVertex := vertices[vertexIdx]
	// brute force -> try all available colors on that specific vertex
	for color := 0; color < maxcolors; color++ {
		if g.canColor(currentVertex, color, coloredMap) {
			(*coloredMap)[currentVertex] = color

			// recursive call for next vertex
			if g.doColor(vertices, vertexIdx+1, maxcolors, coloredMap) {
				return true
			}

			// backtrack: undo choice
			(*coloredMap)[currentVertex] = -1
		}
	}

	return false
}

func (g *Graph) canColor(currentVertex, color int, coloredMap *coloredMap) bool {
	neighbors := g.GetNeighbors(currentVertex)
	for _, neighbor := range neighbors {
		if (*coloredMap)[neighbor] == color {
			return false
		}
	}

	return true
}

func (g *Graph) availableColor(numColors, vertexVal int, coloredMap *coloredMap) int {
	neighbors := g.GetNeighbors(vertexVal)
	forbiddenColors := make(map[int]bool)

	for _, neighbor := range neighbors {
		color, exists := (*coloredMap)[neighbor]
		if exists && color != -1 {
			forbiddenColors[color] = true
		}
	}

	for color := 0; color < numColors; color++ {
		if !forbiddenColors[color] {
			return color
		}
	}

	return -1
}

func (g *Graph) sortByDegree(vertices []int) []int {
	sort.Slice(vertices, func(i, j int) bool {
		degreeI := len(g.GetNeighbors(vertices[i]))
		degreeJ := len(g.GetNeighbors(vertices[j]))
		return degreeI > degreeJ // DESCENDING order
	})

	return vertices
}

func (g *Graph) printColors(colors *coloredMap) {
	for v, c := range *colors {
		fmt.Printf("[vertex: %d - color: %d], ", v, c)
	}
	fmt.Printf("\n")
}
