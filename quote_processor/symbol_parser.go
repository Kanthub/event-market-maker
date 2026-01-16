package quote_processor

import (
	"strconv"
	"strings"
	"time"
)

func parseSymbol(s string) *ParsedSymbol {
	parts := strings.Split(s, "-")

	var underlying, dateStr, strikeRaw, typeRaw string
	var expiryParsed time.Time
	var err error

	// Robust Detection Logic
	// Bybit:  BTC-27MAR26-100000-C       (4 parts)
	// Bybit:  ETH-30JAN26-2500-C-USDT    (5 parts) -> parts[1] is Date "30JAN26"
	// OKX:    BTC-USD-260327-65000-C     (5 parts) -> parts[1] is Quote "USD"

	isBybit := false
	if len(parts) == 4 {
		isBybit = true
	} else if len(parts) >= 5 {
		// Distinguish Bybit vs OKX by parts[1]
		// OKX parts[1] is usually "USD" or "USDT" (alpha only)
		// Bybit parts[1] is Date "30JAN26" (digit+alpha)
		p1 := parts[1]
		hasDigit := false
		for _, r := range p1 {
			if r >= '0' && r <= '9' {
				hasDigit = true
				break
			}
		}

		if hasDigit {
			isBybit = true
		} else {
			// OKX Path
			isBybit = false
		}
	} else {
		return nil
	}

	if isBybit {
		// Bybit Logic
		// 4-part: Underlying-Date-Strike-Type
		// 5-part: Underlying-Date-Strike-Type-Quote (Ignore Quote)
		underlying = parts[0]
		dateStr = parts[1]
		strikeRaw = parts[2]
		typeRaw = parts[3]

		// Date Parsing for Bybit (DDMMMYY e.g. 27MAR26)
		if len(dateStr) >= 5 {
			// Manual parsing to avoid dependency on deprecated strings.Title
			// Format is usually DDMMMYY (7 chars) or DMMMYY (6 chars)
			// Last 2 are Year.
			// Preceding 3 are Month (JAN, FEB...).
			// Remaining prefix is Day.

			l := len(dateStr)
			if l < 5 {
				return nil
			}

			yearStr := dateStr[l-2:]
			monthStr := dateStr[l-5 : l-2]
			dayStr := dateStr[:l-5]

			// Parse Year
			year, err := strconv.Atoi(yearStr)
			if err != nil {
				return nil
			}
			year += 2000 // Assume 20xx

			// Parse Month
			var month time.Month
			switch strings.ToUpper(monthStr) {
			case "JAN":
				month = time.January
			case "FEB":
				month = time.February
			case "MAR":
				month = time.March
			case "APR":
				month = time.April
			case "MAY":
				month = time.May
			case "JUN":
				month = time.June
			case "JUL":
				month = time.July
			case "AUG":
				month = time.August
			case "SEP":
				month = time.September
			case "OCT":
				month = time.October
			case "NOV":
				month = time.November
			case "DEC":
				month = time.December
			default:
				return nil
			}

			// Parse Day
			day, err := strconv.Atoi(dayStr)
			if err != nil {
				return nil
			}

			expiryParsed = time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		}
	} else {
		// OKX Logic
		// Format: Underlying-Quote-Date-Strike-Type
		underlying = parts[0]
		// Skip parts[1] (USD)
		dateStr = parts[2]
		strikeRaw = parts[3]
		typeRaw = parts[4]

		// Parse YYMMDD
		expiryParsed, err = time.Parse("060102", dateStr)
	}

	if err != nil {
		return nil
	}

	strike, _ := strconv.ParseFloat(strikeRaw, 64)

	t := "call"
	if typeRaw == "P" || typeRaw == "p" {
		t = "put"
	}

	return &ParsedSymbol{
		Underlying: underlying,
		Expiry:     expiryParsed.Format("2006-01-02"), // ISO 8601
		Strike:     strike,
		Type:       t,
	}
}
