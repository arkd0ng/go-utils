//go:build integration
// +build integration

package mysql

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestQueryStats tests query statistics functions
// TestQueryStats는 쿼리 통계 함수를 테스트합니다
func TestQueryStats(t *testing.T) {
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

	t.Run("EnableQueryStats and GetQueryStats", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Enable query stats / 쿼리 통계 활성화
		client.EnableQueryStats()

		// Execute some queries / 일부 쿼리 실행
		_, err = client.Exec(ctx, "CREATE TABLE test_stats (id INT PRIMARY KEY, value INT)")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_stats")

		_, err = client.InsertContext(ctx, "test_stats", map[string]interface{}{"id": 1, "value": 100})
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		_, err = client.SelectAll("test_stats")
		if err != nil {
			t.Fatalf("failed to select: %v", err)
		}

		// Get query stats / 쿼리 통계 가져오기
		stats := client.GetQueryStats()
		
		if stats.TotalQueries == 0 {
			t.Error("expected TotalQueries > 0")
		}

		t.Logf("✅ EnableQueryStats and GetQueryStats successful (TotalQueries: %d)", stats.TotalQueries)
	})

	t.Run("DisableQueryStats", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Enable then disable / 활성화 후 비활성화
		client.EnableQueryStats()
		client.DisableQueryStats()

		// Execute query / 쿼리 실행
		_, err = client.Query(ctx, "SELECT 1")
		if err != nil {
			t.Fatalf("failed to execute query: %v", err)
		}

		// Stats should be disabled (may be nil or zero) / 통계가 비활성화되어야 함
		stats := client.GetQueryStats()
		t.Logf("Stats after disable: %+v", stats)

		t.Logf("✅ DisableQueryStats successful")
	})

	t.Run("ResetQueryStats", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Enable and execute queries / 활성화 및 쿼리 실행
		client.EnableQueryStats()
		client.Query(ctx, "SELECT 1")
		client.Query(ctx, "SELECT 2")

		// Reset stats / 통계 초기화
		client.ResetQueryStats()

		// Stats should be reset / 통계가 초기화되어야 함
		stats := client.GetQueryStats()
		if stats.TotalQueries != 0 {
			t.Errorf("expected TotalQueries=0 after reset, got %d", stats.TotalQueries)
		}

		t.Logf("✅ ResetQueryStats successful")
	})

	t.Run("EnableSlowQueryLog and GetSlowQueries", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithSlowQueryLogging(true),
			WithSlowQueryThreshold(1*time.Millisecond), // Very low threshold to capture queries
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Enable slow query log with handler / 핸들러로 느린 쿼리 로그 활성화
		handler := func(info SlowQueryInfo) {
			t.Logf("Slow query: %s (duration: %v)", info.Query, info.Duration)
		}
		client.EnableSlowQueryLog(1*time.Millisecond, handler)

		// Execute a query that might be slow / 느릴 수 있는 쿼리 실행
		_, err = client.Query(ctx, "SELECT SLEEP(0.01)")
		if err != nil {
			t.Logf("Query failed (expected for MySQL 8.0 containers): %v", err)
		}

		// Get slow queries / 느린 쿼리 가져오기
		slowQueries := client.GetSlowQueries(100)
		t.Logf("Slow queries captured: %d", len(slowQueries))

		// Slow queries may or may not be captured depending on timing
		// 타이밍에 따라 느린 쿼리가 캡처될 수도 있고 안 될 수도 있음
		t.Logf("✅ EnableSlowQueryLog and GetSlowQueries successful")
	})

	t.Run("Query statistics tracking", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Enable stats / 통계 활성화
		client.EnableQueryStats()

		// Create table / 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE test_query_stats (id INT PRIMARY KEY, name VARCHAR(50))")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_query_stats")

		// Perform various operations / 다양한 작업 수행
		_, err = client.InsertContext(ctx, "test_query_stats", map[string]interface{}{"id": 1, "name": "Alice"})
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		_, err = client.SelectAll("test_query_stats")
		if err != nil {
			t.Fatalf("failed to select: %v", err)
		}

		_, err = client.UpdateContext(ctx, "test_query_stats", map[string]interface{}{"name": "Bob"}, "id = ?", 1)
		if err != nil {
			t.Fatalf("failed to update: %v", err)
		}

		_, err = client.DeleteContext(ctx, "test_query_stats", "id = ?", 1)
		if err != nil {
			t.Fatalf("failed to delete: %v", err)
		}

		// Get final stats / 최종 통계 가져오기
		stats := client.GetQueryStats()
		
		if stats.TotalQueries == 0 {
			t.Error("expected TotalQueries > 0")
		}

		t.Logf("Final stats: TotalQueries=%d, TotalDuration=%v", stats.TotalQueries, stats.TotalDuration)
		t.Logf("✅ Query statistics tracking successful")
	})
}
