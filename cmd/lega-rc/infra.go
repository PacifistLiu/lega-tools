package main

import (
	"flag"
	"fmt"
	"lega-tools/internal/conncook"
	"log"
	"os"
)

var (
	flagHelp  = false
	flagAgent = ""
)

func usage() {
	fmt.Fprint(flag.CommandLine.Output(), Synopsis)
	flag.PrintDefaults()
	fmt.Fprint(flag.CommandLine.Output(), ExampleUsage)
	cmds, commandOptions := getCommandDescription()
	commandOptionsString := ""
	for _, cmd := range cmds {
		commandOptionsString += fmt.Sprintf("\t%s\t%s\n", cmd, commandOptions[cmd])
	}
	fmt.Fprint(flag.CommandLine.Output(), commandOptionsString)

}

// doCmdline, handle flags and args, return dirs to scan
func doCmdline() {

	log.SetPrefix("")
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	flag.BoolVar(&flagHelp, "h", flagHelp, "help")
	flag.StringVar(&flagAgent, "a", flagAgent, "Print output as JSON")

	flag.Usage = usage
	flag.Parse()

	if flagHelp {
		usage()
		os.Exit(0)
	}

	if flagAgent == "" {
		fmt.Println("no agent specified")
		os.Exit(1)
	}

	if len(flag.Args()) == 0 {
		fmt.Println("no input arguments")
		os.Exit(1)
	}

	devices := conncook.Devices{}
	devices.Get()
	commandMap := getCommands()

	payloads := [][]byte{}
	for _, cmd := range flag.Args() {
		if cmd != "pw" {
			payloads = append(payloads, commandMap[cmd])
		} else {
			payloads = append(payloads, commandMap["1"], commandMap["1"], commandMap["0"], commandMap["9"])
		}
	}

	r, err := conncook.Conn(devices[flagAgent].Ip, payloads...)
	fmt.Println(r)
	if err != nil {
		log.Fatal(err)
	}
	os.Exit(0)

}
