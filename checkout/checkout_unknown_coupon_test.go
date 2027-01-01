package checkout

import (
	"testing"
)

func TestApplyDiscount_UnknownCouponPanics(t *testing.T) {
	// This test triggers the panic due to nil pointer dereference
	// when ApplyDiscount is called with an unknown coupon code that is not in catalog.

	subtotal := 1000
	coupon := "UNKNOWN"

	// The panic is from accessing PercentOff on a nil *Coupon
	// We do not recover, so the test will fail with panic as expected.
	_ = ApplyDiscount(subtotal, coupon)
}
