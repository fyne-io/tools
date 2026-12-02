package goos

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_IsGoMobile(t *testing.T) {
	osList := []string{"darwin", "linux", "windows", "android/arm", "android/arm64", "android/amd64", "android/386", "android", "ios"}
	osIsGoMobile := []bool{false, false, false, true, true, true, true, true, true}

	assert.Equal(t, IsGoMobile(""), false)

	for i, os := range osList {
		assert.Equal(t, IsGoMobile(os), osIsGoMobile[i])
	}

	assert.Equal(t, IsGoMobile("amiga"), false)
}

func Test_IsAndroid(t *testing.T) {
	osList := []string{"darwin", "linux", "windows", "android/arm", "android/arm64", "android/amd64", "android/386", "android", "ios"}
	osIsMobile := []bool{false, false, false, true, true, true, true, true, false}

	assert.Equal(t, IsAndroid(""), false)

	for i, os := range osList {
		assert.Equal(t, IsAndroid(os), osIsMobile[i])
	}

	assert.Equal(t, IsAndroid("amiga"), false)
}
