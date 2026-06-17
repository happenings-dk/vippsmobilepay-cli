package cli

// The four management/reporting APIs, modeled as command groups over the
// documented endpoints. Anything not modeled is reachable via 'vipps api'.
// See https://developer.vippsmobilepay.com/docs/APIs/.

var managementEndpoints = []endpoint{
	{use: "merchant", short: "Get merchant information", path: "/management/v1/merchants/{scheme}/{id}", args: []string{"scheme", "id"}},
	{use: "merchant-sales-units", short: "List a merchant's sales units", path: "/management/v1/merchants/{scheme}/{id}/sales-units", args: []string{"scheme", "id"}},
	{use: "sales-units", short: "List sales units", path: "/management/v1/sales-units", query: true},
	{use: "sales-unit", short: "Get a sales unit by MSN", path: "/management/v1/sales-units/{msn}", args: []string{"msn"}},
	{use: "product-orders", short: "List product orders", path: "/management/v2/product-orders", query: true},
	{use: "product-order", short: "Get product order details", path: "/management/v2/product-orders/{productOrderId}/details", args: []string{"productOrderId"}},
	{use: "create-product-order", short: "Create (prefill) a product order", method: "POST", path: "/management/v1/product-orders", body: true},
	{use: "delete-product-order", short: "Delete a product order", method: "DELETE", path: "/management/v1/product-orders/{productOrderId}", args: []string{"productOrderId"}},
	{use: "price-packages", short: "List partner price packages", path: "/management/v1/partners/price-packages", query: true},
}

var reportEndpoints = []endpoint{
	{use: "ledgers", short: "List available ledgers", path: "/settlement/v1/ledgers", query: true},
	{use: "by-date", short: "Report for a ledger date (topic: funds|fees)", path: "/report/v2/ledgers/{ledgerId}/{topic}/dates/{ledgerDate}", args: []string{"ledgerId", "topic", "ledgerDate"}, query: true},
	{use: "feed", short: "Report feed of entries (topic: funds|fees)", path: "/report/v2/ledgers/{ledgerId}/{topic}/feed", args: []string{"ledgerId", "topic"}, query: true},
}

var salesEndpoints = []endpoint{
	{use: "ledger", short: "Sales events for a ledger", path: "/report/v1/ledgers/{ledgerId}", args: []string{"ledgerId"}, query: true},
	{use: "by-date", short: "Sales events for a ledger date", path: "/report/v1/ledgers/{ledgerId}/dates/{ledgerDate}", args: []string{"ledgerId", "ledgerDate"}, query: true},
	{use: "by-reference", short: "Sales events by order reference", path: "/report/v1/ledgers/{ledgerId}/references/{reference}", args: []string{"ledgerId", "reference"}},
	{use: "by-psp-reference", short: "Sales events by PSP reference", path: "/report/v1/ledgers/{ledgerId}/psp-references/{pspReference}", args: []string{"ledgerId", "pspReference"}},
}

var donationsEndpoints = []endpoint{
	{use: "agreement", short: "Get a donation agreement", path: "/donations/v1/agreements/{agreementId}", args: []string{"agreementId"}},
	{use: "stop", short: "Stop a donation agreement", method: "POST", path: "/donations/v1/agreements/{agreementId}/stop", args: []string{"agreementId"}, body: true},
	{use: "payments", short: "List donation payment records", path: "/donations/v1/reports/payments", query: true},
}

func init() {
	rootCmd.AddCommand(
		group("management", []string{"mgmt"}, "Management API: sales units, merchants, product orders", managementEndpoints),
		group("report", nil, "Report API: settlement/transaction data (funds, fees, payouts)", reportEndpoints),
		group("sales", nil, "Sales API: order lines, VAT and sales context", salesEndpoints),
		group("donations", nil, "Donations API: donation agreements and payment records", donationsEndpoints),
	)
}
