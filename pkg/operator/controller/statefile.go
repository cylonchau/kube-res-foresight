package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// The state file keeps on disk what the operator needs to go on safely after a restart while the platform is away: the list of modules the platform last gave (bounds, pace,
// time window and fallback), its last decision of each module with the time of that answer, and the changes of the replicas the operator made within the time windows. Without
// it a restarted operator starts empty: it holds the replicas until the platform answers, which is safe, but it does not know what it changed a minute ago.
//
// Everything restored ages as it would have without the restart: a decision past its time to live is not used, a module list past its own is not either. The file belongs in
// a volume that outlives the container (an emptyDir, beside the report spool).

// StateFile is that file; an empty Path keeps nothing.
type StateFile struct {
	Path string

	mu   sync.Mutex
	last []byte
}

// paceMemory is what the operator remembers of its own changes of one module.
type paceMemory struct {
	Last   time.Time    `json:"last"`
	Recent []ScaleEvent `json:"recent"`
}

type savedDecision struct {
	Decision Decision  `json:"decision"`
	At       time.Time `json:"at"`
}

type savedState struct {
	Modules   []PlatformModule         `json:"modules"`
	ModulesAt time.Time                `json:"modules_at"`
	Decisions map[string]savedDecision `json:"decisions"`
	Paces     map[string]paceMemory    `json:"paces"`
}

// read gives the saved state; nil without an error when there is no file yet.
func (f *StateFile) read() (*savedState, error) {
	if f == nil || f.Path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the state file: %w", err)
	}
	var state savedState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("the state file %s is not readable: %w", f.Path, err)
	}
	return &state, nil
}

// write replaces the file when the state differs from what was last written: the new content is written beside it and renamed over it, so a crash leaves the old or the new one.
func (f *StateFile) write(state savedState) error {
	if f == nil || f.Path == "" {
		return nil
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if bytes.Equal(data, f.last) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(f.Path), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(f.Path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // nothing is left to remove once it has been renamed
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), f.Path); err != nil {
		return err
	}
	f.last = data
	return nil
}

// Restore reads the state file into the caches. It is called once before the sync starts; a file that cannot be read leaves the operator empty, which is safe.
func (s *ModuleSync) Restore() error {
	state, err := s.State.read()
	if err != nil || state == nil {
		return err
	}
	if !state.ModulesAt.IsZero() {
		s.Cache.restore(state.Modules, state.ModulesAt)
	}
	if s.Decisions != nil {
		s.Decisions.restore(state.Decisions)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paces = state.Paces
	return nil
}

// save writes the state of this moment.
func (s *ModuleSync) save() error {
	if s.State == nil || s.State.Path == "" {
		return nil
	}
	var state savedState
	state.Modules, state.ModulesAt = s.Cache.snapshot()
	if s.Decisions != nil {
		state.Decisions = s.Decisions.snapshot()
	}
	s.mu.Lock()
	state.Paces = make(map[string]paceMemory, len(s.paces))
	for key, p := range s.paces {
		state.Paces[key] = p
	}
	s.mu.Unlock()
	return s.State.write(state)
}

func (c *CachingDecider) snapshot() map[string]savedDecision {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]savedDecision, len(c.entries))
	for key, e := range c.entries {
		if e.have {
			out[key] = savedDecision{Decision: e.decision, At: e.at}
		}
	}
	return out
}

func (c *CachingDecider) restore(saved map[string]savedDecision) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]*cacheEntry{}
	}
	for key, d := range saved {
		c.entries[key] = &cacheEntry{decision: d.Decision, have: true, at: d.At}
	}
}

func (m *ModuleCache) snapshot() ([]PlatformModule, time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.have {
		return nil, time.Time{}
	}
	return append([]PlatformModule(nil), m.modules...), m.at
}

func (m *ModuleCache) restore(modules []PlatformModule, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.modules, m.at, m.have = append([]PlatformModule(nil), modules...), at, true
}
