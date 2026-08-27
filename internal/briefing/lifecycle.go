package briefing

func CanTransition(from State, to State) bool {
	if from == to {
		return true
	}
	switch from {
	case StateDraft:
		return to == StateReady || to == StateArchived
	case StateReady:
		return to == StateDraft || to == StatePublished || to == StateArchived
	case StatePublished:
		return to == StateArchived
	default:
		return false
	}
}

func Transition(item Briefing, next State) (Briefing, error) {
	if !CanTransition(item.State, next) {
		return Briefing{}, StateError{From: item.State, To: next}
	}
	item.State = next
	return item, nil
}

func IsMutable(item Briefing) bool { return item.State == StateDraft || item.State == StateReady }

func IsTerminal(item Briefing) bool {
	return item.State == StatePublished || item.State == StateArchived
}

func IsPublishableState(item Briefing) bool {
	return item.State == StateReady || item.State == StateDraft
}

func StateLabel(state State) string {
	switch state {
	case StateDraft:
		return "draft"
	case StateReady:
		return "ready"
	case StatePublished:
		return "published"
	case StateArchived:
		return "archived"
	default:
		return "unknown"
	}
}
