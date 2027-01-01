package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon(t *testing.T) {
	subtotal := 1000
	couponCode := "UNKNOWN"
	got := ApplyDiscount(subtotal, couponCode)
	want := subtotal // unknown coupon should not change the total

	if got != want {
		t.Errorf("ApplyDiscount(%d, %q) = %d; want %d", subtotal, couponCode, got, want)
	}
}
