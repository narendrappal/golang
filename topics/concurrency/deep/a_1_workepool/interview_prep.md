# Worker Pool — Interview Prep

⬅ [Back to Readme](../../../../Readme.md#worker-pool--combining-fan-out-and-fan-in)

**Q: Is a worker pool fan-out, fan-in, or both?**
A: Both — fan-out is one `myjobs` channel distributed across N concurrent workers (Go's scheduler load-balances, no duplicate delivery); fan-in is those N workers' outputs funneled back into one shared `myresults` channel.

**Q: Workers are launched with `myjobs` and `myresults` already passed in as parameters — why is a separate "enqueue" step still needed?**
A: Passing a channel into a function only hands it a *reference to the pipe*, not any data. Workers spawn first and immediately block on `range jobs` because the channel is empty; the enqueue loop is what actually creates and pushes the job values in. This differs from a single-producer pattern (a function that generates its own data and sends it, alone) because here multiple workers share *one* source of work — if each worker generated its own jobs instead, you'd get triplicated work instead of distributed work, and no safe way to decide who closes `myjobs`.

**Q: In the worker pool, who closes `myjobs` and who closes `myresults` — and why can't it be the same rule?**
A: `main` closes `myjobs` directly, right after its enqueue loop, because `main` is the *only* sender to `myjobs` and knows for certain when it's done. `myresults` is closed by a separate coordinator goroutine (`go func() { myWg.Wait(); close(myresults) }()`), because all 3 workers send into `myresults` and no single worker can know when the *other two* are finished — only the WaitGroup hitting zero proves that.

**Q: What happens if a worker calls `close(myresults)` directly instead of using the coordinator goroutine?**
A: Any other worker still executing `result <- job*2` panics with `send on closed channel` — you can't close a channel that other goroutines might still be sending on.

**Q: What happens if `main` forgets to call `close(myjobs)` after the enqueue loop?**
A: Each worker's `for job := range jobs` never terminates, even once all jobs are consumed, because `range` only exits when the channel is both closed and empty. Workers leak forever, `myWg.Wait()` never returns, `myresults` never closes, and `main`'s draining loop deadlocks.

**Q: Why is `myresults` closed by a dedicated extra goroutine instead of just calling `close(myresults)` in `main` after the enqueue loop?**
A: Because at that point workers are still processing (some sleep before sending), so `myresults` would close while sends are still in flight, panicking the next worker to send. The coordinator goroutine exists specifically to block on `myWg.Wait()` — proving every worker has truly finished — before closing, while running concurrently so `main`'s receive loop isn't stalled waiting for it.

**Q: What are the "Four Golden Rules" for this pattern?**
A: (1) The sender closes the channel. (2) Workers `range` an input channel until it dies. (3) Never let multiple writers close a shared output channel. (4) Use a coordinator goroutine (`wg.Wait()` then `close()`) to safely close a multi-writer output channel exactly once.
