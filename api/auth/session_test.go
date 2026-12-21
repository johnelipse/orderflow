package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestGenerateTokenIsUniqueAndOpaque(t *testing.T) {
	first, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	second, err := GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	if first == "" || second == "" {
		t.Fatal("GenerateToken() returned an empty token")
	}
	if first == second {
		t.Fatal("GenerateToken() returned duplicate tokens")
	}
}

func TestHashTokenIsStableAndNotTheRawToken(t *testing.T) {
	token := "test-session-token"

	first := HashToken(token)
	second := HashToken(token)

	if first != second {
		t.Fatal("HashToken() is not deterministic")
	}
	if first == token {
		t.Fatal("HashToken() returned the raw token")
	}
	if len(first) != 64 {
		t.Fatalf("HashToken() length = %d, want 64", len(first))
	}
}

func TestSetAndClearSessionCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("sets a secure HttpOnly cookie", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		cfg := CookieConfig{Name: "test_session", Secure: true, Domain: "example.com"}

		SetSessionCookie(c, cfg, "raw-token", time.Hour)

		cookies := recorder.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("got %d cookies, want 1", len(cookies))
		}

		cookie := cookies[0]
		if cookie.Name != cfg.Name {
			t.Fatalf("cookie name = %q, want %q", cookie.Name, cfg.Name)
		}
		if cookie.Value != "raw-token" {
			t.Fatalf("cookie value = %q, want raw-token", cookie.Value)
		}
		if !cookie.HttpOnly {
			t.Fatal("cookie is not HttpOnly")
		}
		if !cookie.Secure {
			t.Fatal("cookie is not Secure")
		}
		if cookie.SameSite != http.SameSiteLaxMode {
			t.Fatalf("cookie SameSite = %v, want Lax", cookie.SameSite)
		}
	})

	t.Run("clears the cookie", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		cfg := CookieConfig{Name: "test_session"}

		ClearSessionCookie(c, cfg)

		cookies := recorder.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("got %d cookies, want 1", len(cookies))
		}
		if cookies[0].MaxAge != -1 {
			t.Fatalf("cookie MaxAge = %d, want -1", cookies[0].MaxAge)
		}
		if cookies[0].Value != "" {
			t.Fatalf("cookie value = %q, want empty", cookies[0].Value)
		}
	})
}
