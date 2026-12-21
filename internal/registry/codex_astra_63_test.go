package registry

import (
	"slices"
	"testing"

	"github.com/MoeForge/moego/ojson"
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

	catalog := ojson.NewDoc(slices.Clone(embeddedModelsJSON))
	for _, tier := range []string{"codex-team", "codex-plus", "codex-pro"} {
		if err := catalog.SetRaw(tier, `[{"id":"other-model"}]`); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := publishCatalogBytes(catalog.Bytes()); err != nil {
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

	if _, err := codexCatalogUpdater.publish(testCodexClientCatalog(t, testCodexClientModel("other-model", 1))); err != nil {
		t.Fatal(err)
	}
	if !hasCodexAstra63ClientEntry(GetCodexClientModelsJSON()) ||
		!slices.Contains(CodexClientModelThinkingLevels(codexAstra63ID), "persistent") {
		t.Fatal("Astra 6.3 missing from client catalog or reasoning index after refresh")
	}

}
