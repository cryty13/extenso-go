package extenso

import (
	"math"
	"testing"
)

func TestNumber(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "zero"},
		{1, "um"},
		{2, "dois"},
		{10, "dez"},
		{14, "quatorze"},
		{16, "dezesseis"},
		{19, "dezenove"},
		{20, "vinte"},
		{21, "vinte e um"},
		{50, "cinquenta"},
		{99, "noventa e nove"},

		// cem x cento
		{100, "cem"},
		{101, "cento e um"},
		{110, "cento e dez"},
		{123, "cento e vinte e três"},
		{200, "duzentos"},
		{999, "novecentos e noventa e nove"},

		// "mil", nunca "um mil"
		{1000, "mil"},
		{1001, "mil e um"},
		{1021, "mil e vinte e um"},
		{1100, "mil e cem"},
		{1101, "mil cento e um"},
		{1200, "mil e duzentos"},
		{1234, "mil duzentos e trinta e quatro"},
		{2000, "dois mil"},
		{2500, "dois mil e quinhentos"},
		{10_000, "dez mil"},
		{21_000, "vinte e um mil"},
		{100_000, "cem mil"},
		{101_000, "cento e um mil"},
		{999_999, "novecentos e noventa e nove mil novecentos e noventa e nove"},

		// milhão x milhões
		{1_000_000, "um milhão"},
		{1_000_001, "um milhão e um"},
		{1_001_000, "um milhão e mil"},
		{1_100_000, "um milhão e cem mil"},
		{1_500_000, "um milhão e quinhentos mil"},
		{1_250_000, "um milhão duzentos e cinquenta mil"},
		{2_000_000, "dois milhões"},
		{1_234_567, "um milhão duzentos e trinta e quatro mil quinhentos e sessenta e sete"},
		{1_000_000_000, "um bilhão"},
		{2_000_000_100, "dois bilhões e cem"},
		{1_000_000_000_000, "um trilhão"},
		{3_000_000_000_000, "três trilhões"},
		{1_000_000_000_000_000, "um quatrilhão"},

		// negativos e limites de int64
		{-1, "menos um"},
		{-1234, "menos mil duzentos e trinta e quatro"},
		{math.MaxInt64, "nove quintilhões duzentos e vinte e três quatrilhões trezentos e setenta e dois trilhões trinta e seis bilhões oitocentos e cinquenta e quatro milhões setecentos e setenta e cinco mil oitocentos e sete"},
		{math.MinInt64, "menos nove quintilhões duzentos e vinte e três quatrilhões trezentos e setenta e dois trilhões trinta e seis bilhões oitocentos e cinquenta e quatro milhões setecentos e setenta e cinco mil oitocentos e oito"},
	}
	for _, tt := range tests {
		if got := Number(tt.n); got != tt.want {
			t.Errorf("Number(%d)\n got: %q\nwant: %q", tt.n, got, tt.want)
		}
	}
}

func TestNumberFeminine(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "zero"},
		{1, "uma"},
		{2, "duas"},
		{3, "três"},
		{12, "doze"},
		{21, "vinte e uma"},
		{22, "vinte e duas"},
		{100, "cem"},
		{101, "cento e uma"},
		{200, "duzentas"},
		{352, "trezentas e cinquenta e duas"},
		{1000, "mil"},
		{1001, "mil e uma"},
		{2000, "duas mil"},
		{21_000, "vinte e uma mil"},
		{200_000, "duzentas mil"},
		// milhão é masculino: só unidades e milhares flexionam
		{1_000_000, "um milhão"},
		{2_000_002, "dois milhões e duas"},
		{200_002_200, "duzentos milhões duas mil e duzentas"},
		{-2, "menos duas"},
	}
	for _, tt := range tests {
		if got := Number(tt.n, Feminine); got != tt.want {
			t.Errorf("Number(%d, Feminine)\n got: %q\nwant: %q", tt.n, got, tt.want)
		}
	}
}
