package response

type BundleItem struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
	Stock    int64  `json:"stock"`
}

type Bundle struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	PricePoints int64        `json:"price_points"`
	Stock       int64        `json:"stock"`
	Items       []BundleItem `json:"items"`
}

type PurchaseBundle struct {
	Driver     Driver          `json:"driver"`
	Bundle     Bundle          `json:"bundle"`
	AddedItems []InventoryItem `json:"added_items"`
}
