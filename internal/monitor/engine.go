package monitor

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/metrics"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/storage"
)

type watchKey struct {
	chainID uint64 // 0 = wildcard all chains
	addr    string
}

type Engine struct {
	pg             *storage.Postgres
	rdb            *redis.Client
	watchChannel   string
	defaultWebhook string
	largeThreshold *big.Int
	chainNames     map[uint64]string
	httpClient     *http.Client
	logger         *slog.Logger

	mu      sync.RWMutex
	watched map[watchKey]model.WatchedAddress
}

func NewEngine(
	cfg *config.Config,
	pg *storage.Postgres,
	rdb *redis.Client,
	logger *slog.Logger,
) *Engine {
	thresh, ok := new(big.Int).SetString(cfg.Monitor.LargeTransferETHThreshold, 10)
	if !ok {
		thresh = new(big.Int).Exp(big.NewInt(10), big.NewInt(19), nil) // 10 native units
	}
	names := make(map[uint64]string, len(cfg.Chains))
	for _, c := range cfg.Chains {
		names[c.ChainID] = c.Name
	}
	return &Engine{
		pg:             pg,
		rdb:            rdb,
		watchChannel:   cfg.Redis.WatchChannel,
		defaultWebhook: cfg.Monitor.DefaultWebhookURL,
		largeThreshold: thresh,
		chainNames:     names,
		httpClient:     &http.Client{Timeout: 5 * time.Second},
		logger:         logger.With("component", "monitor"),
		watched:        make(map[watchKey]model.WatchedAddress),
	}
}

func (e *Engine) ReloadWatched(ctx context.Context) error {
	list, err := e.pg.ListWatchedAddresses(ctx)
	if err != nil {
		return err
	}
	next := make(map[watchKey]model.WatchedAddress, len(list))
	for _, w := range list {
		next[watchKey{chainID: w.ChainID, addr: model.NormalizeAddr(w.Address)}] = w
	}
	e.mu.Lock()
	e.watched = next
	e.mu.Unlock()
	e.logger.Info("reloaded watched addresses", "count", len(next))
	return nil
}

// SubscribeReloads listens on Redis Pub/Sub so adding/removing watched addresses via API
// hot-reloads the in-memory set across all monitor instances in milliseconds.
func (e *Engine) SubscribeReloads(ctx context.Context) {
	if e.rdb == nil || e.watchChannel == "" {
		return
	}
	pubsub := e.rdb.Subscribe(ctx, e.watchChannel)
	defer pubsub.Close()
	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ch:
			if !ok {
				return
			}
			if err := e.ReloadWatched(ctx); err != nil {
				e.logger.Warn("reload watched addresses failed", "err", err)
			}
		}
	}
}

func (e *Engine) NotifyReload(ctx context.Context) {
	_ = e.ReloadWatched(ctx)
	if e.rdb != nil && e.watchChannel != "" {
		_ = e.rdb.Publish(ctx, e.watchChannel, "reload").Err()
	}
}

// ProcessEdges evaluates a batch of normalized fund-flow edges against watched accounts & security rules.
func (e *Engine) ProcessEdges(ctx context.Context, edges []model.FundFlowEdge) error {
	for _, edge := range edges {
		if edge.IsReverted == 1 {
			continue
		}
		if rule, ok := e.match(edge.ChainID, edge.From); ok {
			e.emitAlert(ctx, edge, rule, "out", edge.To, "watched_account_outbound")
		}
		if rule, ok := e.match(edge.ChainID, edge.To); ok {
			e.emitAlert(ctx, edge, rule, "in", edge.From, "watched_account_inbound")
		}
	}
	return nil
}

func (e *Engine) match(chainID uint64, addr string) (model.WatchedAddress, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if w, ok := e.watched[watchKey{chainID: chainID, addr: addr}]; ok {
		return w, true
	}
	if w, ok := e.watched[watchKey{chainID: 0, addr: addr}]; ok {
		return w, true
	}
	return model.WatchedAddress{}, false
}

func (e *Engine) emitAlert(
	ctx context.Context,
	edge model.FundFlowEdge,
	rule model.WatchedAddress,
	direction string,
	counterparty string,
	ruleName string,
) {
	amt, _ := new(big.Int).SetString(edge.AmountRaw, 10)
	if amt == nil {
		amt = big.NewInt(0)
	}
	minAmt, _ := new(big.Int).SetString(rule.MinAlertAmount, 10)
	if minAmt != nil && amt.Cmp(minAmt) < 0 {
		return
	}

	risk := rule.RiskLevel
	if edge.EdgeType == model.EdgeTypeNative && e.largeThreshold != nil && amt.Cmp(e.largeThreshold) >= 0 {
		ruleName += "+large_native_transfer"
		if risk == "low" || risk == "medium" {
			risk = "high"
		}
	}

	alert := model.SecurityAlert{
		ChainID:        edge.ChainID,
		BlockNumber:    edge.BlockNumber,
		BlockTime:      edge.BlockTime,
		TxHash:         edge.TxHash,
		EdgeIndex:      edge.EdgeIndex,
		MatchedAddress: rule.Address,
		Direction:      direction,
		Counterparty:   counterparty,
		TokenAddress:   edge.Token,
		AmountRaw:      edge.AmountRaw,
		EdgeType:       string(edge.EdgeType),
		RuleName:       ruleName,
		RiskLevel:      risk,
	}

	if err := e.pg.SaveAlert(ctx, alert); err != nil {
		e.logger.Error("save security alert failed", "err", err)
		return
	}

	chainName := e.chainNames[edge.ChainID]
	if chainName == "" {
		chainName = "unknown"
	}
	metrics.AlertsTriggeredTotal.WithLabelValues(chainName, risk).Inc()
	e.logger.Info("security alert triggered",
		"chain", chainName,
		"addr", alert.MatchedAddress,
		"dir", direction,
		"counterparty", counterparty,
		"amount", alert.AmountRaw,
		"tx", alert.TxHash,
		"risk", risk,
	)

	webhook := rule.WebhookURL
	if webhook == "" {
		webhook = e.defaultWebhook
	}
	if webhook != "" {
		go e.sendWebhook(webhook, alert)
	}
}

func (e *Engine) sendWebhook(url string, alert model.SecurityAlert) {
	body, err := json.Marshal(alert)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.httpClient.Do(req)
	if err != nil {
		e.logger.Warn("webhook delivery failed", "url", url, "err", err)
		return
	}
	resp.Body.Close()
}
