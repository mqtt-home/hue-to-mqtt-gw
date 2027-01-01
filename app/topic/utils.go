package topic

import (
	"strings"
	"unicode"
)

// Clean turns a resource name into a topic the broker accepts. The MQTT
// wildcards and control characters must not appear in a published topic: the
// broker answers them by closing the connection, and the client then resends
// the same message after every reconnect.
func Clean(topic string) string {
	result := strings.ToLower(topic)
	result = strings.ReplaceAll(result, " ", "-")
	result = strings.ReplaceAll(result, "ä", "ae")
	result = strings.ReplaceAll(result, "ö", "oe")
	result = strings.ReplaceAll(result, "ü", "ue")
	return strings.Map(func(r rune) rune {
		if r == '#' || r == '+' || unicode.IsControl(r) {
			return '-'
		}
		return r
	}, result)
}
