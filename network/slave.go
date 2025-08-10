// network/slave.go
package network

import (
	"bufio"
	"fmt"
	"net"
	"time"

	"chess-network-bridge/config"
	"chess-network-bridge/logger"
)

type Slave struct {
	config      config.NetworkConfig
	logger      *logger.Logger
	conn        net.Conn
	moveHandler func(string)
	gameHandler func()
	running     bool
}

func NewSlave(cfg config.NetworkConfig, log *logger.Logger) (*Slave, error) {
	return &Slave{
		config:  cfg,
		logger:  log,
		running: false,
	}, nil
}

func (s *Slave) Start() error {
	if s.running {
		return nil
	}

	s.running = true
	go s.connectLoop()
	return nil
}

func (s *Slave) connectLoop() {
	for s.running {
		if err := s.connect(); err != nil {
			s.logger.Error("Verbindungsfehler: %v", err)
			if s.running {
				s.logger.Info("Retry in %d Sekunden...", s.config.ReconnectInterval)
				time.Sleep(time.Duration(s.config.ReconnectInterval) * time.Second)
			}
		}
	}
}

func (s *Slave) connect() error {
	address := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	s.logger.Info("Verbinde zu Master: %s", address)

	conn, err := net.DialTimeout("tcp", address, time.Duration(s.config.Timeout)*time.Second)
	if err != nil {
		return fmt.Errorf("Verbindung fehlgeschlagen: %w", err)
	}

	s.conn = conn
	s.logger.Info("Erfolgreich mit Master verbunden")

	// Ping senden
	s.sendMessage(NewMessage(MsgTypePing, nil))

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() && s.running {
		data := scanner.Bytes()
		msg, err := MessageFromJSON(data)
		if err != nil {
			s.logger.Error("Fehler beim Parsen der Nachricht: %v", err)
			continue
		}

		s.handleMessage(msg)
	}

	if err := scanner.Err(); err != nil && s.running {
		return fmt.Errorf("Verbindungsfehler: %w", err)
	}

	if s.conn != nil {
		s.conn.Close()
		s.conn = nil
	}

	return nil
}

func (s *Slave) handleMessage(msg *Message) {
	switch msg.Type {
	case MsgTypeMove:
		if s.moveHandler != nil {
			if moveData, ok := msg.Data.(map[string]interface{}); ok {
				if move, ok := moveData["move"].(string); ok {
					s.moveHandler(move)
				}
			}
		}
	case MsgTypeNewGame:
		if s.gameHandler != nil {
			s.gameHandler()
		}
	case MsgTypePing:
		s.sendMessage(NewMessage(MsgTypePong, nil))
	case MsgTypePong:
		s.logger.Debug("Pong empfangen")
	}
}

func (s *Slave) sendMessage(msg *Message) error {
	if s.conn == nil {
		return fmt.Errorf("keine aktive Verbindung")
	}

	data, err := msg.ToJSON()
	if err != nil {
		return err
	}

	data = append(data, '\n')
	_, err = s.conn.Write(data)
	return err
}

func (s *Slave) SendMove(move string, fen string) error {
	moveData := MoveData{Move: move, FEN: fen}
	return s.sendMessage(NewMessage(MsgTypeMove, moveData))
}

func (s *Slave) SendNewGame() error {
	return s.sendMessage(NewMessage(MsgTypeNewGame, nil))
}

func (s *Slave) SetMoveHandler(handler func(string)) {
	s.moveHandler = handler
}

func (s *Slave) SetNewGameHandler(handler func()) {
	s.gameHandler = handler
}

func (s *Slave) Stop() {
	s.running = false
	if s.conn != nil {
		s.conn.Close()
		s.conn = nil
	}
	s.logger.Info("Slave-Client gestoppt")
}
