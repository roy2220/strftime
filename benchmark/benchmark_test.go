package benchmark

import (
	"fmt"
	"testing"
	"time"

	itchyny_timefmt_go "github.com/itchyny/timefmt-go"
	lestrrat_go_strftime "github.com/lestrrat-go/strftime"
	roy2220_strftime "github.com/roy2220/strftime"
	"github.com/stretchr/testify/require"
)

var testCases = []struct {
	Name      string
	Format    string
	StdLayout string
}{
	{"DateOnly", "%Y-%m-%d", "2006-01-02"},
	{"TimeOnly", "%H:%M:%S", "15:04:05"},
	{"ISO8601_Explicit", "%Y-%m-%dT%H:%M:%S%z", "2006-01-02T15:04:05-0700"},
	{"ISO8601_Shorthand", "%FT%T%z", "2006-01-02T15:04:05-0700"},
	{"CommonSpecifiers", "%A %a %B %b %d %H %I %M %m %p %S %Y %y %Z", "Monday Mon January Jan 02 15 03 04 01 PM 05 2006 06 MST"},
}

var times = [...]time.Time{
	time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
	time.Date(2023, 12, 31, 12, 0, 0, 0, time.UTC),
	time.Date(2021, 1, 3, 9, 7, 3, 0, time.FixedZone("X", 5*3600+1800)),
}

func BenchmarkFormatTime(b *testing.B) {
	timeFormatterFactories := []struct {
		Name string
		New  func(format string, stdLayout string) func(t time.Time) string
	}{
		{"stdlib", func(format string, stdLayout string) func(t time.Time) string {
			return func(t time.Time) string {
				return t.Format(stdLayout)
			}
		}},
		{"lestrrat_go_strftime", func(format string, stdLayout string) func(t time.Time) string {
			f, err := lestrrat_go_strftime.New(format)
			require.NoError(b, err)
			return func(t time.Time) string {
				return f.FormatString(t)
			}
		}},
		{"itchyny_timefmt_go", func(format string, stdLayout string) func(t time.Time) string {
			return func(t time.Time) string {
				return itchyny_timefmt_go.Format(t, format)
			}
		}},
		{"roy2220_strftime", func(format string, stdLayout string) func(t time.Time) string {
			f, err := roy2220_strftime.Compile(format)
			require.NoError(b, err)
			return func(t time.Time) string {
				return f.FormatTime(t)
			}
		}},
	}

	for _, tc := range testCases {
		for _, tt := range times {
			var firstOutput string
			for i, f := range timeFormatterFactories {
				a := f.New(tc.Format, tc.StdLayout)
				output := a(tt)
				if i == 0 {
					firstOutput = output
				} else {
					require.Equal(b, firstOutput, output,
						"%s @ %s: inconsistent output from %s", tc.Name, tt, f.Name)
				}
			}
		}
	}

	for _, tc := range testCases {
		for _, f := range timeFormatterFactories {
			for i, tt := range times {
				b.Run(fmt.Sprintf("%s/%s/time%d", tc.Name, f.Name, i+1), func(b *testing.B) {
					b.ReportAllocs()

					a := f.New(tc.Format, tc.StdLayout)
					for b.Loop() {
						a(tt)
					}
				})
			}
		}
	}
}

func BenchmarkAppendTime(b *testing.B) {
	timeAppenderFactories := []struct {
		Name string
		New  func(format string, stdLayout string) func(buf []byte, t time.Time) []byte
	}{
		{"stdlib", func(format string, stdLayout string) func(buf []byte, t time.Time) []byte {
			return func(buf []byte, t time.Time) []byte {
				return t.AppendFormat(buf, stdLayout)
			}
		}},
		{"lestrrat_go_strftime", func(format string, stdLayout string) func(buf []byte, t time.Time) []byte {
			f, err := lestrrat_go_strftime.New(format)
			require.NoError(b, err)
			return func(buf []byte, t time.Time) []byte {
				return f.FormatBuffer(buf, t)
			}
		}},
		{"itchyny_timefmt_go", func(format string, stdLayout string) func(buf []byte, t time.Time) []byte {
			return func(buf []byte, t time.Time) []byte {
				return itchyny_timefmt_go.AppendFormat(buf, t, format)
			}
		}},
		{"roy2220_strftime", func(format string, stdLayout string) func(buf []byte, t time.Time) []byte {
			f, err := roy2220_strftime.Compile(format)
			require.NoError(b, err)
			return func(buf []byte, t time.Time) []byte {
				return f.AppendTime(buf, t)
			}
		}},
	}

	for _, tc := range testCases {
		for _, tt := range times {
			var firstOutput string
			for i, f := range timeAppenderFactories {
				a := f.New(tc.Format, tc.StdLayout)
				output := string(a(nil, tt))
				if i == 0 {
					firstOutput = output
				} else {
					require.Equal(b, firstOutput, output,
						"%s @ %s: inconsistent output from %s", tc.Name, tt, f.Name)
				}
			}
		}
	}

	for _, tc := range testCases {
		for _, f := range timeAppenderFactories {
			for i, tt := range times {
				b.Run(fmt.Sprintf("%s/%s/time%d", tc.Name, f.Name, i+1), func(b *testing.B) {
					b.ReportAllocs()

					a := f.New(tc.Format, tc.StdLayout)
					var buf []byte
					for b.Loop() {
						buf = a(buf[:0], tt)
					}
				})
			}
		}
	}
}
