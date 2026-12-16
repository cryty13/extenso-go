// Package extenso escreve números, valores monetários, ordinais, percentuais
// e datas por extenso em português, e lê números escritos por extenso.
//
//	extenso.Number(1234)                // "mil duzentos e trinta e quatro"
//	extenso.Number(2, extenso.Feminine) // "duas"
//	extenso.Ordinal(12)                 // "décimo segundo"
//	extenso.Money(123456)               // "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"
//	extenso.MoneyIn(250, extenso.USD)   // "dois dólares e cinquenta centavos"
//	extenso.MoneyString("R$ 1.234,56")  // o mesmo valor, a partir de texto
//	extenso.Percent("12,5")             // "doze vírgula cinco por cento"
//	extenso.Parse("mil e duzentos")     // 1200
//
// # Dinheiro sem float64
//
// Valores monetários entram como inteiro de centavos ([Money]) ou como texto
// ([MoneyString]). O pacote não aceita float64 de propósito: 0.1 + 0.2 não é
// 0.3 em ponto flutuante, e um centavo errado num contrato é um problema.
//
// # Variações
//
// O padrão é o português do Brasil. As opções [Feminine], [Catorze] e
// [Portugal] mudam gênero, grafia e escala.
//
// # Limites
//
// [Number] e [Money] cobrem todo o int64. [NumberString], [BigInt],
// [MoneyString] e [Decimal] vão até 36 dígitos (999 decilhões). [Ordinal]
// vai de 1 a 999.999. [Parse] lê inteiros dentro de int64.
package extenso
