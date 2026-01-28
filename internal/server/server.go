package server

import (
	"SOCIAL/docs"
	"SOCIAL/internal/api/handler"
	Middleware "SOCIAL/internal/api/middleware"
	"SOCIAL/internal/auth"
	"SOCIAL/internal/configs"
	"SOCIAL/internal/db"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/mailer"
	"SOCIAL/internal/service"
	"SOCIAL/internal/store"
	"SOCIAL/internal/store/cache"
	"github.com/redis/go-redis/v9"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

const version = "1.1.0"

type Server struct {
	config        *configs.Config
	store         *store.Storage
	cache         *cache.Storage
	logHelper     *logger.LogHelper
	service       *service.Service
	mailer        mailer.Client
	authenticator auth.Authenticator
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
	if err != nil {
		logHelper.Logger.Fatal(err)
	}
	jwtAuthenticator := auth.NewJWTAuthenticator(
		cfg.Auth.TokenAuthConfig.Secret,
		cfg.Auth.TokenAuthConfig.Iss,
		cfg.Auth.TokenAuthConfig.Iss,
	)
	svc := service.NewService(storage, cacheStorage)

	srv := &Server{
		config:        cfg,
		store:         storage,
		cache:         cacheStorage,
		logHelper:     logHelper,
		service:       svc,
		mailer:        mailerClient,
		authenticator: jwtAuthenticator,
	}
	return srv, nil
}
func (srv *Server) Mount() http.Handler {
	h := &handler.Handler{
		LogHelper:     srv.logHelper,
		Service:       srv.service,
		Config:        srv.config,
		Mailer:        srv.mailer,
		Authenticator: srv.authenticator,
	}

	m := Middleware.NewAuthMiddleware(srv.authenticator, srv.logHelper, srv.config, srv.service)
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/v1", func(r chi.Router) {
		r.With(m.BasicAuthMiddleware()).Get("/health", h.HealthCheckHandler)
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
				r.Put("/follow", h.FollowUserHandler)
				r.Put("/unfollow", h.UnfollowUserHandler)
			})
			r.Group(func(r chi.Router) {
				r.Use(m.AuthTokenMiddleware)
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
	docs.SwaggerInfo.Host = srv.config.ApiUrl
	docs.SwaggerInfo.BasePath = "/v1"
	server := &http.Server{
		Addr:         srv.config.Addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}
	srv.logHelper.Logger.Infow("server has started", "addr", srv.config.Addr, "env", srv.config.Env)
	defer func(Logger *zap.SugaredLogger) {
		err := Logger.Sync()
		if err != nil {

		}
	}(srv.logHelper.Logger)
	defer srv.store.CloseDb()
	err := server.ListenAndServe()
	if err != nil {
		return err
	}
	return nil
}
