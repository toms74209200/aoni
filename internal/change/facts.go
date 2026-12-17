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
	Failures       func(Round, NextDirection) Count
	Reviews        func() Count
	Review         func(ReviewIndex) LedgerRead
	Resolutions    func(ReviewIndex) Count
	Resolution     func(ReviewIndex, ResolutionIndex) LedgerRead
	Dispute        func(ReviewIndex, FindingID) LedgerRead
	Threads        func(ReviewIndex) Count
	Thread         func(ReviewIndex, ThreadID) LedgerRead
	Entries        func(ReviewIndex, ThreadID) Count
	Entry          func(ReviewIndex, ThreadID, EntryIndex) LedgerRead
	Filed          func(ReviewIndex, ThreadID) LedgerRead
	Approval       func(ReviewIndex) LedgerRead
	LegacyApproval func() LedgerRead
}
