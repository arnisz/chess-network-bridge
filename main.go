// main.go
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"chess-network-bridge/config"
	"chess-network-bridge/logger"
	"chess-network-bridge/uci"
)

func main() {
	// Konfiguration laden
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fehler beim Laden der Konfiguration: %v\n", err)
		os.Exit(1)
	}

	// Logger initialisieren
	log := logger.New(cfg.Logging)

	// UCI Engine erstellen
	engine, err := uci.NewEngine(cfg, log)
	if err != nil {
		log.Error("Fehler beim Erstellen der UCI Engine: %v", err)
		os.Exit(1)
	}

	// Graceful Shutdown Handler
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Info("Shutdown signal empfangen")
		cancel()
		engine.Stop()
	}()

	// UCI Engine starten
	log.Info("UCI Chess Network Bridge gestartet")
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		default:
			command := scanner.Text()
			if command == "quit" {
				engine.Stop()
				return
			}
			engine.ProcessCommand(command)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Error("Fehler beim Lesen der Eingabe: %v", err)
	}
}
