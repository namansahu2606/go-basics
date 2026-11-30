# go-basics

Small Go programs written while learning Go, one per chapter. Each program lives in its own folder under `cmd/`.

## Requirements

- Go 1.27 or newer

## Setup

```bash
git clone git@github.com:namansahu2606/go-basics.git
cd go-basics
```

To create the module from scratch instead:

```bash
mkdir go-basics && cd go-basics
go mod init github.com/namansahu2606/go-basics
mkdir -p cmd/profile cmd/temperature
```

## Programs

| Program | What it does | Run |
|---|---|---|
| `cmd/profile` | Prints a profile sentence and the type of each value | `go run ./cmd/profile` |
| `cmd/temperature` | Converts Celsius to Fahrenheit | `go run ./cmd/temperature 37` |

## Check

```bash
go vet ./...
```

## Word frequency

`cmd/wordfreq` prints the ten most frequent words in a text file, highest count first:

```bash
go run ./cmd/wordfreq testdata/paragraph.txt
```

```
 1. the          11
 2. a            5
 3. and          4
 4. go           4
 5. in           3
 6. map          3
 7. simple       3
 8. slice        3
 9. words        3
10. you          3
```

Words with the same count are listed alphabetically.

## collections package

| Function | Example | Result |
|---|---|---|
| `RotateLeft(s []int, n int) []int` | `RotateLeft([]int{1,2,3,4,5}, 2)` | `[3 4 5 1 2]` |
| | `RotateLeft([]int{1,2,3,4,5}, 7)` | `[3 4 5 1 2]` |
| `Unique(s []string) []string` | `Unique([]string{"a","b","a","c","b"})` | `[a b c]` |

## Note: the shared backing array trap

A slice doesn't hold its own data. It points into an underlying array. Slicing an array (or another slice) gives you a view of the **same memory**, so writing through the slice changes the original:

```go
arr := [5]int{1, 2, 3, 4, 5}
s := arr[1:3]
s[0] = 99
fmt.Println("array:", arr)
fmt.Println("slice:", s)
```

```
array: [1 99 3 4 5]
slice: [99 3]
```

`arr[1]` became `99` even though only `s` was changed.

**Fix:** `copy` the elements into a new slice, so it has its own backing array:

```go
arr2 := [5]int{1, 2, 3, 4, 5}
c := make([]int, 2)
copy(c, arr2[1:3])
c[0] = 99
fmt.Println("array:", arr2)
fmt.Println("copy: ", c)
```

```
array: [1 2 3 4 5]
copy:  [99 3]
```

The original array is untouched. Run both with `go run ./cmd/slicetrap`.

Look out for this in reviews: it bites when a function keeps or modifies a sub-slice of its input, or when `append` writes into spare capacity that another slice still uses.
