package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"satuklik-backend/pkg/token"
	"golang.org/x/oauth2"
	googleoauth "golang.org/x/oauth2/google"

	"satuklik-backend/config"
	"satuklik-backend/domain/user"
)

const tokenTTL = 7 * 24 * time.Hour


func (s *Service) IssueToken(u *user.User) (string, error) {
	return token.Sign(s.jwtSecret, tokenTTL, u.ID, u.Email, string(u.Role))
}

type Service struct {
	oauthConfig *oauth2.Config
	userRepo    user.Repository
	jwtSecret   string
}

func NewService(cfg *config.Config, userRepo user.Repository) *Service {
	return &Service{
		oauthConfig: &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.GoogleRedirectURL,
			Scopes:       []string{"email", "profile"},
			Endpoint:     googleoauth.Endpoint,
		},
		userRepo: userRepo,
		jwtSecret: cfg.JWTSecret,
	}
}

// AuthCodeURL bikin URL redirect ke consent screen Google.
// TODO(SKA-17): "state" masih placeholder statis - begitu cookie/JWT plumbing
// kelar, ganti jadi random nonce yang disimpen di httpOnly cookie buat cegah CSRF.
// Jangan lupain ini, ini bukan detail kecil.
func (s *Service) AuthCodeURL(state string) string {
	return s.oauthConfig.AuthCodeURL(state)
}

func (s *Service) HandleCallback(ctx context.Context, code string) (*user.User, error) {
	token, err := s.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	info, err := s.fetchGoogleUserInfo(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch google profile: %w", err)
	}
	if info.Email == "" {
		return nil, fmt.Errorf("google profile did not return an email")
	}

	existing, err := s.userRepo.FindByEmail(info.Email)
	if err == nil {
		// User udah ada - balikin apa adanya, TERMASUK role-nya.
		// Ini yang jaga akun owner yang udah di-seed nggak ke-downgrade jadi customer.
		return existing, nil
	}
	if !errors.Is(err, user.ErrNotFound) {
		return nil, fmt.Errorf("failed to lookup user: %w", err)
	}

	newUser := &user.User{
		Email: info.Email,
		GoogleID: &info.ID,
		Role:  user.RoleCustomer,
	}
	if err := s.userRepo.Create(newUser); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return newUser, nil
}

func (s *Service) fetchGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*googleUserInfo, error) {
	client := s.oauthConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var info googleUserInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, err
	}
	return &info, nil
}