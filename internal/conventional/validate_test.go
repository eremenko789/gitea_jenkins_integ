package conventional

import (
	"strings"
	"testing"
)

func defaultTypes() map[string]struct{} {
	return DefaultTypeSet()
}

func TestValidateSubject_Valid(t *testing.T) {
	allowed := defaultTypes()
	cases := []struct {
		name string
		msg  string
	}{
		{"feat", "feat: add thing"},
		{"fix", "fix: repair bug"},
		{"docs", "docs: update README"},
		{"style", "style: format code"},
		{"refactor", "refactor: extract helper"},
		{"perf", "perf: speed up lookup"},
		{"test", "test: cover parser"},
		{"build", "build: bump go version"},
		{"ci", "ci: run tests on pull request"},
		{"chore", "chore: tidy modules"},
		{"revert", "revert: undo broken change"},
		{"scope", "fix(auth): handle nil user"},
		{"scope with hyphen", "feat(api-v2): add endpoint"},
		{"scope with slash", "feat(ui/button): add variant"},
		{"scope with dot", "chore(deps.dev): update module"},
		{"scope with underscore", "fix(my_file): repair edge case"},
		{"scope unicode", "feat(авторизация): добавить проверку"},
		{"breaking without scope", "chore!: breaking cleanup"},
		{"breaking with scope", "feat(api)!: change endpoint"},
		{"mixed case type", "Feat: add thing"},
		{"upper case type", "FIX: repair bug"},
		{"unicode description", "feat: добавить проверку PR"},
		{"colon in description", "feat: add key: value support"},
		{"double space before description", "feat:  add thing"},
		{"leading/trailing spaces", "  feat: add thing  "},
		{"crlf subject", "feat: add thing\r\n\r\nBody text"},
		{"cr only subject", "feat: add thing\rBody text"},
		{"multiline body ignored", "feat: add thing\n\nBody line\nnot a conventional line"},
		{"tab in description", "feat: add\tthing"},
		{"digits in scope", "feat(v2): add thing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := ValidateSubject(tc.msg, allowed, false)
			if !r.OK {
				t.Fatalf("ValidateSubject(%q) = %+v, want OK", tc.msg, r)
			}
			if r.Skipped {
				t.Fatalf("ValidateSubject(%q) unexpectedly skipped", tc.msg)
			}
		})
	}
}

func TestValidateSubject_Invalid(t *testing.T) {
	allowed := defaultTypes()
	cases := []struct {
		name       string
		msg        string
		wantReason string
	}{
		{"empty", "", "empty subject"},
		{"spaces only", "   \t  ", "empty subject"},
		{"newline only", "\n\n", "empty subject"},
		{"leading blank line", "\nfeat: add thing", "empty subject"},
		{"plain text", "not a conventional commit", "subject does not match"},
		{"missing colon", "feat add thing", "subject does not match"},
		{"missing space after colon", "feat:add thing", "subject does not match"},
		{"missing description", "feat:", "subject does not match"},
		{"missing description with spaces", "feat:    ", "subject does not match"},
		{"missing description already second line", "feat:\nadd thing", "subject does not match"},
		{"missing type", ": add thing", "subject does not match"},
		{"space before colon", "feat : add thing", "subject does not match"},
		{"tab after colon", "feat:\tadd thing", "subject does not match"},
		{"space before scope", "feat (api): add thing", "subject does not match"},
		{"space before colon with scope", "feat(api) : add thing", "subject does not match"},
		{"missing space after breaking", "feat(api)!:add thing", "subject does not match"},
		{"only spaces after breaking", "feat(api)!:    ", "subject does not match"},
		{"empty scope", "feat(): add thing", "subject does not match"},
		{"whitespace scope", "feat( ): add thing", "subject does not match"},
		{"space in scope", "feat(api v2): add thing", "subject does not match"},
		{"nested scope", "feat(api(v2)): add thing", "subject does not match"},
		{"unclosed scope", "feat(api: add thing", "subject does not match"},
		{"double scope", "feat(api)(web): add thing", "subject does not match"},
		{"double breaking", "feat(api)!!: add thing", "subject does not match"},
		{"breaking before scope", "feat!(api): add thing", "subject does not match"},
		{"parentheses before type", "(api): add thing", "subject does not match"},
		{"non-ai type", "feat-привет world", "subject does not match"},
		{"unknown type", "unknown: hello world", "type not allowed: unknown"},
		{"capitalized unknown", "Feature: hello world", "type not allowed: feature"},
		{"unknown dotted type", "docs2: update", "type not allowed: docs2"},
		{"only exclamation", "!: add thing", "subject does not match"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := ValidateSubject(tc.msg, allowed, false)
			if r.OK {
				t.Fatalf("ValidateSubject(%q) = %+v, want failure", tc.msg, r)
			}
			if r.Skipped {
				t.Fatalf("ValidateSubject(%q) unexpectedly skipped", tc.msg)
			}
			if !strings.Contains(r.Reason, tc.wantReason) {
				t.Fatalf("ValidateSubject(%q) reason = %q, want containing %q", tc.msg, r.Reason, tc.wantReason)
			}
		})
	}
}

func TestValidateSubject_CustomAllowedTypes(t *testing.T) {
	allowed := TypeSet([]string{" Feature ", "DEPS", "", "feature"})
	r := ValidateSubject("feature: add thing", allowed, false)
	if !r.OK {
		t.Fatalf("expected custom type to be allowed: %+v", r)
	}
	r = ValidateSubject("FEATURE: add thing", allowed, false)
	if !r.OK {
		t.Fatalf("custom type should be case-insensitive: %+v", r)
	}
	r = ValidateSubject("deps: bump dependency", allowed, false)
	if !r.OK {
		t.Fatalf("expected deps: %+v", r)
	}
	r = ValidateSubject("feat: feature is not in custom list", allowed, false)
	if r.OK || !strings.Contains(r.Reason, "type not allowed: feat") {
		t.Fatalf("expected feat rejected, got %+v", r)
	}
	r = ValidateSubject("feature2: digits are allowed in type", allowed, false)
	if r.OK {
		t.Fatalf("unknown type with digits should be rejected: %+v", r)
	}
	r = ValidateSubject("feature2: digits are allowed in type", TypeSet([]string{"feature2"}), false)
	if !r.OK {
		t.Fatalf("digits in custom type should be allowed: %+v", r)
	}
}

func TestValidateSubject_EmptyAllowedTypesRejectsEverything(t *testing.T) {
	for _, allowed := range []map[string]struct{}{nil, {}} {
		r := ValidateSubject("feat: add thing", allowed, false)
		if r.OK || !strings.Contains(r.Reason, "type not allowed: feat") {
			t.Fatalf("expected rejection for allowed=%v, got %+v", allowed, r)
		}
	}
}

func TestValidateSubject_SkipMergeAndRevert(t *testing.T) {
	allowed := defaultTypes()
	skipped := []string{
		"Merge branch 'feature' into main",
		"Merge pull request #12 from org/feature",
		"Merge tag 'v1.0.0' into main",
		"Revert \"feat: add thing\"",
		"Revert \"Merge branch 'x'\"",
		"  Merge branch 'x'",
	}
	for _, msg := range skipped {
		r := ValidateSubject(msg, allowed, true)
		if !r.OK || !r.Skipped {
			t.Fatalf("ValidateSubject(%q, skip=true) = %+v, want skipped OK", msg, r)
		}
		if r.Reason != "skipped merge/revert style" {
			t.Fatalf("reason = %q", r.Reason)
		}
		r = ValidateSubject(msg, allowed, false)
		if r.OK || r.Skipped {
			t.Fatalf("ValidateSubject(%q, skip=false) = %+v, want failure", msg, r)
		}
	}
}

func TestValidateSubject_MergeAndRevertNotSkippedWhenNotGitPrefix(t *testing.T) {
	allowed := TypeSet([]string{"merge", "revert"})
	r := ValidateSubject("Merge: combine branches", allowed, true)
	if !r.OK || r.Skipped {
		t.Fatalf("Merge: with colon must be validated as regular type, got %+v", r)
	}
	r = ValidateSubject("Revert: undo change", allowed, true)
	if !r.OK || r.Skipped {
		t.Fatalf("Revert: with colon must be validated as regular type, got %+v", r)
	}
	r = ValidateSubject("Merge", allowed, true)
	if r.OK || r.Skipped {
		t.Fatalf("bare Merge must fail validation, got %+v", r)
	}
	r = ValidateSubject("merge branch 'x'", allowed, true)
	if r.OK || r.Skipped {
		t.Fatalf("lowercase merge must fail validation, got %+v", r)
	}
}

func TestValidateSubject_DefaultRevertType(t *testing.T) {
	r := ValidateSubject("Revert: undo change", defaultTypes(), true)
	if !r.OK || r.Skipped {
		t.Fatalf("Revert: must pass as conventional revert type, got %+v", r)
	}
}

func TestDefaultAllowedTypes(t *testing.T) {
	want := []string{"feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore", "revert"}
	if len(DefaultAllowedTypes) != len(want) {
		t.Fatalf("len = %d, want %d", len(DefaultAllowedTypes), len(want))
	}
	set := DefaultTypeSet()
	for i, typ := range want {
		if DefaultAllowedTypes[i] != typ {
			t.Fatalf("DefaultAllowedTypes[%d] = %q, want %q", i, DefaultAllowedTypes[i], typ)
		}
		if _, ok := set[typ]; !ok {
			t.Fatalf("default set missing %q", typ)
		}
	}
	if len(set) != len(want) {
		t.Fatalf("default set len = %d", len(set))
	}
}

func TestTypeSet_Normalizes(t *testing.T) {
	set := TypeSet([]string{" Feat", "fix ", "", "  ", "FEAT", "docs"})
	if len(set) != 3 {
		t.Fatalf("set = %v", set)
	}
	for _, typ := range []string{"feat", "fix", "docs"} {
		if _, ok := set[typ]; !ok {
			t.Fatalf("set missing %q: %v", typ, set)
		}
	}
	if len(TypeSet(nil)) != 0 {
		t.Fatal("nil input must produce empty set")
	}
}

func TestFirstLine(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"single line", "single line"},
		{"first\nsecond", "first"},
		{"first\r\nsecond", "first"},
		{"first\rsecond", "first"},
		{"\nsecond", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := FirstLine(tt.in); got != tt.want {
			t.Errorf("FirstLine(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestValidateSubject_MultipleInvalid(t *testing.T) {
	allowed := defaultTypes()
	msgs := []string{
		"bad one",
		"feat: good",
		"another bad",
	}
	var bad []string
	for _, m := range msgs {
		if !ValidateSubject(m, allowed, false).OK {
			bad = append(bad, m)
		}
	}
	if len(bad) != 2 {
		t.Fatalf("bad count: %v", bad)
	}
}
