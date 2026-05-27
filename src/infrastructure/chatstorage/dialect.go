package chatstorage

import "strings"

func bindQuery(dialect, query string) string {
	if dialect != "postgres" {
		return query
	}

	var b strings.Builder
	arg := 1
	for _, ch := range query {
		if ch == '?' {
			b.WriteByte('$')
			b.WriteString(itoa(arg))
			arg++
			continue
		}
		b.WriteRune(ch)
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
