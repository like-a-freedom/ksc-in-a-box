## Verification Commands
Run these before considering any task done:
- Format: `gofmt -w .`
- Vet & Lint: `golangci-lint run ./...`
- Test with race detector: `go test -race -count=1 ./...`
- Single test: `go test -race -count=1 -run TestName ./path/to/pkg`

## Error Handling
- Handle every error explicitly; never silently discard with `_` unless documented why.
- Handle an error once: either log it OR wrap and return it (`fmt.Errorf("context: %w", err)`), never both.
- Use `errors.Is` and `errors.As` for error inspection; never compare error strings.
- Do not use `panic` for normal error flow; reserve `panic` only for truly unrecoverable programmer invariants.
- Check type assertions with the comma-ok idiom (`v, ok := x.(T)`).

## Concurrency & Lifecycle
- Pass `context.Context` as the first parameter (`ctx context.Context`) to all I/O, network, and blocking functions; never store `ctx` inside a struct.
- Never fire-and-forget goroutines: every spawned goroutine must have a clear exit condition (context cancellation, closed channel) and be awaited (`sync.WaitGroup` or `errgroup.Group`).
- Never spawn goroutines inside `init()`.
- Prefer channel sizes of 0 (unbuffered) or 1; justify any larger buffer size with a comment.
- Copy slices and maps at API boundaries if the caller or callee might mutate them.

## Interfaces, Types & Structure
- Define small interfaces (1–2 methods) on the consumer side, not the producer side.
- Never pass a pointer to an interface (`*io.Reader`).
- Verify interface compliance at compile time: `var _ MyInterface = (*MyType)(nil)`.
- Design structs so their zero value is valid and usable (e.g., `sync.Mutex`), and use field names when initializing structs.
- Avoid `init()` functions and mutable package-level globals; use explicit dependency injection via constructors (`New...`).
- Avoid embedding types in public structs unless you intentionally want to expose all promoted methods.
- Prefer early returns (`if err != nil { return ... }`) to keep the happy path left-aligned and minimize nesting.

## Testing & Performance
- Write table-driven tests with `t.Run` subtests and `t.Helper()` in test helpers.
- Preallocate slices and maps when capacity is known (`make([]T, 0, n)`).
- Prefer `strconv` over `fmt.Sprintf` in hot paths.
- Use `defer` immediately after acquiring a resource (file, mutex, response body) to guarantee cleanup.
