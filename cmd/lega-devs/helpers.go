package main

import (
	"lega-tools/internal/conncook"
	"maps"
	"slices"
	"strings"
)

// getInputSourceMap maps device response on input Signal type
func getInputSourceMap() map[string]string {
	inputSourceMap := map[string]string{
		"0":  "Android",
		"5":  "VGA",
		"8":  "HDMI1",
		"9":  "HDMI2",
		"10": "HDMI3",
		"12": "DP",
		"14": "OPS",
		"16": "USB-C",
	}
	return inputSourceMap
}

// filter final printing list
func filterOfflineDevices(resultMsg ResultMsg) []string {
	devices := []string{}
	for _, device := range slices.Collect(maps.Keys(resultMsg)) {
		if resultMsg[device].Timeout && !flagInclOff {
			continue
		} else {
			devices = append(devices, device)
		}
	}
	return devices
}

// getDevices() fetches info all requested devices
func getDevices() (conncook.Devices, error) {
	devicesIn := conncook.Devices{}
	devicesIn.Get()
	devicesOut := conncook.Devices{}
	var match bool
	var exclude bool

	if len(flagExclude) > 0 {
		exclude = true
	}

	if len(flagMatch) > 0 {
		match = true
	}

	for device, _ := range devicesIn {

		deviceWasSkipped := false

		// if -v was requested, look for matchpattern and EXCLUDE it if match
		// is found. break to avoid double additions
		if exclude {
			for _, matchpattern := range flagExclude {
				if strings.Contains(device, matchpattern) {
					deviceWasSkipped = true
					break
				}
			}
		}

		// if -m was requested, look for matchpattern and INCLUDE if match
		// is found. Break to avoid double additions
		if match && !deviceWasSkipped {
			for _, matchpattern := range flagMatch {
				if strings.Contains(device, matchpattern) {
					devicesOut[device] = devicesIn[device]
					break
				}
			}
		}

		// add if neither device was skipped nor matching is active
		if !match && !deviceWasSkipped {
			devicesOut[device] = devicesIn[device]
		}
	}
	//return deviceMap
	return devicesOut, nil
}
