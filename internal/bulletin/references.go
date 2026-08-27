package bulletin

var _ = []any{
	Plain, Compact, HasSafetyReminder, AudienceLabel, NewHistory,
	(*History).Add, (History).All, (History).CountForAudience, (History).Empty,
	Explain, RequiresSafetyReview,
}
