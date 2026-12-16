package extenso

// Money escreve por extenso um valor em reais, informado em centavos.
//
//	Money(100)         // "um real"
//	Money(150)         // "um real e cinquenta centavos"
//	Money(5)           // "cinco centavos"
//	Money(100_000_000) // "um milhão de reais"
//
// O valor entra em centavos (R$ 1.234,56 é 123456) para que nenhum
// arredondamento de ponto flutuante chegue ao texto.
func Money(centavos int64) string {
	neg, mag := magnitude(centavos)
	reais, cents := mag/100, mag%100

	var s string
	if reais > 0 || cents == 0 {
		switch {
		case reais == 1:
			s = "um real"
		case reais >= 1_000_000 && reais%1_000_000 == 0:
			// Milhão, bilhão etc. redondos pedem "de": "dois milhões de reais".
			s = cardinal(reais, false) + " de reais"
		default:
			s = cardinal(reais, false) + " reais"
		}
	}
	if cents > 0 {
		if s != "" {
			s += " e "
		}
		if cents == 1 {
			s += "um centavo"
		} else {
			s += cardinal(cents, false) + " centavos"
		}
	}
	if neg {
		return "menos " + s
	}
	return s
}
