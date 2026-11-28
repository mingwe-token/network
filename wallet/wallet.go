package wallet

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mingwe-chain/mingwe/transaction"
)

type Wallet struct {
	PrivateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
	Address    string
}

type walletFile struct {
	PrivateKey []byte `json:"private_key"`
	PublicKey  []byte `json:"public_key"`
	Address    string `json:"address"`
}

func Create(path string) (*Wallet, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}

	w := &Wallet{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Address:    transaction.Address(publicKey),
	}

	if err := w.Save(path); err != nil {
		return nil, err
	}

	return w, nil
}

func Load(path string) (*Wallet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read wallet: %w", err)
	}

	var file walletFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("decode wallet: %w", err)
	}

	if len(file.PrivateKey) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid private key")
	}

	if len(file.PublicKey) != ed25519.PublicKeySize {
		return nil, errors.New("invalid public key")
	}

	privateKey := ed25519.PrivateKey(file.PrivateKey)
	publicKey := ed25519.PublicKey(file.PublicKey)

	derivedPublicKey := privateKey.Public().(ed25519.PublicKey)
	if !derivedPublicKey.Equal(publicKey) {
		return nil, errors.New("private and public key do not match")
	}

	expectedAddress := transaction.Address(publicKey)
	if file.Address != expectedAddress {
		return nil, errors.New("wallet address does not match public key")
	}

	return &Wallet{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Address:    file.Address,
	}, nil
}

func (w *Wallet) Save(path string) error {
	if w == nil {
		return errors.New("wallet is nil")
	}

	if len(w.PrivateKey) != ed25519.PrivateKeySize {
		return errors.New("invalid private key")
	}

	if len(w.PublicKey) != ed25519.PublicKeySize {
		return errors.New("invalid public key")
	}

	if w.Address != transaction.Address(w.PublicKey) {
		return errors.New("invalid wallet address")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create wallet directory: %w", err)
	}

	file := walletFile{
		PrivateKey: []byte(w.PrivateKey),
		PublicKey:  []byte(w.PublicKey),
		Address:    w.Address,
	}

	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("encode wallet: %w", err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create wallet file: %w", err)
	}

	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return fmt.Errorf("write wallet: %w", err)
	}

	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("close wallet file: %w", err)
	}

	return nil
}
