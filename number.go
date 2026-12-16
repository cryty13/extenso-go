package extenso

import "strings"

// Option ajusta o resultado de [Number].
type Option uint8

const (
	// Feminine flexiona o número no feminino: "uma", "duas", "duzentas".
	// Milhão, bilhão e os seguintes são substantivos masculinos e não mudam:
	// "dois milhões e duas".
	Feminine Option = iota + 1
)

var small = [...]string{
	"", "um", "dois", "três", "quatro", "cinco", "seis", "sete", "oito", "nove",
	"dez", "onze", "doze", "treze", "quatorze", "quinze", "dezesseis",
	"dezessete", "dezoito", "dezenove",
}

var tens = [...]string{
	"", "", "vinte", "trinta", "quarenta", "cinquenta", "sessenta", "setenta",
	"oitenta", "noventa",
}

var hundreds = [...]string{
	"", "cento", "duzentos", "trezentos", "quatrocentos", "quinhentos",
	"seiscentos", "setecentos", "oitocentos", "novecentos",
}

// scales cobre todo o intervalo de uint64 (até 18 quintilhões).
var scales = [...]struct{ singular, plural string }{
	{"", ""},
	{"mil", "mil"},
	{"milhão", "milhões"},
	{"bilhão", "bilhões"},
	{"trilhão", "trilhões"},
	{"quatrilhão", "quatrilhões"},
	{"quintilhão", "quintilhões"},
}

// Number escreve n por extenso.
//
//	Number(0)           // "zero"
//	Number(100)         // "cem"
//	Number(101)         // "cento e um"
//	Number(1200)        // "mil e duzentos"
//	Number(-5)          // "menos cinco"
//	Number(2, Feminine) // "duas"
//
// Aceita todo o intervalo de int64.
func Number(n int64, opts ...Option) string {
	feminine := false
	for _, o := range opts {
		if o == Feminine {
			feminine = true
		}
	}
	neg, mag := magnitude(n)
	s := cardinal(mag, feminine)
	if neg {
		return "menos " + s
	}
	return s
}

// magnitude devolve o valor absoluto de n como uint64, sem estourar em
// math.MinInt64.
func magnitude(n int64) (negative bool, mag uint64) {
	if n < 0 {
		return true, uint64(-(n + 1)) + 1
	}
	return false, uint64(n)
}

func cardinal(n uint64, feminine bool) string {
	if n == 0 {
		return "zero"
	}

	// Quebra em grupos de três dígitos: groups[0] são as unidades,
	// groups[1] os milhares, e assim por diante.
	var groups [len(scales)]int
	last := -1 // grupo não nulo de menor ordem
	for i := 0; n > 0; i++ {
		groups[i] = int(n % 1000)
		if groups[i] != 0 && last < 0 {
			last = i
		}
		n /= 1000
	}

	var b strings.Builder
	for i := len(groups) - 1; i >= 0; i-- {
		g := groups[i]
		if g == 0 {
			continue
		}
		if b.Len() > 0 {
			// O "e" entre grupos só aparece antes do último grupo, e só
			// quando ele é menor que cem ou uma centena redonda:
			// "mil e um", "mil e duzentos", mas "mil duzentos e um".
			if i == last && (g < 100 || g%100 == 0) {
				b.WriteString(" e ")
			} else {
				b.WriteByte(' ')
			}
		}
		switch {
		case i == 1 && g == 1:
			b.WriteString("mil") // "mil", nunca "um mil"
		case i == 0:
			b.WriteString(group(g, feminine))
		default:
			// Só unidades e milhares concordam em gênero ("duas mil").
			b.WriteString(group(g, feminine && i == 1))
			b.WriteByte(' ')
			if g == 1 {
				b.WriteString(scales[i].singular)
			} else {
				b.WriteString(scales[i].plural)
			}
		}
	}
	return b.String()
}

// group escreve um número de 1 a 999.
func group(n int, feminine bool) string {
	if n == 100 {
		return "cem"
	}
	parts := make([]string, 0, 3)
	if h := n / 100; h > 0 {
		w := hundreds[h]
		if feminine && h > 1 {
			w = strings.TrimSuffix(w, "os") + "as"
		}
		parts = append(parts, w)
	}
	rest := n % 100
	if rest >= 20 {
		parts = append(parts, tens[rest/10])
		rest %= 10
	}
	if rest > 0 {
		w := small[rest]
		if feminine {
			switch rest {
			case 1:
				w = "uma"
			case 2:
				w = "duas"
			}
		}
		parts = append(parts, w)
	}
	return strings.Join(parts, " e ")
}
