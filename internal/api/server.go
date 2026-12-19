package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
	"github.com/PanSHIgg/evm-sec-indexer/internal/monitor"
	"github.com/PanSHIgg/evm-sec-indexer/internal/rpcpool"
	"github.com/PanSHIgg/evm-sec-indexer/internal/storage"
)

type Server struct {
	pg      *storage.Postgres
	ch      *storage.ClickHouse
	monitor *monitor.Engine
	chains  []config.ChainConfig
	pools   map[uint64]*rpcpool.Pool
	logger  *slog.Logger
	mux     *http.ServeMux
}

func NewServer(
	pg *storage.Postgres,
	ch *storage.ClickHouse,
	mon *monitor.Engine,
	chains []config.ChainConfig,
	pools map[uint64]*rpcpool.Pool,
	logger *slog.Logger,
) *Server {
	s := &Server{
		pg:      pg,
		ch:      ch,
		monitor: mon,
		chains:  chains,
		pools:   pools,
		logger:  logger.With("component", "api"),
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) chainMeta(chainID uint64) config.ChainConfig {
	for _, c := range s.chains {
		if c.ChainID == chainID {
			return c
		}
	}
	return config.ChainConfig{ChainID: chainID, Name: "unknown", NativeSymbol: "ETH"}
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.Handle("GET /metrics", promhttp.Handler())
	s.mux.HandleFunc("GET /api/v1/chains/status", s.handleChainStatus)
	s.mux.HandleFunc("GET /api/v1/explorer/chains", s.handleExplorerChains)
	s.mux.HandleFunc("GET /api/v1/explorer/blocks", s.handleExplorerBlocks)
	s.mux.HandleFunc("GET /api/v1/explorer/blocks/{number}", s.handleExplorerBlockDetail)
	s.mux.HandleFunc("GET /api/v1/explorer/tx/{hash}", s.handleExplorerTxDetail)
	s.mux.HandleFunc("GET /api/v1/watched", s.handleListWatched)
	s.mux.HandleFunc("POST /api/v1/watched", s.handleUpsertWatched)
	s.mux.HandleFunc("DELETE /api/v1/watched", s.handleDeleteWatched)
	s.mux.HandleFunc("GET /api/v1/alerts", s.handleListAlerts)
	s.mux.HandleFunc("GET /api/v1/flow/trace", s.handleFlowTrace)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleChainStatus(w http.ResponseWriter, r *http.Request) {
	cps, err := s.pg.ListCheckpoints(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"chains": cps})
}

func (s *Server) handleListWatched(w http.ResponseWriter, r *http.Request) {
	list, err := s.pg.ListWatchedAddresses(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"watched": list})
}

func (s *Server) handleUpsertWatched(w http.ResponseWriter, r *http.Request) {
	var req model.WatchedAddress
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	if req.Address == "" {
		writeErr(w, http.StatusBadRequest, "address is required")
		return
	}
	saved, err := s.pg.UpsertWatchedAddress(r.Context(), req)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if s.monitor != nil {
		s.monitor.NotifyReload(r.Context())
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteWatched(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	if addr == "" {
		writeErr(w, http.StatusBadRequest, "address query param is required")
		return
	}
	chainID, _ := strconv.ParseUint(r.URL.Query().Get("chain_id"), 10, 64)
	if err := s.pg.DeleteWatchedAddress(r.Context(), chainID, addr); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if s.monitor != nil {
		s.monitor.NotifyReload(r.Context())
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) handleListAlerts(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	alerts, err := s.pg.ListRecentAlerts(r.Context(), addr, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"alerts": alerts})
}

// handleFlowTrace executes a controlled N-hop BFS over ClickHouse dual-sorted fund_edges
// with stop-node pruning (CEX hot wallets / DEX routers / mixers) to prevent graph explosion.
// Query params: chain_id, address, direction (out|in|both), max_hops (1..4), hours (default 24), min_amount, max_edges (default 500)
func (s *Server) handleFlowTrace(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	chainID, err := strconv.ParseUint(q.Get("chain_id"), 10, 64)
	if err != nil || chainID == 0 {
		writeErr(w, http.StatusBadRequest, "valid chain_id is required")
		return
	}
	root := model.NormalizeAddr(q.Get("address"))
	if root == "" {
		writeErr(w, http.StatusBadRequest, "address is required")
		return
	}
	direction := q.Get("direction")
	if direction != "in" && direction != "out" && direction != "both" {
		direction = "out"
	}
	maxHops, _ := strconv.Atoi(q.Get("max_hops"))
	if maxHops <= 0 {
		maxHops = 2
	}
	if maxHops > 4 {
		maxHops = 4
	}
	hours, _ := strconv.Atoi(q.Get("hours"))
	if hours <= 0 || hours > 24*90 {
		hours = 24
	}
	maxEdges, _ := strconv.Atoi(q.Get("max_edges"))
	if maxEdges <= 0 || maxEdges > 2000 {
		maxEdges = 500
	}
	minAmount := big.NewInt(0)
	if raw := q.Get("min_amount"); raw != "" {
		if v, ok := new(big.Int).SetString(raw, 10); ok {
			minAmount = v
		}
	}

	until := time.Now().UTC()
	since := until.Add(-time.Duration(hours) * time.Hour)

	resp, err := s.traceBFS(r.Context(), chainID, root, direction, maxHops, since, until, minAmount, maxEdges)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) traceBFS(
	ctx context.Context,
	chainID uint64,
	root string,
	direction string,
	maxHops int,
	since, until time.Time,
	minAmount *big.Int,
	maxEdges int,
) (*model.FlowGraphResponse, error) {
	visitedHop := map[string]int{root: 0}
	frontier := []string{root}
	allEdges := make([]model.FundFlowEdge, 0, 64)
	seenEdge := make(map[string]struct{})
	truncated := false

	dirs := []string{direction}
	if direction == "both" {
		dirs = []string{"out", "in"}
	}

	for hop := 1; hop <= maxHops && len(frontier) > 0 && !truncated; hop++ {
		labels, err := s.pg.GetLabelsMap(ctx, chainID, frontier)
		if err != nil {
			return nil, err
		}
		// Prune stop nodes (CEX hot wallets, DEX routers, mixers) at hop > 1.
		expand := make([]string, 0, len(frontier))
		for _, addr := range frontier {
			if hop > 1 {
				if lbl, ok := labels[addr]; ok && lbl.IsStopNode {
					continue
				}
			}
			expand = append(expand, addr)
		}
		if len(expand) == 0 {
			break
		}

		nextFrontier := make([]string, 0, 32)
		for _, dir := range dirs {
			remaining := maxEdges - len(allEdges)
			if remaining <= 0 {
				truncated = true
				break
			}
			edges, err := s.ch.QueryNeighbors(ctx, storage.NeighborQuery{
				ChainID:   chainID,
				Addresses: expand,
				Direction: dir,
				Since:     since,
				Until:     until,
				Limit:     remaining,
			})
			if err != nil {
				return nil, err
			}
			for _, e := range edges {
				if minAmount.Sign() > 0 {
					amt, _ := new(big.Int).SetString(e.AmountRaw, 10)
					if amt == nil || amt.Cmp(minAmount) < 0 {
						continue
					}
				}
				key := e.TxHash + ":" + strconv.FormatUint(uint64(e.EdgeIndex), 10)
				if _, dup := seenEdge[key]; dup {
					continue
				}
				seenEdge[key] = struct{}{}
				allEdges = append(allEdges, e)

				nextAddr := e.To
				if dir == "in" {
					nextAddr = e.From
				}
				if _, seen := visitedHop[nextAddr]; !seen {
					visitedHop[nextAddr] = hop
					nextFrontier = append(nextFrontier, nextAddr)
				}
				if len(allEdges) >= maxEdges {
					truncated = true
					break
				}
			}
		}
		frontier = nextFrontier
	}

	allAddrs := make([]string, 0, len(visitedHop))
	for addr := range visitedHop {
		allAddrs = append(allAddrs, addr)
	}
	labels, _ := s.pg.GetLabelsMap(ctx, chainID, allAddrs)

	nodes := make([]model.FlowGraphNode, 0, len(visitedHop))
	for addr, hop := range visitedHop {
		node := model.FlowGraphNode{Address: addr, Hop: hop}
		if lbl, ok := labels[addr]; ok {
			lblCopy := lbl
			node.Label = &lblCopy
			node.IsStopNode = lbl.IsStopNode
		}
		nodes = append(nodes, node)
	}

	return &model.FlowGraphResponse{
		ChainID:   chainID,
		Root:      root,
		Direction: direction,
		MaxHops:   maxHops,
		Nodes:     nodes,
		Edges:     allEdges,
		Truncated: truncated,
	}, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
