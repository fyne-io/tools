package metadata

import (
	"mime"
	"strings"
)

// MimeTypeList returns the individual mime types listed in MimeTypes, which uses the semicolon separated
// format of a desktop file. It is safe to call on a nil CanOpen, which lists no types.
func (c *CanOpen) MimeTypeList() []string {
	if c == nil {
		return nil
	}

	var list []string
	for _, item := range strings.Split(c.MimeTypes, ";") {
		item = strings.ToLower(strings.TrimSpace(item))
		if item == "" {
			continue
		}
		list = append(list, item)
	}
	return list
}

// AppleDocumentTypes describes the content an app can open in the terms used by an Apple Info.plist.
type AppleDocumentTypes struct {
	// Name is the label for the group of documents, normally the name of the app.
	Name string
	// ContentTypes is the uniform type identifier for each type that can be opened.
	ContentTypes []string
	// Imported lists the content types that are not defined by the system and so must be declared by the app.
	Imported []AppleImportedType
}

// AppleImportedType declares a uniform type identifier for a mime type that the system does not define.
type AppleImportedType struct {
	Identifier string
	MimeType   string
	Extensions []string
}

// AppleDocumentTypes converts the mime types to the uniform type identifiers that macOS and iOS associate with.
// Types that the system does not define are declared using an identifier based on appID.
// The result is nil if there are no types to open.
func (c *CanOpen) AppleDocumentTypes(appID, name string) *AppleDocumentTypes {
	mimes := c.MimeTypeList()
	if len(mimes) == 0 {
		return nil
	}

	types := &AppleDocumentTypes{Name: name}
	seen := map[string]bool{}
	for _, m := range mimes {
		uti, known := appleTypeForMime(m)
		if !known {
			if strings.Contains(m, "*") {
				continue // a pattern that has no system equivalent cannot be declared as a single type
			}
			uti = appID + ".type." + appleIdentifierPart(m)
		}
		if seen[uti] {
			continue
		}
		seen[uti] = true

		types.ContentTypes = append(types.ContentTypes, uti)
		if !known {
			types.Imported = append(types.Imported, AppleImportedType{
				Identifier: uti, MimeType: m, Extensions: extensionsForMime(m),
			})
		}
	}

	if len(types.ContentTypes) == 0 {
		return nil
	}
	return types
}

// appleTypeForMime looks up the system declared uniform type identifier for a mime type or pattern.
func appleTypeForMime(m string) (string, bool) {
	uti, ok := appleSystemTypes[m]
	return uti, ok
}

// appleIdentifierPart converts a mime type to text that is valid in a uniform type identifier,
// which allows only alphanumerics, hyphen and period.
func appleIdentifierPart(m string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '.':
			return r
		case r == '/':
			return '.'
		}
		return '-'
	}, m)
}

// extensionsForMime lists the file extensions (without the dot) that the packaging system knows for a mime type.
func extensionsForMime(m string) []string {
	found, err := mime.ExtensionsByType(m)
	if err != nil {
		return nil
	}

	exts := make([]string, 0, len(found))
	for _, ext := range found {
		exts = append(exts, strings.TrimPrefix(ext, "."))
	}
	return exts
}

// appleSystemTypes maps common mime types, and the patterns matching a whole class of content,
// to the uniform type identifiers that Apple platforms declare for them.
var appleSystemTypes = map[string]string{
	"*/*":     "public.data",
	"audio/*": "public.audio",
	"image/*": "public.image",
	"text/*":  "public.text",
	"video/*": "public.movie",

	"application/epub+zip":          "org.idpf.epub-container",
	"application/gzip":              "org.gnu.gnu-zip-archive",
	"application/javascript":        "com.netscape.javascript-source",
	"application/json":              "public.json",
	"application/msword":            "com.microsoft.word.doc",
	"application/octet-stream":      "public.data",
	"application/pdf":               "com.adobe.pdf",
	"application/postscript":        "com.adobe.postscript",
	"application/rtf":               "public.rtf",
	"application/toml":              "public.toml",
	"application/vnd.ms-excel":      "com.microsoft.excel.xls",
	"application/x-bzip2":           "public.bzip2-archive",
	"application/x-sh":              "public.shell-script",
	"application/x-shellscript":     "public.shell-script",
	"application/x-tar":             "public.tar-archive",
	"application/x-yaml":            "public.yaml",
	"application/xml":               "public.xml",
	"application/yaml":              "public.yaml",
	"application/zip":               "public.zip-archive",
	"application/vnd.ms-powerpoint": "com.microsoft.powerpoint.ppt",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": "org.openxmlformats.presentationml.presentation",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         "org.openxmlformats.spreadsheetml.sheet",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   "org.openxmlformats.wordprocessingml.document",

	"audio/aac":    "public.aac-audio",
	"audio/aiff":   "public.aiff-audio",
	"audio/midi":   "public.midi-audio",
	"audio/mp4":    "public.mpeg-4-audio",
	"audio/mpeg":   "public.mp3",
	"audio/wav":    "com.microsoft.waveform-audio",
	"audio/x-aiff": "public.aiff-audio",
	"audio/x-wav":  "com.microsoft.waveform-audio",

	"font/otf": "public.opentype-font",
	"font/ttf": "public.truetype-ttf-font",

	"image/bmp":     "com.microsoft.bmp",
	"image/gif":     "com.compuserve.gif",
	"image/heic":    "public.heic",
	"image/jpeg":    "public.jpeg",
	"image/png":     "public.png",
	"image/svg+xml": "public.svg-image",
	"image/tiff":    "public.tiff",
	"image/webp":    "org.webmproject.webp",
	"image/x-icon":  "com.microsoft.ico",

	"text/css":                  "public.css",
	"text/csv":                  "public.comma-separated-values-text",
	"text/html":                 "public.html",
	"text/javascript":           "com.netscape.javascript-source",
	"text/markdown":             "net.daringfireball.markdown",
	"text/plain":                "public.plain-text",
	"text/rtf":                  "public.rtf",
	"text/tab-separated-values": "public.tab-separated-values-text",
	"text/vcard":                "public.vcard",
	"text/x-c":                  "public.c-source",
	"text/x-go":                 "public.go-source",
	"text/x-python":             "public.python-script",
	"text/x-shellscript":        "public.shell-script",
	"text/xml":                  "public.xml",
	"text/yaml":                 "public.yaml",

	"video/mp4":       "public.mpeg-4",
	"video/mpeg":      "public.mpeg",
	"video/quicktime": "com.apple.quicktime-movie",
	"video/x-msvideo": "public.avi",
}
