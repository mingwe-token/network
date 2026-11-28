package main

import (
"fmt"
"log"

"github.com/mingwe-token/network/internal/state"
"github.com/mingwe-token/network/internal/storage"
)

func main() {
db, err := storage.Open("data/node.db")
if err != nil {
log.Fatal(err)
}
defer db.Close()

chainState := state.New(db)
address := "mingwe1devwallet"

balance, err := chainState.GetBalance(address)
if err != nil {
log.Fatal(err)
}

nonce, err := chainState.GetNonce(address)
if err != nil {
log.Fatal(err)
}

fmt.Println("MINGWE Chain")
fmt.Println("Chain ID: mingwe-dev-1")
fmt.Println("Address:", address)
fmt.Println("Balance:", balance, "uMINGWE")
fmt.Println("Nonce:", nonce)
fmt.Println("State: loaded from database")
}
