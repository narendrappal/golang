# Go Notes

> 📋 Interview Q&A for every section below lives in [interview_prep.md](interview_prep.md) — each heading here links to its matching questions, and each answer there links back here.

## Cross-compiling

📋 [Interview questions →](interview_prep.md#cross-compiling)

Build for Linux:

```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o myapp-linux
```

Revert back to the default env (Windows):

```powershell
$env:GOOS=""; $env:GOARCH=""
```

## Maps

📋 [Interview questions →](interview_prep.md#maps)

Maps are passed by reference by default.
It requires the memory while declaring maps. 
eg. 
1. maps := map[string]string{} where {} means initialize the empty map but memoery address is allocated.
2. maps := make(map[string]string) where make plays the role of creating the map and assign the memory address.
So, as its pass by reference the value change in the map in any function will reflect to change the actual map value.
## Methods

📋 [Interview questions →](interview_prep.md#methods)

### Why you would still choose a pointer receiver

Even though the "return trick" (returning a modified copy from a value receiver) works, Go developers still prefer pointer receivers (`func (p *Point)`) for two primary reasons:

1. **Performance and memory efficiency** — When you use a value receiver, Go copies the entire struct into the method, and copies it again if you return it. For a tiny struct like `Point` (two integers), this copying is cheap. For a large struct (e.g., containing large arrays, nested structures, or many fields), copying data back and forth degrades performance. A pointer receiver only passes an 8-byte memory address, regardless of how massive the struct is.
2. **Clear API intent (in-place mutation)** — Using a pointer receiver signals to anyone reading your code that the method modifies the object in-place. It prevents bugs where a developer forgets to assign the return value back to the variable.

### When to use a method vs. a function?

Use a method when the action belongs to a specific object or type. Use a function when the action is independent, generic, or operates on multiple different types.

### Pointer receivers work on any named type, not just structs

Pointer receivers aren't struct-specific — any type you define can have one, as long as its underlying type isn't a pointer or interface (see the restriction below). This includes types based on `string`, `int`, slices, maps, anything:

```go
type MyString string

func (ms *MyString) Shout() {
    *ms = MyString(strings.ToUpper(string(*ms)))
}
```

```go
name := MyString("hello world")
name.Shout()
fmt.Println(name) // HELLO WORLD
```

The reason this needs a pointer receiver, and a value receiver wouldn't work: with `func (ms MyString) Shout()`, `ms` inside the method is a copy — you could return a new `MyString`, but you couldn't reach back and change the caller's `name` variable. A pointer receiver lets `*ms = ...` reassign what the caller sees — the same in-place-mutation reasoning as the [struct case above](#why-you-would-still-choose-a-pointer-receiver), just applied to a string-based type instead of a struct.

### Method receiver base type restrictions

Not every type can be a receiver base type. The Go compiler rejects a receiver whenever the base type's own underlying kind is a pointer or an interface — confirmed directly by compiling both:

```go
type SelfString *string

func (s SelfString) Foo() {}
// invalid receiver type SelfString (pointer or interface type)
```

```go
type SelfInterface interface{ Bar() }

func (s SelfInterface) Foo() {}
// invalid receiver type SelfInterface (pointer or interface type)
```

Both fail with the *same* compiler error, because it's one rule, not two: the receiver base type's underlying kind must not be `pointer` or `interface`. It doesn't matter whether the receiver is written as `T` or `*T` — if `T` itself already denotes "pointer to X" or "a set of methods," Go has nowhere sensible to put the method, since automatic addressing/dereferencing between `T` and `*T` would become ambiguous. Every other underlying kind — `string`, numeric types, slices, maps, structs, funcs, channels — is fair game, which is exactly why `MyString` and `SName` (both based on `string`) work fine above.

## Interfaces

📋 [Interview questions →](interview_prep.md#interfaces)

Go interfaces are **implicit / structural** — there's no `implements` keyword. Any type that happens to have a method matching the interface's signature satisfies it automatically, with no declaration linking the two.

```go
type Employee struct {
    ID   int
    Name string
}

// Satisfies fmt.Stringer: interface{ String() string }
func (e Employee) String() string {
    return fmt.Sprintf("Employee ID: %d and Employee Name: %q", e.ID, e.Name)
}
```

### Auto-invocation: how `fmt.Println` "finds" your method

`fmt.Stringer` (`String() string`) and the built-in `error` (`Error() string`) are the two interfaces `fmt` checks for automatically. Before falling back to default formatting, `Print`/`Println`/`Printf("%v"/"%s", ...)` do roughly:

```go
if v, ok := arg.(error); ok { return v.Error() }
if v, ok := arg.(fmt.Stringer); ok { return v.String() }
```

So `fmt.Println(employee)` calls `employee.String()` for you — nothing about the call site mentions `Stringer` at all. Pointers get this for free too: `*Employee` automatically includes all of `Employee`'s value-receiver methods in its method set.

Same mechanism for errors — a type is usable as `error` purely by having `Error() string`:

```go
type StatusErr struct {
    Status  Status
    Message string
}

func (statusErr StatusErr) Error() string {
    return statusErr.Message
}
```

`err != nil`, `fmt.Println(err)`, and `err.Error()` all work the moment that one method exists — no registration, no import beyond the method's own dependencies.

### The recursion trap

Because `%s`/`%v` check **every** operand for `Stringer`, a `String()` method that formats a value of its *own* receiver type without stripping the interface will recurse forever:

```go
// BUG: s.String() inside String() calls itself — stack overflow
func (s SName) String() string {
    return fmt.Sprintf("Name is %s", s.String())
}

// FIX: convert to the underlying primitive first
func (s SName) String() string {
    return fmt.Sprintf("Name is %s", string(s))
}
```

Calling into a **different** type's `String()` (e.g. `Student.String()` formatting a field of type `SName`) is fine and terminates normally — the danger is only when a method's own receiver type reappears inside its own formatting call.

### How to discover "hidden" interfaces like this

1. **Read the package doc, not just the function signature** — `go doc <pkg>` (e.g. `go doc fmt`) documents these hook interfaces in prose.
2. **Notice the parameter type** — when a function takes `interface{}`/`any` or a small (1–3 method) named interface, assume it type-asserts your value against known interfaces internally.
3. **Naming convention** — single-method hook interfaces are almost always named `<Verb>er`: `Stringer`, `Reader`, `Writer`, `Closer`, `Marshaler`, `Handler`.
4. **Editor tooling** — gopls' "Go to Implementations" shows what a type satisfies.

Common ones worth recognizing on sight:

| Interface | Method(s) | Triggers when |
|---|---|---|
| `error` | `Error() string` | anywhere an error is returned/printed |
| `fmt.Stringer` | `String() string` | `%v`, `Println`, string concatenation via fmt |
| `fmt.GoStringer` | `GoString() string` | `%#v` |
| `encoding.TextMarshaler`/`Unmarshaler` | `MarshalText`/`UnmarshalText` | `encoding/json`, `encoding/xml`, `flag` |
| `json.Marshaler`/`Unmarshaler` | `MarshalJSON`/`UnmarshalJSON` | `encoding/json` |
| `sort.Interface` | `Len`, `Less`, `Swap` | `sort.Sort` |
| `io.Reader`/`io.Writer`/`io.Closer` | `Read`/`Write`/`Close` | `io`, `bufio`, `net`, `os` |
| `http.Handler` | `ServeHTTP` | `net/http` |
| `sql.Scanner` / `driver.Valuer` | `Scan`/`Value` | `database/sql` |

### Method redeclaration pitfall

A method's identity is `(base type, method name)` only — the receiver kind (`T` vs `*T`) is **not** part of that identity, so you cannot declare the same method name on both `T` and `*T`:

```go
func (m *Movie) GetDetail() string { ... }
func (m Movie) GetDetail() string  { ... } // compile error: already declared
```

If this were allowed, `movie.GetDetail()` on an addressable `Movie` value would be ambiguous, since Go auto-takes the address for pointer-receiver calls. Pick one receiver kind per method name — prefer pointer receivers per the [Methods](#methods) notes above, unless the type is tiny and never mutated.

## Built-in Functions

📋 [Interview questions →](interview_prep.md#built-in-functions)

`delete`, `len`, `make`, etc. are **not** interfaces and need no method. They're Go's small, fixed set of *predeclared* functions, documented in the `builtin` pseudo-package purely for `go doc`'s benefit — `builtin.go` itself says "these items are not actually in package builtin," i.e. there's no real function body to find; the compiler special-cases each one.

| Function | Works on | What it does |
|---|---|---|
| `len(v)` | array, slice, map, string, channel | element/byte count |
| `cap(v)` | array, slice, channel | capacity |
| `make(T, ...)` | slice, map, chan **only** | allocate + initialize |
| `new(T)` | any type | allocate zero value, return pointer |
| `append(s, ...)` | slice | grow a slice |
| `copy(dst, src)` | slice | copy elements between slices |
| `delete(m, k)` | map | remove a key |
| `clear(t)` | slice or map | wipe to zero-length / empty |
| `close(c)` | channel | close for sending |
| `panic(v)` / `recover()` | any | error/unwind control flow |
| `min(...)` / `max(...)` | ordered types | comparison (Go 1.21+) |
| `print` / `println` | any | low-level debug output, bypasses `fmt` |

### How the compiler actually executes `delete(m, key)`

Traced through the real Go source (`cmd/compile`, `runtime`):

1. **Universe scope maps the identifier to an opcode** — `typecheck/universe.go`: `{"delete", ir.ODELETE}`. The compiler doesn't resolve `delete` as a symbol lookup; it recognizes the bare name and assigns it an internal opcode, same as `len` → `OLEN`, `append` → `OAPPEND`.
2. **The compiler rewrites the call** — `walk/builtin.go`, `walkDelete`: picks a specialized variant (`mapdelete`, `mapdelete_faststr`, `mapdelete_fast32`, `mapdelete_fast64`) based on the map's key type, then rewrites your source-level call into a call to that real function.
3. **The real implementation lives in the runtime** — `runtime/map_noswiss.go`, `func mapdelete(t *maptype, h *hmap, key unsafe.Pointer)` — ordinary (if low-level) Go code that hashes the key, finds the bucket, and clears the slot.

So `delete(sampleMap3, "testkey")` never triggers a method call at all — it's a source-to-source rewrite performed entirely at compile time.

### Recognizing a built-in vs. everything else

- **No import, ever** — built-ins live in the universe scope, available in every file with zero `import`.
- **`go doc builtin <name>`** confirms it — if it says `package builtin`, it's one of these.
- **Can't take its address** — `f := len` fails to compile; real functions/methods can do this.
- **Works across unrelated concrete types with no shared method** — `len` works on strings, maps, slices, arrays, channels; that breadth is only possible via compiler special-casing, not method dispatch.

## Type Conversions

📋 [Interview questions →](interview_prep.md#type-conversions)

`T(x)` looks exactly like a function call but is a distinct grammar construct (`ir.OCONV` in the compiler) — there's no function named `string` or `int` that you're calling. The compiler checks the conversion against a **fixed table** of legal conversions from the language spec; you cannot add new ones for your own types the way you can implement an interface.

A conversion `T(x)` is legal when:

| Rule | Example |
|---|---|
| `x`'s type and `T` have identical underlying types | `type Celsius float64; Celsius(37.5)` |
| Both are unnamed pointer types with identical base types | `(*T1)(p)` when `T1`, `T2` share a base type |
| Both are numeric types (int ⇄ float ⇄ complex, widening or narrowing) | `int(3.9)` → `3` (truncates), `float64(3)` → `3.0` |
| `string` ⇄ integer type (treats the int as a single Unicode code point) | `string(65)` → `"A"` |
| `string` ⇄ `[]byte` | `[]byte("hi")`, `string(b)` |
| `string` ⇄ `[]rune` | `[]rune("hi")`, `string(r)` |
| Interface ⇄ concrete type, if the concrete type implements the interface (this is really an assertion, `x.(T)`, not a conversion, but shows up in the same spot in code) | `var s fmt.Stringer = employee` |
| Unsafe pointer conversions (`unsafe.Pointer`) | escape hatch outside the normal rules — rarely needed |

Numeric conversions never fail at compile time but can silently lose data (`int8(300)` wraps); there's no runtime panic the way there is for a failed interface type assertion (`x.(T)` without the `, ok` form panics if `x` doesn't hold a `T`).

### Where the fixed table actually lives

Two places, not one:

1. **The spec, in prose** — [Go Language Specification § Conversions](https://go.dev/ref/spec#Conversions). This is the authoritative, human-readable table.
2. **The compiler, in code** — `cmd/compile/internal/typecheck/subr.go:367`, function `convertOp(srcConstant bool, src, dst *types.Type) (ir.Op, string)`. It's a literal sequence of `if` checks, each comment-numbered to match the spec's own rule numbers (assignability → identical underlying types → unnamed pointer types → numeric ⇄ numeric → complex ⇄ complex → int ⇄ string → `[]byte`/`[]rune` ⇄ `string`, ...). If nothing matches, it falls through to `ir.OXXX` and the conversion is rejected at compile time.

Same pattern as `delete` in [Built-in Functions](#built-in-functions): the spec says what's legal, one compiler function is where that gets enforced — there's no runtime dispatch and nothing to hook into for your own types.

## The Four Mechanisms Behind "Automatic" Behavior

📋 [Interview questions →](interview_prep.md#the-four-mechanisms-behind-automatic-behavior)

A recurring question while learning Go: *"I didn't write a method for this — how does it work?"* Everything "automatic" in Go falls into one of four buckets, and telling them apart resolves most of that confusion:

| Mechanism | How it works | Examples | Recognize it by |
|---|---|---|---|
| **Built-in functions** | Compiler recognizes the identifier, rewrites the call into a runtime call at compile time | `len`, `make`, `append`, `delete`, `close`, `panic` | No import; can't take its address |
| **Interfaces** | You write a method with a matching signature; a consumer type-asserts against the interface at runtime | `fmt.Stringer`, `error`, `sort.Interface`, `io.Reader` | Consumer takes `any`/a small named interface as a parameter |
| **Type conversions** | Looks like a call, but is a separate grammar construct checked against a fixed spec table | `string(b)`, `int(f)`, `[]byte(s)` | The "function name" is a type name, not a func value |
| **Reflection** | Ordinary library code inspects your type/struct at *runtime* via `reflect` | `encoding/json` reading struct tags (`` `json:"name"` ``) | Behavior driven by struct tags/field names, not methods; noticeably slower than the other three |

Only **interfaces** are an extensibility point you hook into by writing a method. Built-ins and conversions are a fixed, closed set you can't extend for your own types. Reflection isn't compiler magic at all — it's regular (if slow) runtime code you could read and replicate yourself.

### Common confusion: not every call is one of the four mechanisms

The four mechanisms explain cases where **you didn't write the call yourself**, yet something still happens automatically. A plain function call doesn't need explaining that way, because you *are* the one invoking it. Take this line:

```go
upperStr := strings.ToUpper(string(p))
```

- `string(p)` — a **type conversion** (mechanism #3, `[]byte` → `string`).
- `strings.ToUpper(...)` — an ordinary, explicit function call to a function named right there at the call site. Not a built-in, not an interface, not reflection — just a normal function, no different in kind from one you'd write yourself.

Contrast with the genuinely automatic case a few lines away in the same file:

```go
fmt.Fprint(st, st.Name) // never calls st.Write(...) directly
```

`fmt.Fprint` takes an `io.Writer` parameter and calls `w.Write(p)` internally; because `*Student` has a matching `Write([]byte) (int, error)` method, `st` satisfies `io.Writer` and gets invoked without the call site ever naming `Write`. **That's** mechanism #2.

Rule of thumb: if you wrote the call yourself, it's not one of the four mechanisms — it's just code.

### Go has no method overriding

There is no inheritance, subclassing, or virtual dispatch on concrete functions in Go. `strings.ToUpper` is one fixed function compiled into the `strings` package — nothing outside that package can change what it does. "I want `ToUpper` to behave differently" always means **write your own function**, not override the existing one:

```go
func WeirdCase(s string) string {
    result := make([]byte, len(s))
    for i := range s {
        if i%2 == 0 {
            result[i] = byte(unicode.ToUpper(rune(s[i])))
        } else {
            result[i] = byte(unicode.ToLower(rune(s[i])))
        }
    }
    return string(result)
}
```

The *only* place in Go where the same call site can produce different behavior depending on what's passed in is **interfaces** (mechanism #2) — that's not overriding an existing function, it's a brand-new method that a generic consumer calls polymorphically. If you want `WeirdCase` to read like a method (`name.WeirdCase()`) instead of a free function, attach it to your own named type — see [Pointer receivers work on any named type](#pointer-receivers-work-on-any-named-type-not-just-structs) above.

## Stack & Heap

📋 [Interview questions →](interview_prep.md#stack--heap)

- A function's local variables stay on the stack.
- Passing a pointer (without returning it) also stays on the stack.

### Returning pointers

Returning a pointer causes it to escape to the heap:

```go
func main() {
    n := answer()
    fmt.Println(*n / 2)
}

func answer() *int {
    x := 42
    return &x
}
```

`answer()` returns `*int`, the address of the local variable `x`. Once returned, `main` operates on `n`, which holds that address. If `x` were stored on the stack, it would be freed for GC once `answer()` returned — but `main` still needs its value. Hence, returning a pointer forces it onto the **heap**.

Go prefers the stack, but falls back to the heap whenever a value's address needs to outlive the function that created it (escape analysis).

## Closures

📋 [Interview questions →](interview_prep.md#closures)

A closure is a function value bundled with references to the variables it uses from the scope where it was defined — it keeps those variables alive and accessible even after that outer scope has returned. Think of it as the function carrying a backpack of references to its surrounding variables.

```go
func f() func(a int) int {
    i := 0
    return func(a int) int {
        i += 10
        return i + a
    }
}

func main() {
    a := f()
    b := f()
    println(a(1))  // 11
    println(b(1))  // 11
    println(a(1))  // 21
    println(b(10)) // 30
    println(a(1))  // 31
}
```

Two things to internalize:

1. **Capture is by reference, not by value.** The inner function doesn't get a copy of `i` at creation time — it holds onto the actual variable. Every call mutates the same `i`, and the next call sees the updated value. That's why `a(1)` called twice gives `11` then `21`, not `11` twice.
2. **Each execution of the outer function creates a new closure with its own captured variables.** `a := f()` and `b := f()` each run `f()` once, so each gets a *separate* `i` (call them `i_a` and `i_b`). `a` and `b` never share state — that's why `b(10)` (`20+10=30`) doesn't affect what `a(1)` returns next (`30+1=31`).

### Why this ties back to Stack & Heap

Normally, `i` would die the moment `f()` returns — its stack frame is gone. But because the returned function references `i`, the compiler's escape analysis detects that `i`'s lifetime must outlive `f()`, so `i` is moved to the **heap** instead of the stack (see [Stack & Heap](#stack--heap) above). This is the same escape mechanism as returning a pointer — the trigger here is a variable being captured by a closure instead of its address being returned directly.

## Higher-Order Functions

📋 [Interview questions →](interview_prep.md#higher-order-functions)

A higher-order function is any function that **takes a function as an argument, returns a function, or both**. This works in Go because function types are first-class values — a function can be stored in a variable, passed as a parameter, returned from another function, or stored in a struct/slice/map, exactly like an `int` or `string` can.

```go
func getAddSubtract() (func(int, int) int, func(int, int) int) {
    add := func(x, y int) int {
        return x + y
    }
    sub := func(x, y int) int {
        return x - y
    }
    return add, sub
}

func print(x, y int, sum func(int, int) int, diff func(int, int) int) {
    fmt.Printf("Sum is %v\n", sum(x, y))
    fmt.Printf("Diff is %v\n", diff(x, y))
}

func main() {
    add, subs := getAddSubtract()
    print(10, 5, add, subs)
}
```

This example shows both directions at once:

- **`getAddSubtract` returns functions** — its return type is literally `(func(int, int) int, func(int, int) int)`. It builds `add` and `sub` as local function values and hands them back to the caller.
- **`print` accepts functions as parameters** — `sum` and `diff` are ordinary parameters whose type happens to be a function signature (`func(int, int) int`). Inside `print`, calling `sum(x, y)` is no different from calling any other function value.

### Higher-order functions vs. closures — not the same thing

These two ideas get blurred together because they often show up in the same code, but they answer different questions:

| | Question it answers | Requires captured state? |
|---|---|---|
| **Higher-order function** | Can a function be passed around like a value? | No |
| **Closure** | Does a function reference a variable from its enclosing scope? | Yes |

`add` and `sub` above are **not closures** — they only use their own parameters (`x`, `y`), and reference nothing from `getAddSubtract`'s scope. They're just ordinary function values that happen to be returned, which is what makes `getAddSubtract` higher-order. Compare with the [Closures](#closures) section above, where the returned function captures `i` from its enclosing scope — that example is both higher-order (a function returning a function) *and* a closure (the returned function captures outer state). Every closure is built via a higher-order function (you need to return/pass the function somehow), but not every higher-order function creates a closure.

## Errors

📋 [Interview questions →](interview_prep.md#errors)

Go has no exceptions — a function that can fail returns an `error` as its last result, and the caller checks it explicitly with `if err != nil`. Nothing happens automatically; skipping the check just means silently ignoring the failure.

### Plain errors: `errors.New`

```go
func calculateRemainderAndMod(numerator, denominator int) (int, int, error) {
    if denominator == 0 {
        return 0, 0, errors.New("devide by 0")
    }
    return numerator / denominator, numerator % denominator, nil
}
```

`errors.New(msg)` builds the simplest possible error — just a message wrapped so it satisfies `error` (`Error() string`, see [Interfaces](#interfaces)). Fine when the caller only needs to log or print the failure and has no reason to branch on *which* error occurred.

### Custom error types carrying data

When the caller needs to react differently depending on *what* went wrong, a plain string isn't enough. Define your own type with an `Error() string` method and give it extra fields:

```go
type Status int

const (
    InvalidLogin Status = iota + 1
    NotFound
)

type StatusErr struct {
    Status  Status
    Message string
}

func (statusErr StatusErr) Error() string {
    return statusErr.Message
}

func LoginAndGetData(uid, pwd string) ([]byte, error) {
    token, err := login(uid, pwd)
    if err != nil {
        return nil, StatusErr{
            Status:  InvalidLogin,
            Message: fmt.Sprintf("Wrong creds for user: %v & password: %v\n", uid, pwd),
        }
    }
    // ...
}
```

The caller recovers the extra `Status` field with a type assertion and branches on it:

```go
if statusErr, ok := err.(StatusErr); ok {
    switch statusErr.Status {
    case InvalidLogin:
        fmt.Println("Invalid login")
    case NotFound:
        fmt.Println("file not found")
    }
}
```

This relies on the same `error`-satisfaction mechanism already covered in [Interfaces](#interfaces) — `StatusErr` is usable as `error` purely because it has `Error() string`. What's new here is *why* you'd bother with a custom type instead of `errors.New`: the interface value can still be type-asserted back to the concrete type to reach its extra fields.

### Sentinel errors

Some packages expose ready-made error *values* to compare against, instead of making you parse an error message:

```go
return nil, os.ErrNotExist
```

`os.ErrNotExist` is just a package-level variable of type `error`. Comparing directly (`err == os.ErrNotExist`) or, preferably, with `errors.Is(err, os.ErrNotExist)` (which also sees through wrapped errors) tells you *which* known failure occurred without a custom type.

### `panic` is not the same as returning an error

```go
type Student struct {
    ID   int
    Name string
}

func (s Student) Error() string {
    return fmt.Sprintf("Error due to negative id: %v\n", s.ID)
}

func validate(student Student) {
    if student.ID < 0 {
        panic(student)
    }
}
```

`Student` satisfies `error` too (it has `Error() string`), but here it's never returned — it's *panicked*. Returning an `error` is the idiom for expected, recoverable failures the caller is meant to check; `panic` is for situations that shouldn't be allowed to continue at all, and unwinds the call stack unless something up the chain calls `recover`. The panicked value happening to implement `error` is incidental — `panic` accepts `any` — but it's why Go's default crash output can print a readable message via `.Error()` instead of a raw struct dump, the same auto-invocation idea as [Stringer](#auto-invocation-how-fmtprintln-finds-your-method) applied at crash time.

## Concurrency

📋 [Interview questions →](interview_prep.md#concurrency)

### WaitGroup vs. Channel — which to use when

Both answer "how does `main` know a goroutine is finished?", but they solve different problems.

**`sync.WaitGroup`** is a counter — it only signals *completion*, never carries a value:

```go
// topics/concurrency/goroutine/gorouting.go
func print(data string, index int, wg *sync.WaitGroup) {
    defer wg.Done()
    // ... work, side effects on shared state ...
}

func main() {
    var wg sync.WaitGroup
    for i := range 5 {
        wg.Add(1)
        go print("hi", i, &wg)
    }
    wg.Wait() // blocks until the counter hits zero
}
```

`Add(1)` before launching, `Done()` when a goroutine finishes, `Wait()` blocks until the count reaches zero. The goroutines here don't hand anything back to `main` — they mutate a shared package-level `store` slice as a side effect.

**`chan`** is a typed conduit — it synchronizes *and* transfers data:

```go
// topics/goroutine/mygoroutine.go
func printMultipleMsgWithChannel(message string, channel chan string) {
    for i := range 5 {
        channel <- fmt.Sprintf("%s, %d", message, i)
    }
    close(channel)
}

// receiver drains until closed:
for {
    msg, open := <-channel
    if !open {
        break
    }
    fmt.Println(msg)
}
```

The sender pushes actual values; the receiver blocks until one arrives. `close()` + the `, open` form lets a consumer drain a stream of unknown length without needing a count up front.

| Use **WaitGroup** when... | Use **Channel** when... |
|---|---|
| You just need "block until these N goroutines are done" | You need to move data (results, errors, progress) between goroutines |
| Goroutines communicate via shared memory/side effects | You don't know in advance how many items will arrive |
| No result needs to flow back to the caller | You want to fan-in multiple producers into one consumer, or build a pipeline |

Go proverb: *"Don't communicate by sharing memory; share memory by communicating."* If a goroutine has something to hand back, reach for a channel; if you only care that it's finished, WaitGroup is simpler and cheaper. They're often combined — a helper goroutine does `wg.Wait(); close(channel)` so a consumer's range loop terminates cleanly once every producer is done.

### Shared-state races when using WaitGroup

Because WaitGroup doesn't route data through a channel, it's easy to reach for a shared variable instead — and easy to forget that concurrent writes to it are a data race. In `gorouting.go`, all 5 goroutines append to the same package-level `store` slice with no mutex:

```go
var store []int

func busyWork(iterCount int) {
    for i := range iterCount {
        for j := range iterCount {
            store = append(store, int(res[0])) // unguarded concurrent write
        }
    }
}
```

`go run -race` would catch this (requires cgo — needs a real C compiler like mingw-w64/gcc on PATH plus `CGO_ENABLED=1`, which isn't set up on this machine yet). Without `-race`, the symptom is `len(store)` being inconsistent/wrong across runs due to lost updates. Fix: either guard the append with a `sync.Mutex`, or avoid shared mutable state entirely and send each goroutine's partial result over a channel instead — which is exactly the channel-over-shared-memory tradeoff from the table above.

### Unbuffered channel deadlocks

```go
// topics/concurrency/channels/channels.go
ch := make(chan int) // unbuffered — zero capacity

ch <- 1            // blocks here...
fmt.Println(<-ch)  // ...waiting for a receiver that can never run
```

Output:

```
fatal error: all goroutines are asleep - deadlock!
```

**Why:** `make(chan int)` with no capacity is *unbuffered* — a send doesn't drop a value and move on, it blocks until some other goroutine is receiving from that channel at that exact moment (a synchronous handshake). Here, the only receiver is the very next line — but a goroutine runs sequentially, it can't pause mid-statement to jump ahead and become the receiver, then come back. So `main` blocks on the send forever, waiting for itself. Go detects that *every* goroutine in the program is asleep and panics instead of hanging silently.

Wrapping the send in a plain (non-`go`) function literal doesn't help either — it's still just an inline call on the same goroutine:

```go
func() {
    ch <- 1 // Sender — still the same goroutine, still deadlocks
}()
fmt.Println(<-ch) // Receiver
```

**Fix 1 — put sender and receiver on different goroutines**, so the scheduler can pair up the blocked send with a blocked receive:

```go
go func() {
    fmt.Println(<-ch) // Receiver, its own goroutine
}()
func() {
    ch <- 1 // Sender, main goroutine
}()
```

**Fix 2 — make the channel buffered**, so the send doesn't need a waiting receiver at all (it just fills the buffer and returns immediately as long as there's room):

```go
ch := make(chan int, 1)
ch <- 1            // doesn't block — buffer has room
fmt.Println(<-ch)  // reads it back
```

**Rule of thumb:** an unbuffered channel always needs a sender and a receiver active *concurrently in different goroutines* — one goroutine alone can never satisfy both sides of the handshake. A buffered channel relaxes this up to its capacity.

### `select` — waiting on multiple channels at once

```go
// topics/concurrency/selects/selects.go
func g1(ch chan int) { ch <- 1 }
func g2(ch chan int) { ch <- 3 }

func main() {
    ch1 := make(chan int)
    ch2 := make(chan int)
    go g1(ch1)
    go g2(ch2)

    select {
    case v1 := <-ch1:
        println(v1)
    case v2 := <-ch2:
        println(v2)
    }
}
```

**The problem it solves:** two independent goroutines are each about to send on their own channel, but you don't know — and can't control — which one will be ready first. Reading `ch1` then `ch2` sequentially would block on whichever channel happens to be checked first, even if the *other* one already has data waiting.

**How `select` behaves:**

- It evaluates all `case`s' channel operations at once and blocks until **at least one** is ready to proceed (a send that can complete, or a receive that has a value).
- The moment one case's channel becomes ready, that case's body runs — the others are simply not taken this time.
- If **multiple** cases are ready simultaneously, Go picks one **at random** (deliberately, to prevent one channel from starving another via always-first ordering).
- Add a `default:` case to make it non-blocking — if no channel is ready yet, `default` runs immediately instead of waiting.

In the example, `g1` and `g2` race to send on `ch1`/`ch2` respectively; `select` unblocks as soon as either send lands, prints that value, and moves on — it never needs to know or care which goroutine "won."

### A `select` statement only ever runs ONE case, once

This trips people up: a single `select{...}` is "block until one case is ready, run that one case, then fall through" — not "eventually handle every case." In the example above, whichever of `ch1`/`ch2` isn't picked is simply abandoned for that statement; its sender (`g1` or `g2`) stays blocked forever, since nothing ever receives from it again. That's a **goroutine leak** — harmless here only because `main` exits right after.

If you need to react to every channel, you have to run `select` again — typically in a loop (see Goal C below).

### So what is `select` actually for? (worked example: downloading from 2 URLs)

The "does the other one always fail?" worry usually comes from conflating three different goals that need different code:

**Goal A — I need results from BOTH, no matter the order.** You don't need `select` at all. Just receive from each channel; the two downloads already run concurrently in the background regardless of which you read first, so total time is `max(download1, download2)`, not the sum:

```go
ch1, ch2 := make(chan string), make(chan string)
go func() { ch1 <- download(url1) }()
go func() { ch2 <- download(url2) }()

result1 := <-ch1 // both goroutines are already racing in the background
result2 := <-ch2 // this doesn't wait "extra" — download2 finished while you read ch1
```

**Goal B — I only want whichever responds FIRST (racing/failover), and deliberately don't care about the other.** This is what a single `select` is for — the "loser" being abandoned is intentional, not a bug:

```go
select {
case r := <-ch1:
    fmt.Println("url1 won:", r)
case r := <-ch2:
    fmt.Println("url2 won:", r)
}
// the loser's goroutine is still downloading and blocked forever trying to send —
// use a context.Context + cancel() to actually stop it instead of wasting the work
```

**Goal C — I need both, but want to process each as soon as it lands (fan-in).** Loop the `select` once per expected result:

```go
for i := 0; i < 2; i++ {
    select {
    case r := <-ch1:
        fmt.Println("url1 done:", r)
    case r := <-ch2:
        fmt.Println("url2 done:", r)
    }
}
```

**Rule of thumb:** reach for `select` only when you genuinely don't know — or don't care — which of several channels will be ready next, and want to act on whichever wins without blocking on a specific one first (Goal B), or to react incrementally as results trickle in (Goal C, loop it). If you unconditionally need every channel's value, plain sequential receives (Goal A) already give you full concurrency for free — `select` isn't required just to avoid losing data. Other common uses: timeouts (`select` against `time.After(...)`) and cancellation (`select` against a `context.Done()`/"quit" channel alongside your normal data channel).

### Mutexes — guarding shared state instead of routing it through a channel

`sync.Mutex` fixes the exact same data race as the [WaitGroup shared-state example](#shared-state-races-when-using-waitgroup) above, but via locking instead of channels:

```go
// topics/concurrency/mutexes/mutexes.go
type Store struct {
    data   []int
    mutext sync.Mutex
}

func (s *Store) Append(input ...int) {
    s.mutext.Lock()
    defer s.mutext.Unlock()
    s.data = append(s.data, input...)
}
```

Every goroutine calls `store.Append(...)` instead of mutating `store` directly; `Lock()`/`Unlock()` (via `defer`, so it releases even on panic) ensures only one goroutine executes the critical section (the `append`) at a time — the rest queue up and wait their turn.

**Mutex vs. channel, revisited:** this is the same shared-memory-vs-communicating tradeoff from the [WaitGroup vs. Channel](#waitgroup-vs-channel--which-to-use-when) table, just resolved the other way. Use a mutex when multiple goroutines need to read/write the *same* piece of state and there's no natural "hand-off" of data between them — a counter, a cache, a shared slice/map. Use a channel when data is *flowing* from one goroutine to another (pipeline/producer-consumer).

**Where this shows up in production:**

- In-memory caches/maps shared across request handlers (`sync.RWMutex` so concurrent reads don't block each other, only writes)
- Metrics/counters (in-flight request counts, rate limiters)
- Connection/resource pools tracking availability
- Hot-reloadable config (background reloader takes `Lock()`, readers take `RLock()`)
- Any struct passed around by pointer and mutated from multiple goroutines — this is the common case, and is exactly the `gorouting.go` → `mutexes.go` fix above

**Rule of thumb:** shared mutable state that many goroutines read/write → mutex. Data streaming from producer to consumer → channel.

### Worker Pool — combining fan-out and fan-in

```go
// topics/concurrency/deep/a_1_workepool/myworkerpool.go
func myworker(workerid int, jobs <-chan int, result chan<- int) {
    for job := range jobs {
        result <- job * 2
    }
}

func main() {
    myjobs := make(chan int, mynumjobs)
    myresults := make(chan int, mynumjobs)
    var myWg sync.WaitGroup

    for i := range myWorkers {
        myWg.Add(1)
        go func(workerId int) {
            defer myWg.Done()
            myworker(workerId, myjobs, myresults)
        }(i)
    }

    for i := range mynumjobs {
        myjobs <- i
    }
    close(myjobs) // main is the ONLY sender to myjobs — safe to close here

    go func() {
        myWg.Wait()
        close(myresults) // coordinator: only closes once every worker has stopped sending
    }()

    for {
        res, open := <-myresults
        if !open {
            break
        }
        fmt.Println(res)
    }
}
```

This is **fan-out** (one `myjobs` channel distributed across N concurrent workers — Go's scheduler load-balances, no duplicate delivery) combined with **fan-in** (N workers' outputs funneled back into one `myresults` channel).

**Why the enqueue step exists:** passing `myjobs` into `myworker(...)` only hands the goroutine a reference to the channel — it doesn't put data on it. Workers spawn first and just block on `range jobs` because it's empty; the separate enqueue loop is what actually produces the 10 job values and pushes them in. This split matters because `myjobs` is a **single shared source of work distributed to multiple consumers** — if each worker generated its own jobs instead (mirroring a single-producer pattern like `printWithChannelMultipleMessages` in `topics/goroutine/goroutine.go`), you'd get triplicated work instead of distributed work, and multiple workers would race to close `myjobs` themselves.

**Four golden rules for the two channels:**

1. **The sender closes the channel** — whoever pushes data in is responsible for calling `close`.
2. **Workers `range` until the channel dies** — `for job := range jobs` is the idiomatic consumer; it exits automatically once the channel is closed *and* drained.
3. **Never let workers close the output channel** — with 3 workers all writing to `myresults`, if one calls `close(myresults)` early, the other two panic on their next send (`send on closed channel`).
4. **Use a coordinator goroutine to close a multi-writer output channel** — `go func() { myWg.Wait(); close(myresults) }()` is the only way to safely close `myresults`, because only `myWg.Wait()` returning proves every worker has stopped sending.

**Who closes what, and why it's safe there:**

| Channel | Sender(s) | Who calls `close` | Why safe |
|---|---|---|---|
| `myjobs` | `main` only | `main`, right after the enqueue loop | Single sender — `main` knows with certainty it's done sending once the loop ends |
| `myresults` | All 3 workers | The coordinator goroutine, after `myWg.Wait()` | Multiple senders — no single worker knows when the *others* are done; only the WaitGroup hitting zero proves it |

**What breaks if you get this wrong:**

- Forgetting `close(myjobs)` → workers' `range jobs` never terminates even after all jobs are consumed → `myWg.Wait()` never returns → `myresults` never closes → `main`'s draining loop blocks forever (deadlock).
- A worker calling `close(myresults)` instead of the coordinator → any other worker still sending panics.
- Closing `myresults` right after `close(myjobs)` without waiting for workers → workers are still mid-flight (e.g. sleeping before sending) → their next send panics on the closed channel.
- Sending into `myjobs` after `close(myjobs)` → panic (`send on closed channel`).

### Pipeline — chained stages, each closing its own channel independently

```go
// topics/concurrency/deep/a_2_pipeline/pipeline.go
func main() {
    data := []int{1, 2, 3, 4, 5}
    input := make(chan int)
    go func() {
        for _, d := range data {
            input <- d
        }
        close(input)
    }()

    doubleOutput := make(chan int)
    go func() {
        for d := range input {
            doubleOutput <- d * 2
        }
        close(doubleOutput)
    }()

    squareOutput := make(chan int)
    go func() {
        for d := range doubleOutput {
            squareOutput <- d * d
        }
        close(squareOutput)
    }()

    for d := range squareOutput {
        println(d)
    }
}
```

A pipeline chains stages together: each stage is a goroutine that ranges over an **input** channel and sends into its own **output** channel, which becomes the next stage's input. Data flows `input → doubleOutput → squareOutput → main`.

**Each channel has exactly one sender, so each closes independently — no coordinator needed.** This is the key difference from the [Worker Pool](#worker-pool--combining-fan-out-and-fan-in) pattern: there, `results` had 3 concurrent senders (the workers) and needed a `wg.Wait()` coordinator goroutine to close it safely. Here, every channel has a single producer goroutine, so that goroutine can close its own output the moment its own send loop ends — the same "sender closes the channel" rule, just without any multi-writer coordination.

**A channel closing does NOT wait for downstream stages to finish processing.** `close(input)` runs the instant the producer's `for _, d := range data` loop completes — it has no idea whether the doubler or squarer stage has *finished* with those values, only that its own sends were accepted. The closes cascade **forward**, one stage at a time:

1. Producer finishes sending all 5 values → closes `input`.
2. Doubler's `for d := range input` sees `input` closed and drained → its loop exits → closes `doubleOutput`.
3. Squarer's `for d := range doubleOutput` sees `doubleOutput` closed and drained → its loop exits → closes `squareOutput`.
4. `main`'s `for d := range squareOutput` sees `squareOutput` closed and drained → loop exits, program ends.

So `input` is very likely already closed while `main` is still printing squared values — closing propagates one hop at a time, it doesn't wait for the whole pipeline to drain first.

**Because these channels are unbuffered, sends and receives are tightly lock-stepped.** `input <- d` doesn't return until the doubler's `range input` actually receives that value — so a stage's send loop only advances to its next iteration (or to `close`) after the *previous* value has already been handed to the next stage. This means `close(input)` always happens strictly *after* the last value was already safely received downstream — there's never a moment where `input` closes while a value meant for it is still in flight.

**Pipeline vs. Worker Pool — when each channel needs a coordinator:**

| | Senders per channel | Who closes it |
|---|---|---|
| **Pipeline** (`input`, `doubleOutput`, `squareOutput`) | Exactly 1 (the single stage goroutine) | That same goroutine, right after its send loop ends |
| **Worker Pool** (`myresults`) | Multiple (all N workers) | A dedicated coordinator goroutine, only after `wg.Wait()` confirms every sender is done |

**Rule of thumb:** count the senders on a channel. One sender → it can close its own channel directly. Multiple senders → you need a `sync.WaitGroup` + coordinator goroutine, or you risk a `send on closed channel` panic the moment one sender closes while another is still writing.
