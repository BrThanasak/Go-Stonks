// Package lang translates Go Stonks's source message keys for display.
package lang

import (
	"fmt"
	"strings"
	"sync/atomic"
)

type Locale uint32

const (
	source Locale = iota // Untranslated source keys for development and tests.
	EnglishLocale
	ThaiLocale
)

var current atomic.Uint32

func Current() Locale  { return Locale(current.Load()) }
func English() bool    { return Current() == EnglishLocale }
func Thai() bool       { return Current() == ThaiLocale }
func Translated() bool { return Current() != source }

func Set(tag string) {
	base, _, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(tag, "_", "-")), "-")
	l := EnglishLocale
	switch base {
	case "", "zh":
		l = source
	case "th":
		l = ThaiLocale
	}
	current.Store(uint32(l))
}

// T keeps instrument names intact and hides the context suffix on source keys.
func T(s string) string {
	l := Current()
	if l == ThaiLocale {
		if t, ok := th[s]; ok {
			return t
		}
	}
	if l != source {
		if e, ok := en[s]; ok {
			return e
		}
	}
	if i := strings.IndexByte(s, '|'); i >= 0 {
		return s[:i]
	}
	return s
}

func F(format string, args ...any) string { return fmt.Sprintf(T(format), args...) }
