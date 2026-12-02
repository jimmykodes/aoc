package main

import (
	"bytes"
	"os"
)

func main() {
	if err := p2(); err != nil {
		return
	}
}

func getProgram(filename string) ([]byte, error) {
	program, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return bytes.TrimSpace(program), nil
}

func p1() error {
	program, err := getProgram("input.txt")
	if err != nil {
		return err
	}
	pos := &r
	dist := 0
	for _, r := range program {
		next := lookup[r]
		switch pos {
		case next:
			dist += 6
		default:
			for pos != next {
				pos = pos.Next
				dist++
			}
		}
	}
	println(dist)
	return nil
}

func p2() error {
	program, err := getProgram("input.txt")
	if err != nil {
		return err
	}
	println((len(program) * 6) - 5)
	counts := make(map[byte]int)
	for _, b := range program {
		counts[b]++
	}
	dist := 0
	dist += counts['r'] * 6
	dist += counts['v'] * 6
	dist--
	dist += counts['b'] * 6
	dist--
	dist += counts['g'] * 6
	dist--
	dist += counts['y'] * 6
	dist--
	dist += counts['o'] * 6
	dist--
	println(dist)
	return nil
}

type Waypoint struct {
	Label byte
	Next  *Waypoint
}

var (
	r, o, y, g, b, v Waypoint
	lookup           = map[byte]*Waypoint{
		'r': &r,
		'o': &o,
		'y': &y,
		'g': &g,
		'b': &b,
		'v': &v,
	}
)

func init() {
	r.Label = 'r'
	r.Next = &o

	o.Label = 'o'
	o.Next = &y

	y.Label = 'y'
	y.Next = &g

	g.Label = 'g'
	g.Next = &b

	b.Label = 'b'
	b.Next = &v

	v.Label = 'v'
	v.Next = &r
}

