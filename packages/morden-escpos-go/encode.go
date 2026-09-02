// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"fmt"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func encodeText(content, encodingName string) ([]byte, error) {
	normalized := normalizeCurrencySymbol(content, encodingName)
	enc, err := encodingByName(encodingName)
	if err != nil {
		return nil, err
	}
	out, _, err := transform.Bytes(enc.NewEncoder(), []byte(normalized))
	return out, err
}

func encodingByName(name string) (encoding.Encoding, error) {
	switch strings.ToLower(strings.ReplaceAll(name, "-", "")) {
	case "utf8", "":
		return unicode.UTF8, nil
	case "gb18030":
		return simplifiedchinese.GB18030, nil
	case "gbk", "cp936":
		return simplifiedchinese.GBK, nil
	case "gb2312":
		return simplifiedchinese.GBK, nil
	case "shiftjis", "shift_jis", "sjis":
		return japanese.ShiftJIS, nil
	case "big5":
		return traditionalchinese.Big5, nil
	default:
		if strings.EqualFold(name, "utf-8") {
			return unicode.UTF8, nil
		}
		if strings.EqualFold(name, "shift_jis") {
			return japanese.ShiftJIS, nil
		}
		return nil, fmt.Errorf("unsupported encoding %q", name)
	}
}

func normalizeCurrencySymbol(content, encodingName string) string {
	if !isGBFamily(encodingName) {
		return content
	}
	return strings.ReplaceAll(content, "\u00A5", "\uFFE5")
}

func isGBFamily(encodingName string) bool {
	lower := strings.ToLower(encodingName)
	return strings.Contains(lower, "gbk") ||
		strings.Contains(lower, "gb2312") ||
		strings.Contains(lower, "gb18030") ||
		strings.Contains(lower, "cp936")
}

func charDisplayWidth(r rune) int {
	if r > 0x7F && r <= 0xFFFF {
		return 2
	}
	return 1
}

func textDisplayLength(s string) int {
	n := 0
	for _, r := range s {
		n += charDisplayWidth(r)
	}
	return n
}

func textDisplaySubstring(s string, start int, end int) string {
	var acc int
	var b strings.Builder
	for _, r := range s {
		acc += charDisplayWidth(r)
		if acc > start && (end <= 0 || acc <= end) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func getParityBit(str string) string {
	parity := 0
	runes := []rune(str)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	reversed := string(runes)
	for counter := 0; counter < len(reversed); counter++ {
		digit := int(reversed[counter] - '0')
		weight := 1
		if (counter+1)%2 == 1 {
			weight = 3
		}
		parity += digit * weight
	}
	return fmt.Sprintf("%d", (10-(parity%10))%10)
}

func codeLengthPrefix(str string) []byte {
	hex := fmt.Sprintf("%02x", len(str))
	n, err := parseHexBytes(hex)
	if err != nil {
		return []byte{byte(len(str))}
	}
	return n
}

func parseHexBytes(s string) ([]byte, error) {
	cleaned := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' || c == ':' {
			continue
		}
		cleaned = append(cleaned, c)
	}
	if len(cleaned)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	out := make([]byte, len(cleaned)/2)
	for i := 0; i < len(out); i++ {
		hi, ok1 := hexNibble(cleaned[i*2])
		lo, ok2 := hexNibble(cleaned[i*2+1])
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("invalid hex")
		}
		out[i] = hi<<4 | lo
	}
	return out, nil
}

func hexNibble(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}
