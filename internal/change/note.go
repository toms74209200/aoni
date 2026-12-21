package change

type Noted struct {
	Decided
	Findings []Listed
}

func ParseNoted(facts Facts, question func(OpenQuestion) LedgerRead, answer func(OpenQuestion) LedgerRead) (Noted, error) {
	decided, err := ParseDecided(facts, question, answer)
	if err != nil {
		return Noted{}, err
	}
	noted := Noted{Decided: decided}
	read, err := reviewRecords(facts.Reviews(), facts.Review, facts.Resolutions, facts.Resolution, facts.Dispute)
	if err != nil {
		return Noted{}, err
	}
	noted.Findings = read.Latest().Listing()
	return noted, nil
}
