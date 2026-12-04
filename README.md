# Advent of Code 2026

These are (going to be) my solutions for AOC 2026! I wanted to learn Go this time. After AOC, I might even try to figure out how to publish the AOC '26 solver as a module... or maybe not. 

Don't expect code quality or even all of the solutions, as I am learning Go for the first time here.

# How to add a new day solution module

Each day solution is its own module (so I can learn how modules work, and since it seems like the big thing with Go.)

Making a new solution module should be done like so:
```bash
mkdir dayN
cd dayN
go mod init hyperlynx/aoc2026/dayN
cd ..
go mod edit -replace hyperlynx/aoc2026/dayN=./dayN
go get hyperlynx/aoc2026/dayN
```

Then, you add it to the include block in `aoc.go`, and call its PartA and PartB methods, like so:

```go
package main

import (
	"fmt"
	...
	"hyperlynx/aoc2026/dayN"
)


func main() {
    ...
    dayN_input = load("puzzle_inputs/dayN")
    fmt.Println(dayN.PartA(dayN_input))
    fmt.Println(dayN.PartB(dayN_input))
}
```
