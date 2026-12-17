package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateRegistry_StartsEmpty(t *testing.T) {
	r := createRegistry()

	descriptors := r.GetAllDescriptors()

	assert.Empty(t, descriptors)
}
