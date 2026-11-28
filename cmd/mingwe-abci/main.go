package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	abciServer "github.com/cometbft/cometbft/abci/server"
	"github.com/mingwe-chain/mingwe/abciapp"
)

func main() {
	dataDir := flag.String("data-dir", "data/comet-state", "dedicated MINGWE ABCI state directory")
	genesisPath := flag.String("genesis", "config/genesis.json", "MINGWE application genesis configuration")
	address := flag.String("listen", "tcp://127.0.0.1:26658", "ABCI listen address (keep private to the local host)")
	flag.Parse()

	app, err := abciapp.New(*dataDir, *genesisPath)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	server := abciServer.NewSocketServer(*address, app)
	if err := server.Start(); err != nil {
		log.Fatalf("start ABCI server: %v", err)
	}
	defer server.Stop()
	log.Printf("MINGWE ABCI server listening on %s", *address)
	log.Printf("Application state: %s", *dataDir)
	log.Printf("Genesis config: %s", *genesisPath)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	fmt.Println("Stopping MINGWE ABCI server...")
}
