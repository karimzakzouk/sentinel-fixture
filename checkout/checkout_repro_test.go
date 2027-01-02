package checkout

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// This repro test exercises the production HTTP handler that calls ApplyDiscount.
// It tests a coupon code that does not exist in catalog, which triggers the nil pointer dereference panic.
// The test expects stable behavior: no panic and a response that indicates no discount applied
// (because unknown coupon codes must be handled gracefully).

func TestHTTPApplyDiscount_UnknownCouponCode(t *testing.T) {
	// Setup the HTTP handler simulating main.main's /checkout handler.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// We use real production code: checkout.ApplyDiscount without mocks.
		defer func() {
			if rec := recover(); rec != nil {
				t.Errorf("handler panicked: %v\npanic is not expected", rec)
			}
		}()
		code := r.URL.Query().Get("coupon")
		total := ApplyDiscount(1000, code)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("total=" + itoa(total) + "\n"))
	})

	// Create a test server and request with an unknown coupon code "UNKNOWN".
	req := httptest.NewRequest("GET", "/checkout?coupon=UNKNOWN", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200 OK, got %d", resp.StatusCode)
	}

	// Read body
	body := w.Body.String()

	// The buggy code panics on unknown coupon; fixed code returns subtotal with no discount.
	expected := "total=1000\n"
	if body != expected {
		t.Fatalf("unexpected response body for unknown coupon: want %q, got %q", expected, body)
	}
}

// Helper function: integer to decimal string.
// Avoid importing strconv to keep minimal and stable.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	pos := len(b)
	neg := false
	if i < 0 {
		neg = true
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
