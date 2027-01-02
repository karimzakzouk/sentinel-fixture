package checkout

import "testing"

// TestApplyDiscount_UnknownCoupon ensures ApplyDiscount safely handles unknown coupon codes.
// It must NOT panic and must return the subtotal unchanged for unknown coupons.
func TestApplyDiscount_UnknownCoupon(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ApplyDiscount panicked on unknown coupon code: %v", r)
		}
	}()

	subtotal := 1000
	unknownCode := "UNKNOWN"
	got := ApplyDiscount(subtotal, unknownCode)
	want := subtotal

	if got != want {
		t.Fatalf("ApplyDiscount with unknown coupon code = %d; want %d", got, want)
	}
}
