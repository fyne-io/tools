package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCanOpen_MimeTypeList(t *testing.T) {
	var none *CanOpen
	assert.Empty(t, none.MimeTypeList())
	assert.Empty(t, (&CanOpen{}).MimeTypeList())

	assert.Equal(t, []string{"text/plain"}, (&CanOpen{MimeTypes: "text/plain"}).MimeTypeList())
	assert.Equal(t, []string{"text/plain", "image/png"},
		(&CanOpen{MimeTypes: "text/plain; Image/PNG;"}).MimeTypeList())
}

func TestCanOpen_AppleDocumentTypes(t *testing.T) {
	var none *CanOpen
	assert.Nil(t, none.AppleDocumentTypes("com.example.app", "App"))
	assert.Nil(t, (&CanOpen{MimeTypes: "application/x-custom-*"}).AppleDocumentTypes("com.example.app", "App"))

	open := &CanOpen{MimeTypes: "text/plain;image/*;application/x-fyne+thing;text/plain;"}
	types := open.AppleDocumentTypes("com.example.app", "App")
	assert.Equal(t, "App", types.Name)
	assert.Equal(t, []string{"public.plain-text", "public.image", "com.example.app.type.application.x-fyne-thing"},
		types.ContentTypes)

	assert.Len(t, types.Imported, 1)
	assert.Equal(t, "com.example.app.type.application.x-fyne-thing", types.Imported[0].Identifier)
	assert.Equal(t, "application/x-fyne+thing", types.Imported[0].MimeType)
}
