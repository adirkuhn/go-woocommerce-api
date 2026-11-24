package woocommerce

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestProductVariationsCreate(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodPost)
		assertPathSuffix(t, r, "/products/100/variations")
		writeJSON(w, &ProductVariation{ID: 200, Sku: "TS-001-367G", RegularPrice: "18.40"})
	})

	variation, _, err := client.ProductVariations.Create(context.Background(), "100", &ProductVariation{
		RegularPrice: "18.40",
		Attributes:   []VariationAttribute{{Name: "Weight", Option: "367g"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if variation.ID != 200 {
		t.Errorf("ID: got %d, want 200", variation.ID)
	}
	if variation.Sku != "TS-001-367G" {
		t.Errorf("Sku: got %s, want TS-001-367G", variation.Sku)
	}
}

func TestProductVariationsCreate_GlobalUniqueID(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		var body ProductVariation
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if body.GlobalUniqueID != "0012345678905" {
			t.Errorf("request GlobalUniqueID: got %q, want 0012345678905", body.GlobalUniqueID)
		}
		writeJSON(w, &ProductVariation{ID: 200, GlobalUniqueID: body.GlobalUniqueID})
	})

	variation, _, err := client.ProductVariations.Create(context.Background(), "100", &ProductVariation{
		RegularPrice: "18.40", GlobalUniqueID: "0012345678905",
		Attributes: []VariationAttribute{{Name: "Weight", Option: "367g"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if variation.GlobalUniqueID != "0012345678905" {
		t.Errorf("GlobalUniqueID: got %q, want 0012345678905", variation.GlobalUniqueID)
	}
}

func TestProductVariationsGet(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodGet)
		assertPathSuffix(t, r, "/products/100/variations/200")
		writeJSON(w, &ProductVariation{ID: 200, StockStatus: "instock"})
	})

	variation, _, err := client.ProductVariations.Get(context.Background(), "100", "200")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if variation.StockStatus != "instock" {
		t.Errorf("StockStatus: got %s, want instock", variation.StockStatus)
	}
}

func TestProductVariationsList(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodGet)
		assertPathSuffix(t, r, "/products/100/variations")
		if r.URL.Query().Get("per_page") != "50" {
			t.Errorf("expected per_page=50, got %q", r.URL.Query().Get("per_page"))
		}
		writeJSON(w, &[]ProductVariation{{ID: 200}, {ID: 201}, {ID: 202}})
	})

	variations, _, err := client.ProductVariations.List(context.Background(), "100", &ListProductVariationParams{PerPage: 50})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(variations) != 3 {
		t.Errorf("len: got %d, want 3", len(variations))
	}
}

func TestProductVariationsUpdate(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodPut)
		assertPathSuffix(t, r, "/products/100/variations/200")
		writeJSON(w, &ProductVariation{ID: 200, RegularPrice: "19.99"})
	})

	variation, _, err := client.ProductVariations.Update(context.Background(), "100", "200", &ProductVariation{RegularPrice: "19.99"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if variation.RegularPrice != "19.99" {
		t.Errorf("RegularPrice: got %s, want 19.99", variation.RegularPrice)
	}
}

// TestProductVariationsUpdate_ClearedSalePriceReachesTheWire is
// ProductVariation's counterpart to
// TestProductsUpdate_ClearedSalePriceReachesTheWire -- same omitempty
// footgun on the same field, on a separate struct.
func TestProductVariationsUpdate_ClearedSalePriceReachesTheWire(t *testing.T) {
	var raw map[string]json.RawMessage
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodPut)
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		writeJSON(w, &ProductVariation{ID: 200, RegularPrice: "19.99"})
	})

	clearedSalePrice := FlexibleString("")
	_, _, err := client.ProductVariations.Update(context.Background(), "100", "200", &ProductVariation{RegularPrice: "19.99", SalePrice: &clearedSalePrice})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	v, ok := raw["sale_price"]
	if !ok {
		t.Fatal("sale_price key missing from request body -- omitempty dropped a cleared sale price")
	}
	if string(v) != `""` {
		t.Errorf("sale_price: got %s, want empty string", v)
	}
}

// TestProductVariationsUpdate_UntouchedSalePriceStaysOffTheWire is
// ProductVariation's counterpart to
// TestProductsUpdate_UntouchedSalePriceStaysOffTheWire.
func TestProductVariationsUpdate_UntouchedSalePriceStaysOffTheWire(t *testing.T) {
	var raw map[string]json.RawMessage
	stockQuantity := 0
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		writeJSON(w, &ProductVariation{ID: 200})
	})

	_, _, err := client.ProductVariations.Update(context.Background(), "100", "200", &ProductVariation{StockQuantity: &stockQuantity})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := raw["sale_price"]; ok {
		t.Fatal("sale_price key present in a stock-only update -- would clear an existing sale price on Woo's side")
	}
}

func TestProductVariationsDelete(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodDelete)
		assertPathSuffix(t, r, "/products/100/variations/200")
		writeJSON(w, &ProductVariation{ID: 200})
	})

	variation, _, err := client.ProductVariations.Delete(context.Background(), "100", "200", &DeleteProductParams{Force: "true"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if variation.ID != 200 {
		t.Errorf("ID: got %d, want 200", variation.ID)
	}
}

func TestProductVariationsBatch(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodPost)
		assertPathSuffix(t, r, "/products/100/variations/batch")
		writeJSON(w, &BatchProductVariationUpdateResponse{
			Create: []ProductVariation{{ID: 201}},
			Delete: []ProductVariation{{ID: 199}},
		})
	})

	resp, _, err := client.ProductVariations.Batch(context.Background(), "100", &BatchProductVariationUpdate{
		Create: []ProductVariation{{RegularPrice: "12.00"}},
		Delete: []int{199},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Create) != 1 || resp.Create[0].ID != 201 {
		t.Errorf("Create: got %+v, want [{ID:201}]", resp.Create)
	}
	if len(resp.Delete) != 1 || resp.Delete[0].ID != 199 {
		t.Errorf("Delete: got %+v, want [{ID:199}]", resp.Delete)
	}
}

// ProductVariation's counterpart to
// TestProductsUpdate_ClearedSaleEndDateReachesTheWire.
func TestProductVariationsUpdate_ClearedSaleEndDateReachesTheWire(t *testing.T) {
	var raw map[string]json.RawMessage
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		writeJSON(w, &ProductVariation{ID: 200})
	})

	noEndDate := ""
	_, _, err := client.ProductVariations.Update(context.Background(), "100", "200", &ProductVariation{DateOnSaleTo: &noEndDate})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v, ok := raw["date_on_sale_to"]; !ok || string(v) != `""` {
		t.Fatalf("date_on_sale_to: got %s (present %v), want empty string", v, ok)
	}
}

// ProductVariation's counterpart to
// TestProductsUpdate_UntouchedSaleEndDateStaysOffTheWire.
func TestProductVariationsUpdate_UntouchedSaleEndDateStaysOffTheWire(t *testing.T) {
	var raw map[string]json.RawMessage
	stockQuantity := 0
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		writeJSON(w, &ProductVariation{ID: 200})
	})

	_, _, err := client.ProductVariations.Update(context.Background(), "100", "200", &ProductVariation{StockQuantity: &stockQuantity})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := raw["date_on_sale_to"]; ok {
		t.Fatal("date_on_sale_to key present in a stock-only update")
	}
}
