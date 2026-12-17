package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateRegistry_StartsEmpty(t *testing.T) {
	r, err := createRegistry()
	if err != nil {
		t.Fatalf("createRegistry failed: %v", err)
	}

	descriptors := r.GetAllDescriptors()

	assert.Empty(t, descriptors)
}
