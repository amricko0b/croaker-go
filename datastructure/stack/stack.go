package stack

type Stack[T any] interface {
	Push(T) error
	Pop() (T, error)
	Peek() (T, error)
	IsEmpty() bool
}

func NewLimited[T any]() Stack[T] {
	return &limitedStack[T]{arr: [maxStackSize]T{}, currentIndex: emptyStackCurrentIndex}
}

func New[T any](size ...int) Stack[T] {
	if len(size) == 0 {
		return &dynamicStack[T]{slice: make([]T, 0)}
	} else {
		return &dynamicStack[T]{slice: make([]T, size[0])}
	}
}
