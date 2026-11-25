# Go Interview Prep

> This file mirrors [Readme.md](Readme.md) section-for-section, in the same order. Read the concept in the Readme, then check yourself here — every section links back to where it came from.

## Cross-compiling

⬅ [Back to Readme](Readme.md#cross-compiling)

**Q: How do you cross-compile a Go binary for Linux from a Windows machine?**
A: Set `GOOS` and `GOARCH` before `go build` — no separate toolchain needed, the Go compiler ships cross-compilation support out of the box:
```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o myapp-linux
```

**Q: Why doesn't Go need a separate cross-compiler toolchain like C/C++ does?**
A: The Go toolchain includes a full backend for every supported `GOOS`/`GOARCH` pair in one binary; it just generates a different target's machine code instead of shelling out to a platform-specific compiler — as long as no `cgo` is involved (cgo needs a real C compiler for the target platform).

## Maps

⬅ [Back to Readme](Readme.md#maps)

**Q: Are maps passed by value or by reference in Go?**
A: By reference — a map variable is a pointer-like header to the underlying hash table, so passing it to a function and mutating it there is visible to the caller.

**Q: What's the difference between `map[string]string{}` and `make(map[string]string)`?**
A: Both allocate and produce a usable, non-nil map; `{}` is a composite literal (can also seed initial key/values), `make` is the built-in allocation call. Either way memory is allocated — a `var m map[string]string` with no initializer is the case to watch for, since that's a `nil` map that panics on write.

**Q: What happens if you write to a `nil` map?**
A: Panic (`assignment to entry in nil map`). Reading from a `nil` map is safe and returns the zero value.

## Methods

⬅ [Back to Readme](Readme.md#methods)

**Q: When should you use a pointer receiver vs. a value receiver?**
A: Pointer receiver when the method mutates the receiver (avoids the "forgot to reassign the returned copy" bug) or the struct is large (avoids copying); value receiver for small, immutable-in-practice types. See [Why you would still choose a pointer receiver](Readme.md#why-you-would-still-choose-a-pointer-receiver).

**Q: Can non-struct types have pointer receivers?**
A: Yes — any named type whose underlying kind isn't itself a pointer or interface can have methods, including types based on `string`, `int`, or slices. See [Pointer receivers work on any named type](Readme.md#pointer-receivers-work-on-any-named-type-not-just-structs).

**Q: Why can't a type whose underlying kind is a pointer or interface be a method receiver?**
A: Go's rule is that a receiver base type's underlying kind must not be `pointer` or `interface` — otherwise automatic addressing/dereferencing between `T` and `*T` becomes ambiguous. See [Method receiver base type restrictions](Readme.md#method-receiver-base-type-restrictions).

**Q: Can you declare the same method name on both `T` and `*T`?**
A: No — a method's identity is `(base type, method name)` only; the receiver kind isn't part of it, so declaring it on both is a compile error. See [Method redeclaration pitfall](Readme.md#method-redeclaration-pitfall).

## Interfaces

⬅ [Back to Readme](Readme.md#interfaces)

**Q: How does Go decide if a type satisfies an interface?**
A: Structurally/implicitly — if the type has methods matching the interface's method set, it satisfies it automatically. No `implements` keyword, no declared relationship.

**Q: How does `fmt.Println` know to call `.String()` on your type?**
A: `fmt` type-asserts every argument against `fmt.Stringer` (and `error`) internally before falling back to default formatting. See [Auto-invocation](Readme.md#auto-invocation-how-fmtprintln-finds-your-method).

**Q: What's the "recursion trap" with `String()` methods?**
A: If `String()` formats a value of its own receiver type with `%s`/`%v` without stripping the interface (e.g. calling `s.String()` on itself instead of converting to the underlying primitive), it recurses infinitely and stack-overflows. See [The recursion trap](Readme.md#the-recursion-trap).

**Q: How do you discover which "hidden" interfaces a standard library function checks for?**
A: Read the package doc (not just the signature), notice small named-interface or `any` parameters, watch for the `<Verb>er` naming convention, or use editor tooling ("Go to Implementations"). See [How to discover "hidden" interfaces](Readme.md#how-to-discover-hidden-interfaces-like-this) for the full table (`Stringer`, `error`, `io.Reader`/`Writer`, `sort.Interface`, etc.).

## Built-in Functions

⬅ [Back to Readme](Readme.md#built-in-functions)

**Q: Are `len`, `make`, `append`, `delete` methods or functions you could implement yourself?**
A: Neither, really — they're predeclared/built-in identifiers the compiler recognizes and rewrites at compile time into runtime calls (e.g. `delete` → `ODELETE` opcode → `mapdelete` in the runtime). You can't add new ones for your own types. See [How the compiler actually executes delete](Readme.md#how-the-compiler-actually-executes-deletem-key).

**Q: How can you tell if something is a real built-in vs. an ordinary function?**
A: No import is ever needed, `go doc builtin <name>` confirms it, you can't take its address (`f := len` fails), and it works across unrelated concrete types with no shared method. See [Recognizing a built-in vs. everything else](Readme.md#recognizing-a-built-in-vs-everything-else).

## Type Conversions

⬅ [Back to Readme](Readme.md#type-conversions)

**Q: Is `T(x)` a function call?**
A: No — it looks like one but is a distinct grammar construct (`ir.OCONV`) checked against a fixed table of legal conversions from the language spec, not a callable value.

**Q: Can a numeric conversion fail at compile time or panic at runtime?**
A: No — numeric conversions never fail, but can silently truncate/lose data (`int8(300)` wraps). Contrast with a failed interface type assertion (`x.(T)` without `, ok`), which does panic.

**Q: Where is the "legal conversions" table actually defined?**
A: Two places — the Go spec in prose, and `cmd/compile/internal/typecheck/subr.go`'s `convertOp` function, which enforces it as a sequence of `if` checks. See [Where the fixed table actually lives](Readme.md#where-the-fixed-table-actually-lives).

## The Four Mechanisms Behind "Automatic" Behavior

⬅ [Back to Readme](Readme.md#the-four-mechanisms-behind-automatic-behavior)

**Q: Name the four ways "automatic" behavior can happen in Go without you writing the call yourself.**
A: Built-in functions (compile-time rewrite), interfaces (runtime type-assertion against a method set), type conversions (fixed spec table), and reflection (runtime inspection via `reflect`, e.g. `encoding/json` reading struct tags). Only interfaces are an extensibility point you hook into.

**Q: Does Go support method overriding like OOP inheritance?**
A: No — there's no inheritance or virtual dispatch on concrete functions; the only place the same call site can behave differently per input is via interfaces (polymorphism), not overriding. See [Go has no method overriding](Readme.md#go-has-no-method-overriding).

## Stack & Heap

⬅ [Back to Readme](Readme.md#stack--heap)

**Q: When does a Go value get moved to the heap instead of the stack?**
A: Whenever escape analysis determines its address needs to outlive the function that created it — most commonly, returning a pointer to a local variable, or a closure capturing a variable by reference. See [Returning pointers](Readme.md#returning-pointers).

**Q: Does Go make you decide stack vs. heap allocation manually (like C)?**
A: No — the compiler's escape analysis decides automatically; you write ordinary code and let it choose.

## Closures

⬅ [Back to Readme](Readme.md#closures)

**Q: Is a variable captured by a closure copied or referenced?**
A: Referenced — the closure holds the actual variable, not a snapshot, so every call sees mutations from prior calls. See the `f()` example returning an incrementing counter in [Closures](Readme.md#closures).

**Q: If you call the same closure-returning function twice, do the two closures share state?**
A: No — each invocation of the outer function creates a fresh set of captured variables; `a := f()` and `b := f()` are independent counters.

**Q: Why does a closure's captured variable end up on the heap?**
A: Because the returned function outlives the outer function's stack frame, escape analysis forces the captured variable onto the heap — same mechanism as returning a pointer. See [Why this ties back to Stack & Heap](Readme.md#why-this-ties-back-to-stack--heap).

## Higher-Order Functions

⬅ [Back to Readme](Readme.md#higher-order-functions)

**Q: What makes a function "higher-order"?**
A: It takes a function as an argument, returns a function, or both — possible because function types are first-class values in Go.

**Q: Is every higher-order function a closure, or vice versa?**
A: No — they answer different questions. A closure requires capturing a variable from an enclosing scope; a higher-order function just requires passing/returning a function value. A function can be higher-order without being a closure (e.g. `add`/`sub` in the Readme's example use only their own parameters). See [Higher-order functions vs. closures](Readme.md#higher-order-functions-vs-closures--not-the-same-thing).

## Errors

⬅ [Back to Readme](Readme.md#errors)

**Q: How does Go handle errors instead of exceptions?**
A: A function that can fail returns an `error` as its last value; the caller must explicitly check `if err != nil` — nothing happens automatically, and skipping the check silently ignores the failure.

**Q: When would you define a custom error type instead of `errors.New`?**
A: When the caller needs to branch on *what* went wrong, not just log a message — a custom type with an `Error() string` method can carry extra fields (e.g. a `Status` code) recoverable via type assertion. See [Custom error types carrying data](Readme.md#custom-error-types-carrying-data).

**Q: What's a sentinel error, and how should you compare against one?**
A: A package-level `error` value (e.g. `os.ErrNotExist`) to compare against. Prefer `errors.Is(err, os.ErrNotExist)` over `==` because `errors.Is` also sees through wrapped errors. See [Sentinel errors](Readme.md#sentinel-errors).

**Q: When should you `panic` instead of returning an `error`?**
A: `panic` is for situations that shouldn't be allowed to continue at all (programmer errors, invariant violations) and unwinds the stack unless `recover` is called; returning an `error` is the idiom for expected, recoverable failures the caller is meant to check. See [panic is not the same as returning an error](Readme.md#panic-is-not-the-same-as-returning-an-error).

## Concurrency

⬅ [Back to Readme](Readme.md#concurrency)

### WaitGroup vs. Channel

**Q: When would you use `sync.WaitGroup` over a channel?**
A: When you only need "block until these N goroutines finish" and no data needs to flow back — WaitGroup is a pure completion counter (`Add`/`Done`/`Wait`), it never carries a value. See [WaitGroup vs. Channel](Readme.md#waitgroup-vs-channel--which-to-use-when).

**Q: When would you use a channel over a WaitGroup?**
A: When a goroutine needs to hand data back (results, errors, progress), when you don't know the count of items up front, or when fanning-in multiple producers / building a pipeline.

**Q: What's the Go proverb about this tradeoff?**
A: "Don't communicate by sharing memory; share memory by communicating."

### Shared-state races

**Q: What's wrong with 5 goroutines all doing `store = append(store, x)` on a shared package-level slice with a WaitGroup coordinating them?**
A: It's an unguarded concurrent write — a data race. `append` isn't atomic, so concurrent writers can lose updates, producing an inconsistent `len(store)` across runs. See [Shared-state races when using WaitGroup](Readme.md#shared-state-races-when-using-waitgroup).

**Q: How do you detect a data race like this in Go?**
A: `go run -race` / `go test -race` (requires `CGO_ENABLED=1` and a real C compiler on PATH, since the race detector uses cgo).

**Q: What are the two ways to fix that race?**
A: Guard the shared slice with a `sync.Mutex` (see Mutexes below), or avoid shared mutable state entirely and send each goroutine's partial result over a channel instead.

### Unbuffered channel deadlocks

**Q: Why does `ch := make(chan int); ch <- 1; fmt.Println(<-ch)` deadlock in the same goroutine?**
A: An unbuffered channel send blocks until another goroutine is receiving from it *at that exact moment* — a synchronous handshake. A single goroutine runs sequentially and can't be both sender and receiver at once, so it blocks on itself forever, and Go detects all goroutines asleep and panics. See [Unbuffered channel deadlocks](Readme.md#unbuffered-channel-deadlocks).

**Q: Does wrapping the send in a plain (non-`go`) function literal fix the deadlock?**
A: No — it's still an inline call on the same goroutine, so it deadlocks identically.

**Q: What are the two fixes?**
A: (1) Put the sender and receiver on different goroutines so the scheduler can pair the blocked send with a blocked receive, or (2) make the channel buffered so the send doesn't need a waiting receiver, up to the buffer's capacity.

### select

**Q: Does a `select` statement run every ready case, or just one?**
A: Just one, once, per `select` invocation — it blocks until at least one case is ready, runs that case's body, and moves on. Any other case that was also ready is simply not taken this time. See [A select statement only ever runs ONE case, once](Readme.md#a-select-statement-only-ever-runs-one-case-once).

**Q: If two cases are ready simultaneously, which one does Go pick?**
A: One at random, deliberately — to prevent one channel from starving another via always-first ordering.

**Q: How do you make a `select` non-blocking?**
A: Add a `default:` case — it runs immediately if no channel is ready yet.

**Q: If I'm downloading from two URLs and just want both results regardless of order, do I need `select`?**
A: No — plain sequential receives (`result1 := <-ch1; result2 := <-ch2`) already give full concurrency since both goroutines race in the background; `select` isn't needed just to avoid losing data (Goal A). See [So what is select actually for?](Readme.md#so-what-is-select-actually-for-worked-example-downloading-from-2-urls).

**Q: When do I actually need `select` for the two-URL case, and what happens to the "loser"?**
A: When you deliberately only want whichever responds first (racing/failover — Goal B). The loser's goroutine is abandoned, still blocked trying to send forever — a goroutine leak unless you use a `context.Context` + `cancel()` to actually stop it.

**Q: How do I process both URLs' results as soon as each lands, instead of picking only one?**
A: Loop the `select` once per expected result (Goal C, fan-in) — e.g. `for i := 0; i < 2; i++ { select { ... } }`.

**Q: What are other common uses of `select` beyond racing two channels?**
A: Timeouts (`select` against `time.After(...)`), and cancellation (`select` against a `context.Done()`/"quit" channel alongside a normal data channel).

### Mutexes

**Q: What does `sync.Mutex` protect against, and how is it different from the channel/WaitGroup approach?**
A: It protects shared mutable state from concurrent unguarded access (the same race as the WaitGroup `store` example) by serializing access with `Lock()`/`Unlock()`, instead of routing the data through a channel. See [Mutexes](Readme.md#mutexes--guarding-shared-state-instead-of-routing-it-through-a-channel).

**Q: What's the difference between `sync.Mutex` and `sync.RWMutex`?**
A: `RWMutex` allows multiple concurrent readers OR one exclusive writer — useful when reads vastly outnumber writes (e.g. a config cache). Plain `Mutex` allows only one goroutine in the critical section at all, reader or writer.

**Q: What happens if you `Unlock()` an already-unlocked mutex, or forget to `Unlock()` at all?**
A: Double-unlock panics. Forgetting to unlock deadlocks every other goroutine waiting on that lock — which is why `defer mu.Unlock()` immediately after `Lock()` is the idiom.

**Q: Is `sync.Mutex` reentrant — can the same goroutine `Lock()` it twice?**
A: No. Go mutexes are not reentrant; a goroutine locking a mutex it already holds deadlocks itself.

**Q: Can you copy a struct that contains a `sync.Mutex`?**
A: No — copying a mutex that's in use is a bug (`go vet` flags it), since the copy and original now guard different, desynchronized lock state. Always pass such structs by pointer, as `mutexes.go`'s `*Store` does.

**Q: What is `sync.Once` and how does it relate to mutexes?**
A: It guarantees a function runs exactly once even under concurrent calls (e.g. singleton initialization) — internally implemented using a mutex/atomic combination, so you don't have to hand-roll double-checked locking.

**Q: Mutex vs. channel — how do you decide?**
A: Shared mutable state that many goroutines read/write (a cache, counter, pool, in-place struct) → mutex. Data streaming/flowing from a producer goroutine to a consumer goroutine (pipeline, fan-in/fan-out) → channel.

**Q: Where does this show up in real production code?**
A: In-memory caches shared across HTTP handlers, request/connection counters and rate limiters, connection pools, hot-reloadable config (reader/writer split via `RWMutex`), and generally any struct passed by pointer and mutated from multiple goroutines.

### Worker Pool

**Q: Is a worker pool fan-out, fan-in, or both?**
A: Both — fan-out is one `jobs` channel distributed across N concurrent workers (Go's scheduler load-balances, no duplicate delivery); fan-in is those N workers' outputs funneled back into one shared `results` channel. See [Worker Pool](Readme.md#worker-pool--combining-fan-out-and-fan-in).

**Q: Workers are launched with `jobs` and `results` already passed in as parameters — why is a separate "enqueue" step still needed?**
A: Passing a channel into a function only hands it a *reference to the pipe*, not any data. Workers spawn first and immediately block on `range jobs` because the channel is empty; the enqueue loop is what actually creates and pushes the job values in. This differs from a single-producer pattern (like `printWithChannelMultipleMessages` in `topics/goroutine/goroutine.go`, which generates its own data and sends it, alone) because here multiple workers share *one* source of work — if each worker generated its own jobs instead, you'd get triplicated work instead of distributed work, and no safe way to decide who closes `jobs`.

**Q: In the worker pool, who closes `jobs` and who closes `results` — and why can't it be the same rule?**
A: `main` closes `jobs` directly, right after its enqueue loop, because `main` is the *only* sender to `jobs` and knows for certain when it's done. `results` is closed by a separate coordinator goroutine (`go func() { wg.Wait(); close(results) }()`), because all 3 workers send into `results` and no single worker can know when the *other two* are finished — only the WaitGroup hitting zero proves that.

**Q: What happens if a worker calls `close(results)` directly instead of using the coordinator goroutine?**
A: Any other worker still executing `results <- job*2` panics with `send on closed channel` — you can't close a channel that other goroutines might still be sending on.

**Q: What happens if `main` forgets to call `close(jobs)` after the enqueue loop?**
A: Each worker's `for job := range jobs` never terminates, even once all jobs are consumed, because `range` only exits when the channel is both closed and empty. Workers leak forever, `wg.Wait()` never returns, `results` never closes, and `main`'s draining loop deadlocks.

**Q: Why is `results` closed by a dedicated extra goroutine instead of just calling `close(results)` in `main` after the enqueue loop?**
A: Because at that point workers are still processing (some sleep before sending), so `results` would close while sends are still in flight, panicking the next worker to send. The coordinator goroutine exists specifically to block on `wg.Wait()` — proving every worker has truly finished — before closing, while running concurrently so `main`'s receive loop isn't stalled waiting for it.

### Pipeline

**Q: In the pipeline (`input → doubleOutput → squareOutput`), does an earlier channel like `input` stay open until the last stage (`squareOutput`) finishes processing everything?**
A: No. Each channel closes independently, right after its *own* producer's send loop finishes — not tied to any downstream stage. `close(input)` runs as soon as the producer goroutine has sent all 5 values; it has no idea whether the doubler or squarer stage has finished with them. See [Pipeline](Readme.md#pipeline--chained-stages-each-closing-its-own-channel-independently).

**Q: So what's the actual order these channels close in?**
A: They cascade forward, one hop at a time: the producer closes `input` first → the doubler's `range input` sees it closed and drained, exits its loop, and closes `doubleOutput` → the squarer's `range doubleOutput` sees that closed and drained, exits, and closes `squareOutput` → `main`'s `range squareOutput` finally exits. `input` is typically already closed well before `main` finishes printing.

**Q: While the doubler stage is still receiving values from `input`, is `input` open or closed at that point?**
A: Open. Closing only happens *after* the producer's send loop has finished sending every value — and because the channel is unbuffered, each send doesn't even return until the doubler has received it. So `close(input)` always happens strictly after the last value was already safely handed off downstream; there's never a moment where `input` closes while a value meant for it is still in flight.

**Q: Why doesn't the pipeline need a coordinator goroutine (`wg.Wait()` + `close()`) the way the Worker Pool does for `results`?**
A: Because every channel in the pipeline has exactly **one** sender — a single stage goroutine. A lone sender can always close its own channel directly the moment its send loop ends, no coordination needed. The Worker Pool's `results` channel needed a coordinator specifically because it has **multiple** senders (3 workers), and no single one of them can know when the others are done. See [Pipeline vs. Worker Pool](Readme.md#pipeline--chained-stages-each-closing-its-own-channel-independently).

**Q: What's the rule of thumb for deciding whether a channel needs a coordinator goroutine to close it safely?**
A: Count the senders. One sender → it closes its own channel directly when done. Multiple senders → use a `sync.WaitGroup` and a dedicated coordinator goroutine (`wg.Wait(); close(ch)`), otherwise one sender closing early will panic another mid-send with `send on closed channel`.
