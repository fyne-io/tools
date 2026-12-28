package templates

import (
	"bytes"
	"encoding/xml"
	"testing"
	"text/template"

	"fyne.io/tools/cmd/fyne/internal/metadata"
	"github.com/stretchr/testify/assert"
)

func TestMicrophoneCapability(t *testing.T) {
	tests := map[string]struct {
		tmpl *template.Template
		want string
	}{
		"darwin info":         {InfoPlistDarwin, "NSMicrophoneUsageDescription"},
		"darwin entitlements": {EntitlementsDarwin, "com.apple.security.device.audio-input"},
		"android manifest":    {ManifestAndroid, "android.permission.RECORD_AUDIO"},
		"windows appx":        {AppxManifestWindows, `<DeviceCapability Name="microphone" />`},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			for _, enabled := range []bool{false, true} {
				buf := &bytes.Buffer{}
				err := tt.tmpl.Execute(buf, map[string]any{"Microphone": enabled, "MicrophoneUsage": "Notes & memos"})
				assert.NoError(t, err)
				assert.Equal(t, enabled, bytes.Contains(buf.Bytes(), []byte(tt.want)))
			}
		})
	}

	buf := &bytes.Buffer{}
	err := InfoPlistDarwin.Execute(buf, map[string]any{"Microphone": true, "MicrophoneUsage": "Notes & memos"})
	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "<string>Notes &amp; memos</string>")
}

func TestLaunchScreenIOS(t *testing.T) {
	buf := &bytes.Buffer{}
	err := LaunchScreenIOS.Execute(buf, struct {
		Red, Green, Blue float64
		IconSize         int
	}{Red: 0.5, Green: 0.25, Blue: 1, IconSize: 288})
	assert.Nil(t, err)

	out := buf.String()
	assert.Contains(t, out, `red="0.5" green="0.25" blue="1"`)
	assert.Contains(t, out, `image="SplashIcon"`)
	assert.Contains(t, out, `firstAttribute="width" constant="288"`)
	assert.Contains(t, out, `firstAttribute="height" constant="288"`)
	assert.Contains(t, out, `<image name="SplashIcon" width="288" height="288"/>`)
}

func TestCanOpenAndroid(t *testing.T) {
	buf := &bytes.Buffer{}
	err := ManifestAndroid.Execute(buf, androidData(nil))
	assert.NoError(t, err)
	assert.NotContains(t, buf.String(), "android.intent.action.VIEW")
	assert.NoError(t, xml.Unmarshal(buf.Bytes(), new(any)))

	buf.Reset()
	err = ManifestAndroid.Execute(buf, androidData([]string{"text/plain", "image/*"}))
	assert.NoError(t, err)
	assert.Contains(t, buf.String(), `<action android:name="android.intent.action.VIEW" />`)
	assert.Contains(t, buf.String(), `<data android:mimeType="text/plain" />`)
	assert.Contains(t, buf.String(), `<data android:mimeType="image/*" />`)
	assert.NoError(t, xml.Unmarshal(buf.Bytes(), new(any)))
}

func TestCanOpenDarwin(t *testing.T) {
	types, err := DocumentTypesPlist(nil)
	assert.NoError(t, err)
	assert.Empty(t, types)

	buf := &bytes.Buffer{}
	err = InfoPlistDarwin.Execute(buf, darwinData(types))
	assert.NoError(t, err)
	assert.NotContains(t, buf.String(), "CFBundleDocumentTypes")

	open := &metadata.CanOpen{MimeTypes: "text/plain;application/x-fyne-thing"}
	types, err = DocumentTypesPlist(open.AppleDocumentTypes("com.example.app", "Notes & memos"))
	assert.NoError(t, err)

	buf.Reset()
	err = InfoPlistDarwin.Execute(buf, darwinData(types))
	assert.NoError(t, err)
	out := buf.String()
	assert.Contains(t, out, "<key>CFBundleDocumentTypes</key>")
	assert.Contains(t, out, "<string>Notes &amp; memos</string>")
	assert.Contains(t, out, "<string>public.plain-text</string>")
	assert.Contains(t, out, "<key>UTImportedTypeDeclarations</key>")
	assert.Contains(t, out, "<string>com.example.app.type.application.x-fyne-thing</string>")
	assert.Contains(t, out, "<string>application/x-fyne-thing</string>")
	assert.NoError(t, xml.Unmarshal(buf.Bytes(), new(any)))

	// types that the system declares need nothing to be imported
	types, err = DocumentTypesPlist((&metadata.CanOpen{MimeTypes: "image/png"}).AppleDocumentTypes("com.example.app", "App"))
	assert.NoError(t, err)
	assert.Contains(t, types, "<string>public.png</string>")
	assert.NotContains(t, types, "UTImportedTypeDeclarations")
}

func androidData(mimes []string) map[string]any {
	return map[string]any{
		"JavaPkgPath": "com.example.app", "Name": "App", "LibName": "app", "Version": "1.0", "Build": 1,
		"Debug": false, "MimeTypes": mimes,
	}
}

func darwinData(documentTypes string) map[string]any {
	return map[string]any{
		"Name": "App", "ExeName": "app", "AppID": "com.example.app", "Version": "1.0", "Build": 1,
		"Category": "utilities", "DocumentTypes": documentTypes,
	}
}
