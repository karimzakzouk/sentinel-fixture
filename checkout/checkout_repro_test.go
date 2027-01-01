package checkout

import "testing"

func TestApplyDiscount_UnknownCouponPanics(t *testing.T) {
	// This test reproduces the nil pointer panic when applying an unknown coupon code
	// which triggers a nil Coupon pointer dereference as per incident inc-68dabc3c

	subtotal := 1000
	couponCode := "UNKNOWN"

	// The panic in ApplyDiscount is due to dereferencing nil pointer for unknown coupon
	// We don't recover here to allow test failure showing panic.
	_ = ApplyDiscount(subtotal, couponCode)
}