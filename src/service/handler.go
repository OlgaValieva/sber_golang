package service

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "strconv"
 "strings"
 "time"

 "github.com/gin-gonic/gin"
)

type handler struct { store ReportStore }

func positiveID(raw string) (int64, bool) {
 id, err := strconv.ParseInt(raw,10,64)
 return id, err == nil && id > 0
}

func fail(c *gin.Context, status int, message string) {
 c.JSON(status, gin.H{"error_msg":message})
}

func storageError(c *gin.Context, err error) {
 switch {
 case errors.Is(err,sql.ErrNoRows): fail(c,404,"Report or observation interval not found")
 case errors.Is(err,context.DeadlineExceeded): fail(c,503,"Database operation timed out")
 default: fail(c,500,"Database operation failed")
 }
}

func (h handler) get(c *gin.Context) {
 id, ok := positiveID(c.Query("report_id"))
 if !ok { fail(c,400,"report_id must be a positive integer"); return }
 ctx,cancel := context.WithTimeout(c.Request.Context(),5*time.Second); defer cancel()
 info,err := h.store.Get(ctx,id)
 if err != nil { storageError(c,err); return }
 c.JSON(200,gin.H{"error_msg":"","report_info":info})
}

func (h handler) create(c *gin.Context) {
 c.Request.Body = http.MaxBytesReader(c.Writer,c.Request.Body,1<<20)
 var body struct {
 ReportInfo string `json:"report_info"`
 ModelID int64 `json:"model_id"`
 }
 d := json.NewDecoder(c.Request.Body)
 d.DisallowUnknownFields()
 if err := d.Decode(&body); err != nil { fail(c,400,"Invalid JSON body"); return }
 if err := d.Decode(new(any)); err != io.EOF { fail(c,400,"Expected one JSON object"); return }
 if body.ModelID <= 0 || strings.TrimSpace(body.ReportInfo)=="" || len(body.ReportInfo)>10000 { fail(c,400,"Positive model_id and non-empty report_info (up to 10000 bytes) required"); return }
 ctx,cancel := context.WithTimeout(c.Request.Context(),5*time.Second); defer cancel()
 id,err := h.store.Create(ctx,body.ReportInfo,body.ModelID)
 if err != nil { storageError(c,err); return }
 c.JSON(201,gin.H{"error_msg":"","report_id":id})
}

func (h handler) gap(c *gin.Context) {
 id,ok := positiveID(c.Query("model_id"))
 if !ok { fail(c,400,"model_id must be a positive integer"); return }
 ctx,cancel := context.WithTimeout(c.Request.Context(),5*time.Second); defer cancel()
 gap,err := h.store.MaxGap(ctx,id)
 if err != nil { storageError(c,err); return }
 c.JSON(200,gin.H{"error_msg":"","max_observation_period":gap})
}
