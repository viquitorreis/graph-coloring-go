package main

import "fmt"

func main() {
	graph := NewGraph()
	graph.AddVertex(3).AddVertex(5).AddVertex(1)
	graph.AddEdge(5, 1, 10)
	neighbors := graph.GetNeighbors(3)
	fmt.Println("neighbors", neighbors)
	fmt.Println("has edge?", graph.HasEdge(5, 1))
	graph.PrintGraph()
	graph.RemoveEdge(5, 1)
	fmt.Println("has edge?", graph.HasEdge(5, 1))
	graph.PrintGraph()
}

// directed graph
type IGraph interface {
	AddVertex(d int) *Graph
	GetVertex(d int) *Vertex
	AddEdge(from, to, weight int) *Edge
	GetNeighbors(vertex int) []int
	HasEdge(from, to int) bool
	RemoveEdge(from, to int) bool
	PrintGraph()
}

type Graph struct {
	// map of all keys of all vertices
	Vertices map[int]*Vertex
}

type Edge struct {
	weight int
	dest   *Vertex
}

type Vertex struct {
	val int
	// vertex key -> Edge
	edges map[int]*Edge
}

func NewGraph() IGraph {
	return &Graph{
		Vertices: make(map[int]*Vertex),
	}
}

func (g *Graph) GetVertex(d int) *Vertex {
	if vertex, exists := g.Vertices[d]; exists {
		return vertex
	}

	return nil
}

func (g *Graph) AddVertex(d int) *Graph {
	// 1 - check if the vertex doesnt already exists, return the graph if it does (idempotent)
	if _, exists := g.Vertices[d]; exists {
		return g
	}

	// 2 - create a new vertex, without any connection
	vertex := &Vertex{
		val:   d,
		edges: make(map[int]*Edge),
	}

	// 3 - register it in the graph
	g.Vertices[d] = vertex

	return g
}

func (g *Graph) AddEdge(from, to, weight int) *Edge {
	// 1 - check if any of vertices are nil
	if g.GetVertex(from) == nil || g.GetVertex(to) == nil {
		return nil
	}

	// 2 - create a new one or update the old oen
	fromVertex := g.GetVertex(from)
	var edge *Edge
	if oldEdge, exists := fromVertex.edges[to]; exists {
		edge = &Edge{
			weight: weight,
			dest:   oldEdge.dest,
		}
	} else {
		edge = &Edge{
			weight: weight,
			dest:   g.GetVertex(to),
		}
	}

	// 3 - store the value on the edges map of FROM vertex
	fromVertex.edges[to] = edge

	return edge
}

func (g *Graph) GetNeighbors(vertex int) []int {
	// 1 - check if the vertex actually exists
	targetVertex := g.GetVertex(vertex)
	if targetVertex == nil {
		return []int{}
	}

	// 2 - check inside the map of edges of the target vertex
	var neighbors []int
	for k := range targetVertex.edges {
		neighbors = append(neighbors, k)
	}

	return neighbors
}

func (g *Graph) HasEdge(from, to int) bool {
	// 1 - check if both exists
	fromVertex := g.GetVertex(from)
	toVertex := g.GetVertex(to)
	if fromVertex == nil || toVertex == nil {
		return false
	}

	// 2 - check on from vertex edges map for the key TO (destination vertex)
	if _, exists := fromVertex.edges[to]; exists {
		return true
	}

	return false
}

func (g *Graph) RemoveEdge(from, to int) bool {
	// 1 - check if both exists
	fromVertex := g.GetVertex(from)
	toVertex := g.GetVertex(to)
	if fromVertex == nil || toVertex == nil {
		return false
	}

	if _, exists := fromVertex.edges[to]; exists {
		delete(fromVertex.edges, to)
		return true
	}

	return false
}

func (g *Graph) PrintGraph() {
	if g == nil {
		return
	}

	for k, v := range g.Vertices {
		fmt.Printf("Vertex - Key: %d Value: %v", k, *v)

		for _, val := range v.edges {
			if val != nil {
				fmt.Printf(" -> connected to vertex %v with weight %d", val.dest, val.weight)
			} else {
				fmt.Printf(" without connections")
			}
		}

		fmt.Printf("\n")
	}
}
