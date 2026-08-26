package inspect

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// StringList unmarshals a JSON string or array of strings (older Docker APIs
// sometimes encode Cmd/Entrypoint as a single string).
type StringList []string

func (s *StringList) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*s = nil
		return nil
	}
	switch data[0] {
	case '"':
		var v string
		if err := json.Unmarshal(data, &v); err != nil {
			return fmt.Errorf("string list: %w", err)
		}
		*s = StringList{v}
		return nil
	case '[':
		var v []string
		if err := json.Unmarshal(data, &v); err != nil {
			return fmt.Errorf("string list: %w", err)
		}
		*s = v
		return nil
	default:
		return fmt.Errorf("string list: expected string or array")
	}
}
