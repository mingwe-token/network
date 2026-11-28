package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/cockroachdb/pebble"
	"github.com/mingwe-chain/mingwe/internal/api"
	"github.com/mingwe-chain/mingwe/internal/chain"
	"github.com/mingwe-chain/mingwe/internal/genesis"
	"github.com/mingwe-chain/mingwe/internal/node"
	"github.com/mingwe-chain/mingwe/internal/state"
	"github.com/mingwe-chain/mingwe/internal/storage"
)

func main() {
	config, err := genesis.Load("genesis.json")
	if err != nil {
		log.Fatalf("Load genesis: %v", err)
	}

	dataDir := os.Getenv("MINGWE_DATA_DIR")
	if strings.TrimSpace(dataDir) == "" {
		dataDir = "data"
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Create data directory: %v", err)
	}
	dbPath := filepath.Join(dataDir, "node.db")
	db, err := storage.Open(dbPath)
	if err != nil {
		log.Fatalf("Open database: %v", err)
	}
	defer db.Close()

	blockchain := chain.New(db, config.ChainID)

	height, err := blockchain.LastHeight()
	if errors.Is(err, pebble.ErrNotFound) {
		if err := genesis.Initialize(config, blockchain); err != nil {
			log.Fatalf("Initialize genesis: %v", err)
		}

		height = 1
		fmt.Println("Genesis initialized")
	} else if err != nil {
		log.Fatalf("Read chain height: %v", err)
	} else {
		fmt.Println("Genesis already initialized")
	}

	chainNode := node.New(blockchain, config.ChainID, state.New(db))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go chainNode.StartBlockProducer(ctx, 5*time.Second)

	apiServer := api.New(blockchain, chainNode, config.ChainID, state.New(db))

	serverPort := strings.TrimSpace(os.Getenv("SERVER_PORT"))
	if serverPort == "" {
		serverPort = "8081"
	}

	httpServer := &http.Server{
		Addr:              "0.0.0.0:" + serverPort,
		Handler:           apiServer.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		fmt.Printf("HTTP API listening on 0.0.0.0:%s\n", serverPort)

		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signalChannel)

	chainState := state.New(db)
	address := "mingwe1devwallet"

	balance, err := chainState.GetBalance(address)
	if err != nil {
		log.Fatalf("Read balance: %v", err)
	}

	nonce, err := chainState.GetNonce(address)
	if err != nil {
		log.Fatalf("Read nonce: %v", err)
	}

	fmt.Println()
	fmt.Println("MINGWE Chain")
	fmt.Println("Chain ID:", config.ChainID)
	fmt.Println("Block Height:", height)
	fmt.Println("Address:", address)
	fmt.Println("Balance:", balance, "uMINGWE")
	fmt.Println("Nonce:", nonce)
	fmt.Println("State: loaded from PebbleDB")
	fmt.Println("Block Producer: interval 5 seconds")
	fmt.Printf("API port: %s\n", serverPort)
	fmt.Println("Press Ctrl+C to stop")

	select {
	case sig := <-signalChannel:
		fmt.Println("Shutdown signal:", sig)

	case err := <-serverErrors:
		log.Printf("HTTP server error: %v", err)
	}

	cancel()

	shutdownContext, shutdownCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownContext); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
}
