package service

import (
 "context"
 "database/sql"
 "errors"
 "net/http"
 "time"

 "test/src/config"

 "github.com/gin-gonic/gin"
 "github.com/jmoiron/sqlx"
 _ "github.com/lib/pq"
)

type ReportStore interface {
 Get(context.Context, int64) (string, error)
 Create(context.Context, string, int64) (int64, error)
 MaxGap(context.Context, int64) (string, error)
}

type PostgresStore struct { DB *sqlx.DB }

func (s PostgresStore) Get(ctx context.Context, id int64) (string, error) {
 var value string
 err := s.DB.GetContext(ctx, &value, "SELECT report_info FROM reports WHERE report_id = $1", id)
 return value, err
}

func (s PostgresStore) Create(ctx context.Context, info string, model int64) (int64, error) {
 var id int64
 err := s.DB.GetContext(ctx, &id, "INSERT INTO reports (report_info, model_id) VALUES ($1, $2) RETURNING report_id", info, model)
 return id, err
}

func (s PostgresStore) MaxGap(ctx context.Context, model int64) (string, error) {
 var gap sql.NullString
 err := s.DB.GetContext(ctx, &gap, "SELECT MAX(gap)::text FROM (SELECT creation_time - LAG(creation_time) OVER (ORDER BY creation_time, report_id) AS gap FROM reports WHERE model_id = $1) AS intervals", model)
 if err != nil { return "", err }
 if !gap.Valid { return "", sql.ErrNoRows }
 return gap.String, nil
}

func Router(store ReportStore) *gin.Engine {
 r := gin.New()
 r.Use(gin.Recovery())
 h := handler{store: store}
 r.GET("/api/v1/get_report", h.get)
 r.POST("/api/v1/set_report", h.create)
 r.GET("/api/v1/get_observation_time", h.gap)
 return r
}

func Run(ctx context.Context) error {
 cfg, err := config.Load()
 if err != nil { return err }
 startup, cancel := context.WithTimeout(ctx, 10*time.Second)
 defer cancel()
 db, err := sqlx.ConnectContext(startup, "postgres", cfg.DatabaseURL)
 if err != nil { return errors.New("database connection failed") }
 defer db.Close()
 db.SetMaxOpenConns(10)
 db.SetMaxIdleConns(5)
 db.SetConnMaxLifetime(30*time.Minute)
 srv := &http.Server{Addr: ":"+cfg.Port, Handler: Router(PostgresStore{DB:db}), ReadHeaderTimeout:5*time.Second, ReadTimeout:15*time.Second, WriteTimeout:15*time.Second, IdleTimeout:60*time.Second, MaxHeaderBytes:1<<20}
 done := make(chan error,1)
 go func(){ done <- srv.ListenAndServe() }()
 select {
 case err := <-done:
  if errors.Is(err,http.ErrServerClosed) { return nil }; return err
 case <-ctx.Done():
  shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
  defer stop()
  if err := srv.Shutdown(shutdown); err != nil { _ = srv.Close(); return err }
  err := <-done
  if errors.Is(err,http.ErrServerClosed) { return nil }; return err
 }
}
