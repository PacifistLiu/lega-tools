package conncook

import (
	"encoding/json"
	"log"
	"os"
)

// Struct to store Device information
type Device struct {
	Ip    string `json:"ip"`
	Mac   string `json:"mac"`
	Model string `json:"model"`
	//Android string `json:"android_version"`
}

// returns device information as map
type Devices map[string]Device

const devicesDirectory = "/usr/local/etc/legamasterinventory.json"

// Get() is a getter to retrieve the displays
func (d *Devices) Get() map[string]Device {

	// check if file exists, then read devices from it and return to caller
	_, err := os.Stat(devicesDirectory)
	if err == nil {

		data, err := os.ReadFile(devicesDirectory)
		if err != nil {
			log.Fatal(err)
		}

		devsFromFile := Devices{}
		err = json.Unmarshal(data, &devsFromFile)
		if err != nil {
			log.Fatal(err)
		}
		*d = devsFromFile
		return *d
	}

	// if file doesn't exist, create device map from hardcoded data, and store the device list locally
	// IMPORTANT: this will require to run the bin as root or create a dir with proper permissions
	m := make(map[string]Device)
	for device, deviceInfo := range devs() {
		newDevice := Device{
			Ip:    deviceInfo[0],
			Mac:   deviceInfo[1],
			Model: deviceInfo[2],
		}
		m[device] = newDevice
	}
	*d = m

	js, err := json.Marshal(m)
	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(devicesDirectory, js, 0644)
	if err != nil {
		log.Fatal(err)
	}

	return *d
}

// devs returns the hardcoded collection of all legamaster displays
func devs() map[string][]string {

	d := map[string][]string{
		"o26-5009-display":   []string{"10.104.64.51", "3C:7A:AA:6C:68:27", "8620"},
		"o26-5126-display":   []string{"10.104.64.52", "3C:7A:AA:6C:6B:2F", "6520"},
		"o26-5209-display":   []string{"10.104.64.53", "00:15:86:10:73:45", "8640"},
		"n24-135-display":    []string{"10.104.64.55", "00:15:86:07:76:37", "8620"},
		"n24-132-display":    []string{"10.104.64.56", "00:15:86:07:76:36", "8620"},
		"uw47-1-508-display": []string{"10.104.64.59", "00:15:86:0C:2F:06", "8630"},
		"uw47-1-504-display": []string{"10.104.64.60", "00:15:86:0C:2D:BE", "8630"},
		"uw47-2-507-display": []string{"10.104.64.61", "00:15:86:0C:31:1D", "8630"},
		"uw47-2-503-display": []string{"10.104.64.62", "00:15:86:0C:2D:DD", "8630"},
		"n25-2101-display":   []string{"10.104.64.63", "00:15:86:07:3E:44", "8620"},
		"n25-2201-display":   []string{"10.104.64.64", "00:15:86:07:3A:64", "8620"},
		"n25-2202-display":   []string{"10.104.64.65", "00:15:86:07:3E:3F", "8620"},
		"n25-2203-display":   []string{"10.104.64.66", "00:15:86:07:3A:45", "8620"},
		"o29-2006-display":   []string{"10.104.64.67", "00:15:86:0F:57:41", "8640"},
		"o29-2005-display":   []string{"10.104.64.68", "00:15:86:0F:58:A3", "8640"},
		"o29-2004-display":   []string{"10.104.64.69", "00:15:86:0F:56:B7", "8640"},
		"o29-2003-display":   []string{"10.104.64.70", "00:15:86:0F:58:4E", "8640"},
		"o29-2002-display":   []string{"10.104.64.71", "00:15:86:0F:57:F4", "8640"},
		"o29-2001-display":   []string{"10.104.64.72", "00:15:86:0F:57:FA", "8640"},
		"o29-1004-display":   []string{"10.104.64.73", "00:15:86:0F:57:65", "8640"},
		"o29-1003-display":   []string{"10.104.64.74", "00:15:86:0F:58:A2", "8640"},
		"o29-1002-display":   []string{"10.104.64.75", "00:15:86:0F:58:B0", "8640"},
		"o29-1001-display":   []string{"10.104.64.76", "00:15:86:0F:58:BF", "8640"},
		"n27-2-042-display":  []string{"10.104.64.96", "64:82:14:F9:4D:10", "8640"},
		"n27-2-044-display":  []string{"10.104.64.97", "64:82:14:F9:4C:74", "8640"},
		"n27-3-050-display":  []string{"10.104.64.98", "64:82:14:F9:4D:80", "8640"},
		"n27-3-053-display":  []string{"10.104.64.99", "64:82:14:F9:4D:66", "8640"},
		"n27-4-050-display":  []string{"10.104.64.100", "64:82:14:F9:4C:16", "8640"},
		"n27-4-053-display":  []string{"10.104.64.101", "64:82:14:F8:C5:BC", "8640"},
		"uw37-1-105-display": []string{"10.104.64.54", "00:15:86:0C:2A:B1", "8630"},
		"uw37-1-106-display": []string{"10.104.64.57", "00:15:86:0C:2A:E8", "8630"},
		"uw37-1-107-display": []string{"10.104.64.58", "00:15:86:0C:22:22", "8630"},
		"uw37-1-108-display": []string{"10.104.64.77", "00:15:86:0C:2B:AB", "8630"},
		"uw37-1-109-display": []string{"10.104.64.78", "00:15:86:0C:2A:E5", "8630"},
		"uw37-2-106-display": []string{"10.104.64.102", "78:22:88:AC:B0:16", "8640"},
		"uw37-2-108-display": []string{"10.104.64.103", "78:22:88:A7:D1:17", "8640"},
	}
	return d
}
