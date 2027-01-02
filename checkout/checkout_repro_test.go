package checkout

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestApplyDiscount_UnknownCoupon_panics reproduces the invalid memory address panic for unknown coupon code.
// It exercises the real production code and expects no panic, but the current buggy code panics.
// The test will fail with the buggy code and pass once fixed.
func TestApplyDiscount_UnknownCoupon_panics(t *testing.T) {
	// Create a handler wrapping the production HTTP handler logic for /checkout
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				// We don't expect a panic, so fail the test with recovered panic info.
				t.Fatalf("handler panicked unexpectedly: %v", rec)
			}
		}()
		code := r.URL.Query().Get("coupon")
		total := ApplyDiscount(1000, code)
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("total=" + string(rune(total)) + "\n"))
		if err != nil {
			t.Fatalf("failed to write response: %v", err)
		}
	})

	// Use the unknown coupon code which triggers the panic in buggy code.
	req := httptest.NewRequest(http.MethodGet, "/checkout?coupon=UNKNOWN", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if got, want := res.Code, http.StatusOK; got != want {
		t.Fatalf("unexpected status code: got %d, want %d", got, want)
	}
}
