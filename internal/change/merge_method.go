package change

//sumtype:decl
type MergeMethod interface {
	Flag() string
	mergeMethod()
}

type MergeCommit struct{}

type SquashMerge struct{}

type RebaseMerge struct{}

func (MergeCommit) mergeMethod() {}
func (SquashMerge) mergeMethod() {}
func (RebaseMerge) mergeMethod() {}

func (MergeCommit) Flag() string {
	return "--merge"
}

func (SquashMerge) Flag() string {
	return "--squash"
}

func (RebaseMerge) Flag() string {
	return "--rebase"
}
