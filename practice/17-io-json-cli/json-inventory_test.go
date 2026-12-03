package iojson

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseInventory(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []Item
	}{
		{
			name: "document order preserved",
			data: `[{"sku":"b2","name":"Nut","qty":5},{"sku":"a1","name":"Bolt","qty":10}]`,
			want: []Item{
				{SKU: "b2", Name: "Nut", Qty: 5},
				{SKU: "a1", Name: "Bolt", Qty: 10},
			},
		},
		{
			name: "empty array",
			data: `[]`,
			want: []Item{},
		},
		{
			name: "single item",
			data: `[{"sku":"x9","name":"Gear","qty":0}]`,
			want: []Item{{SKU: "x9", Name: "Gear", Qty: 0}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseInventory([]byte(tt.data))
			if err != nil {
				t.Fatalf("ParseInventory(%s) returned error: %v", tt.data, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("ParseInventory(%s) returned %d items, want %d: %v", tt.data, len(got), len(tt.want), got)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseInventory(%s) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func TestParseInventoryErrors(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{"malformed json", `not json`},
		{"truncated", `[{"sku":"a1"`},
		{"wrong shape", `{"sku":"a1"}`},
		{"empty sku", `[{"sku":"","name":"X","qty":1}]`},
		{"whitespace sku", `[{"sku":"   ","name":"X","qty":1}]`},
		{"negative qty", `[{"sku":"a1","name":"X","qty":-1}]`},
		{"second item invalid", `[{"sku":"a1","name":"X","qty":1},{"sku":"","name":"Y","qty":2}]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseInventory([]byte(tt.data))
			if err == nil {
				t.Fatalf("ParseInventory(%s) = nil error, want an error", tt.data)
			}
		})
	}
}

func TestEncodeInventory(t *testing.T) {
	tests := []struct {
		name  string
		items []Item
		want  string
	}{
		{
			name: "sorted by sku",
			items: []Item{
				{SKU: "b2", Name: "Nut", Qty: 5},
				{SKU: "a1", Name: "Bolt", Qty: 10},
			},
			want: `[{"sku":"a1","name":"Bolt","qty":10},{"sku":"b2","name":"Nut","qty":5}]`,
		},
		{
			name:  "empty",
			items: []Item{},
			want:  `[]`,
		},
		{
			name:  "nil slice still encodes as an array",
			items: nil,
			want:  `[]`,
		},
		{
			name: "duplicate skus stay adjacent",
			items: []Item{
				{SKU: "b", Name: "B", Qty: 1},
				{SKU: "a", Name: "A1", Qty: 2},
				{SKU: "a", Name: "A2", Qty: 3},
			},
			want: `[{"sku":"a","name":"A1","qty":2},{"sku":"a","name":"A2","qty":3},{"sku":"b","name":"B","qty":1}]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]Item{}, tt.items...)
			got, err := EncodeInventory(tt.items)
			if err != nil {
				t.Fatalf("EncodeInventory returned error: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("EncodeInventory = %s, want %s", got, tt.want)
			}
			if len(tt.items) != len(original) {
				t.Fatalf("EncodeInventory changed the slice length")
			}
			if len(original) > 0 && !reflect.DeepEqual(tt.items, original) {
				t.Errorf("EncodeInventory mutated its input: %v -> %v", original, tt.items)
			}
		})
	}
}

func TestInventoryRoundTrip(t *testing.T) {
	data := `[{"sku":"a1","name":"Bolt","qty":10},{"sku":"b2","name":"Nut","qty":5}]`
	items, err := ParseInventory([]byte(data))
	if err != nil {
		t.Fatalf("ParseInventory: %v", err)
	}
	out, err := EncodeInventory(items)
	if err != nil {
		t.Fatalf("EncodeInventory: %v", err)
	}
	if string(out) != data {
		t.Errorf("round trip = %s, want %s", out, data)
	}
	if strings.Contains(string(out), "\n") {
		t.Error("EncodeInventory added whitespace; compact JSON expected")
	}
}
