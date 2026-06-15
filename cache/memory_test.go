package cache

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMemory(t *testing.T) {
	mem := NewMemory()

	timeoutDuration := 10 * time.Second
	err := mem.Set("username", "silenceper", timeoutDuration)
	assert.NoError(t, err)

	assert.True(t, mem.IsExist("username"))
	assert.False(t, mem.IsExist("unknown-key"))

	name := mem.Get("username").(string)
	assert.Equal(t, "silenceper", name)

	data := mem.Get("unknown-key")
	assert.Nil(t, data)

	err = mem.Delete("username")
	assert.NoError(t, err)
	assert.False(t, mem.IsExist("username"))
}

func TestMemoryExpire(t *testing.T) {
	mem := NewMemory()

	err := mem.Set("username", "silenceper", 10*time.Millisecond)
	assert.NoError(t, err)

	assert.True(t, mem.IsExist("username"))

	time.Sleep(20 * time.Millisecond)

	assert.False(t, mem.IsExist("username"))
	assert.Nil(t, mem.Get("username"))
}

func TestMemoryConcurrency(t *testing.T) {
	mem := NewMemory()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			_ = mem.Set("key", i, time.Minute)
		}(i)
		go func() {
			defer wg.Done()
			_ = mem.Get("key")
		}()
	}
	wg.Wait()
}
