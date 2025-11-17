package preprocess

import (
	"encoding/json"
	"io/ioutil"
	"path/filepath"
)

type BookEntry struct {
	Title string `json:"title"`
	Cover string `json:"cover"`
	Txt   string `json:"txt"`
}

type Mapper map[string]BookEntry

func LoadMapper(path string) (Mapper, error) {
	absPath, _ := filepath.Abs(path)
	data, err := ioutil.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	var mapper Mapper
	if err := json.Unmarshal(data, &mapper); err != nil {
		return nil, err
	}

	return mapper, nil
}
