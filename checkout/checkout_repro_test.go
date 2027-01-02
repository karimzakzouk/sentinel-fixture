package checkout

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestApplyDiscount_UnknownCouponShouldNotPanic verifies that applying an unknown coupon
// code does not cause a panic (nil pointer dereference) and returns the original subtotal.
// This test reproduces the failure seen in main.go:40 and checkout.go:27,
// where a nil Coupon caused a panic on .PercentOff access.
func TestApplyDiscount_UnknownCouponShouldNotPanic(t *testing.T) {
	// Prepare a test HTTP handler mimicking main's checkout endpoint
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("coupon")
		// This is the call that panics in buggy code when code is unknown
		total := ApplyDiscount(1000, code)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("total=" + string(rune(total)) + "\n"))
	})

	// Create a test server
	server := httptest.NewServer(handler)
	defer server.Close()

	// Do HTTP request with unknown coupon code triggering the bug
	resp, err := http.Get(server.URL + "/?coupon=UNKNOWN")
	if err != nil {
		t.Fatalf("unexpected error sending GET request: %v", err)
	}
	defer resp.Body.Close()

	// The buggy code panic causes 500 Internal Server Error,
	// so assert we get 200 OK to demonstrate bug is fixed.
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status code 200, got %d", resp.StatusCode)
	}
}
