package config

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// conventionalTypes are the types @commitlint/config-conventional accepts.
var conventionalTypes = []string{"build", "chore", "ci", "docs", "feat", "fix", "perf", "refactor", "revert", "style", "test"}

// conventionalRE is a Conventional Commits header: type, optional scope, optional "!", subject.
var conventionalRE = regexp.MustCompile(`^([A-Za-z]+)(?:\(([^()]*)\))?(!?): *(.*)$`)

// headerLimit is config-conventional's header-max-length.
const headerLimit = 100

// CommitSubject is the subject of a commit the harness makes on the item titled title: what,
// then suffix. With commit_style "conventional" it is a header @commitlint/config-conventional
// accepts: the type and scope that what, or else the title, starts with ("chore" when neither
// has one), then what without them, in lower case first, cut to fit 100 characters with suffix
// whole.
func (c *Config) CommitSubject(title, what, suffix string) string {
	if c.CommitStyle != "conventional" {
		return what + suffix
	}
	prefix, rest := "chore", what
	if p, r, ok := splitConventional(what); ok {
		prefix, rest = p, r
	} else if p, _, ok := splitConventional(title); ok {
		prefix = p
	}
	rest = strings.TrimRight(lowerFirst(strings.Join(strings.Fields(rest), " ")), ". ")
	if rest == "" {
		rest = "change"
	}
	head := prefix + ": "
	room := headerLimit - utf16Len(head) - utf16Len(suffix)
	if utf16Len(rest) > room {
		cut := []rune(rest)
		for len(cut) > 0 && utf16Len(string(cut))+3 > room {
			cut = cut[:len(cut)-1]
		}
		rest = strings.TrimRight(string(cut), " .,;:-") + "..."
	}
	return head + rest + suffix
}

// splitConventional splits a title that starts with a Conventional Commits type into its prefix,
// type and scope in lower case ("feat(ui)", "fix!"), and the rest of it.
func splitConventional(title string) (prefix, rest string, ok bool) {
	m := conventionalRE.FindStringSubmatch(strings.TrimSpace(title))
	if m == nil || !slices.Contains(conventionalTypes, strings.ToLower(m[1])) {
		return "", "", false
	}
	prefix = strings.ToLower(m[1])
	if scope := strings.ToLower(strings.TrimSpace(m[2])); scope != "" {
		prefix += "(" + scope + ")"
	}
	return prefix + m[3], m[4], true
}

// lowerFirst puts s's first word in lower case where commitlint's subject-case would refuse it:
// its first letter alone ("Add X" to "add X"), or all of it when it is all capitals ("API" to
// "api").
func lowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if !unicode.IsUpper(r) {
		return s
	}
	word, tail, spaced := strings.Cut(s, " ")
	if word == strings.ToUpper(word) {
		word = strings.ToLower(word)
	} else {
		word = string(unicode.ToLower(r)) + word[size:]
	}
	if !spaced {
		return word
	}
	return word + " " + tail
}

// utf16Len is a string's length as JavaScript, and so commitlint, counts it.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r > 0xFFFF {
			n++
		}
	}
	return n
}
