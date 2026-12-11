package main

import (
	"flag"
	"fmt"
	"os"
	"slices"

	"github.com/jimmykodes/cursor"
)

var c *cursor.Cursor

var colors = []func(){
	func() { c.RedBG() },
	func() { c.GreenBG() },
	func() { c.YellowBG() },
	func() { c.BlueBG() },
	func() { c.MagentaBG() },
	func() { c.CyanBG() },
	func() { c.WhiteBG() },
}

func main() {
	c = cursor.New(os.Stdout)
	p2()
}

func p2() {
	pw := PW{contents: []byte("abcde")}
	pw.original = slices.Clone(pw.contents)
	pw.Fill(5000)
}

func p1() {
	var (
		seed          string
		start, length int
	)

	flag.IntVar(&start, "start", 0, "start value")
	flag.IntVar(&length, "length", 0, "length value")
	flag.StringVar(&seed, "seed", "", "seed value")
	flag.Parse()

	pw := PW{contents: []byte(seed)}
	pw.Fill(start + length)
	fmt.Println(string(pw.contents[start-1 : start+length-1]))
}

type PW struct {
	iteration int
	contents  []byte
	original  []byte
}

func (p *PW) Fill(l int) {
	for len(p.contents) < l {
		p.iteration++
		start, end := p.iteration-1, (p.iteration*2)-1
		additional := slices.Clone(p.contents[start:end])
		slices.Reverse(additional)
		for _, char := range additional {
			idx := slices.Index(p.original, char)
			colors[idx]()
			fmt.Print(" ")
		}
		c.Clear()
		fmt.Println()

		p.contents = append(p.contents, additional...)
	}
}

func (p *PW) String() string {
	return string(p.contents)
}
