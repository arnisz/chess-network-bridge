// network/master.go
package network

import (
	"bufio"
	"fmt"
	"net"
	"sync"

	"chess-network-bridge/config"
	"chess-network-bridge/logger"
)

type Master struct {
	config      config.NetworkConfig
	logger      *logger.Logger
	listener    net.Listener
	conn        net.Conn
	moveHandler func(string)
	gameHandler func()
	running     bool
	mutex       sync.RWMutex
}

func NewMaster(cfg config.NetworkConfig, log *logger.Logger) (*Master, error) {
	return &Master{
		config:  cfg,
		logger:  log,
		running: false,
	}, nil
}

func (m *Master) Start() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.running {
		return nil
	}

	var err error
	m.listener, err = net.Listen("tcp", fmt.Sprintf(":%d", m.config.Port))
	if err != nil {
		return fmt.Errorf("Fehler beim Starten des TCP-Servers: %w", err)
	}

	m.running = true
	m.logger.Info("Master-Server lauscht auf Port %d", m.config.Port)

	go m.acceptConnections()
	return nil
}

func (m *Master) acceptConnections() {
	for m.running {
		conn, err := m.listener.Accept()
		if err != nil {
			if m.running {
				m.logger.Error("Fehler beim Akzeptieren der Verbindung: %v", err)
			}
			continue
		}

		m.logger.Info("Client verbunden: %s", conn.RemoteAddr())
		m.handleConnection(conn)
	}
}

func (m *Master) handleConnection(conn net.Conn) {
	m.mutex.Lock()
	if m.conn != nil {
		m.conn.Close()
	}
	m.conn = conn
	m.mutex.Unlock()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		data := scanner.Bytes()
		msg, err := MessageFromJSON(data)
		if err != nil {
			m.logger.Error("Fehler beim Parsen der Nachricht: %v", err)
			continue
		}

		m.handleMessage(msg)
	}

	if err := scanner.Err(); err != nil {
		m.logger.Error("Verbindungsfehler: %v", err)
	}

	m.logger.Info("Client getrennt: %s", conn.RemoteAddr())
}

func (m *Master) handleMessage(msg *Message) {
	switch msg.Type {
	case MsgTypeMove:
		if m.moveHandler != nil {
			if moveData, ok := msg.Data.(map[string]interface{}); ok {
				if move, ok := moveData["move"].(string); ok {
					m.moveHandler(move)
				}
			}
		}
	case MsgTypeNewGame:
		if m.gameHandler != nil {
			m.gameHandler()
		}
	case MsgTypePing:
		m.sendMessage(NewMessage(MsgTypePong, nil))
	}
}

func (m *Master) sendMessage(msg *Message) error {
	m.mutex.RLock()
	conn := m.conn
	m.mutex.RUnlock()

	if conn == nil {
		return fmt.Errorf("keine aktive Verbindung")
	}

	data, err := msg.ToJSON()
	if err != nil {
		return err
	}

	data = append(data, '\n')
	_, err = conn.Write(data)
	return err
}

func (m *Master) SendMove(move string, fen string) error {
	moveData := MoveData{Move: move, FEN: fen}
	return m.sendMessage(NewMessage(MsgTypeMove, moveData))
}

func (m *Master) SendNewGame() error {
	return m.sendMessage(NewMessage(MsgTypeNewGame, nil))
}

func (m *Master) SetMoveHandler(handler func(string)) {
	m.moveHandler = handler
}

func (m *Master) SetNewGameHandler(handler func()) {
	m.gameHandler = handler
}

func (m *Master) Stop() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.running = false

	if m.conn != nil {
		m.conn.Close()
		m.conn = nil
	}

	if m.listener != nil {
		m.listener.Close()
		m.listener = nil
	}

	m.logger.Info("Master-Server gestoppt")
}
