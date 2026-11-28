package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mingwe-chain/mingwe/transaction"
	"github.com/mingwe-chain/mingwe/wallet"
)

type rpcEnvelope struct {
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

type queryResult struct {
	Response struct {
		Code  uint32 `json:"code"`
		Log   string `json:"log"`
		Value []byte `json:"value"`
	} `json:"response"`
}

type account struct {
	Balance uint64 `json:"balance"`
	Nonce   uint64 `json:"nonce"`
}

type txResult struct {
	Code uint32 `json:"code"`
	Log  string `json:"log"`
}

type broadcastResult struct {
	CheckTx   txResult `json:"check_tx"`
	TxResult  txResult `json:"tx_result"`
	DeliverTx txResult `json:"deliver_tx"`
	Hash      string   `json:"hash"`
	Height    string   `json:"height"`
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "transfer":
		err = transfer(os.Args[2:])
	case "account":
		err = showAccount(os.Args[2:])
	default:
		printUsage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  mingwe-tx account <ADDRESS> [RPC_URL]")
	fmt.Println("  mingwe-tx transfer <WALLET_FILE> <TO_ADDRESS> <AMOUNT_BASE_UNITS> <FEE_BASE_UNITS> [RPC_URL]")
}

func showAccount(args []string) error {
	if len(args) != 1 && len(args) != 2 {
		return errors.New("usage: mingwe-tx account <ADDRESS> [RPC_URL]")
	}
	baseURL := "http://127.0.0.1:26657"
	if len(args) == 2 {
		baseURL = strings.TrimRight(args[1], "/")
	}
	acct, err := queryAccount(context.Background(), baseURL, args[0])
	if err != nil {
		return err
	}
	fmt.Println("MINGWE account (CometBFT committed state)")
	fmt.Println("Address:", args[0])
	fmt.Println("Balance:", acct.Balance, "base units")
	fmt.Println("Nonce:", acct.Nonce)
	return nil
}

func transfer(args []string) error {
	if len(args) != 4 && len(args) != 5 {
		return errors.New("usage: mingwe-tx transfer <WALLET_FILE> <TO_ADDRESS> <AMOUNT_BASE_UNITS> <FEE_BASE_UNITS> [RPC_URL]")
	}
	walletFile, to, amountText, feeText := args[0], args[1], args[2], args[3]
	rpcURL := "http://127.0.0.1:26657"
	if len(args) == 5 {
		rpcURL = strings.TrimRight(args[4], "/")
	}
	if len(to) != 40 || strings.ToLower(to) != to {
		return errors.New("recipient must be a 40-character lowercase MINGWE address")
	}
	if _, err := hex.DecodeString(to); err != nil {
		return errors.New("recipient must be hexadecimal")
	}
	amount, err := strconv.ParseUint(amountText, 10, 64)
	if err != nil || amount == 0 {
		return errors.New("amount must be a positive integer in base units")
	}
	fee, err := strconv.ParseUint(feeText, 10, 64)
	if err != nil || fee == 0 {
		return errors.New("fee must be a positive integer in base units")
	}
	w, err := wallet.Load(walletFile)
	if err != nil {
		return fmt.Errorf("load wallet: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	acct, err := queryAccount(ctx, rpcURL, w.Address)
	if err != nil {
		return err
	}
	tx := transaction.Transaction{
		ChainID:  "mingwe-dev-1",
		To:       to,
		Amount:   amount,
		Nonce:    acct.Nonce,
		GasLimit: 1, // Current protocol prototype: gas metering is not implemented.
		Fee:      fee,
	}
	if err := tx.Sign(w.PrivateKey); err != nil {
		return fmt.Errorf("sign transaction: %w", err)
	}
	raw, err := json.Marshal(tx)
	if err != nil {
		return err
	}
	result, err := broadcastCommit(ctx, rpcURL, raw)
	if err != nil {
		return err
	}
	if result.CheckTx.Code != 0 {
		return fmt.Errorf("CometBFT CheckTx rejected transaction: %s", result.CheckTx.Log)
	}
	finalResult := result.TxResult
	if finalResult.Code == 0 && result.DeliverTx.Code != 0 {
		finalResult = result.DeliverTx
	}
	if finalResult.Code != 0 {
		return fmt.Errorf("MINGWE transaction execution failed: %s", finalResult.Log)
	}
	if result.Hash == "" || result.Height == "" {
		return errors.New("RPC did not confirm a committed transaction (missing hash/height)")
	}
	fmt.Println("MINGWE transaction broadcast and committed")
	fmt.Println("From:", w.Address)
	fmt.Println("To:", to)
	fmt.Println("Amount:", amount, "base units")
	fmt.Println("Fee:", fee, "base units")
	fmt.Println("Nonce:", acct.Nonce)
	fmt.Println("Tx hash:", result.Hash)
	fmt.Println("Block height:", result.Height)
	return nil
}

func queryAccount(ctx context.Context, baseURL, address string) (account, error) {
	var acct account
	pathJSON, _ := json.Marshal("/mingwe/account/" + address)
	query := url.Values{}
	query.Set("path", string(pathJSON))
	query.Set("data", "0x")
	query.Set("height", "0")
	query.Set("prove", "false")
	var result queryResult
	if err := rpcGet(ctx, baseURL+"/abci_query?"+query.Encode(), &result); err != nil {
		return acct, err
	}
	if result.Response.Code != 0 {
		return acct, fmt.Errorf("account query failed: %s", result.Response.Log)
	}
	if len(result.Response.Value) == 0 {
		return acct, errors.New("account query returned empty value")
	}
	if err := json.Unmarshal(result.Response.Value, &acct); err != nil {
		return acct, fmt.Errorf("decode account response: %w", err)
	}
	return acct, nil
}

func broadcastCommit(ctx context.Context, baseURL string, tx []byte) (broadcastResult, error) {
	var result broadcastResult
	query := url.Values{}
	query.Set("tx", "0x"+hex.EncodeToString(tx))
	if err := rpcGet(ctx, baseURL+"/broadcast_tx_commit?"+query.Encode(), &result); err != nil {
		return result, err
	}
	return result, nil
}

func rpcGet(ctx context.Context, endpoint string, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("CometBFT RPC request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("CometBFT RPC returned HTTP %s", resp.Status)
	}
	var envelope rpcEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("decode CometBFT RPC response: %w", err)
	}
	if len(envelope.Error) != 0 && string(envelope.Error) != "null" {
		return fmt.Errorf("CometBFT RPC error: %s", envelope.Error)
	}
	if err := json.Unmarshal(envelope.Result, result); err != nil {
		return fmt.Errorf("decode CometBFT result: %w", err)
	}
	return nil
}
