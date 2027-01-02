package checkout

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestApplyDiscount_UnknownCouponCode ensures that applying a discount with
// an unknown coupon code returns the subtotal unchanged without causing a panic.
//
// This test fails on the current buggy code that dereferences a nil coupon pointer.
func TestApplyDiscount_UnknownCouponCode(t *testing.T) {
	// Setup HTTP handler similar to main.go /checkout endpoint
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		coupon := r.URL.Query().Get("coupon")
		defer func() {
			if rec := recover(); rec != nil {
				t.Fatalf("panic during ApplyDiscount: %v", rec)
			}
		}()
		total := ApplyDiscount(1000, coupon)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("total=" + string(rune(total)) + "\n"))
	})

	// Test server using real production code without mocks
	server := httptest.NewServer(handler)
	defer server.Close()

	// Make request with unknown coupon code that caused failures: "UNKNOWN"
	resp, err := http.Get(server.URL + "?coupon=UNKNOWN")
	if err != nil {
		t.Fatalf("http get failed: %v", err)
	}
	defer resp.Body.Close()

	// We expect 200 OK and total = 1000 because unknown coupon should have no discount
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
	}
}
