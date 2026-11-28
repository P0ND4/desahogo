package settings

import (
	"strconv"
	"strings"
)

var byteUnits = []string{"B", "KB", "MB", "GB", "TB", "PB"}

var decimalComma = map[string]bool{
	"es": true, "pt-BR": true, "fr": true, "de": true, "it": true, "nl": true, "ru": true, "tr": true,
}

// FormatBytes formats a size with decimal (SI) units, as Finder and the UI do:
// one decimal below 100, none above. Languages listed in decimalComma use a
// decimal comma, as Intl.NumberFormat does in the UI; the rest use a point.
func FormatBytes(bytes int64, lang string) string {
	if bytes <= 0 {
		return "0 B"
	}
	value := float64(bytes)
	unit := 0
	for value >= 1000 && unit < len(byteUnits)-1 {
		value /= 1000
		unit++
	}
	digits := 1
	if unit == 0 || value >= 100 {
		digits = 0
	}
	text := strconv.FormatFloat(value, 'f', digits, 64)
	text = strings.TrimSuffix(text, ".0")
	if decimalComma[lang] {
		text = strings.Replace(text, ".", ",", 1)
	}
	return text + " " + byteUnits[unit]
}
