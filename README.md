# Idiomatic Go — przykłady

Repozytorium na potrzeby projektu "Idiomatyczny Go". Każdy folder to jeden
koncept z planu projektu, zawierający:

- `bad.go` — wersja nieidiomatyczna (antywzorzec)
- `good.go` — wersja idiomatyczna, zgodna z rekomendacjami zespołu Go
- `good_test.go` — testy pokazujące poprawność i/lub różnice między wersjami

## Koncepty

| Folder | Koncept | Główne źródło |
|---|---|---|
| `errors/` | Błędy jako wartości, brak panic do sterowania przepływem | [Effective Go](https://go.dev/doc/effective_go#errors), [Code Review Comments](https://go.dev/wiki/CodeReviewComments#handle-errors) |
| `interfaces/` | Małe interfejsy po stronie konsumenta, "accept interfaces, return structs" | [Effective Go](https://go.dev/doc/effective_go#interfaces), [Go Proverbs](https://go-proverbs.github.io/) |
| `concurrency/` | Komunikacja przez kanały zamiast współdzielonej pamięci | [Go Blog](https://go.dev/blog/codelab-share), [A Tour of Go](https://go.dev/tour/concurrency) |
| `naming/` | MixedCaps, krótkie nazwy w krótkich zakresach | [Effective Go](https://go.dev/doc/effective_go#names), [Code Review Comments](https://go.dev/wiki/CodeReviewComments#mixed-caps) |
| `zerovalue/` | Projektowanie typów z użytecznym zero value | [Effective Go](https://go.dev/doc/effective_go#allocation_new), [A Tour of Go](https://go.dev/tour/basics/12) |
| `earlyreturn/` | Early return zamiast zagnieżdżonych if/else | [Code Review Comments](https://go.dev/wiki/CodeReviewComments#indent-error-flow) |

## Uruchamianie

```bash
go build ./...
go test ./... -v
```

## Status

Etap 1 projektu: zakres i przykłady kodu ustalone, wszystko kompiluje się
i ma testy. Kolejny etap: rozbudowa o mini-projekt praktyczny (serwer HTTP
lub CLI) wykorzystujący wszystkie powyższe zasady razem, oraz checklistę
dobrych praktyk.
