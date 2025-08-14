package languages

import "time"

type Language interface {
	// Numbers
	IntToWords(n int) string
	IntToOrdinal(n int) string
	
	// Time
	RelativeTime(duration time.Duration) string
	
	// Bytes
	ByteSize(bytes uint64, binary bool) string
}
