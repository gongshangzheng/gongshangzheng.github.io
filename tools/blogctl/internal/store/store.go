package store

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"gongshangzheng.github.io/tools/blogctl/internal/sm"
)

const FormatVersion = 1

type Evidence struct {
	EntityUUID string    `json:"entity_uuid"`
	From       sm.State  `json:"from"`
	To         sm.State  `json:"to"`
	Event      sm.Event  `json:"event,omitempty"`
	OptionSlug string    `json:"option_slug,omitempty"`
	Actor      sm.Actor  `json:"actor"`
	Revision   int       `json:"revision"`
	RecordedAt time.Time `json:"recorded_at"`
}

type Snapshot struct {
	FormatVersion int                  `json:"format_version"`
	Entities      map[string]sm.Entity `json:"entities"`
	Evidence      []Evidence           `json:"evidence"`
}

type Store struct {
	path string
}

func New(path string) *Store {
	return &Store{path: path}
}

func NewUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func (s *Store) Load() (Snapshot, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Snapshot{
				FormatVersion: FormatVersion,
				Entities:      map[string]sm.Entity{},
				Evidence:      []Evidence{},
			}, nil
		}
		return Snapshot{}, err
	}
	var snap Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return Snapshot{}, fmt.Errorf("invalid store json %s: %w", s.path, err)
	}
	if snap.FormatVersion != FormatVersion {
		return Snapshot{}, fmt.Errorf("unsupported store format_version %d (expected %d)", snap.FormatVersion, FormatVersion)
	}
	if snap.Entities == nil {
		snap.Entities = map[string]sm.Entity{}
	}
	if snap.Evidence == nil {
		snap.Evidence = []Evidence{}
	}
	return snap, nil
}

func (s *Store) Save(snap Snapshot) error {
	if snap.FormatVersion != FormatVersion {
		return fmt.Errorf("invalid format_version %d", snap.FormatVersion)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Create(kind sm.EntityKind, title string) (sm.Entity, error) {
	id, err := NewUUID()
	if err != nil {
		return sm.Entity{}, err
	}
	entity, err := sm.NewEntity(id, kind, title)
	if err != nil {
		return sm.Entity{}, err
	}
	snap, err := s.Load()
	if err != nil {
		return sm.Entity{}, err
	}
	if _, exists := snap.Entities[entity.UUID]; exists {
		return sm.Entity{}, fmt.Errorf("duplicate uuid %s", entity.UUID)
	}
	snap.Entities[entity.UUID] = entity
	if err := s.Save(snap); err != nil {
		return sm.Entity{}, err
	}
	return entity, nil
}

func (s *Store) Get(uuid string) (sm.Entity, error) {
	snap, err := s.Load()
	if err != nil {
		return sm.Entity{}, err
	}
	entity, ok := snap.Entities[uuid]
	if !ok {
		return sm.Entity{}, fmt.Errorf("entity not found: %s", uuid)
	}
	return entity, nil
}

func (s *Store) List() ([]sm.Entity, error) {
	snap, err := s.Load()
	if err != nil {
		return nil, err
	}
	out := make([]sm.Entity, 0, len(snap.Entities))
	for _, entity := range snap.Entities {
		out = append(out, entity)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UUID < out[j].UUID
	})
	return out, nil
}

func (s *Store) ApplyTransition(uuid string, actor sm.Actor, event sm.Event, facts sm.Facts) (sm.Entity, sm.TransitionResult, error) {
	snap, err := s.Load()
	if err != nil {
		return sm.Entity{}, sm.TransitionResult{}, err
	}
	entity, ok := snap.Entities[uuid]
	if !ok {
		return sm.Entity{}, sm.TransitionResult{}, fmt.Errorf("entity not found: %s", uuid)
	}
	next, res, err := sm.Transition(entity, actor, event, facts)
	if err != nil {
		return sm.Entity{}, sm.TransitionResult{}, err
	}
	snap.Entities[uuid] = next
	snap.Evidence = append(snap.Evidence, Evidence{
		EntityUUID: uuid,
		From:       res.From,
		To:         res.To,
		Event:      event,
		Actor:      actor,
		Revision:   next.Revision,
		RecordedAt: time.Now().UTC(),
	})
	if err := s.Save(snap); err != nil {
		return sm.Entity{}, sm.TransitionResult{}, err
	}
	return next, res, nil
}

func (s *Store) ApplyAnswer(uuid string, actor sm.Actor, optionSlug string) (sm.Entity, sm.TransitionResult, error) {
	snap, err := s.Load()
	if err != nil {
		return sm.Entity{}, sm.TransitionResult{}, err
	}
	entity, ok := snap.Entities[uuid]
	if !ok {
		return sm.Entity{}, sm.TransitionResult{}, fmt.Errorf("entity not found: %s", uuid)
	}
	next, res, err := sm.Answer(entity, actor, optionSlug)
	if err != nil {
		return sm.Entity{}, sm.TransitionResult{}, err
	}
	snap.Entities[uuid] = next
	snap.Evidence = append(snap.Evidence, Evidence{
		EntityUUID: uuid,
		From:       res.From,
		To:         res.To,
		OptionSlug: optionSlug,
		Actor:      actor,
		Revision:   next.Revision,
		RecordedAt: time.Now().UTC(),
	})
	if err := s.Save(snap); err != nil {
		return sm.Entity{}, sm.TransitionResult{}, err
	}
	return next, res, nil
}
