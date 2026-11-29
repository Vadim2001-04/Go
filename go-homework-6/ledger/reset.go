package ledger

// Reset clears in-memory transactions and budgets.
// It is intended for tests and local development scenarios.
func Reset() {
	transactions = nil
	budgets = make(map[string]Budget)
}
