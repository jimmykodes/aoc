package main

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

type Node struct {
	ID        int
	Neighbors []*Node
}

func (n Node) IsEdge() bool {
	return len(n.Neighbors) == 3
}

func (n Node) IsCorner() bool {
	return len(n.Neighbors) == 2
}

func (n Node) String() string {
	neighbors := []string{}
	for _, ne := range n.Neighbors {
		neighbors = append(neighbors, fmt.Sprintf("%4d", ne.ID))
	}
	return fmt.Sprintf("Node: {ID: %d, Neighbors: %+v}", n.ID, neighbors)
}

func main() {
	// p1()
	p2()
}

func p2() {
	nodes := parse("input.txt")
	var stack []*Node
	for _, node := range nodes {
		if node.IsCorner() {
			stack = append(stack, node)
			break
		}
	}
	nodeMap := make(map[int]*Node, len(nodes))
	for _, node := range nodes {
		nodeMap[node.ID] = node
	}

	counts := map[int]int{}
	var n *Node
	for len(stack) > 0 {
		n, stack = stack[0], stack[1:]
		for _, neighbor := range n.Neighbors {
			nid := neighbor.ID
			oldCount, ok := counts[nid]
			if ok {
				// we've seen this node already, check if we're getting there faster
				newCount := counts[n.ID] + 1
				if newCount < oldCount {
					// we got there faster
					// so we should record the new count
					// and then add the value to the stack
					counts[nid] = newCount
					stack = append(stack, neighbor)
				}
			} else {
				// we've never seen this node
				// get the count and add it to the stack
				counts[nid] = counts[n.ID] + 1
				stack = append(stack, neighbor)
			}
		}
	}
	fmt.Println(nodeMap[1], counts[1])
	fmt.Println(nodeMap[2], counts[2])
	fmt.Println(nodeMap[3], counts[3])
	fmt.Println(nodeMap[2026], counts[2026])
}

func p1() {
	nodes := parse("input.txt")
	var stack []*Node
	for _, node := range nodes {
		if node.IsCorner() {
			stack = append(stack, node)
		}
	}

	counts := map[int]int{}
	var n *Node
	for len(stack) > 0 {
		n, stack = stack[0], stack[1:]
		if n.IsCorner() || n.IsEdge() {
			counts[n.ID] = 0
		}
		for _, neighbor := range n.Neighbors {
			nid := neighbor.ID
			oldCount, ok := counts[nid]
			if ok {
				// we've seen this node already, check if we're getting there faster
				if !neighbor.IsEdge() && !neighbor.IsCorner() {
					// but only check if it isn't an edge or corner, we can't
					// get there any faster.
					newCount := counts[n.ID] + 1
					if newCount < oldCount {
						// we got there faster
						// so we should record the new count
						// and then add the value to the stack
						counts[nid] = newCount
						stack = append(stack, neighbor)
					}
				}
			} else {
				// we've never seen this node
				// get the count and add it to the stack
				var newCount int
				if !neighbor.IsEdge() && !neighbor.IsCorner() {
					newCount = counts[n.ID] + 1
				}
				counts[nid] = newCount
				stack = append(stack, neighbor)
			}
		}
	}
	for _, node := range nodes {
		if node.IsCorner() || node.IsEdge() {
			continue
		}
		// something about this should be like 2 of the counts are half of the other two counts (maybe -1)?
		// but also needs to be large, just have 3, 3, 5, 5 does not mean its the middle...
		n0 := counts[node.Neighbors[0].ID]
		n1 := counts[node.Neighbors[1].ID]
		n2 := counts[node.Neighbors[2].ID]
		n3 := counts[node.Neighbors[3].ID]
		if n0 == n1 && n1 == n2 && n2 == n3 {
			fmt.Println("done", node, n0, n1, n2, n3)
			return
		}
	}
	fmt.Println("no solution found")
}

func parse(file string) []*Node {
	data, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	nodeMap := map[int]*Node{}
	for _, line := range lines {
		idData, linkData, _ := bytes.Cut(line, []byte{'-'})
		id := btoi(idData)
		node, ok := nodeMap[id]
		if !ok {
			nodeMap[id] = &Node{ID: id}
			node = nodeMap[id]
		}
		for _, d := range bytes.Split(linkData, []byte{','}) {
			linkID := btoi(d)
			other, ok := nodeMap[linkID]
			if !ok {
				nodeMap[linkID] = &Node{ID: linkID}
				other = nodeMap[linkID]
			}
			node.Neighbors = append(node.Neighbors, other)
			other.Neighbors = append(other.Neighbors, node)
		}
	}

	nodes := slices.Collect(maps.Values(nodeMap))
	slices.SortFunc(nodes, func(a, b *Node) int { return cmp.Compare(a.ID, b.ID) })
	return nodes
}

func btoi(b []byte) int {
	out, err := strconv.Atoi(string(b))
	if err != nil {
		panic(err)
	}
	return out
}
