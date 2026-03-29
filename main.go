package main

import (
	"bufio"
	"fmt"
	"os"
)

// Edge represents a directed edge in the residual graph
type Edge struct {
	to, rev int
	cap     int
}

// Graph holds the adjacency list
type Graph struct {
	n   int
	adj [][]Edge
}

func NewGraph(n int) *Graph {
	return &Graph{n: n, adj: make([][]Edge, n+1)}
}

// AddEdge adds an undirected edge u-v with given capacity
func (g *Graph) AddEdge(u, v, cap int) {
	g.adj[u] = append(g.adj[u], Edge{to: v, rev: len(g.adj[v]), cap: cap})
	g.adj[v] = append(g.adj[v], Edge{to: u, rev: len(g.adj[u]) - 1, cap: cap})
}

// dfs finds an augmenting path from u to t, returns bottleneck flow
func (g *Graph) dfs(u, t, pushed int, visited []bool) int {
	if u == t {
		return pushed
	}
	visited[u] = true
	for i := range g.adj[u] {
		e := &g.adj[u][i]
		if !visited[e.to] && e.cap > 0 {
			minFlow := pushed
			if e.cap < pushed {
				minFlow = e.cap
			}
			flow := g.dfs(e.to, t, minFlow, visited)
			if flow > 0 {
				e.cap -= flow
				g.adj[e.to][e.rev].cap += flow
				return flow
			}
		}
	}
	return 0
}

// FordFulkerson computes max flow from s to t
func (g *Graph) FordFulkerson(s, t int) int {
	maxFlow := 0
	for {
		visited := make([]bool, g.n+1)
		flow := g.dfs(s, t, 1<<30, visited)
		if flow == 0 {
			break
		}
		maxFlow += flow
	}
	return maxFlow
}

func main() {
	file, err := os.Open("data.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening data.txt: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	type RawEdge struct{ u, v, cap int }
	var edges []RawEdge
	maxNode := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var u, v, cap int
		_, err := fmt.Sscanf(line, "%d %d %d", &u, &v, &cap)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Skipping invalid line: %q\n", line)
			continue
		}
		edges = append(edges, RawEdge{u, v, cap})
		if u > maxNode {
			maxNode = u
		}
		if v > maxNode {
			maxNode = v
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	g := NewGraph(maxNode)
	for _, e := range edges {
		g.AddEdge(e.u, e.v, e.cap)
	}

	source := 1
	sink := maxNode

	fmt.Printf("Graph: %d nodes, %d undirected edges\n", maxNode, len(edges))
	fmt.Printf("Source: %d, Sink: %d\n\n", source, sink)
	fmt.Println("Edge list (u -- v, capacity):")
	for _, e := range edges {
		fmt.Printf("  %2d -- %2d,  cap = %d\n", e.u, e.v, e.cap)
	}

	maxFlow := g.FordFulkerson(source, sink)
	fmt.Printf("\nMax Flow (node %d -> node %d): %d\n", source, sink, maxFlow)
}
