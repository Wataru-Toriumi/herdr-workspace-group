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

func groupLayout(workspaces []workspace, rules []rule) ([]string, map[string]string) {
	buckets := make([][]string, len(rules)+1)
	for _, unit := range workspaceUnits(workspaces) {
		i := groupIndex(unit, rules)
		buckets[i] = append(buckets[i], ids(unit)...)
	}

	headers := make(map[string]string)
	var order []string
	for i, r := range rules {
		if bucket := buckets[i]; len(bucket) > 0 {
			headers[bucket[0]] = r.heading
			order = append(order, bucket...)
		}
	}
	if len(order) == 0 {
		return ids(workspaces), headers
	}
	if rest := buckets[len(rules)]; len(rest) > 0 {
		headers[rest[0]] = "未分類"
		order = append(order, rest...)
	}
	return order, headers
}

type headerChange struct {
	workspaceID string
	label       *string // nil clears the current heading.
}

type workspaceChanges struct {
	moveOrder []string
	headers   []headerChange
}

func planChanges(workspaces []workspace, rules []rule) workspaceChanges {
	order, headers := groupLayout(workspaces, rules)
	var changes workspaceChanges
	if !slices.Equal(order, ids(workspaces)) {
		changes.moveOrder = order
	}

	for _, w := range workspaces {
		label, want := headers[w.ID]
		current, has := w.Tokens[token]
		if want == has && current == label {
			continue
		}
		change := headerChange{workspaceID: w.ID}
		if want {
			change.label = &label
		}
		changes.headers = append(changes.headers, change)
	}
	return changes
}
