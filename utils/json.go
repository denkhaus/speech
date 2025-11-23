package utils

import (
	"encoding/json"
	"os"
)

// UnmarshalJSON unmarshals JSON data into a value
func UnmarshalJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// ReadJSONFile reads and unmarshals a JSON file
func ReadJSONFile(filePath string, v interface{}) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// WriteJSONFile marshals and writes a value to a JSON file
func WriteJSONFile(filePath string, v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, data, 0644)
}