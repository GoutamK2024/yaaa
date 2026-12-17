package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateRegistry_IncludesListFiles(t *testing.T) {
	r, err := createRegistry()
	if err != nil {
		t.Fatalf("createRegistry failed: %v", err)
	}

	_, ok := r.Get("list_files")

	assert.True(t, ok)
}

func TestCreateRegistry_IncludesReadFile(t *testing.T) {
	r, err := createRegistry()
	if err != nil {
		t.Fatalf("createRegistry failed: %v", err)
	}

	_, ok := r.Get("read_file")

	assert.True(t, ok)
}

func TestCreateRegistry_IncludesWriteFile(t *testing.T) {
	r, err := createRegistry()
	if err != nil {
		t.Fatalf("createRegistry failed: %v", err)
	}

	_, ok := r.Get("write_file")

	assert.True(t, ok)
}

func TestCreateRegistry_IncludesTestRunner(t *testing.T) {
	r, err := createRegistry()
	if err != nil {
		t.Fatalf("createRegistry failed: %v", err)
	}

	_, ok := r.Get("test_runner")

	assert.True(t, ok)
}
