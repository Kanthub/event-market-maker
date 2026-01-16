package quote_processor

import "strconv"

func parseFloat(v interface{}) (float64, bool) {
	if v == nil {
		return 0, false
	}
	switch i := v.(type) {
	case float64:
		return i, true
	case string:
		f, err := strconv.ParseFloat(i, 64)
		return f, err == nil
	}
	return 0, false
}

func getFloat(m map[string]interface{}, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			f, ok := parseFloat(v)
			if ok {
				return f
			}
		}
	}
	return 0
}
