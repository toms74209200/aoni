package change

type Facts struct {
	Decisions      func() LedgerRead
	LegacyDone     func() Declaration
	Declarations   func() Count
	Questions      func() Count
	Answers        func() Count
	Stops          func() Count
	Stop           func(NextDirection) LedgerRead
	Directions     func() Count
	Direction      func(NextDirection) LedgerRead
	Rescope        func(NextDirection) LedgerRead
	Reviews        func() Count
	Review         func(ReviewIndex) LedgerRead
	Resolutions    func(ReviewIndex) Count
	Resolution     func(ReviewIndex, ResolutionIndex) LedgerRead
	Approval       func(ReviewIndex) LedgerRead
	LegacyApproval func() LedgerRead
}
