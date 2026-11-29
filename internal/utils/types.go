package utils

import (
	"encoding/json"
	"fmt"
)

// It's used to add typing for a value with type interface{} but it's actually a []string
//
// Mainly used to get permissions []string from JWT claim
func InterfaceToStringSlice(input interface{}) ([]string, error) {
	list := input.([]interface{})
	result := make([]string, len(list))
	for i, v := range list {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("element at index %d is not a string: %T", i, v)
		}
		result[i] = s
	}
	return result, nil
}

// uses a JSON round trip to convert a struct or a Map[string]interface into another typed struct,
// utilizing JSON tags
func JSONTrip[T any](a any) (*T, error) {
	data, err := json.Marshal(a)
	if err != nil {
		return nil, err
	}
	var value T
	err = json.Unmarshal(data, &value)
	if err != nil {
		return nil, err
	}

	return &value, nil
}
