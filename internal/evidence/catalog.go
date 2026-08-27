package evidence

import "heritage-field-briefing/internal/briefing"

type SourceKind string

const (
	SourceNotebook SourceKind = "notebook"
	SourceImage    SourceKind = "image"
	SourceSurvey   SourceKind = "survey"
	SourceArchive  SourceKind = "archive"
)

type Catalog struct{ items map[SourceKind]string }

func NewCatalog() Catalog {
	return Catalog{items: map[SourceKind]string{
		SourceNotebook: "field notebook observation",
		SourceImage:    "site image annotation",
		SourceSurvey:   "structured field survey",
		SourceArchive:  "archival reference",
	}}
}

func (c Catalog) Label(kind SourceKind) string { return c.items[kind] }

func (c Catalog) Known(kind SourceKind) bool { _, ok := c.items[kind]; return ok }

func (c Catalog) Kinds() []SourceKind {
	return []SourceKind{SourceNotebook, SourceImage, SourceSurvey, SourceArchive}
}

func KindFor(item briefing.Evidence) SourceKind {
	switch item.Source {
	case "field notebook":
		return SourceNotebook
	case "site image":
		return SourceNotebook
	case "field survey":
		return SourceSurvey
	default:
		return SourceArchive
	}
}

func IsIndependent(left briefing.Evidence, right briefing.Evidence) bool {
	return KindFor(left) != KindFor(right) && left.Source != right.Source
}
