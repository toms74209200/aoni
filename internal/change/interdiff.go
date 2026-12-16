package change

type Interdiff struct {
	From Saw
	To   Saw
}

func (i Interdiff) Span(ends Ends) Span {
	span := Span{From: ends.Created, To: ends.Head}
	switch f := i.From.(type) {
	case Kept:
		span.From = f.Tree
	case Unkept:
	}
	switch t := i.To.(type) {
	case Kept:
		span.To = t.Tree
	case Unkept:
	}
	return span
}
