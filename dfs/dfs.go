package dfs

import (
	"Practise/graph"
	"Practise/stack"
)

func Search(graph *graph.Graph, target graph.Vertex) bool {
	stack := stack.Initialize()

	explore := make([]bool, len(graph.Vertexs))

	vertexs := graph.Vertexs
	if len(vertexs) == 0 {
		return false // there are no vertex
	}

	stack.Push(0) // root where to start
	for !stack.IsEmpty() {
		if graph.Vertexs[stack.Peek().Data] == target {
			return true
		} else {
			explore[stack.Peek().Data] = true

		}

		childList := graph.AdjacencyMatrix[stack.Peek().Data]
		stack.Pop()

		childIndex := 0
		for _, child := range childList {
			if child == 1 && !explore[childIndex] {
				stack.Push(childIndex)
			}
			childIndex++
		}

	}

	return false
}
