package main

import (
"fmt"
"log"

"github.com/mingwe-token/network/internal/storage"
)

func main() {
fmt.Println("MINGWE Chain")
fmt.Println("Native Coin: MINGWE")
fmt.Println("Chain ID: mingwe-dev-1")

db, err := storage.Open("data/node.db")
if err != nil {
log.Fatal("Database error:", err)
}
defer db.Close()

key := []byte("node/status")
value := []byte("initialized")

if err := db.Set(key, value); err != nil {
log.Fatal("Write error:", err)
}

stored, err := db.Get(key)
if err != nil {
log.Fatal("Read error:", err)
}

fmt.Println("Database: PebbleDB")
fmt.Println("Node status:", string(stored))
fmt.Println("Database path: data/node.db")
}
