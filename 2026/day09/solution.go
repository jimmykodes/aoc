package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	p1()
	p2()
}

func p1() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	fill(lines)

	total := 0
	for y, line := range lines {
		for x := range line {
			total += printTime(lines, x, y)
		}
	}
	fmt.Println(total)
}

func p2() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	var expected int
	for _, line := range lines {
		for _, char := range line {
			if char != '#' {
				expected++
			}
		}
	}
	fill(lines)
	solve(lines, expected)
}

type Coord struct {
	X, Y int
}

func (c Coord) EQ(o *Coord) bool {
	if o == nil {
		return false
	}
	return c.X == o.X && c.Y == o.Y
}

func walk(lines [][]byte, x, y int) int {
	start := &Coord{x, y}
	cur := &Coord{x, y}
	var last *Coord
	var visited int
	for {
		char := lines[cur.Y][cur.X]
		visited++
		below := &Coord{cur.X, cur.Y + 1}
		above := &Coord{cur.X, cur.Y - 1}
		left := &Coord{cur.X - 1, cur.Y}
		right := &Coord{cur.X + 1, cur.Y}
		var opts [2]*Coord
		switch char {
		case '.':
			return -1
		case '|':
			opts = [2]*Coord{above, below}
		case '-':
			opts = [2]*Coord{left, right}
		case 'F':
			opts = [2]*Coord{right, below}
		case '7':
			opts = [2]*Coord{left, below}
		case 'L':
			opts = [2]*Coord{right, above}
		case 'J':
			opts = [2]*Coord{left, above}
		}
		for _, next := range opts {
			if next.EQ(last) {
				continue
			}
			if next.EQ(start) {
				// we looped. how long did it take?
				return visited
			}
			last, cur = cur, next
			break
		}
	}
}

func solve(lines [][]byte, expected int) {
	for y, line := range lines {
		for x, char := range line {
			if char != '.' {
				continue
			}
			for _, opt := range []byte{'|', '-', 'F', '7', 'J', 'L'} {
				if canPlace(lines, x, y, opt) {
					lines[y][x] = opt
					switch walk(lines, x, y) {
					case -1:
						solve(lines, expected)
					case expected:
						total := 0
						for y, line := range lines {
							for x := range line {
								total += printTime(lines, x, y)
							}
						}
						fmt.Println(total)
						return
					}
					lines[y][x] = '.'
				}
			}
			return
		}
	}
}

func canPlace(lines [][]byte, x, y int, n byte) bool {
	switch n {
	case '|':
		return canTop(lines, x, y) && canBottom(lines, x, y) && !mustLeft(lines, x, y) && !mustRight(lines, x, y)
	case '-':
		return canLeft(lines, x, y) && canRight(lines, x, y) && !mustTop(lines, x, y) && !mustBottom(lines, x, y)
	case 'F':
		return canRight(lines, x, y) && canBottom(lines, x, y) && !mustTop(lines, x, y) && !mustLeft(lines, x, y)
	case '7':
		return canLeft(lines, x, y) && canBottom(lines, x, y) && !mustRight(lines, x, y) && !mustTop(lines, x, y)
	case 'L':
		return canRight(lines, x, y) && canTop(lines, x, y) && !mustBottom(lines, x, y) && !mustLeft(lines, x, y)
	case 'J':
		return canLeft(lines, x, y) && canTop(lines, x, y) && !mustRight(lines, x, y) && !mustBottom(lines, x, y)
	}
	return false
}

func printTime(lines [][]byte, x, y int) int {
	charTime := map[byte]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	char := lines[y][x]
	return (1 + y + (1000 * x)) * charTime[char]
}

func mustTop(lines [][]byte, x, y int) bool {
	if y == 0 {
		// first row, nothing above
		return false
	}
	switch lines[y-1][x] {
	case '|', 'F', '7':
		return true
	default:
		return false
	}
}

func mustBottom(lines [][]byte, x, y int) bool {
	if y == len(lines)-1 {
		// last row, nothing below
		return false
	}
	switch lines[y+1][x] {
	case '|', 'L', 'J':
		return true
	default:
		return false
	}
}

func mustLeft(lines [][]byte, x, y int) bool {
	if x == 0 {
		// first col, nothing left
		return false
	}
	switch lines[y][x-1] {
	case '-', 'F', 'L':
		return true
	default:
		return false
	}
}

func mustRight(lines [][]byte, x, y int) bool {
	if x == len(lines[0])-1 {
		// last col, nothing right
		return false
	}
	switch lines[y][x+1] {
	case '-', '7', 'J':
		return true
	default:
		return false
	}
}

func canTop(lines [][]byte, x, y int) bool {
	if y == 0 {
		// first row, nothing above
		return false
	}
	return mustTop(lines, x, y) || lines[y-1][x] == '.'
}

func canBottom(lines [][]byte, x, y int) bool {
	if y == len(lines)-1 {
		// last row, nothing below
		return false
	}
	return mustBottom(lines, x, y) || lines[y+1][x] == '.'
}

func canLeft(lines [][]byte, x, y int) bool {
	if x == 0 {
		// first col, nothing left
		return false
	}
	return mustLeft(lines, x, y) || lines[y][x-1] == '.'
}

func canRight(lines [][]byte, x, y int) bool {
	if x == len(lines[0])-1 {
		// last col, nothing right
		return false
	}

	return mustRight(lines, x, y) || lines[y][x+1] == '.'
}

func fill(lines [][]byte) {
	edited := true
	for edited {
		edited = false
		for y, line := range lines {
			for x, char := range line {
				if char == '.' {
					t := canTop(lines, x, y)
					b := canBottom(lines, x, y)
					l := canLeft(lines, x, y)
					r := canRight(lines, x, y)
					switch {
					case t && b && l && r, t && b && l, t && b && r, t && l && r, b && l && r:
						//  many options, see if we can reduce it
						mt := mustTop(lines, x, y)
						mb := mustBottom(lines, x, y)
						mr := mustRight(lines, x, y)
						ml := mustLeft(lines, x, y)
						switch {
						case mt && mb:
							// |
							edited = true
							lines[y][x] = '|'
						case ml && mr:
							edited = true
							lines[y][x] = '-'
						case mt && mr:
							// L
							edited = true
							lines[y][x] = 'L'
						case mt && ml:
							// J
							edited = true
							lines[y][x] = 'J'
						case mb && mr:
							// F
							edited = true
							lines[y][x] = 'F'
						case mb && ml:
							// 7
							edited = true
							lines[y][x] = '7'
						default:
							continue
						}

					case t && b:
						edited = true
						lines[y][x] = '|'
					case l && r:
						edited = true
						lines[y][x] = '-'
					case l && t:
						edited = true
						lines[y][x] = 'J'
					case l && b:
						edited = true
						lines[y][x] = '7'
					case r && t:
						edited = true
						lines[y][x] = 'L'
					case r && b:
						edited = true
						lines[y][x] = 'F'
					}
				}
			}
		}
	}
}

