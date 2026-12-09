package service

import (
 "context"
 "database/sql"
 "errors"
 "net/http/httptest"
 "strings"
 "testing"
)

type fakeStore struct { err error }
func (f fakeStore) Get(context.Context,int64)(string,error){return "demo",f.err}
func (f fakeStore) Create(context.Context,string,int64)(int64,error){return 42,f.err}
func (f fakeStore) MaxGap(context.Context,int64)(string,error){return "1 day",f.err}

func TestRoutes(t *testing.T){
 for _,tc:=range []struct{name,method,path,body string;err error;status int;want string}{
 {"get","GET","/api/v1/get_report?report_id=1","",nil,200,"demo"},
 {"invalid id","GET","/api/v1/get_report?report_id=-1","",nil,400,"positive"},
 {"missing","GET","/api/v1/get_report?report_id=1","",sql.ErrNoRows,404,"not found"},
 {"create","POST","/api/v1/set_report",`{"report_info":"demo","model_id":1}`,nil,201,`"report_id":42`},
 {"invalid body","POST","/api/v1/set_report",`{"report_info":"","model_id":0}`,nil,400,"required"},
 {"trailing JSON","POST","/api/v1/set_report",`{"report_info":"demo","model_id":1} {}`,nil,400,"one JSON"},
 {"gap","GET","/api/v1/get_observation_time?model_id=1","",nil,200,"1 day"},
 {"database error","GET","/api/v1/get_report?report_id=1","",errors.New("private database detail"),500,"Database operation failed"},
 } {
 t.Run(tc.name,func(t *testing.T){
 r:=httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body))
 r.Header.Set("Content-Type","application/json")
 w:=httptest.NewRecorder()
 Router(fakeStore{tc.err}).ServeHTTP(w,r)
 if w.Code!=tc.status || !strings.Contains(w.Body.String(),tc.want) || strings.Contains(w.Body.String(),"private database detail"){t.Fatalf("status=%d body=%s",w.Code,w.Body.String())}
 })
 }
}
