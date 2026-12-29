package main

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// session carries what a browser would carry between replayed requests: cookies, the
// page's CSRF token and tokens a login returned. Recorded values are REDACTED or long
// expired, so replay uses the ones the target hands out as it goes.
//
// shortcut: one signed-in user at a time; a recording that interleaves two users needs
// one fixture --dir per user.
type session struct {
	given   secretFlag // --secret values, always preferred
	cookies map[string]string
	csrf    string
	tokens  map[string]string // secret JSON fields the target returned, by fieldName
}

func newSession(given secretFlag) *session {
	return &session{given: given, cookies: map[string]string{}, tokens: map[string]string{}}
}

func fieldName(k string) string {
	return strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(k))
}

// isCSRF knows the field, meta and cookie names of Django, Rails, Laravel, Flask-WTF,
// Express csurf, Symfony and ASP.NET.
func isCSRF(k string) bool {
	switch fieldName(k) {
	case "csrf", "csrftoken", "xsrftoken", "csrfmiddlewaretoken", "authenticitytoken", "requestverificationtoken":
		return true
	}
	return k == "_token" || strings.HasSuffix(k, "[_token]")
}

var (
	tagRE  = regexp.MustCompile(`(?is)<(?:input|meta)\s[^>]*>`)
	attrRE = regexp.MustCompile(`(?is)\s(name|value|content)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))`)
)

// csrfTag returns the token held by a hidden input or meta tag, and whether it is one.
func csrfTag(tag []byte) (token string, isMeta, ok bool) {
	for _, a := range attrRE.FindAllSubmatch(tag, -1) {
		v := string(a[2]) + string(a[3]) + string(a[4])
		if strings.EqualFold(string(a[1]), "name") {
			ok = isCSRF(v)
		} else {
			token = v
		}
	}
	return token, strings.EqualFold(string(tag[1:5]), "meta"), ok && token != ""
}

// maskCSRF blanks CSRF tokens in HTML: they differ on every page view by design.
func maskCSRF(b []byte) []byte {
	return tagRE.ReplaceAllFunc(b, func(tag []byte) []byte {
		if token, _, ok := csrfTag(tag); ok {
			return []byte(strings.Replace(string(tag), token, "<masked>", 1))
		}
		return tag
	})
}

// learn remembers what resp would leave in a browser.
func (s *session) learn(resp Response) {
	for _, c := range (&http.Response{Header: resp.Headers}).Cookies() {
		if c.MaxAge < 0 || (!c.Expires.IsZero() && c.Expires.Before(time.Now())) {
			delete(s.cookies, c.Name)
		} else {
			s.cookies[c.Name] = c.Value
		}
	}
	input := ""
	for _, tag := range tagRE.FindAll(resp.Body, -1) {
		if token, isMeta, ok := csrfTag(tag); ok {
			input = html.UnescapeString(token)
			if isMeta {
				break // Rails: the page-wide token works for every form, a form's own does not
			}
		}
	}
	if input != "" {
		s.csrf = input
	}
	rewriteFields(resp.Body, resp.Headers.Get("Content-Type"), func(k string, v any) (any, bool) {
		if text, ok := v.(string); ok && isSecretField(k) {
			if isCSRF(k) {
				s.csrf = text
			} else {
				s.tokens[fieldName(k)] = text
			}
		}
		return nil, false
	})
}

// fill puts live values into the request fields record blanked, so logins, token
// refreshes and CSRF-protected forms replay.
func (s *session) fill(body []byte, contentType string) []byte {
	return rewriteFields(body, contentType, func(k string, v any) (any, bool) {
		if val, ok := s.given[k]; ok && v == redacted {
			return val, true
		}
		if isCSRF(k) && s.csrf != "" {
			return s.csrf, true
		}
		val, ok := s.tokens[fieldName(k)]
		return val, ok && v == redacted
	})
}

// apply sets the credentials on a replayed request, but only where the recorded request
// had them, so anonymous requests stay anonymous.
func (s *session) apply(req *http.Request, recorded http.Header) {
	if old := recorded.Get("Cookie"); old != "" {
		all := map[string]string{}
		if old != redacted {
			for _, c := range (&http.Request{Header: http.Header{"Cookie": {old}}}).Cookies() {
				all[c.Name] = c.Value
			}
		}
		for k, v := range s.cookies {
			all[k] = v
		}
		pairs := make([]string, 0, len(all))
		for k, v := range all {
			pairs = append(pairs, k+"="+v)
		}
		req.Header.Del("Cookie")
		if len(pairs) > 0 {
			req.Header.Set("Cookie", strings.Join(pairs, "; "))
		}
	}
	if recorded.Get("Authorization") == redacted {
		for _, k := range []string{"accesstoken", "token", "idtoken"} {
			if t := s.tokens[k]; t != "" {
				req.Header.Set("Authorization", "Bearer "+t)
				break
			}
		}
	}
	for _, h := range []string{"X-Csrf-Token", "X-Csrftoken", "X-Xsrf-Token"} {
		if recorded.Get(h) == "" {
			continue
		}
		if h == "X-Csrf-Token" && s.csrf != "" {
			req.Header.Set(h, s.csrf)
			continue
		}
		for name, v := range s.cookies { // Django and Laravel read it back from a cookie
			if isCSRF(name) {
				if u, err := url.QueryUnescape(v); err == nil {
					v = u
				}
				req.Header.Set(h, v)
			}
		}
	}
}

// signsIn reports whether replaying f gives the session something later requests need.
func signsIn(f Fixture) bool {
	return f.Expected.Headers.Get("Set-Cookie") != "" || strings.Contains(string(f.Expected.Body), `"`+redacted+`"`)
}
