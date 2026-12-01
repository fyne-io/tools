package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// tvosDevice is somewhere that a tvOS app can be installed, an Apple TV or a simulator.
type tvosDevice struct {
	id, name string
	ready    bool // connected and so preferred over others
}

// installToTVOS installs the app on a paired Apple TV or a Apple TV simulator where it is also started.
func (i *Installer) installToTVOS(target string, simulator bool) error {
	find, install := findTVOSDevice, []string{"devicectl", "device", "install", "app", "--device"}
	if simulator {
		find, install = findTVOSSimulator, []string{"simctl", "install"}
	}

	device, err := find()
	if err != nil {
		return err
	}
	if i.verbose {
		fmt.Println("Installing", target, "on", device.name)
	}
	if out, err := runXcrun(append(install, device.id, target)...); err != nil {
		return fmt.Errorf("failed to install on %s: %w\n%s", device.name, err, out)
	}

	if !simulator {
		return nil // an Apple TV may be asleep, where apps cannot be started
	}
	if out, err := runXcrun("simctl", "launch", device.id, i.Packager.AppID); err != nil {
		return fmt.Errorf("failed to start on %s: %w\n%s", device.name, err, out)
	}
	return nil
}

func runXcrun(args ...string) ([]byte, error) {
	return exec.Command("xcrun", args...).CombinedOutput()
}

// findTVOSDevice returns a paired Apple TV. There is no cable to connect,
// so they are found over the network by XCode's devicectl.
func findTVOSDevice() (tvosDevice, error) {
	list, err := os.CreateTemp("", "fyne-devices-*.json")
	if err != nil {
		return tvosDevice{}, err
	}
	_ = list.Close()
	defer os.Remove(list.Name())

	// the device list is only available as a file, the output is for people to read
	if out, err := runXcrun("devicectl", "list", "devices", "--json-output", list.Name()); err != nil {
		return tvosDevice{}, fmt.Errorf("failed to list devices: %w\n%s", err, out)
	}
	data, err := os.ReadFile(list.Name())
	if err != nil {
		return tvosDevice{}, err
	}

	found, err := parseTVOSDevices(data)
	return pickTVOSDevice(found, err, `no paired Apple TV found, pair one in the XCode "Devices and Simulators" window`)
}

// findTVOSSimulator returns a running Apple TV simulator. It is found by its
// platform as the "booted" device of simctl could also be an iOS simulator.
func findTVOSSimulator() (tvosDevice, error) {
	data, err := exec.Command("xcrun", "simctl", "list", "devices", "booted", "--json").Output()
	if err != nil {
		return tvosDevice{}, fmt.Errorf("failed to list simulators: %w", err)
	}

	found, err := parseTVOSSimulators(data)
	return pickTVOSDevice(found, err, "no running Apple TV simulator found, start one from the Simulator app")
}

// pickTVOSDevice chooses from the devices that were found, the first that is ready or else the first.
func pickTVOSDevice(found []tvosDevice, err error, missing string) (tvosDevice, error) {
	if err != nil {
		return tvosDevice{}, fmt.Errorf("failed to read device list: %w", err)
	}
	if len(found) == 0 {
		return tvosDevice{}, errors.New(missing)
	}

	for _, d := range found {
		if d.ready {
			return d, nil
		}
	}
	return found[0], nil
}

// parseTVOSDevices returns the paired Apple TVs in the device list of devicectl.
func parseTVOSDevices(data []byte) (found []tvosDevice, err error) {
	var list struct {
		Result struct {
			Devices []struct {
				Identifier           string
				ConnectionProperties struct{ PairingState, TunnelState string }
				DeviceProperties     struct{ Name string }
				HardwareProperties   struct{ Platform, Reality string }
			}
		}
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}

	for _, d := range list.Result.Devices {
		if d.HardwareProperties.Platform == "tvOS" && d.HardwareProperties.Reality == "physical" &&
			d.ConnectionProperties.PairingState == "paired" {
			found = append(found, tvosDevice{
				id: d.Identifier, name: d.DeviceProperties.Name,
				ready: d.ConnectionProperties.TunnelState == "connected",
			})
		}
	}
	return found, nil
}

// parseTVOSSimulators returns the running Apple TV simulators in the device list of simctl.
func parseTVOSSimulators(data []byte) (found []tvosDevice, err error) {
	var list struct {
		Devices map[string][]struct{ Name, State, UDID string }
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}

	for runtime, devices := range list.Devices {
		if !strings.Contains(runtime, "tvOS") {
			continue
		}
		for _, d := range devices {
			if d.State == "Booted" {
				found = append(found, tvosDevice{id: d.UDID, name: d.Name, ready: true})
			}
		}
	}
	return found, nil
}
