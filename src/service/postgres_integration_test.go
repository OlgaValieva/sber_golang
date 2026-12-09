package service

import (
 "context"
 "database/sql"
 "errors"
 "os"
 "sync"
 "testing"
 "time"

 "github.com/jmoiron/sqlx"
)

func TestPostgresStore(t *testing.T){
 dsn:=os.Getenv("TEST_DATABASE_URL")
 if dsn==""{t.Skip("TEST_DATABASE_URL is not set")}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
 defer cancel()
 db,err:=sqlx.ConnectContext(ctx,"postgres",dsn)
 if err!=nil{t.Fatal("test database connection failed")}
 defer db.Close()
 // Use a dedicated fresh CI database. Never point this test at a real database.
 migration,err:=os.ReadFile("../../migrations/001_reports.sql")
 if err!=nil{t.Fatal(err)}
 if _,err=db.ExecContext(ctx,string(migration));err!=nil{t.Fatal(err)}
 s:=PostgresStore{DB:db}
 if _,err:=s.MaxGap(ctx,1);!errors.Is(err,sql.ErrNoRows){t.Fatalf("expected no rows, got %v",err)}
 var wg sync.WaitGroup
 ids:=make(chan int64,8)
 errs:=make(chan error,8)
 for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();id,err:=s.Create(ctx,"demo",1);if err!=nil{errs<-err;return};ids<-id}()}
 wg.Wait();close(ids);close(errs)
 for err:=range errs{t.Error(err)}
 seen:=map[int64]bool{}
 for id:=range ids{if seen[id]{t.Errorf("duplicate id %d",id)};seen[id]=true;v,err:=s.Get(ctx,id);if err!=nil||v!="demo"{t.Errorf("get: %q %v",v,err)}}
 if len(seen)!=8{t.Fatalf("expected 8 records, got %d",len(seen))}
 if gap,err:=s.MaxGap(ctx,1);err!=nil||gap==""{t.Fatalf("gap=%q err=%v",gap,err)}
}
