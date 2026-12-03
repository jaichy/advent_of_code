package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func LoadData() []int {
	data, err := os.Open("data.txt")
	if err != nil {
		panic(err)
	}

	res := make([]int, 0, 2017)
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		txt := scanner.Text()

		in, err := strconv.Atoi(txt)
		if err != nil {
			panic(err)
		}

		res = append(res, in)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return res
}

type typle[A, B any] struct {
	A A
	B B
}

func main() {
	data := LoadData()

	lm := make(map[int]int)
	for _, d := range data {
		lm[d]++
	}

	col := make([]typle[int, int], 0, 1000)

	for k, v := range lm {
		col = append(col, typle[int, int]{
			A: k,
			B: v,
		})
	}

	sort.Slice(col, func(i, j int) bool {
		return col[i].B < col[j].B // for star 2 just flip the comparitor
	})

	tot := 1 
	for _, v := range col[:3] {
		tot *= v.A
	}


	fmt.Println(tot)
}
