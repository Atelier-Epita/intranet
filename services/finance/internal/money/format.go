package money

import (
	"strconv"
	"strings"
)

// Decimal formats cents with a dot ("-1234.50"), as in XML documents.
func Decimal(cents int64) string { return decimal(cents, ".", "") }

// Comma formats cents with a decimal comma ("1234,50"), as in the FEC.
func Comma(cents int64) string { return decimal(cents, ",", "") }

// EUR formats cents for humans in French ("1 234,50 €").
func EUR(cents int64) string { return decimal(cents, ",", " ") + " €" }

// Rate formats basis points as a French percentage ("5,5 %").
func Rate(bp int) string {
	s := strconv.Itoa(bp / 100)
	if frac := bp % 100; frac != 0 {
		f := strconv.Itoa(100 + frac)[1:]
		s += "," + strings.TrimRight(f, "0")
	}
	return s + " %"
}

// RateDecimal formats basis points as a decimal percentage ("5.50").
func RateDecimal(bp int) string { return Decimal(int64(bp)) }

// Quantity formats milli-units with a dot and no trailing zeros ("2.5").
func Quantity(milli int64) string {
	neg := milli < 0
	if neg {
		milli = -milli
	}
	s := strconv.FormatInt(milli/1000, 10)
	if frac := milli % 1000; frac != 0 {
		s += "." + strings.TrimRight(strconv.FormatInt(1000+frac, 10)[1:], "0")
	}
	if neg {
		s = "-" + s
	}
	return s
}

func decimal(cents int64, sep, group string) string {
	neg := cents < 0
	u := uint64(cents)
	if neg {
		u = uint64(-cents)
	}
	units := strconv.FormatUint(u/100, 10)
	if group != "" {
		var b strings.Builder
		for i, r := range units {
			if i > 0 && (len(units)-i)%3 == 0 {
				b.WriteString(group)
			}
			b.WriteRune(r)
		}
		units = b.String()
	}
	s := units + sep + strconv.FormatUint(100+u%100, 10)[1:]
	if neg {
		s = "-" + s
	}
	return s
}
