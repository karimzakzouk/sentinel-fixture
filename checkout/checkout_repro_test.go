package checkout

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApplyDiscount_UnknownCouponPanic(t *testing.T) {
	// This test reproduces the panic caused by dereferencing a nil *Coupon when
	// applying an unknown coupon code.
	// It exercises the real production code without mocking and expects the fix:
	// returning the original subtotal when coupon is unknown, without panic.

	// Prepare the HTTP handler that mimics main.go /checkout endpoint logic.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("coupon")
		// The panic occurs here if coupon unknown (nil dereference)
		total := ApplyDiscount(1000, code)
		fmt.Fprintf(w, "total=%d\n", total)
	})

	// Test with a known coupon first to verify normal behavior.
	reqKnown := httptest.NewRequest("GET", "/checkout?coupon=SAVE10", nil)
	wKnown := httptest.NewRecorder()
	handler.ServeHTTP(wKnown, reqKnown)
	respKnown := wKnown.Result()
	if respKnown.StatusCode != http.StatusOK {
		t.Fatalf("known coupon: expected status 200 OK, got %d", respKnown.StatusCode)
	}
	bodyKnown := wKnown.Body.String()
	if !strings.Contains(bodyKnown, "total=900") {
		t.Fatalf("known coupon: expected total=900, got body %q", bodyKnown)
	}

	// Test with an unknown coupon to reproduce the panic in buggy code.
	reqUnknown := httptest.NewRequest("GET", "/checkout?coupon=UNKNOWN", nil)
	wUnknown := httptest.NewRecorder()

	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("unexpected panic for unknown coupon: %v", rec)
		}
	}()

	handler.ServeHTTP(wUnknown, reqUnknown)
	respUnknown := wUnknown.Result()
	if respUnknown.StatusCode != http.StatusOK {
		t.Fatalf("unknown coupon: expected status 200 OK, got %d", respUnknown.StatusCode)
	}
	bodyUnknown := wUnknown.Body.String()

	// The correct behavior is to NOT panic but return full price (1000 cents).
	// So body should show total=1000
	if !strings.Contains(bodyUnknown, "total=1000") {
		t.Fatalf("unknown coupon: expected total=1000, got body %q", bodyUnknown)
	}
}
