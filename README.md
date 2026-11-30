test for upsun production

## Go goroutine demo

A small standalone Go program (standard library only) that demonstrates goroutines: a worker pool, a mutex-guarded shared counter and context cancellation.

Run it:

```sh
go run .
```

Run the tests with the race detector:

```sh
go test -race ./...
```
