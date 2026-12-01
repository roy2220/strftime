package strftime_test

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	. "github.com/roy2220/strftime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lineno() int {
	_, _, l, _ := runtime.Caller(1)
	return l
}

func TestFormatter_FormatTime(t *testing.T) {
	// Monday, 2006-01-02 22:04:05.123456789 UTC (same reference time as
	// lestrrat-go/strftime)
	ref := time.Unix(1136239445, 123456789).UTC()

	testCases := []struct {
		Lineno int
		Format string
		Time   time.Time
		Result string
	}{
		// empty and literal-only formats
		{
			Lineno: lineno(),
			Format: "",
			Time:   ref,
			Result: "",
		},
		{
			Lineno: lineno(),
			Format: "plain text",
			Time:   ref,
			Result: "plain text",
		},
		// %% %n %t
		{
			Lineno: lineno(),
			Format: "%%",
			Time:   ref,
			Result: "%",
		},
		{
			Lineno: lineno(),
			Format: "%n",
			Time:   ref,
			Result: "\n",
		},
		{
			Lineno: lineno(),
			Format: "%t",
			Time:   ref,
			Result: "\t",
		},
		{
			Lineno: lineno(),
			Format: "a%%b%nc%td",
			Time:   ref,
			Result: "a%b\nc\td",
		},
		// literal / conversion-spec adjacency
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   ref,
			Result: "2006",
		},
		{
			Lineno: lineno(),
			Format: "%Y%m%d",
			Time:   ref,
			Result: "20060102",
		},
		{
			Lineno: lineno(),
			Format: "prefix %Y",
			Time:   ref,
			Result: "prefix 2006",
		},
		{
			Lineno: lineno(),
			Format: "%Y suffix",
			Time:   ref,
			Result: "2006 suffix",
		},
		// abbreviated names concatenated with literals (from lestrrat-go
		// TestAbbreviatedNameLiteralSuffixes; 2024-02-06 is a Tuesday)
		{
			Lineno: lineno(),
			Format: "%aday",
			Time:   time.Date(2024, time.February, 6, 0, 0, 0, 0, time.UTC),
			Result: "Tueday",
		},
		{
			Lineno: lineno(),
			Format: "%ax",
			Time:   time.Date(2024, time.February, 6, 0, 0, 0, 0, time.UTC),
			Result: "Tuex",
		},
		{
			Lineno: lineno(),
			Format: "%buary",
			Time:   time.Date(2024, time.February, 6, 0, 0, 0, 0, time.UTC),
			Result: "Febuary",
		},
		{
			Lineno: lineno(),
			Format: "%bx",
			Time:   time.Date(2024, time.February, 6, 0, 0, 0, 0, time.UTC),
			Result: "Febx",
		},
		{
			Lineno: lineno(),
			Format: "%a day",
			Time:   time.Date(2024, time.February, 6, 0, 0, 0, 0, time.UTC),
			Result: "Tue day",
		},
		// verbatim "pm" inside the pattern (from lestrrat-go TestGHIssue5)
		{
			Lineno: lineno(),
			Format: "apm-test/logs/apm.log.%Y%m%d",
			Time:   time.Date(100, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "apm-test/logs/apm.log.01000101",
		},
		// multiple specs with literals in between (from lestrrat-go TestGHIssue9)
		{
			Lineno: lineno(),
			Format: "/full1/test2/to3/proveIssue9isfixed/11%C22/12345%Y%m%d.%H.log.%C.log",
			Time:   time.Date(2020, 1, 1, 1, 1, 1, 1, time.UTC),
			Result: "/full1/test2/to3/proveIssue9isfixed/112022/1234520200101.01.log.20.log",
		},
		// day and month names
		{
			Lineno: lineno(),
			Format: "%A %a %B %b %h",
			Time:   ref,
			Result: "Monday Mon January Jan Jan",
		},
		// %C
		{
			Lineno: lineno(),
			Format: "%C",
			Time:   ref,
			Result: "20",
		},
		{
			Lineno: lineno(),
			Format: "%C",
			Time:   time.Date(101, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "01",
		},
		{
			Lineno: lineno(),
			Format: "%C",
			Time:   time.Date(-299, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "-3",
		},
		// %c (POSIX locale)
		{
			Lineno: lineno(),
			Format: "%c",
			Time:   ref,
			Result: "Mon Jan  2 22:04:05 2006",
		},
		// %D %d %e %F
		{
			Lineno: lineno(),
			Format: "%D",
			Time:   ref,
			Result: "01/02/06",
		},
		{
			Lineno: lineno(),
			Format: "%d",
			Time:   ref,
			Result: "02",
		},
		{
			Lineno: lineno(),
			Format: "%e",
			Time:   ref,
			Result: " 2",
		},
		{
			Lineno: lineno(),
			Format: "%e",
			Time:   time.Date(2006, 1, 20, 0, 0, 0, 0, time.UTC),
			Result: "20",
		},
		{
			Lineno: lineno(),
			Format: "%F",
			Time:   ref,
			Result: "2006-01-02",
		},
		// %H %I %p %r
		{
			Lineno: lineno(),
			Format: "%H",
			Time:   time.Date(2006, 1, 2, 0, 0, 0, 0, time.UTC),
			Result: "00",
		},
		{
			Lineno: lineno(),
			Format: "%H",
			Time:   time.Date(2006, 1, 2, 9, 8, 7, 0, time.UTC),
			Result: "09",
		},
		{
			Lineno: lineno(),
			Format: "%I",
			Time:   time.Date(2020, 1, 1, 0, 1, 1, 1, time.UTC),
			Result: "12",
		},
		{
			Lineno: lineno(),
			Format: "%I",
			Time:   time.Date(2020, 1, 1, 12, 1, 1, 1, time.UTC),
			Result: "12",
		},
		{
			Lineno: lineno(),
			Format: "%I",
			Time:   time.Date(2020, 1, 1, 13, 1, 1, 1, time.UTC),
			Result: "01",
		},
		{
			Lineno: lineno(),
			Format: "%I",
			Time:   ref,
			Result: "10",
		},
		// %k %l (blank-padded 24/12-hour clock)
		{
			Lineno: lineno(),
			Format: "%k %l",
			Time:   ref,
			Result: "22 10",
		},
		{
			Lineno: lineno(),
			Format: "%k %l",
			Time:   time.Date(2006, 1, 2, 3, 4, 5, 0, time.UTC),
			Result: " 3  3",
		},
		{
			Lineno: lineno(),
			Format: "%l",
			Time:   time.Date(2020, 1, 1, 0, 1, 1, 1, time.UTC),
			Result: "12",
		},
		{
			Lineno: lineno(),
			Format: "%p",
			Time:   ref,
			Result: "PM",
		},
		{
			Lineno: lineno(),
			Format: "%p",
			Time:   time.Date(2006, 1, 2, 9, 0, 0, 0, time.UTC),
			Result: "AM",
		},
		{
			Lineno: lineno(),
			Format: "%r",
			Time:   ref,
			Result: "10:04:05 PM",
		},
		{
			Lineno: lineno(),
			Format: "%r",
			Time:   time.Date(2020, 1, 1, 0, 7, 9, 0, time.UTC),
			Result: "12:07:09 AM",
		},
		{
			Lineno: lineno(),
			Format: "%r",
			Time:   time.Date(2020, 1, 1, 12, 7, 9, 0, time.UTC),
			Result: "12:07:09 PM",
		},
		// %j
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   ref,
			Result: "002",
		},
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   time.Date(2006, 12, 31, 0, 0, 0, 0, time.UTC),
			Result: "365",
		},
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "001",
		},
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   time.Date(1, 6, 1, 0, 0, 0, 0, time.UTC),
			Result: "152",
		},
		// %M %m %S
		{
			Lineno: lineno(),
			Format: "%M %m %S",
			Time:   ref,
			Result: "04 01 05",
		},
		// %R %T %X %x
		{
			Lineno: lineno(),
			Format: "%R",
			Time:   ref,
			Result: "22:04",
		},
		{
			Lineno: lineno(),
			Format: "%T",
			Time:   ref,
			Result: "22:04:05",
		},
		{
			Lineno: lineno(),
			Format: "%X",
			Time:   ref,
			Result: "22:04:05",
		},
		{
			Lineno: lineno(),
			Format: "%x",
			Time:   ref,
			Result: "01/02/06",
		},
		// %v (%e-%b-%Y)
		{
			Lineno: lineno(),
			Format: "%v",
			Time:   ref,
			Result: " 2-Jan-2006",
		},
		{
			Lineno: lineno(),
			Format: "%v",
			Time:   time.Date(2006, 1, 20, 0, 0, 0, 0, time.UTC),
			Result: "20-Jan-2006",
		},
		// %s (seconds since the Epoch)
		{
			Lineno: lineno(),
			Format: "%s",
			Time:   ref,
			Result: "1136239445",
		},
		// %y %Y
		{
			Lineno: lineno(),
			Format: "%y %Y",
			Time:   ref,
			Result: "06 2006",
		},
		// %y uses floored modulo, mapping negative years into [00,99];
		// %Y keeps the sign within the field width.
		{
			Lineno: lineno(),
			Format: "%y %Y",
			Time:   time.Date(-123, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "77 -123",
		},
		{
			Lineno: lineno(),
			Format: "%y %Y",
			Time:   time.Date(-30, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "70 -030",
		},
		// %z %Z
		{
			Lineno: lineno(),
			Format: "%z %Z",
			Time:   ref,
			Result: "+0000 UTC",
		},
		{
			Lineno: lineno(),
			Format: "%z %Z",
			Time:   time.Time{}.In(time.FixedZone("CST", 8*3600)),
			Result: "+0800 CST",
		},
		{
			Lineno: lineno(),
			Format: "%z %Z",
			Time:   time.Time{}.In(time.FixedZone("EST", -5*3600)),
			Result: "-0500 EST",
		},
		// %u %w (ref is a Monday; 2006-01-01 is a Sunday)
		{
			Lineno: lineno(),
			Format: "%u %w",
			Time:   ref,
			Result: "1 1",
		},
		{
			Lineno: lineno(),
			Format: "%u %w",
			Time:   time.Date(2006, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "7 0",
		},
		// %U %W (Sunday-start / Monday-start week numbers)
		{
			Lineno: lineno(),
			Format: "%U %W",
			Time:   time.Date(2006, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "01 00",
		},
		{
			Lineno: lineno(),
			Format: "%U %W",
			Time:   time.Date(2006, 1, 2, 0, 0, 0, 0, time.UTC),
			Result: "01 01",
		},
		{
			Lineno: lineno(),
			Format: "%U %W",
			Time:   time.Date(2005, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "00 00",
		},
		// %V %G %g (ISO week and ISO week year)
		{
			Lineno: lineno(),
			Format: "%V %G %g",
			Time:   ref,
			Result: "01 2006 06",
		},
		{
			Lineno: lineno(),
			Format: "%V %G %g",
			Time:   time.Date(2005, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "53 2004 04",
		},
		{
			Lineno: lineno(),
			Format: "%V %G %g",
			Time:   time.Date(2007, 12, 31, 0, 0, 0, 0, time.UTC),
			Result: "01 2008 08",
		},
		{
			Lineno: lineno(),
			Format: "%V %G %g",
			Time:   time.Date(2010, 1, 3, 0, 0, 0, 0, time.UTC),
			Result: "53 2009 09",
		},
		{
			Lineno: lineno(),
			Format: "%V %G %g",
			Time:   time.Date(2010, 1, 4, 0, 0, 0, 0, time.UTC),
			Result: "01 2010 10",
		},
		{
			Lineno: lineno(),
			Format: "%G",
			Time:   time.Date(-30, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "-030",
		},
		// Negative week-based years: %g behaves like %y.
		{
			Lineno: lineno(),
			Format: "%G %g",
			Time:   time.Date(-30, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "-030 70",
		},
		{
			Lineno: lineno(),
			Format: "%G %g",
			Time:   time.Date(-123, 1, 1, 1, 0, 0, 0, time.UTC),
			Result: "-123 77",
		},
		// zero time (from lestrrat-go TestFormat12AM)
		{
			Lineno: lineno(),
			Format: "%H %I",
			Time:   time.Time{},
			Result: "00 12",
		},
		// %Y padding for sub-1000 and 5-digit years (from
		// itchyny/timefmt-go format_test.go, plain %Y column)
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   time.Date(999, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "0999",
		},
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   time.Date(100, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "0100",
		},
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   time.Date(10, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "0010",
		},
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   time.Date(99, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "0099",
		},
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   time.Date(9, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "0009",
		},
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   time.Date(99999, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "99999",
		},
		{
			Lineno: lineno(),
			Format: "%Y",
			Time:   time.Date(123456789, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "123456789",
		},
		// %C and %y for small positive years (from itchyny/timefmt-go)
		{
			Lineno: lineno(),
			Format: "%C %y %C%y",
			Time:   time.Date(1758, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "17 58 1758",
		},
		{
			Lineno: lineno(),
			Format: "%C %y",
			Time:   time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "00 01",
		},
		{
			Lineno: lineno(),
			Format: "%C %y",
			Time:   time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "00 00",
		},
		// %j around the 3-digit boundary and the leap-year end (from
		// itchyny/timefmt-go)
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   time.Date(2020, 4, 8, 0, 0, 0, 0, time.UTC),
			Result: "099",
		},
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   time.Date(2020, 4, 9, 0, 0, 0, 0, time.UTC),
			Result: "100",
		},
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   time.Date(2020, 4, 10, 0, 0, 0, 0, time.UTC),
			Result: "101",
		},
		{
			Lineno: lineno(),
			Format: "%j",
			Time:   time.Date(2020, 12, 31, 0, 0, 0, 0, time.UTC),
			Result: "366",
		},
		// %s around the epoch boundaries (from itchyny/timefmt-go)
		{
			Lineno: lineno(),
			Format: "%s",
			Time:   time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC),
			Result: "0",
		},
		{
			Lineno: lineno(),
			Format: "%s",
			Time:   time.Date(1969, 12, 31, 23, 59, 59, 0, time.UTC),
			Result: "-1",
		},
		{
			Lineno: lineno(),
			Format: "%s",
			Time:   time.Date(2286, 11, 20, 17, 46, 40, 0, time.UTC),
			Result: "10000000000",
		},
		// composed specifications on a single-digit day (from
		// itchyny/timefmt-go)
		{
			Lineno: lineno(),
			Format: "%R %r %T %D %x %X",
			Time:   time.Date(2020, 2, 9, 23, 14, 15, 0, time.UTC),
			Result: "23:14 11:14:15 PM 23:14:15 02/09/20 02/09/20 23:14:15",
		},
		{
			Lineno: lineno(),
			Format: "%F %T",
			Time:   time.Date(2020, 2, 9, 23, 14, 15, 0, time.UTC),
			Result: "2020-02-09 23:14:15",
		},
		{
			Lineno: lineno(),
			Format: "%c",
			Time:   time.Date(2020, 2, 9, 23, 14, 15, 0, time.UTC),
			Result: "Sun Feb  9 23:14:15 2020",
		},
		{
			Lineno: lineno(),
			Format: "%v",
			Time:   time.Date(2020, 7, 9, 23, 14, 15, 0, time.UTC),
			Result: " 9-Jul-2020",
		},
		// %z with half-hour and 30-minute offsets (from itchyny/timefmt-go)
		{
			Lineno: lineno(),
			Format: "%z",
			Time:   time.Date(2020, 7, 24, 23, 14, 15, 0, time.FixedZone("", (5*60+30)*60)),
			Result: "+0530",
		},
		{
			Lineno: lineno(),
			Format: "%z",
			Time:   time.Date(2020, 7, 24, 23, 14, 15, 0, time.FixedZone("", -(5*60+30)*60)),
			Result: "-0530",
		},
		{
			Lineno: lineno(),
			Format: "%z",
			Time:   time.Date(2020, 7, 24, 23, 14, 15, 0, time.FixedZone("", 30*60)),
			Result: "+0030",
		},
		// %V %U %W %G %g around year boundaries (from itchyny/timefmt-go).
		// Each case isolates one first-week behavior: %V and %W advance on
		// Monday, %U advances on Sunday, and %V/%G/%g keep the previous ISO
		// week year until the Monday of week 1.
		{
			Lineno: lineno(),
			Format: "%g %G %a %V %U %W",
			Time:   time.Date(2020, 1, 4, 0, 0, 0, 0, time.UTC),
			Result: "20 2020 Sat 01 00 00",
		},
		{
			Lineno: lineno(),
			Format: "%g %G %a %V %U %W",
			Time:   time.Date(2020, 1, 5, 0, 0, 0, 0, time.UTC),
			Result: "20 2020 Sun 01 01 00",
		},
		{
			Lineno: lineno(),
			Format: "%g %G %a %V %U %W",
			Time:   time.Date(2020, 1, 6, 0, 0, 0, 0, time.UTC),
			Result: "20 2020 Mon 02 01 01",
		},
		{
			Lineno: lineno(),
			Format: "%g %G %a %V %U %W",
			Time:   time.Date(2010, 1, 3, 0, 0, 0, 0, time.UTC),
			Result: "09 2009 Sun 53 01 00",
		},
		{
			Lineno: lineno(),
			Format: "%g %G %a %V %U %W",
			Time:   time.Date(2010, 1, 3, 0, 0, 0, 0, time.UTC),
			Result: "09 2009 Sun 53 01 00",
		},
		{
			Lineno: lineno(),
			Format: "%g %G %a %V %U %W",
			Time:   time.Date(2010, 1, 4, 0, 0, 0, 0, time.UTC),
			Result: "10 2010 Mon 01 01 01",
		},
		// padding flags applied at once to every padding-affected numeric
		// specification; single-digit values make the effect visible. The
		// expectations follow glibc strftime (2020-02-09 is a Sunday; ISO
		// week 6, Sunday-based week 6, Monday-based week 5, year-day 40).
		{
			Lineno: lineno(),
			Format: "%-C|%-d|%-e|%-g|%-G|%-H|%-I|%-j|%-k|%-l|%-m|%-M|%-S|%-U|%-V|%-W|%-y|%-Y|%-z",
			Time:   time.Date(2020, 2, 9, 9, 4, 5, 0, time.FixedZone("", (5*60+30)*60)),
			Result: "20|9|9|20|2020|9|9|40|9|9|2|4|5|6|6|5|20|2020|+530",
		},
		{
			Lineno: lineno(),
			Format: "%_C|%_d|%_e|%_g|%_G|%_H|%_I|%_j|%_k|%_l|%_m|%_M|%_S|%_U|%_V|%_W|%_y|%_Y|%_z",
			Time:   time.Date(2020, 2, 9, 9, 4, 5, 0, time.FixedZone("", (5*60+30)*60)),
			// glibc pads to width 5 with the sign included, before the sign
			Result: "20| 9| 9|20|2020| 9| 9| 40| 9| 9| 2| 4| 5| 6| 6| 5|20|2020| +530",
		},
		{
			Lineno: lineno(),
			Format: "%0C|%0d|%0e|%0g|%0G|%0H|%0I|%0j|%0k|%0l|%0m|%0M|%0S|%0U|%0V|%0W|%0y|%0Y|%0z",
			Time:   time.Date(2020, 2, 9, 9, 4, 5, 0, time.FixedZone("", (5*60+30)*60)),
			Result: "20|09|09|20|2020|09|09|040|09|09|02|04|05|06|06|05|20|2020|+0530",
		},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("line_%d", tc.Lineno), func(t *testing.T) {
			f, err := Compile(tc.Format)
			require.NoError(t, err)
			require.Equal(t, tc.Result, f.FormatTime(tc.Time))
			require.Equal(t, tc.Result, string(f.AppendTime(nil, tc.Time)))
		})
	}

	t.Run("all specifiers in one pattern", func(t *testing.T) {
		specs := []string{
			"%%",
			"%a",
			"%A",
			"%b",
			"%B",
			"%c",
			"%C",
			"%d",
			"%D",
			"%e",
			"%F",
			"%g",
			"%G",
			"%h",
			"%H",
			"%I",
			"%j",
			"%k",
			"%l",
			"%m",
			"%M",
			"%n",
			"%p",
			"%r",
			"%R",
			"%s",
			"%S",
			"%t",
			"%T",
			"%u",
			"%U",
			"%v",
			"%V",
			"%w",
			"%W",
			"%x",
			"%X",
			"%y",
			"%Y",
			"%z",
			"%Z",
		}
		var buf []byte
		for _, spec := range specs {
			f, err := Compile(spec)
			require.NoError(t, err)
			buf = f.AppendTime(buf, ref)
			buf = append(buf, '\n')
		}

		f, err := Compile(strings.Join(specs, "\n"))
		require.NoError(t, err)

		require.Equal(t, string(buf[:len(buf)-1]), f.FormatTime(ref))
	})

	// %H %I %r across all 24 hours (adapted from lestrrat-go TestGHIssue18)
	t.Run("hours", func(t *testing.T) {
		f, err := Compile("%H|%I|%k|%l|%r")
		require.NoError(t, err)
		for hour := 0; hour < 24; hour++ {
			tt := time.Date(2020, 1, 1, hour, 1, 1, 1, time.UTC)
			h12 := hour % 12
			if h12 == 0 {
				h12 = 12
			}
			ampm := "AM"
			if hour >= 12 {
				ampm = "PM"
			}
			expected := fmt.Sprintf("%02d|%02d|%2d|%2d|%02d:01:01 %s",
				hour, h12, hour, h12, h12, ampm)
			require.Equal(t, expected, f.FormatTime(tt), "hour %d", hour)
		}
	})

	// %U %W for the first week of each year (adapted from lestrrat-go
	// TestFormat_WeekNumber)
	t.Run("week numbers", func(t *testing.T) {
		f, err := Compile("%U|%W")
		require.NoError(t, err)
		for year := 2000; year < 2020; year++ {
			sundayWeek, mondayWeek := "00", "00"
			for day := 1; day <= 7; day++ {
				tt := time.Date(year, time.January, day, 0, 0, 0, 0, time.UTC)
				switch tt.Weekday() {
				case time.Sunday:
					sundayWeek = "01"
				case time.Monday:
					mondayWeek = "01"
				}
				expected := sundayWeek + "|" + mondayWeek
				require.Equal(t, expected, f.FormatTime(tt),
					"%d-01-%02d", year, day)
			}
		}
	})

	// %G %g boundary cases where the calendar year differs from the ISO week
	// year (adapted from lestrrat-go TestFormat_WeekYearBoundaries)
	t.Run("ISO week year boundaries", func(t *testing.T) {
		f, err := Compile("%G|%g")
		require.NoError(t, err)
		boundaryTests := []struct {
			calendarYear     int
			month            time.Month
			day              int
			expectedWeekYear int
		}{
			{2005, time.January, 1, 2004},   // Sat, week 53 of 2004
			{2005, time.January, 2, 2004},   // Sun, week 53 of 2004
			{2006, time.January, 1, 2005},   // Sun, week 52 of 2005
			{2007, time.December, 31, 2008}, // Mon, week 1 of 2008
			{2008, time.December, 29, 2009}, // Mon, week 1 of 2009
			{2008, time.December, 30, 2009}, // Tue, week 1 of 2009
			{2008, time.December, 31, 2009}, // Wed, week 1 of 2009
			{2010, time.January, 3, 2009},   // Sun, week 53 of 2009
			{2010, time.January, 4, 2010},   // Mon, week 1 of 2010
			{2021, time.January, 3, 2020},   // Sun, week 53 of 2020
			{2021, time.January, 4, 2021},   // Mon, week 1 of 2021
		}
		for _, bt := range boundaryTests {
			tt := time.Date(bt.calendarYear, bt.month, bt.day, 0, 0, 0, 0, time.UTC)
			expected := fmt.Sprintf("%04d|%02d", bt.expectedWeekYear, bt.expectedWeekYear%100)
			require.Equal(t, expected, f.FormatTime(tt),
				"%d-%02d-%02d", bt.calendarYear, bt.month, bt.day)
		}
	})
}

func TestFormatter_AppendTime(t *testing.T) {
	f, err := Compile("%Y-%m-%d %H:%M:%S")
	require.NoError(t, err)

	t1 := time.Date(2012, 11, 12, 13, 14, 15, 16, time.UTC)
	t2 := time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC)

	// appending to a nil buffer works like FormatTime
	require.Equal(t, "2012-11-12 13:14:15", string(f.AppendTime(nil, t1)))
	require.Equal(t, f.FormatTime(t2), string(f.AppendTime(nil, t2)))

	// appending to a buffer with existing content preserves that content
	buf := []byte("log entry: ")
	buf = f.AppendTime(buf, t1)
	require.Equal(t, "log entry: 2012-11-12 13:14:15", string(buf))

	// repeated appends keep appending correctly
	buf = append(buf, '\n')
	buf = f.AppendTime(buf, t2)
	require.Equal(t, "log entry: 2012-11-12 13:14:15\n2026-01-02 03:04:05", string(buf))

	// literal-only formatter
	literal, err := Compile("constant")
	require.NoError(t, err)
	require.Equal(t, "prefixed constant",
		string(literal.AppendTime([]byte("prefixed "), t1)))

	// empty formatter
	empty, err := Compile("")
	require.NoError(t, err)
	require.Empty(t, empty.AppendTime(nil, t1))
}

func TestCompileFailed(t *testing.T) {
	testCases := []struct {
		Lineno  int
		Format  string
		Err     error
		ErrText string
	}{
		// unterminated conversion specification (cf. lestrrat-go TestInvalid)
		{
			Lineno:  lineno(),
			Format:  "%",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %",
		},
		{
			Lineno:  lineno(),
			Format:  " %",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %",
		},
		{
			Lineno:  lineno(),
			Format:  "abc%",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %",
		},
		{
			Lineno:  lineno(),
			Format:  "%Y%",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %",
		},
		{
			Lineno:  lineno(),
			Format:  "%Y-%m-%d%",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %",
		},
		{
			Lineno:  lineno(),
			Format:  "%Y-%m-%-",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %-",
		},
		{
			Lineno:  lineno(),
			Format:  "%Y-%m-%_",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %_",
		},
		{
			Lineno:  lineno(),
			Format:  "%Y-%m-%0",
			Err:     ErrUnterminatedConvSpec,
			ErrText: "strftime: unterminated conversion specification: %0",
		},
		// unsupported conversion specification: lestrrat-go extensions that
		// this library does not implement
		{
			Lineno:  lineno(),
			Format:  "%K",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %K",
		},
		{
			Lineno:  lineno(),
			Format:  "%P",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %P",
		},
		{
			Lineno:  lineno(),
			Format:  "%E",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %E",
		},
		{
			Lineno:  lineno(),
			Format:  "%O",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %O",
		},
		{
			Lineno:  lineno(),
			Format:  "%L",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %L",
		},
		{
			Lineno:  lineno(),
			Format:  "%f",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %f",
		},
		// unsupported conversion specification in the middle of a pattern
		{
			Lineno:  lineno(),
			Format:  "%Y-%m-%d %K:%M",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %K",
		},
		{
			Lineno:  lineno(),
			Format:  "abc%qdef",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %q",
		},
		// space, digits and punctuation are not valid specifiers
		{
			Lineno:  lineno(),
			Format:  "% ",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: % ",
		},
		{
			Lineno:  lineno(),
			Format:  "%1",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %1",
		},
		{
			Lineno:  lineno(),
			Format:  "%:",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %:",
		},
		// multibyte character after '%'
		{
			Lineno:  lineno(),
			Format:  "%好",
			Err:     ErrUnsupportedConvSpec,
			ErrText: "strftime: unsupported conversion specification: %好",
		},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("line_%d", tc.Lineno), func(t *testing.T) {
			f, err := Compile(tc.Format)
			require.Error(t, err)
			require.ErrorIs(t, err, tc.Err)
			require.EqualError(t, err, tc.ErrText)
			require.Nil(t, f)
		})
	}
}

func TestFormatter_ConcurrentUse(t *testing.T) {
	f, err := Compile("ts=%s %Y-%m-%d(%a) %H:%M:%S %k:%l %v %C %%done")
	require.NoError(t, err)

	// different expected results and lengths make buffer contamination detectable
	times := []time.Time{
		time.Date(2012, 11, 12, 13, 14, 15, 16, time.UTC),
		time.Date(100, 1, 1, 1, 0, 0, 0, time.UTC),
		{}, // zero time: negative %s
	}
	expected := make([]string, len(times))
	for i, tt := range times {
		expected[i] = f.FormatTime(tt)
	}

	const goroutines = 8
	const iterations = 300

	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range iterations {
				for i, tt := range times {
					assert.Equal(t, expected[i], f.FormatTime(tt))
				}
			}
		})
	}
	wg.Wait()
}

func TestFloorDiv(t *testing.T) {
	assert.Equal(t, 0, FloorDiv(0, 1))
	assert.Equal(t, -1, FloorDiv(-1, 1))
	assert.Equal(t, math.MinInt, FloorDiv(math.MinInt, 1))
	assert.Equal(t, math.MaxInt, FloorDiv(math.MaxInt, 1))

	assert.Equal(t, 0, FloorDiv(0, math.MaxUint))
	assert.Equal(t, -1, FloorDiv(-1, math.MaxUint))
	assert.Equal(t, -1, FloorDiv(math.MinInt, math.MaxUint))
	assert.Equal(t, 0, FloorDiv(math.MaxInt, math.MaxUint))

	assert.Equal(t, 0, FloorDiv(12, 13))
	assert.Equal(t, 1, FloorDiv(13, 13))
	assert.Equal(t, 2, FloorDiv(26, 13))
	assert.Equal(t, 2, FloorDiv(27, 13))

	assert.Equal(t, -1, FloorDiv(-1, 13))
	assert.Equal(t, -1, FloorDiv(-13, 13))
	assert.Equal(t, -2, FloorDiv(-14, 13))
	assert.Equal(t, -2, FloorDiv(-26, 13))
}

func TestFloorMod(t *testing.T) {
	assert.Equal(t, uint(0), FloorMod(0, 1))
	assert.Equal(t, uint(0), FloorMod(-1, 1))
	assert.Equal(t, uint(0), FloorMod(math.MinInt, 1))
	assert.Equal(t, uint(0), FloorMod(math.MaxInt, 1))

	assert.Equal(t, uint(0), FloorMod(0, math.MaxUint))
	assert.Equal(t, uint(math.MaxUint-1), FloorMod(-1, math.MaxUint))
	assert.Equal(t, uint(math.MaxInt), FloorMod(math.MinInt, math.MaxUint))
	assert.Equal(t, uint(math.MaxInt), FloorMod(math.MaxInt, math.MaxUint))

	assert.Equal(t, uint(0), FloorMod(13, 13))
	assert.Equal(t, uint(1), FloorMod(1, 13))
	assert.Equal(t, uint(2), FloorMod(2, 13))
	assert.Equal(t, uint(3), FloorMod(16, 13))
	assert.Equal(t, uint(4), FloorMod(30, 13))

	assert.Equal(t, uint(12), FloorMod(-1, 13))
	assert.Equal(t, uint(11), FloorMod(-2, 13))
	assert.Equal(t, uint(1), FloorMod(-12, 13))
	assert.Equal(t, uint(0), FloorMod(-13, 13))
	assert.Equal(t, uint(12), FloorMod(-27, 13))
}
