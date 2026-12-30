package main

// The JavaScript behaviour json-server's answers depend on: objects that keep key order,
// String(x), Number(x), a < b, JSON.stringify and lodash property paths.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
)

// object is a JSON object in insertion order. Values are nil, bool, float64, string,
// []any or *object. Records are small, so lookup is a scan.
type object struct {
	keys []string
	vals []any
}

func (o *object) get(k string) (any, bool) {
	for i, key := range o.keys {
		if key == k {
			return o.vals[i], true
		}
	}
	return nil, false
}

func (o *object) set(k string, v any) {
	if i := slices.Index(o.keys, k); i >= 0 {
		o.vals[i] = v
		return
	}
	at := len(o.keys)
	if n, ok := arrayIndex(k); ok { // JavaScript lists integer keys first, ascending
		for at = 0; at < len(o.keys); at++ {
			if m, ok := arrayIndex(o.keys[at]); !ok || m > n {
				break
			}
		}
	}
	o.keys = slices.Insert(o.keys, at, k)
	o.vals = slices.Insert(o.vals, at, v)
}

func (o *object) remove(k string) {
	if i := slices.Index(o.keys, k); i >= 0 {
		o.keys = slices.Delete(o.keys, i, i+1)
		o.vals = slices.Delete(o.vals, i, i+1)
	}
}

func (o *object) assign(src *object) {
	for i, k := range src.keys {
		o.set(k, src.vals[i])
	}
}

func (o *object) clone() *object {
	return &object{slices.Clone(o.keys), slices.Clone(o.vals)}
}

func arrayIndex(k string) (uint64, bool) {
	n, err := strconv.ParseUint(k, 10, 32)
	return n, err == nil && n < math.MaxUint32 && strconv.FormatUint(n, 10) == k
}

func parseJSON(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	v, err := parseValue(d)
	if err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after JSON")
	}
	return v, nil
}

func parseValue(d *json.Decoder) (any, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch t {
	case json.Delim('['):
		a := []any{}
		for d.More() {
			v, err := parseValue(d)
			if err != nil {
				return nil, err
			}
			a = append(a, v)
		}
		_, err = d.Token()
		return a, err
	case json.Delim('{'):
		o := &object{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return nil, err
			}
			v, err := parseValue(d)
			if err != nil {
				return nil, err
			}
			o.set(k.(string), v)
		}
		_, err = d.Token()
		return o, err
	}
	return t, nil
}

// appendJSON is JSON.stringify(v, null, 2).
func appendJSON(b []byte, v any, depth int) []byte {
	switch v := v.(type) {
	case nil:
		return append(b, "null"...)
	case bool:
		return strconv.AppendBool(b, v)
	case float64:
		return appendNumber(b, v)
	case string:
		return appendString(b, v)
	case []any:
		if len(v) == 0 {
			return append(b, "[]"...)
		}
		b = append(b, '[')
		for i, x := range v {
			if i > 0 {
				b = append(b, ',')
			}
			b = appendJSON(newline(b, depth+1), x, depth+1)
		}
		return append(newline(b, depth), ']')
	case *object:
		if len(v.keys) == 0 {
			return append(b, "{}"...)
		}
		b = append(b, '{')
		for i, k := range v.keys {
			if i > 0 {
				b = append(b, ',')
			}
			b = append(appendString(newline(b, depth+1), k), ": "...)
			b = appendJSON(b, v.vals[i], depth+1)
		}
		return append(newline(b, depth), '}')
	}
	panic("not a JSON value")
}

func newline(b []byte, depth int) []byte {
	b = append(b, '\n')
	for range depth {
		b = append(b, "  "...)
	}
	return b
}

func appendNumber(b []byte, f float64) []byte {
	switch abs := math.Abs(f); {
	case f == 0: // also -0
		return append(b, '0')
	case abs == math.Trunc(abs) && abs < 1<<53:
		return strconv.AppendInt(b, int64(f), 10)
	case abs < 1e-6 || abs >= 1e21:
		n := len(b)
		b = strconv.AppendFloat(b, f, 'e', -1, 64)
		if e := len(b) - 4; e > n && b[e] == 'e' && b[e+2] == '0' { // e-07 is e-7 in JavaScript
			b = append(b[:e+2], b[e+3])
		}
		return b
	}
	return strconv.AppendFloat(b, f, 'f', -1, 64)
}

func appendString(b []byte, s string) []byte {
	const hex = "0123456789abcdef"
	b = append(b, '"')
	from := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x20 && c != '"' && c != '\\' {
			continue
		}
		b = append(b, s[from:i]...)
		from = i + 1
		switch c {
		case '"', '\\':
			b = append(b, '\\', c)
		case '\b':
			b = append(b, `\b`...)
		case '\f':
			b = append(b, `\f`...)
		case '\n':
			b = append(b, `\n`...)
		case '\r':
			b = append(b, `\r`...)
		case '\t':
			b = append(b, `\t`...)
		default:
			b = append(b, `\u00`...)
			b = append(b, hex[c>>4], hex[c&15])
		}
	}
	return append(append(b, s[from:]...), '"')
}

// toString is String(v).
func toString(v any) string {
	switch v := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return string(appendNumber(nil, v))
	case string:
		return v
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			if x != nil {
				parts[i] = toString(x)
			}
		}
		return strings.Join(parts, ",")
	}
	return "[object Object]"
}

// toNumber is Number(v).
func toNumber(v any) float64 {
	switch v := v.(type) {
	case nil:
		return 0
	case bool:
		if v {
			return 1
		}
		return 0
	case float64:
		return v
	}
	s := strings.TrimSpace(toString(v))
	if s == "" {
		return 0
	}
	if len(s) > 2 && s[0] == '0' && strings.ContainsRune("xXoObB", rune(s[1])) {
		n, err := strconv.ParseUint(s, 0, 64)
		if err != nil {
			return math.NaN()
		}
		return float64(n)
	}
	switch strings.TrimLeft(s, "+-") {
	case "Infinity":
	default:
		if strings.ContainsAny(s, "xXpP_iInN") { // spellings only Go accepts
			return math.NaN()
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return math.NaN()
	}
	return f
}

// compare returns a<b and a>b as JavaScript does: text order for two strings, numbers
// otherwise. Both are false for equal values and for anything that is not a number.
func compare(a, b any) (less, greater bool) {
	a, b = primitive(a), primitive(b)
	if x, ok := a.(string); ok {
		if y, ok := b.(string); ok {
			// shortcut: bytes, not UTF-16 units; differs only for emoji against U+E000-U+FFFF
			return x < y, x > y
		}
	}
	x, y := toNumber(a), toNumber(b)
	return x < y, x > y
}

func primitive(v any) any {
	switch v.(type) {
	case []any, *object:
		return toString(v)
	}
	return v
}

// lookup is lodash's _.get and _.has: a direct key first, then a path such as meta.lang.
func lookup(v any, path string) (any, bool) {
	if o, ok := v.(*object); ok {
		if x, ok := o.get(path); ok {
			return x, true
		}
	}
	if !strings.ContainsAny(path, ".[") {
		return child(v, path)
	}
	ok := true
	for _, k := range strings.Split(strings.NewReplacer("[", ".", "]", "").Replace(path), ".") {
		if v, ok = child(v, k); !ok {
			return nil, false
		}
	}
	return v, true
}

func child(v any, k string) (any, bool) {
	switch v := v.(type) {
	case *object:
		return v.get(k)
	case []any:
		if k == "length" {
			return float64(len(v)), true
		}
		if i, ok := arrayIndex(k); ok && i < uint64(len(v)) {
			return v[i], true
		}
	case string:
		if k == "length" {
			return float64(len(utf16.Encode([]rune(v)))), true
		}
	}
	return nil, false
}

// parseInt is parseInt(s, 10); ok is false for NaN.
func parseInt(s string) (n int, ok bool) {
	s = strings.TrimSpace(s)
	end := 0
	if end < len(s) && (s[0] == '-' || s[0] == '+') {
		end++
	}
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	n, err := strconv.Atoi(s[:end])
	if errors.Is(err, strconv.ErrRange) {
		return max(min(n, 1<<40), -1<<40), true // far past any list, with room to add
	}
	return n, err == nil
}
