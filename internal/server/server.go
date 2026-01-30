package server

import (
	"github.com/shinnigami911/SocialNetwork/docs"
	"github.com/shinnigami911/SocialNetwork/internal/api/handler"
	Middleware "github.com/shinnigami911/SocialNetwork/internal/api/middleware"
	"github.com/shinnigami911/SocialNetwork/internal/auth"
	"github.com/shinnigami911/SocialNetwork/internal/configs"
	"github.com/shinnigami911/SocialNetwork/internal/db"
	"github.com/shinnigami911/SocialNetwork/internal/env"
	"github.com/shinnigami911/SocialNetwork/internal/logger"
	"github.com/shinnigami911/SocialNetwork/internal/mailer"
	"github.com/shinnigami911/SocialNetwork/internal/ratelimiter"
	"github.com/shinnigami911/SocialNetwork/internal/service"
	"github.com/shinnigami911/SocialNetwork/internal/store"
	"github.com/shinnigami911/SocialNetwork/internal/store/cache"
	"context"
	"errors"
	"expvar"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/go-chi/cors"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

const version = "1.1.0"

type Server struct {
	Config        *configs.Config
	Store         *store.Storage
	Cache         *cache.Storage
	LogHelper     *logger.LogHelper
	Service       *service.Service
	mailer        mailer.Client
	Authenticator auth.Authenticator
	RateLimiter   ratelimiter.Limiter
}

func NewServer() (*Server, error) {
	cfg, err := configs.LoadConfig()
	if err != nil {
		return nil, err
	}

	//Logger
	logHelper := logger.NewLogger()

	//Database
	dab, err := db.NewDbConnection(cfg)
	if err != nil {
		defer dab.Close()
		logHelper.Logger.Fatal(err)
	}
	logHelper.Logger.Info("Database Connection Pool established")

	storage := store.NewStorage(dab)
	//cache
	var rdb *redis.Client
	if cfg.Rediscfg.Enabled {
		rdb = cache.NewRedisClient(cfg.Rediscfg.Addr, cfg.Rediscfg.Password, cfg.Rediscfg.Db)
		logHelper.Logger.Info("redis cache Connection established")
	}
	cacheStorage := cache.NewRedisStorage(rdb)
	//mailerClient := mailer.NewSendgrid(cfg.Mail.SendGrid.ApiKey, cfg.Mail.FromEmail)
	mailerClient, err := mailer.NewMailTrapClient(cfg.Mail.MailTrap.ApiKey, cfg.Mail.FromEmail)

	// Rate limiter
	rateLimiter := ratelimiter.NewFixedWindowLimiter(
		cfg.RateLimiterConfig.RequestsPerTimeFrame,
		cfg.RateLimiterConfig.TimeFrame,
	)

	if err != nil {
		logHelper.Logger.Fatal(err)
	}
	jwtAuthenticator := auth.NewJWTAuthenticator(
		cfg.Auth.TokenAuthConfig.Secret,
		cfg.Auth.TokenAuthConfig.Iss,
		cfg.Auth.TokenAuthConfig.Iss,
	)
	svc := service.NewService(storage, cacheStorage)

	//server stats
	expvar.NewString("version").Set(version)
	expvar.Publish("database", expvar.Func(func() any {
		return dab.Stats()
	}))
	expvar.Publish("goroutines", expvar.Func(func() any {
		return runtime.NumGoroutine()
	}))

	srv := &Server{
		Config:        cfg,
		Store:         storage,
		Cache:         cacheStorage,
		LogHelper:     logHelper,
		Service:       svc,
		mailer:        mailerClient,
		Authenticator: jwtAuthenticator,
		RateLimiter:   rateLimiter,
	}
	return srv, nil
}
func (srv *Server) Mount() http.Handler {
	h := &handler.Handler{
		LogHelper:     srv.LogHelper,
		Service:       srv.Service,
		Config:        srv.Config,
		Mailer:        srv.mailer,
		Authenticator: srv.Authenticator,
	}

	m := Middleware.NewMiddleware(srv.Authenticator, srv.LogHelper, srv.Config, srv.Service, srv.RateLimiter)
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{env.GetString("CORS_ALLOWED_ORIGIN", "http://localhost:5173")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))
	if srv.Config.RateLimiterConfig.Enabled {
		r.Use(m.RateLimiterMiddleware)
	}

	r.Route("/v1", func(r chi.Router) {
		//Server Ops
		r.Get("/health", h.HealthCheckHandler)
		r.With(m.BasicAuthMiddleware()).Get("/debug/vars", expvar.Handler().ServeHTTP)

		r.Get("/swagger/*", httpSwagger.WrapHandler)
		r.Route("/posts", func(r chi.Router) {
			r.Use(m.AuthTokenMiddleware)
			r.Post("/", h.CreatePostHandler)
			r.Route("/{postID}", func(r chi.Router) {
				r.Use(h.PostContextMiddleware)
				r.Get("/", h.GetPostHandler)
				r.Post("/comments", h.CreateCommentHandler)
				r.Delete("/", m.CheckPostOwnership("admin", h.DeletePostHandler)) //Currently anyone can delete posts this will change after user auth
				r.Patch("/", m.CheckPostOwnership("moderator", h.UpdatePostHandler))
			})
		})

		r.Route("/users", func(r chi.Router) {
			r.Put("/activate/{token}", h.ActivateUserHandler)
			//r.Post("/", app.createUserHandler)
			r.Route("/{userID}", func(r chi.Router) {
				r.Use(m.AuthTokenMiddleware)
				r.Get("/", h.GetUserHandler)
				r.Get("/posts", h.GetUserPostsHandler)
				r.Put("/follow", h.FollowUserHandler)
				r.Put("/unfollow", h.UnfollowUserHandler)
			})
			r.Group(func(r chi.Router) {
				r.Use(m.AuthTokenMiddleware)
				r.Patch("/update", h.UpdateUserHandler)
				r.Get("/feed", h.GetUserFeedHandler)
			})
		})

		//Public routes
		r.Route("/authentication", func(r chi.Router) {
			r.Post("/user", h.RegisterUserHandler)
			r.Post("/token", h.CreateTokenHandler)
		})
	})

	return r
}

func (srv *Server) Run(mux http.Handler) error {
	// Docs
	docs.SwaggerInfo.Version = version
	docs.SwaggerInfo.Host = srv.Config.ApiUrl
	docs.SwaggerInfo.BasePath = "/v1"
	server := &http.Server{
		Addr:         srv.Config.Addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}
	shutdown := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)

		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.LogHelper.Logger.Infow("signal caught", "signal", s.String())
		shutdown <- server.Shutdown(ctx)
	}()
	srv.LogHelper.Logger.Infow("server has started", "addr", srv.Config.Addr, "env", srv.Config.Env)
	defer func(Logger *zap.SugaredLogger) {
		err := Logger.Sync()
		if err != nil {

		}
	}(srv.LogHelper.Logger)
	defer srv.Store.CloseDb()
	err := server.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	err = <-shutdown
	if err != nil {
		return err
	}
	srv.LogHelper.Logger.Infow("server has stopped", "addr", srv.Config.Addr, "env", srv.Config.Env)
	return nil
}
