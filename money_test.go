package extenso

import "testing"

func TestMoney(t *testing.T) {
	tests := []struct {
		centavos int64
		want     string
	}{
		{0, "zero reais"},
		{1, "um centavo"},
		{2, "dois centavos"},
		{50, "cinquenta centavos"},
		{99, "noventa e nove centavos"},
		{100, "um real"},
		{101, "um real e um centavo"},
		{150, "um real e cinquenta centavos"},
		{200, "dois reais"},
		{10_000, "cem reais"},
		{10_100, "cento e um reais"},
		{100_000, "mil reais"},
		{123_456, "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"},
		{120_000, "mil e duzentos reais"},

		// "de" só depois de milhão, bilhão... redondos
		{100_000_000, "um milhão de reais"},
		{200_000_000, "dois milhões de reais"},
		{100_000_001, "um milhão de reais e um centavo"},
		{150_000_000, "um milhão e quinhentos mil reais"},
		{100_000_100, "um milhão e um reais"},
		{100_000_000_000, "um bilhão de reais"},
		{100_100_000_000, "um bilhão e um milhão de reais"},

		{-150, "menos um real e cinquenta centavos"},
		{-5, "menos cinco centavos"},
	}
	for _, tt := range tests {
		if got := Money(tt.centavos); got != tt.want {
			t.Errorf("Money(%d)\n got: %q\nwant: %q", tt.centavos, got, tt.want)
		}
	}
}
