package http

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/security"
)

type principalContextKey string

const principalKey principalContextKey = "principal"

func StandardEchoMiddleware(logger zerolog.Logger, metrics echo.MiddlewareFunc, tracerProvider trace.TracerProvider, corsOrigins []string) []echo.MiddlewareFunc {
	return []echo.MiddlewareFunc{
		echoMiddleware.Recover(),
		echoMiddleware.RequestID(),
		echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
			AllowOrigins: corsOrigins,
			AllowHeaders: []string{echo.HeaderContentType, echo.HeaderAuthorization, echo.HeaderXRequestID, echo.HeaderAcceptEncoding, "Accept-Language"},
			AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		}),
		RequestLogger(logger),
		TraceRequests(tracerProvider),
		metrics,
	}
}

func RequestLogger(logger zerolog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)

			logger.Info().
				Str("method", c.Request().Method).
				Str("path", c.Path()).
				Int("status", c.Response().Status).
				Dur("duration", time.Since(start)).
				Str("request_id", c.Response().Header().Get(echo.HeaderXRequestID)).
				Msg("http request")

			return err
		}
	}
}

func TraceRequests(provider trace.TracerProvider) echo.MiddlewareFunc {
	tracer := provider.Tracer("http")

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx, span := tracer.Start(c.Request().Context(), c.Request().Method+" "+c.Path())
			defer span.End()

			c.SetRequest(c.Request().WithContext(ctx))

			err := next(c)
			if err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
				return err
			}

			span.SetAttributes(
				attribute.String("http.method", c.Request().Method),
				attribute.String("http.route", c.Path()),
				attribute.Int("http.status_code", c.Response().Status),
			)
			c.Response().Header().Set("X-Trace-ID", span.SpanContext().TraceID().String())

			return nil
		}
	}
}

func RequireAuth(tokens *security.TokenManager) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		authHeader := strings.TrimSpace(ctx.Header(echo.HeaderAuthorization))
		if authHeader == "" {
			writeUnauthorized(ctx, "missing authorization header")
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			writeUnauthorized(ctx, "expected bearer token")
			return
		}

		principal, err := tokens.ParseAccessToken(token)
		if err != nil {
			writeUnauthorized(ctx, "invalid bearer token")
			return
		}

		next(huma.WithValue(ctx, principalKey, principal))
	}
}

func PrincipalFromContext(ctx context.Context) (entity.Principal, bool) {
	principal, ok := ctx.Value(principalKey).(entity.Principal)
	return principal, ok
}

func writeUnauthorized(ctx huma.Context, detail string) {
	ctx.SetStatus(http.StatusUnauthorized)
	ctx.SetHeader(echo.HeaderContentType, "application/problem+json")
	_, _ = fmt.Fprintf(ctx.BodyWriter(), `{"title":"Unauthorized","status":401,"detail":"%s"}`, detail)
}
