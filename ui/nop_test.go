package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewNop(t *testing.T) {
	u := NewNop()

	assert.NotNil(t, u)
}

func TestNopUI(t *testing.T) {
	u := new(nopUI)

	assert.Equal(t, Level(-1), u.Level())
	assert.Equal(t, u, u.V(1))
	assert.Equal(t, u, u.Style(Green))

	u.V(2).Style(Green).Printf("foo %s", "bar")
}
