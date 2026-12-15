package main

import (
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
	want := map[string]map[string]string{
		"2": {"workspace_group": "仕事", "tree": "╭"},
		"4": {"tree": "\u200b  ╰", "group_end": "\u200b"},
		"3": {"workspace_group": "Personal", "tree": "─", "group_end": "\u200b"},
		"1": {"workspace_group": "未分類", "tree": "─"},
	}
	for _, input := range [][]workspace{workspaces, {workspaces[1], workspaces[3], workspaces[2], workspaces[0]}} {
		order, layout := groupLayout(input, rules)
		if !slices.Equal(order, []string{"2", "4", "3", "1"}) || !reflect.DeepEqual(layout, want) {
			t.Fatalf("order %v, layout %v", order, layout)
		}
	}
}

func TestWorktreeFamily(t *testing.T) {
	workspaces := []workspace{
		{ID: "child", Label: "fix", Worktree: &worktree{Key: "repo", Name: "my-repo", Linked: true}},
		{ID: "other", Label: "scratch"},
		{ID: "parent", Label: "main", Worktree: &worktree{Key: "repo", Name: "my-repo"}},
	}
	want := map[string]map[string]string{
		"parent": {"workspace_group": "Project", "tree": "─"},
		"child":  {"group_end": "\u200b"},
		"other":  {"workspace_group": "未分類", "tree": "─"},
	}
	for _, pattern := range []string{`labels = ["fix"]`, `repositories = ["my-*"]`} {
		rules := rulesFrom(t, "[[groups]]\nname = 'Project'\n"+pattern)
		order, layout := groupLayout(workspaces, rules)
		if !slices.Equal(order, []string{"parent", "child", "other"}) || !reflect.DeepEqual(layout, want) {
			t.Fatalf("%s: order %v, layout %v", pattern, order, layout)
		}
		_, standalone := groupLayout(workspaces[:1], rules)
		if standalone["child"]["tree"] != "─" {
			t.Fatalf("linked worktree without an open parent: %v", standalone)
		}
	}
	order, layout := groupLayout(workspaces, nil)
	if !slices.Equal(order, ids(workspaces)) || len(layout) != 0 {
		t.Fatalf("unconfigured: order %v, layout %v", order, layout)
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
	other := workspace{ID: "one", Label: "notes", Tokens: map[string]string{"workspace_group": "Old", "tree": "─", "group_end": spacer}}
	first := workspace{ID: "two", Label: "api-dev"}
	second := workspace{ID: "three", Label: "api-prod", Tokens: map[string]string{"workspace_group": "仕事"}}
	last := workspace{ID: "four", Label: "api-test"}

	changes := planChanges([]workspace{other, first, second, last}, rules)
	work, ungrouped := "仕事", "未分類"
	start, middle, end, gap := "╭", "\u200b  ├", "\u200b  ╰", "\u200b"
	want := workspaceChanges{
		moveOrder: []string{"two", "three", "four", "one"},
		metadata: []metadataChange{
			{"one", map[string]*string{"workspace_group": &ungrouped, "group_end": nil}},
			{"two", map[string]*string{"workspace_group": &work, "tree": &start}},
			{"three", map[string]*string{"workspace_group": nil, "tree": &middle}},
			{"four", map[string]*string{"tree": &end, "group_end": &gap}},
		},
	}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("unexpected changes: %+v", changes)
	}

	first.Tokens = map[string]string{"workspace_group": work, "tree": start}
	second.Tokens = map[string]string{"tree": middle}
	last.Tokens = map[string]string{"tree": end, "group_end": gap}
	other.Tokens = map[string]string{"workspace_group": ungrouped, "tree": "─"}
	changes = planChanges([]workspace{first, second, last, other}, rules)
	if len(changes.moveOrder) != 0 || len(changes.metadata) != 0 {
		t.Fatalf("reapplying a grouped layout produced changes: %+v", changes)
	}
}

func TestClearGroupTokens(t *testing.T) {
	ws := []workspace{
		{ID: "1", Label: "notes", Tokens: map[string]string{"workspace_group": "Old", "tree": "─", "group_end": spacer, "other": "keep"}},
		{ID: "2", Label: "demo", Tokens: map[string]string{"other": "keep"}},
	}
	want := workspaceChanges{metadata: []metadataChange{
		{"1", map[string]*string{"workspace_group": nil, "tree": nil, "group_end": nil}},
	}}
	unmatched := rulesFrom(t, "[[groups]]\nname = '仕事'\nlabels = ['api-*']")
	for _, rules := range [][]rule{nil, unmatched} {
		if changes := planChanges(ws, rules); !reflect.DeepEqual(changes, want) {
			t.Fatalf("clearing groups: %+v", changes)
		}
	}
}

func TestPreserveForeignLayoutValues(t *testing.T) {
	ws := []workspace{
		{ID: "1", Label: "api-dev", Tokens: map[string]string{"tree": "external", "group_end": "external"}},
		{ID: "2", Label: "notes"},
	}
	rules := rulesFrom(t, "[[groups]]\nname = '仕事'\nlabels = ['api-*']")
	work, other, single := "仕事", "未分類", "─"
	want := workspaceChanges{metadata: []metadataChange{
		{"1", map[string]*string{"workspace_group": &work}},
		{"2", map[string]*string{"workspace_group": &other, "tree": &single}},
	}}
	if changes := planChanges(ws, rules); !reflect.DeepEqual(changes, want) {
		t.Fatalf("applying groups with shared token names: %+v", changes)
	}
	if changes := planChanges(ws, nil); len(changes.metadata) != 0 {
		t.Fatalf("clearing groups touched unrelated values: %+v", changes)
	}
}

func TestGroupIcon(t *testing.T) {
	const icon = "👩🏽‍💻"
	const config = "[[groups]]\nname = '開発'\nlabels = ['api-*']\n"
	ws := []workspace{
		{ID: "first", Label: "api-main", Tokens: map[string]string{headingToken: "開発", treeToken: "╭"}},
		{ID: "second", Label: "api-next", Tokens: map[string]string{treeToken: indent + "╰"}},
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
		if len(changes.moveOrder) != 0 || len(changes.metadata) != 1 {
			t.Fatalf("%q: expected a single header update, got %+v", tc.setting, changes)
		}
		h := changes.metadata[0]
		if h.workspaceID != "first" || len(h.tokens) != 1 || h.tokens[headingToken] == nil || *h.tokens[headingToken] != tc.want {
			t.Fatalf("%q: expected %q on first workspace, got %+v", tc.setting, tc.want, h)
		}
		ws[0].Tokens[headingToken] = *h.tokens[headingToken]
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
