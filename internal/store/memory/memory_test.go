package memory_test

import (
	"testing"

	"github.com/codinci/customerorders/internal/store"
	"github.com/codinci/customerorders/internal/store/memory"
	"github.com/codinci/customerorders/internal/store/storetest"
)

// The memory store must pass the same suite as every other store.
func TestMemoryStore(t *testing.T) {
	storetest.RunStoreTests(t, func() store.Store { return memory.New() })
}
