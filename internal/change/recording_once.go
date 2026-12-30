package change

func RecordingOnce(read func(string, Whose) ([]Event, error), record func(string, ChangeName, Happening, ...Happening) error) func(string, ChangeName, Seen) (Telling, error) {
	return func(dir string, of ChangeName, seen Seen) (Telling, error) {
		recorded, err := read(dir, CourseOf(of))
		if err != nil {
			return nil, err
		}
		told, course := Telling(AlreadyTold{}), ParseHistory(recorded).Courses[of]
		news := []Happening{}
		for _, what := range seen.Happenings(course) {
			switch telling := course.Then(what).(type) {
			case AlreadyTold:
			case News:
				told, course, news = telling, telling.Course, append(news, what)
			}
		}
		if len(news) == 0 {
			return told, nil
		}
		if err := record(dir, of, news[0], news[1:]...); err != nil {
			return nil, err
		}
		return told, nil
	}
}
