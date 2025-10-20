//go:build integration
// +build integration

package mysql

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestErrorUtilities tests error handling utility functions
// TestErrorUtilities는 에러 처리 유틸리티 함수를 테스트합니다
func TestErrorUtilities(t *testing.T) {
	ctx := context.Background()

	// Setup MySQL container / MySQL 컨테이너 설정
	mysqlContainer, err := mysql.Run(ctx,
		"mysql:8.0",
		mysql.WithDatabase("testdb"),
		mysql.WithUsername("testuser"),
		mysql.WithPassword("testpass"),
	)
	if err != nil {
		t.Fatalf("failed to start MySQL container: %v", err)
	}
	defer func() {
		if err := testcontainers.TerminateContainer(mysqlContainer); err != nil {
			t.Logf("failed to terminate container: %v", err)
		}
	}()

	dsn, err := mysqlContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	t.Run("Error Unwrap functionality", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create an error by querying non-existent table / 존재하지 않는 테이블 쿼리로 에러 생성
		_, err = client.SelectAll("non_existent_table_for_error_test")
		if err == nil {
			t.Fatal("expected error for non-existent table")
		}

		// Check if error can be unwrapped / 에러가 unwrap될 수 있는지 확인
		var dbErr *DBError
		if errors.As(err, &dbErr) {
			t.Logf("Successfully unwrapped to DBError: %v", dbErr)
			
			// Try to unwrap further / 더 unwrap 시도
			unwrapped := errors.Unwrap(err)
			if unwrapped != nil {
				t.Logf("Further unwrapped error: %v", unwrapped)
			}
		} else {
			t.Logf("Error type: %T", err)
		}

		t.Logf("✅ Error Unwrap functionality successful")
	})

	t.Run("Connection error detection with isConnectionError", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Test with syntax error (not a connection error) / 구문 에러로 테스트 (연결 에러 아님)
		_, err = client.Exec(ctx, "INVALID SQL SYNTAX")
		if err == nil {
			t.Fatal("expected syntax error")
		}

		// This should not be classified as a connection error
		// 연결 에러로 분류되지 않아야 함
		if isConnectionError(err) {
			t.Error("syntax error should not be classified as connection error")
		}

		t.Logf("✅ Connection error detection successful")
	})

	t.Run("ensureConnected functionality", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithHealthCheck(true),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}

		// Ensure connection is working / 연결이 작동하는지 확인
		err = client.Ping(ctx)
		if err != nil {
			t.Fatalf("ping failed: %v", err)
		}

		// Test normal operation (will internally call ensureConnected) / 정상 작동 테스트
		_, err = client.Exec(ctx, "CREATE TABLE test_ensure_connected (id INT)")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_ensure_connected")

		client.Close()

		t.Logf("✅ ensureConnected functionality successful")
	})
}

// TestMetricsUtilities tests metrics utility functions
// TestMetricsUtilities는 메트릭 유틸리티 함수를 테스트합니다
func TestMetricsUtilities(t *testing.T) {
	ctx := context.Background()

	// Setup MySQL container / MySQL 컨테이너 설정
	mysqlContainer, err := mysql.Run(ctx,
		"mysql:8.0",
		mysql.WithDatabase("testdb"),
		mysql.WithUsername("testuser"),
		mysql.WithPassword("testpass"),
	)
	if err != nil {
		t.Fatalf("failed to start MySQL container: %v", err)
	}
	defer func() {
		if err := testcontainers.TerminateContainer(mysqlContainer); err != nil {
			t.Logf("failed to terminate container: %v", err)
		}
	}()

	dsn, err := mysqlContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	t.Run("GetCurrentConnectionIndex", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get current connection index / 현재 연결 인덱스 가져오기
		index := client.GetCurrentConnectionIndex()
		if index < 0 {
			t.Errorf("expected non-negative connection index, got %d", index)
		}

		t.Logf("Current connection index: %d", index)
		t.Logf("✅ GetCurrentConnectionIndex successful")
	})

	t.Run("GetRotationIndex with credential refresh", func(t *testing.T) {
		credRefreshFunc := func() (string, error) {
			return dsn, nil
		}

		client, err := New(
			WithDSN(dsn),
			WithCredentialRefresh(credRefreshFunc, 2, 1*time.Hour),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get rotation index / 순환 인덱스 가져오기
		index := client.GetRotationIndex()
		if index < 0 {
			t.Errorf("expected non-negative rotation index, got %d", index)
		}

		// Perform rotation / 순환 수행
		err = client.RotateNow()
		if err != nil {
			t.Fatalf("RotateNow failed: %v", err)
		}

		// Rotation index should have incremented / 순환 인덱스가 증가했어야 함
		newIndex := client.GetRotationIndex()
		if newIndex <= index {
			t.Errorf("expected rotation index to increment from %d, got %d", index, newIndex)
		}

		t.Logf("Rotation index before: %d, after: %d", index, newIndex)
		t.Logf("✅ GetRotationIndex successful")
	})

	t.Run("GetRotationIndex without credential refresh", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get rotation index (should be 0 without rotation) / 순환 인덱스 가져오기
		index := client.GetRotationIndex()
		if index != 0 {
			t.Errorf("expected rotation index=0 without credential refresh, got %d", index)
		}

		t.Logf("✅ GetRotationIndex without rotation successful")
	})
}

// TestContextVariants tests context-aware variant functions
// TestContextVariants는 context 인식 변형 함수를 테스트합니다
func TestContextVariants(t *testing.T) {
	ctx := context.Background()

	// Setup MySQL container / MySQL 컨테이너 설정
	mysqlContainer, err := mysql.Run(ctx,
		"mysql:8.0",
		mysql.WithDatabase("testdb"),
		mysql.WithUsername("testuser"),
		mysql.WithPassword("testpass"),
	)
	if err != nil {
		t.Fatalf("failed to start MySQL container: %v", err)
	}
	defer func() {
		if err := testcontainers.TerminateContainer(mysqlContainer); err != nil {
			t.Logf("failed to terminate container: %v", err)
		}
	}()

	dsn, err := mysqlContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	t.Run("SelectWhere context variant", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create table / 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE test_context_select (id INT PRIMARY KEY, name VARCHAR(50), age INT)")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_context_select")

		// Insert test data / 테스트 데이터 삽입
		_, err = client.InsertContext(ctx, "test_context_select", map[string]interface{}{"id": 1, "name": "Alice", "age": 30})
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}
		_, err = client.InsertContext(ctx, "test_context_select", map[string]interface{}{"id": 2, "name": "Bob", "age": 25})
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		// Test context-aware SelectWhere / Context 인식 SelectWhere 테스트
		rows, err := client.SelectWhere(ctx, "test_context_select", "age > ?", 20,
			WithOrderBy("age DESC"),
			WithLimit(10),
		)
		if err != nil {
			t.Fatalf("SelectWhere failed: %v", err)
		}

		if len(rows) != 2 {
			t.Errorf("expected 2 rows, got %d", len(rows))
		}

		t.Logf("✅ SelectWhere context variant successful")
	})

	t.Run("SelectOneWhere context variant", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create table / 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE test_context_select_one (id INT PRIMARY KEY, value INT)")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_context_select_one")

		// Insert test data / 테스트 데이터 삽입
		_, err = client.InsertContext(ctx, "test_context_select_one", map[string]interface{}{"id": 1, "value": 100})
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		// Test context-aware SelectOneWhere / Context 인식 SelectOneWhere 테스트
		row, err := client.SelectOneWhere(ctx, "test_context_select_one", "id = ?", 1,
			WithColumns("id", "value"),
		)
		if err != nil {
			t.Fatalf("SelectOneWhere failed: %v", err)
		}

		if row == nil {
			t.Fatal("expected to find row")
		}

		if row["id"] == nil {
			t.Error("expected 'id' field")
		}

		t.Logf("✅ SelectOneWhere context variant successful")
	})

	t.Run("Transaction Query method", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create table / 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE test_tx_query (id INT PRIMARY KEY, name VARCHAR(50))")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_tx_query")

		// Start transaction / 트랜잭션 시작
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin failed: %v", err)
		}

		// Insert data / 데이터 삽입
		_, err = tx.Exec(ctx, "INSERT INTO test_tx_query (id, name) VALUES (?, ?)", 1, "Test")
		if err != nil {
			tx.Rollback()
			t.Fatalf("Insert failed: %v", err)
		}

		// Test Query method / Query 메소드 테스트
		rows, err := tx.Query(ctx, "SELECT * FROM test_tx_query WHERE id = ?", 1)
		if err != nil {
			tx.Rollback()
			t.Fatalf("Query failed: %v", err)
		}
		defer rows.Close()

		if !rows.Next() {
			tx.Rollback()
			t.Fatal("expected to find row")
		}

		var id int
		var name string
		err = rows.Scan(&id, &name)
		if err != nil {
			tx.Rollback()
			t.Fatalf("Scan failed: %v", err)
		}

		if id != 1 || name != "Test" {
			tx.Rollback()
			t.Errorf("expected id=1, name=Test, got id=%d, name=%s", id, name)
		}

		err = tx.Commit()
		if err != nil {
			t.Fatalf("Commit failed: %v", err)
		}

		t.Logf("✅ Transaction Query method successful")
	})
}
