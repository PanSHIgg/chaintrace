package rpcpool

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/metrics"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
)

var (
	ErrNoHealthyEndpoint = errors.New("no healthy RPC endpoint available")
	ErrRangeTooLarge     = errors.New("rpc log range too large or timed out")
)

type jsonRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type endpointState struct {
	url            string
	weight         int
	limiter        *rate.Limiter
	mu             sync.Mutex
	consecutiveErr int
	cooldownUntil  time.Time
}

func (e *endpointState) isAvailable(now time.Time) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return now.After(e.cooldownUntil)
}

func (e *endpointState) recordSuccess() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.consecutiveErr = 0
	e.cooldownUntil = time.Time{}
}

func (e *endpointState) recordFailure(now time.Time, rateLimited bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.consecutiveErr++
	backoff := 10 * time.Second
	if rateLimited {
		backoff = 30 * time.Second
	}
	for i := 1; i < e.consecutiveErr && backoff < 5*time.Minute; i++ {
		backoff *= 2
	}
	if backoff > 5*time.Minute {
		backoff = 5 * time.Minute
	}
	e.cooldownUntil = now.Add(backoff)
}

// Pool manages multiple public RPC endpoints for a single EVM chain with
// per-endpoint rate limiting, exponential circuit breaking, and adaptive getLogs range.
type Pool struct {
	chainID   uint64
	chainName string
	client    *http.Client
	endpoints []*endpointState
	rr        atomic.Uint64
	reqID     atomic.Int64

	rangeMu         sync.Mutex
	currentLogRange uint64
	minLogRange     uint64
	maxLogRange     uint64
	rangeSuccessCnt int
}

func NewPool(cfg config.ChainConfig) (*Pool, error) {
	if len(cfg.RPCEndpoints) == 0 {
		return nil, fmt.Errorf("chain %s has no rpc_endpoints", cfg.Name)
	}
	eps := make([]*endpointState, 0, len(cfg.RPCEndpoints))
	for _, ep := range cfg.RPCEndpoints {
		qps := ep.QPS
		if qps <= 0 {
			qps = 3
		}
		burst := int(qps)
		if burst < 2 {
			burst = 2
		}
		eps = append(eps, &endpointState{
			url:     ep.URL,
			weight:  ep.Weight,
			limiter: rate.NewLimiter(rate.Limit(qps), burst),
		})
	}
	minRange := cfg.Sync.MinLogRange
	if minRange == 0 {
		minRange = 1
	}
	maxRange := cfg.Sync.MaxLogRange
	if maxRange < minRange {
		maxRange = minRange
	}
	p := &Pool{
		chainID:         cfg.ChainID,
		chainName:       cfg.Name,
		client:          &http.Client{Timeout: 20 * time.Second},
		endpoints:       eps,
		currentLogRange: maxRange,
		minLogRange:     minRange,
		maxLogRange:     maxRange,
	}
	metrics.AdaptiveLogRange.WithLabelValues(cfg.Name).Set(float64(maxRange))
	return p, nil
}

func (p *Pool) CurrentLogRange() uint64 {
	p.rangeMu.Lock()
	defer p.rangeMu.Unlock()
	return p.currentLogRange
}

func (p *Pool) shrinkLogRange() uint64 {
	p.rangeMu.Lock()
	defer p.rangeMu.Unlock()
	p.rangeSuccessCnt = 0
	if p.currentLogRange > p.minLogRange {
		p.currentLogRange /= 2
		if p.currentLogRange < p.minLogRange {
			p.currentLogRange = p.minLogRange
		}
	}
	metrics.AdaptiveLogRange.WithLabelValues(p.chainName).Set(float64(p.currentLogRange))
	return p.currentLogRange
}

func (p *Pool) growLogRange() {
	p.rangeMu.Lock()
	defer p.rangeMu.Unlock()
	p.rangeSuccessCnt++
	if p.rangeSuccessCnt >= 5 && p.currentLogRange < p.maxLogRange {
		p.rangeSuccessCnt = 0
		next := p.currentLogRange + max(1, p.currentLogRange/2)
		if next > p.maxLogRange {
			next = p.maxLogRange
		}
		p.currentLogRange = next
		metrics.AdaptiveLogRange.WithLabelValues(p.chainName).Set(float64(p.currentLogRange))
	}
}

func (p *Pool) pickEndpoint() *endpointState {
	now := time.Now()
	n := uint64(len(p.endpoints))
	start := p.rr.Add(1)
	for i := uint64(0); i < n; i++ {
		ep := p.endpoints[(start+i)%n]
		if ep.isAvailable(now) {
			return ep
		}
	}
	// All endpoints in cooldown; pick the one with earliest cooldown expiry.
	best := p.endpoints[0]
	for _, ep := range p.endpoints[1:] {
		ep.mu.Lock()
		best.mu.Lock()
		if ep.cooldownUntil.Before(best.cooldownUntil) {
			best.mu.Unlock()
			best = ep
		} else {
			best.mu.Unlock()
		}
		ep.mu.Unlock()
	}
	return best
}

func (p *Pool) Call(ctx context.Context, method string, params any, out any) error {
	var lastErr error
	attempts := len(p.endpoints)
	if attempts < 2 {
		attempts = 2
	}
	for i := 0; i < attempts; i++ {
		ep := p.pickEndpoint()
		if err := ep.limiter.Wait(ctx); err != nil {
			return err
		}

		start := time.Now()
		res, rateLimited, rangeErr, err := p.doCall(ctx, ep.url, method, params)
		metrics.RPCLatencySeconds.WithLabelValues(p.chainName, method).Observe(time.Since(start).Seconds())

		if err == nil {
			ep.recordSuccess()
			metrics.RPCRequestsTotal.WithLabelValues(p.chainName, method, "ok").Inc()
			if out != nil && len(res) > 0 && string(res) != "null" {
				if uerr := json.Unmarshal(res, out); uerr != nil {
					return fmt.Errorf("unmarshal %s result: %w", method, uerr)
				}
			}
			return nil
		}

		if rangeErr {
			metrics.RPCRequestsTotal.WithLabelValues(p.chainName, method, "range_error").Inc()
			return ErrRangeTooLarge
		}

		ep.recordFailure(time.Now(), rateLimited)
		status := "error"
		if rateLimited {
			status = "rate_limited"
		}
		metrics.RPCRequestsTotal.WithLabelValues(p.chainName, method, status).Inc()
		lastErr = err
	}
	if lastErr == nil {
		return ErrNoHealthyEndpoint
	}
	return fmt.Errorf("all rpc endpoints failed for %s: %w", method, lastErr)
}

func (p *Pool) doCall(ctx context.Context, url, method string, params any) (json.RawMessage, bool, bool, error) {
	payload := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      p.reqID.Add(1),
		Method:  method,
		Params:  params,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, false, false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, false, false, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, false, false, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, false, false, err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, true, false, fmt.Errorf("http 429 from %s", url)
	}
	if resp.StatusCode >= 500 {
		return nil, false, false, fmt.Errorf("http %d from %s", resp.StatusCode, url)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, false, fmt.Errorf("http %d from %s: %s", resp.StatusCode, url, truncate(string(respBytes), 200))
	}

	var rpcResp jsonRPCResponse
	if err := json.Unmarshal(respBytes, &rpcResp); err != nil {
		return nil, false, false, fmt.Errorf("decode rpc response from %s: %w", url, err)
	}
	if rpcResp.Error != nil {
		msg := strings.ToLower(rpcResp.Error.Message)
		if isRangeLimitError(msg, rpcResp.Error.Code) {
			return nil, false, true, fmt.Errorf("rpc range error (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
		}
		rateLimited := strings.Contains(msg, "rate limit") || strings.Contains(msg, "too many requests") || rpcResp.Error.Code == -32005
		return nil, rateLimited, false, fmt.Errorf("rpc error (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	return rpcResp.Result, false, false, nil
}

func isRangeLimitError(msg string, code int) bool {
	if code == -32005 && (strings.Contains(msg, "10000") || strings.Contains(msg, "range")) {
		return true
	}
	keywords := []string{
		"block range",
		"more than 10000",
		"query returned more than",
		"exceed maximum block range",
		"response size exceeded",
		"too large",
		"log response size",
	}
	for _, kw := range keywords {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	return false
}

// BlockNumber returns the latest block number on the chain.
func (p *Pool) BlockNumber(ctx context.Context) (uint64, error) {
	var hexNum string
	if err := p.Call(ctx, "eth_blockNumber", []any{}, &hexNum); err != nil {
		return 0, err
	}
	return ParseHexUint64(hexNum)
}

// BlockNumberByTag returns the block number for a tag such as "finalized", "safe", or "latest".
func (p *Pool) BlockNumberByTag(ctx context.Context, tag string) (uint64, error) {
	var blk struct {
		Number string `json:"number"`
	}
	if err := p.Call(ctx, "eth_getBlockByNumber", []any{tag, false}, &blk); err != nil {
		return 0, err
	}
	if blk.Number == "" {
		return 0, fmt.Errorf("block tag %s returned empty number", tag)
	}
	return ParseHexUint64(blk.Number)
}

type rpcBlock struct {
	Number       string            `json:"number"`
	Hash         string            `json:"hash"`
	ParentHash   string            `json:"parentHash"`
	Timestamp    string            `json:"timestamp"`
	Transactions []json.RawMessage `json:"transactions"`
}

type rpcTx struct {
	Hash             string `json:"hash"`
	From             string `json:"from"`
	To               string `json:"to"`
	Value            string `json:"value"`
	Type             string `json:"type"`
	Input            string `json:"input"`
	TransactionIndex string `json:"transactionIndex"`
}

type rpcLog struct {
	Address          string   `json:"address"`
	Topics           []string `json:"topics"`
	Data             string   `json:"data"`
	BlockNumber      string   `json:"blockNumber"`
	BlockHash        string   `json:"blockHash"`
	TransactionHash  string   `json:"transactionHash"`
	TransactionIndex string   `json:"transactionIndex"`
	LogIndex         string   `json:"logIndex"`
	Removed          bool     `json:"removed"`
}

// GetBlockByNumber fetches a block (optionally with full transactions) without strict go-ethereum
// tx-type unmarshaling so L2 tx types (OP Stack 0x7E, Arbitrum 0x64-0x6A) always decode cleanly.
func (p *Pool) GetBlockByNumber(ctx context.Context, number uint64, fullTxs bool) (*model.RawBlock, error) {
	var rb rpcBlock
	if err := p.Call(ctx, "eth_getBlockByNumber", []any{FormatHexUint64(number), fullTxs}, &rb); err != nil {
		return nil, err
	}
	if rb.Hash == "" {
		return nil, fmt.Errorf("block %d not found on chain %s", number, p.chainName)
	}
	num, err := ParseHexUint64(rb.Number)
	if err != nil {
		return nil, err
	}
	ts, err := ParseHexUint64(rb.Timestamp)
	if err != nil {
		return nil, err
	}
	block := &model.RawBlock{
		Header: model.BlockHeader{
			ChainID:    p.chainID,
			Number:     num,
			Hash:       strings.ToLower(rb.Hash),
			ParentHash: strings.ToLower(rb.ParentHash),
			Timestamp:  time.Unix(int64(ts), 0).UTC(),
		},
	}
	if fullTxs && len(rb.Transactions) > 0 {
		block.Txs = make([]model.RawTx, 0, len(rb.Transactions))
		for _, rawTx := range rb.Transactions {
			var tx rpcTx
			if err := json.Unmarshal(rawTx, &tx); err != nil {
				return nil, fmt.Errorf("unmarshal transaction in block %d: %w", num, err)
			}
			val := ParseHexBigInt(tx.Value)
			txType, _ := ParseHexUint64(tx.Type)
			txIdx, _ := ParseHexUint64(tx.TransactionIndex)
			block.Txs = append(block.Txs, model.RawTx{
				Hash:     strings.ToLower(tx.Hash),
				From:     model.NormalizeAddr(tx.From),
				To:       model.NormalizeAddr(tx.To),
				Value:    val,
				Type:     uint8(txType),
				Input:    tx.Input,
				TxIndex:  uint32(txIdx),
				BlockNum: num,
			})
		}
	}
	return block, nil
}

// GetLogsAdaptive fetches logs over [fromBlock, toBlock] filtered by topics[0],
// automatically halving the block range when public RPCs reject large ranges,
// and falling back to eth_getBlockReceipts when public RPCs forbid address-less eth_getLogs.
func (p *Pool) GetLogsAdaptive(ctx context.Context, fromBlock, toBlock uint64, topic0List []string) ([]model.RawLog, error) {
	if fromBlock > toBlock {
		return nil, nil
	}
	var allLogs []model.RawLog
	cur := fromBlock
	for cur <= toBlock {
		step := p.CurrentLogRange()
		end := cur + step - 1
		if end > toBlock {
			end = toBlock
		}
		logs, err := p.getLogsRange(ctx, cur, end, topic0List)
		if errors.Is(err, ErrRangeTooLarge) {
			if cur == end {
				receiptLogs, rerr := p.getLogsViaBlockReceipts(ctx, cur, end, topic0List)
				if rerr != nil {
					return nil, fmt.Errorf("single block %d exceeded rpc log limit and receipts fallback failed: %w", cur, rerr)
				}
				allLogs = append(allLogs, receiptLogs...)
				cur = end + 1
				continue
			}
			p.shrinkLogRange()
			continue
		}
		if err != nil {
			// Fallback to eth_getBlockReceipts per block (works on PublicNode/dRPC/Base when address-less eth_getLogs is restricted).
			receiptLogs, rerr := p.getLogsViaBlockReceipts(ctx, cur, end, topic0List)
			if rerr != nil {
				return nil, fmt.Errorf("eth_getLogs (%v) and eth_getBlockReceipts fallback (%w) both failed", err, rerr)
			}
			allLogs = append(allLogs, receiptLogs...)
			cur = end + 1
			continue
		}
		p.growLogRange()
		allLogs = append(allLogs, logs...)
		cur = end + 1
	}
	return allLogs, nil
}

type rpcReceipt struct {
	TransactionHash   string   `json:"transactionHash"`
	TransactionIndex  string   `json:"transactionIndex"`
	BlockHash         string   `json:"blockHash"`
	BlockNumber       string   `json:"blockNumber"`
	From              string   `json:"from"`
	To                string   `json:"to"`
	ContractAddress   string   `json:"contractAddress"`
	Status            string   `json:"status"`
	GasUsed           string   `json:"gasUsed"`
	CumulativeGasUsed string   `json:"cumulativeGasUsed"`
	EffectiveGasPrice string   `json:"effectiveGasPrice"`
	Type              string   `json:"type"`
	Logs              []rpcLog `json:"logs"`
}

type TxDetail struct {
	Hash              string         `json:"hash"`
	BlockNumber       uint64         `json:"block_number"`
	BlockHash         string         `json:"block_hash"`
	TxIndex           uint32         `json:"tx_index"`
	From              string         `json:"from"`
	To                string         `json:"to"`
	ContractAddress   string         `json:"contract_address,omitempty"`
	ValueWei          string         `json:"value_wei"`
	Nonce             uint64         `json:"nonce"`
	GasLimit          uint64         `json:"gas_limit"`
	GasUsed           uint64         `json:"gas_used"`
	GasPriceWei       string         `json:"gas_price_wei"`
	EffectiveGasPrice string         `json:"effective_gas_price"`
	TxFeeWei          string         `json:"tx_fee_wei"`
	TxType            uint8          `json:"tx_type"`
	Status            string         `json:"status"` // success | reverted | pending
	MethodSelector    string         `json:"method_selector"`
	Input             string         `json:"input"`
	Logs              []model.RawLog `json:"logs"`
}

type rpcTxFull struct {
	Hash             string `json:"hash"`
	BlockHash        string `json:"blockHash"`
	BlockNumber      string `json:"blockNumber"`
	TransactionIndex string `json:"transactionIndex"`
	From             string `json:"from"`
	To               string `json:"to"`
	Value            string `json:"value"`
	Nonce            string `json:"nonce"`
	Gas              string `json:"gas"`
	GasPrice         string `json:"gasPrice"`
	Type             string `json:"type"`
	Input            string `json:"input"`
}

// GetTransactionDetail fetches eth_getTransactionByHash + eth_getTransactionReceipt and merges them.
func (p *Pool) GetTransactionDetail(ctx context.Context, txHash string) (*TxDetail, error) {
	var tx rpcTxFull
	if err := p.Call(ctx, "eth_getTransactionByHash", []any{txHash}, &tx); err != nil {
		return nil, err
	}
	if tx.Hash == "" {
		return nil, fmt.Errorf("transaction %s not found on %s", txHash, p.chainName)
	}
	var rc rpcReceipt
	_ = p.Call(ctx, "eth_getTransactionReceipt", []any{txHash}, &rc)

	bn, _ := ParseHexUint64(tx.BlockNumber)
	txIdx, _ := ParseHexUint64(tx.TransactionIndex)
	nonce, _ := ParseHexUint64(tx.Nonce)
	gasLimit, _ := ParseHexUint64(tx.Gas)
	gasUsed, _ := ParseHexUint64(rc.GasUsed)
	txType, _ := ParseHexUint64(tx.Type)
	val := ParseHexBigInt(tx.Value)
	gasPrice := ParseHexBigInt(tx.GasPrice)
	effPrice := ParseHexBigInt(rc.EffectiveGasPrice)
	if effPrice.Sign() == 0 {
		effPrice = gasPrice
	}
	fee := new(big.Int).Mul(new(big.Int).SetUint64(gasUsed), effPrice)

	status := "pending"
	if rc.TransactionHash != "" {
		if rc.Status == "0x0" {
			status = "reverted"
		} else {
			status = "success"
		}
	}

	selector := ""
	if len(tx.Input) >= 10 && strings.HasPrefix(tx.Input, "0x") {
		selector = strings.ToLower(tx.Input[:10])
	}

	logs := make([]model.RawLog, 0, len(rc.Logs))
	for _, rl := range rc.Logs {
		logs = append(logs, convertRPCLog(rl))
	}

	return &TxDetail{
		Hash:              strings.ToLower(tx.Hash),
		BlockNumber:       bn,
		BlockHash:         strings.ToLower(tx.BlockHash),
		TxIndex:           uint32(txIdx),
		From:              model.NormalizeAddr(tx.From),
		To:                model.NormalizeAddr(tx.To),
		ContractAddress:   model.NormalizeAddr(rc.ContractAddress),
		ValueWei:          val.String(),
		Nonce:             nonce,
		GasLimit:          gasLimit,
		GasUsed:           gasUsed,
		GasPriceWei:       gasPrice.String(),
		EffectiveGasPrice: effPrice.String(),
		TxFeeWei:          fee.String(),
		TxType:            uint8(txType),
		Status:            status,
		MethodSelector:    selector,
		Input:             strings.ToLower(tx.Input),
		Logs:              logs,
	}, nil
}

// GetBlockReceipts fetches all receipts for a block and returns normalized logs + failed tx hashes.
func (p *Pool) GetBlockReceipts(ctx context.Context, blockNumber uint64) ([]model.RawLog, map[string]bool, error) {
	var receipts []rpcReceipt
	if err := p.Call(ctx, "eth_getBlockReceipts", []any{FormatHexUint64(blockNumber)}, &receipts); err != nil {
		return nil, nil, err
	}
	failedTxs := make(map[string]bool)
	var logs []model.RawLog
	for _, rc := range receipts {
		if rc.Status == "0x0" {
			failedTxs[strings.ToLower(rc.TransactionHash)] = true
			continue
		}
		for _, rl := range rc.Logs {
			if rl.Removed {
				continue
			}
			logs = append(logs, convertRPCLog(rl))
		}
	}
	return logs, failedTxs, nil
}

func (p *Pool) getLogsViaBlockReceipts(ctx context.Context, fromBlock, toBlock uint64, topic0List []string) ([]model.RawLog, error) {
	topicSet := make(map[string]struct{}, len(topic0List))
	for _, t := range topic0List {
		topicSet[strings.ToLower(t)] = struct{}{}
	}
	var out []model.RawLog
	for bn := fromBlock; bn <= toBlock; bn++ {
		blkLogs, _, err := p.GetBlockReceipts(ctx, bn)
		if err != nil {
			return nil, err
		}
		for _, lg := range blkLogs {
			if len(topicSet) > 0 {
				if len(lg.Topics) == 0 {
					continue
				}
				if _, ok := topicSet[lg.Topics[0]]; !ok {
					continue
				}
			}
			out = append(out, lg)
		}
	}
	return out, nil
}

func convertRPCLog(rl rpcLog) model.RawLog {
	bn, _ := ParseHexUint64(rl.BlockNumber)
	txIdx, _ := ParseHexUint64(rl.TransactionIndex)
	logIdx, _ := ParseHexUint64(rl.LogIndex)
	topics := make([]string, len(rl.Topics))
	for i, t := range rl.Topics {
		topics[i] = strings.ToLower(t)
	}
	return model.RawLog{
		Address:     model.NormalizeAddr(rl.Address),
		Topics:      topics,
		Data:        strings.ToLower(rl.Data),
		BlockNumber: bn,
		BlockHash:   strings.ToLower(rl.BlockHash),
		TxHash:      strings.ToLower(rl.TransactionHash),
		TxIndex:     uint32(txIdx),
		LogIndex:    uint32(logIdx),
		Removed:     rl.Removed,
	}
}

func (p *Pool) getLogsRange(ctx context.Context, fromBlock, toBlock uint64, topic0List []string) ([]model.RawLog, error) {
	filter := map[string]any{
		"fromBlock": FormatHexUint64(fromBlock),
		"toBlock":   FormatHexUint64(toBlock),
	}
	if len(topic0List) > 0 {
		filter["topics"] = []any{topic0List}
	}
	var rawLogs []rpcLog
	if err := p.Call(ctx, "eth_getLogs", []any{filter}, &rawLogs); err != nil {
		return nil, err
	}
	out := make([]model.RawLog, 0, len(rawLogs))
	for _, rl := range rawLogs {
		if rl.Removed {
			continue
		}
		bn, _ := ParseHexUint64(rl.BlockNumber)
		txIdx, _ := ParseHexUint64(rl.TransactionIndex)
		logIdx, _ := ParseHexUint64(rl.LogIndex)
		topics := make([]string, len(rl.Topics))
		for i, t := range rl.Topics {
			topics[i] = strings.ToLower(t)
		}
		out = append(out, model.RawLog{
			Address:     model.NormalizeAddr(rl.Address),
			Topics:      topics,
			Data:        strings.ToLower(rl.Data),
			BlockNumber: bn,
			BlockHash:   strings.ToLower(rl.BlockHash),
			TxHash:      strings.ToLower(rl.TransactionHash),
			TxIndex:     uint32(txIdx),
			LogIndex:    uint32(logIdx),
			Removed:     rl.Removed,
		})
	}
	return out, nil
}

func FormatHexUint64(v uint64) string {
	return "0x" + strconv.FormatUint(v, 16)
}

func ParseHexUint64(s string) (uint64, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(s), "0x"))
	if s == "" {
		return 0, nil
	}
	return strconv.ParseUint(s, 16, 64)
}

func ParseHexBigInt(s string) *big.Int {
	s = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(s), "0x"))
	if s == "" {
		return big.NewInt(0)
	}
	v, ok := new(big.Int).SetString(s, 16)
	if !ok {
		return big.NewInt(0)
	}
	return v
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
