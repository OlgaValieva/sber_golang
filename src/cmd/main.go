package main

import (
 "context"
 "log"
 "os"
 "os/signal"
 "syscall"

 "test/src/service"
)

func main() {
 ctx,stop := signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
 defer stop()
 if err:=service.Run(ctx); err!=nil { log.Fatal(err) }
}
