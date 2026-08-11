package worker

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"link-shortener/internal/features/analytics/domain"
	"link-shortener/internal/features/analytics/infrastructure/parser"
	redirectDomain "link-shortener/internal/features/redirects/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

const (
	defaultBatchSize  = 100
	defaultFlushTimer = 1 * time.Second
	workerQueueCap    = 10000
)

// ClickWorker consumes click events asynchronously and flushes batches into PostgreSQL.
type ClickWorker struct {
	repo       domain.AnalyticsRepository
	log        *logger.Logger
	queue      chan redirectDomain.ClickEvent
	wg         sync.WaitGroup
	isClosed   atomic.Bool
	batchSize  int
	flushTimer time.Duration
}

// NewClickWorker initializes the click analytics background consumer worker.
func NewClickWorker(repo domain.AnalyticsRepository, batchSize int, flushTimer time.Duration, log *logger.Logger) *ClickWorker {
	if batchSize <= 0 {
		batchSize = defaultBatchSize
	}
	if flushTimer <= 0 {
		flushTimer = defaultFlushTimer
	}
	if log == nil {
		log = logger.NewNop()
	}

	w := &ClickWorker{
		repo:       repo,
		log:        log,
		queue:      make(chan redirectDomain.ClickEvent, workerQueueCap),
		batchSize:  batchSize,
		flushTimer: flushTimer,
	}

	w.wg.Add(1)
	go w.run()

	return w
}

// Enqueue accepts a click event from publishers non-blockingly.
func (w *ClickWorker) Enqueue(event redirectDomain.ClickEvent) bool {
	if w.isClosed.Load() {
		return false
	}

	select {
	case w.queue <- event:
		return true
	default:
		w.log.Warn("Analytics worker queue full, dropping event", map[string]interface{}{
			"short_code": event.ShortCode,
		})
		return false
	}
}

// run processes incoming click events in batches.
func (w *ClickWorker) run() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.flushTimer)
	defer ticker.Stop()

	var batch []domain.ClickEvent

	flush := func() {
		if len(batch) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := w.repo.BatchInsert(ctx, batch); err != nil {
			w.log.Error(err, "Failed to persist analytics batch into database", map[string]interface{}{
				"batch_size": len(batch),
			})
		}
		batch = make([]domain.ClickEvent, 0, w.batchSize)
	}

	for {
		select {
		case event, ok := <-w.queue:
			if !ok {
				flush() // Drain remaining items on channel close
				return
			}

			browser, os, deviceType := parser.ParseUserAgent(event.UserAgent)
			ipHash := parser.HashIP(event.IPAddress)
			refererDomain := parser.ExtractRefererDomain(event.Referer)

			clickRecord := domain.ClickEvent{
				URLID:         event.URLID,
				ClickedAt:     event.ClickedAt,
				IPHash:        ipHash,
				UserAgent:     event.UserAgent,
				Browser:       browser,
				OS:            os,
				DeviceType:    deviceType,
				Referer:       event.Referer,
				RefererDomain: refererDomain,
			}
			batch = append(batch, clickRecord)

			if len(batch) >= w.batchSize {
				flush()
			}

		case <-ticker.C:
			flush()
		}
	}
}

// Close gracefully stops the worker and flushes any pending click events.
func (w *ClickWorker) Close() error {
	if w.isClosed.CompareAndSwap(false, true) {
		close(w.queue)
		w.wg.Wait()
	}
	return nil
}
