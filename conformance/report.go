package main

import (
	"fmt"
	"slices"
	"strings"
)

// results is the outcome of a run, each failure put under its reason.
type results struct {
	passed           int
	skipped, unknown []test
	groups           []group
}

type group struct {
	scope, why string
	tests      []test
}

func sortOut(tests []test, known []*reason) results {
	var r results
	for _, t := range tests {
		switch t.outcome {
		case passed:
			r.passed++
			continue
		case skipped, "xfailed":
			r.skipped = append(r.skipped, t)
			continue
		}
		i := slices.IndexFunc(known, func(k *reason) bool { return match(k.pattern, t.id) })
		if i < 0 {
			r.unknown = append(r.unknown, t)
			continue
		}
		k := known[i]
		k.used = true
		j := slices.IndexFunc(r.groups, func(g group) bool { return g.scope == k.scope && g.why == k.why })
		if j < 0 {
			j = len(r.groups)
			r.groups = append(r.groups, group{scope: k.scope, why: k.why})
		}
		r.groups[j].tests = append(r.groups[j].tests, t)
	}
	slices.SortStableFunc(r.groups, func(a, b group) int {
		if a.scope != b.scope {
			return strings.Compare(b.scope, a.scope) // 対象外 last
		}
		return len(b.tests) - len(a.tests)
	})
	return r
}

func (r results) count(scope string) int {
	n := 0
	for _, g := range r.groups {
		if g.scope == scope {
			n += len(g.tests)
		}
	}
	return n
}

func (r results) summary() string {
	return fmt.Sprintf("成功 %d、失敗 %d、対象外 %d、スキップ %d",
		r.passed, r.count("失敗")+len(r.unknown), r.count(outOfScope), len(r.skipped))
}

func (r results) markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, `# FastAPI公式テストの結果

`+"`go run ./conformance`"+` が書き出したものです。手順は[README](README.md)にあります。

| 結果 | 件数 |
|---|---:|
| 成功 | %d |
| 失敗 | %d |
| 対象外 | %d |
| スキップ(公式テスト自身の判断) | %d |

## 失敗と対象外の理由

| 区分 | 理由 | 件数 |
|---|---|---:|
`, r.passed, r.count("失敗")+len(r.unknown), r.count(outOfScope), len(r.skipped))
	groups := r.groups
	if len(r.unknown) > 0 {
		groups = append(slices.Clone(groups), group{"失敗", "未調査", r.unknown})
	}
	for _, g := range groups {
		fmt.Fprintf(&b, "| %s | %s | %d |\n", g.scope, g.why, len(g.tests))
	}
	b.WriteString("\n## 一覧\n\n`×` の後ろは、引数を変えて繰り返すテストの件数です。\n")
	for _, g := range groups {
		fmt.Fprintf(&b, "\n### %s: %s\n\n", g.scope, g.why)
		writeTests(&b, g.tests, false)
	}
	if len(r.skipped) > 0 {
		b.WriteString("\n### スキップ\n\n")
		writeTests(&b, r.skipped, true)
	}
	return b.String()
}

// writeTests lists the tests, the parameter sets of one function on one line.
func writeTests(b *strings.Builder, tests []test, why bool) {
	line := func(t test) string {
		name, _, _ := strings.Cut(t.id, "[")
		name = "- `" + name + "`"
		if why {
			first, _, _ := strings.Cut(strings.TrimPrefix(t.text, "Skipped: "), "\n")
			name += ": " + first
		}
		return name
	}
	for i := 0; i < len(tests); {
		n := 1
		for i+n < len(tests) && line(tests[i+n]) == line(tests[i]) {
			n++
		}
		b.WriteString(line(tests[i]))
		if n > 1 {
			fmt.Fprintf(b, " ×%d", n)
		}
		b.WriteString("\n")
		i += n
	}
}
