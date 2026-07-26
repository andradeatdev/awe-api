package pkg

import (
	"encoding/json"
	"io"
)

func DecodeJSON(body io.Reader, v any) error {
	return json.NewDecoder(body).Decode(v)
}
