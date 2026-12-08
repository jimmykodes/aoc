package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// this solution assumes you've run `preprocess.sh` over the input first

func main() {
	p1("input.txt")
	p2("input.txt")
}

const (
	at      byte = '='
	between byte = '~'
	delta   byte = '*'
)

func p2(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	instructions := make(map[string][]Instruction, len(lines))
	for _, line := range lines {
		parts := strings.Split(string(line), " ")
		ident := parts[0]
		switch parts[1][0] {
		case at:
			x, _ := strconv.Atoi(parts[2])
			y, _ := strconv.Atoi(parts[3])
			instructions[ident] = append(instructions[ident], &At{Ident: ident, X: x, Y: y})
		case between:
			instructions[ident] = append(instructions[ident], &Between{
				Ident: ident,
				A:     parts[2],
				B:     parts[3],
			})
		case delta:
			x, _ := strconv.Atoi(parts[2])
			y, _ := strconv.Atoi(parts[3])
			instructions[ident] = append(instructions[ident], &Delta{
				Ident: ident,
				From:  parts[4],
				Dx:    x,
				Dy:    y,
			})
		}
	}

	nodeMap := make(map[string]*Node, len(lines))

	ID := "X"
	if _, ok := instructions[ID]; !ok {
		panic(fmt.Sprintf("%s does not exist", ID))
	}

	stack := append([]Instruction{}, instructions[ID]...)
	var op Instruction
	for len(stack) > 0 {
		op, stack = stack[0], stack[1:]
		if op == nil {
			panic("nil op")
		}
		if more := op.Resolve(nodeMap, instructions); len(more) > 0 {
			// couldn't run the operation
			// put it on the end of the stack
			// and come back to it after we've done more work.
			stack = append(stack, more...)
			stack = append(stack, op)
		}
	}
	fmt.Println(nodeMap[ID])
}

func p1(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	instructions := make(map[string][]Instruction, len(lines))
	for _, line := range lines {
		parts := strings.Split(string(line), " ")
		ident := parts[0]
		switch parts[1][0] {
		case at:
			x, _ := strconv.Atoi(parts[2])
			y, _ := strconv.Atoi(parts[3])
			instructions[ident] = append(instructions[ident], &At{Ident: ident, X: x, Y: y})
		case between:
			instructions[ident] = append(instructions[ident], &Between{
				Ident: ident,
				A:     parts[2],
				B:     parts[3],
			})
		case delta:
			x, _ := strconv.Atoi(parts[2])
			y, _ := strconv.Atoi(parts[3])
			instructions[ident] = append(instructions[ident], &Delta{
				Ident: ident,
				From:  parts[4],
				Dx:    x,
				Dy:    y,
			})
		}
	}
	nodeMap := make(map[string]*Node, len(lines))
	stack := []Instruction{instructions["SHOVEL"][0]}
	var op Instruction
	for len(stack) > 0 {
		op, stack = stack[0], stack[1:]
		if more := op.Resolve(nodeMap, instructions); len(more) > 0 {
			// couldn't run the operation
			// put it on the end of the stack
			// and come back to it after we've done more work.
			stack = append(stack, more...)
			stack = append(stack, op)
		}
	}
	fmt.Println(nodeMap["SHOVEL"])
}

type Node struct {
	Ident string
	X, Y  int
}

type Instruction interface {
	Resolve(nodeMap map[string]*Node, instructions map[string][]Instruction) []Instruction
}

type At struct {
	Ident string
	X, Y  int
}

// Resolve implements [Instruction].
func (a *At) Resolve(nodeMap map[string]*Node, instructions map[string][]Instruction) []Instruction {
	nodeMap[a.Ident] = &Node{Ident: a.Ident, X: a.X, Y: a.Y}
	return nil
}

type Between struct {
	Ident string
	A, B  string
}

// Resolve implements [Instruction].
func (b *Between) Resolve(nodeMap map[string]*Node, instructions map[string][]Instruction) []Instruction {
	aNode, aOK := nodeMap[b.A]
	bNode, bOK := nodeMap[b.B]
	var out []Instruction
	if !aOK {
		aInst, ok := instructions[b.A]
		if !ok {
			panic(b.A + " missing instruction")
		}
		out = append(out, aInst...)
	}
	if !bOK {
		bInst, ok := instructions[b.B]
		if !ok {
			panic(b.B + " missing instruction")
		}
		out = append(out, bInst...)
	}
	if len(out) == 0 {
		nodeMap[b.Ident] = &Node{Ident: b.Ident, X: (aNode.X + bNode.X) / 2, Y: (aNode.Y + bNode.Y) / 2}
	}
	return out
}

type Delta struct {
	Ident  string
	From   string
	Dx, Dy int
}

// Resolve implements [Instruction].
func (d *Delta) Resolve(nodeMap map[string]*Node, instructions map[string][]Instruction) []Instruction {
	from, ok := nodeMap[d.From]
	if !ok {
		inst, ok := instructions[d.From]
		if !ok {
			panic(d.From + " missing instruction")
		}
		return inst
	}
	nodeMap[d.Ident] = &Node{Ident: d.Ident, X: from.X + d.Dx, Y: from.Y + d.Dy}
	return nil
}
