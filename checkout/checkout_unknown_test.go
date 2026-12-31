package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon(t *testing.T) {
	subtotal := 1234
	if got := ApplyDiscount(subtotal, "UNKNOWN"); got != subtotal {
		t.Fatalf("unknown coupon: want %d, got %d", subtotal, got)
	}
}
