package audio

import "testing"

func TestAudioEnumeratorCacheLifecycle(t *testing.T) {
	var c EnumeratorCache
	creates, releases := 0, 0
	create := func() uintptr { creates++; return uintptr(creates) }
	release := func(p uintptr) {
		if p == 0 {
			t.Fatal("zero release")
		}
		releases++
	}
	if c.Get(create) != 1 || c.Get(create) != 1 || creates != 1 {
		t.Fatal("not reused")
	}
	c.Reset(release)
	c.Reset(release)
	if releases != 1 {
		t.Fatal("duplicate release")
	}
	if c.Get(create) != 2 || creates != 2 {
		t.Fatal("not reacquired")
	}
	c.Reset(release)
	if releases != 2 {
		t.Fatal("leaked reference")
	}
}
func TestAudioEnumeratorCacheFailedCreationRetries(t *testing.T) {
	var c EnumeratorCache
	calls := 0
	create := func() uintptr {
		calls++
		if calls == 1 {
			return 0
		}
		return 17
	}
	if c.Get(create) != 0 || c.Get(create) != 17 || c.Get(create) != 17 || calls != 2 {
		t.Fatal("failed acquisition cached")
	}
}
