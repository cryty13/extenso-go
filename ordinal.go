package extenso

import (
	"fmt"
	"strings"
)

var ordUnits = [...]string{
	"", "primeiro", "segundo", "terceiro", "quarto", "quinto", "sexto",
	"sétimo", "oitavo", "nono",
}

var ordTens = [...]string{
	"", "décimo", "vigésimo", "trigésimo", "quadragésimo", "quinquagésimo",
	"sexagésimo", "septuagésimo", "octogésimo", "nonagésimo",
}

var ordHundreds = [...]string{
	"", "centésimo", "ducentésimo", "trecentésimo", "quadringentésimo",
	"quingentésimo", "sexcentésimo", "septingentésimo", "octingentésimo",
	"nongentésimo",
}

// maxOrdinal é o maior ordinal suportado.
const maxOrdinal = 999_999

// Ordinal escreve o ordinal de n, de 1 a 999.999.
//
//	Ordinal(1)            // "primeiro"
//	Ordinal(12)           // "décimo segundo"
//	Ordinal(3, Feminine)  // "terceira"
//	Ordinal(1000)         // "milésimo"
//
// A partir de 2.000 vale a forma culta, com o multiplicador também no
// ordinal: Ordinal(2000) é "segundo milésimo".
//
// Devolve [ErrRange] se n estiver fora do intervalo.
func Ordinal(n int64, opts ...Option) (string, error) {
	if n < 1 || n > maxOrdinal {
		return "", fmt.Errorf("%w: ordinal de %d (aceita de 1 a %d)", ErrRange, n, maxOrdinal)
	}
	var words []string
	switch th := int(n / 1000); {
	case th == 1:
		words = append(words, "milésimo")
	case th > 1:
		words = append(ordinalGroup(th), "milésimo")
	}
	words = append(words, ordinalGroup(int(n%1000))...)

	if fold(opts)&Feminine != 0 {
		for i, w := range words {
			words[i] = strings.TrimSuffix(w, "o") + "a"
		}
	}
	return strings.Join(words, " "), nil
}

// ordinalGroup escreve o ordinal de um número de 0 a 999, palavra por palavra.
func ordinalGroup(n int) []string {
	var words []string
	if h := n / 100; h > 0 {
		words = append(words, ordHundreds[h])
	}
	if t := n / 10 % 10; t > 0 {
		words = append(words, ordTens[t])
	}
	if u := n % 10; u > 0 {
		words = append(words, ordUnits[u])
	}
	return words
}
