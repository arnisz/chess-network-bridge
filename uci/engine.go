// uci/engine.go
package uci

import (
	"fmt"
	"strings"
	"sync"

	"chess-network-bridge/config"
	"chess-network-bridge/game"
	"chess-network-bridge/logger"
	"chess-network-bridge/network"
)

type Engine struct {
	config    *config.Config
	logger    *logger.Logger
	gameState *game.State
	network   network.NetworkHandler
	mutex     sync.RWMutex
	isReady   bool
	searching bool
	stopChan  chan bool
}

func NewEngine(cfg *config.Config, log *logger.Logger) (*Engine, error) {
	engine := &Engine{
		config:    cfg,
		logger:    log,
		gameState: game.NewState(),
		isReady:   false,
		searching: false,
		stopChan:  make(chan bool, 1),
	}

	// Netzwerk-Handler erstellen
	var netHandler network.NetworkHandler
	var err error

	if cfg.Network.Mode == "master" {
		netHandler, err = network.NewMaster(cfg.Network, log)
	} else {
		netHandler, err = network.NewSlave(cfg.Network, log)
	}

	if err != nil {
		return nil, fmt.Errorf("Fehler beim Erstellen des Netzwerk-Handlers: %w", err)
	}

	engine.network = netHandler

	// Nachrichten-Handler registrieren
	netHandler.SetMoveHandler(engine.handleRemoteMove)
	netHandler.SetNewGameHandler(engine.handleRemoteNewGame)

	return engine, nil
}

func (e *Engine) ProcessCommand(command string) {
	e.logger.Debug("UCI-Kommando empfangen: %s", command)

	parts := strings.Fields(command)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "uci":
		e.handleUCI()
	case "isready":
		e.handleIsReady()
	case "ucinewgame":
		e.handleNewGame()
	case "position":
		e.handlePosition(parts[1:])
	case "go":
		e.handleGo(parts[1:])
	case "stop":
		e.handleStop()
	case "quit":
		e.handleQuit()
	default:
		e.logger.Debug("Unbekanntes UCI-Kommando: %s", parts[0])
	}
}

func (e *Engine) handleUCI() {
	fmt.Printf("id name %s\n", e.config.Engine.Name)
	fmt.Printf("id author %s\n", e.config.Engine.Author)
	fmt.Println("uciok")
}

func (e *Engine) handleIsReady() {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	if !e.isReady {
		// Netzwerkverbindung initialisieren
		go func() {
			if err := e.network.Start(); err != nil {
				e.logger.Error("Fehler beim Starten der Netzwerkverbindung: %v", err)
			} else {
				e.mutex.Lock()
				e.isReady = true
				e.mutex.Unlock()
				e.logger.Info("Netzwerkverbindung erfolgreich hergestellt")
			}
		}()
	}

	fmt.Println("readyok")
}

func (e *Engine) handleNewGame() {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.gameState.Reset()
	e.logger.Info("Neues Spiel gestartet")

	// Remote-Spieler benachrichtigen
	if e.network != nil {
		e.network.SendNewGame()
	}
}

func (e *Engine) handlePosition(args []string) {
	if len(args) == 0 {
		return
	}

	e.mutex.Lock()
	defer e.mutex.Unlock()

	if args[0] == "startpos" {
		e.gameState.SetStartPosition()
		e.logger.Debug("Position auf Startposition gesetzt")

		// Züge verarbeiten
		if len(args) >= 3 && args[1] == "moves" {
			for _, move := range args[2:] {
				e.gameState.MakeMove(move)
				e.logger.Debug("Zug hinzugefügt: %s", move)
			}
		}
	} else if args[0] == "fen" && len(args) >= 7 {
		// FEN-Position setzen
		fen := strings.Join(args[1:7], " ")
		e.gameState.SetFEN(fen)
		e.logger.Debug("Position aus FEN gesetzt: %s", fen)

		// Züge verarbeiten
		if len(args) >= 9 && args[7] == "moves" {
			for _, move := range args[8:] {
				e.gameState.MakeMove(move)
				e.logger.Debug("Zug hinzugefügt: %s", move)
			}
		}
	}
}

func (e *Engine) handleGo(args []string) {
	e.mutex.Lock()
	if e.searching {
		e.mutex.Unlock()
		return
	}
	e.searching = true
	e.mutex.Unlock()

	e.logger.Debug("Suche nach Zug gestartet")

	// In einem separaten Goroutine auf Remote-Zug warten
	go func() {
		defer func() {
			e.mutex.Lock()
			e.searching = false
			e.mutex.Unlock()
		}()

		// Warten auf Remote-Zug oder Stop-Signal
		select {
		case <-e.stopChan:
			e.logger.Debug("Suche gestoppt")
			return
		case move := <-e.gameState.WaitForMove():
			if move != "" {
				fmt.Printf("bestmove %s\n", move)
				e.logger.Debug("Bester Zug gesendet: %s", move)
			}
		}
	}()
}

func (e *Engine) handleStop() {
	e.mutex.Lock()
	if e.searching {
		e.stopChan <- true
		e.searching = false
	}
	e.mutex.Unlock()
	e.logger.Debug("Stop-Kommando verarbeitet")
}

func (e *Engine) handleQuit() {
	e.logger.Info("Quit-Kommando empfangen")
	e.Stop()
}

func (e *Engine) Stop() {
	if e.network != nil {
		e.network.Stop()
	}
	e.logger.Close()
}

func (e *Engine) handleRemoteMove(move string) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.logger.Debug("Remote-Zug empfangen: %s", move)
	e.gameState.SetRemoteMove(move)
}

func (e *Engine) handleRemoteNewGame() {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.logger.Info("Remote-Neues-Spiel empfangen")
	e.gameState.Reset()
}
