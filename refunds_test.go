package woocommerce

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

//go:embed test_data/refunds.json
var refundsJSON []byte

var refundIgnoreOpts = []cmp.Option{
	// ignore unstable / API-generated fields
	cmpopts.IgnoreFields(Refund{}),
}

func TestRefundsCreate(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodPost)
		assertPathSuffix(t, r, "/orders/10/refunds")
		writeJSON(w, &Refund{ID: 1, Amount: "15.00", Reason: "Customer request"})
	})

	refund, _, err := client.Refunds.Create(context.Background(), "10", &Refund{Amount: "15.00", Reason: "Customer request"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if refund.ID != 1 {
		t.Errorf("ID: got %d, want 1", refund.ID)
	}
	if refund.Amount != "15.00" {
		t.Errorf("Amount: got %s, want 15.00", refund.Amount)
	}
}

func TestRefundsGet(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodGet)
		assertPathSuffix(t, r, "/orders/10/refunds/1")
		writeJSON(w, &Refund{ID: 1, Amount: "15.00"})
	})

	refund, _, err := client.Refunds.Get(context.Background(), "10", "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if refund.ID != 1 {
		t.Errorf("ID: got %d, want 1", refund.ID)
	}
}

func TestRefundsList(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodGet)
		assertPathSuffix(t, r, "/orders/10/refunds")
		if r.URL.Query().Get("per_page") != "5" {
			t.Errorf("expected per_page=5, got %q", r.URL.Query().Get("per_page"))
		}
		writeJSON(w, &[]Refund{{ID: 1}, {ID: 2}})
	})

	refunds, _, err := client.Refunds.List(context.Background(), "10", &ListRefundParams{PerPage: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(refunds) != 2 {
		t.Errorf("len: got %d, want 2", len(refunds))
	}
}

func TestRefundsDelete(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodDelete)
		assertPathSuffix(t, r, "/orders/10/refunds/1")
		writeJSON(w, &Refund{ID: 1})
	})

	refund, _, err := client.Refunds.Delete(context.Background(), "10", "1", &DeleteRefundParams{Force: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if refund.ID != 1 {
		t.Errorf("ID: got %d, want 1", refund.ID)
	}
}

func TestRefundsError(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		writeAPIError(w, http.StatusNotFound, "Refund not found")
	})

	_, _, err := client.Refunds.Get(context.Background(), "10", "999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if apiErr, ok := err.(*ErrorResponse); !ok {
		t.Errorf("expected *ErrorResponse, got %T", err)
	} else if apiErr.Message != "Refund not found" {
		t.Errorf("message: got %q, want %q", apiErr.Message, "Refund not found")
	}
}

func TestRefundsList_RealJSON(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodGet)
		assertPathSuffix(t, r, "/orders/723/refunds")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(string(refundsJSON)))
	})

	refunds, _, err := client.Refunds.List(context.Background(), "723", &ListRefundParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(refunds) != 2 {
		t.Fatalf("len: got %d, want 2", len(refunds))
	}

	wantRefunds := loadRefundsFixture(t)

	for i := range refunds {
		assertRefund(t, &refunds[i], &wantRefunds[i])
	}
}

func assertRefund(t *testing.T, got *Refund, want *Refund) {
	t.Helper()

	if diff := cmp.Diff(want, got, refundIgnoreOpts...); diff != "" {
		t.Fatalf("refund mismatch (-want +got):\n%s", diff)
	}
}

func loadRefundsFixture(t *testing.T) []Refund {
	t.Helper()

	var refunds []Refund
	if err := json.Unmarshal(refundsJSON, &refunds); err != nil {
		t.Fatalf("invalid fixture: %v", err)
	}

	return refunds
}

func boolPtr(b bool) *bool { return &b }

// captureRefundBody runs Create against a test server and returns the raw JSON
// object the client sent.
func captureRefundBody(t *testing.T, refund *Refund) map[string]json.RawMessage {
	t.Helper()
	var raw map[string]json.RawMessage
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, http.MethodPost)
		assertPathSuffix(t, r, "/orders/10/refunds")
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		writeJSON(w, &Refund{ID: 1})
	})
	if _, _, err := client.Refunds.Create(context.Background(), "10", refund); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return raw
}

func TestRefundsCreate_SendsExplicitFalseRestockAndTrueApiRefund(t *testing.T) {
	raw := captureRefundBody(t, &Refund{
		Amount:     "5.00",
		ApiRefund:  boolPtr(true),
		ApiRestock: boolPtr(false),
	})
	if got := string(raw["api_restock"]); got != "false" {
		t.Errorf("api_restock: got %q, want false", got)
	}
	if got := string(raw["api_refund"]); got != "true" {
		t.Errorf("api_refund: got %q, want true", got)
	}

	raw = captureRefundBody(t, &Refund{Amount: "5.00", ApiRefund: boolPtr(false)})
	if got := string(raw["api_refund"]); got != "false" {
		t.Errorf("api_refund: got %q, want false", got)
	}
}

func TestRefundsCreate_OmitsRestockAndApiRefundWhenNil(t *testing.T) {
	raw := captureRefundBody(t, &Refund{Amount: "5.00"})
	if _, ok := raw["api_restock"]; ok {
		t.Errorf("api_restock should be omitted, got %s", raw["api_restock"])
	}
	if _, ok := raw["api_refund"]; ok {
		t.Errorf("api_refund should be omitted, got %s", raw["api_refund"])
	}
}

func TestRefundsCreate_SerialisesLineItemRefundTax(t *testing.T) {
	raw := captureRefundBody(t, &Refund{
		Amount: "12.10",
		LineItems: []RefundLineItem{{
			ID:          73,
			Quantity:    1,
			RefundTotal: 10,
			RefundTax:   []RefundTax{{ID: 2, RefundTotal: 2.1}},
		}},
	})
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw["line_items"], &items); err != nil {
		t.Fatalf("line_items: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("line_items len: got %d, want 1", len(items))
	}
	if got := string(items[0]["refund_tax"]); got != `[{"id":2,"refund_total":2.1}]` {
		t.Errorf("refund_tax: got %s", got)
	}
	if got := string(items[0]["refund_total"]); got != "10" {
		t.Errorf("refund_total: got %s", got)
	}
	if got := string(items[0]["quantity"]); got != "1" {
		t.Errorf("quantity: got %s", got)
	}
}

func TestRefundsList_DecodesMetaDataAndRefundedPayment(t *testing.T) {
	client := newTestServerFn(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":726,"amount":"10.00","refunded_payment":true,
			"meta_data":[{"id":9,"key":"commerceos_refund_id","value":"5b0c2f3e-1111-4a2b-9c3d-000000000001"}]}]`))
	})
	refunds, _, err := client.Refunds.List(context.Background(), "723", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(refunds) != 1 {
		t.Fatalf("len: got %d, want 1", len(refunds))
	}
	got := refunds[0]
	if !got.RefundedPayment {
		t.Errorf("RefundedPayment: got false, want true")
	}
	if len(got.MetaData) != 1 || got.MetaData[0].Key != "commerceos_refund_id" {
		t.Fatalf("MetaData: got %+v", got.MetaData)
	}
	if v, _ := got.MetaData[0].Value.(string); v != "5b0c2f3e-1111-4a2b-9c3d-000000000001" {
		t.Errorf("meta value: got %v", got.MetaData[0].Value)
	}
}
