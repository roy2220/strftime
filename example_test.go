package strftime_test

import (
	"fmt"
	"time"

	"github.com/roy2220/strftime"
)

func ExampleFormatter() {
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
