package checkout

import "testing"

func TestApplyDiscount_NilCoupon(t *testing.T) {
	// Test with an unknown coupon code which will cause LookupCoupon to return nil
	subtotal := 1000
	coupon := "UNKNOWN"
	got := ApplyDiscount(subtotal, coupon)
	if got != subtotal {
		t.Errorf("unknown coupon: want %d, got %d", subtotal, got)
	}
}