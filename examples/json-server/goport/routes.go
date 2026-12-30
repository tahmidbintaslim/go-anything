package main

import (
	"cmp"
	"crypto/rand"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// route finds and runs the handler. A nil value is a 404.
func (s *server) route(q *request, path []string) (int, any) {
	if len(path) > 1 && path[len(path)-1] == "" { // /posts/ is /posts
		path = path[:len(path)-1]
	}
	read := q.method == http.MethodGet || q.method == http.MethodHead
	if len(path) == 1 && read && strings.EqualFold(path[0], "db") {
		return http.StatusOK, s.db
	}
	if len(path) == 3 && (read || q.method == http.MethodPost) { // /posts/1/comments is /comments with postId=1
		key, id := singular(param(path[0]))+"Id", param(path[1])
		if body, ok := q.body.(*object); ok && !read {
			body.set(key, id)
		} else {
			q.query.set(key, id)
		}
		path = path[2:]
	}
	i := slices.IndexFunc(s.db.keys, func(k string) bool { return k != "$schema" && strings.EqualFold(k, param(path[0])) })
	if i < 0 {
		return 0, nil
	}
	name := s.db.keys[i]
	switch v := s.db.vals[i].(type) {
	case []any:
		switch {
		case len(path) == 1 && read:
			return http.StatusOK, s.list(q, name, v)
		case len(path) == 1 && q.method == http.MethodPost:
			return http.StatusCreated, s.create(q, i, v)
		case len(path) == 2:
			id := param(path[1])
			switch q.method {
			case http.MethodGet, http.MethodHead:
				return http.StatusOK, s.show(q, name, v, id)
			case http.MethodPut, http.MethodPatch:
				return http.StatusOK, s.update(q, v, id)
			case http.MethodDelete:
				return http.StatusOK, s.destroy(i, v, id)
			}
		}
	case *object:
		if len(path) == 1 {
			return s.single(q, i, v)
		}
	}
	return 0, nil
}

func param(s string) string {
	if u, err := url.PathUnescape(s); err == nil {
		return u
	}
	return s
}

// single serves an object such as /profile.
func (s *server) single(q *request, i int, v *object) (int, any) {
	status := http.StatusOK
	switch q.method {
	case http.MethodGet, http.MethodHead:
		return status, v
	case http.MethodPost:
		q.header.Set("Access-Control-Expose-Headers", "Location")
		q.header.Set("Location", q.url)
		status = http.StatusCreated
		s.db.vals[i] = q.body
	case http.MethodPut:
		s.db.vals[i] = q.body
	case http.MethodPatch:
		if body, ok := q.body.(*object); ok {
			v.assign(body)
		}
	default:
		return 0, nil
	}
	s.save()
	return status, s.db.vals[i]
}

func (s *server) list(q *request, name string, all []any) any {
	params := &q.query
	search := params.take("q")
	start, end := params.take("_start"), params.take("_end")
	sort, order := params.take("_sort"), params.take("_order")
	limit, page := params.take("_limit"), params.vals["_page"]
	embed, expand := params.take("_embed"), params.take("_expand")

	// A name no record has is not a filter.
	for _, k := range slices.Clone(params.names) {
		if k == "callback" || k == "_" || operator.MatchString(k) {
			if len(all) == 0 {
				params.take(k)
			}
			continue
		}
		if !slices.ContainsFunc(all, func(v any) bool { _, ok := lookup(v, k); return ok }) {
			params.take(k)
		}
	}

	var filters []func(any) bool
	if text := strings.ToLower(first(search)); text != "" || len(search) > 1 {
		filters = append(filters, func(v any) bool { return text != "" && contains(v, text) })
	}
	for _, k := range params.names {
		if k != "callback" && k != "_" {
			filters = append(filters, filter(k, params.vals[k]))
		}
	}
	items := make([]any, 0, len(all))
next:
	for _, v := range all {
		for _, keep := range filters {
			if !keep(v) {
				continue next
			}
		}
		items = append(items, v)
	}

	if first(sort) != "" {
		if len(sort) > 1 {
			panic(jsError("TypeError: _sort.split is not a function"))
		}
		if len(order) > 1 {
			panic(jsError(`TypeError: (_order || "").split is not a function`))
		}
		sortBy(items, strings.Split(sort[0], ","), strings.Split(strings.ToLower(first(order)), ","))
	}

	if first(end) != "" || first(limit) != "" || first(page) != "" {
		q.header.Set("X-Total-Count", strconv.Itoa(len(items)))
		expose := "X-Total-Count"
		if first(page) != "" {
			expose += ", Link"
		}
		q.header.Set("Access-Control-Expose-Headers", expose)
	}
	from, _ := parseInt(first(start))
	switch {
	case first(page) != "":
		items = q.paginate(items, first(page), first(limit))
	case first(end) != "":
		n, _ := parseInt(first(end))
		items = slice(items, from, n)
	case first(limit) != "":
		n, _ := parseInt(first(limit))
		items = slice(items, from, from+n)
	}
	if len(embed)+len(expand) > 0 {
		for i, v := range items {
			items[i] = s.relate(name, v, embed, expand)
		}
	}
	return items
}

var operator = regexp.MustCompile(`(_lte|_gte|_ne|_like)$`)

// filter builds the test for one query name, such as author, views_gte or title_like.
func filter(name string, want []string) func(any) bool {
	op := operator.FindString(name)
	path := strings.TrimSuffix(name, op)
	var test func(v any, i int) bool
	switch op {
	case "_gte":
		test = func(v any, i int) bool {
			less, greater := compare(want[i], v)
			return less || !greater && equal(want[i], v)
		}
	case "_lte":
		test = func(v any, i int) bool {
			less, greater := compare(want[i], v)
			return greater || !less && equal(want[i], v)
		}
	case "_ne":
		test = func(v any, i int) bool { return want[i] != toString(v) }
	case "_like":
		res := make([]*regexp.Regexp, len(want))
		test = func(v any, i int) bool {
			if res[i] == nil {
				// shortcut: Go's regexp has no lookaround or backreferences; json-server accepts them
				re, err := regexp.Compile("(?i)" + want[i])
				if err != nil {
					panic(jsError("SyntaxError: Invalid regular expression: /" + want[i] + "/i"))
				}
				res[i] = re
			}
			return res[i].MatchString(toString(v))
		}
	default:
		test = func(v any, i int) bool { return want[i] == toString(v) }
	}
	return func(record any) bool {
		v, _ := lookup(record, path)
		if v == nil {
			return false
		}
		for i := range want {
			if test(v, i) != (op == "_ne") {
				return op != "_ne"
			}
		}
		return op == "_ne"
	}
}

// equal is a <= b && a >= b: two texts, or two numbers neither of which is NaN.
func equal(a, b any) bool {
	a, b = primitive(a), primitive(b)
	if y, ok := b.(string); ok {
		return a == y
	}
	return toNumber(a) == toNumber(b)
}

// contains is the ?q= search through every value at any depth.
func contains(v any, text string) bool {
	switch v := v.(type) {
	case []any:
		return slices.ContainsFunc(v, func(x any) bool { return contains(x, text) })
	case *object:
		return slices.ContainsFunc(v.vals, func(x any) bool { return contains(x, text) })
	case string:
		return strings.Contains(strings.ToLower(v), text)
	case float64:
		return v != 0 && strings.Contains(toString(v), text)
	case bool:
		return v && strings.Contains("true", text)
	}
	return false
}

func sortBy(items []any, fields, orders []string) {
	slices.SortStableFunc(items, func(a, b any) int {
		for i, f := range fields {
			x, okX := lookup(a, f)
			y, okY := lookup(b, f)
			if c := order(x, okX, y, okY); c != 0 {
				if i < len(orders) && orders[i] == "desc" {
					return -c
				}
				return c
			}
		}
		return 0
	})
}

// order is lodash's: values, then null, then missing.
func order(a any, okA bool, b any, okB bool) int {
	rank := func(v any, ok bool) int {
		switch {
		case !ok:
			return 2
		case v == nil:
			return 1
		}
		return 0
	}
	if x, y := rank(a, okA), rank(b, okB); x+y > 0 {
		return cmp.Compare(x, y)
	}
	switch less, greater := compare(a, b); {
	case less:
		return -1
	case greater:
		return 1
	}
	return 0
}

func (q *request) paginate(all []any, pageText, limitText string) []any {
	page, _ := parseInt(pageText)
	page = max(page, 1)
	limit, _ := parseInt(limitText)
	if limit == 0 {
		limit = 10
	}
	if limit < 0 || page > math.MaxInt32 {
		return []any{} // shortcut: json-server counts a negative page size from the end of the list
	}
	items := slice(all, (page-1)*limit, page*limit)
	var links []string
	link := func(rel string, n int) {
		u := strings.Replace(q.url, "page="+strconv.Itoa(page), "page="+strconv.Itoa(n), 1)
		links = append(links, "<"+u+`>; rel="`+rel+`"`)
	}
	if len(items) > 0 && len(items) < len(all) {
		link("first", 1)
		if page > 1 {
			link("prev", page-1)
		}
		if page*limit < len(all) {
			link("next", page+1)
		}
		link("last", (len(all)+limit-1)/limit)
	}
	q.header.Set("Link", strings.Join(links, ", "))
	return items
}

// slice is Array.prototype.slice, where a negative number counts from the end.
func slice(v []any, from, to int) []any {
	at := func(i int) int {
		if i < 0 {
			i += len(v)
		}
		return min(max(i, 0), len(v))
	}
	return v[at(from):max(at(from), at(to))]
}

// relate copies a record and adds its children (_embed) and parents (_expand).
func (s *server) relate(name string, v any, embed, expand []string) any {
	record, ok := v.(*object)
	if !ok {
		return v
	}
	record = record.clone()
	for _, other := range embed {
		if other == "" {
			continue
		}
		key := singular(name) + "Id"
		id, _ := record.get("id")
		found := []any{}
		for _, x := range s.records(other) {
			if o, ok := x.(*object); ok && id != nil {
				if v, ok := o.get(key); ok && same(v, id) {
					found = append(found, x)
				}
			}
		}
		record.set(other, found)
	}
	for _, other := range expand {
		if all := s.records(plural(other)); all != nil && other != "" {
			id, ok := record.get(other + "Id")
			if parent := byID(all, id, ok); parent != nil {
				record.set(other, parent)
			} else {
				record.remove(other)
			}
		}
	}
	return record
}

func (s *server) records(name string) []any {
	v, _ := s.db.get(name)
	list, _ := v.([]any)
	return list
}

// same is ===: a child stored with postId "1" does not belong to post 1.
func same(a, b any) bool {
	switch a.(type) {
	case bool, float64, string:
		return a == b
	}
	return false
}

// byID finds a record by the text of its id, so 1 and "1" both find id 1.
func byID(all []any, id any, ok bool) *object {
	for _, v := range all {
		o, isObject := v.(*object)
		if !isObject {
			continue
		}
		if x, has := o.get("id"); has {
			if x == nil || !ok || id == nil {
				kind := "undefined"
				if x == nil || ok {
					kind = "null"
				}
				panic(jsError("TypeError: Cannot read properties of " + kind + " (reading 'toString')"))
			}
			if toString(x) == toString(id) {
				return o
			}
		}
	}
	return nil
}

func (s *server) show(q *request, name string, all []any, id string) any {
	record := byID(all, id, true)
	if record == nil {
		return nil
	}
	return s.relate(name, record, q.query.vals["_embed"], q.query.vals["_expand"])
}

func (s *server) create(q *request, i int, all []any) any {
	record, ok := q.body.(*object)
	if !ok { // shortcut: json-server stores a posted list as a record without an id
		panic(jsError("TypeError: want a JSON object"))
	}
	switch id, _ := record.get("id"); id {
	case nil, false, 0.0, "":
		record.set("id", nextID(all))
	default:
		if byID(all, id, true) != nil {
			panic(jsError("Error: Insert failed, duplicate id"))
		}
	}
	s.db.vals[i] = append(all, record)
	s.save()
	id, _ := record.get("id")
	q.header.Set("Access-Control-Expose-Headers", "Location")
	q.header.Set("Location", q.url+"/"+url.PathEscape(toString(id)))
	return record
}

// nextID is one more than the highest id, or a random text id when ids are texts.
func nextID(all []any) any {
	if len(all) == 0 {
		return 1.0
	}
	var top any
	for _, v := range all {
		if id, _ := lookup(v, "id"); id != nil {
			if _, greater := compare(id, top); greater || top == nil {
				top = id
			}
		}
	}
	if top == nil {
		panic(jsError("TypeError: Cannot read properties of undefined (reading 'id')"))
	}
	if n, ok := top.(float64); ok {
		return n + 1
	}
	const alphabet = "useandom-26T198340PX75pxJACKVERYMINDBUSHWOLF_GQZbfghjklqvwyzrict"
	b := make([]byte, 7)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[b[i]&63]
	}
	return string(b)
}

func (s *server) update(q *request, all []any, id string) any {
	record := byID(all, id, true)
	if record == nil {
		s.save()
		return nil
	}
	own, _ := record.get("id")
	if q.method == http.MethodPut {
		*record = object{}
	}
	if body, ok := q.body.(*object); ok {
		record.assign(body)
	}
	record.set("id", own)
	s.save()
	return record
}

// destroy removes a record, then every record whose parent does not exist.
func (s *server) destroy(i int, all []any, id string) any {
	record := byID(all, id, true)
	if record != nil {
		s.db.vals[i] = without(all, record)
	}
	type orphan struct {
		list int
		id   any
		ok   bool
	}
	var orphans []orphan
	for i, v := range s.db.vals {
		list, _ := v.([]any)
		for _, v := range list {
			o, ok := v.(*object)
			if !ok {
				continue
			}
			for j, k := range o.keys {
				parent, isKey := strings.CutSuffix(k, "Id")
				if !isKey {
					continue
				}
				if p, ok := s.db.get(plural(parent)); ok {
					if parents, ok := p.([]any); ok && byID(parents, o.vals[j], true) == nil {
						id, ok := o.get("id")
						orphans = append(orphans, orphan{i, id, ok})
					}
				}
			}
		}
	}
	for _, o := range orphans {
		list := s.db.vals[o.list].([]any)
		if r := byID(list, o.id, o.ok); r != nil {
			s.db.vals[o.list] = without(list, r)
		}
	}
	s.save()
	if record == nil {
		return nil
	}
	return &object{}
}

func without(all []any, record *object) []any {
	return slices.DeleteFunc(all, func(v any) bool { return v == any(record) })
}
