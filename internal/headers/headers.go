package headers

import (
	"fmt"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	s := string(data)

	if strings.Contains(s, "\r\n") {
		if strings.HasPrefix(s, "\r\n") {
			return 2, true, nil
		}

		s, _, _ = strings.Cut(s, "\r\n")

		consumedBytes := len(s) + len("\r\n")

		key, value, found := strings.Cut(s, ":")
		if found == false {
			return 0, false, fmt.Errorf("field line has no colon ':' character")
		}

		if len(key) == 0 {
			return 0, false, fmt.Errorf("field line has no field name")
		}

		if strings.ContainsAny(key, " \t") {
			return 0, false, fmt.Errorf("field name contains whitespace")
		}

		value = strings.TrimSpace(value)

		h[key] = value

		return consumedBytes, false, nil
	}

	return 0, false, nil
}
