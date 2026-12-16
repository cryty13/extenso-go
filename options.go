package extenso

import "errors"

// Option ajusta o texto gerado. As opções podem ser passadas separadas ou
// combinadas com |:
//
//	Number(14, Feminine, Catorze)
//	Number(14, Feminine|Catorze)
type Option uint8

const (
	// Feminine flexiona o número no feminino: "uma", "duas", "duzentas".
	// Milhão, bilhão e os seguintes são substantivos masculinos e não mudam:
	// "dois milhões e duas".
	Feminine Option = 1 << iota

	// Catorze escreve 14 como "catorze" em vez de "quatorze". As duas formas
	// são corretas no Brasil.
	Catorze

	// Portugal usa a grafia e a escala de Portugal: "dezasseis", "dezassete",
	// "dezanove", "catorze" e a escala longa, em que 1.000.000.000 é
	// "mil milhões" e "um bilião" é 1.000.000.000.000.
	Portugal
)

func fold(opts []Option) Option {
	var o Option
	for _, x := range opts {
		o |= x
	}
	return o
}

// Erros devolvidos pelas funções que recebem texto. Use [errors.Is] para
// comparar.
var (
	// ErrSyntax indica um texto que não é um número válido.
	ErrSyntax = errors.New("extenso: texto inválido")

	// ErrRange indica um valor fora do intervalo que a função suporta.
	ErrRange = errors.New("extenso: valor fora do intervalo suportado")

	// ErrAmbiguous indica um texto como "1.234", que pode ser mil duzentos e
	// trinta e quatro (ponto de milhar) ou um vírgula duzentos e trinta e
	// quatro (ponto decimal). Escreva "1.234,00", "1234" ou "1,234".
	ErrAmbiguous = errors.New("extenso: separador ambíguo")
)
