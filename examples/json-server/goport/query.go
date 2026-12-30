package main

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// query is Express's req.query: names in order, each with one or more values.
type query struct {
	names []string
	vals  map[string][]string
}

// notText stands for a value that is an object, as in ?a[b]=1. It equals no field.
const notText = "[object Object]"

var bracket = regexp.MustCompile(`^([^\[]+)\[([^\]]*)\]`)

func parseQuery(raw string) query {
	q := query{vals: map[string][]string{}}
	for part := range strings.SplitSeq(raw, "&") {
		if part == "" {
			continue
		}
		k, v, _ := strings.Cut(part, "=")
		k, v = unescape(k), unescape(v)
		if m := bracket.FindStringSubmatch(k); m != nil {
			k = m[1]
			if n, err := strconv.Atoi(m[2]); m[2] != "" && (err != nil || n > 20) { // a[]= and a[0]= are lists
				v = notText
			}
		}
		if k != "" {
			q.add(k, v)
		}
	}
	return q
}

func unescape(s string) string {
	s = strings.ReplaceAll(s, "+", " ")
	if u, err := url.PathUnescape(s); err == nil && utf8.ValidString(u) {
		return u
	}
	return s
}

func (q *query) add(k, v string) {
	if _, ok := q.vals[k]; !ok {
		q.names = append(q.names, k)
	}
	q.vals[k] = append(q.vals[k], v)
}

func (q *query) set(k, v string) { q.take(k); q.add(k, v) }

// take removes and returns a name's values.
func (q *query) take(k string) []string {
	v, ok := q.vals[k]
	if ok {
		delete(q.vals, k)
		q.names = slices.DeleteFunc(q.names, func(n string) bool { return n == k })
	}
	return v
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[0]
}
