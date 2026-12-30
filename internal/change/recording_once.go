package change

func RecordingOnce(read func(string, Whose) ([]Event, error), record func(string, ChangeName, Happening, ...Happening) error) func(string, ChangeName, Seen) error {
	return func(dir string, of ChangeName, seen Seen) error {
		recorded, err := read(dir, CourseOf(of))
		if err != nil {
			return err
		}
		course := ParseHistory(recorded).Courses[of]
		news := []Happening{}
		for _, what := range seen.Happenings(course) {
			switch telling := course.Then(what).(type) {
			case AlreadyTold:
			case News:
				course, news = telling.Course, append(news, what)
			}
		}
		if len(news) == 0 {
			return nil
		}
		return record(dir, of, news[0], news[1:]...)
	}
}
