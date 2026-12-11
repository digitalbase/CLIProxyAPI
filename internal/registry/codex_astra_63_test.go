package registry

import (
	"slices"
	"testing"
)

func TestCodexAstra63SurvivesCatalogRefresh(t *testing.T) {
	original := getModels()
	originalClient := GetCodexClientModelsJSON()
	t.Cleanup(func() {
		modelsCatalogStore.mu.Lock()
		modelsCatalogStore.data = original
		modelsCatalogStore.mu.Unlock()
		if _, err := loadCodexClientModelsFromBytes(originalClient, "restore"); err != nil {
			t.Error(err)
		}
	})

	if _, err := publishCatalogBytes(embeddedModelsJSON); err != nil {
		t.Fatal(err)
	}
	for name, models := range map[string][]*ModelInfo{
		"team": GetCodexTeamModels(), "plus": GetCodexPlusModels(), "pro": GetCodexProModels(),
	} {
		if !hasCodexAstra63(models) {
			t.Errorf("Astra 6.3 missing from %s catalog after refresh", name)
		}
	}
	if hasCodexAstra63(GetCodexFreeModels()) {
		t.Error("Astra 6.3 unexpectedly added to the free catalog")
	}

	if _, err := codexCatalogUpdater.publish(embeddedCodexClientModelsJSON); err != nil {
		t.Fatal(err)
	}
	if !hasCodexAstra63ClientEntry(GetCodexClientModelsJSON()) ||
		!slices.Contains(CodexClientModelThinkingLevels(codexAstra63ID), "persistent") {
		t.Fatal("Astra 6.3 missing from client catalog or reasoning index after refresh")
	}

}
