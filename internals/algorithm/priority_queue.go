package algorithm

import "container/heap"

// Heap with pointer to Vulnerability struct
type PriorityQueue []*Vulnerability

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Severity > pq[j].Severity
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	vuln := x.(*Vulnerability)
	*pq = append(*pq, vuln)
}

func (pq *PriorityQueue) Pop() any {
	// Get len of priority queue
	currentQueue := *pq
	n := len(currentQueue)

	// Gather top ranked vulnerability
	vuln := currentQueue[n-1]
	currentQueue[n-1] = nil  // Empty the removed space in queue
	*pq = currentQueue[:n-1] // Decreases the queue size by 1

	return vuln
}

var _ heap.Interface = (*PriorityQueue)(nil) // Ensure pq uses correct heap interface
