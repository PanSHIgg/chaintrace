package model

import (
	"math/big"
	"strings"
	"time"
)

const NativeTokenAddress = "0x0000000000000000000000000000000000000000"

type EdgeType string

const (
	EdgeTypeNative  EdgeType = "native"
	EdgeTypeERC20   EdgeType = "erc20"
	EdgeTypeERC721  EdgeType = "erc721"
	EdgeTypeERC1155 EdgeType = "erc1155"
	EdgeTypeBridge  EdgeType = "bridge"
)

type EdgeStatus string

const (
	StatusUnconfirmed EdgeStatus = "unconfirmed"
	StatusFinalized   EdgeStatus = "finalized"
)

type BlockHeader struct {
	ChainID     uint64
	Number      uint64
	Hash        string
	ParentHash  string
	Timestamp   time.Time
	IsFinalized bool
}

type RawTx struct {
	Hash     string
	From     string
	To       string
	Value    *big.Int
	Type     uint8
	Input    string
	TxIndex  uint32
	BlockNum uint64
}

type RawLog struct {
	Address     string
	Topics      []string
	Data        string
	BlockNumber uint64
	BlockHash   string
	TxHash      string
	TxIndex     uint32
	LogIndex    uint32
	Removed     bool
}

type RawBlock struct {
	Header BlockHeader
	Txs    []RawTx
	Logs   []RawLog
}

// FundFlowEdge is the unified security fund-flow edge written to Kafka/ClickHouse.
type FundFlowEdge struct {
	ChainID     uint64     `json:"chain_id"`
	BlockNumber uint64     `json:"block_number"`
	BlockHash   string     `json:"block_hash"`
	BlockTime   time.Time  `json:"block_time"`
	TxHash      string     `json:"tx_hash"`
	EdgeIndex   uint32     `json:"edge_index"`
	From        string     `json:"from"`
	To          string     `json:"to"`
	Token       string     `json:"token"`
	AmountRaw   string     `json:"amount_raw"` // base-10 uint256 string
	EdgeType    EdgeType   `json:"edge_type"`
	TxType      uint8      `json:"tx_type"`
	Status      EdgeStatus `json:"status"`
	IsReverted  uint8      `json:"is_reverted"`
	Version     uint64     `json:"version"`
}

// ReorgEvent notifies downstream consumers (ClickHouse sink, monitor) to revert forked blocks.
type ReorgEvent struct {
	ChainID       uint64    `json:"chain_id"`
	ForkPoint     uint64    `json:"fork_point"`
	RevertedFrom  uint64    `json:"reverted_from"`
	RevertedTo    uint64    `json:"reverted_to"`
	OldHeadHash   string    `json:"old_head_hash"`
	NewParentHash string    `json:"new_parent_hash"`
	OccurredAt    time.Time `json:"occurred_at"`
}

type Checkpoint struct {
	ChainID        uint64    `json:"chain_id"`
	ChainName      string    `json:"chain_name"`
	HeadBlock      uint64    `json:"head_block"`
	FinalizedBlock uint64    `json:"finalized_block"`
	ArchivedBlock  uint64    `json:"archived_block"`
	HeadHash       string    `json:"head_hash"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WatchedAddress struct {
	ID             int64     `json:"id"`
	ChainID        uint64    `json:"chain_id"` // 0 = all chains
	Address        string    `json:"address"`
	Label          string    `json:"label"`
	RiskLevel      string    `json:"risk_level"`
	MinAlertAmount string    `json:"min_alert_amount"`
	WebhookURL     string    `json:"webhook_url"`
	Enabled        bool      `json:"enabled"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AddressLabel struct {
	ChainID    uint64 `json:"chain_id"`
	Address    string `json:"address"`
	EntityName string `json:"entity_name"`
	Category   string `json:"category"`
	IsStopNode bool   `json:"is_stop_node"`
}

type SecurityAlert struct {
	ID             int64     `json:"id"`
	ChainID        uint64    `json:"chain_id"`
	BlockNumber    uint64    `json:"block_number"`
	BlockTime      time.Time `json:"block_time"`
	TxHash         string    `json:"tx_hash"`
	EdgeIndex      uint32    `json:"edge_index"`
	MatchedAddress string    `json:"matched_address"`
	Direction      string    `json:"direction"`
	Counterparty   string    `json:"counterparty"`
	TokenAddress   string    `json:"token_address"`
	AmountRaw      string    `json:"amount_raw"`
	EdgeType       string    `json:"edge_type"`
	RuleName       string    `json:"rule_name"`
	RiskLevel      string    `json:"risk_level"`
	CreatedAt      time.Time `json:"created_at"`
}

type FlowGraphNode struct {
	Address    string        `json:"address"`
	Hop        int           `json:"hop"`
	Label      *AddressLabel `json:"label,omitempty"`
	IsStopNode bool          `json:"is_stop_node"`
}

type FlowGraphResponse struct {
	ChainID   uint64          `json:"chain_id"`
	Root      string          `json:"root"`
	Direction string          `json:"direction"`
	MaxHops   int             `json:"max_hops"`
	Nodes     []FlowGraphNode `json:"nodes"`
	Edges     []FundFlowEdge  `json:"edges"`
	Truncated bool            `json:"truncated"`
}

func NormalizeAddr(addr string) string {
	addr = strings.TrimSpace(strings.ToLower(addr))
	if addr != "" && !strings.HasPrefix(addr, "0x") {
		addr = "0x" + addr
	}
	return addr
}
