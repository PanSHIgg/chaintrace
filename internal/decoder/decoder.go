package decoder

import (
	"math/big"
	"strings"
	"time"

	"github.com/PanSHIgg/evm-sec-indexer/internal/metrics"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/rpcpool"
)

const (
	// keccak256("Transfer(address,address,uint256)")
	TopicTransfer = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
	// keccak256("TransferSingle(address,address,address,uint256,uint256)")
	TopicTransferSingle = "0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62"
)

func TrackedTopics() []string {
	return []string{TopicTransfer, TopicTransferSingle}
}

// DecodeBlock converts a raw EVM block (transactions + logs) into normalized FundFlowEdges.
func DecodeBlock(chainName string, block *model.RawBlock, dialect rpcpool.Dialect, status model.EdgeStatus) []model.FundFlowEdge {
	version := uint64(time.Now().UnixMicro())
	edges := make([]model.FundFlowEdge, 0, len(block.Txs)+len(block.Logs))

	txTypeByHash := make(map[string]uint8, len(block.Txs))
	for _, tx := range block.Txs {
		txTypeByHash[tx.Hash] = tx.Type
		if tx.Value == nil || tx.Value.Sign() <= 0 {
			continue
		}
		if tx.From == "" || tx.To == "" {
			continue
		}
		if dialect != nil && dialect.IsSystemTx(tx.Type) && tx.Value.Sign() == 0 {
			continue
		}
		edges = append(edges, model.FundFlowEdge{
			ChainID:     block.Header.ChainID,
			BlockNumber: block.Header.Number,
			BlockHash:   block.Header.Hash,
			BlockTime:   block.Header.Timestamp,
			TxHash:      tx.Hash,
			EdgeIndex:   tx.TxIndex,
			From:        tx.From,
			To:          tx.To,
			Token:       model.NativeTokenAddress,
			AmountRaw:   tx.Value.String(),
			EdgeType:    model.EdgeTypeNative,
			TxType:      tx.Type,
			Status:      status,
			IsReverted:  0,
			Version:     version,
		})
		metrics.EdgesDecodedTotal.WithLabelValues(chainName, string(model.EdgeTypeNative)).Inc()
	}

	// Offset log edge indices to avoid colliding with native tx indices within the same tx.
	const logIndexOffset uint32 = 100000

	for _, lg := range block.Logs {
		if len(lg.Topics) == 0 {
			continue
		}
		switch lg.Topics[0] {
		case TopicTransfer:
			edge, ok := decodeTransferLog(block, lg, txTypeByHash[lg.TxHash], status, version, logIndexOffset)
			if ok {
				edges = append(edges, edge)
				metrics.EdgesDecodedTotal.WithLabelValues(chainName, string(edge.EdgeType)).Inc()
			}
		case TopicTransferSingle:
			edge, ok := decodeERC1155Single(block, lg, txTypeByHash[lg.TxHash], status, version, logIndexOffset)
			if ok {
				edges = append(edges, edge)
				metrics.EdgesDecodedTotal.WithLabelValues(chainName, string(edge.EdgeType)).Inc()
			}
		}
	}

	return edges
}

func decodeTransferLog(block *model.RawBlock, lg model.RawLog, txType uint8, status model.EdgeStatus, version uint64, offset uint32) (model.FundFlowEdge, bool) {
	if len(lg.Topics) < 3 {
		return model.FundFlowEdge{}, false
	}
	from := topicToAddress(lg.Topics[1])
	to := topicToAddress(lg.Topics[2])
	if from == "" || to == "" {
		return model.FundFlowEdge{}, false
	}

	// ERC-721 puts tokenId in topics[3]; ERC-20 puts value in data.
	if len(lg.Topics) == 4 {
		return model.FundFlowEdge{
			ChainID:     block.Header.ChainID,
			BlockNumber: block.Header.Number,
			BlockHash:   block.Header.Hash,
			BlockTime:   block.Header.Timestamp,
			TxHash:      lg.TxHash,
			EdgeIndex:   offset + lg.LogIndex,
			From:        from,
			To:          to,
			Token:       lg.Address,
			AmountRaw:   "1",
			EdgeType:    model.EdgeTypeERC721,
			TxType:      txType,
			Status:      status,
			IsReverted:  0,
			Version:     version,
		}, true
	}

	amount := parseHexUint256Word(lg.Data, 0)
	if amount.Sign() <= 0 {
		return model.FundFlowEdge{}, false
	}
	return model.FundFlowEdge{
		ChainID:     block.Header.ChainID,
		BlockNumber: block.Header.Number,
		BlockHash:   block.Header.Hash,
		BlockTime:   block.Header.Timestamp,
		TxHash:      lg.TxHash,
		EdgeIndex:   offset + lg.LogIndex,
		From:        from,
		To:          to,
		Token:       lg.Address,
		AmountRaw:   amount.String(),
		EdgeType:    model.EdgeTypeERC20,
		TxType:      txType,
		Status:      status,
		IsReverted:  0,
		Version:     version,
	}, true
}

func decodeERC1155Single(block *model.RawBlock, lg model.RawLog, txType uint8, status model.EdgeStatus, version uint64, offset uint32) (model.FundFlowEdge, bool) {
	if len(lg.Topics) < 4 {
		return model.FundFlowEdge{}, false
	}
	from := topicToAddress(lg.Topics[2])
	to := topicToAddress(lg.Topics[3])
	amount := parseHexUint256Word(lg.Data, 1) // data[0]=id, data[1]=value
	if from == "" || to == "" || amount.Sign() <= 0 {
		return model.FundFlowEdge{}, false
	}
	return model.FundFlowEdge{
		ChainID:     block.Header.ChainID,
		BlockNumber: block.Header.Number,
		BlockHash:   block.Header.Hash,
		BlockTime:   block.Header.Timestamp,
		TxHash:      lg.TxHash,
		EdgeIndex:   offset + lg.LogIndex,
		From:        from,
		To:          to,
		Token:       lg.Address,
		AmountRaw:   amount.String(),
		EdgeType:    model.EdgeTypeERC1155,
		TxType:      txType,
		Status:      status,
		IsReverted:  0,
		Version:     version,
	}, true
}

func topicToAddress(topic string) string {
	t := strings.TrimPrefix(strings.ToLower(topic), "0x")
	if len(t) < 40 {
		return ""
	}
	return "0x" + t[len(t)-40:]
}

func parseHexUint256Word(hexData string, wordIdx int) *big.Int {
	clean := strings.TrimPrefix(strings.ToLower(hexData), "0x")
	start := wordIdx * 64
	end := start + 64
	if len(clean) < end {
		if wordIdx == 0 && len(clean) > 0 {
			v, ok := new(big.Int).SetString(clean, 16)
			if ok {
				return v
			}
		}
		return big.NewInt(0)
	}
	v, ok := new(big.Int).SetString(clean[start:end], 16)
	if !ok {
		return big.NewInt(0)
	}
	return v
}
