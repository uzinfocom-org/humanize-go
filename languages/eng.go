package languages

import (
	"fmt"
	"time"

	"github.com/uzinfocom-org/humanize-go/utilities"
)

type EngDef struct {
	Ones    []string
	Tens    []string
	Hundred string
	Ns      []string
}

func (l *EngDef) IntToWords(n int) string {
	if l == nil || len(l.Ones) != 10 || len(l.Tens) != 9 {
		return ""
	}

	if n == 0 {
		return l.Ones[0]
	}
	result := ""

	if n < 0 {
		n *= -1
		result = "minus"
	}

	var hundreds, tens, ones, onesAndTens, ns int
	var word string

	chunks := utilities.IntTo3Chunks(n)

	for i, n := range chunks {
		if n == 0 {
			continue
		}

		ns = len(chunks) - i - 2
		onesAndTens = n % 100
		hundreds = (n - onesAndTens) / 100
		ones = onesAndTens % 10
		tens = (onesAndTens - ones) / 10
		word = ""

		if n == 100 && i == 0 {
			word = fmt.Sprintf("%s %s", word, l.Hundred)
		} else if hundreds != 0 {
			word = fmt.Sprintf("%s %s %s", word, l.Ones[hundreds], l.Hundred)
		}

		if tens != 0 {
			word = fmt.Sprintf("%s %s", word, l.Tens[tens-1])
		}

		if ones != 0 {
			word = fmt.Sprintf("%s %s", word, l.Ones[ones])
		}

		if ns >= 0 && len(l.Ns) > ns {
			word = fmt.Sprintf("%s %s", word, l.Ns[ns])
		}

		if result == "" {
			result = word[1:]
		} else {
			result = fmt.Sprintf("%s %s", result, word[1:])
		}
	}

	return result
}

func (l *EngDef) IntToOrdinal(n int) string {
	if n == 0 {
		return "0th"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	suffix := "th"
	switch n % 10 {
	case 1:
		if n%100 != 11 {
			suffix = "st"
		}
	case 2:
		if n%100 != 12 {
			suffix = "nd"
		}
	case 3:
		if n%100 != 13 {
			suffix = "rd"
		}
	}

	result := fmt.Sprintf("%d%s", n, suffix)
	if negative {
		result = "-" + result
	}

	return result
}

func (l *EngDef) RelativeTime(d time.Duration) string {
	return utilities.FormatRelativeTime(d, engTimeLabels)
}

func (l *EngDef) ByteSize(bytes uint64, binary bool) string {
	if binary {
		return utilities.FormatBytes(bytes, binary, engBinaryUnits)
	}
	return utilities.FormatBytes(bytes, binary, engDecimalUnits)
}

var Eng = EngDef{
	Ones: []string{
		"zero",
		"one",
		"two",
		"three",
		"four",
		"five",
		"six",
		"seven",
		"eight",
		"nine",
	},
	Tens: []string{
		"ten",
		"twenty",
		"thirty",
		"forty",
		"fifty",
		"sixty",
		"seventy",
		"eighty",
		"ninety",
	},
	Hundred: "hundred",
	Ns: []string{
		"thousand",
		"million",
		"billion",
	},
}