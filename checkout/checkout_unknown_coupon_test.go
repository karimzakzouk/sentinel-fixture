package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon(t *testing.T) {
	subtotal := 1000
	unknown := "UNKNOWN"
	if got := ApplyDiscount(subtotal, unknown); got != subtotal {
		t.Fatalf("unknown coupon: want %d, got %d", subtotal, got)
	}
}
