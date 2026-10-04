package export

import (
	"encoding/json"
	"io"

	"github.com/archeopternix/vsp2xml/internal/project"
)

func JSON(w io.Writer, doc project.Document) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
