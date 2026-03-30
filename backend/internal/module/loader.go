package module

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed modules/crm/manifest.json
var modulesFS embed.FS

// LoadBuiltinModule loads a built-in module manifest by name.
func LoadBuiltinModule(name string) (*ModuleManifest, error) {
	path := fmt.Sprintf("modules/%s/manifest.json", name)
	data, err := modulesFS.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load module %s: %w", name, err)
	}

	var manifest ModuleManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse module %s: %w", name, err)
	}

	return &manifest, nil
}
