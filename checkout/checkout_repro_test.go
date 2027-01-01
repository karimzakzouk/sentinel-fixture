package checkout

import "testing"

func TestApplyDiscount_UnknownCoupon_ShouldPanic(t *testing.T) {
	// Calling ApplyDiscount with an unknown coupon code triggers panic due to nil deref.
	// We deliberately do NOT recover the panic to reproduce the incident.
	ApplyDiscount(1000, "UNKNOWN")
}
