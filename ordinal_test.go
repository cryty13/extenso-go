package extenso

import (
	"errors"
	"testing"
)

func TestOrdinal(t *testing.T) {
	tests := []struct {
		n    int64
		opts []Option
		want string
	}{
		{1, nil, "primeiro"},
		{2, nil, "segundo"},
		{3, nil, "terceiro"},
		{7, nil, "sétimo"},
		{10, nil, "décimo"},
		{11, nil, "décimo primeiro"},
		{12, nil, "décimo segundo"},
		{20, nil, "vigésimo"},
		{23, nil, "vigésimo terceiro"},
		{30, nil, "trigésimo"},
		{40, nil, "quadragésimo"},
		{50, nil, "quinquagésimo"},
		{60, nil, "sexagésimo"},
		{70, nil, "septuagésimo"},
		{80, nil, "octogésimo"},
		{99, nil, "nonagésimo nono"},
		{100, nil, "centésimo"},
		{101, nil, "centésimo primeiro"},
		{200, nil, "ducentésimo"},
		{345, nil, "trecentésimo quadragésimo quinto"},
		{400, nil, "quadringentésimo"},
		{500, nil, "quingentésimo"},
		{600, nil, "sexcentésimo"},
		{700, nil, "septingentésimo"},
		{800, nil, "octingentésimo"},
		{900, nil, "nongentésimo"},
		{1000, nil, "milésimo"},
		{1001, nil, "milésimo primeiro"},
		{1999, nil, "milésimo nongentésimo nonagésimo nono"},
		{2000, nil, "segundo milésimo"},
		{2345, nil, "segundo milésimo trecentésimo quadragésimo quinto"},
		{10_000, nil, "décimo milésimo"},
		{100_000, nil, "centésimo milésimo"},
		{999_999, nil, "nongentésimo nonagésimo nono milésimo nongentésimo nonagésimo nono"},

		{1, []Option{Feminine}, "primeira"},
		{3, []Option{Feminine}, "terceira"},
		{12, []Option{Feminine}, "décima segunda"},
		{100, []Option{Feminine}, "centésima"},
		{2345, []Option{Feminine}, "segunda milésima trecentésima quadragésima quinta"},
	}
	for _, tt := range tests {
		got, err := Ordinal(tt.n, tt.opts...)
		if err != nil || got != tt.want {
			t.Errorf("Ordinal(%d, %v)\n got: %q, %v\nwant: %q", tt.n, tt.opts, got, err, tt.want)
		}
	}
}

func TestOrdinalRange(t *testing.T) {
	for _, n := range []int64{0, -1, 1_000_000} {
		if got, err := Ordinal(n); !errors.Is(err, ErrRange) {
			t.Errorf("Ordinal(%d) = %q, %v; quero ErrRange", n, got, err)
		}
	}
}
