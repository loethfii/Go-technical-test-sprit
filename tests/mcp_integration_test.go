package tests

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/redis/go-redis/v9"
	"user-management-go/internal/localmcp"
)

func mcpConnect(t *testing.T, endpoint string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "integration-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}
func mcpCall(t *testing.T, session *mcp.ClientSession, name string, args any, shouldError bool) *mcp.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError != shouldError {
		t.Fatalf("%s: isError=%v, expected %v", name, result.IsError, shouldError)
	}
	return result
}
func TestPostgresMCPProtocolAndReadOnlyQueries(t *testing.T) {
	// This suite refuses non-test databases and installs schema using the shared isolated fixture.
	client := integrationClient(t)
	_ = client
	parsed, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Set("default_query_exec_mode", "cache_describe")
	parsed.RawQuery = q.Encode()
	db, err := sql.Open("pgx", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := httptest.NewServer(localmcp.Handler(localmcp.PostgresServer(db), db.PingContext))
	defer server.Close()
	session := mcpConnect(t, server.URL+"/mcp")
	result := mcpCall(t, session, "postgres_ping", map[string]any{}, false)
	encoded, _ := json.Marshal(result.StructuredContent)
	var ping localmcp.PostgresPing
	if err := json.Unmarshal(encoded, &ping); err != nil {
		t.Fatal(err)
	}
	if ping.Status != "ok" || ping.Database != "meeting_room_api_test" {
		t.Fatalf("unexpected database identity: %+v", ping)
	}
	mcpCall(t, session, "postgres_schema", map[string]any{}, false)
	result = mcpCall(t, session, "postgres_query", map[string]any{"sql": "SELECT generate_series(1,5) AS n", "limit": 2}, false)
	encoded, _ = json.Marshal(result.StructuredContent)
	var rows localmcp.QueryResult
	if err := json.Unmarshal(encoded, &rows); err != nil {
		t.Fatal(err)
	}
	if !rows.Truncated || len(rows.Rows) != 2 {
		t.Fatalf("row limit not enforced: %+v", rows)
	}
	// Use a uniquely named ordinary table; CREATE must fail and leave no table behind.
	table := "mcp_write_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	mcpCall(t, session, "postgres_query", map[string]any{"sql": "CREATE TABLE " + table + " (id integer)"}, true)
	mcpCall(t, session, "postgres_query", map[string]any{"sql": "SET TRANSACTION READ WRITE"}, true)
	if err := localmcp.Ping(context.Background(), server.URL+"/mcp", "postgres_ping"); err != nil {
		t.Fatal(err)
	}
}
func TestRedisMCPProtocol(t *testing.T) {
	address := os.Getenv("TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("Set TEST_REDIS_ADDR for read-only local Redis MCP integration tests")
	}
	client := redis.NewClient(&redis.Options{Addr: address})
	defer client.Close()
	server := httptest.NewServer(localmcp.Handler(localmcp.RedisServer(client), func(ctx context.Context) error { return client.Ping(ctx).Err() }))
	defer server.Close()
	session := mcpConnect(t, server.URL+"/mcp")
	result := mcpCall(t, session, "redis_ping", map[string]any{}, false)
	encoded, _ := json.Marshal(result.StructuredContent)
	var ping localmcp.RedisPing
	if err := json.Unmarshal(encoded, &ping); err != nil {
		t.Fatal(err)
	}
	if ping.Status != "PONG" {
		t.Fatalf("unexpected redis ping: %+v", ping)
	}
	key := "mcp-read-only-test:" + uuid.NewString()
	mcpCall(t, session, "redis_scan", map[string]any{"pattern": key}, false)
	mcpCall(t, session, "redis_get", map[string]any{"key": key}, false)
	if err := localmcp.Ping(context.Background(), server.URL+"/mcp", "redis_ping"); err != nil {
		t.Fatal(err)
	}
	client.Close()
	// Transport is still reachable, but a failed backend must never report a successful ping.
	mcpCall(t, session, "redis_ping", map[string]any{}, true)
	if err := localmcp.Ping(context.Background(), server.URL+"/mcp", "redis_ping"); err == nil {
		t.Fatal("backend failure reported as MCP success")
	}
}
