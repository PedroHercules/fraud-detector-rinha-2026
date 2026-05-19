package fraud

import (
	"encoding/json"
	"os"
)

func LoadNormalization(path string) (Normalization, error) {
	file, err := os.Open(path)
	if err != nil {
		return Normalization{}, err
	}
	defer file.Close()

	var config Normalization
	err = json.NewDecoder(file).Decode(&config)

	return config, err
}

func LoadMccRisk(path string) (map[string]float32, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var risks map[string]float32
	err = json.NewDecoder(file).Decode(&risks)

	return risks, err
}
