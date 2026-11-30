// Package content embeds the media files that concepts show, so the API can
// serve them. Tracks, lessons, concepts and labs are applied to the cluster
// as resources; see the README.
package content

import (
	"embed"
	"io/fs"
)

//go:embed media
var files embed.FS

// MediaTypes maps the extensions the manual can show to their content type.
// Other files in content/media, like .cast sources, are never served.
var MediaTypes = map[string]string{
	".gif":  "image/gif",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
	".mp4":  "video/mp4",
	".webm": "video/webm",
}

// MaxMediaBytes is the largest media file accepted, to keep pages and the API binary light.
const MaxMediaBytes = 3 << 20

// Media returns the files in content/media.
func Media() fs.FS {
	sub, err := fs.Sub(files, "media")
	if err != nil {
		panic(err)
	}
	return sub
}
