// O comando extenso escreve números por extenso no terminal.
//
//	extenso 1234                    mil duzentos e trinta e quatro
//	extenso 12,5                    doze vírgula cinco
//	extenso -moeda brl 1234,56      mil duzentos e trinta e quatro reais e cinquenta e seis centavos
//	extenso -ordinal -f 3           terceira
//	extenso -porcento 12,5          doze vírgula cinco por cento
//	extenso -inverso "mil e um"     1001
//
// Instalação:
//
//	go install github.com/cryty13/extenso-go/cmd/extenso@latest
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/cryty13/extenso-go"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

var currencies = map[string]extenso.Currency{
	"brl": extenso.BRL,
	"usd": extenso.USD,
	"eur": extenso.EUR,
	"ars": extenso.ARS,
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("extenso", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		moeda    = fs.String("moeda", "", "escreve como dinheiro: brl, usd, eur ou ars")
		ordinal  = fs.Bool("ordinal", false, "escreve o ordinal: 12 vira \"décimo segundo\"")
		porcento = fs.Bool("porcento", false, "escreve como percentual")
		inverso  = fs.Bool("inverso", false, "lê um número por extenso e mostra em algarismos")
		feminino = fs.Bool("f", false, "feminino: \"duas\" em vez de \"dois\"")
		catorze  = fs.Bool("catorze", false, "\"catorze\" em vez de \"quatorze\"")
		portugal = fs.Bool("pt", false, "grafia e escala de Portugal")
	)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "uso: extenso [opções] <valor>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}
	value := strings.Join(fs.Args(), " ")

	var o extenso.Option
	if *feminino {
		o |= extenso.Feminine
	}
	if *catorze {
		o |= extenso.Catorze
	}
	if *portugal {
		o |= extenso.Portugal
	}

	var (
		out string
		err error
	)
	switch {
	case *inverso:
		var n int64
		n, err = extenso.Parse(value)
		out = strconv.FormatInt(n, 10)
	case *moeda != "":
		c, ok := currencies[strings.ToLower(*moeda)]
		if !ok {
			fmt.Fprintf(stderr, "extenso: moeda desconhecida %q (use brl, usd, eur ou ars)\n", *moeda)
			return 2
		}
		out, err = extenso.MoneyStringIn(value, c, o)
	case *ordinal:
		var n int64
		if n, err = strconv.ParseInt(value, 10, 64); err == nil {
			out, err = extenso.Ordinal(n, o)
		}
	case *porcento:
		out, err = extenso.Percent(value, o)
	default:
		// Inteiro primeiro, para "1.234" ser lido como milhar.
		if out, err = extenso.NumberString(value, o); err != nil {
			out, err = extenso.Decimal(value, o)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, out)
	return 0
}
