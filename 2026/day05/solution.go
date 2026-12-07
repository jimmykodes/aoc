package main

import (
	"math"
	"strconv"
)

var (
	test = []Button{
		AppendBtn(9),
		MultBtn(9),
		DivBtn(2),
		TransformBtn(1, 9),
		Oct(),
		Backspace(),
	}
	input = []Button{
		DivBtn(3),
		MultBtn(9),
		TransformBtn(1, 9),
		MultBtn(6),
		Backspace(),
		Oct(),
		AppendBtn(3),
		TransformBtn(0, 9),
		AppendBtn(6),
	}
)

func main() {
	p1(input)
	p2(input)
}

type item struct {
	num  int
	iter int
}

func p1(buttons []Button) {
	stack := []*item{{}}
	var num *item
	out := map[int]struct{}{}
	for len(stack) > 0 {
		num, stack = stack[0], stack[1:]
		for _, btn := range buttons {
			n := btn.Apply(num.num)
			if _, ok := out[n]; ok || n >= 10000 {
				continue
			}
			out[n] = struct{}{}
			iterCount := num.iter + 1
			if iterCount < 3 {
				stack = append(stack, &item{num: n, iter: num.iter + 1})
			}
		}
	}
	var sum int
	for k := range out {
		sum += k
	}
	println(sum)
}

func p2(buttons []Button) {
	stack := []int{0}
	var num int
	out := map[int]struct{}{}
	for len(stack) > 0 {
		num, stack = stack[0], stack[1:]
		for _, btn := range buttons {
			n := btn.Apply(num)
			if _, ok := out[n]; ok || n >= 10000 {
				continue
			}
			out[n] = struct{}{}
			stack = append(stack, n)
		}
	}
	var sum int
	for k := range out {
		sum += k
	}
	println(sum)
}

type Button interface {
	Apply(int) int
}

type ButtonFunc func(int) int

func (f ButtonFunc) Apply(i int) int {
	return f(i)
}

func AppendBtn(v int) ButtonFunc {
	return func(i int) int {
		if i == 0 {
			return v
		}
		out, _ := strconv.Atoi(strconv.Itoa(i) + strconv.Itoa(v))
		return out
	}
}

func MultBtn(v int) ButtonFunc {
	return func(i int) int {
		return v * i
	}
}

func DivBtn(v int) ButtonFunc {
	return func(i int) int {
		return int(math.Floor(float64(i) / float64(v)))
	}
}

func TransformBtn(a, b int) ButtonFunc {
	aStr := strconv.Itoa(a)[0]
	bStr := strconv.Itoa(b)[0]
	return func(i int) int {
		if i == 0 && aStr == '0' {
			return b
		}
		str := []byte(strconv.Itoa(i))
		for i, r := range str {
			if r == aStr {
				str[i] = bStr
			}
		}
		out, _ := strconv.Atoi(string(str))
		return out
	}
}

func Backspace() ButtonFunc {
	return func(i int) int {
		str := strconv.Itoa(i)
		if len(str) == 1 {
			return 0
		}
		out, _ := strconv.Atoi(str[:len(str)-1])
		return out
	}
}

func Oct() ButtonFunc {
	return func(i int) int {
		out, _ := strconv.Atoi(strconv.FormatInt(int64(i), 8))
		return out
	}
}
