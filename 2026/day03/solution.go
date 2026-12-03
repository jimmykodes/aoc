package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	board, err := loadBoard("input.txt")
	if err != nil {
		panic(err)
	}

	var trees []*Tree
	for _, row := range board {
		for _, tree := range row {
			if tree != nil {
				trees = append(trees, tree)
			}
		}
	}

	squares := 0
	var rotSquares []*Square

	for i, TL := range trees {
		if i+1 >= len(trees) {
			break
		}
		for _, TR := range trees[i+1:] {
			dx, dy := distance(TL, TR)
			if dy < 0 || dx < 0 {
				continue
			}
			BL := board.Tree(TL.X+dy, TL.Y-dx)
			BR := board.Tree(TR.X+dy, TR.Y-dx)
			if BL != nil && BR != nil {
				if TL.Y == TR.Y {
					squares++
				}
				s := Square{Corners: [4]*Tree{TL, TR, BR, BL}}
				if !slices.ContainsFunc(rotSquares, func(other *Square) bool {
					for range 4 {
						s.Rotate()
						if other.EQ(&s) {
							return true
						}
					}
					return false
				}) {
					rotSquares = append(rotSquares, &s)
				}
			}
		}
	}
	println(squares)
	println(len(rotSquares))
}

const (
	TopLeft = iota
	TopRight
	BottomRight
	BottomLeft
)

type (
	Tree struct {
		X, Y int
	}
	Square struct {
		Corners [4]*Tree
	}
	Board [][]*Tree
	Line  [2]*Tree
)

func distance(t1, t2 *Tree) (int, int) {
	return t2.X - t1.X, t2.Y - t1.Y
}

func (t Tree) String() string {
	return fmt.Sprintf("(%d, %d)", t.X, t.Y)
}

func (b Board) Tree(x, y int) *Tree {
	if x >= 0 && x < len(b[0]) && y >= 0 && y < len(b) {
		return b[y][x]
	}
	return nil
}

func (s Square) String() string {
	var sb strings.Builder
	sb.WriteString(s.Corners[TopLeft].String())
	sb.WriteString(s.Corners[TopRight].String())
	sb.WriteRune('\n')
	sb.WriteString(s.Corners[BottomLeft].String())
	sb.WriteString(s.Corners[BottomRight].String())
	return sb.String()
}

func (s *Square) Rotate() {
	tl, tr, br, bl := s.Corners[0], s.Corners[1], s.Corners[2], s.Corners[3]
	s.Corners = [4]*Tree{bl, tl, tr, br}
}

func (s *Square) EQ(other *Square) bool {
	return s.Corners[0] == other.Corners[0] &&
		s.Corners[1] == other.Corners[1] &&
		s.Corners[2] == other.Corners[2] &&
		s.Corners[3] == other.Corners[3]
}

func (b Board) String() string {
	var sb strings.Builder
	for _, row := range b {
		for _, tree := range row {
			if tree == nil {
				sb.WriteRune('.')
			} else {
				sb.WriteRune('#')
			}
		}
		sb.WriteRune('\n')
	}
	return sb.String()
}

func loadBoard(file string) (Board, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	board := make(Board, len(lines))
	for y, line := range lines {
		board[y] = make([]*Tree, len(line))
		for x, char := range line {
			if char == '#' {
				t := Tree{X: x, Y: y}
				board[y][x] = &t
			}
		}
	}
	return board, nil
}
