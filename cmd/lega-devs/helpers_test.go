package main

import (
	"lega-tools/internal/conncook"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_getDevices(t *testing.T) {
	// Save original filters and restore after tests
	origExclude := flagExclude
	origMatch := flagMatch
	defer func() {
		flagExclude = origExclude
		flagMatch = origMatch
	}()

	d := conncook.Devices{}
	d.Get()

	want1 := conncook.Devices{}
	want1["o26-5209-display"] = d["o26-5209-display"]
	want1["o26-5126-display"] = d["o26-5126-display"]
	want1["o26-5009-display"] = d["o26-5009-display"]

	want2 := conncook.Devices{}
	want2["n24-135-display"] = d["n24-135-display"]
	want2["n24-132-display"] = d["n24-132-display"]

	want3 := conncook.Devices{}
	want3["uw47-2-507-display"] = d["uw47-2-507-display"]
	want3["uw47-2-503-display"] = d["uw47-2-503-display"]

	tests := []struct {
		name        string
		exclude     []string
		match       []string
		wantDevices conncook.Devices
	}{
		{
			name:        "no filters",
			exclude:     nil,
			match:       nil,
			wantDevices: d,
		},
		{
			name:        "match",
			exclude:     nil,
			match:       []string{"o26"},
			wantDevices: want1,
		},
		{
			name:        "exclude",
			exclude:     []string{"o26", "o29", "uw", "n27", "n25"},
			match:       nil,
			wantDevices: want2,
		},
		{
			name:        "match and exclude",
			exclude:     []string{"uw37", "uw47-1"},
			match:       []string{"uw"},
			wantDevices: want3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flagExclude = tt.exclude
			flagMatch = tt.match

			result, err := getDevices()
			assert.NoError(t, err)
			assert.Equal(t, tt.wantDevices, result)
		})
	}
}
