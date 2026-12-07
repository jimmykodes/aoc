package main

import (
	"fmt"
	"iter"
	"math"
	"slices"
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
	out := make(map[int][]Button)
	for p := range Perms(input, 3) {
		i := 0
		for _, b := range p {
			i = b.Apply(i)
		}
		out[i] = p
	}

	var sum int
	for k := range out {
		sum += k
	}
	fmt.Println(out)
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

func Perms[T any](s []T, k int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		var wrapped bool
		for l := k; l > 0; l-- {
			ptrs := make([]int, l)
			out := make([]T, l)
			for {
				if slices.Equal(ptrs, make([]int, l)) {
					if wrapped {
						return
					}
					wrapped = true
				}
				for idx := range l {
					out[idx] = s[ptrs[idx]]
				}
				if !yield(out) {
					return
				}
				ptrs[0]++
				for i, ptr := range ptrs {
					if ptr >= len(s) {
						ptrs[i] = ptr % len(s)
						if i+1 >= len(ptrs) {
							break
						}
						ptrs[i+1]++
					}
				}
			}
		}
	}
}
