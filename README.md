# strftime

[![Go Reference](https://pkg.go.dev/badge/github.com/roy2220/strftime.svg)](https://pkg.go.dev/github.com/roy2220/strftime)
[![Coverage](./.badges/coverage.svg)](#)

A performance-oriented implementation of `strftime` for Go.

> [!NOTE]
> The source code is handcrafted by a human. AI only assisted with docs and tests. No AI slop.

## Why Yet Another `strftime` Implementation?

This started as a question: how fast and compact can a `strftime` implementation
in Go be? The result is a ~400-line implementation that is among the fastest in
Go.

On Apple Silicon (arm64), it is faster than
[lestrrat-go/strftime](https://github.com/lestrrat-go/strftime) and slightly
faster than [itchyny/timefmt-go](https://github.com/itchyny/timefmt-go). To run
the benchmarks:

```bash
(cd ./benchmark && go test -bench=. -benchtime=1s -run '^$')
```

## Usage

```go
package main

import (
    "fmt"
    "time"

    "github.com/roy2220/strftime"
)

func main() {
    now := time.Date(2026, 11, 8, 14, 5, 32, 0, time.UTC)

    // A Formatter is immutable and safe for concurrent use, so compile a
    // format once and reuse it.
    formatter, err := strftime.Compile("%Y-%m-%dT%H:%M:%S%z")
    if err != nil {
        panic(err)
    }
    fmt.Println(formatter.FormatTime(now))

    // To avoid allocating a result string, use AppendTime with your
    // own buffer:
    buf := append([]byte(nil), "PREFIX "...)
    buf = formatter.AppendTime(buf, now)
    fmt.Println(string(buf))

    // Output:
    // 2026-11-08T14:05:32+0000
    // PREFIX 2026-11-08T14:05:32+0000
}
```

## Supported Conversion Specifications

Locale-dependent specifications use the POSIX (`C`) locale. `%E*` and `%O*` modifiers are not supported.

| Spec | Description                                                    | Example                    |
|------|----------------------------------------------------------------|----------------------------|
| `%a` | Abbreviated weekday name                                       | `Mon`                      |
| `%A` | Full weekday name                                              | `Monday`                   |
| `%b` | Abbreviated month name                                         | `Jan`                      |
| `%B` | Full month name                                                | `January`                  |
| `%c` | Date and time, equivalent to `%a %b %e %H:%M:%S %Y`            | `Mon Jan  2 15:04:05 2006` |
| `%C` | Century (year / 100), zero-padded to 2 digits                  | `20`                       |
| `%d` | Day of month, zero-padded (01–31)                              | `02`                       |
| `%D` | Equivalent to `%m/%d/%y`                                       | `01/02/06`                 |
| `%e` | Day of month, space-padded ( 1–31)                             | ` 2`                       |
| `%F` | Equivalent to `%Y-%m-%d`                                       | `2006-01-02`               |
| `%g` | ISO 8601 week-based year without century (00–99)               | `06`                       |
| `%G` | ISO 8601 week-based year, zero-padded to at least 4 digits     | `2006`                     |
| `%h` | Same as `%b`                                                   | `Jan`                      |
| `%H` | Hour, 24-hour clock, zero-padded (00–23)                       | `15`                       |
| `%I` | Hour, 12-hour clock, zero-padded (01–12)                       | `03`                       |
| `%j` | Day of year, zero-padded (001–366)                             | `002`                      |
| `%k` | Hour, 24-hour clock, space-padded ( 0–23)                      | `15`                       |
| `%l` | Hour, 12-hour clock, space-padded ( 1–12)                      | ` 3`                       |
| `%m` | Month, zero-padded (01–12)                                     | `01`                       |
| `%M` | Minute, zero-padded (00–59)                                    | `04`                       |
| `%n` | Newline                                                        |                            |
| `%p` | `AM` or `PM`                                                   | `PM`                       |
| `%r` | 12-hour time, equivalent to `%I:%M:%S %p`                      | `03:04:05 PM`              |
| `%R` | Equivalent to `%H:%M`                                          | `15:04`                    |
| `%s` | Seconds since the Unix epoch                                   | `1136239445`               |
| `%S` | Second, zero-padded (00–59)                                    | `05`                       |
| `%t` | Tab                                                            |                            |
| `%T` | Equivalent to `%H:%M:%S`                                       | `15:04:05`                 |
| `%u` | ISO 8601 weekday, Monday = 1 (1–7)                             | `1`                        |
| `%U` | Week of year, Sunday as first day of week (00–53)              | `01`                       |
| `%v` | Equivalent to `%e-%b-%Y`                                       | ` 2-Jan-2006`              |
| `%V` | ISO 8601 week number (01–53)                                   | `01`                       |
| `%w` | Weekday, Sunday = 0 (0–6)                                      | `1`                        |
| `%W` | Week of year, Monday as first day of week (00–53)              | `01`                       |
| `%x` | Date, equivalent to `%m/%d/%y`                                 | `01/02/06`                 |
| `%X` | Time, equivalent to `%H:%M:%S`                                 | `15:04:05`                 |
| `%y` | Year without century, zero-padded (00–99)                      | `06`                       |
| `%Y` | Year, zero-padded to at least 4 digits                         | `2006`                     |
| `%z` | UTC offset as `±hhmm`                                          | `-0700`                    |
| `%Z` | Time zone abbreviation                                         | `MST`                      |
| `%%` | A literal `%`                                                  | `%`                        |

### Padding Flags

As a GNU/glibc-style extension, a flag may be placed between `%` and the conversion character to override the default padding of numeric fields:

| Flag | Effect                                | Example (`%d`, day = 2) |
|------|---------------------------------------|-------------------------|
| `-`  | Do not pad                            | `%-d` → `2`             |
| `_`  | Pad with spaces                       | `%_d` → ` 2`            |
| `0`  | Pad with zeros                        | `%0d` → `02`            |

Without a flag, each specification uses its default: `%e`, `%k` and `%l` are space-padded, and all other numeric specifications are zero-padded.

## License

MIT
