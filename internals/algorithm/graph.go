package algorithm

type Graph struct {
	Nodes map[string]*Vulnerability // Holds the Vulnerability details by ID
	Edges map[string][]Edge         // Maps each ID to another
}

type Edge struct {
	To     string  // Target Vul ID
	Weight float64 // Similarity between 2 vulnerabilities
}

func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[string]*Vulnerability),
		Edges: make(map[string][]Edge),
	}
}
