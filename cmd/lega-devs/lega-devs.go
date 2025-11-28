package main

import (
	"os"
)

const (
	Synopsis     = "A script to show active input for Legamaster displays.\n\n"
	ExampleUsage = `

Example: lega-devs [OPTIONS]
`
)

func main() {
	result := doCmdline()
	printResult(os.Stdout, result)
}
