# Go Lang Practice

**More Clarity at :** https://siddhubn.github.io/Go-Lang-Practice/

Standard-library Go exercises and a small command-line billing demo. The root examples cover Go basics such as slices, maps, structs, interfaces, and pointers. The concurrency examples show goroutines, channels, and `select`.

## Run locally

Install Go and run the source files directly; the repository has no `go.mod`. From the root:

```sh
go run "Concurrency Patterns/primitives.go" "Concurrency Patterns/asynchronous.go"
```

For the billing demo, from the repository root:

```sh
cd "billing app(no gui)"
mkdir -p bills
go run main.go bill.go
```

Enter a bill name. Choose `a` to add items, `t` to set the tip, and `s` to save a breakdown to `bills/<name>.txt`. The demo is terminal-only and does not use a database or payment service.
