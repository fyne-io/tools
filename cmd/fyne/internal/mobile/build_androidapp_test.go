package mobile

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/tools/cmd/fyne/internal/metadata"
	"fyne.io/tools/cmd/fyne/internal/mobile/binres"
)

func Test_generateAndroidManifest_CanOpen(t *testing.T) {
	dir := t.TempDir()
	generate := func(canOpen *metadata.CanOpen) []byte {
		data, err := generateAndroidManifest(dir, "com.example.app", "app", "app", "1.0", 1,
			"", "", "", "", metadata.Capabilities{}, nil, canOpen)
		assert.NoError(t, err)
		return data
	}

	plain := string(generate(nil))
	assert.NotContains(t, plain, "android.intent.action.VIEW")
	assert.NotContains(t, plain, "android:launchMode")

	data := generate(&metadata.CanOpen{MimeTypes: "text/plain;image/*;"})
	assert.Contains(t, string(data), "android.intent.action.VIEW")
	assert.Contains(t, string(data), `android:mimeType="text/plain"`)
	assert.Contains(t, string(data), `android:mimeType="image/*"`)
	// a file opened while the app is running should go to the activity that exists
	assert.Contains(t, string(data), `android:launchMode="singleTask"`)

	// the association must survive conversion to the binary manifest that is packaged
	bxml, err := binres.UnmarshalXML(bytes.NewReader(data), false, 35)
	assert.NoError(t, err)
	bin, err := bxml.MarshalBinary()
	assert.NoError(t, err)
	for _, want := range []string{"android.intent.action.VIEW", "mimeType", "scheme", "launchMode", "text/plain", "image/*"} {
		assert.True(t, bytes.Contains(bin, utf16(want)), "binary manifest is missing %q", want)
	}
}

// utf16 encodes ASCII text as it appears in the string pool of a binary manifest.
func utf16(s string) []byte {
	out := make([]byte, 0, len(s)*2)
	for _, c := range []byte(s) {
		out = append(out, c, 0)
	}
	return out
}
