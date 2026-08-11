package publisher

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"link-shortener/internal/features/redirects/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

const (
	defaultBufferSize = 10000
	numWorkers        = 2
)

// AsyncChannelPublisher processes click analytics asynchronously via a buffered channel worker pool.
type AsyncChannelPublisher struct {
	events      chan domain.ClickEvent
	log         *logger.Logger
	wg          sync.WaitGroup
	isClosed    atomic.Bool
	processed   atomic.Int64
	dropped     atomic.Int64
	handler     func(event domain.ClickEvent)
}

// NewAsyncChannelPublisher initializes and starts the background click event worker pool.
func NewAsyncChannelPublisher(bufferSize int, log *logger.Logger) *AsyncChannelPublisher {
	if bufferSize <= 0 {
		bufferSize = defaultBufferSize
	}
	if log == nil {
		log = logger.NewNop()
	}

	p := &AsyncChannelPublisher{
		events: make(chan domain.ClickEvent, bufferSize),
		log:    log,
	}

	for i := 0; i < numWorkers; i++ {
		p.wg.Add(1)
		go p.worker()
	}

	return p
}

// SetHandler sets a downstream processing handler (such as the ClickWorker enqueue).
func (p *AsyncChannelPublisher) SetHandler(handler func(event domain.ClickEvent)) {
	p.handler = handler
}

// Publish enqueues a click event non-blockingly. If the buffer is saturated, the event is safely dropped to protect redirect latency.
func (p *AsyncChannelPublisher) Publish(ctx context.Context, event domain.ClickEvent) error {
	if p.isClosed.Load() {
		return nil
	}

	select {
	case p.events <- event:
		return nil
	default:
		p.dropped.Add(1)
		p.log.Warn("Click analytics buffer saturated, event dropped to protect latency", map[string]interface{}{
			"short_code": event.ShortCode,
		})
		return nil // Non-blocking: never fail the user redirect
	}
}

// worker drains events from the channel.
func (p *AsyncChannelPublisher) worker() {
	defer p.wg.Done()

	for event := range p.events {
		p.processEvent(event)
	}
}

func (p *AsyncChannelPublisher) processEvent(event domain.ClickEvent) {
	p.processed.Add(1)
	if p.handler != nil {
		p.handler(event)
	}
	p.log.Debug("Processed click event asynchronously", map[string]interface{}{
		"short_code": event.ShortCode,
		"url_id":     event.URLID.String(),
		"ip":         event.IPAddress,
	})
}

// Stats returns counters for processed and dropped click events.
func (p *AsyncChannelPublisher) Stats() (processed int64, dropped int64) {
	return p.processed.Load(), p.dropped.Load()
}

// Close gracefully drains and shuts down the worker pool.
func (p *AsyncChannelPublisher) Close() error {
	if p.isClosed.CompareAndSwap(false, true) {
		close(p.events)
		done := make(chan struct{})
		go func() {
			p.wg.Wait()
			close(done)
		}()

		select {
		case <-done:
		case <-time.After(3 * time.Second):
			p.log.Warn("Timed out waiting for click analytics worker pool shutdown")
		}
	}
	return nil
}
