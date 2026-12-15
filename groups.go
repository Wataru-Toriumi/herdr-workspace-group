package main

import (
	"regexp"
	"slices"
)

type workspace struct {
	ID       string            `json:"workspace_id"`
	Label    string            `json:"label"`
	Tokens   map[string]string `json:"tokens"`
	Worktree *worktree         `json:"worktree"`
}

type worktree struct {
	Key    string `json:"repo_key"`
	Name   string `json:"repo_name"`
	Linked bool   `json:"is_linked_worktree"`
}

// The sidebar nests linked checkouts only while a main checkout is also open.
func workspaceUnits(workspaces []workspace) [][]workspace {
	var parents = make(map[string][]workspace)
	var children = make(map[string][]workspace)
	for _, w := range workspaces {
		if tree := w.Worktree; tree != nil {
			if tree.Linked {
				children[tree.Key] = append(children[tree.Key], w)
			} else {
				parents[tree.Key] = append(parents[tree.Key], w)
			}
		}
	}
	var units [][]workspace
	emitted := make(map[string]bool)
	for _, w := range workspaces {
		tree := w.Worktree
		if tree == nil || len(parents[tree.Key]) == 0 || len(children[tree.Key]) == 0 {
			units = append(units, []workspace{w})
		} else if !emitted[tree.Key] {
			units = append(units, append(parents[tree.Key], children[tree.Key]...))
			emitted[tree.Key] = true
		}
	}
	return units
}

func matches(patterns []*regexp.Regexp, text string) bool {
	return slices.ContainsFunc(patterns, func(re *regexp.Regexp) bool { return re.MatchString(text) })
}

func groupIndex(unit []workspace, rules []rule) int {
	for i, r := range rules {
		for _, w := range unit {
			if matches(r.labels, w.Label) || (w.Worktree != nil && matches(r.repositories, w.Worktree.Name)) {
				return i
			}
		}
	}
	return len(rules)
}

func ids(workspaces []workspace) []string {
	result := make([]string, len(workspaces))
	for i, w := range workspaces {
		result[i] = w.ID
	}
	return result
}

const (
	headingToken = "workspace_group"
	treeToken    = "tree"
	endToken     = "group_end"

	// Herdr trims whitespace and skips empty rows. A zero-width space keeps
	// the two-column indent on rows without a heading and the inter-group gap.
	spacer = "\u200b"
	indent = spacer + "  "

	singleTree = "─"
	firstTree  = "╭"
	middleTree = indent + "├"
	lastTree   = indent + "╰"
)

func treeGlyph(index, count int) string {
	switch {
	case count == 1:
		return singleTree
	case index == 0:
		return firstTree
	case index == count-1:
		return lastTree
	default:
		return middleTree
	}
}

// Herdr shares token names across sources and workspace.list omits their
// owners. Leave existing tree and gap values we never emit untouched.
func foreignLayoutValue(key, value string) bool {
	switch key {
	case treeToken:
		return value != singleTree && value != firstTree && value != middleTree && value != lastTree
	case endToken:
		return value != spacer
	default:
		return false
	}
}

func groupLayout(workspaces []workspace, rules []rule) (order []string, layout map[string]map[string]string) {
	type bucket struct {
		all, topLevel []string
	}
	buckets := make([]bucket, len(rules)+1)
	for _, unit := range workspaceUnits(workspaces) {
		b := &buckets[groupIndex(unit, rules)]
		for _, w := range unit {
			b.all = append(b.all, w.ID)
			// Herdr already draws the tree for nested worktrees.
			if len(unit) == 1 || !w.Worktree.Linked {
				b.topLevel = append(b.topLevel, w.ID)
			}
		}
	}
	if len(buckets[len(rules)].all) == len(workspaces) {
		return ids(workspaces), nil
	}

	layout = make(map[string]map[string]string)
	for i, b := range buckets {
		if len(b.all) == 0 {
			continue
		}
		order = append(order, b.all...)
		heading := "未分類"
		if i < len(rules) {
			heading = rules[i].heading
		}
		for j, id := range b.topLevel {
			layout[id] = map[string]string{treeToken: treeGlyph(j, len(b.topLevel))}
		}
		layout[b.all[0]][headingToken] = heading
		if len(order) < len(workspaces) {
			// Place the gap after the entire family, including linked worktrees.
			last := b.all[len(b.all)-1]
			if layout[last] == nil {
				layout[last] = make(map[string]string)
			}
			layout[last][endToken] = spacer
		}
	}
	return order, layout
}

type metadataChange struct {
	workspaceID string
	tokens      map[string]*string // A JSON null clears a stale token.
}

type workspaceChanges struct {
	moveOrder []string
	metadata  []metadataChange
}

func planChanges(workspaces []workspace, rules []rule) workspaceChanges {
	order, layout := groupLayout(workspaces, rules)
	var changes workspaceChanges
	if !slices.Equal(order, ids(workspaces)) {
		changes.moveOrder = order
	}

	for _, w := range workspaces {
		updates := make(map[string]*string)
		for _, key := range []string{headingToken, treeToken, endToken} {
			value, want := layout[w.ID][key]
			current, has := w.Tokens[key]
			if has && foreignLayoutValue(key, current) {
				continue
			}
			if want == has && current == value {
				continue
			}
			if want {
				updates[key] = &value
			} else {
				updates[key] = nil
			}
		}
		if len(updates) > 0 {
			changes.metadata = append(changes.metadata, metadataChange{w.ID, updates})
		}
	}
	return changes
}
