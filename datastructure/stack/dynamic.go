package stack

import "errors"

func (d *dynamicStack[T]) Push(t T) error {
	d.slice = append(d.slice, t)
	return nil
}

func (d *dynamicStack[T]) Pop() (T, error) {
	var (
		elem T
		err  error
	)

	if elem, err = d.Peek(); err == nil {
		d.slice = d.slice[:len(d.slice)-1]
	}

	return elem, err
}

func (d *dynamicStack[T]) Peek() (T, error) {
	if d.IsEmpty() {
		return *new(T), errors.New("stack is empty")
	}

	return d.slice[len(d.slice)-1], nil
}

func (d *dynamicStack[T]) IsEmpty() bool {
	return len(d.slice) == 0
}

type dynamicStack[T any] struct {
	slice []T
}
