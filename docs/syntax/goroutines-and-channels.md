---
title: Goroutines and channels
race: true
---

# Goroutines and channels

Goroutines run functions at the same time. Channels move values between goroutines and synchronize them.

## Go statement (`go`): start a goroutine {#go-statement}

Starts a function call in a new goroutine. The calling goroutine does not wait for it.

| Form | Meaning |
|---|---|
| `go f(x, y)` | Calls `f` in a new goroutine. `f`, `x`, and `y` are evaluated in the calling goroutine. |
| `go func() { ... }()` | Starts a function literal in a new goroutine |
| `go func(s string) { ... }(msg)` | Passes `msg` as an argument, evaluated at once |
| `go v.Method(a)` | Starts a method call in a new goroutine |

```go body imports=fmt
done := make(chan bool)
msg := "hello"
go func(s string) {
	fmt.Println(s)
	done <- true
}(msg)
<-done // wait for the goroutine
// Output:
// hello
```

```go body imports=fmt,sync
var wg sync.WaitGroup
for i := range 3 {
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("worker", i) // each iteration has its own i
	}()
}
wg.Wait()
// Unordered output:
// worker 0
// worker 1
// worker 2
```

**Watch out:** The program ends when `main` returns. It does not wait for other goroutines.
The result values of the call are discarded. Use a channel to get a result back.
A new `i` in each loop iteration needs `go 1.22` or later in `go.mod`.

<DocLink href="https://go.dev/ref/spec#Go_statements" />

## Unbuffered channel (`make(chan T)`) {#unbuffered-channels}

Makes a channel with no buffer. A send waits for a receiver, and a receive waits for a sender.

| Form | Meaning |
|---|---|
| `make(chan T)` | A new unbuffered channel of element type `T`. Capacity is 0. |
| `make(chan T, 0)` | The same as `make(chan T)` |
| `var ch chan T` | A nil channel, not a usable channel. Use `make`. |

```go body imports=fmt
ch := make(chan string)
go func() {
	ch <- "ping" // blocks until main receives
}()
msg := <-ch
fmt.Println(msg)
// Output:
// ping
```

```go norun
// norun: deadlock, the program stops with a fatal error
ch := make(chan int)
ch <- 1 // no receiver: "fatal error: all goroutines are asleep - deadlock!"
```

**Watch out:** A send and its receive on an unbuffered channel must happen in different goroutines.

<DocLink href="https://go.dev/ref/spec#Making_slices_maps_and_channels" />

## Buffered channel (`make(chan T, n)`) {#buffered-channels}

Makes a channel with a buffer of `n` elements. A send blocks only when the buffer is full.

| Form | Meaning |
|---|---|
| `make(chan T, n)` | A new channel with capacity `n` |
| `len(ch)` | Number of elements in the buffer now |
| `cap(ch)` | Capacity of the buffer |

```go body imports=fmt
ch := make(chan int, 2)
ch <- 1
ch <- 2 // does not block: the buffer has space
fmt.Println(len(ch), cap(ch))
fmt.Println(<-ch, <-ch) // first in, first out
// Output:
// 2 2
// 1 2
```

**Watch out:** `len(ch)` can change at once when other goroutines use the channel. Do not use it for synchronization.

<DocLink href="https://go.dev/ref/spec#Making_slices_maps_and_channels" />

## Send statement (`ch <- v`) {#send}

Sends a value on a channel. It blocks until a receiver takes the value or the buffer has space.

| Form | Meaning |
|---|---|
| `ch <- v` | Sends `v` on `ch` |
| `ch <- f(x)` | Evaluates `f(x)` first, then starts the send |
| `case ch <- v:` | A send in a `select` statement |

```go body imports=fmt
ch := make(chan int, 1)
ch <- 10 * 2 // the value is evaluated before the send starts
fmt.Println(<-ch)
// Output:
// 20
```

**Watch out:** A send on a closed channel panics. A send on a nil channel blocks forever.

<DocLink href="https://go.dev/ref/spec#Send_statements" />

## Receive operator (`<-ch`) {#receive}

Receives a value from a channel. It blocks until a value is available.

| Form | Meaning |
|---|---|
| `v := <-ch` | Receives a value and declares `v` |
| `v = <-ch` | Receives a value and assigns it to `v` |
| `<-ch` | Receives a value and discards it. Use it to wait for a signal. |
| `f(<-ch)` | A receive is an expression. You can use it as an operand. |

```go body imports=fmt
ch := make(chan string)
done := make(chan struct{})
go func() {
	ch <- "data"
	close(done)
}()
fmt.Println(<-ch) // receive as an expression
<-done            // receive and discard: wait for the signal
fmt.Println("finished")
// Output:
// data
// finished
```

**Watch out:** A receive from a closed channel does not block. It returns the zero value when the buffer is empty.

<DocLink href="https://go.dev/ref/spec#Receive_operator" />

## Comma-ok receive (`v, ok := <-ch`) {#comma-ok-receive}

Receives a value and reports whether the value came from a send or from a closed channel.

| Form | Meaning |
|---|---|
| `v, ok := <-ch` | `ok` is `true` for a sent value. `ok` is `false` when `ch` is closed and empty. |
| `v, ok = <-ch` | The same, with assignment |
| `_, ok := <-ch` | Tests if the channel is closed and empty. It can remove a value. |
| `case v, ok := <-ch:` | A comma-ok receive in a `select` statement |

```go body imports=fmt
ch := make(chan int, 1)
ch <- 7
close(ch)
v, ok := <-ch
fmt.Println(v, ok)
v, ok = <-ch
fmt.Println(v, ok)
// Output:
// 7 true
// 0 false
```

<DocLink href="https://go.dev/ref/spec#Receive_operator" />

## Close a channel (`close`) {#close}

Records that no more values will be sent on the channel.

| Form | Meaning |
|---|---|
| `close(ch)` | Closes `ch`. Receivers get the buffered values, then zero values. |
| `defer close(ch)` | Closes `ch` when the sending function returns |

```go body imports=fmt
ch := make(chan int)
close(ch)
defer func() {
	fmt.Println("recovered:", recover())
}()
ch <- 1 // a send on a closed channel panics
// Output:
// recovered: send on closed channel
```

**Watch out:** Only the sender closes a channel. Closing a nil channel or a closed channel panics.
`close` on a receive-only channel (`<-chan T`) does not compile.
You do not have to close a channel. Close it only to tell receivers that no more values come.

<DocLink href="https://go.dev/ref/spec#Close" />

## Range over a channel (`for v := range ch`) {#range-over-channel}

Receives values from a channel until the channel is closed and empty.

| Form | Meaning |
|---|---|
| `for v := range ch { ... }` | Receives each value into `v` |
| `for range ch { ... }` | Receives and discards each value |
| `for v = range ch { ... }` | Assigns each value to an existing variable `v` |

```go body imports=fmt
ch := make(chan string)
go func() {
	defer close(ch) // ends the range loop below
	for _, w := range []string{"a", "b", "c"} {
		ch <- w
	}
}()
for w := range ch {
	fmt.Println(w)
}
// Output:
// a
// b
// c
```

**Watch out:** The loop has one iteration variable only. `for i, v := range ch` does not compile.
If no goroutine closes the channel, the loop blocks forever after the last value.

<DocLink href="https://go.dev/ref/spec#For_range" />

## Channel types and directions (`chan T`, `chan<- T`, `<-chan T`) {#channel-types}

A channel type has an element type and an optional direction. A direction limits the operations.

| Form | Meaning |
|---|---|
| `chan T` | Bidirectional: send and receive |
| `chan<- T` | Send-only: send and `close`, no receive |
| `<-chan T` | Receive-only: receive, no send and no `close` |
| `chan<- chan int` | `<-` goes with the leftmost `chan`: send-only channel of `chan int` |
| `chan (<-chan int)` | Parentheses make a channel of receive-only channels |
| `func f(out chan<- T)` | A parameter direction documents and enforces the role of `f` |

```go body imports=fmt
ch := make(chan int, 1)
var send chan<- int = ch // a bidirectional channel converts implicitly
var recv <-chan int = ch
send <- 5
fmt.Println(<-recv)
// Output:
// 5
```

```go norun
// norun: does not compile
var recv <-chan int = make(chan int)
recv <- 1
// error: cannot send to receive-only channel
```

**Watch out:** A directional channel does not convert back to `chan T`.

<DocLink href="https://go.dev/ref/spec#Channel_types" />

## Nil and closed channel behavior {#channel-behavior}

What each channel operation does on a nil, open, or closed channel.

| Form | Meaning |
|---|---|
| `var ch chan T` | A nil channel: the zero value of a channel type |
| `ch := make(chan T)` | An open channel |
| `close(ch)` | Makes an open channel closed |

| Operation | Nil channel | Open channel | Closed channel |
|---|---|---|---|
| Send `ch <- v` | Blocks forever | Blocks until a receiver is ready or the buffer has space | Panics |
| Receive `<-ch` | Blocks forever | Blocks until a value is available | Returns buffered values, then the zero value at once |
| Comma-ok `v, ok := <-ch` | Blocks forever | `ok` is `true` | `ok` is `true` for buffered values, then `false` |
| `close(ch)` | Panics | Closes the channel | Panics |
| `len(ch)`, `cap(ch)` | `0` | Buffer length and capacity | Buffer length and capacity |

```go body imports=fmt
var nilCh chan int
select {
case v := <-nilCh: // a nil channel is never ready
	fmt.Println("received", v)
default:
	fmt.Println("nil channel: not ready")
}
closed := make(chan int)
close(closed)
v, ok := <-closed // does not block
fmt.Println(v, ok)
// Output:
// nil channel: not ready
// 0 false
```

**Watch out:** Set a channel variable to `nil` to disable its case in a `select` statement.

<DocLink href="https://go.dev/ref/spec#Channel_types" />

## Select statement (`select`) {#select}

Waits on many send and receive operations and runs the case of one operation that can proceed.

| Form | Meaning |
|---|---|
| `case v := <-ch:` | Receive case. Declares `v` in the case scope. |
| `case v, ok := <-ch:` | Receive case with comma-ok |
| `case <-ch:` | Receive case that discards the value |
| `case ch <- v:` | Send case |
| `default:` | Runs when no case can proceed. The `select` does not block. |
| `select {}` | Blocks forever |

```go body imports=fmt
words := make(chan string)
nums := make(chan int)
go func() { words <- "go" }()
go func() { nums <- 42 }()
for range 2 {
	select {
	case w := <-words:
		fmt.Println("word", w)
	case n := <-nums:
		fmt.Println("number", n)
	}
}
// Unordered output:
// word go
// number 42
```

**Watch out:** When many cases are ready, `select` chooses one at random. Do not depend on the order of the cases.
The channel and value expressions of all cases are evaluated once, when the `select` starts.

<DocLink href="https://go.dev/ref/spec#Select_statements" />

## Select with default: non-blocking send and receive {#select-default}

A `default` case runs when no other case is ready, so the operation does not block.

| Form | Meaning |
|---|---|
| `select { case ch <- v: default: }` | Sends `v` if possible, else continues |
| `select { case v := <-ch: default: }` | Receives a value if one is ready, else continues |

```go body imports=fmt
ch := make(chan int, 1)
for i := range 3 {
	select {
	case ch <- i:
		fmt.Println("sent", i)
	default:
		fmt.Println("buffer full, dropped", i)
	}
}
// Output:
// sent 0
// buffer full, dropped 1
// buffer full, dropped 2
```

**Watch out:** A `select` with `default` in a loop that has no blocking operation uses a full CPU core.

<DocLink href="https://go.dev/ref/spec#Select_statements" />

## Select with timeout (`time.After`) {#select-timeout}

Stops a wait after a time limit. A timer channel is one more case of the `select`.

| Form | Meaning |
|---|---|
| `case <-time.After(d):` | Ready after the duration `d` |
| `case <-ctx.Done():` | Ready when the context is canceled or its deadline passes |
| `case <-ticker.C:` | Ready at each tick of a `time.Ticker` |

```go body imports=fmt,time
result := make(chan string) // nothing sends: this receive never proceeds
select {
case r := <-result:
	fmt.Println(r)
case <-time.After(10 * time.Millisecond):
	fmt.Println("timeout")
}
// Output:
// timeout
```

**Watch out:** `time.After` starts a new timer each time the `select` starts. For one limit over a loop, make the timer once.

<DocLink href="https://pkg.go.dev/time#After" />

## Worker pool {#worker-pool}

A fixed number of goroutines receive jobs from one channel and send results to another channel.

| Form | Meaning |
|---|---|
| `jobs := make(chan T, n)` | The queue of work. All workers receive from it. |
| `for range k { go worker() }` | Starts `k` workers |
| `for j := range jobs` | A worker stops when `jobs` is closed and empty |
| `close(jobs)` | Tells the workers that no more jobs come |

```go body imports=fmt
jobs := make(chan int, 3)
for j := range 3 {
	jobs <- j + 1
}
close(jobs)
results := make(chan int)
for range 2 { // two workers
	go func() {
		for j := range jobs {
			results <- j * j
		}
	}()
}
fmt.Println(<-results + <-results + <-results) // receive one result for each job
// Output: 14
```

**Watch out:** To range over `results`, close it after all workers return. Use `sync.WaitGroup` and close it in one more goroutine.

<DocLink href="https://go.dev/ref/spec#Go_statements" />

## Fan-out and fan-in {#fan-out-fan-in}

Fan-out starts many goroutines for the work. Fan-in collects their values on one channel.

| Form | Meaning |
|---|---|
| Fan-out | Many goroutines receive from one channel, or one goroutine starts for each task |
| Fan-in | Many goroutines send to one channel. One receiver reads all values. |
| `func merge(cs ...<-chan T) <-chan T` | The usual signature of a fan-in function |

```go body imports=fmt
out := make(chan string)
for _, name := range []string{"a", "b", "c"} { // fan-out: one goroutine for each task
	go func() {
		out <- "done " + name // fan-in: all goroutines send to one channel
	}()
}
for range 3 {
	fmt.Println(<-out)
}
// Unordered output:
// done a
// done b
// done c
```

**Watch out:** Fan-in does not keep the order of the tasks. Add an index to each value if the order is important.

<DocLink href="https://go.dev/ref/spec#Channel_types" />

## Done channel (`chan struct{}`) {#done-channel}

Closing a channel signals all its receivers at the same time. Use it to stop goroutines.

| Form | Meaning |
|---|---|
| `done := make(chan struct{})` | A signal channel. `struct{}` values use no memory. |
| `close(done)` | Signals every goroutine that receives from `done` |
| `case <-done: return` | A goroutine stops when the signal comes |
| `<-ctx.Done()` | The same pattern in package `context` |

```go body imports=fmt
done := make(chan struct{})
ticks := make(chan int)
go func() {
	defer close(ticks)
	for i := 0; ; i++ {
		select {
		case ticks <- i:
		case <-done: // close(done) stops this loop
			return
		}
	}
}()
fmt.Println(<-ticks, <-ticks)
close(done)
// Output: 0 1
```

**Watch out:** A goroutine that never gets a stop signal is a goroutine leak. It keeps its memory until the program ends.

<DocLink href="https://pkg.go.dev/context#Context" />
