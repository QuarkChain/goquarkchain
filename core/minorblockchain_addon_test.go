package core

import (
	"math/big"
	"testing"
)

func TestPowerBigInt(t *testing.T) {
	tests := []struct {
		base int64
		p    uint64
		want string
	}{
		{22, 0, "1"},
		{22, 1, "22"},
		{22, 2, "484"},
		{22, 3, "10648"},
		{25, 3, "15625"},
		{22, 7, "2494357888"},
		{25, 7, "6103515625"},
		{2, 10, "1024"},
	}
	for _, tt := range tests {
		data := big.NewInt(tt.base)
		got := powerBigInt(data, tt.p)
		if got.String() != tt.want {
			t.Errorf("powerBigInt(%d, %d) = %s, want %s", tt.base, tt.p, got, tt.want)
		}
		if data.Int64() != tt.base {
			t.Errorf("powerBigInt(%d, %d) changed its input to %s", tt.base, tt.p, data)
		}
	}
}
