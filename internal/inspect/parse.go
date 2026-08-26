package inspect

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Parse decodes docker inspect JSON. Input may be an array or a single object.
func Parse(data []byte) ([]Container, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, fmt.Errorf("inspect: empty json")
	}

	switch data[0] {
	case '[':
		var cs []Container
		if err := json.Unmarshal(data, &cs); err != nil {
			return nil, fmt.Errorf("inspect: decode array: %w", err)
		}
		return cs, nil
	case '{':
		var c Container
		if err := json.Unmarshal(data, &c); err != nil {
			return nil, fmt.Errorf("inspect: decode object: %w", err)
		}
		return []Container{c}, nil
	default:
		return nil, fmt.Errorf("inspect: json must be an object or array")
	}
}
