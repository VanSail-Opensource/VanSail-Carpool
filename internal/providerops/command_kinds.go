package providerops

const (
	// KindSubscriptionRevoke rotates one member subscription credential.
	KindSubscriptionRevoke = "subscription_revoke"
	// KindOutboxRetry makes one failed local job eligible again.
	KindOutboxRetry = "outbox_retry"
	// KindPaymentRefund reverses one provider-funded balance credit.
	KindPaymentRefund = "payment_refund"
)
