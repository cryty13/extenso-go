package extenso

import (
	"errors"
	"math"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		want int64
	}{
		{"zero", 0},
		{"um", 1},
		{"dezenove", 19},
		{"vinte e um", 21},
		{"cem", 100},
		{"cento e um", 101},
		{"novecentos e noventa e nove", 999},
		{"mil", 1000},
		{"mil e um", 1001},
		{"mil e duzentos", 1200},
		{"mil duzentos e trinta e quatro", 1234},
		{"dois mil", 2000},
		{"vinte e um mil", 21_000},
		{"cem mil", 100_000},
		{"um milhão", 1_000_000},
		{"um milhão e mil", 1_001_000},
		{"dois milhões", 2_000_000},
		{"um milhão duzentos e trinta e quatro mil quinhentos e sessenta e sete", 1_234_567},
		{"um bilhão", 1_000_000_000},
		{"três trilhões", 3_000_000_000_000},
		{"um quatrilhão", 1_000_000_000_000_000},
		{"nove quintilhões", 9_000_000_000_000_000_000},
		{"menos cinco", -5},
		{"menos zero", 0},

		// variações aceitas
		{"  MIL   Duzentos  ", 1200},
		{"mil, duzentos e trinta e quatro", 1234},
		{"um milhão, duzentos mil", 1_200_000},
		{"tres", 3},
		{"dois milhoes", 2_000_000},
		{"um bilhao", 1_000_000_000},
		{"uma", 1},
		{"duas mil e duzentas", 2200},
		{"vinte e uma mil", 21_000},
		{"catorze", 14},
		{"quatorze", 14},
		{"dezasseis", 16},
		{"dezassete", 17},
		{"dezanove", 19},
		{"mil duzentos trinta quatro", 1234}, // sem os "e"

		// "um mil", como nos cheques
		{"um mil", 1000},
		{"hum mil", 1000},
		{"hum mil e duzentos", 1200},
		{"um milhão um mil", 1_001_000},
		{"um milhão e um mil", 1_001_000},
	}
	for _, tt := range tests {
		got, err := Parse(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("Parse(%q) = %d, %v; quero %d", tt.in, got, err, tt.want)
		}
	}
}

func TestParseLimits(t *testing.T) {
	for _, n := range []int64{math.MaxInt64, math.MinInt64, math.MinInt64 + 1} {
		if got, err := Parse(Number(n)); err != nil || got != n {
			t.Errorf("Parse(Number(%d)) = %d, %v", n, got, err)
		}
	}
}

func TestParseErrors(t *testing.T) {
	const maxPlusOne = "nove quintilhões duzentos e vinte e três quatrilhões trezentos e setenta e dois trilhões trinta e seis bilhões oitocentos e cinquenta e quatro milhões setecentos e setenta e cinco mil oitocentos e oito"
	tests := []struct {
		in   string
		want error
	}{
		{"", ErrSyntax},
		{"   ", ErrSyntax},
		{"e", ErrSyntax},
		{"menos", ErrSyntax},
		{"banana", ErrSyntax},
		{"1234", ErrSyntax},
		{"dois dois", ErrSyntax},
		{"zero um", ErrSyntax},
		{"um zero", ErrSyntax},
		{"cem e um", ErrSyntax},
		{"cento", ErrSyntax},
		{"vinte dez", ErrSyntax},
		{"um vinte", ErrSyntax},
		{"mil mil", ErrSyntax},
		{"milhão", ErrSyntax},
		{"dois milhão", ErrSyntax},
		{"um milhões", ErrSyntax},
		{"mil milhões", ErrSyntax}, // escala longa não é lida
		{"dois mil um milhão", ErrSyntax},
		{"um mil mil", ErrSyntax},
		{"vinte e um um mil", ErrSyntax},
		{"menos menos um", ErrSyntax},
		{"dois reais", ErrSyntax},

		{maxPlusOne, ErrRange},
		{"dez quintilhões", ErrRange},
		{"novecentos quintilhões", ErrRange},
		{"novecentos novecentos mil", ErrRange},
		{"nove quintilhões nove quintilhões nove quintilhões", ErrRange},
	}
	for _, tt := range tests {
		if got, err := Parse(tt.in); !errors.Is(err, tt.want) {
			t.Errorf("Parse(%q) = %d, %v; quero erro %v", tt.in, got, err, tt.want)
		}
	}
}
