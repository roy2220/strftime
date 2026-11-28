package benchmark

import (
	"testing"
	"time"

	itchyny_timefmt_go "github.com/itchyny/timefmt-go"
	lestrrat_go_strftime "github.com/lestrrat-go/strftime"
	roy2220_strftime "github.com/roy2220/strftime"
	"github.com/stretchr/testify/require"
)

func BenchmarkAppendTime(b *testing.B) {
	testCases := []struct {
		Name   string
		Format string
	}{
		{"Short", "%Y-%m-%d"},
		{"Medium", "%Y-%m-%dT%H:%M:%S%z"},
		{"Long", "%A,%a,%B,%b,%C,%c,%D,%d,%e,%F,%H,%h,%I,%j,%M,%m,%n,%p,%R,%r,%S,%T,%t,%U,%u,%V,%W,%w,%X,%x,%Y,%y,%Z,%z"},
	}

	timeAppenderFactories := []struct {
		Name string
		New  func(format string) func(buf []byte, t time.Time) []byte
	}{
		{"roy2220_strftime", func(format string) func(buf []byte, t time.Time) []byte {
			f, err := roy2220_strftime.Compile(format)
			require.NoError(b, err)
			return func(buf []byte, t time.Time) []byte {
				return f.AppendTime(buf, t)
			}
		}},
		{"lestrrat_go_strftime", func(format string) func(buf []byte, t time.Time) []byte {
			f, err := lestrrat_go_strftime.New(format)
			require.NoError(b, err)
			return func(buf []byte, t time.Time) []byte {
				return f.FormatBuffer(buf, t)
			}
		}},
		{"itchyny_timefmt_go", func(format string) func(buf []byte, t time.Time) []byte {
			return func(buf []byte, t time.Time) []byte {
				return itchyny_timefmt_go.AppendFormat(buf, t, format)
			}
		}},
	}

	now := time.Now()
	for _, tc := range testCases {
		var firstOutput string
		for i, f := range timeAppenderFactories {
			a := f.New(tc.Format)
			output := string(a(nil, now))
			if i == 0 {
				firstOutput = output
			} else {
				require.Equal(b, firstOutput, output, "inconstant output from %s", f.Name)
			}
		}
	}

	for _, tc := range testCases {
		for _, f := range timeAppenderFactories {
			b.Run(tc.Name+"/"+f.Name, func(b *testing.B) {
				b.ReportAllocs()

				a := f.New(tc.Format)
				var buf []byte
				for b.Loop() {
					buf = a(buf[:0], now)
				}
			})
		}
	}
}
