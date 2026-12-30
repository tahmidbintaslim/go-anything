package main

// Singular and plural forms, as in the pluralize package json-server uses to turn postId
// into posts. The rules are pluralize 8.0.0's, Copyright (c) 2013 Blake Embrey, MIT.

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

type rule struct{ pattern, replace string }

type inflector struct {
	from, to int // columns of irregular
	rules    []rule
	compile  func() []*regexp.Regexp
	cache    sync.Map
	cached   atomic.Int32
}

var (
	toPlural   = newInflector(0, 1, pluralRules)
	toSingular = newInflector(1, 0, singularRules)
)

func plural(w string) string   { return toPlural.apply(w) }
func singular(w string) string { return toSingular.apply(w) }

func newInflector(from, to int, rules []rule) *inflector {
	return &inflector{from: from, to: to, rules: rules, compile: sync.OnceValue(func() []*regexp.Regexp {
		res := make([]*regexp.Regexp, len(rules))
		for i, r := range rules {
			res[i] = regexp.MustCompile("(?i)" + r.pattern)
		}
		return res
	})}
}

func (f *inflector) apply(word string) string {
	if v, ok := f.cache.Load(word); ok {
		return v.(string)
	}
	out := f.inflect(word)
	if f.cached.Add(1) < 1000 { // words can come from the URL, so the cache must not grow for ever
		f.cache.Store(word, out)
	}
	return out
}

func (f *inflector) inflect(word string) string {
	token := strings.ToLower(word)
	for _, p := range irregular {
		if p[f.to] == token {
			return restoreCase(word, token)
		}
	}
	// The last pair wins: them, themself and himself all have the plural themselves.
	for _, p := range slices.Backward(irregular) {
		if p[f.from] == token {
			return restoreCase(word, p[f.to])
		}
	}
	if word == "" || slices.Contains(uncountable, token) {
		return word
	}
	for i, re := range slices.Backward(f.compile()) { // later rules are more specific
		m := re.FindStringSubmatchIndex(word)
		if m == nil {
			continue
		}
		result := string(re.ExpandString(nil, strings.ReplaceAll(strings.ReplaceAll(f.rules[i].replace, "$1", "${1}"), "$2", "${2}"), word, m))
		match := word[m[0]:m[1]]
		if match == "" {
			match = word[m[0]-1 : m[0]]
		}
		return word[:m[0]] + restoreCase(match, result) + word[m[1]:]
	}
	return word
}

func restoreCase(word, token string) string {
	switch {
	case word == token:
		return token
	case word == strings.ToLower(word):
		return strings.ToLower(token)
	case word == strings.ToUpper(word):
		return strings.ToUpper(token)
	}
	if _, n := utf8.DecodeRuneInString(word); word[:n] == strings.ToUpper(word[:n]) && token != "" {
		_, n := utf8.DecodeRuneInString(token)
		return strings.ToUpper(token[:n]) + strings.ToLower(token[n:])
	}
	return strings.ToLower(token)
}

// irregular holds singular and plural.
var irregular = [][2]string{
	{"i", "we"},
	{"me", "us"},
	{"he", "they"},
	{"she", "they"},
	{"them", "them"},
	{"myself", "ourselves"},
	{"yourself", "yourselves"},
	{"itself", "themselves"},
	{"herself", "themselves"},
	{"himself", "themselves"},
	{"themself", "themselves"},
	{"is", "are"},
	{"was", "were"},
	{"has", "have"},
	{"this", "these"},
	{"that", "those"},
	{"echo", "echoes"},
	{"dingo", "dingoes"},
	{"volcano", "volcanoes"},
	{"tornado", "tornadoes"},
	{"torpedo", "torpedoes"},
	{"genus", "genera"},
	{"viscus", "viscera"},
	{"stigma", "stigmata"},
	{"stoma", "stomata"},
	{"dogma", "dogmata"},
	{"lemma", "lemmata"},
	{"schema", "schemata"},
	{"anathema", "anathemata"},
	{"ox", "oxen"},
	{"axe", "axes"},
	{"die", "dice"},
	{"yes", "yeses"},
	{"foot", "feet"},
	{"eave", "eaves"},
	{"goose", "geese"},
	{"tooth", "teeth"},
	{"quiz", "quizzes"},
	{"human", "humans"},
	{"proof", "proofs"},
	{"carve", "carves"},
	{"valve", "valves"},
	{"looey", "looies"},
	{"thief", "thieves"},
	{"groove", "grooves"},
	{"pickaxe", "pickaxes"},
	{"passerby", "passersby"},
}

var pluralRules = []rule{
	{`s?$`, `s`},
	{`[^\x00-\x7F]$`, `$0`},
	{`([^aeiou]ese)$`, `$1`},
	{`(ax|test)is$`, `$1es`},
	{`(alias|[^aou]us|t[lm]as|gas|ris)$`, `$1es`},
	{`(e[mn]u)s?$`, `$1s`},
	{`([^l]ias|[aeiou]las|[ejzr]as|[iu]am)$`, `$1`},
	{`(alumn|syllab|vir|radi|nucle|fung|cact|stimul|termin|bacill|foc|uter|loc|strat)(?:us|i)$`, `$1i`},
	{`(alumn|alg|vertebr)(?:a|ae)$`, `$1ae`},
	{`(seraph|cherub)(?:im)?$`, `$1im`},
	{`(her|at|gr)o$`, `$1oes`},
	{`(agend|addend|millenni|dat|extrem|bacteri|desiderat|strat|candelabr|errat|ov|symposi|curricul|automat|quor)(?:a|um)$`, `$1a`},
	{`(apheli|hyperbat|periheli|asyndet|noumen|phenomen|criteri|organ|prolegomen|hedr|automat)(?:a|on)$`, `$1a`},
	{`sis$`, `ses`},
	{`(?:(kni|wi|li)fe|(ar|l|ea|eo|oa|hoo)f)$`, `$1$2ves`},
	{`([^aeiouy]|qu)y$`, `$1ies`},
	{`([^ch][ieo][ln])ey$`, `$1ies`},
	{`(x|ch|ss|sh|zz)$`, `$1es`},
	{`(matr|cod|mur|sil|vert|ind|append)(?:ix|ex)$`, `$1ices`},
	{`\b((?:tit)?m|l)(?:ice|ouse)$`, `$1ice`},
	{`(pe)(?:rson|ople)$`, `$1ople`},
	{`(child)(?:ren)?$`, `$1ren`},
	{`eaux$`, `$0`},
	{`m[ae]n$`, `men`},
	{`^thou$`, `you`},
	{`pok[eé]mon$`, `$0`},
	{`[^aeiou]ese$`, `$0`},
	{`deer$`, `$0`},
	{`fish$`, `$0`},
	{`measles$`, `$0`},
	{`o[iu]s$`, `$0`},
	{`pox$`, `$0`},
	{`sheep$`, `$0`},
}

var singularRules = []rule{
	{`s$`, ``},
	{`(ss)$`, `$1`},
	{`(wi|kni|(?:after|half|high|low|mid|non|night|[^\w]|^)li)ves$`, `$1fe`},
	{`(ar|(?:wo|[ae])l|[eo][ao])ves$`, `$1f`},
	{`ies$`, `y`},
	{`\b([pl]|zomb|(?:neck|cross)?t|coll|faer|food|gen|goon|group|lass|talk|goal|cut)ies$`, `$1ie`},
	{`\b(mon|smil)ies$`, `$1ey`},
	{`\b((?:tit)?m|l)ice$`, `$1ouse`},
	{`(seraph|cherub)im$`, `$1`},
	{`(x|ch|ss|sh|zz|tto|go|cho|alias|[^aou]us|t[lm]as|gas|(?:her|at|gr)o|[aeiou]ris)(?:es)?$`, `$1`},
	{`(analy|diagno|parenthe|progno|synop|the|empha|cri|ne)(?:sis|ses)$`, `$1sis`},
	{`(movie|twelve|abuse|e[mn]u)s$`, `$1`},
	{`(test)(?:is|es)$`, `$1is`},
	{`(alumn|syllab|vir|radi|nucle|fung|cact|stimul|termin|bacill|foc|uter|loc|strat)(?:us|i)$`, `$1us`},
	{`(agend|addend|millenni|dat|extrem|bacteri|desiderat|strat|candelabr|errat|ov|symposi|curricul|quor)a$`, `$1um`},
	{`(apheli|hyperbat|periheli|asyndet|noumen|phenomen|criteri|organ|prolegomen|hedr|automat)a$`, `$1on`},
	{`(alumn|alg|vertebr)ae$`, `$1a`},
	{`(cod|mur|sil|vert|ind)ices$`, `$1ex`},
	{`(matr|append)ices$`, `$1ix`},
	{`(pe)(rson|ople)$`, `$1rson`},
	{`(child)ren$`, `$1`},
	{`(eau)x?$`, `$1`},
	{`men$`, `man`},
	{`pok[eé]mon$`, `$0`},
	{`[^aeiou]ese$`, `$0`},
	{`deer$`, `$0`},
	{`fish$`, `$0`},
	{`measles$`, `$0`},
	{`o[iu]s$`, `$0`},
	{`pox$`, `$0`},
	{`sheep$`, `$0`},
}

var uncountable = strings.Fields(`
	adulthood advice agenda aid aircraft alcohol ammo analytics anime athletics audio bison
	blood bream buffalo butter carp cash chassis chess clothing cod commerce cooperation corps
	debris diabetes digestion elk energy equipment excretion expertise firmware flounder fun
	gallows garbage graffiti hardware headquarters health herpes highjinks homework housework
	information jeans justice kudos labour literature machinery mackerel mail media mews moose
	music mud manga news only personnel pike plankton pliers police pollution premises rain
	research rice salmon scissors series sewage shambles shrimp software species staff swine
	tennis traffic transportation trout tuna wealth welfare whiting wildebeest wildlife you
`)
