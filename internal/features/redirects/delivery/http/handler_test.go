package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"link-shortener/internal/features/redirects/domain"
	sharedDomain "link-shortener/internal/shared/domain"
	"link-shortener/internal/shared/middleware"
)

type mockRedirectUseCase struct {
	resolveFn func(ctx context.Context, shortCode string, meta domain.ClickEventMetadata) (string, error)
}

func (m *mockRedirectUseCase) ResolveRedirect(ctx context.Context, shortCode string, meta domain.ClickEventMetadata) (string, error) {
	if m.resolveFn != nil {
		return m.resolveFn(ctx, shortCode, meta)
	}
	return "", nil
}

func TestRedirectHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Successful 307 Temporary Redirect", func(t *testing.T) {
		mockUC := &mockRedirectUseCase{
			resolveFn: func(ctx context.Context, code string, meta domain.ClickEventMetadata) (string, error) {
				return "https://destination.com/target", nil
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		RegisterRoutes(r, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/my-link", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusTemporaryRedirect, w.Code)
		assert.Equal(t, "https://destination.com/target", w.Header().Get("Location"))
	})

	t.Run("Not Found returns 404 JSON Error", func(t *testing.T) {
		mockUC := &mockRedirectUseCase{
			resolveFn: func(ctx context.Context, code string, meta domain.ClickEventMetadata) (string, error) {
				return "", sharedDomain.NewNotFoundError("Short URL not found")
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		RegisterRoutes(r, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/unknown-link", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("Expired link returns 410 Gone", func(t *testing.T) {
		mockUC := &mockRedirectUseCase{
			resolveFn: func(ctx context.Context, code string, meta domain.ClickEventMetadata) (string, error) {
				return "", sharedDomain.NewExpiredError("The requested short link has expired")
			},
		}

		r := gin.New()
		r.Use(middleware.RequestID(nil))
		RegisterRoutes(r, NewHandler(mockUC))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/expired-link", nil)
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusGone, w.Code)
	})
}
