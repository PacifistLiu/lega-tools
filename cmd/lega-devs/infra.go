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

type Result struct {
	Device      string
	InputSignal string
	Ip          string
	Model       string
	Panel       string
	//PowerStatus     string
	SoftwareVersion string
	//WorkTime        string
	Mac     string
	Timeout bool
}

type ResultMsg map[string]Result

// custom flag to allow multiple usages upon function call. this is a slice of string
type multipleArgFlag []string

// flag packages type value interface requires String() method, actual output may only be relevant for debugging purpose, but return "" would work just fine
func (m *multipleArgFlag) String() string {
	return strings.Join(*m, ",")
}

// method to collect all args for multipleArgFlag
func (m *multipleArgFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

var (
	flagHelp    = false
	flagAsJson  = false
	flagAsTable = false
	flagInclOff = false
	flagMatch   multipleArgFlag
	flagExclude multipleArgFlag
)

func usage() {
	fmt.Fprint(flag.CommandLine.Output(), Synopsis)
	flag.PrintDefaults()
	fmt.Fprint(flag.CommandLine.Output(), ExampleUsage)
}

// doCmdline, handle flags and args, return dirs to scan
func doCmdline() ResultMsg {

	log.SetPrefix("")
	log.SetOutput(os.Stderr)
	log.SetFlags(0)

	flag.BoolVar(&flagHelp, "h", flagHelp, "help")
	flag.BoolVar(&flagAsJson, "j", flagAsJson, "Print output as JSON")
	flag.BoolVar(&flagAsTable, "t", flagAsTable, "Print output as table")
	flag.BoolVar(&flagInclOff, "off", flagInclOff, "Include offline devices")
	flag.Var(&flagMatch, "m", "match ANY  of this pattern(s)")
	flag.Var(&flagExclude, "v", "match NONE of this pattern(s)")

	flag.Usage = usage
	flag.Parse()

	if flagHelp {
		usage()
		os.Exit(0)
	}

	// payload inputsources
	inputSource := []byte{0x02, 0x49, 0x4E, 0x50, 0x3A, 0x3F, 0x03}
	// model
	//model := []byte{0x02, 0x4D, 0x44, 0x54, 0x3A, 0x3F, 0x03}
	//software version
	softwareVersion := []byte{0x02, 0x46, 0x56, 0x52, 0x3A, 0x3F, 0x03}
	// panel info
	panelInfo := []byte{0x02, 0x50, 0x4E, 0x4C, 0x3A, 0x3F, 0x03}
	// total work time
	//workTime := []byte{0x02, 0x53, 0x53, 0x53, 0x3A, 0x3F, 0x03}
	// Power Status
	//powerStatus := []byte{0x02, 0x50, 0x57, 0x44, 0x3A, 0x3F, 0x03}

	devices, err := getDevices()
	if err != nil {
		log.Fatal(err)
	}

	resultChan := runJob(devices, inputSource, panelInfo, softwareVersion)
	resultMap := make(ResultMsg, len(devices))

	for range devices {
		res := <-resultChan
		resultMap[res.Device] = res
	}

	for _, deviceAttributes := range resultMap {
		deviceAttributes.Device += ".media.uni-ulm.de"
	}
	return resultMap
}

// establish connections concurrently
func runJob(devices conncook.Devices, payload ...[]byte) <-chan Result {
	resultChan := make(chan Result)
	inputSourcesMap := getInputSourceMap()
	var wg sync.WaitGroup
	wg.Add(len(devices))

	for device, deviceInfo := range devices {
		go func() {
			defer wg.Done()
			resp, err := conncook.Conn(deviceInfo.Ip, payload...)

			if err != nil {
				netErr, ok := err.(net.Error)
				if ok && netErr.Timeout() {
					resultItem := Result{}
					resultItem.Device = device
					resultItem.Ip = deviceInfo.Ip
					resultItem.Mac = deviceInfo.Mac
					resultItem.Model = deviceInfo.Model
					resultItem.Timeout = true
					resultChan <- resultItem
				}
			}
			if err == nil {
				//resp = resp[1 : len(resp)-1]
				resultItem := Result{}
				resultItem.Device = device
				resultItem.Ip = deviceInfo.Ip
				resultItem.Mac = deviceInfo.Mac
				resultItem.Model = deviceInfo.Model
				resultItem.InputSignal = inputSourcesMap[resp[0]]
				resultItem.Panel = resp[1]
				resultItem.SoftwareVersion = crate.ShortenString(resp[2], "(")
				//resultItem.PowerStatus = resp[3]
				//resultItem.WorkTime = resp[4]
				resultItem.Timeout = false
				resultChan <- resultItem
			}
		}()
	}
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	return resultChan
}
