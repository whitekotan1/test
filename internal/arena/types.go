package arena

import (
	"sync"
	"time"
)

type Agent struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Persona  string   `json:"persona"`
	Lexicon  string   `json:"lexicon"`
	Goal     string   `json:"goal"`
	Triggers []string `json:"triggers"`
}

type Message struct {
	ID          string    `json:"id"`
	AgentID     string    `json:"agent_id"`
	Content     string    `json:"content"`
	Hidden      string    `json:"hidden"`
	CreatedAt   time.Time `json:"created_at"`
	Interrupted bool      `json:"interrupted"`
}

type Session struct {
	ID          string    `json:"id"`
	Agents      []Agent   `json:"agents"`
	Heat        int       `json:"heat"`
	Temperature float64   `json:"temperature"`
	Log         []Message `json:"log"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	mutex       sync.Mutex
}

type SessionSnapshot struct {
	ID          string    `json:"id"`
	Agents      []Agent   `json:"agents"`
	Heat        int       `json:"heat"`
	Temperature float64   `json:"temperature"`
	Log         []Message `json:"log"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *Session) Snapshot() SessionSnapshot {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return SessionSnapshot{
		ID:          s.ID,
		Agents:      append([]Agent(nil), s.Agents...),
		Heat:        s.Heat,
		Temperature: s.Temperature,
		Log:         append([]Message(nil), s.Log...),
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}
