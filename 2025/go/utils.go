package main

import "fmt"

const (
	InputDataPath  string = "../data/inp"
	OutputDataPath string = "../data/out/"
)

func loadInput(day string) string {
	fmt.Print("This is your input for day", day)
	return "Hello"
}
