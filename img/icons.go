// Package img embeds the desktop workflow icons.
package img

import (
	"bytes"
	"embed"
	"image"
	"image/png"
)

//go:embed *_64.png
var icons embed.FS

// Icon decodes a named 64-pixel toolbar image.
func Icon(name string) (image.Image, error) {
	data, err := icons.ReadFile(name + "_64.png")
	if err != nil {
		return nil, err
	}
	return png.Decode(bytes.NewReader(data))
}
