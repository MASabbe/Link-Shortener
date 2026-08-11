package publisher

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/redirects/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

func TestAsyncChannelPublisher(t *testing.T) {
	log := logger.NewNop()

	t.Run("Publish and process events", func(t *testing.T) {
		pub := NewAsyncChannelPublisher(100, log)
		defer pub.Close()

		event := domain.ClickEvent{
			URLID:     uuid.New(),
			ShortCode: "test-code",
			IPAddress: "127.0.0.1",
			UserAgent: "Mozilla/5.0",
			Referer:   "https://twitter.com",
			ClickedAt: time.Now().UTC(),
		}

		err := pub.Publish(context.Background(), event)
		require.NoError(t, err)

		time.Sleep(50 * time.Millisecond)
		processed, dropped := pub.Stats()
		assert.Equal(t, int64(1), processed)
		assert.Equal(t, int64(0), dropped)
	})

	t.Run("Buffer saturation drops events non-blockingly", func(t *testing.T) {
		// Tiny buffer size 1 with no workers to force saturation
		tinyPub := &AsyncChannelPublisher{
			events: make(chan domain.ClickEvent, 1),
			log:    log,
		}

		event := domain.ClickEvent{
			URLID:     uuid.New(),
			ShortCode: "sat-code",
		}

		// First event fills buffer
		err1 := tinyPub.Publish(context.Background(), event)
		assert.NoError(t, err1)

		// Second event overflows buffer, should drop without blocking
		err2 := tinyPub.Publish(context.Background(), event)
		assert.NoError(t, err2)

		_, dropped := tinyPub.Stats()
		assert.Equal(t, int64(1), dropped)
	})

	t.Run("Graceful shutdown", func(t *testing.T) {
		pub := NewAsyncChannelPublisher(10, log)
		err := pub.Close()
		assert.NoError(t, err)

		// Publishing after close returns nil without panic
		err = pub.Publish(context.Background(), domain.ClickEvent{})
		assert.NoError(t, err)
	})
}
