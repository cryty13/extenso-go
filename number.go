package extenso

import (
	"fmt"
	"math/big"
	"strings"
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

type scale struct{ singular, plural string }

// shortScales é a escala curta, usada no Brasil: cada nome vale mil vezes o
// anterior. O índice é a posição do grupo de três dígitos.
var shortScales = [maxGroups]scale{
	{}, {"mil", "mil"},
	{"milhão", "milhões"}, {"bilhão", "bilhões"}, {"trilhão", "trilhões"},
	{"quatrilhão", "quatrilhões"}, {"quintilhão", "quintilhões"},
	{"sextilhão", "sextilhões"}, {"septilhão", "septilhões"},
	{"octilhão", "octilhões"}, {"nonilhão", "nonilhões"},
	{"decilhão", "decilhões"},
}

// longScales é a escala longa, usada em Portugal: cada nome vale um milhão de
// vezes o anterior. O índice é a posição do par de grupos.
var longScales = [maxGroups / 2]scale{
	{}, {"milhão", "milhões"}, {"bilião", "biliões"}, {"trilião", "triliões"},
	{"quatrilião", "quatriliões"}, {"quintilião", "quintiliões"},
}

// maxGroups é o número de grupos de três dígitos suportados: 36 dígitos,
// até 999 decilhões.
const maxGroups = 12

// groups é um número quebrado em grupos de três dígitos. groups[0] são as
// unidades, groups[1] os milhares, e assim por diante.
type groups [maxGroups]int

func groupsFromUint(n uint64) groups {
	var g groups
	for i := 0; n > 0; i++ {
		g[i] = int(n % 1000)
		n /= 1000
	}
	return g
}

// groupsFromDigits converte uma sequência só de dígitos.
func groupsFromDigits(d string) (groups, error) {
	var g groups
	d = strings.TrimLeft(d, "0")
	if len(d) > maxGroups*3 {
		return g, fmt.Errorf("%w: mais de %d dígitos", ErrRange, maxGroups*3)
	}
	for i := 0; len(d) > 0; i++ {
		cut := len(d) - 3
		if cut < 0 {
			cut = 0
		}
		for _, c := range d[cut:] {
			g[i] = g[i]*10 + int(c-'0')
		}
		d = d[:cut]
	}
	return g, nil
}

func (g *groups) isZero() bool { return *g == groups{} }

// isOne informa se o número é exatamente 1.
func (g *groups) isOne() bool { return *g == groups{1} }

// roundMillion informa se o número é múltiplo de um milhão (e não é zero).
func (g *groups) roundMillion() bool {
	return g[0] == 0 && g[1] == 0 && !g.isZero()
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
// Aceita todo o intervalo de int64. Para números maiores, use
// [NumberString] ou [BigInt].
func Number(n int64, opts ...Option) string {
	neg, mag := magnitude(n)
	s := cardinal(groupsFromUint(mag), fold(opts))
	if neg {
		return "menos " + s
	}
	return s
}

// NumberString escreve por extenso um inteiro informado como texto, com até
// 36 dígitos (999 decilhões). Aceita sinal e ponto como separador de milhar.
//
//	NumberString("1.234")                   // "mil duzentos e trinta e quatro"
//	NumberString("1000000000000000000000") // "um sextilhão"
//
// Para números com casas decimais, use [Decimal].
func NumberString(s string, opts ...Option) (string, error) {
	neg, digits, err := parseInteger(s)
	if err != nil {
		return "", err
	}
	g, err := groupsFromDigits(digits)
	if err != nil {
		return "", err
	}
	out := cardinal(g, fold(opts))
	if neg && !g.isZero() {
		return "menos " + out, nil
	}
	return out, nil
}

// BigInt escreve n por extenso. Vale o mesmo limite de [NumberString]:
// 36 dígitos.
func BigInt(n *big.Int, opts ...Option) (string, error) {
	if n == nil {
		return "", fmt.Errorf("%w: *big.Int nulo", ErrSyntax)
	}
	return NumberString(n.String(), opts...)
}

// magnitude devolve o valor absoluto de n como uint64, sem estourar em
// math.MinInt64.
func magnitude(n int64) (negative bool, mag uint64) {
	if n < 0 {
		return true, uint64(-(n + 1)) + 1
	}
	return false, uint64(n)
}

func cardinal(g groups, o Option) string {
	last, top := -1, -1 // grupos não nulos de menor e de maior ordem
	for i, v := range g {
		if v != 0 {
			if last < 0 {
				last = i
			}
			top = i
		}
	}
	if last < 0 {
		return "zero"
	}

	long := o&Portugal != 0
	var b strings.Builder
	for i := top; i >= 0; i-- {
		v := g[i]
		if v != 0 {
			if b.Len() > 0 {
				// O "e" entre grupos só aparece antes do último grupo, e só
				// quando ele é menor que cem ou uma centena redonda:
				// "mil e um", "mil e duzentos", mas "mil duzentos e um".
				if i == last && (v < 100 || v%100 == 0) {
					b.WriteString(" e ")
				} else {
					b.WriteByte(' ')
				}
			}
			// Só unidades e milhares concordam em gênero ("duas mil").
			gen := o
			if i > 1 {
				gen &^= Feminine
			}
			// Na escala longa todo grupo ímpar é um "mil": "dois mil milhões".
			isMil := i == 1 || (long && i%2 == 1)
			switch {
			case isMil && v == 1:
				b.WriteString("mil") // "mil", nunca "um mil"
			case isMil:
				b.WriteString(group(v, gen))
				b.WriteString(" mil")
			case i == 0 || long:
				b.WriteString(group(v, gen))
			default:
				b.WriteString(group(v, gen))
				b.WriteByte(' ')
				b.WriteString(shortScales[i].name(v == 1))
			}
		}
		// Escala longa: o nome vem depois do par de grupos.
		if long && i >= 2 && i%2 == 0 {
			if pair := g[i+1]*1000 + v; pair != 0 {
				b.WriteByte(' ')
				b.WriteString(longScales[i/2].name(pair == 1))
			}
		}
	}
	return b.String()
}

func (s scale) name(singular bool) string {
	if singular {
		return s.singular
	}
	return s.plural
}

// group escreve um número de 1 a 999.
func group(n int, o Option) string {
	if n == 100 {
		return "cem"
	}
	parts := make([]string, 0, 3)
	if h := n / 100; h > 0 {
		w := hundreds[h]
		if o&Feminine != 0 && h > 1 {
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
		parts = append(parts, smallWord(rest, o))
	}
	return strings.Join(parts, " e ")
}

// smallWord escreve um número de 1 a 19, com as variações de gênero e grafia.
func smallWord(n int, o Option) string {
	if o&Feminine != 0 {
		switch n {
		case 1:
			return "uma"
		case 2:
			return "duas"
		}
	}
	if o&Portugal != 0 {
		switch n {
		case 16:
			return "dezasseis"
		case 17:
			return "dezassete"
		case 19:
			return "dezanove"
		}
	}
	if n == 14 && o&(Catorze|Portugal) != 0 {
		return "catorze"
	}
	return small[n]
}
