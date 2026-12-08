package main

import (
	"context"
	"fmt"
	"os"
	"time"
	"user-management-go/internal/localmcp"
)

func main() {
	failed := false
	for _, check := range []struct{ name, url, tool string }{
		{"postgres", "http://mcp-postgres:8080/mcp", "postgres_ping"},
		{"redis", "http://mcp-redis:8080/mcp", "redis_ping"},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := localmcp.Ping(ctx, check.url, check.tool)
		cancel()
		status := "berhasil"
		if err != nil {
			status = "gagal"
			failed = true
		}
		fmt.Printf("- mcp %s %s\n", check.name, status)
	}
	if failed {
		os.Exit(1)
	}
}
