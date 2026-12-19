package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
)

type ExplorerChainInfo struct {
	ChainID        uint64    `json:"chain_id"`
	Name           string    `json:"name"`
	Layer          string    `json:"layer"`
	NativeSymbol   string    `json:"native_symbol"`
	HeadBlock      uint64    `json:"head_block"`
	FinalizedBlock uint64    `json:"finalized_block"`
	HeadHash       string    `json:"head_hash"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ExplorerBlockSummary struct {
	ChainID     uint64    `json:"chain_id"`
	Number      uint64    `json:"number"`
	Hash        string    `json:"hash"`
	ParentHash  string    `json:"parent_hash"`
	Timestamp   time.Time `json:"timestamp"`
	IsFinalized bool      `json:"is_finalized"`
	EdgeCount   uint64    `json:"edge_count"`
	TxCount     uint64    `json:"tx_count"`
}

type ExplorerTxSummary struct {
	Hash           string `json:"hash"`
	TxIndex        uint32 `json:"tx_index"`
	From           string `json:"from"`
	To             string `json:"to"`
	ValueWei       string `json:"value_wei"`
	TxType         uint8  `json:"tx_type"`
	MethodSelector string `json:"method_selector"`
	TransferCount  int    `json:"transfer_count"`
}

type ExplorerBlockDetail struct {
	ChainID      uint64                        `json:"chain_id"`
	ChainName    string                        `json:"chain_name"`
	NativeSymbol string                        `json:"native_symbol"`
	Number       uint64                        `json:"number"`
	Hash         string                        `json:"hash"`
	ParentHash   string                        `json:"parent_hash"`
	Timestamp    time.Time                     `json:"timestamp"`
	TxCount      int                           `json:"tx_count"`
	EdgeCount    int                           `json:"edge_count"`
	Transactions []ExplorerTxSummary           `json:"transactions"`
	Labels       map[string]model.AddressLabel `json:"labels"`
}

func (s *Server) handleExplorerChains(w http.ResponseWriter, r *http.Request) {
	cps, err := s.pg.ListCheckpoints(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	cpMap := make(map[uint64]model.Checkpoint, len(cps))
	for _, cp := range cps {
		cpMap[cp.ChainID] = cp
	}
	out := make([]ExplorerChainInfo, 0, len(s.chains))
	for _, c := range s.chains {
		cp := cpMap[c.ChainID]
		out = append(out, ExplorerChainInfo{
			ChainID:        c.ChainID,
			Name:           c.Name,
			Layer:          c.Layer,
			NativeSymbol:   c.NativeSymbol,
			HeadBlock:      cp.HeadBlock,
			FinalizedBlock: cp.FinalizedBlock,
			HeadHash:       cp.HeadHash,
			UpdatedAt:      cp.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"chains": out})
}

func (s *Server) handleExplorerBlocks(w http.ResponseWriter, r *http.Request) {
	chainID, err := strconv.ParseUint(r.URL.Query().Get("chain_id"), 10, 64)
	if err != nil || chainID == 0 {
		chainID = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 30
	}

	headers, err := s.pg.ListRecentBlocks(r.Context(), chainID, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	nums := make([]uint64, len(headers))
	for i, h := range headers {
		nums[i] = h.Number
	}
	stats, _ := s.ch.GetBlockEdgeStats(r.Context(), chainID, nums)

	blocks := make([]ExplorerBlockSummary, 0, len(headers))
	for _, h := range headers {
		st := stats[h.Number]
		blocks = append(blocks, ExplorerBlockSummary{
			ChainID:     h.ChainID,
			Number:      h.Number,
			Hash:        h.Hash,
			ParentHash:  h.ParentHash,
			Timestamp:   h.Timestamp,
			IsFinalized: h.IsFinalized,
			EdgeCount:   st.EdgeCount,
			TxCount:     st.TxCount,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"chain_id": chainID, "blocks": blocks})
}

func (s *Server) handleExplorerBlockDetail(w http.ResponseWriter, r *http.Request) {
	chainID, err := strconv.ParseUint(r.URL.Query().Get("chain_id"), 10, 64)
	if err != nil || chainID == 0 {
		chainID = 1
	}
	blockNum, err := strconv.ParseUint(r.PathValue("number"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid block number")
		return
	}
	pool := s.pools[chainID]
	if pool == nil {
		writeErr(w, http.StatusBadRequest, "unsupported chain_id")
		return
	}

	blk, err := pool.GetBlockByNumber(r.Context(), blockNum, true)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "fetch block from rpc failed: "+err.Error())
		return
	}
	edges, _ := s.ch.GetEdgesByBlock(r.Context(), chainID, blockNum)
	edgeCountByTx := make(map[string]int)
	for _, e := range edges {
		edgeCountByTx[e.TxHash]++
	}

	addrSet := make(map[string]struct{})
	txs := make([]ExplorerTxSummary, 0, len(blk.Txs))
	for _, tx := range blk.Txs {
		if tx.From != "" {
			addrSet[tx.From] = struct{}{}
		}
		if tx.To != "" {
			addrSet[tx.To] = struct{}{}
		}
		sel := ""
		if len(tx.Input) >= 10 && strings.HasPrefix(tx.Input, "0x") {
			sel = strings.ToLower(tx.Input[:10])
		}
		valStr := "0"
		if tx.Value != nil {
			valStr = tx.Value.String()
		}
		txs = append(txs, ExplorerTxSummary{
			Hash:           tx.Hash,
			TxIndex:        tx.TxIndex,
			From:           tx.From,
			To:             tx.To,
			ValueWei:       valStr,
			TxType:         tx.Type,
			MethodSelector: sel,
			TransferCount:  edgeCountByTx[tx.Hash],
		})
	}

	addrs := make([]string, 0, len(addrSet))
	for a := range addrSet {
		addrs = append(addrs, a)
	}
	labels, _ := s.pg.GetLabelsMap(r.Context(), chainID, addrs)

	meta := s.chainMeta(chainID)
	writeJSON(w, http.StatusOK, ExplorerBlockDetail{
		ChainID:      chainID,
		ChainName:    meta.Name,
		NativeSymbol: meta.NativeSymbol,
		Number:       blk.Header.Number,
		Hash:         blk.Header.Hash,
		ParentHash:   blk.Header.ParentHash,
		Timestamp:    blk.Header.Timestamp,
		TxCount:      len(txs),
		EdgeCount:    len(edges),
		Transactions: txs,
		Labels:       labels,
	})
}

func (s *Server) handleExplorerTxDetail(w http.ResponseWriter, r *http.Request) {
	chainID, err := strconv.ParseUint(r.URL.Query().Get("chain_id"), 10, 64)
	if err != nil || chainID == 0 {
		chainID = 1
	}
	txHash := strings.ToLower(strings.TrimSpace(r.PathValue("hash")))
	if !strings.HasPrefix(txHash, "0x") || len(txHash) != 66 {
		writeErr(w, http.StatusBadRequest, "invalid tx hash")
		return
	}
	pool := s.pools[chainID]
	if pool == nil {
		writeErr(w, http.StatusBadRequest, "unsupported chain_id")
		return
	}

	detail, err := pool.GetTransactionDetail(r.Context(), txHash)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "fetch tx from rpc failed: "+err.Error())
		return
	}
	edges, _ := s.ch.GetEdgesByTx(r.Context(), chainID, txHash)

	var blockTime *time.Time
	if hdr, err := s.pg.GetCanonicalBlock(r.Context(), chainID, detail.BlockNumber); err == nil && hdr != nil {
		t := hdr.Timestamp
		blockTime = &t
	}

	addrSet := map[string]struct{}{}
	if detail.From != "" {
		addrSet[detail.From] = struct{}{}
	}
	if detail.To != "" {
		addrSet[detail.To] = struct{}{}
	}
	for _, e := range edges {
		addrSet[e.From] = struct{}{}
		addrSet[e.To] = struct{}{}
	}
	addrs := make([]string, 0, len(addrSet))
	for a := range addrSet {
		addrs = append(addrs, a)
	}
	labels, _ := s.pg.GetLabelsMap(r.Context(), chainID, addrs)

	meta := s.chainMeta(chainID)
	writeJSON(w, http.StatusOK, map[string]any{
		"chain_id":      chainID,
		"chain_name":    meta.Name,
		"native_symbol": meta.NativeSymbol,
		"block_time":    blockTime,
		"tx":            detail,
		"transfers":     edges,
		"labels":        labels,
	})
}
