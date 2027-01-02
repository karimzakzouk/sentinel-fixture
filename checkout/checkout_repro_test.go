package checkout

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestApplyDiscount_UnknownCouponDoesNotPanic(t *testing.T) {
	// Setup a minimal HTTP handler as in main.go's /checkout but with the real ApplyDiscount
	var reqTotal atomic.Int64
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqTotal.Add(1)
		defer func() {
			if rec := recover(); rec != nil {
				t.Errorf("unexpected panic: %v", rec)
				http.Error(w, "panic", http.StatusInternalServerError)
			}
		}()
		code := r.URL.Query().Get("coupon")
		total := ApplyDiscount(1000, code)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("total=" + string(rune(total)) + "\n"))
	})

	// Create a request with an unknown coupon code that triggers the panic in buggy code
	req := httptest.NewRequest(http.MethodGet, "/checkout?coupon=UNKNOWN", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("status code = %d; want 200 OK (no panic)", w.Result().StatusCode)
	}
}
