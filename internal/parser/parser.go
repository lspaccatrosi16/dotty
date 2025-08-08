package parser

import (
	"encoding/json"
	"os"

	"github.com/lspaccatrosi16/dotty/internal/model"
)

func Parse(cfgPath string) (model.ConfigFile, error) {
	f, err := os.Open(cfgPath)
	if err != nil {
		return nil, err
	}

	var cf model.ConfigFile
	um := json.NewDecoder(f)
	if err := um.Decode(&cf); err != nil {
		return nil, err
	}

	return cf, nil
}
