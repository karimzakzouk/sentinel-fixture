package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/karimzakzouk/sentinel-fixture/checkout"
)

func TestApplyDiscount_UnknownCouponPanics(t *testing.T) {
	d := func() (didPanic bool) {
		defer func() {
			if r := recover(); r != nil {
				didPanic = true
			}
		}()
		_ = checkout.ApplyDiscount(1000, "UNKNOWN")
		return false
	}()
	if d {
		t.Fatalf("ApplyDiscount panicked on unknown coupon")
	}
}

func TestHandlerDoesNotPanicUnknownCoupon(t *testing.T) {
	// This simulates the HTTP handler wrapping ApplyDiscount like in main.main.func3
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Assuming coupon query param extraction
		coupon := r.URL.Query().Get("coupon")
		_ = checkout.ApplyDiscount(1000, coupon)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/checkout?coupon=UNKNOWN", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected status OK; got %v", w.Result().StatusCode)
	}
}
