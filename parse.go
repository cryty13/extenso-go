package extenso

import (
	"fmt"
	"math"
	"math/bits"
	"strings"
)

const (
	kindSmall = iota // vale menos que mil e soma ao grupo atual
	kindMil          // "mil"
	kindScale        // milhão, bilhão...
)

type word struct {
	canon string // forma que Number escreve
	value uint64
	kind  uint8
}

var deaccent = strings.NewReplacer(
	"á", "a", "ã", "a", "â", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "õ", "o", "ô", "o", "ú", "u", "ç", "c",
)

// words mapeia cada palavra aceita por Parse, com e sem acento.
var words = func() map[string]word {
	m := map[string]word{}
	add := func(text string, w word) {
		m[text] = w
		m[deaccent.Replace(text)] = w
	}
	add("zero", word{canon: "zero"})
	for i := 1; i < len(small); i++ {
		add(small[i], word{canon: small[i], value: uint64(i)})
	}
	for i := 2; i < len(tens); i++ {
		add(tens[i], word{canon: tens[i], value: uint64(i * 10)})
	}
	add("cem", word{canon: "cem", value: 100})
	for i := 1; i < len(hundreds); i++ {
		w := word{canon: hundreds[i], value: uint64(i * 100)}
		add(hundreds[i], w)
		if i > 1 {
			add(strings.TrimSuffix(hundreds[i], "os")+"as", w) // feminino
		}
	}
	// Variações de gênero e grafia.
	for alt, canon := range map[string]string{
		"uma": "um", "hum": "um", "duas": "dois", "catorze": "quatorze",
		"dezasseis": "dezesseis", "dezassete": "dezessete", "dezanove": "dezenove",
	} {
		add(alt, m[canon])
	}
	add("mil", word{canon: "mil", value: 1000, kind: kindMil})
	// Só as escalas que cabem em int64: até quintilhão.
	v := uint64(1000)
	for i := 2; i <= 6; i++ {
		v *= 1000
		add(shortScales[i].singular, word{canon: shortScales[i].singular, value: v, kind: kindScale})
		add(shortScales[i].plural, word{canon: shortScales[i].plural, value: v, kind: kindScale})
	}
	return m
}()

// Parse faz o caminho inverso de [Number]: lê um número escrito por extenso.
//
//	Parse("mil duzentos e trinta e quatro") // 1234
//	Parse("duas mil")                       // 2000
//	Parse("menos cinco")                    // -5
//
// Aceita maiúsculas, texto sem acento, feminino, "catorze", a grafia de
// Portugal para 16, 17 e 19, vírgulas entre os grupos e o "hum mil" dos
// cheques. Lê só inteiros na escala curta (a do Brasil), dentro de int64.
//
// O texto precisa ser um número bem formado: "dois dois" ou "cem e um"
// devolvem [ErrSyntax].
func Parse(s string) (int64, error) {
	fail := func(e error) (int64, error) { return 0, fmt.Errorf("%w: %q", e, s) }

	fields := strings.Fields(strings.ToLower(strings.ReplaceAll(s, ",", " ")))
	neg := len(fields) > 0 && fields[0] == "menos"
	if neg {
		fields = fields[1:]
	}

	var (
		canon      []string // o texto na forma que Number escreveria
		total, cur uint64
		afterScale = true // o começo conta como "depois de uma escala"
	)
	for i, f := range fields {
		if f == "e" {
			continue
		}
		w, ok := words[f]
		if !ok {
			return fail(ErrSyntax)
		}
		switch w.kind {
		case kindSmall:
			// "um mil" e "hum mil": o "um" não aparece na forma canônica.
			if w.value == 1 && afterScale && nextIsMil(fields[i+1:]) {
				cur = 1
			} else {
				cur += w.value
				canon = append(canon, w.canon)
			}
		default:
			if cur == 0 {
				if w.kind == kindScale {
					return fail(ErrSyntax) // "milhão" sem número antes
				}
				cur = 1
			}
			hi, lo := bits.Mul64(cur, w.value)
			sum, carry := bits.Add64(total, lo, 0)
			if cur > 999 || hi != 0 || carry != 0 {
				return fail(ErrRange)
			}
			total, cur = sum, 0
			canon = append(canon, w.canon)
		}
		afterScale = w.kind == kindScale
	}
	if len(canon) == 0 {
		return fail(ErrSyntax)
	}
	total, carry := bits.Add64(total, cur, 0)
	limit := uint64(math.MaxInt64)
	if neg {
		limit++
	}
	if carry != 0 || total > limit {
		return fail(ErrRange)
	}
	n := int64(total)
	if neg {
		n = -n // total == 1<<63 vira math.MinInt64, como deve
	}

	// A soma acima aceita qualquer sequência de palavras. Para rejeitar texto
	// mal formado, o número encontrado é escrito de volta e comparado.
	want := strings.Fields(cardinal(groupsFromUint(total), 0))
	j := 0
	for _, w := range want {
		if w == "e" {
			continue
		}
		if j >= len(canon) || canon[j] != w {
			return fail(ErrSyntax)
		}
		j++
	}
	if j != len(canon) {
		return fail(ErrSyntax)
	}
	return n, nil
}

// nextIsMil informa se a próxima palavra, fora o "e", é "mil".
func nextIsMil(rest []string) bool {
	for _, f := range rest {
		if f != "e" {
			return f == "mil"
		}
	}
	return false
}
