package jsonexport

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Kgym-Hina/cs_demo_analyzer/internal/model"
)

func Write(path string, match model.Match) error {
	data, err := json.MarshalIndent(match, "", "  ")
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write JSON %q: %w", path, err)
	}
	return nil
}
