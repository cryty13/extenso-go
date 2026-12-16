package extenso

import (
	"testing"
	"time"
)

func TestDate(t *testing.T) {
	date := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 23, 59, 0, 0, time.UTC)
	}
	tests := []struct {
		t    time.Time
		opts []Option
		want string
	}{
		{date(2026, time.December, 15), nil, "quinze de dezembro de dois mil e vinte e seis"},
		{date(2026, time.January, 1), nil, "primeiro de janeiro de dois mil e vinte e seis"},
		{date(2000, time.March, 31), nil, "trinta e um de março de dois mil"},
		{date(1999, time.February, 2), nil, "dois de fevereiro de mil novecentos e noventa e nove"},
		{date(2014, time.April, 14), nil, "quatorze de abril de dois mil e quatorze"},
		{date(2014, time.April, 14), []Option{Catorze}, "catorze de abril de dois mil e catorze"},
		// o feminino não se aplica a datas
		{date(2022, time.May, 2), []Option{Feminine}, "dois de maio de dois mil e vinte e dois"},
		{date(2026, time.June, 1), []Option{Portugal}, "um de junho de dois mil e vinte e seis"},
		{date(2019, time.July, 16), []Option{Portugal}, "dezasseis de julho de dois mil e dezanove"},
		{date(2026, time.August, 21), nil, "vinte e um de agosto de dois mil e vinte e seis"},
		{date(2026, time.September, 30), nil, "trinta de setembro de dois mil e vinte e seis"},
		{date(2026, time.October, 10), nil, "dez de outubro de dois mil e vinte e seis"},
		{date(2026, time.November, 11), nil, "onze de novembro de dois mil e vinte e seis"},
	}
	for _, tt := range tests {
		if got := Date(tt.t, tt.opts...); got != tt.want {
			t.Errorf("Date(%s, %v)\n got: %q\nwant: %q", tt.t.Format("2006-01-02"), tt.opts, got, tt.want)
		}
	}
}

func TestDateUsesLocation(t *testing.T) {
	// 01:00 UTC do dia 16 ainda é dia 15 em São Paulo.
	sp := time.FixedZone("-03", -3*60*60)
	at := time.Date(2026, time.December, 16, 1, 0, 0, 0, time.UTC).In(sp)
	want := "quinze de dezembro de dois mil e vinte e seis"
	if got := Date(at); got != want {
		t.Errorf("Date(%s) = %q; quero %q", at, got, want)
	}
}
