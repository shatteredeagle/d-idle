package watch

// VaultOrder is one row of the orders strip (internal/vaultkeep.OrderRow as the page reads it). Kind, State, Wait and WhyCode
// are codes; the page words them from vault.json (orders.*).
type VaultOrder struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`  // revealgold, sale, keep, reveal, sell, equip
	State   string   `json:"state"` // queued, running, done, failed, cancelled
	Items   int      `json:"items"`
	Done    int      `json:"done"`
	Wait    string   `json:"wait,omitempty"`
	AgeSec  int      `json:"ageSec"`
	Cancel  bool     `json:"cancel"`
	IDs     []string `json:"ids,omitempty"`
	Why     string   `json:"why,omitempty"`
	WhyCode string   `json:"whyCode,omitempty"`
	Gold    int      `json:"gold,omitempty"`
}
