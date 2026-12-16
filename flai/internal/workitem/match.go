package workitem

import "strings"

// MatchIDs is the IDs, in the items' order, of the items that match a typed
// search (S-0971): each word of query, split on white space, is somewhere in
// the item's markdown file, its front matter included, or in the ID or title
// of an item linked to it, a story's tasks, an epic's stories, or a task's
// story, ignoring case. A query of no words matches no item.
func MatchIDs(items []*Item, query string) []string {
	ids := []string{}
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return ids
	}
	byID := make(map[string]*Item, len(items))
	children := map[string][]*Item{}
	for _, it := range items {
		byID[it.ID] = it
		if it.Parent != "" {
			children[it.Parent] = append(children[it.Parent], it)
		}
	}
	for _, it := range items {
		var linked strings.Builder
		name := func(o *Item) { linked.WriteString(o.ID + " " + o.Title + "\n") }
		// its own title again, which the front matter may hold escaped
		name(it)
		for _, c := range children[it.ID] {
			name(c)
		}
		if story := byID[it.Parent]; it.Type == Task && story != nil {
			name(story)
		}
		if holdsWords(words, strings.ToLower(it.document()), strings.ToLower(linked.String())) {
			ids = append(ids, it.ID)
		}
	}
	return ids
}

// document is the item's markdown as its file holds it: as it was read, or
// as it would be written when it was made in memory.
func (it *Item) document() string {
	if it.readAs != "" {
		return it.readAs
	}
	return it.Marshal()
}

// holdsWords says whether each word is in one of the texts.
func holdsWords(words []string, texts ...string) bool {
	for _, w := range words {
		found := false
		for _, t := range texts {
			if strings.Contains(t, w) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
