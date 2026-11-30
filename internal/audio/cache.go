package audio

// Owned by the audio worker only; acquire and release on the same COM thread.
type EnumeratorCache struct{ ptr uintptr }

func (c *EnumeratorCache) Get(create func() uintptr) uintptr {
	if c.ptr == 0 {
		c.ptr = create()
	}
	return c.ptr
}
func (c *EnumeratorCache) Reset(release func(uintptr)) {
	if c.ptr != 0 {
		release(c.ptr)
		c.ptr = 0
	}
}
