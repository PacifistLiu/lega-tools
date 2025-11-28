package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"slices"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

func printResult(w io.Writer, resultMsg ResultMsg) {
	switch {
	case flagAsJson:
		printJSON(w, resultMsg)
	case flagAsTable:
		printTabular(w, resultMsg)
	default:
		printList(w, resultMsg)
	}
}

func printJSON(w io.Writer, resultMsg ResultMsg) {
	js, err := json.MarshalIndent(resultMsg, "", "  ")
	if err != nil {
		log.Printf("ERROR marshaling data: %v, %v", resultMsg, err)
		return
	}

	fmt.Fprintln(w, string(js))
}

func printList(w io.Writer, resultMsg ResultMsg) {
	devices := filterOfflineDevices(resultMsg)
	if len(devices) == 0 {
		fmt.Println("No devices found")
		return
	}

	//devices := slices.Collect(maps.Keys(resultMsg))
	slices.Sort(devices)
	for _, device := range devices {
		//if !resultMsg[device].Timeout {
		fmt.Fprintln(w, device)
		//}
	}
}

func printTabular(w io.Writer, resultMsg ResultMsg) {
	devices := filterOfflineDevices(resultMsg)
	if len(devices) == 0 {
		fmt.Println("No devices found")
		return
	}

	fmt.Fprintln(w)

	tw := table.NewWriter()

	// don't transform the header to UpperCase
	noUpperCaseStyle := table.StyleDefault
	noUpperCaseStyle.Format.Header = text.FormatDefault

	tw.SetStyle(noUpperCaseStyle)

	tw.AppendHeader(table.Row{
		"Device",
		"InputSignal",
		"Model",
		"Panel",
		//"PowerStatus",
		"SoftwareVersion",
		//"WorkTime",
		"Ip",
		"MAC",
	})

	for _, device := range devices {
		//if resultMsg[device].Timeout && !flagInclOff {
		//	continue
		//} else {
		tw.AppendRow(table.Row{
			device,
			resultMsg[device].InputSignal,
			resultMsg[device].Model,
			resultMsg[device].Panel,
			resultMsg[device].SoftwareVersion,
			resultMsg[device].Ip,
			resultMsg[device].Mac,
		})
		//}
	}
	tw.SortBy([]table.SortBy{{Name: "Device", Mode: table.AscAlphaNumeric}})

	fmt.Fprintln(w, tw.Render())
}
