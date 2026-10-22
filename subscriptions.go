package nozle

import (
	"context"
	"net/url"
)

// Checkout creates a payment-aware checkout. QuoteID requires SubscriptionID.
func (c *Client) Checkout(ctx context.Context, p CheckoutParams) (CheckoutResult, error) {
	var out CheckoutResult
	if err := validateKey(c.apiKey, "checkout"); err != nil {
		return out, err
	}
	customer := p.CustomerID
	if customer == "" {
		customer = p.OrganizationID
	}
	if err := required("checkout", "customer_id", customer); err != nil {
		return out, err
	}
	if err := required("checkout", "plan_code", p.PlanCode); err != nil {
		return out, err
	}
	if p.QuoteID != "" && p.SubscriptionID == "" {
		return out, &ValidationError{"checkout", "QuoteID requires SubscriptionID"}
	}
	body := map[string]any{"customer_id": customer, "plan_code": p.PlanCode}
	if p.ReturnURL != "" {
		body["return_url"] = p.ReturnURL
	}
	if p.SubscriptionID != "" {
		body["subscription_id"] = p.SubscriptionID
	}
	if p.QuoteID != "" {
		body["quote_id"] = p.QuoteID
	}
	if p.ExternalEntityID != "" {
		body["external_entity_id"] = p.ExternalEntityID
	}
	if p.RegisterMandate != nil {
		body["register_mandate"] = *p.RegisterMandate
	}
	// Auto-pay options are sent only when set, so the payment connection's defaults apply.
	if p.SavePaymentMethod != nil {
		body["save_payment_method"] = *p.SavePaymentMethod
	}
	if len(p.PaymentMethods) > 0 {
		body["payment_methods"] = p.PaymentMethods
	}
	err := c.request(ctx, "checkout", "POST", false, "/api/v1/checkout", body, &out, p.IdempotencyKey)
	c.subscriptions.forget(customer) // the paid or scheduled change may replace the active subscription
	return out, err
}
func (c *Client) CheckoutInvoice(ctx context.Context, invoiceID, key string) (CheckoutResult, error) {
	var out CheckoutResult
	if err := validateKey(c.apiKey, "checkout_invoice"); err != nil {
		return out, err
	}
	if err := required("checkout_invoice", "invoice_id", invoiceID); err != nil {
		return out, err
	}
	err := c.request(ctx, "checkout_invoice", "POST", false, "/api/v1/checkout", map[string]any{"invoice_id": invoiceID}, &out, key)
	c.subscriptions.forget("") // an invoice carries no customer id here, so drop every entry
	return out, err
}

// ManagePaymentMethod lets a customer add or replace their saved payment method: send
// the customer to URL, the Stripe billing page or, for Razorpay with auto-pay enabled,
// Nozle's auto-pay setup page offering paymentMethods ("upi", "card", "bank_debit";
// none: the methods enabled on the payment connection). A Razorpay customer without
// auto-pay pays each invoice by payment link, so it returns a 422 *APIError where
// HasCode("razorpay_pays_by_link") and HasCode("auto_pay_not_enabled") are true. Needs
// a secret key. returnURL and key may be empty.
func (c *Client) ManagePaymentMethod(ctx context.Context, customerID, returnURL, key string, paymentMethods ...string) (ManagePaymentMethodResult, error) {
	var out struct {
		ManagePaymentMethod ManagePaymentMethodResult `json:"manage_payment_method"`
	}
	if err := validateKey(c.apiKey, "manage_payment_method"); err != nil {
		return out.ManagePaymentMethod, err
	}
	if err := required("manage_payment_method", "customer_id", customerID); err != nil {
		return out.ManagePaymentMethod, err
	}
	var body any
	fields := map[string]any{}
	if returnURL != "" {
		fields["return_url"] = returnURL
	}
	if len(paymentMethods) > 0 {
		fields["payment_methods"] = paymentMethods
	}
	if len(fields) > 0 {
		body = fields
	}
	err := c.request(ctx, "manage_payment_method", "POST", false, "/api/v1/customers/"+segment(customerID)+"/payment-method/manage", body, &out, key)
	return out.ManagePaymentMethod, err
}

// ListPaymentMethods returns the customer's saved payment methods: type, status and
// mandate terms, never card or bank details. Needs a secret key.
func (c *Client) ListPaymentMethods(ctx context.Context, customerID string) ([]PaymentMethod, error) {
	var out struct {
		PaymentMethods []PaymentMethod `json:"payment_methods"`
	}
	if err := validateKey(c.apiKey, "list_payment_methods"); err != nil {
		return nil, err
	}
	if err := required("list_payment_methods", "customer_id", customerID); err != nil {
		return nil, err
	}
	// shortcut: first page only (Core returns up to 100); add paging if a customer holds more.
	err := c.request(ctx, "list_payment_methods", "GET", false, "/api/v1/customers/"+segment(customerID)+"/payment-methods", nil, &out, "")
	return out.PaymentMethods, err
}
func (c *Client) CheckoutStatus(ctx context.Context, checkoutID string, scope CheckoutScope) (CheckoutStatus, error) {
	var out CheckoutStatus
	if err := validateKey(c.apiKey, "checkout_status"); err != nil {
		return out, err
	}
	q, err := scope.values()
	if err != nil {
		return out, err
	}
	err = c.request(ctx, "checkout_status", "GET", false, query("/api/v1/checkout/"+segment(checkoutID), q), nil, &out, "")
	if scope.CustomerID != "" {
		c.subscriptions.forget(scope.CustomerID) // payment may have activated a new subscription
	}
	return out, err
}
func (c *Client) VerifyCheckout(ctx context.Context, checkoutID string, v RazorpayVerification, scope CheckoutScope) (CheckoutStatus, error) {
	var out CheckoutStatus
	q, err := scope.values()
	if err != nil {
		return out, err
	}
	for _, field := range [][2]string{{"razorpay_order_id", v.RazorpayOrderID}, {"razorpay_payment_id", v.RazorpayPaymentID}, {"razorpay_signature", v.RazorpaySignature}} {
		if err := required("verify_checkout", field[0], field[1]); err != nil {
			return out, err
		}
	}
	err = c.request(ctx, "verify_checkout", "POST", false, query("/api/v1/checkout/"+segment(checkoutID)+"/verify", q), v, &out, "")
	if scope.CustomerID != "" {
		c.subscriptions.forget(scope.CustomerID)
	}
	return out, err
}
func (s CheckoutScope) values() (url.Values, error) {
	if s.CustomerID == "" && s.SubscriptionID == "" {
		return nil, nil
	}
	if s.CustomerID == "" || s.SubscriptionID == "" {
		return nil, &ValidationError{"checkout scope", "both customer and subscription IDs required"}
	}
	return url.Values{"customer_id": {s.CustomerID}, "subscription_id": {s.SubscriptionID}}, nil
}
func (c *Client) Subscribe(ctx context.Context, p SubscribeParams) (SubscribeResult, error) {
	var out SubscribeResult
	if err := validateKey(c.apiKey, "subscribe"); err != nil {
		return out, err
	}
	err := c.request(ctx, "subscribe", "POST", false, "/api/v1/subscribe", map[string]any{"customer_id": p.CustomerID, "plan_code": p.PlanCode}, &out, "")
	c.subscriptions.forget(p.CustomerID)
	if err == nil && out.Subscription.ExternalID != "" {
		out.SubscriptionID = out.Subscription.ExternalID
		out.Status = out.Subscription.Status
	}
	return out, err
}
func (c *Client) CancelSubscription(ctx context.Context, customer, subscription, policy string) (CancelSubscriptionResult, error) {
	var out CancelSubscriptionResult
	if err := validateKey(c.apiKey, "cancel_subscription"); err != nil {
		return out, err
	}
	if policy == "" {
		policy = "end_of_period"
	}
	q := url.Values{"customer_id": {customer}, "cancellation_policy": {policy}}
	err := c.request(ctx, "cancel_subscription", "DELETE", false, query("/api/v1/subscriptions/"+segment(subscription), q), nil, &out, "")
	c.subscriptions.forget(customer)
	if err == nil && out.Subscription.ExternalID != "" {
		out.SubscriptionID = out.Subscription.ExternalID
		out.Status = out.Subscription.Status
		out.EffectiveAt = out.Subscription.EndingAt
	}
	return out, err
}
func (c *Client) SubscriptionOptions(ctx context.Context, customer, subscription string) (SubscriptionOptions, error) {
	var out SubscriptionOptions
	q, err := (CheckoutScope{customer, subscription}).values()
	if err != nil {
		return out, err
	}
	err = c.request(ctx, "subscription_options", "GET", false, query("/api/v1/subscriptions/options", q), nil, &out, "")
	return out, err
}
func (c *Client) PreviewSubscriptionChange(ctx context.Context, customer, subscription, plan string) (SubscriptionChangePreview, error) {
	var out SubscriptionChangePreview
	err := c.request(ctx, "preview_subscription_change", "POST", false, "/api/v1/subscriptions/preview", map[string]string{"customer_id": customer, "subscription_id": subscription, "plan_code": plan}, &out, "")
	return out, err
}
func (c *Client) PreviewSubscriptionTransition(ctx context.Context, p SubscriptionTransitionParams) (SubscriptionTransitionResult, error) {
	var out SubscriptionTransitionResult
	if err := p.validate(); err != nil {
		return out, err
	}
	err := c.request(ctx, "preview_subscription_transition", "POST", false, "/api/v1/subscriptions/transitions/preview", p, &out, "")
	return out, err
}
func (c *Client) ApplySubscriptionTransition(ctx context.Context, p SubscriptionTransitionParams, key string) (SubscriptionTransitionResult, error) {
	var out SubscriptionTransitionResult
	if err := p.validate(); err != nil {
		return out, err
	}
	if err := idem("apply_subscription_transition", key); err != nil {
		return out, err
	}
	err := c.request(ctx, "apply_subscription_transition", "POST", false, "/api/v1/subscriptions/transitions", p, &out, key)
	c.subscriptions.forget(p.CustomerID)
	return out, err
}
func (c *Client) WithdrawPendingSubscriptionChange(ctx context.Context, customer, subscription, pending, key string) (WithdrawResult, error) {
	var out WithdrawResult
	if err := idem("withdraw_pending_subscription_change", key); err != nil {
		return out, err
	}
	err := c.request(ctx, "withdraw_pending_subscription_change", "POST", false, "/api/v1/subscriptions/transitions/withdraw", map[string]string{"customer_id": customer, "subscription_id": subscription, "pending_subscription_id": pending}, &out, key)
	return out, err
}
func (p SubscriptionTransitionParams) validate() error {
	if p.Operation != "cancel" && p.Operation != "downgrade" && p.Operation != "uncancel" {
		return &ValidationError{"transition", "invalid operation"}
	}
	if p.Operation == "downgrade" && p.TargetPlanCode == "" {
		return &ValidationError{"transition", "target plan required"}
	}
	if p.Operation != "downgrade" && p.TargetPlanCode != "" {
		return &ValidationError{"transition", "target plan forbidden"}
	}
	if p.QuoteID != "" && p.Operation != "downgrade" {
		return &ValidationError{"transition", "quote requires downgrade"}
	}
	if p.ExpectedEffectiveAt != "" && (p.Operation != "cancel" || p.Timing != "end_of_period") {
		return &ValidationError{"transition", "expected effective date requires end-of-period cancellation"}
	}
	return nil
}
