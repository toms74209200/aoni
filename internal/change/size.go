package change

//sumtype:decl
type Size interface {
	size()
}

type Unsized struct{}

type Sized struct {
	Size TestSize
}

//sumtype:decl
type TestSize interface {
	testSize()
}

type Small struct{}

type Medium struct{}

type Large struct{}

func (Unsized) size() {}
func (Sized) size()   {}

func (Small) testSize()  {}
func (Medium) testSize() {}
func (Large) testSize()  {}
