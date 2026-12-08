// Package localmcp exposes configured PostgreSQL and Redis data through the MCP Streamable HTTP protocol.
package localmcp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/redis/go-redis/v9"
)

type Empty struct{}
type PostgresPing struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Schema   string `json:"schema"`
}
type RedisPing struct {
	Status string `json:"status"`
}
type QueryInput struct {
	SQL   string `json:"sql" jsonschema:"A single read-only SQL statement against the configured PostgreSQL database"`
	Limit int    `json:"limit,omitempty" jsonschema:"Maximum returned rows, default 100, maximum 1000"`
}
type QueryResult struct {
	Columns   []string         `json:"columns"`
	Rows      []map[string]any `json:"rows"`
	Truncated bool             `json:"truncated"`
}

func query(ctx context.Context, db *sql.DB, in QueryInput) (QueryResult, error) {
	out := QueryResult{Rows: []map[string]any{}}
	if in.SQL == "" || len(in.SQL) > 10000 {
		return out, errors.New("sql must contain 1 to 10000 bytes")
	}
	limit := in.Limit
	if limit == 0 {
		limit = 100
	}
	if limit < 1 || limit > 1000 {
		return out, errors.New("limit must be between 1 and 1000")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return out, errors.New("configured PostgreSQL is unavailable")
	}
	defer tx.Rollback()
	// Start a query before accepting user SQL: PostgreSQL then forbids switching the transaction to read-write.
	var one int
	if err := tx.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		return out, errors.New("configured PostgreSQL is unavailable")
	}
	rows, err := tx.QueryContext(ctx, in.SQL)
	if err != nil {
		return out, errors.New("query failed: only read-only SQL is allowed; check the statement and database availability")
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return out, err
	}
	out.Columns = columns
	for rows.Next() {
		if len(out.Rows) == limit {
			out.Truncated = true
			break
		}
		values := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return out, errors.New("could not read query result")
		}
		row := map[string]any{}
		for i, name := range columns {
			value := values[i]
			if b, ok := value.([]byte); ok {
				value = string(b)
			}
			row[name] = value
		}
		out.Rows = append(out.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return out, errors.New("query failed or exceeded its timeout")
	}
	return out, nil
}

func PostgresServer(db *sql.DB) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "local_postgres", Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "postgres_ping", Description: "Verify the configured PostgreSQL connection and return database/schema identity", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, _ *mcp.CallToolRequest, _ Empty) (*mcp.CallToolResult, PostgresPing, error) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		out := PostgresPing{Status: "ok"}
		err := db.QueryRowContext(ctx, "SELECT current_database(), current_schema()").Scan(&out.Database, &out.Schema)
		if err != nil {
			return nil, PostgresPing{}, errors.New("configured PostgreSQL ping failed")
		}
		return nil, out, nil
	})
	mcp.AddTool(server, &mcp.Tool{Name: "postgres_query", Description: "Run bounded read-only SQL against configured PostgreSQL; writes are rejected by a read-only transaction", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, _ *mcp.CallToolRequest, in QueryInput) (*mcp.CallToolResult, QueryResult, error) {
		out, err := query(ctx, db, in)
		return nil, out, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "postgres_schema", Description: "Inspect columns of tables in the current configured PostgreSQL schema", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, _ *mcp.CallToolRequest, _ Empty) (*mcp.CallToolResult, QueryResult, error) {
		out, err := query(ctx, db, QueryInput{SQL: "SELECT table_name, column_name, data_type, is_nullable FROM information_schema.columns WHERE table_schema = current_schema() ORDER BY table_name, ordinal_position", Limit: 1000})
		return nil, out, err
	})
	return server
}

type ScanInput struct {
	Cursor  uint64 `json:"cursor,omitempty"`
	Pattern string `json:"pattern,omitempty"`
}
type ScanResult struct {
	Cursor uint64   `json:"cursor"`
	Keys   []string `json:"keys"`
}
type KeyInput struct {
	Key string `json:"key"`
}
type KeyResult struct {
	Found bool   `json:"found"`
	Value string `json:"value"`
}

func RedisServer(client *redis.Client) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "local_redis", Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "redis_ping", Description: "Verify the configured Redis connection; success returns PONG", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, _ *mcp.CallToolRequest, _ Empty) (*mcp.CallToolResult, RedisPing, error) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		result, err := client.Ping(ctx).Result()
		if err != nil {
			return nil, RedisPing{}, errors.New("configured Redis ping failed")
		}
		return nil, RedisPing{Status: result}, nil
	})
	mcp.AddTool(server, &mcp.Tool{Name: "redis_scan", Description: "Read a cursor-based page of configured Redis key names (SCAN, not KEYS)", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, _ *mcp.CallToolRequest, in ScanInput) (*mcp.CallToolResult, ScanResult, error) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if in.Pattern == "" {
			in.Pattern = "*"
		}
		keys, cursor, err := client.Scan(ctx, in.Cursor, in.Pattern, 100).Result()
		if err != nil {
			return nil, ScanResult{}, errors.New("configured Redis scan failed")
		}
		if keys == nil {
			keys = []string{}
		}
		return nil, ScanResult{Cursor: cursor, Keys: keys}, nil
	})
	mcp.AddTool(server, &mcp.Tool{Name: "redis_get", Description: "Read a configured Redis string value; missing keys return found=false", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, _ *mcp.CallToolRequest, in KeyInput) (*mcp.CallToolResult, KeyResult, error) {
		if in.Key == "" {
			return nil, KeyResult{}, errors.New("key is required")
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		value, err := client.Get(ctx, in.Key).Result()
		if errors.Is(err, redis.Nil) {
			return nil, KeyResult{Found: false}, nil
		}
		if err != nil {
			return nil, KeyResult{}, errors.New("configured Redis get failed; key must hold a string")
		}
		return nil, KeyResult{Found: true, Value: value}, nil
	})
	return server
}

func Handler(server *mcp.Server, ready func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := ready(ctx); err != nil {
			http.Error(w, "backend unavailable", 503)
			return
		}
		w.WriteHeader(200)
	})
	// Reject browser cross-origin requests to these unauthenticated loopback development endpoints.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" {
			http.Error(w, "browser origins are not supported", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		mux.ServeHTTP(w, r)
	})
}

// Ping connects as an MCP client and calls the advertised tool. It never shells out to database CLIs.
func Ping(ctx context.Context, endpoint, tool string) error {
	client := mcp.NewClient(&mcp.Implementation{Name: "local-mcp-check", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint, HTTPClient: &http.Client{Timeout: 10 * time.Second}}, nil)
	if err != nil {
		return errors.New("MCP connection failed")
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: map[string]any{}})
	if err != nil || result.IsError {
		return fmt.Errorf("MCP tool %s failed", tool)
	}
	return nil
}
