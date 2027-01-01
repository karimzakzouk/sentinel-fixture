package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon(t *testing.T) {
	subtotal := 1000
	code := "UNKNOWN"
	got := ApplyDiscount(subtotal, code)
	want := subtotal // no discount applied
	if got != want {
		t.Errorf("ApplyDiscount(%d, %q) = %d; want %d", subtotal, code, got, want)
	}
}
