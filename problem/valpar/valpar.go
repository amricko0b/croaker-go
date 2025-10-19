package valpar

import (
	"errors"
	"slices"

	"github.com/amricko0b/croaker-go/datastructure/stack"
)

var (
	symbolsOpen  = []rune{'{', '[', '('}
	symbolsClose = []rune{'}', ']', ')'}
)

func IsValidExpression(expression string) (bool, error) {

	s := stack.New[rune]()
	for _, r := range []rune(expression) {
		if slices.Contains(symbolsOpen, r) {
			if err := s.Push(r); err != nil {
				return false, err
			}
		} else if runeIndex := slices.Index(symbolsClose, r); runeIndex != -1 {
			current, err := s.Pop()
			if err != nil || current != symbolsOpen[runeIndex] {
				return false, nil
			}
		} else {
			return false, errors.New("invalid expression, only symbols [{()}] are supported")
		}
	}

	return s.IsEmpty(), nil
}
