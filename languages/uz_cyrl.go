package languages

import (
	"fmt"
	"time"

	"github.com/uzinfocom-org/humanize-go/utilities"
)

type UzCyrlDef struct {
	Ones    []string
	Tens    []string
	Hundred string
	Ns      []string
}

func (l *UzCyrlDef) IntToWords(n int) string {
	if l == nil || len(l.Ones) != 10 || len(l.Tens) != 9 {
		return ""
	}

	if n == 0 {
		return l.Ones[0]
	}
	result := ""

	if n < 0 {
		n *= -1
		result = "минус"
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

func (l *UzCyrlDef) IntToOrdinal(n int) string {
	if n == 0 {
		return "0-чи"
	}

	negative := n < 0
	if negative {
		n = -n
	}

	result := fmt.Sprintf("%d-чи", n)
	if negative {
		result = "-" + result
	}

	return result
}

func (l *UzCyrlDef) RelativeTime(d time.Duration) string {
	return utilities.FormatRelativeTime(d, uzCyrlTimeLabels)
}

func (l *UzCyrlDef) ByteSize(bytes uint64, binary bool) string {
	if binary {
		return utilities.FormatBytes(bytes, binary, rusBinaryUnits)
	}
	return utilities.FormatBytes(bytes, binary, rusDecimalUnits)
}

var UzCyrl = UzCyrlDef{
	Ones: []string{
		"нол",
		"бир",
		"икки",
		"уч",
		"тўрт",
		"беш",
		"олти",
		"етти",
		"саккиз",
		"тўққиз",
	},
	Tens: []string{
		"ўн",
		"йигирма",
		"ўттиз",
		"қирқ",
		"эллик",
		"олтмиш",
		"етмиш",
		"саксон",
		"тўқсон",
	},
	Hundred: "юз",
	Ns: []string{
		"минг",
		"миллион",
		"миллиард",
	},
}