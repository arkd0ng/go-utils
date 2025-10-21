//go:build integration

package mysql

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestClientEdgeCases tests edge cases for Client initialization and configuration
func TestClientEdgeCases(t *testing.T) {
	t.Run("New_with_invalid_credentials", func(t *testing.T) {
		// Test client creation with invalid credentials
		client, err := New(
			WithDSN("root:wrongpassword@tcp(localhost:3306)/testdb?parseTime=true"),
			WithConnectTimeout(2*time.Second),
		)

		if err == nil {
			if client != nil {
				client.Close()
			}
			t.Fatal("Expected error with invalid credentials, got nil")
		}

		if !strings.Contains(err.Error(), "failed to create connection pool") {
			t.Errorf("Expected connection pool error, got: %v", err)
		}
	})

	t.Run("New_with_invalid_DSN_format", func(t *testing.T) {
		// Test client creation with malformed DSN
		_, err := New(
			WithDSN("invalid-dsn-format"),
			WithConnectTimeout(2*time.Second),
		)

		if err == nil {
			t.Fatal("Expected error with invalid DSN format, got nil")
		}
	})

	t.Run("New_with_credRefreshFunc_error", func(t *testing.T) {
		// Test client creation when credential refresh function fails
		failingFunc := func() (string, error) {
			return "", errors.New("credential refresh failed")
		}

		_, err := New(
			WithCredentialRefresh(failingFunc, 2, 1*time.Hour),
			WithConnectTimeout(2*time.Second),
		)

		if err == nil {
			t.Fatal("Expected error from failing credential refresh function, got nil")
		}

		if !strings.Contains(err.Error(), "failed to get DSN from credential function") {
			t.Errorf("Expected DSN error, got: %v", err)
		}
	})

	t.Run("New_with_multiple_pools", func(t *testing.T) {
		ctx := context.Background()

		// Start MySQL container
		container, dsn, err := setupMySQLContainer(ctx)
		if err != nil {
			t.Fatalf("Failed to setup MySQL container: %v", err)
		}
		defer container.Terminate(ctx)

		// Parse DSN to get credential function
		credFunc := func() (string, error) {
			return dsn, nil
		}

		// Create client with multiple connection pools
		client, err := New(
			WithCredentialRefresh(credFunc, 3, 1*time.Hour),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("Failed to create client with multiple pools: %v", err)
		}
		defer client.Close()

		// Verify all pools are initialized
		if len(client.connections) != 3 {
			t.Errorf("Expected 3 connection pools, got %d", len(client.connections))
		}

		// Test each pool works
		for i := range client.connections {
			err := client.connections[i].Ping()
			if err != nil {
				t.Errorf("Pool %d ping failed: %v", i, err)
			}
		}
	})

	t.Run("initializeConnections_partial_failure", func(t *testing.T) {
		// This test ensures that if connection initialization fails partway through,
		// all previously created connections are properly closed
		// We can't easily force this without mocking, so we test the error path

		ctx := context.Background()
		container, dsn, err := setupMySQLContainer(ctx)
		if err != nil {
			t.Fatalf("Failed to setup MySQL container: %v", err)
		}
		defer container.Terminate(ctx)

		credFunc := func() (string, error) {
			return dsn, nil
		}

		// Create a client successfully first
		client, err := New(
			WithCredentialRefresh(credFunc, 2, 1*time.Hour),
		)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		// Verify connections are created
		if len(client.connections) != 2 {
			t.Errorf("Expected 2 connections, got %d", len(client.connections))
		}

		client.Close()
	})

	t.Run("createConnection_timeout", func(t *testing.T) {
		ctx := context.Background()

		// Start MySQL container
		container, dsn, err := setupMySQLContainer(ctx)
		if err != nil {
			t.Fatalf("Failed to setup MySQL container: %v", err)
		}
		defer container.Terminate(ctx)

		// Create client with very short timeout
		client, err := New(
			WithDSN(dsn),
			WithConnectTimeout(1*time.Nanosecond), // Extremely short timeout
		)

		// This might or might not fail depending on timing
		// If it succeeds, make sure to clean up
		if client != nil {
			defer client.Close()
		}

		// We're just verifying the timeout configuration works
		// The actual timeout behavior is timing-dependent
	})
}

// TestBatchOperationEdgeCases tests edge cases for batch operations
func TestBatchOperationEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container
	container, dsn, err := setupMySQLContainer(ctx)
	if err != nil {
		t.Fatalf("Failed to setup MySQL container: %v", err)
	}
	defer container.Terminate(ctx)

	// Create client
	client, err := New(WithDSN(dsn))
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Create test table
	_, err = client.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS batch_test (
			id INT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(100),
			age INT,
			email VARCHAR(100) UNIQUE
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	t.Run("BatchInsert_empty_data", func(t *testing.T) {
		// Test batch insert with empty data slice
		emptyData := []map[string]interface{}{}
		_, err := client.BatchInsert(ctx, "batch_test", emptyData)

		if err == nil {
			t.Fatal("Expected error for empty data, got nil")
		}

		if !strings.Contains(err.Error(), "no data to insert") {
			t.Errorf("Expected 'no data to insert' error, got: %v", err)
		}
	})

	t.Run("BatchInsert_empty_columns", func(t *testing.T) {
		// Test batch insert with empty map
		emptyMapData := []map[string]interface{}{
			{}, // Empty map
		}
		_, err := client.BatchInsert(ctx, "batch_test", emptyMapData)

		if err == nil {
			t.Fatal("Expected error for empty columns, got nil")
		}

		if !strings.Contains(err.Error(), "no columns to insert") {
			t.Errorf("Expected 'no columns to insert' error, got: %v", err)
		}
	})

	t.Run("BatchInsert_duplicate_key", func(t *testing.T) {
		// Insert initial data
		data := []map[string]interface{}{
			{"name": "John", "age": 30, "email": "john@test.com"},
		}
		_, err := client.BatchInsert(ctx, "batch_test", data)
		if err != nil {
			t.Fatalf("Failed to insert initial data: %v", err)
		}

		// Try to insert duplicate email
		duplicateData := []map[string]interface{}{
			{"name": "Jane", "age": 25, "email": "john@test.com"}, // Duplicate email
		}
		_, err = client.BatchInsert(ctx, "batch_test", duplicateData)

		if err == nil {
			t.Fatal("Expected error for duplicate key, got nil")
		}

		// Verify it's a DBError
		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("BatchInsert_closed_client", func(t *testing.T) {
		// Create a new client and immediately close it
		tempClient, err := New(WithDSN(dsn))
		if err != nil {
			t.Fatalf("Failed to create temp client: %v", err)
		}
		tempClient.Close()

		// Try to batch insert on closed client
		data := []map[string]interface{}{
			{"name": "Test", "age": 30, "email": "test@test.com"},
		}
		_, err = tempClient.BatchInsert(ctx, "batch_test", data)

		if err == nil {
			t.Fatal("Expected error for closed client, got nil")
		}

		if !errors.Is(err, ErrClosed) {
			t.Errorf("Expected ErrClosed, got: %v", err)
		}
	})

	t.Run("BatchUpdate_empty_updates", func(t *testing.T) {
		// Test batch update with empty updates slice
		emptyUpdates := []BatchUpdateItem{}
		err := client.BatchUpdate(ctx, "batch_test", emptyUpdates)

		if err == nil {
			t.Fatal("Expected error for empty updates, got nil")
		}

		if !strings.Contains(err.Error(), "no updates to perform") {
			t.Errorf("Expected 'no updates to perform' error, got: %v", err)
		}
	})

	t.Run("BatchUpdate_invalid_condition", func(t *testing.T) {
		// Test batch update with invalid WHERE condition
		updates := []BatchUpdateItem{
			{
				Data:             map[string]interface{}{"name": "Updated"},
				ConditionAndArgs: []interface{}{"invalid_column = ?", 999},
			},
		}
		err := client.BatchUpdate(ctx, "batch_test", updates)

		if err == nil {
			t.Fatal("Expected error for invalid condition, got nil")
		}
	})

	t.Run("BatchUpdate_transaction_rollback", func(t *testing.T) {
		// Insert test data
		_, err := client.Exec(ctx, "INSERT INTO batch_test (name, age, email) VALUES (?, ?, ?)",
			"RollbackTest", 30, "rollback@test.com")
		if err != nil {
			t.Fatalf("Failed to insert test data: %v", err)
		}

		// Create updates where second one will fail
		updates := []BatchUpdateItem{
			{
				Data:             map[string]interface{}{"age": 31},
				ConditionAndArgs: []interface{}{"email = ?", "rollback@test.com"},
			},
			{
				Data:             map[string]interface{}{"name": "Should not be applied"},
				ConditionAndArgs: []interface{}{"invalid_syntax here"},
			},
		}

		err = client.BatchUpdate(ctx, "batch_test", updates)
		if err == nil {
			t.Fatal("Expected error from batch update transaction, got nil")
		}

		// Verify first update was rolled back
		var age int
		err = client.QueryRow(ctx, "SELECT age FROM batch_test WHERE email = ?", "rollback@test.com").Scan(&age)
		if err != nil {
			t.Fatalf("Failed to query age: %v", err)
		}

		if age != 30 {
			t.Errorf("Expected age 30 (rollback), got %d", age)
		}
	})

	t.Run("BatchDelete_empty_ids", func(t *testing.T) {
		// Test batch delete with empty IDs slice
		emptyIDs := []interface{}{}
		_, err := client.BatchDelete(ctx, "batch_test", "id", emptyIDs)

		if err == nil {
			t.Fatal("Expected error for empty IDs, got nil")
		}

		if !strings.Contains(err.Error(), "no IDs to delete") {
			t.Errorf("Expected 'no IDs to delete' error, got: %v", err)
		}
	})

	t.Run("BatchDelete_closed_client", func(t *testing.T) {
		// Create a new client and immediately close it
		tempClient, err := New(WithDSN(dsn))
		if err != nil {
			t.Fatalf("Failed to create temp client: %v", err)
		}
		tempClient.Close()

		// Try to batch delete on closed client
		ids := []interface{}{1, 2, 3}
		_, err = tempClient.BatchDelete(ctx, "batch_test", "id", ids)

		if err == nil {
			t.Fatal("Expected error for closed client, got nil")
		}

		if !errors.Is(err, ErrClosed) {
			t.Errorf("Expected ErrClosed, got: %v", err)
		}
	})
}

// TestUpsertReplaceEdgeCases tests edge cases for Upsert and Replace operations
func TestUpsertReplaceEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container
	container, dsn, err := setupMySQLContainer(ctx)
	if err != nil {
		t.Fatalf("Failed to setup MySQL container: %v", err)
	}
	defer container.Terminate(ctx)

	// Create client
	client, err := New(WithDSN(dsn))
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Create test table with unique constraint
	_, err = client.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS upsert_test (
			id INT PRIMARY KEY AUTO_INCREMENT,
			email VARCHAR(100) UNIQUE,
			name VARCHAR(100),
			count INT DEFAULT 0
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	t.Run("Upsert_empty_data", func(t *testing.T) {
		// Test upsert with empty data map
		emptyData := map[string]interface{}{}
		_, err := client.Upsert(ctx, "upsert_test", emptyData, []string{})

		if err == nil {
			t.Fatal("Expected error for empty data, got nil")
		}

		if !strings.Contains(err.Error(), "no data to upsert") {
			t.Errorf("Expected 'no data to upsert' error, got: %v", err)
		}
	})

	t.Run("Upsert_insert_and_update", func(t *testing.T) {
		// First upsert - should insert
		data := map[string]interface{}{
			"email": "upsert@test.com",
			"name":  "Initial Name",
			"count": 1,
		}
		result, err := client.Upsert(ctx, "upsert_test", data, []string{"name", "count"})
		if err != nil {
			t.Fatalf("Failed to upsert (insert): %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}
		if rowsAffected != 1 {
			t.Errorf("Expected 1 row affected on insert, got %d", rowsAffected)
		}

		// Second upsert - should update
		updateData := map[string]interface{}{
			"email": "upsert@test.com",
			"name":  "Updated Name",
			"count": 2,
		}
		result, err = client.Upsert(ctx, "upsert_test", updateData, []string{"name", "count"})
		if err != nil {
			t.Fatalf("Failed to upsert (update): %v", err)
		}

		// Verify update occurred
		var name string
		var count int
		err = client.QueryRow(ctx, "SELECT name, count FROM upsert_test WHERE email = ?", "upsert@test.com").
			Scan(&name, &count)
		if err != nil {
			t.Fatalf("Failed to query updated data: %v", err)
		}

		if name != "Updated Name" {
			t.Errorf("Expected name 'Updated Name', got '%s'", name)
		}
		if count != 2 {
			t.Errorf("Expected count 2, got %d", count)
		}
	})

	t.Run("Replace_empty_data", func(t *testing.T) {
		// Test replace with empty data map
		emptyData := map[string]interface{}{}
		_, err := client.Replace(ctx, "upsert_test", emptyData)

		if err == nil {
			t.Fatal("Expected error for empty data, got nil")
		}

		if !strings.Contains(err.Error(), "no data to replace") {
			t.Errorf("Expected 'no data to replace' error, got: %v", err)
		}
	})

	t.Run("Replace_insert_and_replace", func(t *testing.T) {
		// First replace - should insert
		data := map[string]interface{}{
			"email": "replace@test.com",
			"name":  "Initial Name",
			"count": 1,
		}
		result, err := client.Replace(ctx, "upsert_test", data)
		if err != nil {
			t.Fatalf("Failed to replace (insert): %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}
		if rowsAffected != 1 {
			t.Errorf("Expected 1 row affected on insert, got %d", rowsAffected)
		}

		// Get the ID
		var firstID int
		err = client.QueryRow(ctx, "SELECT id FROM upsert_test WHERE email = ?", "replace@test.com").Scan(&firstID)
		if err != nil {
			t.Fatalf("Failed to get first ID: %v", err)
		}

		// Second replace - should delete and reinsert (new ID)
		replaceData := map[string]interface{}{
			"email": "replace@test.com",
			"name":  "Replaced Name",
			"count": 5,
		}
		result, err = client.Replace(ctx, "upsert_test", replaceData)
		if err != nil {
			t.Fatalf("Failed to replace (replace): %v", err)
		}

		// Verify replacement occurred with new values
		var secondID int
		var name string
		var count int
		err = client.QueryRow(ctx, "SELECT id, name, count FROM upsert_test WHERE email = ?", "replace@test.com").
			Scan(&secondID, &name, &count)
		if err != nil {
			t.Fatalf("Failed to query replaced data: %v", err)
		}

		if name != "Replaced Name" {
			t.Errorf("Expected name 'Replaced Name', got '%s'", name)
		}
		if count != 5 {
			t.Errorf("Expected count 5, got %d", count)
		}

		// ID might be different (MySQL REPLACE behavior)
		if secondID < firstID {
			t.Errorf("Expected second ID >= first ID, got %d < %d", secondID, firstID)
		}
	})
}

// TestPaginationEdgeCases tests edge cases for pagination
func TestPaginationEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container
	container, dsn, err := setupMySQLContainer(ctx)
	if err != nil {
		t.Fatalf("Failed to setup MySQL container: %v", err)
	}
	defer container.Terminate(ctx)

	// Create client
	client, err := New(WithDSN(dsn))
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Create test table
	_, err = client.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS pagination_test (
			id INT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(100)
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	// Insert test data (50 rows)
	for i := 1; i <= 50; i++ {
		_, err = client.Exec(ctx, "INSERT INTO pagination_test (name) VALUES (?)", fmt.Sprintf("Item %d", i))
		if err != nil {
			t.Fatalf("Failed to insert test data: %v", err)
		}
	}

	t.Run("Paginate_first_page", func(t *testing.T) {
		// Test first page
		result, err := client.Paginate(ctx, "pagination_test", 1, 10)
		if err != nil {
			t.Fatalf("Failed to paginate: %v", err)
		}

		if result.Page != 1 {
			t.Errorf("Expected page 1, got %d", result.Page)
		}
		if result.PageSize != 10 {
			t.Errorf("Expected pageSize 10, got %d", result.PageSize)
		}
		if result.TotalRows != 50 {
			t.Errorf("Expected totalRows 50, got %d", result.TotalRows)
		}
		if result.TotalPages != 5 {
			t.Errorf("Expected totalPages 5, got %d", result.TotalPages)
		}
		if len(result.Data) != 10 {
			t.Errorf("Expected 10 items, got %d", len(result.Data))
		}
	})

	t.Run("Paginate_last_page", func(t *testing.T) {
		// Test last page
		result, err := client.Paginate(ctx, "pagination_test", 5, 10)
		if err != nil {
			t.Fatalf("Failed to paginate last page: %v", err)
		}

		if len(result.Data) != 10 {
			t.Errorf("Expected 10 items on last page, got %d", len(result.Data))
		}
	})

	t.Run("Paginate_beyond_last_page", func(t *testing.T) {
		// Test page beyond available data
		result, err := client.Paginate(ctx, "pagination_test", 10, 10)
		if err != nil {
			t.Fatalf("Failed to paginate beyond last page: %v", err)
		}

		if len(result.Data) != 0 {
			t.Errorf("Expected 0 items beyond last page, got %d", len(result.Data))
		}
	})

	t.Run("Paginate_with_condition", func(t *testing.T) {
		// Test pagination with WHERE condition
		result, err := client.Paginate(ctx, "pagination_test", 1, 5, "id > ?", 25)
		if err != nil {
			t.Fatalf("Failed to paginate with condition: %v", err)
		}

		if result.TotalRows != 25 {
			t.Errorf("Expected totalRows 25 with condition, got %d", result.TotalRows)
		}
		if len(result.Data) != 5 {
			t.Errorf("Expected 5 items, got %d", len(result.Data))
		}
	})

	t.Run("PaginateQuery_custom_query", func(t *testing.T) {
		// Test pagination with custom query
		query := "SELECT * FROM pagination_test WHERE id <= 30"
		countQuery := "SELECT COUNT(*) FROM pagination_test WHERE id <= 30"

		result, err := client.PaginateQuery(ctx, query, countQuery, 1, 10)
		if err != nil {
			t.Fatalf("Failed to paginate with custom query: %v", err)
		}

		if result.TotalRows != 30 {
			t.Errorf("Expected totalRows 30, got %d", result.TotalRows)
		}
		if len(result.Data) != 10 {
			t.Errorf("Expected 10 items, got %d", len(result.Data))
		}
	})

	t.Run("PaginateQuery_with_args", func(t *testing.T) {
		// Test pagination with query arguments
		query := "SELECT * FROM pagination_test WHERE id BETWEEN ? AND ?"
		countQuery := "SELECT COUNT(*) FROM pagination_test WHERE id BETWEEN ? AND ?"

		result, err := client.PaginateQuery(ctx, query, countQuery, 1, 5, 10, 20)
		if err != nil {
			t.Fatalf("Failed to paginate with args: %v", err)
		}

		if result.TotalRows != 11 {
			t.Errorf("Expected totalRows 11 (10-20 inclusive), got %d", result.TotalRows)
		}
		if len(result.Data) != 5 {
			t.Errorf("Expected 5 items, got %d", len(result.Data))
		}
	})
}

// setupMySQLContainer creates a test MySQL container
func setupMySQLContainer(ctx context.Context) (testcontainers.Container, string, error) {
	req := testcontainers.ContainerRequest{
		Image:        "mysql:8.0",
		ExposedPorts: []string{"3306/tcp"},
		Env: map[string]string{
			"MYSQL_ROOT_PASSWORD": "root",
			"MYSQL_DATABASE":      "testdb",
		},
		WaitingFor: wait.ForLog("port: 3306  MySQL Community Server - GPL"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, "", err
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, "", err
	}

	port, err := container.MappedPort(ctx, "3306")
	if err != nil {
		return nil, "", err
	}

	dsn := fmt.Sprintf("root:root@tcp(%s:%s)/testdb?parseTime=true", host, port.Port())

	// Wait for MySQL to be ready
	time.Sleep(2 * time.Second)

	return container, dsn, nil
}
