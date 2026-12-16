package extenso

import "testing"

// FuzzRoundTrip confere que Parse desfaz Number para qualquer int64, em todas
// as variações que Parse promete ler.
func FuzzRoundTrip(f *testing.F) {
	for _, n := range []int64{0, 1, -1, 14, 100, 101, 1000, 1001, 2_000_000, 1 << 62, -1 << 63} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n int64) {
		for _, o := range []Option{0, Feminine, Catorze, Feminine | Catorze} {
			text := Number(n, o)
			got, err := Parse(text)
			if err != nil || got != n {
				t.Fatalf("Parse(%q) = %d, %v; quero %d", text, got, err, n)
			}
		}
	})
}

// FuzzText confere que nenhuma função que recebe texto entra em pânico, e
// que o que Parse aceita é mesmo um número: escrever de volta e ler de novo
// dá o mesmo valor.
func FuzzText(f *testing.F) {
	for _, s := range []string{
		"", "0", "1.234,56", "R$ 1.234,56", "-0,05", "1.234", "12,5%",
		"mil e um", "hum mil", "menos dois milhões", "1e9", "١٢٣", "１２３",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_, _ = NumberString(s)
		_, _ = Decimal(s, Portugal)
		_, _ = Percent(s)
		_, _ = MoneyString(s)
		_, _ = MoneyStringIn(s, USD, Feminine|Catorze)
		if n, err := Parse(s); err == nil {
			if back, err := Parse(Number(n)); err != nil || back != n {
				t.Fatalf("Parse(%q) = %d, mas Parse(Number(%d)) = %d, %v", s, n, n, back, err)
			}
		}
	})
}
