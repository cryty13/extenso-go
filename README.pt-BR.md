# extenso-go

[English](README.md)

Números, dinheiro, ordinais, percentuais e datas por extenso em português, e o caminho inverso: ler números escritos por extenso. Go puro, sem dependências além da biblioteca padrão.

```go
import "github.com/cryty13/extenso-go"

extenso.Number(1234)                // "mil duzentos e trinta e quatro"
extenso.Number(2, extenso.Feminine) // "duas"
extenso.Ordinal(12)                 // "décimo segundo"
extenso.Money(123456)               // "mil duzentos e trinta e quatro reais e cinquenta e seis centavos"
extenso.MoneyIn(250, extenso.USD)   // "dois dólares e cinquenta centavos"
extenso.Percent("12,5")             // "doze vírgula cinco por cento"
extenso.Parse("mil e duzentos")     // 1200
```

Contratos, recibos, procurações e cheques escrevem valores por extenso. Este pacote acerta os casos de borda: "cem" e "cento e um", "mil" (nunca "um mil"), "um milhão de reais", concordância de gênero e a posição do "e".

## Instalação

```bash
go get github.com/cryty13/extenso-go
```

O pacote se chama `extenso`. Requer Go 1.21 ou mais novo.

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

`Number` aceita qualquer `int64`. Para valores maiores, até 36 dígitos, use `NumberString` ou `BigInt`:

```go
extenso.NumberString("1000000000000000000000") // "um sextilhão", nil
extenso.BigInt(n)                              // n é um *big.Int
```

### Opções

| Opção | Efeito | Exemplo |
|---|---|---|
| `Feminine` | Concordância no feminino | `Number(2, Feminine)` → "duas" |
| `Catorze` | "catorze" em vez de "quatorze" | `Number(14, Catorze)` → "catorze" |
| `Portugal` | Grafia de Portugal e escala longa | `Number(1_000_000_000, Portugal)` → "mil milhões" |

As opções podem ser passadas separadas ou combinadas com `|`.

### Ordinais

```go
extenso.Ordinal(1)                     // "primeiro", nil
extenso.Ordinal(23)                    // "vigésimo terceiro", nil
extenso.Ordinal(12, extenso.Feminine)  // "décima segunda", nil
extenso.Ordinal(1000)                  // "milésimo", nil
```

Vai de 1 a 999.999. A partir de 2.000 vale a forma culta, com o multiplicador também no ordinal: `Ordinal(2000)` é "segundo milésimo".

### Dinheiro

`Money` recebe o valor **em centavos**, como inteiro: R$ 1.234,56 é `123456`.

```go
extenso.Money(100)         // "um real"
extenso.Money(150)         // "um real e cinquenta centavos"
extenso.Money(5)           // "cinco centavos"
extenso.Money(100_000_000) // "um milhão de reais"
```

Se o valor está em texto (banco de dados, JSON ou um tipo decimal), use `MoneyString`:

```go
extenso.MoneyString("1234,56")     // formato brasileiro
extenso.MoneyString("R$ 1.234,56") // com símbolo e separador de milhar
extenso.MoneyString("1234.56")     // formato de máquina
```

Não existe API com `float64`, de propósito. Em ponto flutuante `0.1 + 0.2` não é `0.3`, e um centavo errado num contrato é um problema.

### Outras moedas

```go
extenso.MoneyIn(250, extenso.USD)         // "dois dólares e cinquenta centavos"
extenso.MoneyIn(123456, extenso.ARS)      // "mil duzentos e trinta e quatro pesos e cinquenta e seis centavos"
extenso.MoneyIn(100_000_000, extenso.EUR) // "um milhão de euros"
```

Vêm prontas `BRL`, `USD`, `EUR` e `ARS`. Para qualquer outra, monte um `Currency`:

```go
libra := extenso.Currency{Singular: "libra", Plural: "libras", Feminine: true, Symbol: "£"}
extenso.MoneyIn(200, libra) // "duas libras"
```

O texto sai sempre em português: `ARS` escreve "pesos", como num contrato brasileiro. Não gera texto em espanhol nem em inglês.

### Formato de contrato

```go
extenso.Contract(123456)             // "R$ 1.234,56 (mil duzentos e trinta e quatro reais e cinquenta e seis centavos)"
extenso.ContractIn(250, extenso.USD) // "US$ 2,50 (dois dólares e cinquenta centavos)"
```

### Decimais e percentuais

```go
extenso.Decimal("3,14")   // "três vírgula quatorze"
extenso.Decimal("0,05")   // "zero vírgula zero cinco"
extenso.Percent("12,5")   // "doze vírgula cinco por cento"
extenso.Percent("2%")     // "dois por cento"
```

### Datas

```go
extenso.Date(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC))
// "quinze de dezembro de dois mil e vinte e seis"
```

O dia 1 sai como "primeiro", o costume no Brasil.

### Caminho inverso

```go
extenso.Parse("mil duzentos e trinta e quatro") // 1234, nil
extenso.Parse("duas mil")                       // 2000, nil
extenso.Parse("hum mil")                        // 1000, nil (a grafia dos cheques)
extenso.Parse("dois dois")                      // 0, ErrSyntax
```

`Parse` aceita maiúsculas, texto sem acento, feminino, "catorze" e vírgulas entre os grupos. Lê inteiros na escala curta, dentro de `int64`, e rejeita texto que não é um número bem formado.

## Formatos de texto aceitos

As funções que recebem texto (`MoneyString`, `Decimal`, `Percent`) aceitam:

| Entrada | Lido como |
|---|---|
| `1234,56` | 1234,56 |
| `1.234,56` | 1234,56 |
| `1234.56` | 1234,56 |
| `1,234.56` | 1234,56 |
| `1.234.567` | 1234567 |
| `0.125` | 0,125 |
| `1.234` | **`ErrAmbiguous`** |

Um ponto sozinho seguido de exatamente três dígitos pode ser separador de milhar ou ponto decimal. O pacote devolve `ErrAmbiguous` em vez de adivinhar. Escreva `1.234,00`, `1234` ou `1,234`. `NumberString` só recebe inteiros, então nela `1.234` é lido como 1234.

Os erros embrulham `ErrSyntax`, `ErrRange` ou `ErrAmbiguous`; compare com `errors.Is`.

## Limites

| Função | Intervalo |
|---|---|
| `Number`, `Money`, `Contract` | todo o `int64` |
| `NumberString`, `BigInt`, `MoneyString`, `Decimal` | 36 dígitos (até 999 decilhões) |
| `Ordinal` | 1 a 999.999 |
| `Parse` | `int64`, só escala curta |

## Regras aplicadas

- "cem" para 100 exato, "cento" nos demais: "cento e um".
- "mil", nunca "um mil".
- "milhão" no singular, "milhões" no plural, e o mesmo para as escalas maiores.
- "de" depois de milhão, bilhão etc. redondos: "um milhão de reais", mas "um milhão e quinhentos mil reais".
- O "e" entre grupos só aparece antes do último, quando ele é menor que cem ou uma centena redonda: "mil e um", "mil e duzentos", "mil duzentos e um".
- Sem vírgulas entre os grupos.
- Escala curta por padrão (um bilhão é 1.000.000.000), a usada no Brasil.

## Linha de comando

```bash
go install github.com/cryty13/extenso-go/cmd/extenso@latest

extenso 1234                  # mil duzentos e trinta e quatro
extenso -moeda brl 1234,56    # mil duzentos e trinta e quatro reais e cinquenta e seis centavos
extenso -ordinal -f 3         # terceira
extenso -porcento 12,5        # doze vírgula cinco por cento
extenso -inverso "mil e um"   # 1001
```

Rode `extenso -h` para ver todas as opções.

## Desenvolvimento

```bash
go test ./...
go test -fuzz FuzzRoundTrip -fuzztime 30s .
go test -bench . .
```

## Como contribuir

Veja [CONTRIBUTING.pt-BR.md](CONTRIBUTING.pt-BR.md).

## Licença

[MIT](LICENSE)
