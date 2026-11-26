package inventory

import "sort"

type Change struct {
	ID     string `json:"id"`
	Before *Tool  `json:"before,omitempty"`
	After  *Tool  `json:"after,omitempty"`
}
type Comparison struct {
	SchemaVersion int      `json:"schema_version"`
	BeforeOS      string   `json:"before_os"`
	AfterOS       string   `json:"after_os"`
	BeforeArch    string   `json:"before_arch"`
	AfterArch     string   `json:"after_arch"`
	Changes       []Change `json:"changes"`
}

func Diff(a, b Snapshot) Comparison {
	result := Comparison{SchemaVersion: SchemaVersion, BeforeOS: a.OS, AfterOS: b.OS, BeforeArch: a.Arch, AfterArch: b.Arch, Changes: []Change{}}
	left, right := map[string]Tool{}, map[string]Tool{}
	keys := map[string]bool{}
	for _, t := range a.Tools {
		left[t.ID] = t
		keys[t.ID] = true
	}
	for _, t := range b.Tools {
		right[t.ID] = t
		keys[t.ID] = true
	}
	ids := make([]string, 0, len(keys))
	for id := range keys {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		x, xok := left[id]
		y, yok := right[id]
		if xok && yok && x == y {
			continue
		}
		c := Change{ID: id}
		if xok {
			v := x
			c.Before = &v
		}
		if yok {
			v := y
			c.After = &v
		}
		result.Changes = append(result.Changes, c)
	}
	return result
}
