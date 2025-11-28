package main

import (
	"flag"
	"fmt"
	"lega-tools/internal/conncook"
	"lega-tools/internal/crate"
	"log"
	"net"
	"os"
	"strings"
	"sync"
)

var (
	flagHelp = false
)

func usage() {
	fmt.Fprint(flag.CommandLine.Output(), Synopsis)
	flag.PrintDefaults()
	fmt.Fprint(flag.CommandLine.Output(), ExampleUsage)
}

// doCmdline, handle flags and args, return dirs to scan
func doCmdline() {

	log.SetPrefix("")
	log.SetOutput(os.Stderr)
	log.SetFlags(0)
	flag.BoolVar(&flagHelp, "h", flagHelp, "help")

	flag.Usage = usage
	flag.Parse()

	if flagHelp {
		usage()
		os.Exit(0)
	}

	agents := flag.Args()

	osStdinStats, err := os.Stdin.Stat()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
	if osStdinStats.Mode()&os.ModeNamedPipe != 0 {
		agents = append(agents, crate.ReadLines(os.Stdin)...)
	}

	for i, host := range agents {
		agents[i] = strings.TrimSpace(host)
	}

	agents = crate.Compact(agents)

	// payload shutdown
	shutdown := []byte{0x02, 0x50, 0x57, 0x44, 0x3A, 0x30, 0x30, 0x30, 0x03}
	devices := conncook.Devices{}
	devices.Get()
	runJob(devices, agents, shutdown)
}

// establish connections concurrently
func runJob(devices conncook.Devices, requestedDevices []string, payload ...[]byte) {
	var wg sync.WaitGroup
	wg.Add(len(requestedDevices))
	for _, device := range requestedDevices {
		go func() {
			defer wg.Done()
			_, err := conncook.Conn(devices[device].Ip, payload...)
			if err != nil {
				netErr, ok := err.(net.Error)
				if ok && netErr.Timeout() {
					log.Printf("%s: %v", device, err)
				} else {
					log.Fatal(err)
					os.Exit(1)
				}
			}
		}()
	}
	wg.Wait()
}
