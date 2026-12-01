package goos

import (
	"strings"
)

// OS constants (to compare to runtime.GOOS)
const (
	Android    = "android"
	Darwin     = "darwin"
	FreeBSD    = "freebsd"
	IOS        = "ios"
	JavaScript = "js"
	Linux      = "linux"
	NetBSD     = "netbsd"
	OpenBSD    = "openbsd"
	TVOS       = "tvos"
	WASM       = "wasm"
	Web        = "web"
	Windows    = "windows"
)

// IsBSD returns whether the specified OS is a supported BSD variant.
func IsBSD(os string) bool {
	return os == FreeBSD || os == NetBSD || os == OpenBSD
}

// IsDarwin returns true if the given os parameter represents one of the Darwin targets.
func IsDarwin(os string) bool {
	return strings.HasPrefix(os, "darwin")
}

// IsIOS returns true if the given os parameter represents one of the iOS targets (ios, iossimulator)
func IsIOS(os string) bool {
	return strings.HasPrefix(os, "ios")
}

// IsTVOS returns true if the given os parameter represents one of the tvOS (Apple TV) targets (tvos, tvossimulator)
func IsTVOS(os string) bool {
	return strings.HasPrefix(os, "tvos")
}

// IsIOSLike returns true if the given os parameter represents a target that is
// built and packaged in the same way as an iOS app (iPhone, iPad, AppleTV).
func IsIOSLike(os string) bool {
	return IsIOS(os) || IsTVOS(os)
}

// IsGoMobile returns true if the given os parameter represents a platform handled by gomobile.
func IsGoMobile(os string) bool {
	return IsIOSLike(os) || IsAndroid(os)
}

// IsAndroid returns true if the given os parameter represents one of the Android targets.
func IsAndroid(os string) bool {
	return strings.HasPrefix(os, "android")
}

// IsWASM returns true if the given os parameter represents one of the web targets.
func IsWASM(os string) bool {
	return os == WASM || os == Web
}

// IsWeb returns true if the given os parameter represents one of the web targets.
func IsWeb(os string) bool {
	return os == JavaScript || os == WASM || os == Web
}
