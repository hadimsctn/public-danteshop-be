package utils

import (
	"strconv"
	"strings"
	"time"
)

type ProductQuantity struct {
	ProductID string
	Quantity  int
}

// FormatNumber formats a float to a comma-separated string (e.g. 50,000)
func FormatNumber(val float64) string {
	str := strconv.FormatFloat(val, 'f', 0, 64)
	var result []string
	for i := len(str); i > 0; i -= 3 {
		start := i - 3
		if start < 0 {
			start = 0
		}
		result = append([]string{str[start:i]}, result...)
	}
	return strings.Join(result, ",")
}

// ParseTime attempts to parse a time string with various formats, returning current time on failure
func ParseTime(timeStr string) time.Time {
	timeStr = strings.TrimSpace(timeStr)
	if timeStr == "" {
		return time.Now()
	}

	formats := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return t
		}
	}

	return time.Now()
}

// ParseProductQuantities parses "id1(qty1),id2(qty2)" format into a structured slice
func ParseProductQuantities(input string) []ProductQuantity {
	var result []ProductQuantity
	items := strings.Split(input, ",")
	for _, itemStr := range items {
		itemStr = strings.TrimSpace(itemStr)
		if itemStr == "" {
			continue
		}

		openParen := strings.Index(itemStr, "(")
		closeParen := strings.Index(itemStr, ")")

		var prodID string
		qty := 1

		if openParen != -1 && closeParen != -1 && closeParen > openParen {
			prodID = itemStr[:openParen]
			qtyStr := itemStr[openParen+1 : closeParen]
			if q, err := strconv.Atoi(qtyStr); err == nil {
				qty = q
			}
		} else {
			prodID = itemStr
		}

		result = append(result, ProductQuantity{
			ProductID: prodID,
			Quantity:  qty,
		})
	}
	return result
}


