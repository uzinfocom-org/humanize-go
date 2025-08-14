package humanize

import (
	"fmt"
	"math"

	"github.com/uzinfocom-org/humanize-go/utilities"
)

const (
	Byte = 1
	KiB  = Byte * 1024
	MiB  = KiB * 1024
	GiB  = MiB * 1024
	TiB  = GiB * 1024
	PiB  = TiB * 1024
	EiB  = PiB * 1024
)

const (
	KB = Byte * 1000
	MB = KB * 1000
	GB = MB * 1000
	TB = GB * 1000
	PB = TB * 1000
	EB = PB * 1000
)

func Bytes(s uint64) string {
	return BytesWithUnit(s, false)
}

func IBytes(s uint64) string {
	return BytesWithUnit(s, true)
}

func BytesWithUnit(s uint64, base2 bool) string {
	if s == 0 {
		return "0 B"
	}

	base, units := selectUnits(base2)
	exp := utilities.CalculateExp(float64(s), base, len(units))
	val := float64(s) / math.Pow(base, float64(exp))
	
	return formatByteValue(val, units[exp])
}

func selectUnits(base2 bool) (float64, []string) {
	if base2 {
		return 1024, []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	}
	return 1000, []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}
}


func formatByteValue(val float64, unit string) string {
	if val >= 10 {
		return fmt.Sprintf("%.0f %s", val, unit)
	}
	
	rounded := float64(int(val*10+0.5)) / 10
	if utilities.IsWholeNumber(rounded) {
		return fmt.Sprintf("%.0f %s", rounded, unit)
	}
	return fmt.Sprintf("%.1f %s", val, unit)
}