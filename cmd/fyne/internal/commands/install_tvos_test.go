package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tvosDeviceJSON(devices string) []byte {
	return []byte(`{"result": {"devices": [` + devices + `]}}`)
}

func tvosDevice(id, name, platform, reality, pairing, tunnel string) string {
	return `{"identifier": "` + id + `",
		"connectionProperties": {"pairingState": "` + pairing + `", "tunnelState": "` + tunnel + `"},
		"deviceProperties": {"name": "` + name + `"},
		"hardwareProperties": {"platform": "` + platform + `", "reality": "` + reality + `"}}`
}

func TestParseTVOSDevice(t *testing.T) {
	phone := tvosDevice("A", "Phone", "iOS", "physical", "paired", "connected")
	simulator := tvosDevice("B", "Sim TV", "tvOS", "simulated", "paired", "connected")
	unpaired := tvosDevice("C", "Other TV", "tvOS", "physical", "unpaired", "connected")
	asleep := tvosDevice("D", "Bedroom", "tvOS", "physical", "paired", "disconnected")
	awake := tvosDevice("E", "Living Room", "tvOS", "physical", "paired", "connected")

	t.Run("prefers connected", func(t *testing.T) {
		id, name, err := parseTVOSDevice(tvosDeviceJSON(phone + "," + simulator + "," + asleep + "," + awake))
		require.NoError(t, err)
		assert.Equal(t, "E", id)
		assert.Equal(t, "Living Room", name)
	})

	t.Run("falls back to paired", func(t *testing.T) {
		id, name, err := parseTVOSDevice(tvosDeviceJSON(phone + "," + asleep))
		require.NoError(t, err)
		assert.Equal(t, "D", id)
		assert.Equal(t, "Bedroom", name)
	})

	t.Run("none", func(t *testing.T) {
		_, _, err := parseTVOSDevice(tvosDeviceJSON(phone + "," + simulator + "," + unpaired))
		assert.Error(t, err)
	})

	t.Run("invalid", func(t *testing.T) {
		_, _, err := parseTVOSDevice([]byte("not json"))
		assert.Error(t, err)
	})
}
