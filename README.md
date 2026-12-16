# extenso-go

[Português](README.pt-BR.md)

Spell out numbers, money, ordinals, percentages and dates in Portuguese, and parse spelled-out numbers back. Pure Go, no dependencies outside the standard library.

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

The strings in the comments are the library's output, which is always Portuguese text: `Number(1234)` returns "mil duzentos e trinta e quatro" (one thousand two hundred and thirty-four).

Brazilian contracts, receipts, powers of attorney and checks write amounts in words. This package gets the edge cases right: "cem" vs "cento e um", "mil" (never "um mil"), "um milhão de reais", gender agreement, and where the "e" goes.

## Install

```bash
go get github.com/cryty13/extenso-go
```

The package name is `extenso`. Requires Go 1.21 or later.

## Usage

### Numbers

```go
extenso.Number(100)       // "cem"
extenso.Number(101)       // "cento e um"
extenso.Number(1000)      // "mil"
extenso.Number(1200)      // "mil e duzentos"
extenso.Number(2_000_000) // "dois milhões"
extenso.Number(-5)        // "menos cinco"
```

`Number` takes any `int64`. For larger values, up to 36 digits, use `NumberString` or `BigInt`:

```go
extenso.NumberString("1000000000000000000000") // "um sextilhão", nil
extenso.BigInt(n)                              // n is a *big.Int
```

### Options

| Option | Effect | Example |
|---|---|---|
| `Feminine` | Feminine agreement | `Number(2, Feminine)` → "duas" |
| `Catorze` | "catorze" instead of "quatorze" | `Number(14, Catorze)` → "catorze" |
| `Portugal` | European spelling and long scale | `Number(1_000_000_000, Portugal)` → "mil milhões" |

Options can be passed separately or combined with `|`.

### Ordinals

```go
extenso.Ordinal(1)                     // "primeiro", nil
extenso.Ordinal(23)                    // "vigésimo terceiro", nil
extenso.Ordinal(12, extenso.Feminine)  // "décima segunda", nil
extenso.Ordinal(1000)                  // "milésimo", nil
```

Supports 1 to 999,999. From 2,000 on it uses the formal form, with the multiplier also as an ordinal: `Ordinal(2000)` is "segundo milésimo".

### Money

`Money` takes the amount **in cents** as an integer: R$ 1.234,56 is `123456`.

```go
extenso.Money(100)         // "um real"
extenso.Money(150)         // "um real e cinquenta centavos"
extenso.Money(5)           // "cinco centavos"
extenso.Money(100_000_000) // "um milhão de reais"
```

If the amount is text (from a database, JSON or a decimal type), use `MoneyString`:

```go
extenso.MoneyString("1234,56")     // Brazilian format
extenso.MoneyString("R$ 1.234,56") // with symbol and thousands separator
extenso.MoneyString("1234.56")     // machine format
```

There is no `float64` API, on purpose. In floating point `0.1 + 0.2` is not `0.3`, and one wrong cent in a contract is a real problem.

### Other currencies

```go
extenso.MoneyIn(250, extenso.USD)         // "dois dólares e cinquenta centavos"
extenso.MoneyIn(123456, extenso.ARS)      // "mil duzentos e trinta e quatro pesos e cinquenta e seis centavos"
extenso.MoneyIn(100_000_000, extenso.EUR) // "um milhão de euros"
```

`BRL`, `USD`, `EUR` and `ARS` are built in. For any other currency, define a `Currency`:

```go
libra := extenso.Currency{Singular: "libra", Plural: "libras", Feminine: true, Symbol: "£"}
extenso.MoneyIn(200, libra) // "duas libras"
```

The output is always in Portuguese: `ARS` writes "pesos" the way a Brazilian contract would. It does not produce Spanish or English text.

### Contract format

```go
extenso.Contract(123456)         // "R$ 1.234,56 (mil duzentos e trinta e quatro reais e cinquenta e seis centavos)"
extenso.ContractIn(250, extenso.USD) // "US$ 2,50 (dois dólares e cinquenta centavos)"
```

### Decimals and percentages

```go
extenso.Decimal("3,14")   // "três vírgula quatorze"
extenso.Decimal("0,05")   // "zero vírgula zero cinco"
extenso.Percent("12,5")   // "doze vírgula cinco por cento"
extenso.Percent("2%")     // "dois por cento"
```

### Dates

```go
extenso.Date(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC))
// "quinze de dezembro de dois mil e vinte e seis"
```

Day 1 is written "primeiro", as is customary in Brazil.

### Parsing

```go
extenso.Parse("mil duzentos e trinta e quatro") // 1234, nil
extenso.Parse("duas mil")                       // 2000, nil
extenso.Parse("hum mil")                        // 1000, nil (the spelling used on checks)
extenso.Parse("dois dois")                      // 0, ErrSyntax
```

`Parse` accepts uppercase, missing accents, feminine forms, "catorze", and commas between groups. It reads integers in the short scale, within `int64`, and rejects text that is not a well-formed number.

## Text input formats

Functions that take text (`MoneyString`, `Decimal`, `Percent`) accept:

| Input | Read as |
|---|---|
| `1234,56` | 1234.56 |
| `1.234,56` | 1234.56 |
| `1234.56` | 1234.56 |
| `1,234.56` | 1234.56 |
| `1.234.567` | 1234567 |
| `0.125` | 0.125 |
| `1.234` | **`ErrAmbiguous`** |

A single dot followed by exactly three digits could be a thousands separator or a decimal point. The package returns `ErrAmbiguous` instead of guessing. Write `1.234,00`, `1234` or `1,234`. `NumberString` only takes integers, so there `1.234` is read as 1234.

Errors wrap `ErrSyntax`, `ErrRange` or `ErrAmbiguous`; compare with `errors.Is`.

## Limits

| Function | Range |
|---|---|
| `Number`, `Money`, `Contract` | all of `int64` |
| `NumberString`, `BigInt`, `MoneyString`, `Decimal` | 36 digits (up to 999 decilhões) |
| `Ordinal` | 1 to 999,999 |
| `Parse` | `int64`, short scale only |

## Rules applied

- "cem" for exactly 100, "cento" otherwise: "cento e um".
- "mil", never "um mil".
- "milhão" singular, "milhões" plural, and likewise for larger scales.
- "de" after round millions, billions and so on: "um milhão de reais", but "um milhão e quinhentos mil reais".
- "e" between groups only before the last one, when it is below 100 or a round hundred: "mil e um", "mil e duzentos", "mil duzentos e um".
- No commas between groups.
- Short scale by default (one "bilhão" is 1,000,000,000), as used in Brazil.

## Command line

```bash
go install github.com/cryty13/extenso-go/cmd/extenso@latest

extenso 1234                  # mil duzentos e trinta e quatro
extenso -moeda brl 1234,56    # mil duzentos e trinta e quatro reais e cinquenta e seis centavos
extenso -ordinal -f 3         # terceira
extenso -porcento 12,5        # doze vírgula cinco por cento
extenso -inverso "mil e um"   # 1001
```

Run `extenso -h` for all flags.

## Development

```bash
go test ./...
go test -fuzz FuzzRoundTrip -fuzztime 30s .
go test -bench . .
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
