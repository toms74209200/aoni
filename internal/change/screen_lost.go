package change

import "fmt"

func NotInNewScreen(refused []error, url string) []error {
	lost := []error{}
	for _, refusal := range refused {
		lost = append(lost, fmt.Errorf("%w; it is not in the new review screen at %s, so the human writes it again there if it is still meant", refusal, url))
	}
	return lost
}
