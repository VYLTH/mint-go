package mint

// Subscription is a customer's active plan subscription.
type Subscription struct {
	ID                 string `json:"mint_id"`
	ExternalID         string `json:"external_id"`
	ExternalCustomerID string `json:"external_customer_id"`
	PlanCode           string `json:"plan_code"`
	Status             string `json:"status"`
	BillingTime        string `json:"billing_time"`
	SubscriptionAt     string `json:"subscription_at"`
	StartedAt          string `json:"started_at"`
}

// Usage is the current-period usage for a customer subscription.
type Usage struct {
	FromDatetime        string        `json:"from_datetime"`
	ToDatetime          string        `json:"to_datetime"`
	IssuingDate         string        `json:"issuing_date"`
	AmountCents         int64         `json:"amount_cents"`
	AmountCurrency      string        `json:"amount_currency"`
	TotalAmountCents    int64         `json:"total_amount_cents"`
	TotalAmountCurrency string        `json:"total_amount_currency"`
	ChargesUsage        []ChargeUsage `json:"charges_usage"`
}

// ChargeUsage is the usage for a single billable metric within a period.
type ChargeUsage struct {
	Units          string `json:"units"`
	AmountCents    int64  `json:"amount_cents"`
	AmountCurrency string `json:"amount_currency"`
	BillableMetric struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"billable_metric"`
}
