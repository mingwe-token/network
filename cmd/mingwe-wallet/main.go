package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/mingwe-chain/mingwe/internal/transaction"
)

type WalletFile struct {
	Address    string `json:"address"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"`
}

func addressFromPublicKey(publicKey []byte) string {
	hash := sha256.Sum256(publicKey)
	return "mingwe1" + hex.EncodeToString(hash[:20])
}

func saveWallet(path string, wallet WalletFile) error {
	data, err := json.MarshalIndent(wallet, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func loadWallet(path string) (WalletFile, ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return WalletFile{}, nil, err
	}

	var wallet WalletFile
	if err := json.Unmarshal(data, &wallet); err != nil {
		return WalletFile{}, nil, err
	}

	privateBytes, err := base64.StdEncoding.DecodeString(wallet.PrivateKey)
	if err != nil {
		return WalletFile{}, nil, err
	}

	if len(privateBytes) != ed25519.PrivateKeySize {
		return WalletFile{}, nil, errors.New("invalid private key length")
	}

	privateKey := ed25519.PrivateKey(privateBytes)
	publicKey := privateKey.Public().(ed25519.PublicKey)

	if addressFromPublicKey(publicKey) != wallet.Address {
		return WalletFile{}, nil, errors.New("wallet address does not match private key")
	}

	return wallet, privateKey, nil
}

func generateWallet(path string) error {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}

	wallet := WalletFile{
		Address:    addressFromPublicKey(publicKey),
		PublicKey:  base64.StdEncoding.EncodeToString(publicKey),
		PrivateKey: base64.StdEncoding.EncodeToString(privateKey),
	}

	if err := saveWallet(path, wallet); err != nil {
		return err
	}

	fmt.Println("Wallet created")
	fmt.Println("Address:", wallet.Address)
	fmt.Println("File:", path)
	fmt.Println("Keep the private key secret.")

	return nil
}

func createSignedTransaction(
	walletPath string,
	chainID string,
	recipient string,
	amount uint64,
	nonce uint64,
) (transaction.Transaction, error) {
	wallet, privateKey, err := loadWallet(walletPath)
	if err != nil {
		return transaction.Transaction{}, err
	}

	tx := transaction.Transaction{
		ChainID:   chainID,
		Sender:    wallet.Address,
		Recipient: recipient,
		Amount:    amount,
		Nonce:     nonce,
	}

	if err := tx.Sign(privateKey); err != nil {
		return transaction.Transaction{}, err
	}

	return tx, nil
}

func signTransaction(args []string) error {
	if len(args) != 6 {
		return errors.New("usage: sign <wallet.json> <chain-id> <recipient> <amount> <nonce>")
	}

	amount, err := strconv.ParseUint(args[4], 10, 64)
	if err != nil {
		return errors.New("invalid amount")
	}

	nonce, err := strconv.ParseUint(args[5], 10, 64)
	if err != nil {
		return errors.New("invalid nonce")
	}

	tx, err := createSignedTransaction(
		args[1],
		args[2],
		args[3],
		amount,
		nonce,
	)
	if err != nil {
		return err
	}

	output, err := json.MarshalIndent(tx, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(output))
	return nil
}

func sendTransaction(args []string) error {
	if len(args) != 6 && len(args) != 7 {
		return errors.New(
			"usage: send <wallet.json> <chain-id> <recipient> <amount> <nonce> [api-url]",
		)
	}

	amount, err := strconv.ParseUint(args[4], 10, 64)
	if err != nil {
		return errors.New("invalid amount")
	}

	nonce, err := strconv.ParseUint(args[5], 10, 64)
	if err != nil {
		return errors.New("invalid nonce")
	}

	tx, err := createSignedTransaction(
		args[1],
		args[2],
		args[3],
		amount,
		nonce,
	)
	if err != nil {
		return err
	}

	endpoint := "http://localhost:8081/tx"
	if len(args) == 7 {
		endpoint = args[6]
	}

	payload, err := json.Marshal(tx)
	if err != nil {
		return err
	}

	request, err := http.NewRequest(
		http.MethodPost,
		endpoint,
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("send transaction: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 64*1024))
	if err != nil {
		return err
	}

	fmt.Println("HTTP Status:", response.Status)
	fmt.Println(string(body))

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return errors.New("node rejected transaction request")
	}

	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("MINGWE Wallet CLI")
		fmt.Println("  generate <wallet.json>")
		fmt.Println("  sign <wallet.json> <chain-id> <recipient> <amount> <nonce>")
		fmt.Println("  send <wallet.json> <chain-id> <recipient> <amount> <nonce> [api-url]")
		os.Exit(1)
	}

	var err error

	switch os.Args[1] {
	case "generate":
		if len(os.Args) != 3 {
			err = errors.New("usage: generate <wallet.json>")
		} else {
			err = generateWallet(os.Args[2])
		}

	case "sign":
		err = signTransaction(os.Args[1:])

	case "send":
		err = sendTransaction(os.Args[1:])

	default:
		err = errors.New("unknown command")
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
