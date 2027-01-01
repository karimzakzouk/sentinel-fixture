package checkout

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestApplyDiscountPanicRepro(t *testing.T) {
	// Test with an unknown coupon code that triggers the panic due to nil pointer dereference
	unknownCouponCode := "UNKNOWN"
	total := ApplyDiscount(1000, unknownCouponCode)
	if total != 1000 {
		t.Errorf("Expected total to be 1000 with unknown coupon code, got %d", total)
	}

	// Test with empty coupon code returns subtotal as well
	total = ApplyDiscount(1000, "")
	if total != 1000 {
		t.Errorf("Expected total to be 1000 with empty coupon code, got %d", total)
	}

	// Test with a known coupon
	total = ApplyDiscount(1000, "SAVE10")
	if total != 900 {
		t.Errorf("Expected total to be 900 with SAVE10 coupon, got %d", total)
	}
}

func TestHTTPHandlerUnknownCoupon(t *testing.T) {
	// Setup a test server with the checkout handler
	mux := http.NewServeMux()
	mux.HandleFunc("/checkout", func(w http.ResponseWriter, r *http.Request) {
		total := ApplyDiscount(1000, r.URL.Query().Get("coupon"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("total=" + string(rune(total)) + "\n"))
	})
	req := httptest.NewRequest("GET", "/checkout?coupon=UNKNOWN", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
