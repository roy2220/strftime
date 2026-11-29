// Package strftime provides a compact and efficient implementation of strftime.
package strftime

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"
	"unsafe"
)

// Formatter formats time.Time values according to a strftime-style format
// compiled by Compile. A Formatter is immutable and safe for concurrent use.
type Formatter struct{ parts []part }

type part struct {
	Appender appender
	Literal  string
}

type appender func(buffer []byte, t time.Time) []byte

var (
	convSpec2Format = map[byte]string{
		'c': "%a %b %e %H:%M:%S %Y", // POSIX locale
		'D': "%m/%d/%y",
		'F': "%Y-%m-%d",
		'h': "%b",
		'r': "%I:%M:%S %p", // POSIX locale
		'R': "%H:%M",
		'T': "%H:%M:%S",
		'v': "%e-%b-%Y",
		'x': "%m/%d/%y", // POSIX locale
		'X': "%H:%M:%S", // POSIX locale
	}
	convSpec2Char     = map[byte]byte{'%': '%', 'n': '\n', 't': '\t'}
	convSpec2Appender = map[byte]appender{
		'a': func(buffer []byte, t time.Time) []byte {
			return append(buffer, weekdayNames[t.Weekday()][:3]...)
		},
		'A': func(buffer []byte, t time.Time) []byte {
			return append(buffer, weekdayNames[t.Weekday()]...)
		},
		'b': func(buffer []byte, t time.Time) []byte {
			return append(buffer, monthNames[t.Month()-1][:3]...)
		},
		'B': func(buffer []byte, t time.Time) []byte {
			return append(buffer, monthNames[t.Month()-1]...)
		},
		'C': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Year())/100, 2, '0')
		},
		'd': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Day()), 2, '0')
		},
		'e': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Day()), 2, ' ')
		},
		'g': func(buffer []byte, t time.Time) []byte {
			year, _ := t.ISOWeek()
			return appendSmallInt(buffer, int64(year)%100, 2, '0')
		},
		'G': func(buffer []byte, t time.Time) []byte {
			year, _ := t.ISOWeek()
			return appendSmallInt(buffer, int64(year), 4, '0')
		},
		'H': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Hour()), 2, '0')
		},
		'I': func(buffer []byte, t time.Time) []byte {
			n := int64(t.Hour())
			n = (n+24-1)%24%12 + 1
			return appendSmallInt(buffer, n, 2, '0')
		},
		'j': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.YearDay()), 3, '0')
		},
		'k': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Hour()), 2, ' ')
		},
		'l': func(buffer []byte, t time.Time) []byte {
			n := int64(t.Hour())
			n = (n+24-1)%24%12 + 1
			return appendSmallInt(buffer, n, 2, ' ')
		},
		'm': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Month()), 2, '0')
		},
		'M': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Minute()), 2, '0')
		},
		'p': func(buffer []byte, t time.Time) []byte {
			var c byte
			if t.Hour() < 12 {
				c = 'A'
			} else {
				c = 'P'
			}
			return append(buffer, c, 'M')
		},
		's': func(buffer []byte, t time.Time) []byte {
			return strconv.AppendInt(buffer, t.Unix(), 10)
		},
		'S': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Second()), 2, '0')
		},
		'u': func(buffer []byte, t time.Time) []byte {
			n := int64(t.Weekday())
			n = (n+7-1)%7 + 1
			return appendSmallInt(buffer, n, 0, 0)
		},
		'U': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(nthWeekOfYear(t, time.Sunday)), 2, '0')
		},
		'V': func(buffer []byte, t time.Time) []byte {
			_, week := t.ISOWeek()
			return appendSmallInt(buffer, int64(week), 2, '0')
		},
		'w': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Weekday()), 0, 0)
		},
		'W': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(nthWeekOfYear(t, time.Monday)), 2, '0')
		},
		'y': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Year())%100, 2, '0')
		},
		'Y': func(buffer []byte, t time.Time) []byte {
			return appendSmallInt(buffer, int64(t.Year()), 4, '0')
		},
		'z': func(buffer []byte, t time.Time) []byte {
			_, offset := t.Zone()
			if offset < 0 {
				buffer = append(buffer, '-')
				offset = -offset
			} else {
				buffer = append(buffer, '+')
			}
			buffer = appendSmallInt(buffer, int64(offset/3600), 2, '0')
			buffer = appendSmallInt(buffer, int64(offset%3600/60), 2, '0')
			return buffer
		},
		'Z': func(buffer []byte, t time.Time) []byte {
			zone, _ := t.Zone()
			return append(buffer, zone...)
		},
	}
)

var (
	weekdayNames = [...]string{0: "Sunday", 1: "Monday", 2: "Tuesday", 3: "Wednesday", 4: "Thursday", 5: "Friday", 6: "Saturday"}
	monthNames   = [...]string{0: "January", 1: "February", 2: "March", 3: "April", 4: "May", 5: "June", 6: "July", 7: "August", 8: "September", 9: "October", 10: "November", 11: "December"}
)

func appendSmallInt(buffer []byte, n int64, width int, padding byte) []byte {
	s := n >> 63
	u := uint64(n)
	if s < 0 {
		u = -u
		width--
	}
	v := uint64(1)
	w := 1
	for {
		vv := v * 10
		if u < vv {
			break
		}
		v = vv
		w++
	}
	if width > w {
		if s < 0 && padding == '0' {
			buffer = append(buffer, '-')
			s = 0
		}
		for range width - w {
			buffer = append(buffer, padding)
		}
	}
	if s < 0 {
		buffer = append(buffer, '-')
	}
	w--
	switch w {
	default:
		for {
			buffer, u = append(buffer, byte('0'+u/v)), u%v
			if w == 5 {
				break
			}
			v /= 10
			w--
		}
		fallthrough
	case 4:
		buffer, u = append(buffer, byte('0'+u/10000)), u%10000
		fallthrough
	case 3:
		buffer, u = append(buffer, byte('0'+u/1000)), u%1000
		fallthrough
	case 2:
		buffer, u = append(buffer, byte('0'+u/100)), u%100
		fallthrough
	case 1:
		buffer, u = append(buffer, byte('0'+u/10)), u%10
		fallthrough
	case 0:
		return append(buffer, byte('0'+u))
	}
}

func nthWeekOfYear(t time.Time, firstDayOfWeek time.Weekday) int {
	weekdayOffset := (t.Weekday() + 7 - firstDayOfWeek) % 7
	days := t.YearDay() - 1 - int(weekdayOffset)
	if days < 0 {
		return 0
	}
	return 1 + days/7
}

var (
	// ErrUnterminatedConvSpec is returned (wrapped) by Compile when the
	// format ends with a lone '%'.
	ErrUnterminatedConvSpec = errors.New("strftime: unterminated conversion specification")
	// ErrUnsupportedConvSpec is returned (wrapped) by Compile when the
	// format contains an unknown conversion specification.
	ErrUnsupportedConvSpec = errors.New("strftime: unsupported conversion specification")
)

// Compile parses a strftime-style format and returns a reusable Formatter.
// Locale-dependent specifications use the POSIX locale. It returns an error
// wrapping ErrUnterminatedConvSpec or ErrUnsupportedConvSpec if the format is
// invalid.
func Compile(format string) (*Formatter, error) {
	var parts []part
	var literals []byte
	literalOffset := 0
	type LiteralFixup struct{ PartIndex, Offset, Length int }
	var literalFixups []LiteralFixup
	flushLiteral := func() {
		nextLiteralOffset := len(literals)
		if literalOffset == nextLiteralOffset {
			return
		}
		parts = append(parts, part{Literal: "N/A"})
		literalFixups = append(literalFixups, LiteralFixup{
			PartIndex: len(parts) - 1,
			Offset:    literalOffset,
			Length:    nextLiteralOffset - literalOffset,
		})
		literalOffset = nextLiteralOffset
	}

	var walk func(string) error
	walk = func(format string) error {
		for i, n := 0, len(format); i < n; {
			c := format[i]
			i++
			if c != '%' {
				literals = append(literals, c)
				continue
			}
			if i == n {
				return fmt.Errorf("%w: %%", ErrUnterminatedConvSpec)
			}
			c = format[i]
			i++
			if subFormat := convSpec2Format[c]; subFormat != "" {
				if err := walk(subFormat); err != nil {
					return err
				}
				continue
			}
			if c := convSpec2Char[c]; c != 0 {
				literals = append(literals, c)
				continue
			}
			if appender := convSpec2Appender[c]; appender != nil {
				flushLiteral()
				parts = append(parts, part{Appender: appender})
				continue
			}
			r, _ := utf8.DecodeRuneInString(format[i-1:])
			return fmt.Errorf("%w: %%%c", ErrUnsupportedConvSpec, r)
		}
		return nil
	}
	if err := walk(format); err != nil {
		return nil, err
	}
	flushLiteral()

	for _, f := range literalFixups {
		parts[f.PartIndex].Literal = b2s(literals[f.Offset : f.Offset+f.Length])
	}
	return &Formatter{parts: parts}, nil
}

func b2s(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

var bufferPool = sync.Pool{New: func() any { return new([]byte) }}

// FormatTime returns t formatted according to the compiled format.
func (f *Formatter) FormatTime(t time.Time) string {
	bufferPtr := bufferPool.Get().(*[]byte)
	buffer := *bufferPtr
	defer func() {
		*bufferPtr = buffer
		bufferPool.Put(bufferPtr)
	}()
	buffer = f.AppendTime(buffer[:0], t)
	return string(buffer)
}

// AppendTime appends t formatted according to the compiled format to buffer and
// returns the extended buffer. It avoids allocating the result string.
func (f *Formatter) AppendTime(buffer []byte, t time.Time) []byte {
	for _, part := range f.parts {
		if appender := part.Appender; appender != nil {
			buffer = appender(buffer, t)
		} else {
			switch s := part.Literal; len(s) {
			case 0:
				panic("unreachable")
			case 1:
				buffer = append(buffer, s[0])
			case 2:
				buffer = append(buffer, s[0], s[1])
			case 3:
				buffer = append(buffer, s[0], s[1], s[2])
			case 4:
				buffer = append(buffer, s[0], s[1], s[2], s[3])
			case 5:
				buffer = append(buffer, s[0], s[1], s[2], s[3], s[4])
			default:
				buffer = append(buffer, s...)
			}
		}
	}
	return buffer
}
