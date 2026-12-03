package main

import (
	"fmt"
	"os"
)

func loadData() []byte {
	data, err := os.ReadFile("data.txt")
	if err != nil {
		panic(err)
	}

	return data
}

func main() {
	path := []rune("roygbv")

	data := loadData()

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
