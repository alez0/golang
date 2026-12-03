package iojson

// Item is one row of the inventory document.
type Item struct {
	SKU  string `json:"sku"`
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

// ParseInventory decodes and validates a JSON array of items, preserving
// document order.
//
// TODO: implement. The tests in json-inventory_test.go are the contract.
func ParseInventory(data []byte) ([]Item, error) {
	return nil, nil
}

// EncodeInventory returns compact JSON sorted by SKU ascending.
// It must not mutate items.
//
// TODO: implement.
func EncodeInventory(items []Item) ([]byte, error) {
	return nil, nil
}
