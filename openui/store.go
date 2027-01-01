package openui

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/domonda/go-errs"
)

// Answer is an answer of a model as a [Store] keeps it: the program, and what
// the user did to it.
type Answer struct {
	// Program is the complete text of the model.
	Program string
	// State holds the variables and form fields the user changed. Its form is
	// internal to this package. Nil means that nothing was changed yet.
	State json.RawMessage
	// Version differs between any two states of an answer, and is never 0.
	Version int64
}

var (
	// ErrAnswerNotFound is returned by [Store.LoadAnswer].
	ErrAnswerNotFound = errs.New("openui: answer not found")
	// ErrAnswerChanged is returned by [Store.SaveAnswer].
	ErrAnswerChanged = errs.New("openui: answer changed in the meantime")
)

// Store keeps the answers of a [Handler], usually next to the conversation they
// belong to. It has to be safe for concurrent use.
//
// In an SQL database it is a table with the columns id, program, state and
// version, and SaveAnswer with a version to replace is an UPDATE with that
// version in its WHERE clause, which changes one row or none.
type Store interface {
	// LoadAnswer returns the answer, or an error that wraps
	// [ErrAnswerNotFound].
	LoadAnswer(ctx context.Context, answerID string) (Answer, error)
	// SaveAnswer stores the answer in place of the one with the Version
	// replaces. When the store has another version, or none, it
	// stores nothing and returns an error that wraps [ErrAnswerChanged].
	//
	// A replaces of 0 stores the answer in any case: the model wrote it anew.
	SaveAnswer(ctx context.Context, answerID string, answer Answer, replaces int64) error
}

// NewMemoryStore returns a [Store] for development and tests. It keeps all
// answers in memory, without a limit, until the program ends.
func NewMemoryStore() Store {
	return &memoryStore{answers: make(map[string]Answer)}
}

type memoryStore struct {
	mu      sync.Mutex
	answers map[string]Answer
}

func (s *memoryStore) LoadAnswer(ctx context.Context, answerID string) (Answer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	answer, ok := s.answers[answerID]
	if !ok {
		return Answer{}, ErrAnswerNotFound
	}
	return answer, nil
}

func (s *memoryStore) SaveAnswer(ctx context.Context, answerID string, answer Answer, replaces int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if replaces != 0 && s.answers[answerID].Version != replaces {
		return ErrAnswerChanged
	}
	s.answers[answerID] = answer
	return nil
}
