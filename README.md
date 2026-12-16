# extenso-go

Números e valores monetários por extenso em português do Brasil, para Go. Sem dependências além da biblioteca padrão.

```go
import "github.com/cryty13/extenso-go"

extenso.Number(1234)                // "mil duzentos e trinta e quatro"
extenso.Number(2, extenso.Feminine) // "duas"
extenso.Money(123456)               // "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"
extenso.Money(100_000_000)          // "um milhão de reais"
```

## Instalação

```bash
go get github.com/cryty13/extenso-go
```

O pacote se chama `extenso`.

## Uso

### Números

```go
extenso.Number(100)       // "cem"
extenso.Number(101)       // "cento e um"
extenso.Number(1000)      // "mil"
extenso.Number(1200)      // "mil e duzentos"
extenso.Number(2_000_000) // "dois milhões"
extenso.Number(-5)        // "menos cinco"
```

`Number` aceita todo o intervalo de `int64`.

### Feminino

```go
extenso.Number(1, extenso.Feminine)      // "uma"
extenso.Number(200, extenso.Feminine)    // "duzentas"
extenso.Number(21_000, extenso.Feminine) // "vinte e uma mil"
```

### Dinheiro

`Money` recebe o valor **em centavos**: R$ 1.234,56 é `123456`.

```go
extenso.Money(100)         // "um real"
extenso.Money(150)         // "um real e cinquenta centavos"
extenso.Money(5)           // "cinco centavos"
extenso.Money(100_000)     // "mil reais"
extenso.Money(150_000_000) // "um milhão e quinhentos mil reais"
```

O pacote não aceita `float64` de propósito. Em ponto flutuante `0.1 + 0.2` não é `0.3`, e um centavo errado num contrato é um problema. Se o seu valor está em um tipo decimal, converta para centavos antes de chamar.

## Regras aplicadas

- "cem" para 100 exato, "cento" nos demais: "cento e um".
- "mil", nunca "um mil".
- "milhão" no singular, "milhões" no plural, e o mesmo para bilhão em diante.
- "de" depois de milhão, bilhão etc. redondos: "um milhão de reais", mas "um milhão e quinhentos mil reais".
- O "e" entre grupos só aparece antes do último, quando ele é menor que cem ou uma centena redonda: "mil e um", "mil e duzentos", "mil duzentos e um".
- Escala curta, a usada no Brasil: um bilhão é 1.000.000.000.

## Licença

[MIT](LICENSE)
