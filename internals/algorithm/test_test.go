package algorithm

/*
	This file is to test the queue and the heap functionality.
*/
import (
	"container/heap"
	"testing"
)

func TestPriorityQueue(t *testing.T) {
	pq := &PriorityQueue{}

	heap.Init(pq)

	heap.Push(pq, &Vulnerability{
		ID: "1", Severity: 4.5,
	})

	heap.Push(pq, &Vulnerability{
		ID: "2", Severity: 9.2,
	})

	heap.Push(pq, &Vulnerability{
		ID: "3", Severity: 6.8,
	})

	heap.Push(pq, &Vulnerability{
		ID: "4", Severity: 3.1,
	})

	expected := []float64{9.2, 6.8, 4.5, 3.1}

	for _, severity := range expected {
		vuln := heap.Pop(pq).(*Vulnerability)

		if vuln.Severity != severity {
			t.Errorf(
				"Expected %.1f, got %.1f",
				severity,
				vuln.Severity,
			)
		}
	}
}

func TestGraph(t *testing.T) {
	// Initialize the graph and inject it with test vulnerabalities
	graph := NewGraph()

	vuln1 := &Vulnerability{
		ID:       "cve-2007A",
		CWE:      "CWE-89",
		Severity: 6.7,
	}

	vuln2 := &Vulnerability{
		ID:       "cve-2010B",
		CWE:      "CWE-90",
		Severity: 10.0,
	}

	// Add vertex/nodes to graph
	graph.Nodes[vuln1.ID] = vuln1
	graph.Nodes[vuln2.ID] = vuln2

	// Add edge
	graph.Edges[vuln1.ID] = append(
		graph.Edges[vuln1.ID],
		Edge{
			To:     vuln2.ID,
			Weight: 0.95, // Similarity between vulnerabilities
		},
	)

	// Verifiy length
	if len(graph.Nodes) != 2 {
		t.Fatalf("Output expected 2 nodes, however it returned: %d", len(graph.Nodes))
	}

	// Check node 1
	if graph.Nodes["cve-2007A"].Severity != 6.7 {
		t.Fatalf("Node projected wrong severity")
	}

	// Check edge
	edges := graph.Edges["cve-2007A"]
	if len(edges) != 1 {
		t.Fatalf("Excpeted number of edges to be 1, the program returned %d", len(edges))
	}

}
