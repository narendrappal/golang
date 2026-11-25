# Go Learning Path

A suggested order for working through this repo's [topics/](topics/) and [demo/](demo/) folders, going from language basics to concurrency to a full service. Each step lists the files to read/run and what to focus on.

## 1. Setup & Fundamentals
- [main.go](main.go) — entry point / sandbox for quick experiments.
- [Readme.md](Readme.md) — cross-compiling notes (`GOOS`/`GOARCH`) and early notes on maps, methods, and stack vs. heap. Read this early; it explains *why* pointer receivers are preferred and why returned pointers escape to the heap.

## 2. Structs
- [topics/structs/structs.go](topics/structs/structs.go)
- [topics/structs/main.go](topics/structs/main.go)

Learn field declarations, struct literals, and embedding basics before moving to pointers/methods, which build directly on structs.

## 3. Pointers
- [topics/pointers/pointers.go](topics/pointers/pointers.go)

Value vs. pointer semantics, `&`/`*`. Pairs with the Stack & Heap section in [Readme.md](Readme.md).

## 4. Methods
- [topics/methods/methods.go](topics/methods/methods.go)

Value receivers vs. pointer receivers, and when to use a method vs. a plain function (see notes in [Readme.md](Readme.md)).

## 5. Maps
- [topics/maps/maps.go](topics/maps/maps.go)

Maps are reference types in Go — noted explicitly in [Readme.md](Readme.md).

## 6. Interfaces
Work through these in order, from concept to applied example:
- [topics/interfaces/interfaces.go](topics/interfaces/interfaces.go) — interface basics.
- [topics/interfaces-1/main.go](topics/interfaces-1/main.go) — more interface examples.
- [topics/implementing-interface/main.go](topics/implementing-interface/main.go) — satisfying an interface implicitly.
- [topics/interface-example/main.go](topics/interface-example/main.go) — a worked example.

## 7. Composition ("Inheritance")
Go has no classical inheritance — these show struct embedding as Go's alternative:
- [topics/inheritance/inheritance.go](topics/inheritance/inheritance.go)
- [topics/inheritance_2/ihneritance_2.go](topics/inheritance_2/ihneritance_2.go)

## 8. Closures & Higher-Order Functions
- [topics/closures/closures.go](topics/closures/closures.go)
- [topics/higher-order-function/main.go](topics/higher-order-function/main.go)

Functions as values, returning functions, capturing state.

## 9. Error Handling
- [topics/errors/main.go](topics/errors/main.go)

Idiomatic Go error handling before moving into generics/concurrency, where error patterns get reused constantly.

## 10. Generics
Progress through these in order:
- [topics/generics/basics/basics.go](topics/generics/basics/basics.go)
- [topics/generics/type_constraints/type_constraints.go](topics/generics/type_constraints/type_constraints.go)
- [topics/generics/interfaces/interfaces.go](topics/generics/interfaces/interfaces.go)
- [topics/generics/methods/methods.go](topics/generics/methods/methods.go)

## 11. Goroutines (Intro)
- [topics/goroutine/goroutine.go](topics/goroutine/goroutine.go)
- [topics/concurrency/goroutine/gorouting.go](topics/concurrency/goroutine/gorouting.go)

The `go` keyword and basic concurrent execution, before introducing coordination primitives.

## 12. Concurrency Primitives
In increasing order of complexity:
- [topics/concurrency/channels/channels.go](topics/concurrency/channels/channels.go) — channel basics.
- [topics/concurrency/channels_deep/channels_deep.go](topics/concurrency/channels_deep/channels_deep.go) — deeper channel semantics.
- [topics/concurrency/selects/selects.go](topics/concurrency/selects/selects.go) — `select` over multiple channels.
- [topics/concurrency/mutexes/mutexes.go](topics/concurrency/mutexes/mutexes.go) — shared-state synchronization as an alternative to channels.

## 13. Concurrency Patterns (Deep Dive)
Applied, real-world concurrency patterns built from the primitives above:
- [topics/concurrency/deep/a_1_workepool/myworkerpool.go](topics/concurrency/deep/a_1_workepool/myworkerpool.go) — worker pool pattern.
- [topics/concurrency/deep/a_2_pipeline/pipeline.go](topics/concurrency/deep/a_2_pipeline/pipeline.go) — pipeline stages.
- [topics/concurrency/deep/a_3_fan_in_out/faninout.go](topics/concurrency/deep/a_3_fan_in_out/faninout.go) — fan-in / fan-out.

Then compare the three word-count implementations to see how emit strategy changes pipeline behavior:
- [topics/concurrency/deep/examples/wordcount/wordcount.go](topics/concurrency/deep/examples/wordcount/wordcount.go) (see also [execution-steps.md](topics/concurrency/deep/examples/wordcount/execution-steps.md))
- [topics/concurrency/deep/examples/wordcount-fanout-single-emit/wordcount.go](topics/concurrency/deep/examples/wordcount-fanout-single-emit/wordcount.go)
- [topics/concurrency/deep/examples/wordcount-fanout-many-emit/wordcount.go](topics/concurrency/deep/examples/wordcount-fanout-many-emit/wordcount.go)

## 14. Testing
- [topics/testing/calculator/calculator.go](topics/testing/calculator/calculator.go)
- [topics/testing/calculator/calculator_test.go](topics/testing/calculator/calculator_test.go)

Standard `testing` package conventions (`_test.go`, `go test`).

## 15. Building a Service
Bring it together into an actual HTTP server:
- [topics/simple-server/main.go](topics/simple-server/main.go) — minimal HTTP server.
- [demo/restful-service/main.go](demo/restful-service/main.go) — a fuller RESTful service, the capstone exercise combining structs, interfaces, error handling, and (optionally) concurrency from earlier steps.

---

### Suggested pace
Steps 1–9 (fundamentals) → Step 10 (generics) → Steps 11–13 (concurrency, the largest and most involved section) → Step 14 (testing) → Step 15 (capstone project). Run each file with `go run <path>` as you go, and use [topics/testing/calculator](topics/testing/calculator/) as a template if you want to add tests for other topics.
