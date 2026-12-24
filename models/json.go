package models

import "encoding/json"

// MergeJSON encodes the model with extra keys alongside its own fields.
func MergeJSON(m any, extras map[string]any) ([]byte, error) {
	encoded, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}

	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, err
	}

	for key, value := range extras {
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}

		fields[key] = raw
	}

	return json.Marshal(fields)
}
