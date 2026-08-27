package field

import (
	"sort"

	"heritage-field-briefing/internal/briefing"
)

type Registry struct{ values map[string]briefing.Briefing }

func NewRegistry(items []briefing.Briefing) Registry {
	values := make(map[string]briefing.Briefing, len(items))
	for _, item := range items {
		values[item.ID] = item
	}
	return Registry{values: values}
}

func (r *Registry) Put(item briefing.Briefing) { r.values[item.ID] = item }

func (r Registry) Get(id string) (briefing.Briefing, bool) { item, ok := r.values[id]; return item, ok }

func (r Registry) IDs() []string {
	result := make([]string, 0, len(r.values))
	for id := range r.values {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}

func (r Registry) ByState(state briefing.State) []briefing.Briefing {
	result := make([]briefing.Briefing, 0)
	for _, item := range r.values {
		if item.State == state {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Site < result[j].Site })
	return result
}

func (r Registry) Count() int { return len(r.values) }
