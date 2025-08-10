// game/state.go
package game

import (
	"sync"
)

type State struct {
	position    string
	moves       []string
	pendingMove chan string
	mutex       sync.RWMutex
}

func NewState() *State {
	return &State{
		position:    "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		moves:       make([]string, 0),
		pendingMove: make(chan string, 1),
	}
}

func (s *State) Reset() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.position = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	s.moves = make([]string, 0)

	// Channel leeren
	select {
	case <-s.pendingMove:
	default:
	}
}

func (s *State) SetStartPosition() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.position = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	s.moves = make([]string, 0)
}

func (s *State) SetFEN(fen string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.position = fen
	s.moves = make([]string, 0)
}

func (s *State) MakeMove(move string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.moves = append(s.moves, move)
}

func (s *State) GetMoves() []string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	movesCopy := make([]string, len(s.moves))
	copy(movesCopy, s.moves)
	return movesCopy
}

func (s *State) GetPosition() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.position
}

func (s *State) SetRemoteMove(move string) {
	select {
	case s.pendingMove <- move:
	default:
		// Channel ist voll, überschreibe vorherigen Zug
		<-s.pendingMove
		s.pendingMove <- move
	}
}

func (s *State) WaitForMove() <-chan string {
	return s.pendingMove
}
