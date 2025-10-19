package valpar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	validCases = []string{
		"{([])}",
		"{()[]}",
		"(()())",
		"(){[]}",
	}

	invalidCases = []string{
		"{((}))",
		"{{{",
		"({{}([)]})",
		"(()(})",
	}
)

func TestValPar(t *testing.T) {
	for _, ca := range validCases {
		ok, err := IsValidExpression(ca)
		assert.NoError(t, err)
		assert.True(t, ok)
	}

	for _, ca := range invalidCases {
		ok, err := IsValidExpression(ca)
		assert.NoError(t, err)
		assert.False(t, ok)
	}
}
