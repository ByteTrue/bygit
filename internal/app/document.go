package app

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// DocumentKind distinguishes editable text from an opaque file descriptor.
type DocumentKind string

const (
	DocumentText    DocumentKind = "text"
	DocumentNonText DocumentKind = "non-text"
)

// IsText reports whether the document can be edited as UTF-8 text. The zero
// value remains a text document for sessions written before kinds existed.
func (d Document) IsText() bool {
	return d.Kind != DocumentNonText
}

// MediaLabel is a short human description of the detected file type.
func (d Document) MediaLabel() string {
	base := baseMediaType(d.MediaType)
	switch {
	case strings.Contains(d.MediaType, "charset=utf-16le"):
		return "UTF-16LE text"
	case strings.Contains(d.MediaType, "charset=utf-16be"):
		return "UTF-16BE text"
	}
	switch base {
	case "image/png":
		return "PNG image"
	case "image/jpeg":
		return "JPEG image"
	case "image/gif":
		return "GIF image"
	case "image/webp":
		return "WebP image"
	case "image/bmp":
		return "BMP image"
	case "image/x-icon", "image/vnd.microsoft.icon":
		return "Icon image"
	case "application/pdf":
		return "PDF document"
	case "application/zip":
		return "ZIP archive"
	case "application/gzip", "application/x-gzip":
		return "Gzip archive"
	case "application/x-7z-compressed":
		return "7-Zip archive"
	case "application/vnd.rar":
		return "RAR archive"
	case "application/x-bzip2":
		return "Bzip2 archive"
	case "application/x-xz":
		return "XZ archive"
	case "application/wasm":
		return "WebAssembly module"
	case "application/vnd.microsoft.portable-executable":
		return "Windows executable"
	case "application/x-mach-binary":
		return "Mach-O binary"
	case "application/x-sharedlib":
		return "Shared library"
	case "application/octet-stream":
		return "Binary file"
	}
	if base == "" || base == "text/plain" {
		return "Unknown file"
	}
	return base
}

// SizeLabel renders the file size with binary units for display next to MediaLabel.
func (d Document) SizeLabel() string {
	return humanSize(d.Size)
}

// Description is the compact read-only label shown for an opaque document.
func (d Document) Description() string {
	return d.MediaLabel() + " · " + d.SizeLabel()
}

func humanSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	}
	value := float64(size) / 1024
	for _, unit := range []string{"KB", "MB", "GB", "TB"} {
		if value < 1024 || unit == "TB" {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
		value /= 1024
	}
	return fmt.Sprintf("%d B", size)
}

type documentHeader struct {
	Size      int64
	MediaType string
	NonText   bool
}

// inspectDocument reads only a bounded prefix so binary files never enter the
// text buffer and oversized files can be classified before any full read.
func inspectDocument(path string) (documentHeader, error) {
	info, err := os.Stat(path)
	if err != nil {
		return documentHeader{}, err
	}
	if !info.Mode().IsRegular() {
		return documentHeader{}, fmt.Errorf("not a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return documentHeader{}, err
	}
	defer file.Close()
	prefix := make([]byte, 512)
	n, err := io.ReadFull(file, prefix)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return documentHeader{}, err
	}
	mediaType, nonText := classifyDocument(path, prefix[:n])
	return documentHeader{Size: info.Size(), MediaType: mediaType, NonText: nonText}, nil
}

// readDocument builds the state representation for a file. Non-text files keep
// no bytes in Document.Text and are not fully read.
func readDocument(path, relative string, allowLarge bool) (Document, error) {
	header, err := inspectDocument(path)
	if err != nil {
		return Document{}, err
	}
	document := Document{
		Path:      relative,
		Name:      filepath.Base(relative),
		Kind:      DocumentText,
		MediaType: header.MediaType,
		Size:      header.Size,
	}
	if header.NonText {
		document.Kind = DocumentNonText
		return document, nil
	}
	if header.Size > maxTextBytes && !allowLarge {
		return Document{}, &TextTooLargeError{Path: relative, Size: header.Size, Limit: maxTextBytes}
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	if !allowLarge && len(contents) > maxTextBytes {
		return Document{}, &TextTooLargeError{Path: relative, Size: int64(len(contents)), Limit: maxTextBytes}
	}
	if !utf8.Valid(contents) {
		document.Kind = DocumentNonText
		document.MediaType = binaryMediaType(relative, contents)
		return document, nil
	}
	document.Text = string(contents)
	return document, nil
}

func classifyDocument(relative string, prefix []byte) (string, bool) {
	if len(prefix) >= 2 {
		switch {
		case prefix[0] == 0xff && prefix[1] == 0xfe:
			return "text/plain; charset=utf-16le", true
		case prefix[0] == 0xfe && prefix[1] == 0xff:
			return "text/plain; charset=utf-16be", true
		}
	}
	detected := baseMediaType(http.DetectContentType(prefix))
	extensionType, extensionNonText := extensionMediaType(relative)
	if extensionNonText {
		if !isTextualMediaType(detected) {
			return detected, true
		}
		return extensionType, true
	}
	if !isTextualMediaType(detected) {
		return detected, true
	}
	return detected, false
}

func binaryMediaType(relative string, contents []byte) string {
	detected := baseMediaType(http.DetectContentType(contents))
	if !isTextualMediaType(detected) {
		return detected
	}
	if extensionType, nonText := extensionMediaType(relative); nonText {
		return extensionType
	}
	return "application/octet-stream"
}

func baseMediaType(mediaType string) string {
	if separator := strings.IndexByte(mediaType, ';'); separator >= 0 {
		mediaType = mediaType[:separator]
	}
	return strings.ToLower(strings.TrimSpace(mediaType))
}

func isTextualMediaType(mediaType string) bool {
	base := baseMediaType(mediaType)
	if strings.HasPrefix(base, "text/") {
		return true
	}
	switch base {
	case "application/json", "application/xml", "application/javascript",
		"application/x-javascript", "application/yaml", "application/x-yaml", "application/toml":
		return true
	}
	return false
}

var documentExtensionTypes = map[string]string{
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".bmp":   "image/bmp",
	".ico":   "image/x-icon",
	".pdf":   "application/pdf",
	".zip":   "application/zip",
	".gz":    "application/gzip",
	".tgz":   "application/gzip",
	".wasm":  "application/wasm",
	".7z":    "application/x-7z-compressed",
	".rar":   "application/vnd.rar",
	".bz2":   "application/x-bzip2",
	".xz":    "application/x-xz",
	".mp3":   "audio/mpeg",
	".mp4":   "video/mp4",
	".mov":   "video/quicktime",
	".wav":   "audio/wav",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
	".exe":   "application/vnd.microsoft.portable-executable",
	".dll":   "application/vnd.microsoft.portable-executable",
	".dylib": "application/x-mach-binary",
	".so":    "application/x-sharedlib",
	".class": "application/java-vm",
	".o":     "application/x-object",
	".a":     "application/x-archive",
}

func extensionMediaType(relative string) (string, bool) {
	mediaType, ok := documentExtensionTypes[strings.ToLower(filepath.Ext(relative))]
	return mediaType, ok
}
