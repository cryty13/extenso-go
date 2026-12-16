package extenso_test

import (
	"fmt"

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
