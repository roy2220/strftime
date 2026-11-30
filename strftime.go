// Package strftime provides a performance-oriented implementation of strftime
// for Go.
package strftime

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"time"
	"unicode/utf8"
	"unsafe"
)

// Formatter formats time.Time values according to a strftime-style format
// compiled by Compile. A Formatter is immutable and safe for concurrent use.
type Formatter struct {
	parts      []part
	needsDate  bool
	needsClock bool
}

type part struct {
	Type    partType
	Padding byte
	Literal string
}

type partType uint8

const (
	partLiteral partType = iota
	// partS(Substitution):
	partSa
	partSA
	partSb
	partSB
	partSC
	partSd
	partSe
	partSg
	partSG
	partSH
	partSI
	partSj
	partSk
	partSl
	partSm
	partSM
	partSp
	partSs
	partSS
	partSu
	partSU
	partSV
	partSw
	partSW
	partSy
	partSY
	partSz
	partSZ
)

const noPadding = '-'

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
	convSpec2PartType = map[byte]partType{
		'a': partSa, 'A': partSA, 'b': partSb, 'B': partSB, 'C': partSC, 'd': partSd, 'e': partSe,
		'g': partSg, 'G': partSG, 'H': partSH, 'I': partSI, 'j': partSj, 'k': partSk, 'l': partSl,
		'm': partSm, 'M': partSM, 'p': partSp, 's': partSs, 'S': partSS, 'u': partSu, 'U': partSU,
		'V': partSV, 'w': partSw, 'W': partSW, 'y': partSy, 'Y': partSY, 'z': partSz, 'Z': partSZ,
	}
)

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
		parts = append(parts, part{Type: partLiteral})
		literalFixups = append(literalFixups, LiteralFixup{
			PartIndex: len(parts) - 1,
			Offset:    literalOffset,
			Length:    nextLiteralOffset - literalOffset,
		})
		literalOffset = nextLiteralOffset
	}

	var partTypeSet uint64
	var walk func(string) error
	walk = func(format string) error {
		for i, n := 0, len(format); i < n; {
			c := format[i]
			i++
			if c != '%' {
				literals = append(literals, c)
				continue
			}
			j := i - 1
			if i == n {
				return fmt.Errorf("%w: %s", ErrUnterminatedConvSpec, format[j:])
			}
			c = format[i]
			i++
			var padding byte
			switch c {
			case '-':
				padding = noPadding
			case '_':
				padding = ' '
			case '0':
				padding = '0'
			}
			if padding != 0 {
				if i == n {
					return fmt.Errorf("%w: %s", ErrUnterminatedConvSpec, format[j:])
				}
				c = format[i]
				i++
			} else {
				switch c {
				case 'e', 'k', 'l':
					padding = ' '
				default:
					padding = '0'
				}
			}
			if subFormat, ok := convSpec2Format[c]; ok {
				if err := walk(subFormat); err != nil {
					return err
				}
				continue
			}
			if c, ok := convSpec2Char[c]; ok {
				literals = append(literals, c)
				continue
			}
			if partType, ok := convSpec2PartType[c]; ok {
				flushLiteral()
				parts = append(parts, part{Type: partType, Padding: padding})
				partTypeSet |= 1 << partType
				continue
			}
			r, _ := utf8.DecodeRuneInString(format[i-1:])
			return fmt.Errorf("%w: %s%c", ErrUnsupportedConvSpec, format[j:i-1], r)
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
	return &Formatter{
		parts:      parts,
		needsDate:  partTypeSet&((1<<partSC)|(1<<partSy)|(1<<partSY)|(1<<partSb)|(1<<partSB)|(1<<partSm)|(1<<partSd)|(1<<partSe)) != 0,
		needsClock: partTypeSet&((1<<partSH)|(1<<partSI)|(1<<partSk)|(1<<partSl)|(1<<partSp)|(1<<partSM)|(1<<partSS)) != 0,
	}, nil
}

func b2s(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

// FormatTime returns t formatted according to the compiled format.
func (f *Formatter) FormatTime(t time.Time) string {
	return string(f.AppendTime(make([]byte, 0, 64), t))
}

var (
	weekdayNames = [...]string{0: "Sunday", 1: "Monday", 2: "Tuesday", 3: "Wednesday", 4: "Thursday", 5: "Friday", 6: "Saturday"}
	monthNames   = [...]string{0: "January", 1: "February", 2: "March", 3: "April", 4: "May", 5: "June", 6: "July", 7: "August", 8: "September", 9: "October", 10: "November", 11: "December"}
)

// AppendTime appends t formatted according to the compiled format to buffer and
// returns the extended buffer. It avoids allocating the result string.
func (f *Formatter) AppendTime(buffer []byte, t time.Time) []byte {
	var year, day, hour, minute, second int
	var month time.Month
	if f.needsDate {
		year, month, day = t.Date()
	}
	if f.needsClock {
		hour, minute, second = t.Clock()
	}
	for _, part := range f.parts {
		padding := part.Padding
		switch part.Type {
		case partLiteral:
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
		case partSa:
			buffer = append(buffer, weekdayNames[t.Weekday()][:3]...)
		case partSA:
			buffer = append(buffer, weekdayNames[t.Weekday()]...)
		case partSb:
			buffer = append(buffer, monthNames[month-1][:3]...)
		case partSB:
			buffer = append(buffer, monthNames[month-1]...)
		case partSC:
			buffer = appendSmallInt(buffer, int64(year)/100, 2, padding)
		case partSd:
			buffer = appendSmallInt(buffer, int64(day), 2, padding)
		case partSe:
			buffer = appendSmallInt(buffer, int64(day), 2, padding)
		case partSg:
			isoYear, _ := t.ISOWeek()
			buffer = appendSmallInt(buffer, int64(isoYear)%100, 2, padding)
		case partSG:
			isoYear, _ := t.ISOWeek()
			buffer = appendSmallInt(buffer, int64(isoYear), 4, padding)
		case partSH:
			buffer = appendSmallInt(buffer, int64(hour), 2, padding)
		case partSI:
			n := int64(hour)
			n = (n+24-1)%24%12 + 1
			buffer = appendSmallInt(buffer, n, 2, padding)
		case partSj:
			buffer = appendSmallInt(buffer, int64(t.YearDay()), 3, padding)
		case partSk:
			buffer = appendSmallInt(buffer, int64(hour), 2, padding)
		case partSl:
			n := int64(hour)
			n = (n+24-1)%24%12 + 1
			buffer = appendSmallInt(buffer, n, 2, padding)
		case partSm:
			buffer = appendSmallInt(buffer, int64(month), 2, padding)
		case partSM:
			buffer = appendSmallInt(buffer, int64(minute), 2, padding)
		case partSp:
			if hour < 12 {
				buffer = append(buffer, 'A', 'M')
			} else {
				buffer = append(buffer, 'P', 'M')
			}
		case partSs:
			buffer = strconv.AppendInt(buffer, t.Unix(), 10)
		case partSS:
			buffer = appendSmallInt(buffer, int64(second), 2, padding)
		case partSu:
			n := int64(t.Weekday())
			n = (n+7-1)%7 + 1
			buffer = appendSmallInt(buffer, n, 0, 0)
		case partSU:
			buffer = appendSmallInt(buffer, int64(nthWeekOfYear(t, time.Sunday)), 2, padding)
		case partSV:
			_, week := t.ISOWeek()
			buffer = appendSmallInt(buffer, int64(week), 2, padding)
		case partSw:
			buffer = appendSmallInt(buffer, int64(t.Weekday()), 0, 0)
		case partSW:
			buffer = appendSmallInt(buffer, int64(nthWeekOfYear(t, time.Monday)), 2, padding)
		case partSy:
			buffer = appendSmallInt(buffer, int64(year)%100, 2, padding)
		case partSY:
			buffer = appendSmallInt(buffer, int64(year), 4, padding)
		case partSz:
			_, offset := t.Zone()
			i := len(buffer)
			if offset < 0 {
				buffer = append(buffer, '-')
				offset = -offset
			} else {
				buffer = append(buffer, '+')
			}
			buffer = appendSmallInt(buffer, int64((uint(offset)/3600*100)+(uint(offset)%3600/60)), 4, padding)
			if padding == ' ' {
				if j := i + bytes.LastIndexByte(buffer[i:], ' '); j >= i {
					buffer[j] = buffer[i]
					buffer[i] = ' '
				}
			}
		case partSZ:
			zone, _ := t.Zone()
			buffer = append(buffer, zone...)
		default:
			panic("unreachable")
		}
	}
	return buffer
}

func appendSmallInt(buffer []byte, n int64, width int, padding byte) []byte {
	s := n >> 63
	u := uint64(n)
	if s < 0 {
		u = -u
		width--
	}
	appendPrefix := func(w int) {
		if width > w && padding != noPadding {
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
	}
	if u < 1000 {
		if u < 10 {
			appendPrefix(1)
			return append(buffer, byte('0'+u))
		} else if u < 100 {
			appendPrefix(2)
			c2, u := byte('0'+u%10), u/10
			return append(buffer, byte('0'+u), c2)
		} else {
			appendPrefix(3)
			c3, u := byte('0'+u%10), u/10
			c2, u := byte('0'+u%10), u/10
			return append(buffer, byte('0'+u), c2, c3)
		}
	} else {
		if u < 10000 {
			appendPrefix(4)
			c4, u := byte('0'+u%10), u/10
			c3, u := byte('0'+u%10), u/10
			c2, u := byte('0'+u%10), u/10
			return append(buffer, byte('0'+u), c2, c3, c4)
		} else if u < 100000 {
			appendPrefix(5)
			c5, u := byte('0'+u%10), u/10
			c4, u := byte('0'+u%10), u/10
			c3, u := byte('0'+u%10), u/10
			c2, u := byte('0'+u%10), u/10
			return append(buffer, byte('0'+u), c2, c3, c4, c5)
		} else {
			w := 6
			for uu := u; ; {
				if uu < 1000000 {
					break
				}
				w++
				uu /= 10
			}
			appendPrefix(w)
			return strconv.AppendUint(buffer, u, 10)
		}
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
