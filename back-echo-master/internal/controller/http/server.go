package http

import (
	"context"
	"errors"
	"fmt"
	stdhttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/observability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/admin"
	authusecase "github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/auth"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/availability"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/feedback"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/greeting"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/health"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/inbox"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/listing"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/notification"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/photo"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/profile"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/recurring"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/referral"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/report"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/subscription"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/support"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/trip"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/tutorial"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/usecase/verification"
)

type Server struct {
	cfg    config.Config
	echo   *echo.Echo
	server *stdhttp.Server
	logger zerolog.Logger
}

type Dependencies struct {
	Config          config.Config
	Logger          zerolog.Logger
	MetricsRegistry *prometheus.Registry
	Metrics         *observability.Metrics
	TracerProvider  trace.TracerProvider
	Health          *health.Service
	Greeting        *greeting.Service
	Auth            *authusecase.Service
	TokenManager    *security.TokenManager

	// Safar (Telegram Mini App)
	InitData      *security.InitDataValidator // nil only when dev auth is used locally
	Profiles      *profile.Service
	Listings      *listing.Service
	Support       *support.Service
	Admin         *admin.Service
	Feedback      *feedback.Service
	Trips         *trip.Service
	Reports       *report.Service
	Verifications *verification.Service
	Subscriptions *subscription.Service
	Notifications *notification.Service
	Referrals     *referral.Service
	Recurring     *recurring.Service
	Photos        *photo.Service
	Availability  *availability.Service
	Inbox         *inbox.Service
	Tutorials     *tutorial.Service
}

type authUserResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type authResponse struct {
	AccessToken     string           `json:"access_token"`
	AccessTokenExp  string           `json:"access_token_expires_at"`
	RefreshToken    string           `json:"refresh_token"`
	RefreshTokenExp string           `json:"refresh_token_expires_at"`
	User            authUserResponse `json:"user"`
}

func NewServer(deps Dependencies) *Server {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	for _, mw := range StandardEchoMiddleware(deps.Logger, deps.Metrics.EchoMiddleware(), deps.TracerProvider, deps.Config.HTTP.CORSOrigins) {
		e.Use(mw)
	}

	e.GET("/healthz", func(c echo.Context) error {
		return c.JSON(stdhttp.StatusOK, deps.Health.Liveness())
	})
	e.GET("/readyz", func(c echo.Context) error {
		return c.JSON(stdhttp.StatusOK, deps.Health.Readiness())
	})
	e.GET("/metrics", echo.WrapHandler(promhttp.HandlerFor(deps.MetricsRegistry, promhttp.HandlerOpts{})))

	apiConfig := huma.DefaultConfig(deps.Config.App.Name, deps.Config.App.Version)
	apiConfig.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
		},
		telegramSecurityScheme: {
			Type:        "apiKey",
			In:          "header",
			Name:        "Authorization",
			Description: "Telegram Mini App initData: `tma <initData>`",
		},
	}

	api := humaecho.New(e, apiConfig)
	publicAPI := huma.NewGroup(api, "/v1")
	protectedAPI := huma.NewGroup(api, "/v1")
	telegramAPI := huma.NewGroup(api, "/v1")
	adminAPI := huma.NewGroup(api, "/v1")
	authLoginLimiter := newRateLimiter(deps.Config.HTTP.RateLimit.AuthLogin)
	authRefreshLimiter := newRateLimiter(deps.Config.HTTP.RateLimit.AuthRefresh)

	if globalLimiter := newRateLimiter(deps.Config.HTTP.RateLimit.Global); rateLimitEnabled(deps.Config.HTTP.RateLimit.Global) {
		// Foydalanuvchi bo'yicha (+ IP bo'yicha katta zaxira): bitta IP ostidagi minglab mobil abonent bir-birini bloklamasin
		publicAPI.UseMiddleware(globalLimiter.perUserMiddleware("global"))
		protectedAPI.UseMiddleware(globalLimiter.perUserMiddleware("global"))
		telegramAPI.UseMiddleware(globalLimiter.perUserMiddleware("global"))
		adminAPI.UseMiddleware(globalLimiter.perUserMiddleware("global"))
	}

	protectedAPI.UseMiddleware(RequireAuth(deps.TokenManager))

	registerGreeting(publicAPI, deps.Greeting)
	registerAuthPublic(publicAPI, deps.Auth, authLoginLimiter.middleware("auth-login"), authRefreshLimiter.middleware("auth-refresh"))
	registerAuthProtected(protectedAPI, deps.Auth)

	if deps.Profiles != nil && deps.Listings != nil {
		devAuth := deps.Config.Telegram.DevAuthEnabled(deps.Config.App.Environment)
		isAdmin := deps.Config.Telegram.IsAdmin
		telegramAPI.UseMiddleware(RequireTelegram(deps.InitData, devAuth, deps.Profiles))
		registerSafar(telegramAPI, deps.Profiles, deps.Listings, isAdmin)
		if deps.Feedback != nil {
			registerFeedback(telegramAPI, deps.Feedback)
		}
		if deps.Trips != nil {
			registerTrips(telegramAPI, deps.Trips, isAdmin)
			registerPublicProfiles(telegramAPI, deps.Trips, deps.Photos)
		}
		if deps.Reports != nil {
			registerReports(telegramAPI, deps.Reports)
		}
		if deps.Verifications != nil {
			registerVerification(telegramAPI, deps.Verifications)
		}
		if deps.Subscriptions != nil {
			registerSubscriptions(telegramAPI, deps.Subscriptions)
		}
		if deps.Notifications != nil {
			registerNotifications(telegramAPI, deps.Notifications)
		}
		if deps.Referrals != nil {
			registerReferrals(telegramAPI, deps.Referrals)
		}
		if deps.Recurring != nil {
			registerRecurring(telegramAPI, deps.Recurring)
		}
		if deps.Availability != nil {
			registerAvailability(telegramAPI, deps.Availability)
		}
		if deps.Tutorials != nil {
			registerTutorials(telegramAPI, deps.Tutorials)
		}
		if deps.Photos != nil {
			registerPhotos(telegramAPI, deps.Photos)
			registerMediaPublic(publicAPI, deps.Photos)
		}
		registerRegions(publicAPI)
		registerCatalog(publicAPI)
		if deps.Support != nil {
			registerSupportPublic(publicAPI, deps.Support)
		}
		if deps.Admin != nil && deps.Support != nil {
			adminAPI.UseMiddleware(RequireTelegram(deps.InitData, devAuth, deps.Profiles))
			adminAPI.UseMiddleware(RequireAdmin(isAdmin))
			registerAdmin(adminAPI, deps.Admin, deps.Support, isAdmin)
			registerAdminDemand(adminAPI, deps.Admin)
			registerAdminReports(adminAPI, deps.Admin)
			registerAdminNoShows(adminAPI, deps.Admin)
			registerAdminShares(adminAPI, deps.Admin)
			registerAdminFreeDrivers(adminAPI, deps.Admin)
			if deps.Verifications != nil {
				registerAdminVerifications(adminAPI, deps.Verifications)
			}
			if deps.Referrals != nil {
				registerAdminReferrals(adminAPI, deps.Referrals)
			}
			if deps.Photos != nil {
				registerAdminPhotos(adminAPI, deps.Photos)
			}
			if deps.Inbox != nil {
				registerAdminInbox(adminAPI, deps.Inbox)
			}
		}
	}

	srv := &stdhttp.Server{
		Addr:         fmt.Sprintf("%s:%d", deps.Config.HTTP.Host, deps.Config.HTTP.Port),
		Handler:      e,
		ReadTimeout:  time.Duration(deps.Config.HTTP.ReadTimeoutSec) * time.Second,
		WriteTimeout: time.Duration(deps.Config.HTTP.WriteTimeoutSec) * time.Second,
		IdleTimeout:  time.Duration(deps.Config.HTTP.IdleTimeoutSec) * time.Second,
	}

	return &Server{
		cfg:    deps.Config,
		echo:   e,
		server: srv,
		logger: deps.Logger,
	}
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		if err := s.echo.StartServer(s.server); err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
	case err, ok := <-errCh:
		if ok && err != nil {
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.echo.Shutdown(shutdownCtx)
}

func registerGreeting(api huma.API, svc *greeting.Service) {
	type GreetingInput struct {
		Name string `path:"name" maxLength:"128" example:"world" doc:"Name to greet"`
	}
	type GreetingOutput struct {
		Body struct {
			Message string `json:"message" example:"Hello, world!"`
		}
	}

	Register(api, huma.Operation{
		OperationID: "get-greeting",
		Method:      stdhttp.MethodGet,
		Path:        "/greetings/{name}",
		Summary:     "Get a greeting message",
		Tags:        []string{"greeting"},
	}, func(ctx context.Context, input *GreetingInput) (*GreetingOutput, error) {
		out := &GreetingOutput{}
		out.Body.Message = svc.Greet(input.Name)
		return out, nil
	})
}

func registerAuthPublic(
	api huma.API,
	svc *authusecase.Service,
	loginLimiter func(huma.Context, func(huma.Context)),
	refreshLimiter func(huma.Context, func(huma.Context)),
) {
	type LoginRequest struct {
		Email    string `json:"email" format:"email" example:"admin@example.com"`
		Password string `json:"password" minLength:"8" example:"changeme123"`
	}
	type LoginInput struct {
		Body LoginRequest
	}
	type LoginOutput struct {
		Body authResponse
	}
	type RefreshRequest struct {
		RefreshToken string `json:"refresh_token"`
	}
	type RefreshInput struct {
		Body RefreshRequest
	}
	type RefreshOutput struct {
		Body authResponse
	}

	Register(api, huma.Operation{
		OperationID: "login",
		Method:      stdhttp.MethodPost,
		Path:        "/auth/login",
		Summary:     "Login with email and password",
		Tags:        []string{"auth"},
		Middlewares: huma.Middlewares{loginLimiter},
	}, func(ctx context.Context, input *LoginInput) (*LoginOutput, error) {
		tokens, err := svc.Login(ctx, input.Body.Email, input.Body.Password, authusecase.DeviceMetadata{})
		if err != nil {
			return nil, huma.Error401Unauthorized("invalid credentials")
		}

		out := &LoginOutput{}
		fillAuthResponse(&out.Body, tokens)
		return out, nil
	})

	Register(api, huma.Operation{
		OperationID: "refresh-token",
		Method:      stdhttp.MethodPost,
		Path:        "/auth/refresh",
		Summary:     "Refresh access token using refresh token",
		Tags:        []string{"auth"},
		Middlewares: huma.Middlewares{refreshLimiter},
	}, func(ctx context.Context, input *RefreshInput) (*RefreshOutput, error) {
		tokens, err := svc.Refresh(ctx, input.Body.RefreshToken, authusecase.DeviceMetadata{})
		if err != nil {
			return nil, huma.Error401Unauthorized("invalid refresh token")
		}

		out := &RefreshOutput{}
		fillAuthResponse(&out.Body, tokens)
		return out, nil
	})
}

func registerAuthProtected(api huma.API, svc *authusecase.Service) {
	type LogoutRequest struct {
		RefreshToken string `json:"refresh_token"`
	}
	type LogoutInput struct {
		Body LogoutRequest
	}
	type LogoutOutput struct {
		Body struct {
			Message string `json:"message"`
		}
	}
	type MeOutput struct {
		Body struct {
			ID          string `json:"id"`
			Email       string `json:"email"`
			DisplayName string `json:"display_name"`
		}
	}

	Register(api, BearerOperation(huma.Operation{
		OperationID: "logout",
		Method:      stdhttp.MethodPost,
		Path:        "/auth/logout",
		Summary:     "Revoke a refresh token",
		Tags:        []string{"auth"},
	}), func(ctx context.Context, input *LogoutInput) (*LogoutOutput, error) {
		if _, ok := PrincipalFromContext(ctx); !ok {
			return nil, huma.Error401Unauthorized("missing principal")
		}
		if err := svc.Logout(ctx, input.Body.RefreshToken); err != nil {
			return nil, huma.Error401Unauthorized("invalid refresh token")
		}

		out := &LogoutOutput{}
		out.Body.Message = "logged out"
		return out, nil
	})

	Register(api, BearerOperation(huma.Operation{
		OperationID: "get-me",
		Method:      stdhttp.MethodGet,
		Path:        "/auth/me",
		Summary:     "Get the authenticated principal",
		Tags:        []string{"auth"},
	}), func(ctx context.Context, _ *struct{}) (*MeOutput, error) {
		principal, ok := PrincipalFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("missing principal")
		}

		current, err := svc.Me(ctx, principal)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to fetch principal")
		}

		out := &MeOutput{}
		out.Body.ID = current.UserID.String()
		out.Body.Email = current.Email
		out.Body.DisplayName = current.DisplayName
		return out, nil
	})
}

func fillAuthResponse(out *authResponse, tokens authusecase.Tokens) {
	out.AccessToken = tokens.AccessToken
	out.AccessTokenExp = tokens.AccessTokenExp.Format(time.RFC3339)
	out.RefreshToken = tokens.RefreshToken
	out.RefreshTokenExp = tokens.RefreshTokenExp.Format(time.RFC3339)
	out.User.ID = tokens.Principal.UserID.String()
	out.User.Email = tokens.Principal.Email
	out.User.DisplayName = tokens.Principal.DisplayName
}
