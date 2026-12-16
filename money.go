package extenso

import (
	"fmt"
	"strconv"
	"strings"
)

// Currency descreve como uma moeda é escrita em português.
//
// Use as moedas prontas ([BRL], [USD], [EUR], [ARS]) ou monte a sua:
//
//	libra := extenso.Currency{Singular: "libra", Plural: "libras", Feminine: true, Symbol: "£"}
//	extenso.MoneyIn(200, libra) // "duas libras"
type Currency struct {
	// Singular e Plural são o nome da unidade: "real" e "reais".
	// Se Plural ficar vazio, vale Singular + "s".
	Singular, Plural string

	// CentSingular e CentPlural são o nome da fração.
	// Se ficarem vazios, valem "centavo" e "centavos".
	CentSingular, CentPlural string

	// Feminine indica que o nome da unidade é feminino: "duas libras".
	Feminine bool

	// Symbol é o símbolo usado por [Contract]: "R$".
	Symbol string
}

// Moedas prontas. Os nomes saem em português, como se escreve num contrato
// brasileiro: "dois dólares", "dois pesos".
var (
	BRL = Currency{Singular: "real", Plural: "reais", Symbol: "R$"}     // real brasileiro
	USD = Currency{Singular: "dólar", Plural: "dólares", Symbol: "US$"} // dólar americano
	EUR = Currency{Singular: "euro", Plural: "euros", Symbol: "€"}      // euro
	ARS = Currency{Singular: "peso", Plural: "pesos", Symbol: "ARS"}    // peso argentino
)

// Money escreve por extenso um valor em reais, informado em centavos.
//
//	Money(100)         // "um real"
//	Money(150)         // "um real e cinquenta centavos"
//	Money(5)           // "cinco centavos"
//	Money(100_000_000) // "um milhão de reais"
//
// O valor entra em centavos (R$ 1.234,56 é 123456) para que nenhum
// arredondamento de ponto flutuante chegue ao texto. Se o valor está em
// texto, use [MoneyString]. Para outras moedas, use [MoneyIn].
func Money(centavos int64, opts ...Option) string {
	return MoneyIn(centavos, BRL, opts...)
}

// MoneyIn escreve por extenso um valor na moeda c, informado em centavos.
//
//	MoneyIn(250, USD)         // "dois dólares e cinquenta centavos"
//	MoneyIn(100, ARS)         // "um peso"
//	MoneyIn(100_000_000, EUR) // "um milhão de euros"
//
// Um Currency vazio é tratado como [BRL].
func MoneyIn(centavos int64, c Currency, opts ...Option) string {
	neg, mag := magnitude(centavos)
	return moneyText(neg, groupsFromUint(mag/100), int(mag%100), c, fold(opts))
}

// MoneyString escreve por extenso um valor em reais informado como texto.
//
//	MoneyString("1234,56")      // "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"
//	MoneyString("R$ 1.234,56")  // idem
//	MoneyString("1234.56")      // idem
//
// Aceita os mesmos formatos de [Decimal], com no máximo duas casas decimais.
// É o caminho para quem tem o valor num tipo decimal ou vindo de um banco de
// dados ou JSON: passe o texto, sem converter para float64.
func MoneyString(s string, opts ...Option) (string, error) {
	return MoneyStringIn(s, BRL, opts...)
}

// MoneyStringIn é [MoneyString] para a moeda c.
func MoneyStringIn(s string, c Currency, opts ...Option) (string, error) {
	neg, ip, fp, err := parseDecimal(s)
	if err != nil {
		return "", err
	}
	g, err := groupsFromDigits(ip)
	if err != nil {
		return "", err
	}
	// "1,5" são 50 centavos; "1,500" também; "1,505" não é dinheiro.
	fp = strings.TrimRight(fp, "0")
	if len(fp) > 2 {
		return "", fmt.Errorf("%w: %q tem mais de duas casas decimais", ErrSyntax, s)
	}
	cents, _ := strconv.Atoi((fp + "00")[:2])
	if g.isZero() && cents == 0 {
		neg = false
	}
	return moneyText(neg, g, cents, c, fold(opts)), nil
}

// Contract escreve o valor em algarismos seguido do extenso entre parênteses,
// como se usa em contratos e recibos. O valor é informado em centavos.
//
//	Contract(123456) // "R$ 1.234,56 (mil duzentos e trinta e quatro reais e cinquenta e seis centavos)"
func Contract(centavos int64, opts ...Option) string {
	return ContractIn(centavos, BRL, opts...)
}

// ContractIn é [Contract] para a moeda c. Se c não tiver Symbol, os
// algarismos saem sem símbolo.
//
//	ContractIn(250, USD) // "US$ 2,50 (dois dólares e cinquenta centavos)"
func ContractIn(centavos int64, c Currency, opts ...Option) string {
	if c.Singular == "" {
		c = BRL
	}
	neg, mag := magnitude(centavos)

	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	if c.Symbol != "" {
		b.WriteString(c.Symbol)
		b.WriteByte(' ')
	}
	// Parte inteira com ponto a cada três dígitos.
	units := strconv.FormatUint(mag/100, 10)
	for i, d := range units {
		if i > 0 && (len(units)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	fmt.Fprintf(&b, ",%02d (", mag%100)
	b.WriteString(MoneyIn(centavos, c, opts...))
	b.WriteByte(')')
	return b.String()
}

func moneyText(neg bool, units groups, cents int, c Currency, o Option) string {
	if c.Singular == "" {
		c = BRL
	}
	if c.Plural == "" {
		c.Plural = c.Singular + "s"
	}
	if c.CentSingular == "" {
		c.CentSingular = "centavo"
	}
	if c.CentPlural == "" {
		c.CentPlural = c.CentSingular + "s"
	}
	// O gênero vem da moeda, não das opções.
	o &^= Feminine
	uo := o
	if c.Feminine {
		uo |= Feminine
	}

	var s string
	if !units.isZero() || cents == 0 {
		s = cardinal(units, uo) + " "
		switch {
		case units.isOne():
			s += c.Singular
		case units.roundMillion():
			// Milhão, bilhão etc. redondos pedem "de": "dois milhões de reais".
			s += "de " + c.Plural
		default:
			s += c.Plural
		}
	}
	if cents > 0 {
		if s != "" {
			s += " e "
		}
		s += cardinal(groupsFromUint(uint64(cents)), o) + " "
		if cents == 1 {
			s += c.CentSingular
		} else {
			s += c.CentPlural
		}
	}
	if neg {
		return "menos " + s
	}
	return s
}
