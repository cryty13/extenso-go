package extenso

import (
	"errors"
	"testing"
)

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

func TestMoneyIn(t *testing.T) {
	libra := Currency{Singular: "libra", Feminine: true}
	iene := Currency{Singular: "iene", Plural: "ienes", CentSingular: "sen", CentPlural: "sen"}
	euroPT := Currency{Singular: "euro", CentSingular: "cêntimo"}

	tests := []struct {
		centavos int64
		currency Currency
		want     string
	}{
		{0, USD, "zero dólares"},
		{1, USD, "um centavo"},
		{100, USD, "um dólar"},
		{250, USD, "dois dólares e cinquenta centavos"},
		{100_000_000, USD, "um milhão de dólares"},
		{150_000_000, USD, "um milhão e quinhentos mil dólares"},
		{-250, USD, "menos dois dólares e cinquenta centavos"},

		{100, ARS, "um peso"},
		{123_456, ARS, "mil duzentos e trinta e quatro pesos e cinquenta e seis centavos"},
		{200_000_000, ARS, "dois milhões de pesos"},

		{100, EUR, "um euro"},
		{2_101, EUR, "vinte e um euros e um centavo"},

		{123_456, BRL, "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"},

		// moeda feminina: a unidade flexiona, os centavos não
		{100, libra, "uma libra"},
		{200, libra, "duas libras"},
		{2_102, libra, "vinte e uma libras e dois centavos"},
		{200_000, libra, "duas mil libras"},
		{200_000_000, libra, "dois milhões de libras"},

		// nomes próprios para a fração
		{250, iene, "dois ienes e cinquenta sen"},
		{102, euroPT, "um euro e dois cêntimos"},

		// Currency vazio vale BRL
		{250, Currency{}, "dois reais e cinquenta centavos"},
	}
	for _, tt := range tests {
		if got := MoneyIn(tt.centavos, tt.currency); got != tt.want {
			t.Errorf("MoneyIn(%d, %q)\n got: %q\nwant: %q", tt.centavos, tt.currency.Singular, got, tt.want)
		}
	}
}

func TestMoneyOptions(t *testing.T) {
	tests := []struct {
		centavos int64
		currency Currency
		opts     []Option
		want     string
	}{
		{1414, BRL, []Option{Catorze}, "catorze reais e catorze centavos"},
		// o gênero vem da moeda, não da opção
		{200, BRL, []Option{Feminine}, "dois reais"},
		{1616, EUR, []Option{Portugal}, "dezasseis euros e dezasseis centavos"},
		{100_000_000_000, EUR, []Option{Portugal}, "mil milhões de euros"},
	}
	for _, tt := range tests {
		if got := MoneyIn(tt.centavos, tt.currency, tt.opts...); got != tt.want {
			t.Errorf("MoneyIn(%d, %q, %v)\n got: %q\nwant: %q", tt.centavos, tt.currency.Singular, tt.opts, got, tt.want)
		}
	}
	if got, want := Money(1400, Catorze), "catorze reais"; got != want {
		t.Errorf("Money(1400, Catorze) = %q; quero %q", got, want)
	}
}

func TestMoneyString(t *testing.T) {
	const full = "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"
	tests := []struct{ in, want string }{
		{"1234,56", full},
		{"1.234,56", full},
		{"1234.56", full},
		{"1,234.56", full},
		{"R$ 1.234,56", full},
		{"R$1.234,56", full},
		{"  R$  1.234,56  ", full},
		{"-R$ 1.234,56", "menos " + full},
		{"R$ -1.234,56", "menos " + full},
		{"0", "zero reais"},
		{"0,00", "zero reais"},
		{"-0,00", "zero reais"},
		{"1", "um real"},
		{"1,00", "um real"},
		{"1,5", "um real e cinquenta centavos"},
		{"1,50", "um real e cinquenta centavos"},
		{"1,500", "um real e cinquenta centavos"},
		{"0,01", "um centavo"},
		{"0,1", "dez centavos"},
		{"-0,05", "menos cinco centavos"},
		{"1.000.000", "um milhão de reais"},
		{"1.000.000,00", "um milhão de reais"},
		// além de int64 em centavos
		{"1000000000000000000000", "um sextilhão de reais"},
	}
	for _, tt := range tests {
		got, err := MoneyString(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("MoneyString(%q)\n got: %q, %v\nwant: %q", tt.in, got, err, tt.want)
		}
	}

	if got, err := MoneyStringIn("US$ 2.50", USD); err != nil || got != "dois dólares e cinquenta centavos" {
		t.Errorf(`MoneyStringIn("US$ 2.50", USD) = %q, %v`, got, err)
	}
	if got, err := MoneyStringIn("€ 14,14", EUR, Catorze); err != nil || got != "catorze euros e catorze centavos" {
		t.Errorf(`MoneyStringIn("€ 14,14", EUR, Catorze) = %q, %v`, got, err)
	}
}

func TestMoneyStringErrors(t *testing.T) {
	tests := []struct {
		in   string
		want error
	}{
		{"", ErrSyntax},
		{"R$", ErrSyntax},
		{"abc", ErrSyntax},
		{"1,505", ErrSyntax}, // mais de duas casas
		{"0.125", ErrSyntax},
		{"1.234", ErrAmbiguous},
		{"1000000000000000000000000000000000000", ErrRange},
	}
	for _, tt := range tests {
		if got, err := MoneyString(tt.in); !errors.Is(err, tt.want) {
			t.Errorf("MoneyString(%q) = %q, %v; quero erro %v", tt.in, got, err, tt.want)
		}
	}
}

func TestContract(t *testing.T) {
	libra := Currency{Singular: "libra", Feminine: true}
	tests := []struct {
		centavos int64
		currency Currency
		want     string
	}{
		{0, BRL, "R$ 0,00 (zero reais)"},
		{5, BRL, "R$ 0,05 (cinco centavos)"},
		{100, BRL, "R$ 1,00 (um real)"},
		{99_999, BRL, "R$ 999,99 (novecentos e noventa e nove reais e noventa e nove centavos)"},
		{100_000, BRL, "R$ 1.000,00 (mil reais)"},
		{123_456, BRL, "R$ 1.234,56 (mil duzentos e trinta e quatro reais e cinquenta e seis centavos)"},
		{100_000_000, BRL, "R$ 1.000.000,00 (um milhão de reais)"},
		{-150, BRL, "-R$ 1,50 (menos um real e cinquenta centavos)"},
		{250, USD, "US$ 2,50 (dois dólares e cinquenta centavos)"},
		{250, EUR, "€ 2,50 (dois euros e cinquenta centavos)"},
		{250, ARS, "ARS 2,50 (dois pesos e cinquenta centavos)"},
		{200, libra, "2,00 (duas libras)"},
		{100, Currency{}, "R$ 1,00 (um real)"},
	}
	for _, tt := range tests {
		if got := ContractIn(tt.centavos, tt.currency); got != tt.want {
			t.Errorf("ContractIn(%d, %q)\n got: %q\nwant: %q", tt.centavos, tt.currency.Singular, got, tt.want)
		}
	}
	if got, want := Contract(1400, Catorze), "R$ 14,00 (catorze reais)"; got != want {
		t.Errorf("Contract(1400, Catorze) = %q; quero %q", got, want)
	}
}
