package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
)

func loadData() []byte {
	data, err := os.ReadFile("data.txt")
	if err != nil {
		panic(err)
	}

	return data
}

func getPrioritySetFor(c rune) (res []rune) {
	res = make([]rune, 0, 6)
	ps := []rune("roygbv")

	idx := slices.Index(ps, c)

	slices.Reverse(ps[:idx+1])
	res = append(res, ps[:idx+1]...)
	slices.Reverse(ps[idx+1:])
	res = append(res, ps[idx+1:]...)

	return res
}

func indexAll(data []byte, r rune) (res []int) {
	for idx, d := range data {
		if d == byte(r) {
			res = append(res, idx)
		}
	}

	return
}

func bubbleUp(data []byte, c rune) {

	r, w := 0, 0

	for r <= len(data)-1 {
		if data[r] != byte(c) {
			r++
			continue
		}

		data[w], data[r] = data[r], data[w]
		w, r = w+1, r+1

	}
}

// either use recursion or something else but use it in combination with buuble
func sortForDistance(data []byte) {

	var starting rune

outer:
	for _, r := range "roygbv" {
		rIndexes := indexAll(data, r)
		if len(rIndexes) != 0 {
			starting = r
			bubbleUp(data, r)
			break
		}

		ps := getPrioritySetFor(r)
		for _, d := range ps[slices.Index(ps, r)+1:] {
			rIndexes := indexAll(data, d)
			if len(rIndexes) != 0 {
				starting = d
				bubbleUp(data, r)
				break outer
			}
		}
	}

	fmt.Println(string(starting))
}

func main() {
	data := loadData()
	data = bytes.TrimSpace(data)

	// start
	// bubble up starting, get pset, find next bubbler
	// bubble up starting, get pset, find next bubbler
	bubbleUp(data, 'r')
	bubbleUp(data[1:], 'v')
	bubbleUp(data[2:], 'g')
	bubbleUp(data[3:], 'y')
	bubbleUp(data[6:], 'o')

	fmt.Println(string(data))

	path := []rune("roygbv")
	totalSteps := 0
	pointerIdx := 0
	for _, p := range data {
		for {
			totalSteps++

			if pointerIdx >= len(path)-1 {
				pointerIdx = 0
			} else {
				pointerIdx++
			}

			if path[pointerIdx] == rune(p) {
				break
			}
		}
	}

	fmt.Println(totalSteps)
}
