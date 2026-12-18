package change

import "time"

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
	Limit(sizes TestSizes) time.Duration
}

type Small struct{}

type Medium struct{}

type Large struct{}

var testSizeWords = map[string]TestSize{"small": Small{}, "medium": Medium{}, "large": Large{}}

func (Unsized) size() {}
func (Sized) size()   {}

func (Small) testSize()  {}
func (Medium) testSize() {}
func (Large) testSize()  {}

func (Small) Limit(sizes TestSizes) time.Duration  { return sizes.Small }
func (Medium) Limit(sizes TestSizes) time.Duration { return sizes.Medium }
func (Large) Limit(sizes TestSizes) time.Duration  { return sizes.Large }

func (Small) MarshalText() ([]byte, error)  { return []byte("small"), nil }
func (Medium) MarshalText() ([]byte, error) { return []byte("medium"), nil }
func (Large) MarshalText() ([]byte, error)  { return []byte("large"), nil }
