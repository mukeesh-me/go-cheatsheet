---
title: Synchronization
race: true
---

# Synchronization

Tools that coordinate goroutines: wait groups, locks, one-time actions, atomic values, and contexts.

## Wait group (`sync.WaitGroup`) {#waitgroup}

A wait group counts running goroutines. `Wait` blocks until the count is zero.

| Form | Meaning |
|---|---|
| `var wg sync.WaitGroup` | The zero value is ready to use |
| `wg.Add(n)` | Adds `n` to the counter. Call it before the `go` statement. |
| `wg.Done()` | Subtracts one from the counter. Use `defer wg.Done()`. |
| `wg.Wait()` | Blocks until the counter is zero |
| `func f(wg *sync.WaitGroup)` | Pass a wait group by pointer |

```go body imports=fmt,sync
var wg sync.WaitGroup
squares := make([]int, 4)
for i := range 4 {
	wg.Add(1)
	go func() {
		defer wg.Done()
		squares[i] = i * i // each goroutine writes its own element
	}()
}
wg.Wait()
fmt.Println(squares)
// Output:
// [0 1 4 9]
```

**Watch out:** Do not call `wg.Add` inside the new goroutine. `Wait` can return before that `Add` runs.
A copy of a wait group has its own counter. `go vet` reports copies.
A negative counter causes a run-time panic.

<DocLink href="https://pkg.go.dev/sync#WaitGroup" />

## Start and count a goroutine (`WaitGroup.Go`) {#waitgroup-go}

`wg.Go(f)` adds one to the counter, calls `f` in a new goroutine, and calls `Done` when `f` returns.

| Form | Meaning |
|---|---|
| `wg.Go(f)` | The same as `wg.Add(1)`, then `go func() { defer wg.Done(); f() }()` |
| `wg.Go(func() { ... })` | Starts a function literal |
| `wg.Wait()` | Waits for all functions that `Go` started |

```go body imports=fmt,sync
var wg sync.WaitGroup
var mu sync.Mutex
total := 0
for i := range 5 {
	wg.Go(func() {
		mu.Lock()
		total += i
		mu.Unlock()
	})
}
wg.Wait()
fmt.Println(total)
// Output:
// 10
```

**Watch out:** `f` takes no arguments and returns no results. Capture values in a closure, and send results on a channel or into a slice.

<SinceBadge v="1.25" />

<DocLink href="https://pkg.go.dev/sync#WaitGroup.Go" />

## Mutex (`sync.Mutex`) {#mutex}

A mutex lets one goroutine at a time run the code between `Lock` and `Unlock`.

| Form | Meaning |
|---|---|
| `var mu sync.Mutex` | The zero value is an unlocked mutex |
| `mu.Lock()` | Waits until the mutex is free, then locks it |
| `mu.Unlock()` | Unlocks it. Any goroutine can unlock it. |
| `defer mu.Unlock()` | Unlocks when the function returns, also after a panic |
| `mu.TryLock()` | Locks only if the mutex is free; returns `true` on success |
| `struct { mu sync.Mutex; n int }` | Put the mutex next to the fields that it guards |

```go body imports=fmt,sync
var mu sync.Mutex
var wg sync.WaitGroup
count := 0
for range 100 {
	wg.Go(func() {
		mu.Lock()
		defer mu.Unlock()
		count++
	})
}
wg.Wait()
fmt.Println(count)
// Output:
// 100
```

```go
package counter

import "sync"

type Counter struct {
	mu sync.Mutex // guards n
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}
```

**Watch out:** A mutex is not reentrant. A second `Lock` in the same goroutine blocks forever.
Do not copy a mutex after first use. Use pointer receivers on types that contain one.
`Unlock` on a mutex that is not locked is a run-time error.

<DocLink href="https://pkg.go.dev/sync#Mutex" />

## Read-write mutex (`sync.RWMutex`) {#rwmutex}

A read-write mutex allows many readers at the same time, or one writer alone.

| Form | Meaning |
|---|---|
| `var mu sync.RWMutex` | The zero value is unlocked |
| `mu.RLock()`, `mu.RUnlock()` | Read lock: many goroutines can hold it together |
| `mu.Lock()`, `mu.Unlock()` | Write lock: no other reader or writer can hold the mutex |
| `mu.TryRLock()`, `mu.TryLock()` | Lock only if possible now; return `true` on success |
| `mu.RLocker()` | A `sync.Locker` whose `Lock` and `Unlock` call `RLock` and `RUnlock` |

```go body imports=fmt,sync
var mu sync.RWMutex
cache := map[string]int{"a": 1}
get := func(k string) int {
	mu.RLock() // many readers can hold the read lock together
	defer mu.RUnlock()
	return cache[k]
}
mu.Lock() // a writer holds the lock alone
cache["b"] = 2
mu.Unlock()
fmt.Println(get("a"), get("b"))
// Output:
// 1 2
```

**Watch out:** A reader cannot upgrade its lock. `Lock` while the same goroutine holds `RLock` blocks forever.
A waiting writer blocks new readers, so a recursive `RLock` can deadlock.

<DocLink href="https://pkg.go.dev/sync#RWMutex" />

## Run once (`sync.Once`) {#once}

`once.Do(f)` calls `f` only on the first call, even when many goroutines call `Do`.

| Form | Meaning |
|---|---|
| `var once sync.Once` | The zero value has not run yet |
| `once.Do(f)` | Calls `f` the first time. Later calls wait for that call to end, then return. |
| `once.Do(func() { cfg = load() })` | Lazy initialization of a shared value |

```go body imports=fmt,sync
var once sync.Once
var wg sync.WaitGroup
for range 3 {
	wg.Go(func() {
		once.Do(func() { fmt.Println("init") })
	})
}
wg.Wait()
// Output:
// init
```

**Watch out:** If `f` panics, `Do` counts it as done and does not call `f` again.
A call to `once.Do` inside `f` blocks forever.

<DocLink href="https://pkg.go.dev/sync#Once" />

## Once functions (`sync.OnceFunc`, `OnceValue`, `OnceValues`) {#oncefunc}

These functions wrap `f` in a new function that calls `f` once and remembers the result.

| Form | Meaning |
|---|---|
| `g := sync.OnceFunc(f)` | `g()` calls `f()` only the first time |
| `g := sync.OnceValue(f)` | `f` returns one value `T`; every `g()` returns that value |
| `g := sync.OnceValues(f)` | `f` returns `(T1, T2)`, often a value and an `error` |

```go body imports=fmt,strconv,sync
port := sync.OnceValues(func() (int, error) {
	fmt.Println("parsing")
	return strconv.Atoi("8080")
})
p, err := port()
p2, _ := port()
fmt.Println(p, p2, err)
cleanup := sync.OnceFunc(func() { fmt.Println("closed") })
cleanup()
cleanup()
// Output:
// parsing
// 8080 8080 <nil>
// closed
```

**Watch out:** If `f` panics, every call of the returned function panics with the same value.

<SinceBadge v="1.21" />

<DocLink href="https://pkg.go.dev/sync#OnceValues" />

## Atomic types (`sync/atomic`) {#atomic-types}

Atomic types read and change one value without a lock. Each operation is indivisible.

| Form | Meaning |
|---|---|
| `atomic.Int32`, `Int64`, `Uint32`, `Uint64`, `Uintptr` | Integers. The zero value is 0. |
| `atomic.Bool` | A boolean. The zero value is `false`. |
| `atomic.Pointer[T]` | A `*T`. The zero value is `nil`. |
| `atomic.Value` | Any value; all stores must use the same concrete type |
| `x.Load()`, `x.Store(v)` | Read, write |
| `x.Add(d)` | Adds `d` and returns the new value (integer types) |
| `x.Swap(v)`, `x.CompareAndSwap(old, new)` | Exchange, compare and exchange |
| `x.And(m)`, `x.Or(m)` | Bitwise operations on integer types; return the old value (Go 1.23+) |
| `atomic.AddInt64(&n, 1)` | The older function form, on a plain variable |

```go body imports=fmt,sync,sync/atomic
var hits atomic.Int64
var wg sync.WaitGroup
for range 50 {
	wg.Go(func() { hits.Add(1) })
}
wg.Wait()
fmt.Println(hits.Load())
var ready atomic.Bool
ready.Store(true)
fmt.Println(ready.CompareAndSwap(true, false), ready.Load())
// Output:
// 50
// true false
```

```go body imports=fmt,sync/atomic
type Config struct{ Level int }
var cfg atomic.Pointer[Config]
fmt.Println(cfg.Load() == nil)
cfg.Store(&Config{Level: 1})
old := cfg.Swap(&Config{Level: 2})
fmt.Println(old.Level, cfg.Load().Level)
// Output:
// true
// 1 2
```

**Watch out:** Do not copy an atomic value. Do not mix atomic and plain access to one variable: that is a data race.
Two atomic operations together are not atomic. Use a mutex to keep several values consistent.

<SinceBadge v="1.19" />

<DocLink href="https://pkg.go.dev/sync/atomic#Int64" />

## Context cancellation (`context.WithCancel`) {#context-cancel}

A context carries a cancellation signal to every goroutine that works on one task.

| Form | Meaning |
|---|---|
| `context.Background()` | The root context: never canceled, no values |
| `ctx, cancel := context.WithCancel(parent)` | A child context. `cancel()` cancels it and its children. |
| `<-ctx.Done()` | A channel that is closed when the context is canceled |
| `ctx.Err()` | `nil`, `context.Canceled`, or `context.DeadlineExceeded` |
| `ctx, cancel := context.WithCancelCause(parent)` | `cancel(err)` records a cause (Go 1.20+) |
| `context.Cause(ctx)` | The cause, or `ctx.Err()` if there is no cause |
| `stop := context.AfterFunc(ctx, f)` | Calls `f` in a new goroutine after `ctx` is canceled (Go 1.21+) |
| `context.WithoutCancel(ctx)` | Keeps the values of `ctx`, but not its cancellation (Go 1.21+) |
| `func f(ctx context.Context, ...)` | Convention: the context is the first parameter |

```go body imports=context,fmt
ctx, cancel := context.WithCancel(context.Background())
done := make(chan struct{})
go func() {
	<-ctx.Done()
	fmt.Println("stopped:", ctx.Err())
	close(done)
}()
cancel()
<-done
// Output:
// stopped: context canceled
```

```go body imports=context,errors,fmt
ctx, cancel := context.WithCancelCause(context.Background())
cancel(errors.New("shutdown"))
fmt.Println(ctx.Err(), "|", context.Cause(ctx))
// Output:
// context canceled | shutdown
```

**Watch out:** Always call `cancel`, usually with `defer cancel()`. If you do not, the context leaks until its parent is canceled.
`go vet` reports a `cancel` function that is not used on all paths.

<DocLink href="https://pkg.go.dev/context#WithCancel" />

## Context timeouts and deadlines (`context.WithTimeout`) {#context-timeout}

A context with a timeout or deadline is canceled automatically when the time comes.

| Form | Meaning |
|---|---|
| `context.WithTimeout(parent, d)` | Canceled after the duration `d` |
| `context.WithDeadline(parent, t)` | Canceled at the time `t` |
| `context.WithTimeoutCause(parent, d, err)` | Like `WithTimeout`; `context.Cause` returns `err` (Go 1.21+) |
| `context.WithDeadlineCause(parent, t, err)` | Like `WithDeadline`, with a cause (Go 1.21+) |
| `deadline, ok := ctx.Deadline()` | The deadline, if the context has one |
| `errors.Is(err, context.DeadlineExceeded)` | Tests for a timeout |

```go body imports=context,errors,fmt,time
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
defer cancel()
select {
case <-time.After(time.Second):
	fmt.Println("work done")
case <-ctx.Done():
	fmt.Println(ctx.Err())
	fmt.Println(errors.Is(ctx.Err(), context.DeadlineExceeded))
}
// Output:
// context deadline exceeded
// true
```

**Watch out:** A child context cannot extend the deadline of its parent. The earlier deadline applies.

<DocLink href="https://pkg.go.dev/context#WithTimeout" />

## Deadlocks {#deadlocks}

A deadlock occurs when goroutines wait for each other and none of them can continue.

| Form | Meaning |
|---|---|
| `mu.Lock(); mu.Lock()` | Second lock in the same goroutine: blocks forever |
| `ch <- v` with no receiver | Unbuffered send that no goroutine receives |
| A locks `a` then `b`; B locks `b` then `a` | Lock order cycle |
| `wg.Wait()` with a missing `Done` | The counter never reaches zero |
| `fatal error: all goroutines are asleep - deadlock!` | The runtime message when every goroutine is blocked |

```go norun
// norun: deadlock, the program stops with a fatal error
var mu sync.Mutex
mu.Lock()
mu.Lock() // fatal error: all goroutines are asleep - deadlock!
```

```go body imports=fmt,sync
var a, b sync.Mutex
var wg sync.WaitGroup
for range 2 {
	wg.Go(func() {
		a.Lock() // every goroutine locks a before b
		b.Lock()
		b.Unlock()
		a.Unlock()
	})
}
wg.Wait()
fmt.Println("no deadlock")
// Output:
// no deadlock
```

**Watch out:** Implementation detail: the runtime reports a deadlock only when all goroutines are blocked. A partial deadlock hangs without a message.

<DocLink href="https://pkg.go.dev/sync#Mutex.Lock" />

## Goroutine leaks {#goroutine-leaks}

A goroutine that blocks forever is a leak. Its stack and the values it refers to stay in memory.

| Form | Meaning |
|---|---|
| Send on an unbuffered channel that nobody reads | The sender blocks forever |
| Receive from a channel that nobody closes | `for v := range ch` never ends |
| `make(chan T, n)` | A buffer for every result lets all senders finish |
| `select { case ch <- v: case <-ctx.Done(): }` | The goroutine can stop when the task is canceled |

```go norun
// norun: shows a leak; fetch is not defined
func first(urls []string) string {
	ch := make(chan string)
	for _, u := range urls {
		go func() { ch <- fetch(u) }() // all senders but one block forever
	}
	return <-ch
}
```

```go body imports=context,fmt
ctx, cancel := context.WithCancel(context.Background())
ch := make(chan int)
go func() {
	for i := 0; ; i++ {
		select {
		case ch <- i:
		case <-ctx.Done():
			return // the goroutine ends: no leak
		}
	}
}()
fmt.Println(<-ch, <-ch)
cancel() // the goroutine returns
// Output:
// 0 1
```

**Watch out:** Each goroutine needs a clear way to end. Give it a context, a done channel, or room to send.

<DocLink href="https://pkg.go.dev/context#Context" />

## Data races and the race detector (`-race`) {#data-races}

A data race is two goroutines that access one variable at the same time, and one access is a write.

| Form | Meaning |
|---|---|
| `go test -race ./...` | Runs the tests with the race detector |
| `go run -race .`, `go build -race` | Builds a program with the race detector |
| `WARNING: DATA RACE` | The report: both accesses with their stack traces |
| Mutex, channel, atomic value | The three ways to remove a race |

```go norun
// norun: data race; go run -race prints "WARNING: DATA RACE"
count := 0
var wg sync.WaitGroup
for range 2 {
	wg.Go(func() { count++ }) // two unsynchronized writes
}
wg.Wait()
```

```sh
go test -race ./...
go run -race .
```

**Watch out:** The detector finds only races that happen during the run. It makes the program slower and uses more memory.
A race on a map, slice, or interface value can corrupt memory. It is not only a wrong number.

<DocLink href="https://go.dev/doc/articles/race_detector" />

## Memory model (happens before) {#memory-model}

The memory model says when a write in one goroutine is visible to a read in another goroutine.

| Form | Meaning |
|---|---|
| `ch <- v` before `<-ch` completes | A send happens before the matching receive completes |
| `close(ch)` before a receive of the zero value | A close happens before the receive that sees it |
| `mu.Unlock()` before the next `mu.Lock()` returns | Unlock publishes the writes made under the lock |
| `once.Do(f)` | The return of `f` happens before any `Do` returns |
| `wg.Done()` before `wg.Wait()` returns | Writes before `Done` are visible after `Wait` |
| Atomic operations | Sequentially consistent: all goroutines see one order |

```go body imports=fmt
var msg string
done := make(chan bool)
go func() {
	msg = "hello" // this write happens before the send
	done <- true
}()
<-done // the receive completes after the send
fmt.Println(msg)
// Output:
// hello
```

**Watch out:** Without synchronization, a goroutine can see writes late, out of order, or never. Do not use a busy loop on a plain variable.

<DocLink href="https://go.dev/ref/mem" />
