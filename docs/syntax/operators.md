---
title: Operators
---

# Operators

Operators combine operands into expressions. Go has five levels of binary precedence and no operator overloading.

## Operands and parentheses (`(`, `)`) {#operands}

An operand is a literal, a name, a qualified name, or an expression in parentheses.

| Form | Meaning |
|---|---|
| `42`, `"s"`, `[]int{1}`, `func() {}` | Literal operands |
| `x`, `math.Pi` | Name and qualified name of a constant, variable, or function |
| `slices.Max[[]int]` | Generic function name with type arguments |
| `(x + y)` | Parentheses group an expression and change the order of operations |
| `x.f`, `a[i]`, `s[i:j]`, `x.(T)`, `f(x)` | Primary expressions: selector, index, slice, type assertion, call |

```go body imports=fmt,math,slices
const k = 2
x := 3
s := []int{4, 9, 1}
fmt.Println(42, "s", k, x, math.Pi > 3)
fmt.Println((x+1)*k, slices.Max[[]int](s))
fmt.Println(s[1], s[1:], len(s), func() int { return x }())
// Output:
// 42 s 2 3 true
// 8 9
// 9 [9 1] 3 3
```

<DocLink href="https://go.dev/ref/spec#Operands" />

## Operator precedence {#precedence}

Binary operators have five precedence levels. Operators on the same level group from left to right.

| Form | Meaning |
|---|---|
| Level 5 (highest) | `*`  `/`  `%`  `<<`  `>>`  `&`  `&^` |
| Level 4 | `+`  `-`  `\|`  `^` |
| Level 3 | `==`  `!=`  `<`  `<=`  `>`  `>=` |
| Level 2 | `&&` |
| Level 1 (lowest) | `\|\|` |
| Unary operators | Higher than all binary operators |
| `++`, `--` | Statements, not operators in expressions |

```go body imports=fmt
fmt.Println(2+3*4, (2+3)*4)
fmt.Println(1<<2+1, 1<<(2+1)) // << is on level 5, + is on level 4
x := 6
fmt.Println(x&3 == 2) // & before ==
fmt.Println(x > 9 || x > 5 && x < 7)
fmt.Println(-x*2, ^0)
// Output:
// 14 20
// 5 8
// true
// true
// -12 -1
```

**Watch out:** `x & mask == 0` is `x & (mask == 0)` in C, but `(x & mask) == 0` in Go. Use parentheses when you are not sure.

<DocLink href="https://go.dev/ref/spec#Operator_precedence" />

## Arithmetic operators: plus (`+`), minus (`-`), times (`*`), divide (`/`), remainder (`%`) {#arithmetic}

Arithmetic operators work on two operands of the same numeric type. The result has that type.

| Form | Meaning |
|---|---|
| `x + y` | Sum. Works on integers, floats, complex numbers, and strings. |
| `x - y` | Difference |
| `x * y` | Product |
| `x / y` | Quotient. Integer division drops the fraction. |
| `x % y` | Remainder. Integers only. |

```go body imports=fmt
a, b := 7, 2
fmt.Println(a+b, a-b, a*b, a/b, a%b)
x, y := 7.0, 2.0
fmt.Println(x / y)
c := complex(1, 2)
fmt.Println(c * c)
// Output:
// 9 5 14 3 1
// 3.5
// (-3+4i)
```

**Watch out:** Both operands must have the same type. Convert one of them, for example `float64(a) / y`.

<DocLink href="https://go.dev/ref/spec#Arithmetic_operators" />

## Integer division and remainder (`/`, `%`) {#division}

Integer division rounds toward zero. The remainder has the sign of the dividend.

| Form | Meaning |
|---|---|
| `7 / 2` | `3`: the fraction is dropped |
| `-7 / 2` | `-3`: rounds toward zero, not down |
| `-7 % 3` | `-1`: the sign comes from the left operand |
| `x == (x/y)*y + x%y` | This rule is always true for integers |
| `float64(a) / float64(b)` | Division with a fraction |

```go body imports=fmt
a, b := 7, 2
fmt.Println(a/b, -a/b, a%3, -a%3, a%-3)
fmt.Println(float64(a) / float64(b))
// Output:
// 3 -3 1 -1 1
// 3.5
```

**Watch out:** To get a non-negative remainder for modular arithmetic, write `((x % n) + n) % n`.

<DocLink href="https://go.dev/ref/spec#Integer_operators" />

## Division by zero {#division-by-zero}

Integer division by zero causes a run-time panic. Floating-point division by zero gives an infinity or NaN.

| Form | Meaning |
|---|---|
| `n / 0` with a constant zero | Compile error: division by zero |
| `n / z` with an integer `z == 0` | Run-time panic: integer divide by zero |
| `1.0 / z` with a float `z == 0` | `+Inf`. `-1.0 / z` gives `-Inf`. |
| `z / z` with a float `z == 0` | `NaN` |

```go body imports=fmt
zero := 0.0
fmt.Println(1/zero, -1/zero, zero/zero)
defer func() { fmt.Println("recovered:", recover()) }()
n := 0
fmt.Println(1 / n)
// Output:
// +Inf -Inf NaN
// recovered: runtime error: integer divide by zero
```

```go norun
// norun: does not compile
// error: division by zero
package main

func main() {
	x := 1 / 0
	_ = x
}
```

<DocLink href="https://go.dev/ref/spec#Integer_operators" />

## Integer overflow {#integer-overflow}

Integer arithmetic on variables wraps around silently. Overflow of a constant is a compile error.

| Form | Meaning |
|---|---|
| Unsigned types | Results are computed modulo 2 to the power of the bit size |
| Signed types | Results wrap around in two's complement, with no panic |
| `var b int8 = 128` | Compile error: the constant overflows `int8` |
| `math.MaxInt64`, `math.MinInt8` | Constants for the limits of each type |

```go body imports=fmt,math
var a int8 = 127
a++
var u uint8 = 0
u--
x := math.MaxInt64
x++
fmt.Println(a, u, x == math.MinInt64)
// Output:
// -128 255 true
```

```go norun
// norun: does not compile
// error: overflows
package main

func main() {
	var b int8 = 128
	_ = b
}
```

**Watch out:** Overflow wraps, so `x < x+1` can be false. Check the limit before you add, for example `x > math.MaxInt-y`.

<DocLink href="https://go.dev/ref/spec#Integer_overflow" />

## String concatenation (`+`) {#string-concatenation}

The `+` operator joins two strings into a new string. `+=` appends to a string variable.

| Form | Meaning |
|---|---|
| `s + t` | A new string with the bytes of `s` and then `t` |
| `s += t` | The same as `s = s + t` |
| `"n=" + strconv.Itoa(n)` | Convert numbers first. `"n=" + n` does not compile. |
| `strings.Builder` | Builds a long string in a loop without many copies |

```go body imports=fmt,strings
s := "Go" + " " + "1.27"
s += "!"
var b strings.Builder
for i := range 3 {
	fmt.Fprintf(&b, "%d,", i)
}
fmt.Println(s, b.String())
// Output:
// Go 1.27! 0,1,2,
```

**Watch out:** Each `+=` in a loop copies the whole string. For many parts, use `strings.Builder` or `strings.Join`.

<DocLink href="https://go.dev/ref/spec#String_concatenation" />

## Bitwise operators: AND (`&`), OR (`|`), XOR (`^`) {#bitwise}

Bitwise operators work on each bit of two integer operands of the same type.

| Form | Meaning |
|---|---|
| `x & y` | Bitwise AND: 1 where both bits are 1 |
| `x \| y` | Bitwise OR: 1 where at least one bit is 1 |
| `x ^ y` | Bitwise XOR: 1 where the bits are different |
| `^x` | Bitwise complement (NOT): each bit is inverted. Go has no `~x` operator. |
| `x &^ y` | Bit clear, see [Bit clear](#bit-clear) |

```go body imports=fmt
a, b := 0b1100, 0b1010
fmt.Printf("%04b %04b %04b\n", a&b, a|b, a^b)
var u uint8 = 0b0000_1111
fmt.Printf("%08b\n", ^u)
// Output:
// 1000 1110 0110
// 11110000
```

**Watch out:** `^` is XOR with two operands and complement with one operand. `|` also joins type terms in a constraint, see [Generics](./generics).

<DocLink href="https://go.dev/ref/spec#Arithmetic_operators" />

## Bit clear (`&^`): AND NOT {#bit-clear}

`x &^ y` clears in `x` each bit that is set in `y`. It is the same as `x & (^y)`.

| Form | Meaning |
|---|---|
| `x &^ y` | Bits of `x` with the bits of `y` set to 0 |
| `flags &^= f` | Turns off flag `f` |
| `flags \|= f` | Turns on flag `f` |
| `flags&f != 0` | Tests flag `f` |

```go body imports=fmt
flags := 0b1111
mask := 0b0101
fmt.Printf("%04b\n", flags&^mask)
flags &^= 0b1000
fmt.Printf("%04b %v\n", flags, flags&0b0010 != 0)
// Output:
// 1010
// 0111 true
```

<DocLink href="https://go.dev/ref/spec#Arithmetic_operators" />

## Shift operators: left shift (`<<`), right shift (`>>`) {#shifts}

A shift moves the bits of an integer to the left or the right by a count.

| Form | Meaning |
|---|---|
| `x << n` | Shifts left. The same as `x * 2^n` without overflow. |
| `x >> n` | Shifts right. A signed `x` keeps its sign: arithmetic shift. |
| `n` | An integer type, signed or unsigned. A negative count causes a run-time panic. |
| `n >= bit size` | The result is 0, or -1 for a negative signed `x` shifted right |
| `1 << n` with no type context | The untyped constant `1` gets the type that the context needs |

```go body imports=fmt
var u uint8 = 0b1000_0001
fmt.Printf("%08b %08b\n", u<<1, u>>1)
x, n := -16, 2
fmt.Println(1<<10, x>>n, x>>63)
var one uint8 = 1
k := 8
fmt.Println(one << k)
// Output:
// 00000010 01000000
// 1024 -4 -1
// 0
```

```go norun
// norun: does not compile
// error: shifted operand 1 (type float64) must be integer
package main

func main() {
	n := 2
	var f float64 = 1 << n
	_ = f
}
```

**Watch out:** In a non-constant shift, an untyped constant on the left gets the type from the context. A float context does not compile.

<DocLink href="https://go.dev/ref/spec#Arithmetic_operators" />

## Unary operators (`+`, `-`, `!`, `^`, `*`, `&`, `<-`) {#unary}

A unary operator has one operand. Unary operators bind tighter than all binary operators.

| Form | Meaning |
|---|---|
| `+x` | The value of `x` (identity) |
| `-x` | Negation |
| `!b` | Logical NOT of a boolean |
| `^x` | Bitwise complement of an integer |
| `*p` | Dereference: the variable that pointer `p` points to |
| `&x` | Address of `x` |
| `<-ch` | Receive a value from channel `ch` |

```go body imports=fmt
x := 5
ok := false
p := &x
ch := make(chan int, 1)
ch <- 7
fmt.Println(+x, -x, !ok, ^x, *p, <-ch)
// Output:
// 5 -5 true -6 5 7
```

<DocLink href="https://go.dev/ref/spec#Operators" />

## Comparison operators: equal (`==`), not equal (`!=`), less (`<`), less or equal (`<=`), greater (`>`), greater or equal (`>=`) {#comparison}

A comparison returns an untyped boolean. `==` and `!=` need comparable operands. `<`, `<=`, `>`, `>=` need ordered operands.

| Form | Meaning |
|---|---|
| `x == y`, `x != y` | Equality: booleans, numbers, strings, pointers, channels, interfaces, structs, arrays |
| `x < y`, `x <= y`, `x > y`, `x >= y` | Order: integers, floats, and strings |
| `s < t` with strings | Compares bytes, one by one (lexical order) |
| `s == nil` | Slices, maps, and functions compare only to `nil` |

```go body imports=fmt
a, b := 1, 2
fmt.Println(a == b, a != b, a < b, a <= b, a > b, a >= b)
s, t := "apple", "banana"
fmt.Println(s < t, "Z" < "a")
type P struct{ X int }
var err error
fmt.Println(P{1} == P{1}, err == nil)
// Output:
// false true true true false false
// true true
// true true
```

**Watch out:** `NaN == NaN` is false. Comparing two interface values with non-comparable dynamic types causes a run-time panic.

<DocLink href="https://go.dev/ref/spec#Comparison_operators" />

## Logical operators: AND (`&&`), OR (`||`), NOT (`!`) {#logical}

Logical operators combine boolean values. `&&` and `||` evaluate the right operand only when it is necessary.

| Form | Meaning |
|---|---|
| `a && b` | True when both are true. If `a` is false, `b` is not evaluated. |
| `a \|\| b` | True when at least one is true. If `a` is true, `b` is not evaluated. |
| `!a` | Logical NOT |
| `p != nil && p.ok` | Short-circuit protects the second operand |

```go body imports=fmt
calls := 0
check := func(v bool) bool {
	calls++
	return v
}
fmt.Println(check(false) && check(true)) // right side is not evaluated
fmt.Println(check(true) || check(false))
fmt.Println(!check(false))
fmt.Println(calls)
// Output:
// false
// true
// true
// 3
```

**Watch out:** Go has no implicit truth values. Write `n != 0` and `p != nil`, not `n` or `p`.

<DocLink href="https://go.dev/ref/spec#Logical_operators" />

## Increment and decrement statements (`++`, `--`) {#inc-dec}

`x++` adds 1 to `x`, and `x--` subtracts 1. Both are statements, not expressions.

| Form | Meaning |
|---|---|
| `x++` | The same as `x += 1` |
| `x--` | The same as `x -= 1` |
| `s[i]++`, `m[k]++`, `p.n++` | The operand must be addressable or a map index |
| `++x`, `y := x++` | Not allowed: there is no prefix form, and no value |

```go body imports=fmt
i := 0
i++
i++
i--
s := []int{1, 2}
s[0]++
m := map[string]int{}
m["k"]++
fmt.Println(i, s, m)
// Output:
// 1 [2 2] map[k:1]
```

```go norun
// norun: does not compile
// error: syntax error
package main

func main() {
	i := 0
	j := i++
	_ = j
}
```

<DocLink href="https://go.dev/ref/spec#IncDec_statements" />

## Assignment operators (`+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`, `^=`, `<<=`, `>>=`, `&^=`) {#assignment-operators}

`x op= y` computes `x op y` and assigns the result to `x`. It evaluates `x` only once.

| Form | Meaning |
|---|---|
| `x += y`, `x -= y`, `x *= y`, `x /= y`, `x %= y` | Arithmetic and assign. `+=` also works on strings. |
| `x &= y`, `x \|= y`, `x ^= y`, `x &^= y` | Bitwise and assign |
| `x <<= n`, `x >>= n` | Shift and assign |
| `a, b += 1, 2` | Not allowed: an assignment operator takes one operand on each side |

```go body imports=fmt
x := 10
x += 5
x -= 3
x *= 2
x /= 4
x %= 4
fmt.Println(x)
// Output:
// 2
```

```go body imports=fmt
b := 0b1100
b &= 0b1010
b |= 0b0001
b ^= 0b1111
b <<= 2
b >>= 1
b &^= 0b0100
fmt.Printf("%04b\n", b)
// Output:
// 1000
```

<DocLink href="https://go.dev/ref/spec#Assignment_statements" />

## Address operator (`&`) and dereference (`*`) {#address-and-dereference}

`&x` gives a pointer to `x`. `*p` gives the variable that the pointer `p` points to.

| Form | Meaning |
|---|---|
| `&x` | Pointer to an addressable operand: a variable, a field, a slice or array element |
| `&T{...}` | Pointer to a new composite literal. This is an exception to the addressable rule. |
| `*p` | The variable that `p` points to. You can read it and assign to it. |
| `p.f` | The same as `(*p).f` for a pointer to a struct |
| `&m[k]` | Not allowed: map elements are not addressable |

```go body imports=fmt
x := 1
p := &x
*p = 2
type T struct{ N int }
t := &T{N: 3}
t.N++ // the same as (*t).N++
q := &[]int{1, 2}
fmt.Println(x, *p, t.N, (*q)[1])
// Output:
// 2 2 4 2
```

**Watch out:** Dereference of a nil pointer causes a run-time panic. See [Pointers](./pointers) for more.

<DocLink href="https://go.dev/ref/spec#Address_operators" />

## Receive operator (`<-`) {#receive}

`<-ch` waits for a value from channel `ch` and returns it.

| Form | Meaning |
|---|---|
| `v := <-ch` | Receives one value |
| `v, ok := <-ch` | `ok` is false when the channel is closed and empty |
| `<-ch` | Receives and discards the value |
| `ch <- v` | Send statement, not an operator expression |

```go body imports=fmt
ch := make(chan string, 2)
ch <- "a"
ch <- "b"
close(ch)
v := <-ch
w, ok := <-ch
_, ok2 := <-ch
fmt.Println(v, w, ok, ok2)
// Output:
// a b true false
```

**Watch out:** A receive from a nil channel blocks forever. See [Goroutines and channels](./goroutines-and-channels).

<DocLink href="https://go.dev/ref/spec#Receive_operator" />
