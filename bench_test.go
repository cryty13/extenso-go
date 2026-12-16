package extenso

import "testing"

var sink string

func BenchmarkNumber(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = Number(1_234_567)
	}
}

func BenchmarkMoney(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = Money(123_456_789)
	}
}

func BenchmarkMoneyString(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = MoneyString("R$ 1.234.567,89")
	}
}

func BenchmarkOrdinal(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = Ordinal(345)
	}
}

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	var n int64
	for i := 0; i < b.N; i++ {
		n, _ = Parse("um milhão duzentos e trinta e quatro mil quinhentos e sessenta e sete")
	}
	_ = n
}
