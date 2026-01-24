package server

import (
	"SOCIAL/docs"
	"SOCIAL/internal/api/handler"
	Middleware "SOCIAL/internal/api/middleware"
	"SOCIAL/internal/configs"
	"SOCIAL/internal/db"
	"SOCIAL/internal/logger"
	"SOCIAL/internal/mailer"
	"SOCIAL/internal/service"
	"SOCIAL/internal/store"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

const version = "1.1.0"

type Server struct {
	Config    *configs.Config
	Store     *store.Storage
	LogHelper *logger.LogHelper
	Service   *service.Service
	mailer    mailer.Client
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
	//mailerClient := mailer.NewSendgrid(cfg.Mail.SendGrid.ApiKey, cfg.Mail.FromEmail)
	mailerClient, err := mailer.NewMailTrapClient(cfg.Mail.MailTrap.ApiKey, cfg.Mail.FromEmail)
	if err != nil {
		logHelper.Logger.Fatal(err)
	}

	svc := service.NewService(storage)

	srv := &Server{
		Config:    cfg,
		Store:     storage,
		LogHelper: logHelper,
		Service:   svc,
		mailer:    mailerClient,
	}
	return srv, nil
}
func (srv *Server) Mount() http.Handler {
	h := &handler.Handler{
		LogHelper: srv.LogHelper,
		Service:   srv.Service,
		Config:    srv.Config,
		Mailer:    srv.mailer,
	}
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/v1", func(r chi.Router) {
		r.With(Middleware.BasicAuthMiddleware(srv.Config.Auth.BasicAuthConfig.Username, srv.Config.Auth.BasicAuthConfig.Password, srv.LogHelper)).Get("/health", h.HealthCheckHandler)
		r.Get("/swagger/*", httpSwagger.WrapHandler)
		r.Route("/posts", func(r chi.Router) {
			r.Post("/", h.CreatePostHandler)
			r.Route("/{postID}", func(r chi.Router) {
				r.Use(h.PostContextMiddleware)
				r.Get("/", h.GetPostHandler)
				r.Post("/comments", h.CreateCommentHandler)
				r.Delete("/", h.DeletePostHandler) //Currently anyone can delete posts this will change after user auth
				r.Patch("/", h.UpdatePostHandler)
			})
		})

		r.Route("/users", func(r chi.Router) {
			r.Put("/activate/{token}", h.ActivateUserHandler)
			//r.Post("/", app.createUserHandler)
			r.Route("/{userID}", func(r chi.Router) {
				r.Use(h.UserContextMiddleware)
				r.Get("/", h.GetUserHandler)
				r.Put("/follow", h.FollowUserHandler)
				r.Put("/unfollow", h.UnfollowUserHandler)
			})
			r.Group(func(r chi.Router) {
				r.Get("/feed", h.GetUserFeedHandler)
			})
		})

		//Public routes
		r.Route("/authentication", func(r chi.Router) {
			r.Post("/user", h.RegisterUserHandler)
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
	srv.LogHelper.Logger.Infow("server has started", "addr", srv.Config.Addr, "env", srv.Config.Env)
	defer func(Logger *zap.SugaredLogger) {
		err := Logger.Sync()
		if err != nil {

		}
	}(srv.LogHelper.Logger)
	defer srv.Store.CloseDb()
	err := server.ListenAndServe()
	if err != nil {
		return err
	}
	return nil
}
