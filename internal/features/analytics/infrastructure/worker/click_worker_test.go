package worker

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"link-shortener/internal/features/analytics/domain"
	redirectDomain "link-shortener/internal/features/redirects/domain"
	"link-shortener/internal/shared/infrastructure/logger"
)

type mockAnalyticsRepo struct {
	mu     sync.Mutex
	events []domain.ClickEvent
}

func newMockAnalyticsRepo() *mockAnalyticsRepo {
	return &mockAnalyticsRepo{}
}

func (m *mockAnalyticsRepo) BatchInsert(ctx context.Context, events []domain.ClickEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, events...)
	return nil
}

func (m *mockAnalyticsRepo) ListClicks(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, limit, offset int) ([]domain.ClickEvent, int64, error) {
	return nil, 0, nil
}

func (m *mockAnalyticsRepo) GetSummary(ctx context.Context, urlID uuid.UUID, startTime, endTime *time.Time, interval string) (*domain.AnalyticsSummary, error) {
	return nil, nil
}

func TestClickWorker(t *testing.T) {
	log := logger.NewNop()

	t.Run("Enqueue and flush events to repository", func(t *testing.T) {
		repo := newMockAnalyticsRepo()
		w := NewClickWorker(repo, 100, 50*time.Millisecond, log)

		urlID := uuid.New()
		ok := w.Enqueue(redirectDomain.ClickEvent{
			URLID:     urlID,
			ShortCode: "test-code",
			IPAddress: "127.0.0.1",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0)",
			Referer:   "https://news.ycombinator.com",
			ClickedAt: time.Now().UTC(),
		})
		require.True(t, ok)

		// Wait for flush timer
		time.Sleep(100 * time.Millisecond)

		err := w.Close()
		require.NoError(t, err)

		repo.mu.Lock()
		defer repo.mu.Unlock()
		require.Len(t, repo.events, 1)
		assert.Equal(t, urlID, repo.events[0].URLID)
		assert.Equal(t, "news.ycombinator.com", repo.events[0].RefererDomain)
		assert.Equal(t, "Windows", repo.events[0].OS)
	})
}
