package checkout

import "testing"

// TestApplyDiscount_TriggerPanic reproduces the panic on invalid coupon code lookup.
func TestApplyDiscount_TriggerPanic(t *testing.T) {
	// This is a coupon code that does not exist in the catalog and is not empty,
	// which triggers LookupCoupon to return nil and dereference panic in ApplyDiscount.
	_ = ApplyDiscount(1000, "UNKNOWN")
}
