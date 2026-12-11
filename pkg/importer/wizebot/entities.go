// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package wizebot

import (
	"regexp"
	"strconv"
	"strings"
)

var namedEntities = map[string]string{
	"amp":    "&",
	"lt":     "<",
	"gt":     ">",
	"quot":   "\"",
	"apos":   "'",
	"nbsp":   " ",
	"iexcl":  "¡",
	"cent":   "¢",
	"pound":  "£",
	"curren": "¤",
	"yen":    "¥",
	"brvbar": "¦",
	"sect":   "§",
	"uml":    "¨",
	"copy":   "©",
	"ordf":   "ª",
	"laquo":  "«",
	"not":    "¬",
	"shy":    "­",
	"reg":    "®",
	"macr":   "¯",
	"deg":    "°",
	"plusmn": "±",
	"sup2":   "²",
	"sup3":   "³",
	"acute":  "´",
	"micro":  "µ",
	"para":   "¶",
	"middot": "·",
	"cedil":  "¸",
	"sup1":   "¹",
	"ordm":   "º",
	"raquo":  "»",
	"frac14": "¼",
	"frac12": "½",
	"frac34": "¾",
	"iquest": "¿",
	"times":  "×",
	"divide": "÷",
	"Agrave": "À",
	"Aacute": "Á",
	"Acirc":  "Â",
	"Atilde": "Ã",
	"Auml":   "Ä",
	"Aring":  "Å",
	"AElig":  "Æ",
	"Ccedil": "Ç",
	"Egrave": "È",
	"Eacute": "É",
	"Ecirc":  "Ê",
	"Euml":   "Ë",
	"Igrave": "Ì",
	"Iacute": "Í",
	"Icirc":  "Î",
	"Iuml":   "Ï",
	"ETH":    "Ð",
	"Ntilde": "Ñ",
	"Ograve": "Ò",
	"Oacute": "Ó",
	"Ocirc":  "Ô",
	"Otilde": "Õ",
	"Ouml":   "Ö",
	"Oslash": "Ø",
	"Ugrave": "Ù",
	"Uacute": "Ú",
	"Ucirc":  "Û",
	"Uuml":   "Ü",
	"Yacute": "Ý",
	"THORN":  "Þ",
	"szlig":  "ß",
	"agrave": "à",
	"aacute": "á",
	"acirc":  "â",
	"atilde": "ã",
	"auml":   "ä",
	"aring":  "å",
	"aelig":  "æ",
	"ccedil": "ç",
	"egrave": "è",
	"eacute": "é",
	"ecirc":  "ê",
	"euml":   "ë",
	"igrave": "ì",
	"iacute": "í",
	"icirc":  "î",
	"iuml":   "ï",
	"eth":    "ð",
	"ntilde": "ñ",
	"ograve": "ò",
	"oacute": "ó",
	"ocirc":  "ô",
	"otilde": "õ",
	"ouml":   "ö",
	"oslash": "ø",
	"ugrave": "ù",
	"uacute": "ú",
	"ucirc":  "û",
	"uuml":   "ü",
	"yacute": "ý",
	"thorn":  "þ",
	"yuml":   "ÿ",
	"OElig":  "Œ",
	"oelig":  "œ",
	"Scaron": "Š",
	"scaron": "š",
	"Yuml":   "Ÿ",
	"fnof":   "ƒ",
	"ensp":   " ",
	"emsp":   " ",
	"thinsp": " ",
	"ndash":  "–",
	"mdash":  "\xe2\x80\x94",
	"lsquo":  "‘",
	"rsquo":  "’",
	"sbquo":  "‚",
	"ldquo":  "“",
	"rdquo":  "”",
	"bdquo":  "„",
	"dagger": "†",
	"Dagger": "‡",
	"bull":   "•",
	"hellip": "…",
	"permil": "‰",
	"prime":  "′",
	"Prime":  "″",
	"lsaquo": "‹",
	"rsaquo": "›",
	"oline":  "‾",
	"frasl":  "⁄",
	"euro":   "€",
	"trade":  "™",
	"larr":   "←",
	"uarr":   "↑",
	"rarr":   "→",
	"darr":   "↓",
	"harr":   "↔",
}

var entityReference = regexp.MustCompile(`&(#[Xx]?[0-9A-Fa-f]+|[A-Za-z][A-Za-z0-9]*);`)

const maxCodePoint = 0x10ffff

func isUsableCodePoint(code int) bool {
	if code < 1 || code > maxCodePoint {
		return false
	}
	return code < 0xd800 || code > 0xdfff
}

func numericChar(raw, body string) string {
	base, digits := 10, body[1:]
	if hasHexPrefix(digits) {
		base, digits = 16, digits[1:]
	}
	code, ok := leadingInt(digits, base)
	if !ok || !isUsableCodePoint(code) {
		return raw
	}
	return string(rune(code))
}

func hasHexPrefix(digits string) bool {
	return strings.HasPrefix(digits, "x") || strings.HasPrefix(digits, "X")
}

func leadingInt(digits string, base int) (int, bool) {
	end := 0
	for end < len(digits) && isDigitOf(digits[end], base) {
		end++
	}
	if end == 0 {
		return 0, false
	}
	code, err := strconv.ParseInt(digits[:end], base, 32)
	if err != nil {
		return maxCodePoint + 1, true
	}
	return int(code), true
}

func isDigitOf(c byte, base int) bool {
	if c >= '0' && c <= '9' {
		return true
	}
	return base == 16 && (c|0x20 >= 'a' && c|0x20 <= 'f')
}

func decodeEntities(input string) string {
	if !strings.Contains(input, "&") {
		return input
	}
	return entityReference.ReplaceAllStringFunc(input, func(raw string) string {
		body := raw[1 : len(raw)-1]
		if strings.HasPrefix(body, "#") {
			return numericChar(raw, body)
		}
		if decoded, ok := namedEntities[body]; ok {
			return decoded
		}
		return raw
	})
}
