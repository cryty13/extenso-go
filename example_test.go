package extenso_test

import (
	"fmt"
	"time"

	"github.com/cryty13/extenso-go"
)

func ExampleNumber() {
	fmt.Println(extenso.Number(1234))
	fmt.Println(extenso.Number(100))
	fmt.Println(extenso.Number(101))
	fmt.Println(extenso.Number(1_000_000))
	// Output:
	// mil duzentos e trinta e quatro
	// cem
	// cento e um
	// um milhão
}

func ExampleNumber_feminine() {
	fmt.Println(extenso.Number(2, extenso.Feminine), "notas")
	fmt.Println(extenso.Number(21_000, extenso.Feminine), "pessoas")
	// Output:
	// duas notas
	// vinte e uma mil pessoas
}

func ExampleNumber_portugal() {
	fmt.Println(extenso.Number(16, extenso.Portugal))
	fmt.Println(extenso.Number(1_000_000_000, extenso.Portugal))
	// Output:
	// dezasseis
	// mil milhões
}

func ExampleNumberString() {
	s, err := extenso.NumberString("1000000000000000000000")
	fmt.Println(s, err)
	// Output:
	// um sextilhão <nil>
}

func ExampleOrdinal() {
	clausula, _ := extenso.Ordinal(12, extenso.Feminine)
	fmt.Println("cláusula", clausula)

	andar, _ := extenso.Ordinal(23)
	fmt.Println(andar, "andar")
	// Output:
	// cláusula décima segunda
	// vigésimo terceiro andar
}

func ExampleMoney() {
	// O valor é informado em centavos: R$ 1.234,56 é 123456.
	fmt.Println(extenso.Money(123456))
	fmt.Println(extenso.Money(100_000_000))
	fmt.Println(extenso.Money(150))
	// Output:
	// mil duzentos e trinta e quatro reais e cinquenta e seis centavos
	// um milhão de reais
	// um real e cinquenta centavos
}

func ExampleMoneyIn() {
	fmt.Println(extenso.MoneyIn(250, extenso.USD))
	fmt.Println(extenso.MoneyIn(123456, extenso.ARS))
	fmt.Println(extenso.MoneyIn(100_000_000, extenso.EUR))
	// Output:
	// dois dólares e cinquenta centavos
	// mil duzentos e trinta e quatro pesos e cinquenta e seis centavos
	// um milhão de euros
}

func ExampleMoneyString() {
	s, err := extenso.MoneyString("R$ 1.234,56")
	fmt.Println(s, err)

	// "1.234" pode ser mil duzentos e trinta e quatro ou um vírgula duzentos
	// e trinta e quatro. A função não adivinha.
	_, err = extenso.MoneyString("1.234")
	fmt.Println(err)
	// Output:
	// mil duzentos e trinta e quatro reais e cinquenta e seis centavos <nil>
	// extenso: separador ambíguo: "1.234"
}

func ExampleCurrency() {
	libra := extenso.Currency{Singular: "libra", Plural: "libras", Feminine: true, Symbol: "£"}
	fmt.Println(extenso.MoneyIn(200, libra))
	fmt.Println(extenso.ContractIn(200, libra))
	// Output:
	// duas libras
	// £ 2,00 (duas libras)
}

func ExampleContract() {
	fmt.Println(extenso.Contract(123456))
	// Output:
	// R$ 1.234,56 (mil duzentos e trinta e quatro reais e cinquenta e seis centavos)
}

func ExampleDecimal() {
	s, _ := extenso.Decimal("3,14")
	fmt.Println(s)
	s, _ = extenso.Decimal("0,05")
	fmt.Println(s)
	// Output:
	// três vírgula quatorze
	// zero vírgula zero cinco
}

func ExamplePercent() {
	s, _ := extenso.Percent("12,5%")
	fmt.Println(s)
	// Output:
	// doze vírgula cinco por cento
}

func ExampleDate() {
	d := time.Date(2026, time.December, 15, 0, 0, 0, 0, time.UTC)
	fmt.Println(extenso.Date(d))
	// Output:
	// quinze de dezembro de dois mil e vinte e seis
}

func ExampleParse() {
	n, err := extenso.Parse("mil duzentos e trinta e quatro")
	fmt.Println(n, err)
	// Output:
	// 1234 <nil>
}
