package node

import (
"errors"
"fmt"
"sync"
"time"

"github.com/mingwe-chain/mingwe/internal/chain"
"github.com/mingwe-chain/mingwe/internal/mempool"
"github.com/mingwe-chain/mingwe/internal/state"
"github.com/mingwe-chain/mingwe/internal/transaction"
)

var ErrEmptyMempool = errors.New("mempool is empty")

type Node struct {
chain   *chain.Chain
pool    *mempool.Pool
state   *state.State
chainID string
mu      sync.Mutex
}

func New(blockchain *chain.Chain, chainID string, accountState *state.State) *Node {
return &Node{
chain:   blockchain,
pool:    mempool.New(chainID, 10000),
state:   accountState,
chainID: chainID,
}
}

func (n *Node) SubmitTransaction(tx transaction.Transaction) error {
n.mu.Lock()
defer n.mu.Unlock()

pending := n.pool.Pending(0)
txs := append(pending, tx)

balances := make(map[string]uint64)
nonces := make(map[string]uint64)

loadBalance := func(address string) (uint64, error) {
if value, ok := balances[address]; ok {
return value, nil
}

value, err := n.state.GetBalance(address)
if err != nil {
return 0, err
}

balances[address] = value
return value, nil
}

loadNonce := func(address string) (uint64, error) {
if value, ok := nonces[address]; ok {
return value, nil
}

value, err := n.state.GetNonce(address)
if err != nil {
return 0, err
}

nonces[address] = value
return value, nil
}

for _, item := range txs {
if err := item.ValidateBasic(n.chainID); err != nil {
return err
}

if !item.VerifySender() {
return mempool.ErrInvalidTransaction
}

if item.Sender == item.Recipient {
return fmt.Errorf("sender and recipient must be different")
}

if item.Amount == 0 {
return fmt.Errorf("amount must be greater than zero")
}

senderBalance, err := loadBalance(item.Sender)
if err != nil {
return err
}

senderNonce, err := loadNonce(item.Sender)
if err != nil {
return err
}

if item.Nonce != senderNonce {
return fmt.Errorf(
"invalid nonce for %s: expected %d, got %d",
item.Sender,
senderNonce,
item.Nonce,
)
}

if senderBalance < item.Amount {
return fmt.Errorf("insufficient balance")
}

recipientBalance, err := loadBalance(item.Recipient)
if err != nil {
return err
}

if recipientBalance > ^uint64(0)-item.Amount {
return fmt.Errorf("recipient balance overflow")
}

if senderNonce == ^uint64(0) {
return fmt.Errorf("nonce overflow")
}

balances[item.Sender] = senderBalance - item.Amount
balances[item.Recipient] = recipientBalance + item.Amount
nonces[item.Sender] = senderNonce + 1
}

return n.pool.Add(tx)
}

func (n *Node) PendingTransactions(limit int) []transaction.Transaction {
return n.pool.Pending(limit)
}

func (n *Node) ProduceBlock() error {
n.mu.Lock()
defer n.mu.Unlock()

txs := n.pool.Pending(1000)
if len(txs) == 0 {
return ErrEmptyMempool
}

_, err := n.chain.ProduceBlock(txs, time.Now().Unix())
if err != nil {
return err
}

n.pool.RemoveIncluded(txs)
return nil
}

func (n *Node) MempoolSize() int {
return n.pool.Size()
}
