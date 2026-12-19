package change

import "fmt"

//sumtype:decl
type ReviewRead interface {
	Recorded() ReviewRecord
	reviewRead()
}

type SentBackRecord struct {
	Record ReviewRecord
}

type SettledRecord struct {
	Record ReviewRecord
}

func (SentBackRecord) reviewRead() {}
func (SettledRecord) reviewRead()  {}

func (s SentBackRecord) Recorded() ReviewRecord { return s.Record }
func (s SettledRecord) Recorded() ReviewRecord  { return s.Record }

type ReviewRecords []ReviewRead

func (r ReviewRecords) Latest() Latest {
	if len(r) == 0 {
		return FirstRound{}
	}
	return r[len(r)-1].Recorded()
}

func reviewRecords(reviewed Count, review func(ReviewIndex) LedgerRead, resolved func(ReviewIndex) Count, resolutions func(ReviewIndex, ResolutionIndex) LedgerRead, disputes func(ReviewIndex, FindingID) LedgerRead) (ReviewRecords, error) {
	count, err := entries("reviews", reviewed)
	if err != nil {
		return nil, err
	}
	read := make(ReviewRecords, 0, count)
	for index := range ReviewIndex(count) {
		content, err := present(fmt.Sprintf("review %d", index), review(index))
		if err != nil {
			return nil, err
		}
		parsed, err := ParseRecord(content, read.Latest())
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: the review %d: %w", index, err)
		}
		recorded, err := parsed.Disputed(func(id FindingID) LedgerRead {
			return disputes(index, id)
		})
		if err != nil {
			return nil, fmt.Errorf("the ledger is broken: the review %d: %w", index, err)
		}
		if len(recorded.Musts()) > 0 {
			read = append(read, SentBackRecord{Record: recorded})
			continue
		}
		settled, err := entries(fmt.Sprintf("resolutions of the review %d", index), resolved(index))
		if err != nil {
			return nil, err
		}
		for at := range ResolutionIndex(settled) {
			record, err := present(fmt.Sprintf("resolution %d of the review %d", at, index), resolutions(index, at))
			if err != nil {
				return nil, err
			}
			resolution, err := ParseResolution(record)
			if err != nil {
				return nil, fmt.Errorf("the ledger is broken: the resolution %d of the review %d: %w", at, index, err)
			}
			if recorded, err = recorded.Settle(resolution); err != nil {
				return nil, fmt.Errorf("the ledger is broken: the resolution %d of the review %d %w", at, index, err)
			}
		}
		read = append(read, SettledRecord{Record: recorded})
	}
	return read, nil
}
