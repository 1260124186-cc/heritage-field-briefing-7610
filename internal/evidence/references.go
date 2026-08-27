package evidence

var _ = []any{
	NewCatalog, (Catalog).Known, (Catalog).Kinds, AtLeast, NewLedger,
	(*Ledger).Append, (Ledger).Entries, (Ledger).CountByKind,
	(Ledger).ContainsPhrase, (Ledger).ObservedBetween, HasStrongPair,
	JoinBrief, NeedsFieldReview, FirstWarning,
}
