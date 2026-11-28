package state

import (
"encoding/binary"
"fmt"

"github.com/cockroachdb/pebble"
"github.com/mingwe-token/network/internal/storage"
)

type State struct {
db *storage.DB
}

func New(db *storage.DB) *State {
return &State{db: db}
}

func balanceKey(address string) []byte {
return []byte("state/balance/" + address)
}

func nonceKey(address string) []byte {
return []byte("state/nonce/" + address)
}

func encodeUint64(value uint64) []byte {
data := make([]byte, 8)
binary.BigEndian.PutUint64(data, value)
return data
}

func decodeUint64(data []byte) (uint64, error) {
if len(data) != 8 {
return 0, fmt.Errorf("invalid uint64 data length: %d", len(data))
}
return binary.BigEndian.Uint64(data), nil
}

func (s *State) GetBalance(address string) (uint64, error) {
data, err := s.db.Get(balanceKey(address))
if err == pebble.ErrNotFound {
return 0, nil
}
if err != nil {
return 0, err
}

return decodeUint64(data)
}

func (s *State) SetBalance(address string, amount uint64) error {
return s.db.Set(balanceKey(address), encodeUint64(amount))
}

func (s *State) GetNonce(address string) (uint64, error) {
data, err := s.db.Get(nonceKey(address))
if err == pebble.ErrNotFound {
return 0, nil
}
if err != nil {
return 0, err
}

return decodeUint64(data)
}

func (s *State) SetNonce(address string, nonce uint64) error {
return s.db.Set(nonceKey(address), encodeUint64(nonce))
}
