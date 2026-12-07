package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	if err := run("test.txt"); err != nil {
		panic(err)
	}
}

func run(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte{'\n'})
	barcodes := make([]Barcode, len(lines))
	for i, line := range lines {
		if err := barcodes[i].UnmarshalText(line); err != nil {
			return err
		}
	}
	total := 0
	for _, barcode := range barcodes {
		best := len(barcode)
		for i := range len(barcode) {
			a, b := barcode.rSplit(i)
			if a.EQ(b) {
				best = len(barcode) - i
			}
			fmt.Println(a, b)
		}
		total += best
	}
	println(total)
	return nil
}

type Char int

const (
	Any Char = iota
	R
	O
	Y
	G
	B
	V
)

type Barcode []Char

func (b Barcode) EQ(other Barcode) bool {
	var bPtr, otherPtr int
	var exhaustedB, exhaustedOther bool
	for {
		if exhaustedB && exhaustedOther {
			return true
		}
		bChar := b[bPtr]
		var oChar Char
		if otherPtr >= len(other) {
			// off the end, can be anything
			oChar = Any
			exhaustedOther = true
		} else {
			oChar = other[otherPtr]
		}
		if bChar != Any && oChar != Any && bChar != oChar {
			return false
		}

		bPtr++
		otherPtr++

		bPtr %= len(b)
		if bPtr == 0 {
			exhaustedB = true
		}
	}
}

func (b Barcode) rSplit(idx int) (Barcode, Barcode) {
	rIdx := len(b) - idx
	return b[:rIdx], b[rIdx:]
}

func (b *Barcode) UnmarshalText(data []byte) error {
	out := make([]Char, len(data))
	for i, c := range data {
		switch c {
		case '?':
			out[i] = Any
		case 'r':
			out[i] = R
		case 'o':
			out[i] = O
		case 'y':
			out[i] = Y
		case 'g':
			out[i] = G
		case 'b':
			out[i] = B
		case 'v':
			out[i] = V
		default:
			return fmt.Errorf("invalid char: %q", c)
		}
	}
	*b = out
	return nil
}
