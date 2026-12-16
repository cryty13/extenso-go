# Como contribuir com a extenso-go

Obrigado por querer ajudar. Issues e pull requests são bem-vindos, em português ou inglês.

[English](CONTRIBUTING.md)

## Como funciona

1. Faça um fork do repositório e crie um branch para a sua mudança.
2. Faça a mudança, com testes.
3. Abra um pull request para a `main`.

Todo pull request roda o CI (`go vet` e os testes) e precisa da aprovação do mantenedor antes do merge. Para qualquer coisa maior que uma correção, abra uma issue antes, para combinarmos o caminho antes de você escrever o código.

## Antes de abrir o pull request

```bash
gofmt -l .          # não pode imprimir nada
go vet ./...
go test -race ./...
```

Se você mexeu em leitura de texto ou na escrita dos números, rode também o fuzz por um tempo:

```bash
go test -fuzz FuzzRoundTrip -fuzztime 30s .
```

## Como é um bom pull request

- **Um assunto por pull request.** Correção e funcionalidade nova vão em PRs separados.
- **Os testes vêm junto com a mudança.** O pacote está com 100% de cobertura; por favor, mantenha.
- **Sem dependências novas.** O pacote usa só a biblioteca padrão, de propósito.
- **Nomes exportados em inglês, comentários de documentação em português**, como no resto do código.
- **Um exemplo para cada função pública nova**, em `example_test.go`. Os exemplos rodam como teste e aparecem na documentação.
- **Nada de `float64` para dinheiro.** O valor entra como inteiro de centavos ou como texto. Um PR que acrescente uma API com `float64` não será aceito.
- **Regra de português precisa de fonte.** Se você mudar a forma como algo é escrito, coloque no PR o link de uma gramática, um dicionário ou um manual de redação oficial. "Soa melhor" não basta, porque muitas vezes as duas formas estão em uso.
- **Casos novos entram nas tabelas de teste**, uma linha cada, perto dos parecidos.

## Como relatar um bug

Abra uma issue com o que você chamou, o que saiu e o que você esperava. Para um problema de escrita, bastam o número e o texto esperado, por exemplo: `Number(1100)` devolveu "mil cem", o esperado era "mil e cem".

## Licença

Ao contribuir, você concorda que a sua contribuição é publicada sob a [licença MIT](LICENSE).
