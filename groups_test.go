package main

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func rulesFrom(t *testing.T, text string) []rule {
	t.Helper()
	path := filepath.Join(t.TempDir(), "groups.toml")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	rules, err := readRules(path)
	if err != nil {
		t.Fatal(err)
	}
	return rules
}

func TestOrderedGroups(t *testing.T) {
	rules := rulesFrom(t, `[[groups]]
name = "仕事"
labels = ["api-*"]
[[groups]]
name = "Personal"
labels = ["notes", "api-dev"]
[[groups]]
name = "Empty"
labels = ["unopened"]`)
	workspaces := []workspace{{ID: "1", Label: "scratch"}, {ID: "2", Label: "api-prod"}, {ID: "3", Label: "notes"}, {ID: "4", Label: "api-dev"}}
	for _, input := range [][]workspace{workspaces, {workspaces[1], workspaces[3], workspaces[2], workspaces[0]}} {
		order, headers := groupLayout(input, rules)
		if !slices.Equal(order, []string{"2", "4", "3", "1"}) ||
			!maps.Equal(headers, map[string]string{"2": "仕事", "3": "Personal", "1": "未分類"}) {
			t.Fatalf("order %v, headers %v", order, headers)
		}
	}
}

func TestWorktreeFamily(t *testing.T) {
	workspaces := []workspace{
		{ID: "child", Label: "fix", Worktree: &worktree{Key: "repo", Name: "my-repo", Linked: true}},
		{ID: "other", Label: "scratch"},
		{ID: "parent", Label: "main", Worktree: &worktree{Key: "repo", Name: "my-repo"}},
	}
	for _, pattern := range []string{`labels = ["fix"]`, `repositories = ["my-*"]`} {
		rules := rulesFrom(t, "[[groups]]\nname = 'Project'\n"+pattern)
		order, headers := groupLayout(workspaces, rules)
		if !slices.Equal(order, []string{"parent", "child", "other"}) ||
			!maps.Equal(headers, map[string]string{"parent": "Project", "other": "未分類"}) {
			t.Fatalf("%s: order %v, headers %v", pattern, order, headers)
		}
	}
	order, headers := groupLayout(workspaces, nil)
	if !slices.Equal(order, ids(workspaces)) || len(headers) != 0 {
		t.Fatalf("unconfigured: order %v, headers %v", order, headers)
	}
}

func TestReadRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "groups.toml")
	if rules, err := readRules(path); err != nil || len(rules) != 0 {
		t.Fatalf("missing config: %v, %v", rules, err)
	}
	for _, entry := range []string{`labels = "api-*"`, `lables = ["*"]`, `repositories = []`, `labels = [""]`, `labels = [1]`} {
		if err := os.WriteFile(path, []byte("[[groups]]\nname = 'Work'\n"+entry), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readRules(path); err == nil {
			t.Errorf("accepted invalid entry %s", entry)
		}
	}
}

func TestLabelPatterns(t *testing.T) {
	for _, tc := range []struct {
		pattern, label string
		want           bool
	}{
		{"*", "feat/sidebar", true}, {"?", "界", true}, {"api-*", "API-one", false},
		{"[!a-c]", "d", true}, {"[a-c]", "é", false}, {"[[]demo[]]", "[demo]", true},
		{`a\b`, `a\b`, true}, {"a[", "a[", true}, {"[z-a]", "z", false},
	} {
		p, err := compilePatterns([]string{tc.pattern})
		if err != nil || matches(p, tc.label) != tc.want {
			t.Errorf("pattern %q on %q: expected %t, err %v", tc.pattern, tc.label, tc.want, err)
		}
	}
}

func TestPlanChanges(t *testing.T) {
	rules := rulesFrom(t, "[[groups]]\nname = '仕事'\nlabels = ['api-*']")
	other := workspace{ID: "one", Label: "notes", Tokens: map[string]string{token: "Old"}}
	first := workspace{ID: "two", Label: "api-dev"}
	second := workspace{ID: "three", Label: "api-prod", Tokens: map[string]string{token: "仕事"}}

	changes := planChanges([]workspace{other, first, second}, rules)
	work, ungrouped := "仕事", "未分類"
	want := workspaceChanges{
		moveOrder: []string{"two", "three", "one"},
		headers: []headerChange{
			{workspaceID: "one", label: &ungrouped},
			{workspaceID: "two", label: &work},
			{workspaceID: "three", label: nil},
		},
	}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("unexpected changes: %+v", changes)
	}

	first.Tokens = map[string]string{token: work}
	second.Tokens = nil
	other.Tokens[token] = ungrouped
	changes = planChanges([]workspace{first, second, other}, rules)
	if len(changes.moveOrder) != 0 || len(changes.headers) != 0 {
		t.Fatalf("reapplying a grouped layout produced changes: %+v", changes)
	}
}

func TestGroupIcon(t *testing.T) {
	const icon = "👩🏽‍💻"
	const config = "[[groups]]\nname = '開発'\nlabels = ['api-*']\n"
	ws := []workspace{
		{ID: "first", Label: "api-main", Tokens: map[string]string{token: "開発"}},
		{ID: "second", Label: "api-next"},
	}
	for _, tc := range []struct{ setting, want string }{
		{"icon = '" + icon + "'", icon + " 開発"},
		{"icon = '★'", "★ 開発"},
		{"icon = ''", "開発"},
		{"icon = '◆'", "◆ 開発"},
		{"", "開発"},
	} {
		rules := rulesFrom(t, config+tc.setting)
		changes := planChanges(ws, rules)
		if len(changes.moveOrder) != 0 || len(changes.headers) != 1 {
			t.Fatalf("%q: expected a single header update, got %+v", tc.setting, changes)
		}
		h := changes.headers[0]
		if h.workspaceID != "first" || h.label == nil || *h.label != tc.want {
			t.Fatalf("%q: expected %q on first workspace, got %+v", tc.setting, tc.want, h)
		}
		ws[0].Tokens[token] = *h.label
	}
}

func TestIconValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "groups.toml")
	for _, tc := range []struct {
		value string // TOML value
		valid bool
	}{
		{"'" + strings.Repeat("★", 78) + "'", true}, // Space and name occupy two more characters.
		{"'" + strings.Repeat("★", 79) + "'", false},
		{`"a\nb"`, false}, {`"a\u001Bb"`, false}, {`"a\u2028b"`, false}, {`"★ "`, false},
	} {
		text := "[[groups]]\nname = 'A'\nlabels = ['*']\nicon = " + tc.value
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := readRules(path)
		if (err == nil) != tc.valid {
			t.Errorf("icon %s: valid=%t, err=%v", tc.value, tc.valid, err)
		}
	}
}
