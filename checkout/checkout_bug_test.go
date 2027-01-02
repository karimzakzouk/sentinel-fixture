package checkout

import "testing"

func TestApplyDiscount_UnknownCouponDoesNotPanic(t *testing.T) {
	subtotal := 1000
	unknownCode := "UNKNOWN"

	// The current buggy code will panic on unknown coupon codes (nil pointer dereference).
	// We expect it NOT to panic and return the original subtotal unchanged.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ApplyDiscount panicked on unknown coupon code %q: %v", unknownCode, r)
		}
	}()

	got := ApplyDiscount(subtotal, unknownCode)
	if got != subtotal {
		t.Fatalf("unknown coupon: want total %d, got %d", subtotal, got)
	}
}
