package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	AppURL        string
	OpenAIBaseURL string
	OpenAIModel   string
	ImageModel    string
	SSO           SSOConfig
	EnhancerBin   string
	EnhancerModel string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AppURL:        strings.TrimRight(env.String("APP_URL", "http://localhost:8000"), "/"),
		OpenAIBaseURL: strings.TrimRight(env.String("OPENAI_BASE_URL", "https://api.openai.com/v1"), "/"),
		OpenAIModel:   env.String("OPENAI_MODEL", "gpt-5"),
		ImageModel:    env.String("OPENAI_IMAGE_MODEL", "gpt-image-2"),
		SSO:           LoadSSO(env),
		EnhancerBin:   env.String("REALESRGAN_BIN"),
		EnhancerModel: env.String("REALESRGAN_MODELS"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// SSOConfig configures the optional OIDC/OAuth apps router behind "Masuk dengan Google".
// Login stays off until both SSO_ROUTER_URL and SSO_CLIENT_ID are set.
type SSOConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	AppURL       string
}

func (c SSOConfig) Enabled() bool { return c.ClientID != "" && c.Issuer != "" }

func LoadSSO(env *config.Env) SSOConfig {
	return SSOConfig{
		Issuer:       strings.TrimRight(env.String("SSO_ROUTER_URL", ""), "/"),
		ClientID:     env.String("SSO_CLIENT_ID", ""),
		ClientSecret: env.String("SSO_CLIENT_SECRET", ""),
		AppURL:       strings.TrimRight(env.String("APP_URL", "http://localhost:8000"), "/"),
	}
}
