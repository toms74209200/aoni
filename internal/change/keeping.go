package change

//sumtype:decl
type Keeping interface {
	keeping()
}

type KeepingReview struct {
	Review ReviewIndex
}

type KeepingApproval struct {
	Review ReviewIndex
}

func (KeepingReview) keeping()   {}
func (KeepingApproval) keeping() {}
