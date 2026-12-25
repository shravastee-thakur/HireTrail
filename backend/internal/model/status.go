package model

type ApplicationStatus string

const (
	StatusApplied    ApplicationStatus = "APPLIED"
	StatusAssessment ApplicationStatus = "ASSESSMENT"
	StatusInterview  ApplicationStatus = "INTERVIEW"
	StatusOffer      ApplicationStatus = "OFFER"
	StatusAccepted   ApplicationStatus = "ACCEPTED"
	StatusDeclined   ApplicationStatus = "DECLINED"
	StatusRejected   ApplicationStatus = "REJECTED"
	StatusWithdrawn  ApplicationStatus = "WITHDRAWN"
	StatusGhosted    ApplicationStatus = "GHOSTED"
)

var activeStatuses = map[ApplicationStatus]bool{
	StatusApplied:    true,
	StatusAssessment: true,
	StatusInterview:  true,
	StatusOffer:      true,
}

var terminalStatuses = map[ApplicationStatus]bool{
	StatusAccepted:  true,
	StatusDeclined:  true,
	StatusRejected:  true,
	StatusWithdrawn: true,
	StatusGhosted:   true,
}

var validStatuses = map[ApplicationStatus]bool{
	StatusApplied:    true,
	StatusAssessment: true,
	StatusInterview:  true,
	StatusOffer:      true,
	StatusAccepted:   true,
	StatusDeclined:   true,
	StatusRejected:   true,
	StatusWithdrawn:  true,
	StatusGhosted:    true,
}

func IsValidStatus(s ApplicationStatus) bool {
	return validStatuses[s]
}

func IsActiveStatus(s ApplicationStatus) bool {
	return activeStatuses[s]
}

func IsTerminalStatus(s ApplicationStatus) bool {
	return terminalStatuses[s]
}

func CanTransition(from, to ApplicationStatus) bool {
	if !IsValidStatus(from) || !IsValidStatus(to) {
		return false
	}

	// Terminal states cannot transition
	if IsTerminalStatus(from) {
		return false
	}

	// Cannot go back to APPLIED once past it
	if to == StatusApplied && from != StatusApplied {
		return false
	}

	// Same status is only allowed for INTERVIEW and ASSESSMENT (new round)
	if from == to {
		return from == StatusInterview || from == StatusAssessment
	}

	// Active to Active or Active to Terminal is allowed
	if IsActiveStatus(from) {
		return true
	}

	return false
}
