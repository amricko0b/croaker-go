package stack

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDynamicStack(t *testing.T) {

	stack := New[int]()
	assertStackIsEmpty(t, stack)

	for i := 0; i < 100500; i++ {
		assert.Nil(t, stack.Push(i))
		assertStackHasOnTop(t, stack, i)
	}

	for i := 100500 - 1; i >= 0; i-- {
		value, noError := stack.Pop()
		assert.Nil(t, noError)
		assert.Equal(t, i, value)

		if i != 0 {
			assertStackHasOnTop(t, stack, i-1)
		} else {
			assertStackIsEmpty(t, stack)
		}
	}
}

func TestLimitedStack(t *testing.T) {

	stack := NewLimited[int]()
	assertStackIsEmpty(t, stack)

	for i := 0; i < maxStackSize; i++ {
		assert.Nil(t, stack.Push(i))
		assertStackHasOnTop(t, stack, i)
	}

	err := stack.Push(50)
	assert.NotNil(t, err)
	assert.Error(t, err, "stack overflow")

	for i := maxStackSize - 1; i >= 0; i-- {
		value, noError := stack.Pop()
		assert.Nil(t, noError)
		assert.Equal(t, i, value)

		if i != 0 {
			assertStackHasOnTop(t, stack, i-1)
		} else {
			assertStackIsEmpty(t, stack)
		}
	}
}

func assertStackHasOnTop[V any](t *testing.T, stack Stack[V], expected V) {
	assert.False(t, stack.IsEmpty())

	actual, err := stack.Peek()
	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}

func assertStackIsEmpty[V any](t *testing.T, stack Stack[V]) {
	assert.True(t, stack.IsEmpty())

	_, err := stack.Peek()
	assert.Error(t, err, "stack is empty")

	_, err = stack.Pop()
	assert.Error(t, err, "stack is empty")
}
