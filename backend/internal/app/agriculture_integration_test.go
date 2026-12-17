package app_test

import (
	"net/http"
	"testing"
)

type sectorAPI struct {
	ID      string `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

type cropCatalogAPI struct {
	ID          string `json:"id"`
	SectorID    string `json:"sector_id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	DefaultUnit string `json:"default_unit"`
	Enabled     bool   `json:"enabled"`
}

type companyCropAPI struct {
	ID            string  `json:"id"`
	CropID        string  `json:"crop_id"`
	SectorID      string  `json:"sector_id"`
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	LocalName     *string `json:"local_name"`
	DisplayName   string  `json:"display_name"`
	UnitOfMeasure string  `json:"unit_of_measure"`
	IsActive      bool    `json:"is_active"`
}

type locationAPI struct {
	ID           string  `json:"id"`
	ParentID     *string `json:"parent_id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	LocationType string  `json:"location_type"`
	County       *string `json:"county"`
	Address      *string `json:"address"`
	IsActive     bool    `json:"is_active"`
}

func TestAgricultureSetupFlow(t *testing.T) {
	env := newTestEnv(t)
	adminA := env.companyToken(t, "admin-a@example.test", env.companyA)
	adminB := env.companyToken(t, "admin-b@example.test", env.companyB)
	officerA := env.companyToken(t, "officer-a@example.test", env.companyA)
	auditorA := env.companyToken(t, "auditor-a@example.test", env.companyA)

	// Supported sectors and crops come from the catalog.
	resp := env.do(t, http.MethodGet, "/api/v1/sectors", adminA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("list sectors = %d %s", resp.Status, resp.Raw)
	}
	sectors := decodeData[[]sectorAPI](t, resp)
	var sugarID, coffeeSectorID string
	for _, s := range sectors {
		if s.Enabled {
			t.Fatalf("sector should start disabled: %+v", s)
		}
		switch s.Code {
		case "SUGAR":
			sugarID = s.ID
		case "COFFEE":
			coffeeSectorID = s.ID
		}
	}
	if sugarID == "" || coffeeSectorID == "" {
		t.Fatalf("SUGAR sector missing from catalog: %+v", sectors)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/crops", adminA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("list crops = %d %s", resp.Status, resp.Raw)
	}
	crops := decodeData[[]cropCatalogAPI](t, resp)
	var sugarcaneID, coffeeID string
	for _, c := range crops {
		switch c.Code {
		case "SUGARCANE":
			sugarcaneID = c.ID
		case "COFFEE_CHERRY":
			coffeeID = c.ID
		}
	}
	if sugarcaneID == "" || coffeeID == "" {
		t.Fatalf("crop catalog incomplete: %+v", crops)
	}

	// A crop cannot be configured before its sector is enabled.
	resp = env.do(t, http.MethodPost, "/api/v1/company/crops", adminA, map[string]any{"crop_id": sugarcaneID})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "SECTOR_NOT_ENABLED" {
		t.Fatalf("configure crop before sector = %d %s", resp.Status, resp.Raw)
	}

	// Enable the sugar sector, then configure the crop.
	resp = env.do(t, http.MethodPost, "/api/v1/company/sectors", adminA, map[string]any{"sector_id": sugarID})
	if resp.Status != http.StatusCreated {
		t.Fatalf("enable sector = %d %s", resp.Status, resp.Raw)
	}
	enabledSector := decodeData[sectorAPI](t, resp)
	if !enabledSector.Enabled || enabledSector.Code != "SUGAR" {
		t.Fatalf("unexpected enabled sector: %+v", enabledSector)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/sectors", adminA, map[string]any{"sector_id": sugarID})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "SECTOR_ALREADY_ENABLED" {
		t.Fatalf("duplicate enable sector = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/sectors", adminA, map[string]any{"sector_id": "00000000-0000-0000-0000-000000000000"})
	if resp.Status != http.StatusNotFound || resp.Body.Error.Code != "SECTOR_NOT_FOUND" {
		t.Fatalf("unknown sector = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/company/sectors", adminA, nil)
	if resp.Status != http.StatusOK || len(decodeData[[]struct {
		SectorID string `json:"sector_id"`
	}](t, resp)) != 1 {
		t.Fatalf("list company sectors = %d %s", resp.Status, resp.Raw)
	}

	resp = env.do(t, http.MethodPost, "/api/v1/company/crops", adminA, map[string]any{
		"crop_id": sugarcaneID, "local_name": "Cane", "unit_of_measure": "tonne",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("configure crop = %d %s", resp.Status, resp.Raw)
	}
	cropA := decodeData[companyCropAPI](t, resp)
	if cropA.CropID != sugarcaneID || cropA.DisplayName != "Cane" || cropA.UnitOfMeasure != "TONNE" || !cropA.IsActive {
		t.Fatalf("unexpected company crop: %+v", cropA)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/crops", adminA, map[string]any{"crop_id": sugarcaneID})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "CROP_ALREADY_CONFIGURED" {
		t.Fatalf("duplicate crop = %d %s", resp.Status, resp.Raw)
	}
	// Default unit comes from the catalog when omitted.
	resp = env.do(t, http.MethodPost, "/api/v1/company/sectors", adminA, map[string]any{"sector_id": coffeeSectorID})
	if resp.Status != http.StatusCreated {
		t.Fatalf("enable coffee sector = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/crops", adminA, map[string]any{"crop_id": coffeeID})
	if resp.Status != http.StatusCreated {
		t.Fatalf("configure second crop = %d %s", resp.Status, resp.Raw)
	}
	if second := decodeData[companyCropAPI](t, resp); second.UnitOfMeasure != "KG" || second.DisplayName != "Coffee cherry" {
		t.Fatalf("unexpected second crop: %+v", second)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/company/crops", adminA, nil)
	if resp.Status != http.StatusOK || len(decodeData[[]companyCropAPI](t, resp)) != 2 {
		t.Fatalf("list company crops = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/company/crops", adminB, nil)
	if resp.Status != http.StatusOK || len(decodeData[[]companyCropAPI](t, resp)) != 0 {
		t.Fatalf("company B crops leaked: %d %s", resp.Status, resp.Raw)
	}

	// Locations: permissions, validation, hierarchy and isolation.
	resp = env.do(t, http.MethodGet, "/api/v1/company/locations", officerA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("delivery officer list locations = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations", officerA, map[string]any{"code": "X", "name": "X"})
	if resp.Status != http.StatusForbidden || resp.Body.Error.Code != "FORBIDDEN" {
		t.Fatalf("delivery officer create location = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations", adminA, map[string]any{
		"code": "FAC-1", "name": "Factory A", "location_type": "FACTORY", "county": "Kakamega",
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("create location = %d %s", resp.Status, resp.Raw)
	}
	factory := decodeData[locationAPI](t, resp)
	if factory.LocationType != "FACTORY" || !factory.IsActive || factory.ParentID != nil {
		t.Fatalf("unexpected location: %+v", factory)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations", adminA, map[string]any{"code": "FAC-1", "name": "Duplicate"})
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "LOCATION_CODE_EXISTS" {
		t.Fatalf("duplicate location code = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations", adminA, map[string]any{
		"code": "FAC-2", "name": "Bad type", "location_type": "WAREHOUSE",
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("bad location type = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations", adminA, map[string]any{
		"code": "CC-1", "name": "Collection Center 1", "location_type": "COLLECTION_CENTER", "parent_id": factory.ID,
	})
	if resp.Status != http.StatusCreated {
		t.Fatalf("create child location = %d %s", resp.Status, resp.Raw)
	}
	child := decodeData[locationAPI](t, resp)
	if child.ParentID == nil || *child.ParentID != factory.ID {
		t.Fatalf("unexpected child location: %+v", child)
	}
	// Child of a different company's location is rejected on update.
	resp = env.do(t, http.MethodPatch, "/api/v1/company/locations/"+child.ID, adminA, map[string]any{
		"name": "Collection Center One", "parent_id": child.ID,
	})
	if resp.Status != http.StatusUnprocessableEntity || resp.Body.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("self parent = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, "/api/v1/company/locations/"+child.ID, adminA, map[string]any{
		"name": "Collection Center One", "county": "Kisumu",
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("update location = %d %s", resp.Status, resp.Raw)
	}
	updated := decodeData[locationAPI](t, resp)
	if updated.Name != "Collection Center One" || updated.County == nil || *updated.County != "Kisumu" {
		t.Fatalf("unexpected updated location: %+v", updated)
	}

	// Tenant isolation.
	resp = env.do(t, http.MethodGet, "/api/v1/company/locations/"+factory.ID, adminB, nil)
	if resp.Status != http.StatusNotFound || resp.Body.Error.Code != "LOCATION_NOT_FOUND" {
		t.Fatalf("company B get A's location = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPatch, "/api/v1/company/locations/"+factory.ID, adminB, map[string]any{"name": "Hijack"})
	if resp.Status != http.StatusNotFound {
		t.Fatalf("company B update A's location = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/company/locations", adminB, nil)
	if resp.Status != http.StatusOK || len(decodeData[[]locationAPI](t, resp)) != 0 {
		t.Fatalf("company B locations leaked: %d %s", resp.Status, resp.Raw)
	}

	// Deactivate and active-only list.
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations/"+child.ID+"/deactivate", adminA, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("deactivate location = %d %s", resp.Status, resp.Raw)
	}
	if deactivated := decodeData[locationAPI](t, resp); deactivated.IsActive {
		t.Fatalf("location should be inactive: %+v", deactivated)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations/"+child.ID+"/deactivate", adminA, nil)
	if resp.Status != http.StatusConflict || resp.Body.Error.Code != "LOCATION_INACTIVE" {
		t.Fatalf("deactivate twice = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/company/locations?active_only=true", auditorA, nil)
	if resp.Status != http.StatusOK || len(decodeData[[]locationAPI](t, resp)) != 1 {
		t.Fatalf("active locations = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodGet, "/api/v1/company/locations", auditorA, nil)
	if resp.Status != http.StatusOK || len(decodeData[[]locationAPI](t, resp)) != 2 {
		t.Fatalf("all locations = %d %s", resp.Status, resp.Raw)
	}
	resp = env.do(t, http.MethodPost, "/api/v1/company/locations", adminA, map[string]any{
		"code": "CC-2", "name": "Inactive parent", "parent_id": child.ID,
	})
	if resp.Status != http.StatusUnprocessableEntity {
		t.Fatalf("inactive parent location = %d %s", resp.Status, resp.Raw)
	}
}
