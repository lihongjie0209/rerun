package inspect

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Parse decodes docker inspect JSON. Input may be an array or a single object.
func Parse(data []byte) ([]Container, error) {
	return parseList[Container](data)
}

// ParseImages decodes docker inspect JSON for images.
func ParseImages(data []byte) ([]Image, error) {
	return parseList[Image](data)
}

func parseList[T any](data []byte) ([]T, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, fmt.Errorf("inspect: empty json")
	}

	switch data[0] {
	case '[':
		var v []T
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, fmt.Errorf("inspect: decode array: %w", err)
		}
		return v, nil
	case '{':
		var v T
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, fmt.Errorf("inspect: decode object: %w", err)
		}
		return []T{v}, nil
	default:
		return nil, fmt.Errorf("inspect: json must be an object or array")
	}
}
