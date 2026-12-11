package registry

import (
	_ "embed"
	"fmt"

	"github.com/MoeForge/moego/json"
	"github.com/MoeForge/moego/ojson"
)

const codexAstra63ID = "gpt-6.3-astra"

// Keep this fallback separate from the catalogs refreshed at build time.
//
//go:embed models/codex_astra_63.json
var codexAstra63JSON []byte

// Add the fallback only to paid tiers that already have a Codex catalog.
// Upstream entries take precedence once they become available.
func addCodexAstra63Fallback(catalog *staticModelsJSON) error {
	var fallback ModelInfo
	if err := json.Unmarshal([]byte(ojson.GetBytes(codexAstra63JSON, "model").Raw), &fallback); err != nil {
		return fmt.Errorf("decode Astra 6.3 model fallback: %w", err)
	}
	for _, tier := range []*[]*ModelInfo{&catalog.CodexTeam, &catalog.CodexPlus, &catalog.CodexPro} {
		if len(*tier) > 0 && !hasCodexAstra63(*tier) {
			*tier = append(*tier, &fallback)
		}
	}
	return nil
}

func hasCodexAstra63(models []*ModelInfo) bool {
	for _, model := range models {
		if model != nil && model.ID == codexAstra63ID {
			return true
		}
	}
	return false
}

func addCodexAstra63ClientFallback(data []byte) ([]byte, error) {
	doc := ojson.NewDoc(data)
	if err := doc.SetRaw("models.-1", ojson.GetBytes(codexAstra63JSON, "client").Raw); err != nil {
		return nil, fmt.Errorf("add Astra 6.3 client fallback: %w", err)
	}
	return doc.Bytes(), nil
}

func hasCodexAstra63ClientEntry(data []byte) bool {
	for _, model := range ojson.GetBytes(data, "models").Array() {
		if model.Get("slug").String() == codexAstra63ID {
			return true
		}
	}
	return false
}
