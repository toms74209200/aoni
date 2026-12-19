package change

import "fmt"

type ReviewRecords struct {
	Records []ReviewRecord
	Latest  Latest
}

func reviewRecords(reviewed Count, review func(ReviewIndex) LedgerRead, resolved func(ReviewIndex) Count, resolutions func(ReviewIndex, ResolutionIndex) LedgerRead, disputes func(ReviewIndex, FindingID) LedgerRead) (ReviewRecords, error) {
	count, err := entries("reviews", reviewed)
	if err != nil {
		return ReviewRecords{}, err
	}
	read := ReviewRecords{Records: make([]ReviewRecord, 0, count), Latest: FirstRound{}}
	for index := range ReviewIndex(count) {
		content, err := present(fmt.Sprintf("review %d", index), review(index))
		if err != nil {
			return ReviewRecords{}, err
		}
		parsed, err := ParseRecord(content, read.Latest)
		if err != nil {
			return ReviewRecords{}, fmt.Errorf("the ledger is broken: the review %d: %w", index, err)
		}
		recorded, err := parsed.Disputed(func(id FindingID) LedgerRead {
			return disputes(index, id)
		})
		if err != nil {
			return ReviewRecords{}, fmt.Errorf("the ledger is broken: the review %d: %w", index, err)
		}
		if len(recorded.Musts()) > 0 {
			read.Records, read.Latest = append(read.Records, recorded), recorded
			continue
		}
		settled, err := entries(fmt.Sprintf("resolutions of the review %d", index), resolved(index))
		if err != nil {
			return ReviewRecords{}, err
		}
		for at := range ResolutionIndex(settled) {
			record, err := present(fmt.Sprintf("resolution %d of the review %d", at, index), resolutions(index, at))
			if err != nil {
				return ReviewRecords{}, err
			}
			resolution, err := ParseResolution(record)
			if err != nil {
				return ReviewRecords{}, fmt.Errorf("the ledger is broken: the resolution %d of the review %d: %w", at, index, err)
			}
			if recorded, err = recorded.Settle(resolution); err != nil {
				return ReviewRecords{}, fmt.Errorf("the ledger is broken: the resolution %d of the review %d %w", at, index, err)
			}
		}
		read.Records, read.Latest = append(read.Records, recorded), recorded
	}
	return read, nil
}
