package languages

import (
	"fmt"
	"time"

	"github.com/uzinfocom-org/humanize-go/utilities"
)

type QaraqalpaqDef struct {
	Ones    []string
	Tens    []string
	Hundred string
	Ns      []string
}

func (l *QaraqalpaqDef) IntToWords(n int) string {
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

func (l *QaraqalpaqDef) IntToOrdinal(n int) string {
	if n == 0 {
		return "0-inshi"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	result := fmt.Sprintf("%d-inshi", n)
	if negative {
		result = "-" + result
	}

	return result
}

func (l *QaraqalpaqDef) RelativeTime(d time.Duration) string {
	return utilities.FormatRelativeTime(d, qaraqalpaqTimeLabels)
}

func (l *QaraqalpaqDef) ByteSize(bytes uint64, binary bool) string {
	return utilities.FormatBytes(bytes, binary, engDecimalUnits)
}

var Qaraqalpaq = QaraqalpaqDef{
	Ones: []string{
		"nol",
		"bir",
		"eki",
		"úsh",
		"tórt",
		"bes",
		"altı",
		"jeti",
		"segiz",
		"toǵız",
	},
	Tens: []string{
		"on",
		"jigirma",
		"ottız",
		"qırq",
		"ellik",
		"alpıs",
		"jetpis",
		"seksen",
		"toqsan",
	},
	Hundred: "júz",
	Ns: []string{
		"mıń",
		"million",
		"milliard",
	},
}