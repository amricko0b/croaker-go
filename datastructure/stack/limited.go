package stack

import "errors"

const (
	maxStackSize           = 20
	emptyStackCurrentIndex = -1
)

func (s *limitedStack[T]) Push(item T) error {
	if s.currentIndex == len(s.arr)-1 {
		return errors.New("stack overflow")
	}

	s.currentIndex += 1
	s.arr[s.currentIndex] = item
	return nil
}

func (s *limitedStack[T]) Pop() (T, error) {
	var (
		elem T
		err  error
	)

	if elem, err = s.Peek(); err == nil {
		s.currentIndex--
	}

	return elem, err
}

func (s *limitedStack[T]) Peek() (T, error) {
	if s.IsEmpty() {
		return *new(T), errors.New("stack is empty")
	}

	return s.arr[s.currentIndex], nil
}

func (s *limitedStack[T]) IsEmpty() bool {
	return s.currentIndex == emptyStackCurrentIndex
}

type limitedStack[T any] struct {
	arr          [maxStackSize]T
	currentIndex int
}
