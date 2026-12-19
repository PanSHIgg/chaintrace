package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/PanSHIgg/evm-sec-indexer/internal/config"
	"github.com/PanSHIgg/evm-sec-indexer/internal/model"
)

type Bus struct {
	brokers     []string
	topicPrefix string
	producer    *kgo.Client
	logger      *slog.Logger
}

func New(ctx context.Context, cfg config.KafkaConfig, chainIDs []uint64, logger *slog.Logger) (*Bus, error) {
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.AllowAutoTopicCreation(),
		kgo.ProducerBatchCompression(kgo.SnappyCompression()),
	)
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}
	b := &Bus{
		brokers:     cfg.Brokers,
		topicPrefix: cfg.TopicPrefix,
		producer:    cl,
		logger:      logger,
	}
	// Pre-create per-chain topics so consumers can subscribe immediately.
	admin := kadm.NewClient(cl)
	topics := make([]string, 0, len(chainIDs)*2)
	for _, cid := range chainIDs {
		topics = append(topics, b.EdgesTopic(cid), b.ReorgTopic(cid))
	}
	if len(topics) > 0 {
		if _, err := admin.CreateTopics(ctx, 3, 1, nil, topics...); err != nil {
			logger.Warn("pre-create kafka topics returned warning", "err", err)
		}
	}
	return b, nil
}

func (b *Bus) Close() {
	b.producer.Close()
}

func (b *Bus) EdgesTopic(chainID uint64) string {
	return fmt.Sprintf("%s.edges.%d", b.topicPrefix, chainID)
}

func (b *Bus) ReorgTopic(chainID uint64) string {
	return fmt.Sprintf("%s.reorg.%d", b.topicPrefix, chainID)
}

func (b *Bus) PublishEdges(ctx context.Context, chainID uint64, edges []model.FundFlowEdge) error {
	if len(edges) == 0 {
		return nil
	}
	topic := b.EdgesTopic(chainID)
	records := make([]*kgo.Record, 0, len(edges))
	for _, e := range edges {
		payload, err := json.Marshal(e)
		if err != nil {
			return err
		}
		records = append(records, &kgo.Record{
			Topic: topic,
			Key:   []byte(e.From),
			Value: payload,
		})
	}
	results := b.producer.ProduceSync(ctx, records...)
	return results.FirstErr()
}

func (b *Bus) PublishReorg(ctx context.Context, ev model.ReorgEvent) error {
	payload, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	rec := &kgo.Record{
		Topic: b.ReorgTopic(ev.ChainID),
		Key:   []byte(strconv.FormatUint(ev.ChainID, 10)),
		Value: payload,
	}
	return b.producer.ProduceSync(ctx, rec).FirstErr()
}

type EdgeHandler func(ctx context.Context, edges []model.FundFlowEdge) error
type ReorgHandler func(ctx context.Context, ev model.ReorgEvent) error

// ConsumeLoop consumes edge and reorg topics for the configured chains under a consumer group.
func (b *Bus) ConsumeLoop(
	ctx context.Context,
	group string,
	chainIDs []uint64,
	onEdges EdgeHandler,
	onReorg ReorgHandler,
) error {
	edgeTopics := make(map[string]struct{}, len(chainIDs))
	reorgTopics := make(map[string]struct{}, len(chainIDs))
	allTopics := make([]string, 0, len(chainIDs)*2)
	for _, cid := range chainIDs {
		et := b.EdgesTopic(cid)
		rt := b.ReorgTopic(cid)
		edgeTopics[et] = struct{}{}
		reorgTopics[rt] = struct{}{}
		allTopics = append(allTopics, et, rt)
	}

	cl, err := kgo.NewClient(
		kgo.SeedBrokers(b.brokers...),
		kgo.ConsumerGroup(group),
		kgo.ConsumeTopics(allTopics...),
		kgo.DisableAutoCommit(),
	)
	if err != nil {
		return fmt.Errorf("create kafka consumer %s: %w", group, err)
	}
	defer cl.Close()

	for {
		fetches := cl.PollFetches(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			for _, fe := range errs {
				b.logger.Warn("kafka fetch error", "group", group, "topic", fe.Topic, "err", fe.Err)
			}
		}

		var batch []model.FundFlowEdge
		fetches.EachRecord(func(r *kgo.Record) {
			if _, ok := reorgTopics[r.Topic]; ok {
				if onReorg != nil {
					var ev model.ReorgEvent
					if err := json.Unmarshal(r.Value, &ev); err != nil {
						b.logger.Error("unmarshal reorg event", "err", err)
						return
					}
					if err := onReorg(ctx, ev); err != nil {
						b.logger.Error("handle reorg event", "group", group, "err", err)
					}
				}
				return
			}
			if _, ok := edgeTopics[r.Topic]; ok {
				var edge model.FundFlowEdge
				if err := json.Unmarshal(r.Value, &edge); err != nil {
					b.logger.Error("unmarshal edge", "err", err)
					return
				}
				batch = append(batch, edge)
			}
		})

		if len(batch) > 0 && onEdges != nil {
			if err := onEdges(ctx, batch); err != nil {
				b.logger.Error("handle edge batch failed, will retry", "group", group, "count", len(batch), "err", err)
				continue
			}
		}
		if err := cl.CommitUncommittedOffsets(ctx); err != nil {
			b.logger.Warn("commit kafka offsets failed", "group", group, "err", err)
		}
	}
}
