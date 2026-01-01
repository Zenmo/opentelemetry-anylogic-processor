package anylogicprocessor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCacheEmptyValues(t *testing.T) {
	cache := NewCache(1*time.Minute, 10)

	// 1. Initial state: key doesn't exist
	val, ok := cache.Get("key1")
	assert.False(t, ok)
	assert.Nil(t, val)

	// 2. Set an empty value
	cache.SetEmpty("key1")
	val, ok = cache.Get("key1")
	assert.True(t, ok) // Found in cache
	assert.Nil(t, val) // But value is nil (empty)

	// 3. Set a real value
	meta := &ModelMetadata{TaskID: "task1"}
	cache.Set("key2", meta)
	val, ok = cache.Get("key2")
	assert.True(t, ok)
	assert.Equal(t, meta, val)

	// 4. Overwrite empty with real
	cache.Set("key1", meta)
	val, ok = cache.Get("key1")
	assert.True(t, ok)
	assert.Equal(t, meta, val)

	// 5. Overwrite real with empty
	cache.SetEmpty("key1")
	val, ok = cache.Get("key1")
	assert.True(t, ok)
	assert.Nil(t, val)
}

func TestCacheExpiration(t *testing.T) {
	cache := NewCache(10*time.Millisecond, 10)

	cache.SetEmpty("key1")
	val, ok := cache.Get("key1")
	assert.True(t, ok)
	assert.Nil(t, val)

	time.Sleep(20 * time.Millisecond)

	val, ok = cache.Get("key1")
	assert.False(t, ok) // Should be expired
	assert.Nil(t, val)
}
