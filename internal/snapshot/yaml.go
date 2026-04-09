package snapshot

import (
	"os"

	"github.com/desart/desart/pkg/models"
	"gopkg.in/yaml.v3"
)

func SaveToFile(snapshot *models.Snapshot, filename string) error {
	data, err := yaml.Marshal(snapshot)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func LoadFromFile(filename string) (*models.Snapshot, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var snapshot models.Snapshot
	err = yaml.Unmarshal(data, &snapshot)
	if err != nil {
		return nil, err
	}

	return &snapshot, nil
}
