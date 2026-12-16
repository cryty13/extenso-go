// Package extenso escreve números e valores monetários por extenso em
// português do Brasil.
//
//	extenso.Number(1234)                // "mil duzentos e trinta e quatro"
//	extenso.Number(2, extenso.Feminine) // "duas"
//	extenso.Money(123456)               // "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"
//
// Valores monetários entram como inteiro de centavos. O pacote não aceita
// float64 de propósito: 0.1 + 0.2 não é 0.3 em ponto flutuante, e um centavo
// errado num contrato é um problema.
package extenso
