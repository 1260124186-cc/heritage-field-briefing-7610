package briefing

import (
	"sort"
	"sync"
)

type Store struct {
	mu        sync.RWMutex
	briefings map[string]Briefing
	evidence  map[string][]Evidence
	bulletins map[string][]Bulletin
	sequence  int64
}

func NewStore() *Store {
	return &Store{
		briefings: make(map[string]Briefing),
		evidence:  make(map[string][]Evidence),
		bulletins: make(map[string][]Bulletin),
	}
}

func (s *Store) NextID(prefix string) string {
	done := s.beginWrite()
	defer done()
	s.sequence++
	return prefix + "-" + formatSequence(s.sequence)
}

func (s *Store) PutBriefing(item Briefing) {
	done := s.beginWrite()
	defer done()
	s.briefings[item.ID] = item
}

// CreateBriefing atomically allocates a unique ID and stores the briefing
// under a single write lock, so concurrent create requests can never collide
// on the same sequence number or lose an entry due to interleaved map writes.
func (s *Store) CreateBriefing(prefix string, item Briefing) Briefing {
	done := s.beginWrite()
	defer done()
	s.sequence++
	item.ID = prefix + "-" + formatSequence(s.sequence)
	s.briefings[item.ID] = item
	return item
}

func (s *Store) GetBriefing(id string) (Briefing, bool) {
	done := s.beginRead()
	defer done()
	item, ok := s.briefings[id]
	return item, ok
}

func (s *Store) ListBriefings() []Briefing {
	done := s.beginRead()
	defer done()
	items := make([]Briefing, 0, len(s.briefings))
	for _, item := range s.briefings {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items
}

func (s *Store) AddEvidence(item Evidence) {
	done := s.beginWrite()
	defer done()
	s.evidence[item.BriefingID] = append(s.evidence[item.BriefingID], item)
}

func (s *Store) EvidenceFor(id string) []Evidence {
	done := s.beginRead()
	defer done()
	items := append([]Evidence(nil), s.evidence[id]...)
	sort.Slice(items, func(i, j int) bool { return items[i].ObservedAt.Before(items[j].ObservedAt) })
	return items
}

func (s *Store) AddBulletin(item Bulletin) {
	done := s.beginWrite()
	defer done()
	s.bulletins[item.BriefingID] = append(s.bulletins[item.BriefingID], item)
}

func (s *Store) BulletinsFor(id string) []Bulletin {
	done := s.beginRead()
	defer done()
	items := append([]Bulletin(nil), s.bulletins[id]...)
	sort.Slice(items, func(i, j int) bool { return items[i].Published.Before(items[j].Published) })
	return items
}

func formatSequence(value int64) string {
	const alphabet = "0123456789"
	if value == 0 {
		return "0"
	}
	buffer := make([]byte, 0, 12)
	for value > 0 {
		buffer = append(buffer, alphabet[value%10])
		value /= 10
	}
	for left, right := 0, len(buffer)-1; left < right; left, right = left+1, right-1 {
		buffer[left], buffer[right] = buffer[right], buffer[left]
	}
	return string(buffer)
}

func (s *Store) beginWrite() func() {
	s.mu.Lock()
	return s.mu.Unlock
}

func (s *Store) beginRead() func() {
	s.mu.RLock()
	return s.mu.RUnlock
}
