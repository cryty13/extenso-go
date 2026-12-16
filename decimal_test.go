package extenso

import (
	"errors"
	"testing"
)

func TestDecimal(t *testing.T) {
	tests := []struct {
		in   string
		opts []Option
		want string
	}{
		{"0", nil, "zero"},
		{"12", nil, "doze"},
		{"12,5", nil, "doze vírgula cinco"},
		{"3,14", nil, "três vírgula quatorze"},
		{"3,14", []Option{Catorze}, "três vírgula catorze"},
		{"0,5", nil, "zero vírgula cinco"},
		{"0,05", nil, "zero vírgula zero cinco"},
		{"0,005", nil, "zero vírgula zero zero cinco"},
		{"1,50", nil, "um vírgula cinquenta"},
		{"2,0", nil, "dois vírgula zero"},
		{"2,00", nil, "dois vírgula zero zero"},
		{"1,234", nil, "um vírgula duzentos e trinta e quatro"},
		{"-1,5", nil, "menos um vírgula cinco"},
		{"-0,5", nil, "menos zero vírgula cinco"},
		{"-0,0", nil, "zero vírgula zero"},
		{"-0", nil, "zero"},

		// formatos
		{"1.234,56", nil, "mil duzentos e trinta e quatro vírgula cinquenta e seis"},
		{"1234.56", nil, "mil duzentos e trinta e quatro vírgula cinquenta e seis"},
		{"1,234.56", nil, "mil duzentos e trinta e quatro vírgula cinquenta e seis"},
		{"1.234.567", nil, "um milhão duzentos e trinta e quatro mil quinhentos e sessenta e sete"},
		{"1,234,567", nil, "um milhão duzentos e trinta e quatro mil quinhentos e sessenta e sete"},
		{"1.234.567,8", nil, "um milhão duzentos e trinta e quatro mil quinhentos e sessenta e sete vírgula oito"},
		{"0.125", nil, "zero vírgula cento e vinte e cinco"},
		{"12.5", nil, "doze vírgula cinco"},
		{"1234.567", nil, "mil duzentos e trinta e quatro vírgula quinhentos e sessenta e sete"},
		{"  7,5  ", nil, "sete vírgula cinco"},
		{"+7,5", nil, "sete vírgula cinco"},

		// o feminino vale para a parte inteira
		{"2,5", []Option{Feminine}, "duas vírgula cinco"},
		{"2,2", []Option{Feminine}, "duas vírgula dois"},
	}
	for _, tt := range tests {
		got, err := Decimal(tt.in, tt.opts...)
		if err != nil || got != tt.want {
			t.Errorf("Decimal(%q, %v)\n got: %q, %v\nwant: %q", tt.in, tt.opts, got, err, tt.want)
		}
	}
}

func TestDecimalErrors(t *testing.T) {
	tests := []struct {
		in   string
		want error
	}{
		{"", ErrSyntax},
		{"abc", ErrSyntax},
		{"-", ErrSyntax},
		{",5", ErrSyntax},
		{"5,", ErrSyntax},
		{"1,2,3", ErrSyntax},
		{"1.2.3", ErrSyntax},
		{"1.23,4,5", ErrSyntax},
		{"1,23.4.5", ErrSyntax},
		{"12.34,5", ErrSyntax},
		{"1.2345,6", ErrSyntax},
		{"1,5x", ErrSyntax},
		{"1x,5", ErrSyntax},
		{"1 234,5", ErrSyntax},

		// ponto de milhar ou decimal?
		{"1.234", ErrAmbiguous},
		{"12.345", ErrAmbiguous},
		{"-123.456", ErrAmbiguous},

		{"1000000000000000000000000000000000000", ErrRange},
		{"0,1000000000000000000000000000000000000", ErrRange},
	}
	for _, tt := range tests {
		if got, err := Decimal(tt.in); !errors.Is(err, tt.want) {
			t.Errorf("Decimal(%q) = %q, %v; quero erro %v", tt.in, got, err, tt.want)
		}
	}
}

func TestPercent(t *testing.T) {
	tests := []struct{ in, want string }{
		{"2", "dois por cento"},
		{"2%", "dois por cento"},
		{" 12,5 % ", "doze vírgula cinco por cento"},
		{"0,5%", "zero vírgula cinco por cento"},
		{"100%", "cem por cento"},
		{"-1,5%", "menos um vírgula cinco por cento"},
	}
	for _, tt := range tests {
		got, err := Percent(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("Percent(%q)\n got: %q, %v\nwant: %q", tt.in, got, err, tt.want)
		}
	}
	if _, err := Percent("%"); !errors.Is(err, ErrSyntax) {
		t.Errorf(`Percent("%%"): erro %v, quero ErrSyntax`, err)
	}
}
