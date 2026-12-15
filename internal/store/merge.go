package store

import (
	"slices"
	"strconv"

	"go.yaml.in/yaml/v3"
)

func keyIndex(m *yaml.Node, key string) int {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return i
		}
	}
	return -1
}

func child(m *yaml.Node, key string) *yaml.Node {
	if i := keyIndex(m, key); i >= 0 {
		return m.Content[i+1]
	}
	return nil
}

// setVersion writes the version, in a file without one at its top.
func setVersion(root *yaml.Node, version int) {
	value := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(version)}
	if i := keyIndex(root, "version"); i >= 0 {
		root.Content[i+1].Value = value.Value
		return
	}
	root.Content = slices.Insert(root.Content, 0, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "version"}, value)
}

// equal compares values and ignores comments and style.
func equal(a, b *yaml.Node) bool {
	return a.Kind == b.Kind && a.Tag == b.Tag && a.Value == b.Value && slices.EqualFunc(a.Content, b.Content, equal)
}

// merge brings the difference between before and after into dst and leaves the rest of dst alone.
func merge(dst, before, after *yaml.Node, identity []string) {
	switch {
	case equal(before, after):
	case dst.Kind == yaml.MappingNode && after.Kind == yaml.MappingNode && before.Kind == yaml.MappingNode:
		mergeMap(dst, before, after, identity)
	case dst.Kind == yaml.SequenceNode && after.Kind == yaml.SequenceNode && before.Kind == yaml.SequenceNode:
		mergeList(dst, before, after, identity)
	default:
		head, line, foot := dst.HeadComment, dst.LineComment, dst.FootComment
		*dst = *after
		dst.HeadComment, dst.LineComment, dst.FootComment = head, line, foot
	}
}

func mergeMap(dst, before, after *yaml.Node, identity []string) {
	for i := 0; i+1 < len(after.Content); i += 2 {
		key, value := after.Content[i].Value, after.Content[i+1]
		old, mine := child(before, key), child(dst, key)
		switch {
		case old != nil && equal(old, value):
		case mine == nil:
			dst.Content = append(dst.Content, after.Content[i], value)
		case old == nil:
			merge(mine, &yaml.Node{}, value, identity)
		default:
			merge(mine, old, value, identity)
		}
	}
	for i := 0; i+1 < len(before.Content); i += 2 {
		key := before.Content[i].Value
		if j := keyIndex(dst, key); j >= 0 && keyIndex(after, key) < 0 {
			dst.Content = slices.Delete(dst.Content, j, j+2)
		}
	}
}

// mergeList takes the order of after. Before names the entries of dst one by one, since it was read from it.
func mergeList(dst, before, after *yaml.Node, identity []string) {
	used := make([]bool, len(before.Content))
	out := make([]*yaml.Node, len(after.Content))
	for i, value := range after.Content {
		out[i] = value
		for j, old := range before.Content {
			if !used[j] && j < len(dst.Content) && sameEntry(old, value, identity) {
				used[j], out[i] = true, dst.Content[j]
				merge(out[i], old, value, identity)
				break
			}
		}
	}
	dst.Content = out
	// An empty list is written as [], which cannot hold entries on lines of their own.
	dst.Style = 0
}

func sameEntry(a, b *yaml.Node, identity []string) bool {
	if a.Kind != yaml.MappingNode || b.Kind != yaml.MappingNode {
		return equal(a, b)
	}
	for _, key := range identity {
		x, y := child(a, key), child(b, key)
		if (x == nil) != (y == nil) || x != nil && !equal(x, y) {
			return false
		}
	}
	return true
}
