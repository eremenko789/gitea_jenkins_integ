// Package conventional проверяет сообщения коммитов на соответствие
// формату Conventional Commits 1.0.0.
package conventional

import (
	"regexp"
	"strings"
)

// DefaultAllowedTypes — типы коммитов, разрешённые по умолчанию.
var DefaultAllowedTypes = []string{
	"feat", "fix", "docs", "style", "refactor",
	"perf", "test", "build", "ci", "chore", "revert",
}

var subjectLine = regexp.MustCompile(`^([a-zA-Z0-9]+)(\([^()\s]+\))?(!)?: (.+)$`)

// Result описывает результат проверки одной строки-заголовка коммита.
type Result struct {
	OK      bool
	Skipped bool
	Reason  string
}

// DefaultTypeSet возвращает множество типов коммитов, разрешённых по умолчанию.
func DefaultTypeSet() map[string]struct{} {
	return TypeSet(DefaultAllowedTypes)
}

// TypeSet строит множество типов коммитов из списка: значения обрезаются,
// приводятся к нижнему регистру и пустые элементы пропускаются.
func TypeSet(types []string) map[string]struct{} {
	set := make(map[string]struct{}, len(types))
	for _, typ := range types {
		typ = strings.ToLower(strings.TrimSpace(typ))
		if typ == "" {
			continue
		}
		set[typ] = struct{}{}
	}
	return set
}

// ValidateSubject проверяет заголовок коммита (первую строку сообщения)
// на соответствие Conventional Commits 1.0.0.
// allowedTypes maps lowercased type tokens to struct{}; skipMerge when true skips lines matching merge/revert heuristics.
func ValidateSubject(firstLine string, allowedTypes map[string]struct{}, skipMerge bool) Result {
	line := strings.TrimSpace(FirstLine(firstLine))
	if line == "" {
		return Result{OK: false, Reason: "empty subject"}
	}
	if skipMerge && isMergeOrRevertSubject(line) {
		return Result{OK: true, Skipped: true, Reason: "skipped merge/revert style"}
	}
	m := subjectLine.FindStringSubmatch(line)
	if m == nil {
		return Result{OK: false, Reason: "subject does not match <type>[scope][!]: <description>"}
	}
	typ := strings.ToLower(m[1])
	if _, ok := allowedTypes[typ]; !ok {
		return Result{OK: false, Reason: "type not allowed: " + typ}
	}
	return Result{OK: true}
}

// FirstLine возвращает первую строку сообщения коммита без завершающего \r.
func FirstLine(message string) string {
	if i := strings.IndexAny(message, "\r\n"); i >= 0 {
		return message[:i]
	}
	return message
}

func isMergeOrRevertSubject(line string) bool {
	if strings.HasPrefix(line, "Merge ") {
		return true
	}
	if strings.HasPrefix(line, "Revert ") {
		return true
	}
	return false
}
