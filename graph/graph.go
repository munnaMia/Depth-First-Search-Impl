package graph

type Vertex string

type Graph struct {
	AdjacencyMatrix [][]int
	Vertexs         []Vertex
}

func (g *Graph) ConnectEdge(x, y int) {	
	g.AdjacencyMatrix[x][y] = 1
	g.AdjacencyMatrix[y][x] = 1
}

func Initialize(vertexs []Vertex) *Graph {
	length := len(vertexs)
	newAdjMatrix := make([][]int, length)

	for i := range length {
		newAdjMatrix[i] = make([]int, length)
	}

	return &Graph{
		AdjacencyMatrix: newAdjMatrix,
		Vertexs:         vertexs,
	}
}
