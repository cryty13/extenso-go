package extenso

import (
	"fmt"
	"strings"
	"unicode"
)

// Decimal escreve por extenso um número com casas decimais, informado como
// texto.
//
//	Decimal("12,5")  // "doze vírgula cinco"
//	Decimal("3,14")  // "três vírgula quatorze"
//	Decimal("0,05")  // "zero vírgula zero cinco"
//	Decimal("-1,5")  // "menos um vírgula cinco"
//
// # Formatos aceitos
//
// O formato brasileiro ("1.234,56") e o de máquina ("1234.56"), com sinal e
// símbolo de moeda opcionais ("R$ 1.234,56"). Quando há ponto e vírgula, o
// último é o separador decimal.
//
// Um texto como "1.234" é ambíguo (ponto de milhar ou ponto decimal?) e
// devolve [ErrAmbiguous] em vez de adivinhar. Escreva "1.234,00", "1234" ou
// "1,234".
func Decimal(s string, opts ...Option) (string, error) {
	neg, ip, fp, err := parseDecimal(s)
	if err != nil {
		return "", err
	}
	o := fold(opts)
	g, err := groupsFromDigits(ip)
	if err != nil {
		return "", err
	}
	out := cardinal(g, o)
	nonZero := !g.isZero()

	if fp != "" {
		// Zeros à esquerda são lidos um a um; o resto, como um número:
		// "0,05" é "zero vírgula zero cinco".
		rest := strings.TrimLeft(fp, "0")
		words := make([]string, 0, len(fp)-len(rest)+1)
		for i := len(rest); i < len(fp); i++ {
			words = append(words, "zero")
		}
		if rest != "" {
			fg, err := groupsFromDigits(rest)
			if err != nil {
				return "", err
			}
			words = append(words, cardinal(fg, o&^Feminine))
			nonZero = true
		}
		out += " vírgula " + strings.Join(words, " ")
	}
	if neg && nonZero {
		out = "menos " + out
	}
	return out, nil
}

// Percent escreve um percentual por extenso. O sinal "%" no texto é opcional.
//
//	Percent("12,5")  // "doze vírgula cinco por cento"
//	Percent("2%")    // "dois por cento"
//
// Aceita os mesmos formatos de [Decimal].
func Percent(s string, opts ...Option) (string, error) {
	s = strings.TrimSuffix(strings.TrimSpace(s), "%")
	out, err := Decimal(s, opts...)
	if err != nil {
		return "", err
	}
	return out + " por cento", nil
}

// parseInteger lê um inteiro com sinal opcional e ponto como separador de
// milhar opcional. Devolve só os dígitos.
func parseInteger(s string) (neg bool, digits string, err error) {
	orig := s
	neg, s = cutSign(strings.TrimSpace(s))
	if strings.Contains(s, ".") {
		if !validThousands(s, ".") {
			return false, "", fmt.Errorf("%w: %q", ErrSyntax, orig)
		}
		s = strings.ReplaceAll(s, ".", "")
	}
	if !allDigits(s) {
		return false, "", fmt.Errorf("%w: %q", ErrSyntax, orig)
	}
	return neg, s, nil
}

// parseDecimal lê um número decimal em texto e devolve a parte inteira e a
// fracionária como sequências de dígitos.
func parseDecimal(s string) (neg bool, intPart, fracPart string, err error) {
	orig := s
	fail := func(e error) (bool, string, string, error) {
		return false, "", "", fmt.Errorf("%w: %q", e, orig)
	}

	// Sinal e símbolo de moeda, em qualquer ordem: "-R$ 5,00" ou "R$ -5,00".
	neg, s = cutSign(strings.TrimSpace(s))
	s = strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsSpace(r) || unicode.Is(unicode.Sc, r)
	})
	if !neg {
		neg, s = cutSign(s)
	}
	s = strings.TrimSpace(s)

	dots, commas := strings.Count(s, "."), strings.Count(s, ",")
	lastDot, lastComma := strings.LastIndex(s, "."), strings.LastIndex(s, ",")

	decimalAt := -1 // posição do separador decimal, se houver
	thousands := "" // separador de milhar, se houver
	switch {
	case dots > 0 && commas > 0:
		// O último separador é o decimal: "1.234,56" ou "1,234.56".
		if lastComma > lastDot {
			decimalAt, thousands = lastComma, "."
			if commas > 1 {
				return fail(ErrSyntax)
			}
		} else {
			decimalAt, thousands = lastDot, ","
			if dots > 1 {
				return fail(ErrSyntax)
			}
		}
	case commas == 1:
		decimalAt = lastComma // vírgula sozinha é decimal: "12,5"
	case commas > 1:
		thousands = "," // "1,234,567"
	case dots > 1:
		thousands = "." // "1.234.567"
	case dots == 1:
		// Um ponto só: "1234.56" e "0.125" são decimais, mas "1.234" pode ser
		// as duas coisas.
		if validThousands(s, ".") {
			return fail(ErrAmbiguous)
		}
		decimalAt = lastDot
	}

	intPart = s
	if decimalAt >= 0 {
		intPart, fracPart = s[:decimalAt], s[decimalAt+1:]
		if !allDigits(fracPart) {
			return fail(ErrSyntax)
		}
	}
	if thousands != "" {
		if !validThousands(intPart, thousands) {
			return fail(ErrSyntax)
		}
		intPart = strings.ReplaceAll(intPart, thousands, "")
	}
	if !allDigits(intPart) {
		return fail(ErrSyntax)
	}
	return neg, intPart, fracPart, nil
}

// cutSign remove um sinal do começo de s.
func cutSign(s string) (neg bool, rest string) {
	for _, sign := range []string{"-", "−", "+"} {
		if strings.HasPrefix(s, sign) {
			return sign != "+", strings.TrimSpace(s[len(sign):])
		}
	}
	return false, s
}

// allDigits informa se s tem pelo menos um caractere e só dígitos ASCII.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// validThousands informa se s usa sep como separador de milhar bem formado:
// um primeiro grupo de 1 a 3 dígitos que não começa com zero, seguido de
// grupos de exatamente 3.
func validThousands(s, sep string) bool {
	for i, p := range strings.Split(s, sep) {
		if !allDigits(p) {
			return false
		}
		if i == 0 && (len(p) > 3 || p[0] == '0') {
			return false
		}
		if i > 0 && len(p) != 3 {
			return false
		}
	}
	return true
}
