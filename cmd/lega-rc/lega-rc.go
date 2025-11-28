package main

const (
	Synopsis     = "A script to make remote key inputs for legamaster.\n\n"
	ExampleUsage = `

Example: lega-devs -a agent [COMMAND]

Available commands:
`
)

func main() {
	doCmdline()
}
