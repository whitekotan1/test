package arena

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

const (
	minHeat = 0
	maxHeat = 100
)

var agreementWords = []string{"да", "согласен", "точно", "верно", "правда"}
var conflictWords = []string{"нет", "бред", "чушь", "серьезно?", "ты врешь", "чепуха"}

func NewSession(id string, agents []Agent) *Session {
	return &Session{
		ID:          id,
		Agents:      agents,
		Heat:        50,
		Temperature: 0.7,
		Log:         []Message{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func (s *Session) SetTemperature(temp float64) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if temp < 0 {
		temp = 0
	}
	if temp > 2.0 {
		temp = 2.0
	}
	s.Temperature = temp
	s.UpdatedAt = time.Now()
}

func (s *Session) Inject(agentID, content string) Message {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	msg := Message{
		ID:        newID(),
		AgentID:   agentID,
		Content:   content,
		Hidden:    "",
		CreatedAt: time.Now(),
	}
	s.Log = append(s.Log, msg)
	s.Heat = clampHeat(s.Heat + heatDelta(content))
	s.UpdatedAt = time.Now()
	return msg
}

func (s *Session) NextTurn() ([]Message, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.Agents) == 0 {
		return nil, errors.New("no agents configured")
	}
	currentAgent := s.Agents[len(s.Log)%len(s.Agents)]
	content := generateLine(currentAgent, s.Temperature)
	hidden := generateHidden(currentAgent)
	newMsg := Message{
		ID:        newID(),
		AgentID:   currentAgent.ID,
		Content:   content,
		Hidden:    hidden,
		CreatedAt: time.Now(),
	}
	messages := []Message{newMsg}
	s.Log = append(s.Log, newMsg)
	s.Heat = clampHeat(s.Heat + heatDelta(content))

	if len(s.Agents) > 1 {
		interrupting := s.Agents[(len(s.Log))%len(s.Agents)]
		if shouldInterrupt(content, interrupting) {
			interruptMsg := Message{
				ID:          newID(),
				AgentID:     interrupting.ID,
				Content:     generateInterrupt(interrupting),
				Hidden:      generateHidden(interrupting),
				CreatedAt:   time.Now(),
				Interrupted: true,
			}
			messages = append(messages, interruptMsg)
			s.Log = append(s.Log, interruptMsg)
			s.Heat = clampHeat(s.Heat + 8)
		}
	}

	s.UpdatedAt = time.Now()
	return messages, nil
}

func generateLine(agent Agent, temperature float64) string {
	base := fmt.Sprintf("%s: %s", agent.Name, agent.Goal)
	style := agent.Persona
	if agent.Lexicon != "" {
		style = fmt.Sprintf("%s, стиль: %s", style, agent.Lexicon)
	}
	spice := randFloat(temperature)
	if spice > 0.7 {
		return fmt.Sprintf("%s — %s!", base, strings.ToUpper(style))
	}
	return fmt.Sprintf("%s — %s.", base, style)
}

func generateHidden(agent Agent) string {
	if agent.Goal == "" {
		return fmt.Sprintf("%s думает о своем следующем маневре.", agent.Name)
	}
	return fmt.Sprintf("%s: нужно протащить цель: %s.", agent.Name, agent.Goal)
}

func generateInterrupt(agent Agent) string {
	return fmt.Sprintf("%s: хватит, вот что по-настоящему важно!", agent.Name)
}

func shouldInterrupt(content string, agent Agent) bool {
	lower := strings.ToLower(content)
	for _, trigger := range agent.Triggers {
		if trigger != "" && strings.Contains(lower, strings.ToLower(trigger)) {
			return true
		}
	}
	return len(content) > 120
}

func heatDelta(content string) int {
	lower := strings.ToLower(content)
	for _, word := range conflictWords {
		if strings.Contains(lower, word) {
			return 7
		}
	}
	for _, word := range agreementWords {
		if strings.Contains(lower, word) {
			return -5
		}
	}
	return 1
}

func clampHeat(value int) int {
	if value < minHeat {
		return minHeat
	}
	if value > maxHeat {
		return maxHeat
	}
	return value
}

func randFloat(temperature float64) float64 {
	if temperature <= 0 {
		return 0
	}
	return rand.Float64() * temperature
}

func newID() string {
	return fmt.Sprintf("msg-%d", time.Now().UnixNano())
}
