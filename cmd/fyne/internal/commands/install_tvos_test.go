package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tvosDeviceJSON(devices string) []byte {
	return []byte(`{"result": {"devices": [` + devices + `]}}`)
}

func tvosDeviceEntry(id, name, platform, reality, pairing, tunnel string) string {
	return `{"identifier": "` + id + `",
		"connectionProperties": {"pairingState": "` + pairing + `", "tunnelState": "` + tunnel + `"},
		"deviceProperties": {"name": "` + name + `"},
		"hardwareProperties": {"platform": "` + platform + `", "reality": "` + reality + `"}}`
}

func TestParseTVOSDevices(t *testing.T) {
	phone := tvosDeviceEntry("A", "Phone", "iOS", "physical", "paired", "connected")
	simulator := tvosDeviceEntry("B", "Sim TV", "tvOS", "simulated", "paired", "connected")
	unpaired := tvosDeviceEntry("C", "Other TV", "tvOS", "physical", "unpaired", "connected")
	asleep := tvosDeviceEntry("D", "Bedroom", "tvOS", "physical", "paired", "disconnected")
	awake := tvosDeviceEntry("E", "Living Room", "tvOS", "physical", "paired", "connected")

	found, err := parseTVOSDevices(tvosDeviceJSON(phone + "," + simulator + "," + unpaired + "," + asleep + "," + awake))
	require.NoError(t, err)
	assert.Equal(t, []tvosDevice{
		{id: "D", name: "Bedroom"},
		{id: "E", name: "Living Room", ready: true},
	}, found)

	found, err = parseTVOSDevices(tvosDeviceJSON(phone))
	require.NoError(t, err)
	assert.Empty(t, found)

	_, err = parseTVOSDevices([]byte("not json"))
	assert.Error(t, err)
}

func TestParseTVOSSimulators(t *testing.T) {
	found, err := parseTVOSSimulators([]byte(`{"devices": {
		"com.apple.CoreSimulator.SimRuntime.iOS-27-2": [
			{"name": "iPhone 16", "state": "Booted", "udid": "PHONE"}],
		"com.apple.CoreSimulator.SimRuntime.tvOS-27-0": [
			{"name": "Apple TV", "state": "Shutdown", "udid": "OFF"},
			{"name": "Apple TV 4K", "state": "Booted", "udid": "TV"}]}}`))
	require.NoError(t, err)
	assert.Equal(t, []tvosDevice{{id: "TV", name: "Apple TV 4K", ready: true}}, found, "a running iOS simulator is not a match")

	_, err = parseTVOSSimulators([]byte("not json"))
	assert.Error(t, err)
}

func TestPickTVOSDevice(t *testing.T) {
	asleep := tvosDevice{id: "D", name: "Bedroom"}
	awake := tvosDevice{id: "E", name: "Living Room", ready: true}

	picked, err := pickTVOSDevice([]tvosDevice{asleep, awake}, nil, "missing")
	require.NoError(t, err)
	assert.Equal(t, awake, picked, "a connected device is preferred")

	picked, err = pickTVOSDevice([]tvosDevice{asleep}, nil, "missing")
	require.NoError(t, err)
	assert.Equal(t, asleep, picked)

	_, err = pickTVOSDevice(nil, nil, "missing")
	assert.EqualError(t, err, "missing")

	_, err = pickTVOSDevice(nil, assert.AnError, "missing")
	assert.ErrorIs(t, err, assert.AnError)
}
