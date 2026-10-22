package nozle

import "encoding/json"

// PingResult is the response from the /api/v1/ping endpoint.
type PingResult struct {
	OK     bool   `json:"ok"`
	Engine string `json:"engine"`
}

// CanResult is the response from the /api/v1/can endpoint.
type CanResult struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
	Used    int    `json:"used"`
	// Limit and Remaining are nil for an unlimited feature (the API sends null), never 0: a zero allowance means none left.
	Limit         *int              `json:"limit"`
	Remaining     *int              `json:"remaining"`
	FeatureType   string            `json:"feature_type"`
	Configuration map[string]string `json:"configuration"`
	Overage       bool              `json:"overage"`
	Economics     *CanEconomics     `json:"economics"`
	Policy        json.RawMessage   `json:"policy"`
}

// Plan is a billing plan returned by the /api/v1/plans endpoint.
type Plan struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	AmountCents    int    `json:"amount_cents"`
	AmountCurrency string `json:"amount_currency"`
	Interval       string `json:"interval"`
}

// TrackParams holds the fields for a single usage event.
type TrackParams struct {
	CustomerID     string
	Event          string
	Metadata       map[string]interface{}
	SubscriptionID string
	TransactionID  string
	Timestamp      string
}

// MeterEvent holds the fields for one event in a batch.
type MeterEvent struct {
	CustomerID     string
	Event          string
	Metadata       map[string]interface{}
	TransactionID  string
	SubscriptionID string
	Timestamp      string
}

// CheckoutParams holds the fields for creating a checkout session.
type CheckoutParams struct {
	OrganizationID   string // Deprecated: use CustomerID
	CustomerID       string
	PlanCode         string
	ReturnURL        string
	SubscriptionID   string
	QuoteID          string
	ExternalEntityID string
	IdempotencyKey   string
	// RegisterMandate is the older name of SavePaymentMethod.
	RegisterMandate *bool
	// SavePaymentMethod also sets up auto-pay: later invoices are charged to the saved
	// payment method. With Razorpay the result is Type "hosted" with PaymentURL, Nozle's
	// page where the customer chooses a method.
	SavePaymentMethod *bool
	// PaymentMethods narrows the auto-pay methods offered ("upi", "card", "bank_debit").
	// Empty: the methods enabled on the payment connection.
	PaymentMethods []string
}

// ManagePaymentMethodResult is the result of ManagePaymentMethod.
type ManagePaymentMethodResult struct {
	// URL is the page to redirect the customer to: the Stripe billing page, or for
	// Razorpay with auto-pay Nozle's auto-pay setup page.
	URL       string `json:"url"`
	ExpiresAt string `json:"expires_at"`
	// Provider is "stripe" or "razorpay".
	Provider string `json:"provider"`
}

// PaymentMethod is a saved payment method (an auto-pay mandate for Razorpay). Nozle
// keeps provider references and mandate state only, never card, UPI or bank details.
// It is also the Object of the payment_method.created, payment_method.updated and
// payment_method.deleted webhooks.
type PaymentMethod struct {
	NozleID   string `json:"nozle_id"`
	IsDefault bool   `json:"is_default"`
	// Type is "card", "upi" or "bank_debit"; other Stripe method types pass through.
	Type string `json:"type"`
	// Status is "pending" (until the provider confirms the mandate; bank debit can take
	// a few working days), "active", "paused", "cancelled", "rejected" or "inactive".
	Status string `json:"status"`
	// MaxAmountCents is the mandate limit per debit; nil without one.
	MaxAmountCents *int `json:"max_amount_cents"`
	// ExpiresAt is when the mandate expires (RFC 3339); empty without one.
	ExpiresAt           string `json:"expires_at"`
	ExternalCustomerID  string `json:"external_customer_id"`
	PaymentProviderCode string `json:"payment_provider_code"`
	PaymentProviderName string `json:"payment_provider_name"`
	PaymentProviderType string `json:"payment_provider_type"`
	ProviderMethodID    string `json:"provider_method_id"`
	CreatedAt           string `json:"created_at"`
}

// CheckoutResult is the response from the /api/v1/checkout endpoint. Type selects
// which fields are set: "stripe" (ClientSecret), "razorpay" (KeyID, OrderID,
// AmountCents, Currency, ExpiresAt), "hosted" (PaymentURL: a Razorpay payment link, or
// Nozle's auto-pay setup page with SavePaymentMethod), "processing" (CheckoutID and
// Status: Razorpay while the order is created, or Stripe when a quoted upgrade is
// replayed while its webhook is pending), "completed" and "scheduled". Fields that
// do not apply stay at their zero value.
type CheckoutResult struct {
	Type       string `json:"type"`
	PaymentURL string `json:"payment_url"`
	CheckoutID string `json:"checkout_id"`
	// ClientSecret is the embedded Stripe Checkout Session secret ("cs_...").
	ClientSecret string `json:"client_secret"`
	KeyID        string `json:"key_id"`
	OrderID      string `json:"order_id"`
	InvoiceID    string `json:"invoice_id"`
	// PlanUpgradeIntentID is set instead of InvoiceID for a paid upgrade.
	PlanUpgradeIntentID string `json:"plan_upgrade_intent_id"`
	// AmountCents is in the currency's minor unit (paise for INR).
	AmountCents    int         `json:"amount_cents"`
	AmountDueCents json.Number `json:"amount_due_cents"`
	Currency       string      `json:"currency"`
	// ExpiresAt is set on Razorpay, hosted and processing results.
	ExpiresAt string `json:"expires_at"`
	// Deprecated: CustomerID, Recurring and MandateMaxAmountCents belonged to the Razorpay
	// modal mandate checkout; auto-pay is now set up on a hosted page (SavePaymentMethod).
	CustomerID            string `json:"customer_id"`
	Recurring             bool   `json:"recurring"`
	MandateMaxAmountCents int    `json:"mandate_max_amount_cents"`
	Status                string `json:"status"`
	// PaymentSource is "credits" or "none" on a completed result.
	PaymentSource  string `json:"payment_source"`
	SubscriptionID string `json:"subscription_id"`
	PlanCode       string `json:"plan_code"`
	// TransitionDirection ("upgrade" or "downgrade") and TransitionPolicy are set
	// on a scheduled result.
	TransitionDirection    string `json:"transition_direction"`
	TransitionPolicy       string `json:"transition_policy"`
	ExternalSubscriptionID string `json:"external_subscription_id"`
	ExternalEntityID       string `json:"external_entity_id"`
	EffectiveAt            string `json:"effective_at"`
	RenewalAt              string `json:"renewal_at"`
}

// SubscribeParams holds the fields for subscribing a customer.
type SubscribeParams struct {
	CustomerID string
	PlanCode   string
}

// SubscribeResult is the response from the /api/v1/subscribe endpoint.
type BillingSubscription struct {
	ExternalID   string `json:"external_id"`
	Status       string `json:"status"`
	PlanCode     string `json:"plan_code"`
	EndingAt     string `json:"ending_at"`
	TerminatedAt string `json:"terminated_at"`
}
type SubscribeResult struct {
	Subscription   BillingSubscription `json:"subscription"`
	SubscriptionID string              `json:"subscription_id"`
	Status         string              `json:"status"`
}

// CanEconomics preserves exact decimal estimates returned by Engine.
type CanEconomics struct {
	Status                      string   `json:"status"`
	Currency                    string   `json:"currency"`
	EstimatedIncrementalCost    Decimal  `json:"estimated_incremental_cost"`
	EstimatedIncrementalRevenue Decimal  `json:"estimated_incremental_revenue"`
	EstimatedIncrementalMargin  Decimal  `json:"estimated_incremental_margin"`
	EstimatedMarginPercent      Decimal  `json:"estimated_margin_percent"`
	RuleVersionIDs              []string `json:"rule_version_ids"`
	Includes                    []string `json:"includes"`
	Excludes                    []string `json:"excludes"`
	CalculatedAt                string   `json:"calculated_at"`
}
