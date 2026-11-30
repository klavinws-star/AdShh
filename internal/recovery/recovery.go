package recovery

import (
	"adshh/internal/storage"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Only successfully muted sessions are recorded. Recovery is an explicit user
// action because Windows cannot prove whether the user later muted that session.
type Journal struct {
	Entries map[string]uint32 `json:"sessions"`
	dirty   bool
}

func NewJournal() Journal           { return Journal{Entries: map[string]uint32{}} }
func recoveryKey(key string) string { h := sha256.Sum256([]byte(key)); return hex.EncodeToString(h[:]) }
func (j *Journal) Record(key string, pid uint32) {
	if key == "" || pid == 0 {
		return
	}
	if !j.Matches(key, pid) {
		if len(j.Entries) >= 1024 {
			return
		}
		j.Entries[recoveryKey(key)] = pid
		j.dirty = true
	}
}
func (j *Journal) Matches(key string, pid uint32) bool {
	return key != "" && pid != 0 && j.Entries[recoveryKey(key)] == pid
}
func (j *Journal) Forget(key string, pid uint32) {
	if j.Matches(key, pid) {
		delete(j.Entries, recoveryKey(key))
		j.dirty = true
	}
}
func ReadJournal(p string) (Journal, error) {
	j := NewJournal()
	if p == "" {
		return j, fmt.Errorf("no journal path")
	}
	f, e := os.Open(p)
	if os.IsNotExist(e) {
		return j, nil
	}
	if e != nil {
		return j, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() > 128*1024 {
		return j, fmt.Errorf("invalid journal size")
	}
	dec := json.NewDecoder(f)
	if e = dec.Decode(&j); e != nil || j.Entries == nil || len(j.Entries) > 1024 {
		return NewJournal(), fmt.Errorf("invalid journal")
	}
	var extra json.RawMessage
	if dec.Decode(&extra) != io.EOF {
		return NewJournal(), fmt.Errorf("trailing recovery journal data")
	}
	for k, pid := range j.Entries {
		b, e := hex.DecodeString(k)
		if e != nil || len(b) != 32 || pid == 0 {
			return NewJournal(), fmt.Errorf("invalid journal entry")
		}
	}
	return j, nil
}
func (j *Journal) Flush(p string) error {
	if !j.dirty {
		return nil
	}
	if p == "" {
		return fmt.Errorf("no journal path")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	b, e := json.Marshal(j)
	if e != nil {
		return e
	}
	if e = storage.ReplaceFile(p, b); e != nil {
		return e
	}
	j.dirty = false
	return nil
}

// A failed or partial process enumeration is never proof a session expired.
func (j *Journal) PruneGone(live map[uint32]bool, complete bool) int {
	if !complete || live == nil {
		return 0
	}
	n := 0
	for key, pid := range j.Entries {
		if !live[pid] {
			delete(j.Entries, key)
			n++
			j.dirty = true
		}
	}
	return n
}
func (j *Journal) ObserveUnmuted(key string, pid uint32, muted, known, owned bool) {
	if known && !muted && !owned {
		j.Forget(key, pid)
	}
}

// Explicit recovery is retried briefly while the user leaves protection off.
// No automatic unmute after a crash: Windows cannot distinguish later manual mutes.
type Retry struct {
	deadline, next time.Time
	restored       int
}

func (r *Retry) Start(now time.Time) {
	*r = Retry{deadline: now.Add(5 * time.Second), next: now}
}
func (r *Retry) Due(now time.Time) bool {
	return !r.deadline.IsZero() && now.Before(r.deadline) && !now.Before(r.next)
}
func (r *Retry) Attempted(now time.Time, n int) {
	r.restored += n
	r.next = now.Add(250 * time.Millisecond)
}
func (r *Retry) Done(now time.Time, enabled bool, remaining int) bool {
	return !r.deadline.IsZero() && (enabled || remaining == 0 || !now.Before(r.deadline))
}

// Dirty reports whether the journal needs persistence.
func (j *Journal) Dirty() bool { return j.dirty }

// Restored reports the confirmed recovery count.
func (r *Retry) Restored() int { return r.restored }
