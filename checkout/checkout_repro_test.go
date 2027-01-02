package checkout

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestApplyDiscountInvalidCouponPanics(t *testing.T) {
	// This test verifies that using an unknown coupon code "UNKNOWN" causes a panic in ApplyDiscount.
	// The test will fail on the current buggy code (which panics on nil pointer dereference)
	// and will pass once the bug is fixed (ApplyDiscount safely handles unknown coupons).

	t.Helper()

	// Create an HTTP server mux simulating the real production /checkout handler behavior
	mux := http.NewServeMux()
	mux.HandleFunc("/checkout", func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				// Fail the test if a panic occurs (the bug)
				t.Fatalf("Test failed: panic occurred applying discount: %v", rec)
			}
		}()

		code := r.URL.Query().Get("coupon")
		total := ApplyDiscount(1000, code)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("total=" + itoa(total) + "\n"))
	})

	// Start test server with this mux
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// Issue an HTTP request with coupon=UNKNOWN (this triggered the panic before)
	resp, err := http.Get(ts.URL + "/checkout?coupon=UNKNOWN")
	if err != nil {
		t.Fatalf("unexpected error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200 OK, got %d", resp.StatusCode)
	}
}

// itoa converts integer to string without importing strconv to keep test minimal.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	pos := len(b)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		b[pos] = '-'
	}
	return string(b[pos:])
}
