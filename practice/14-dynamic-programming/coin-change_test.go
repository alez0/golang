package dp

import (
	"reflect"
	"testing"
)

func TestCoinChange(t *testing.T) {
	tests := []struct {
		name   string
		coins  []int
		amount int
		want   int
	}{
		{"classic", []int{1, 2, 5}, 11, 3},
		{"impossible", []int{2}, 3, -1},
		{"zero amount", []int{1}, 0, 0},
		{"two coin types", []int{2, 5}, 11, 4},
		{"impossible multiple coins", []int{3}, 7, -1},
		{"greedy counterexample", []int{1, 3, 4}, 6, 2},
		{"large values", []int{186, 419, 83, 408}, 6249, 20},
		{"single coin exact", []int{7}, 7, 1},
		{"duplicate coins", []int{2, 2, 5}, 5, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]int{}, tt.coins...)
			got := CoinChange(tt.coins, tt.amount)
			if got != tt.want {
				t.Errorf("CoinChange(%v, %d) = %d, want %d", tt.coins, tt.amount, got, tt.want)
			}
			if !reflect.DeepEqual(tt.coins, original) {
				t.Errorf("CoinChange mutated its input: %v -> %v", original, tt.coins)
			}
		})
	}
}
