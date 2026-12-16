package extenso

import (
	"errors"
	"math"
	"math/big"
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

func TestNumberSpelling(t *testing.T) {
	tests := []struct {
		n    int64
		opts []Option
		want string
	}{
		{14, nil, "quatorze"},
		{14, []Option{Catorze}, "catorze"},
		{114, []Option{Catorze}, "cento e catorze"},
		{14_014, []Option{Catorze}, "catorze mil e catorze"},
		{16, []Option{Catorze}, "dezesseis"},

		// opções separadas ou combinadas com |
		{2014, []Option{Feminine, Catorze}, "duas mil e catorze"},
		{2014, []Option{Feminine | Catorze}, "duas mil e catorze"},

		// Portugal: grafia
		{14, []Option{Portugal}, "catorze"},
		{16, []Option{Portugal}, "dezasseis"},
		{17, []Option{Portugal}, "dezassete"},
		{19, []Option{Portugal}, "dezanove"},
		{18, []Option{Portugal}, "dezoito"},
		{1234, []Option{Portugal}, "mil duzentos e trinta e quatro"},

		// Portugal: escala longa
		{1_000_000, []Option{Portugal}, "um milhão"},
		{2_000_000, []Option{Portugal}, "dois milhões"},
		{1_000_000_000, []Option{Portugal}, "mil milhões"},
		{1_000_000_005, []Option{Portugal}, "mil milhões e cinco"},
		{1_200_000_000, []Option{Portugal}, "mil e duzentos milhões"},
		{5_000_000_000, []Option{Portugal}, "cinco mil milhões"},
		{5_250_000_000, []Option{Portugal}, "cinco mil duzentos e cinquenta milhões"},
		{1_000_000_000_000, []Option{Portugal}, "um bilião"},
		{2_000_000_000_000, []Option{Portugal}, "dois biliões"},
		{1_000_000_000_000_000, []Option{Portugal}, "mil biliões"},
		{1_000_000_000_000_000_000, []Option{Portugal}, "um trilião"},
		{2_000_002_000_002, []Option{Portugal | Feminine}, "dois biliões dois milhões e duas"},
		{2_000_002_002_000, []Option{Portugal | Feminine}, "dois biliões dois milhões e duas mil"},
	}
	for _, tt := range tests {
		if got := Number(tt.n, tt.opts...); got != tt.want {
			t.Errorf("Number(%d, %v)\n got: %q\nwant: %q", tt.n, tt.opts, got, tt.want)
		}
	}
}

func TestNumberString(t *testing.T) {
	tests := []struct {
		in   string
		opts []Option
		want string
	}{
		{"0", nil, "zero"},
		{"-0", nil, "zero"},
		{"007", nil, "sete"},
		{"1234", nil, "mil duzentos e trinta e quatro"},
		{"1.234", nil, "mil duzentos e trinta e quatro"},
		{"1.234.567", nil, "um milhão duzentos e trinta e quatro mil quinhentos e sessenta e sete"},
		{" -5 ", nil, "menos cinco"},
		{"−5", nil, "menos cinco"},
		{"+5", nil, "cinco"},
		{"2", []Option{Feminine}, "duas"},

		// além de int64
		{"9223372036854775808", nil, "nove quintilhões duzentos e vinte e três quatrilhões trezentos e setenta e dois trilhões trinta e seis bilhões oitocentos e cinquenta e quatro milhões setecentos e setenta e cinco mil oitocentos e oito"},
		{"1000000000000000000000", nil, "um sextilhão"},
		{"2000000000000000000000000", nil, "dois septilhões"},
		{"1000000000000000000000000000", nil, "um octilhão"},
		{"1000000000000000000000000000000", nil, "um nonilhão"},
		{"1000000000000000000000000000000001", nil, "um decilhão e um"},
		{"999999999999999999999999999999999999", nil, "novecentos e noventa e nove decilhões novecentos e noventa e nove nonilhões novecentos e noventa e nove octilhões novecentos e noventa e nove septilhões novecentos e noventa e nove sextilhões novecentos e noventa e nove quintilhões novecentos e noventa e nove quatrilhões novecentos e noventa e nove trilhões novecentos e noventa e nove bilhões novecentos e noventa e nove milhões novecentos e noventa e nove mil novecentos e noventa e nove"},

		// escala longa
		{"1000000000000000000000000", []Option{Portugal}, "um quatrilião"},
		{"1000000000000000000000000000000", []Option{Portugal}, "um quintilião"},
		{"1000000000000000000000000000000000", []Option{Portugal}, "mil quintiliões"},
	}
	for _, tt := range tests {
		got, err := NumberString(tt.in, tt.opts...)
		if err != nil || got != tt.want {
			t.Errorf("NumberString(%q)\n got: %q, %v\nwant: %q", tt.in, got, err, tt.want)
		}
	}
}

func TestNumberStringErrors(t *testing.T) {
	tests := []struct {
		in   string
		want error
	}{
		{"", ErrSyntax},
		{"abc", ErrSyntax},
		{"12a", ErrSyntax},
		{"1,5", ErrSyntax},
		{"12.34", ErrSyntax},
		{"1.2345", ErrSyntax},
		{"0.123", ErrSyntax},
		{"1..234", ErrSyntax},
		{"--5", ErrSyntax},
		{"1000000000000000000000000000000000000", ErrRange}, // 37 dígitos
	}
	for _, tt := range tests {
		if got, err := NumberString(tt.in); !errors.Is(err, tt.want) {
			t.Errorf("NumberString(%q) = %q, %v; quero erro %v", tt.in, got, err, tt.want)
		}
	}
}

func TestBigInt(t *testing.T) {
	n, _ := new(big.Int).SetString("-1000000000000000000000", 10)
	if got, err := BigInt(n); err != nil || got != "menos um sextilhão" {
		t.Errorf("BigInt(%v) = %q, %v", n, got, err)
	}
	if got, err := BigInt(big.NewInt(2), Feminine); err != nil || got != "duas" {
		t.Errorf("BigInt(2, Feminine) = %q, %v", got, err)
	}
	if _, err := BigInt(nil); !errors.Is(err, ErrSyntax) {
		t.Errorf("BigInt(nil): erro %v, quero ErrSyntax", err)
	}
	huge := new(big.Int).Exp(big.NewInt(10), big.NewInt(36), nil)
	if _, err := BigInt(huge); !errors.Is(err, ErrRange) {
		t.Errorf("BigInt(10^36): erro %v, quero ErrRange", err)
	}
}
