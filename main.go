package main

import (
	"Practise/dfs"
	"Practise/graph"
	"fmt"
)

func main() {
	graph := graph.Initialize([]graph.Vertex{"A", "B", "C", "D"})

	graph.ConnectEdge(0, 1)
	graph.ConnectEdge(0, 2)
	graph.ConnectEdge(0, 3)
	graph.ConnectEdge(1, 2)

	fmt.Println(graph.Vertexs)

	for i := range graph.AdjacencyMatrix {
		fmt.Println(graph.AdjacencyMatrix[i])
	}

	fmt.Println(dfs.Search(graph, "D"))

}
