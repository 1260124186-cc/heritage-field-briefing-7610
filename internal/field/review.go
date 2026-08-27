package field

import (
	"sort"
	"strings"
	"time"

	"heritage-field-briefing/internal/briefing"
	"heritage-field-briefing/internal/evidence"
)

type Reviewer struct {
	Name  string   `json:"name"`
	Role  string   `json:"role"`
	Areas []string `json:"areas"`
}

type Vote struct {
	Reviewer string    `json:"reviewer"`
	Approved bool      `json:"approved"`
	Note     string    `json:"note"`
	At       time.Time `json:"at"`
}

type ReviewBoard struct {
	BriefingID string     `json:"briefing_id"`
	Members    []Reviewer `json:"members"`
	Votes      []Vote     `json:"votes"`
	CreatedAt  time.Time  `json:"created_at"`
}

func NewReviewBoard(item briefing.Briefing, members []Reviewer, at time.Time) ReviewBoard {
	return ReviewBoard{BriefingID: item.ID, Members: append([]Reviewer(nil), members...), Votes: make([]Vote, 0), CreatedAt: at.UTC()}
}

func (b ReviewBoard) AddVote(value Vote) ReviewBoard {
	next := b
	next.Votes = append(append([]Vote(nil), b.Votes...), value)
	return next
}

func (b ReviewBoard) HasMember(name string) bool {
	for _, member := range b.Members {
		if member.Name == name {
			return true
		}
	}
	return false
}

func (b ReviewBoard) ApprovedCount() int {
	total := 0
	for _, vote := range b.Votes {
		if vote.Approved {
			total++
		}
	}
	return total
}

func (b ReviewBoard) RejectedCount() int {
	total := 0
	for _, vote := range b.Votes {
		if !vote.Approved {
			total++
		}
	}
	return total
}

func (b ReviewBoard) Quorum() int {
	if len(b.Members) < 2 {
		return len(b.Members)
	}
	return len(b.Members)/2 + 1
}

func (b ReviewBoard) Approved() bool {
	return b.ApprovedCount() >= b.Quorum() && b.RejectedCount() == 0
}

func (b ReviewBoard) Outstanding() []Reviewer {
	cast := map[string]bool{}
	for _, vote := range b.Votes {
		cast[vote.Reviewer] = true
	}
	result := make([]Reviewer, 0)
	for _, member := range b.Members {
		if !cast[member.Name] {
			result = append(result, member)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func (b ReviewBoard) Notes() []string {
	result := make([]string, 0, len(b.Votes))
	for _, vote := range b.Votes {
		if strings.TrimSpace(vote.Note) != "" {
			result = append(result, vote.Note)
		}
	}
	return result
}

func (b ReviewBoard) CanReview(entries []briefing.Evidence) bool {
	return evidence.Assess(entries).Score >= 50 && len(entries) > 0
}

func ReviewerFor(role string, members []Reviewer) (Reviewer, bool) {
	for _, member := range members {
		if member.Role == role {
			return member, true
		}
	}
	return Reviewer{}, false
}

func RolesForBoard(value ReviewBoard) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(value.Members))
	for _, member := range value.Members {
		if member.Role != "" && !seen[member.Role] {
			seen[member.Role] = true
			result = append(result, member.Role)
		}
	}
	sort.Strings(result)
	return result
}

func HasArea(member Reviewer, area string) bool {
	for _, value := range member.Areas {
		if value == area {
			return true
		}
	}
	return false
}
