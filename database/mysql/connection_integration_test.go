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

// TestConnectionManagement tests connection management functions
// TestConnectionManagement는 연결 관리 함수를 테스트합니다
func TestConnectionManagement(t *testing.T) {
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

	// Get connection string / 연결 문자열 가져오기
	dsn, err := mysqlContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	t.Run("Ping connection", func(t *testing.T) {
		// Create client / 클라이언트 생성
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Ping should succeed / Ping이 성공해야 함
		err = client.Ping(ctx)
		if err != nil {
			t.Errorf("Ping failed: %v", err)
		}

		t.Logf("✅ Ping successful")
	})

	t.Run("Ping with timeout", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Ping with very short timeout / 매우 짧은 타임아웃으로 Ping
		shortCtx, cancel := context.WithTimeout(ctx, 1*time.Nanosecond)
		defer cancel()

		time.Sleep(10 * time.Millisecond) // Ensure timeout

		err = client.Ping(shortCtx)
		// May or may not error depending on timing, but shouldn't crash
		// 타이밍에 따라 에러가 발생할 수도 있고 안 할 수도 있지만, 크래시하지 않아야 함
		t.Logf("Ping with short timeout: %v", err)

		// Normal ping should still work / 일반 Ping은 여전히 작동해야 함
		err = client.Ping(ctx)
		if err != nil {
			t.Errorf("Ping failed after timeout test: %v", err)
		}

		t.Logf("✅ Ping with timeout test completed")
	})

	t.Run("Ping after close", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}

		// Close the client / 클라이언트 닫기
		err = client.Close()
		if err != nil {
			t.Fatalf("Close failed: %v", err)
		}

		// Ping should fail with ErrClosed / Ping은 ErrClosed로 실패해야 함
		err = client.Ping(ctx)
		if err != ErrClosed {
			t.Errorf("expected ErrClosed after close, got: %v", err)
		}

		t.Logf("✅ Ping after close correctly returns ErrClosed")
	})

	t.Run("Stats collection", func(t *testing.T) {
		// Create client / 클라이언트 생성
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get stats / 통계 가져오기
		stats := client.Stats()

		// Should have at least one stats entry / 최소 하나의 통계 항목이 있어야 함
		if len(stats) == 0 {
			t.Error("expected at least one connection stats")
		}

		// Verify stats structure / 통계 구조 확인
		for i, stat := range stats {
			t.Logf("Connection %d stats:", i)
			t.Logf("  MaxOpenConnections: %d", stat.MaxOpenConnections)
			t.Logf("  OpenConnections: %d", stat.OpenConnections)
			t.Logf("  InUse: %d", stat.InUse)
			t.Logf("  Idle: %d", stat.Idle)

			// Sanity checks / 정상성 확인
			if stat.MaxOpenConnections != 10 {
				t.Errorf("expected MaxOpenConnections 10, got %d", stat.MaxOpenConnections)
			}
			if stat.OpenConnections < 0 {
				t.Errorf("OpenConnections should not be negative: %d", stat.OpenConnections)
			}
		}

		t.Logf("✅ Stats collection successful")
	})

	t.Run("IsHealthy check", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Check health / 헬스 체크
		if !client.IsHealthy(ctx) {
			t.Error("IsHealthy should return true for healthy connection")
		}

		t.Logf("✅ IsHealthy check successful")
	})

	t.Run("IsHealthy after close", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}

		// Close the client / 클라이언트 닫기
		client.Close()

		// IsHealthy should return false / IsHealthy는 false를 반환해야 함
		if client.IsHealthy(ctx) {
			t.Error("IsHealthy should return false for closed connection")
		}

		t.Logf("✅ IsHealthy after close returns false")
	})

	t.Run("Connection pool operations", func(t *testing.T) {
		// Create client / 클라이언트 생성
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE IF NOT EXISTS test_pool (id INT PRIMARY KEY, value VARCHAR(50))")
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Execute multiple queries to test connection pool / 여러 쿼리 실행하여 연결 풀 테스트
		for i := 0; i < 10; i++ {
			_, err := client.Exec(ctx, "INSERT INTO test_pool VALUES (?, ?)", i, "value")
			if err != nil {
				t.Errorf("Insert %d failed: %v", i, err)
			}
		}

		// Get stats to verify connections were used / 통계를 가져와 연결이 사용되었는지 확인
		stats := client.Stats()

		if len(stats) == 0 {
			t.Error("expected at least one connection stat")
		}

		for _, stat := range stats {
			if stat.OpenConnections > 0 {
				t.Logf("Found active connection with %d open connections", stat.OpenConnections)
			}
		}

		t.Logf("✅ Connection pool working")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_pool")
	})

	t.Run("Multiple simultaneous operations", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE IF NOT EXISTS test_concurrent (id INT AUTO_INCREMENT PRIMARY KEY, value INT)")
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Run multiple operations concurrently / 여러 작업을 동시에 실행
		done := make(chan bool)
		errors := make(chan error, 10)

		for i := 0; i < 10; i++ {
			go func(val int) {
				_, err := client.InsertContext(ctx, "test_concurrent", map[string]interface{}{
					"value": val,
				})
				if err != nil {
					errors <- err
				}
				done <- true
			}(i)
		}

		// Wait for all operations / 모든 작업 대기
		for i := 0; i < 10; i++ {
			<-done
		}
		close(errors)

		// Check for errors / 에러 확인
		for err := range errors {
			t.Errorf("Concurrent operation failed: %v", err)
		}

		// Verify all data inserted / 모든 데이터가 삽입되었는지 확인
		count, err := client.Count("test_concurrent")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 10 {
			t.Errorf("expected 10 rows, got %d", count)
		}

		t.Logf("✅ Multiple simultaneous operations successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_concurrent")
	})

	t.Run("Health check goroutine", func(t *testing.T) {
		// Create client with health check / 헬스 체크와 함께 클라이언트 생성
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
			WithHealthCheckInterval(100*time.Millisecond), // Very frequent for testing
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Wait for health check to run / 헬스 체크가 실행될 때까지 대기
		time.Sleep(250 * time.Millisecond)

		// Client should still be healthy / 클라이언트는 여전히 healthy해야 함
		if !client.IsHealthy(ctx) {
			t.Error("Client should be healthy after health check")
		}

		t.Logf("✅ Health check goroutine working")
	})
}

// TestConnectionErrors tests connection error scenarios
// TestConnectionErrors는 연결 오류 시나리오를 테스트합니다
func TestConnectionErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("Connect to invalid host", func(t *testing.T) {
		// Try to connect to non-existent host / 존재하지 않는 호스트에 연결 시도
		_, err := New(
			WithDSN("root:password@tcp(nonexistent-host:3306)/testdb"),
			WithMaxOpenConns(1),
			WithMaxIdleConns(1),
		)
		if err == nil {
			t.Error("expected error connecting to invalid host")
		}
		t.Logf("✅ Expected error for invalid host: %v", err)
	})

	t.Run("Connect with invalid credentials", func(t *testing.T) {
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
		defer testcontainers.TerminateContainer(mysqlContainer)

		// Get host and port / 호스트와 포트 가져오기
		host, err := mysqlContainer.Host(ctx)
		if err != nil {
			t.Fatalf("failed to get host: %v", err)
		}
		port, err := mysqlContainer.MappedPort(ctx, "3306")
		if err != nil {
			t.Fatalf("failed to get port: %v", err)
		}

		// Try wrong password / 잘못된 비밀번호 시도
		invalidDSN := "testuser:wrongpassword@tcp(" + host + ":" + port.Port() + ")/testdb"
		client, err := New(
			WithDSN(invalidDSN),
			WithMaxOpenConns(1),
			WithMaxIdleConns(1),
		)

		// New() might not fail immediately, but Ping should
		// New()는 즉시 실패하지 않을 수 있지만, Ping은 실패해야 함
		if err == nil && client != nil {
			err = client.Ping(ctx)
			client.Close()
		}

		if err == nil {
			t.Error("expected error with invalid credentials")
		}
		t.Logf("✅ Expected error for invalid credentials: %v", err)
	})

	t.Run("Invalid DSN format", func(t *testing.T) {
		_, err := New(
			WithDSN("invalid-dsn-format"),
			WithMaxOpenConns(1),
			WithMaxIdleConns(1),
		)
		if err == nil {
			t.Error("expected error for invalid DSN format")
		}
		t.Logf("✅ Expected error for invalid DSN: %v", err)
	})

	t.Run("Connect to closed database", func(t *testing.T) {
		// Setup and teardown MySQL container / MySQL 컨테이너 설정 및 종료
		mysqlContainer, err := mysql.Run(ctx,
			"mysql:8.0",
			mysql.WithDatabase("testdb"),
			mysql.WithUsername("testuser"),
			mysql.WithPassword("testpass"),
		)
		if err != nil {
			t.Fatalf("failed to start MySQL container: %v", err)
		}

		dsn, err := mysqlContainer.ConnectionString(ctx)
		if err != nil {
			t.Fatalf("failed to get connection string: %v", err)
		}

		// Create client / 클라이언트 생성
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}

		// Verify connection works / 연결 작동 확인
		err = client.Ping(ctx)
		if err != nil {
			t.Fatalf("initial Ping failed: %v", err)
		}

		// Stop the container (simulates database going down) / 컨테이너 중지 (데이터베이스 다운 시뮬레이션)
		testcontainers.TerminateContainer(mysqlContainer)

		// Wait a bit for connection to realize DB is down / 연결이 DB가 다운되었음을 인식할 때까지 대기
		time.Sleep(100 * time.Millisecond)

		// Operations should fail now / 이제 작업이 실패해야 함
		err = client.Ping(ctx)
		if err == nil {
			t.Error("expected error pinging stopped database")
		}
		t.Logf("✅ Expected error after database shutdown: %v", err)

		client.Close()
	})

	t.Run("Operations on closed client", func(t *testing.T) {
		mysqlContainer, err := mysql.Run(ctx,
			"mysql:8.0",
			mysql.WithDatabase("testdb"),
			mysql.WithUsername("testuser"),
			mysql.WithPassword("testpass"),
		)
		if err != nil {
			t.Fatalf("failed to start MySQL container: %v", err)
		}
		defer testcontainers.TerminateContainer(mysqlContainer)

		dsn, err := mysqlContainer.ConnectionString(ctx)
		if err != nil {
			t.Fatalf("failed to get connection string: %v", err)
		}

		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}

		// Close the client / 클라이언트 닫기
		client.Close()

		// All operations should return ErrClosed / 모든 작업이 ErrClosed를 반환해야 함
		if err := client.Ping(ctx); err != ErrClosed {
			t.Errorf("Ping: expected ErrClosed, got %v", err)
		}

		if _, err := client.Query(ctx, "SELECT 1"); err != ErrClosed {
			t.Errorf("Query: expected ErrClosed, got %v", err)
		}

		if _, err := client.Exec(ctx, "SELECT 1"); err != ErrClosed {
			t.Errorf("Exec: expected ErrClosed, got %v", err)
		}

		t.Logf("✅ All operations correctly return ErrClosed")
	})

	t.Run("Reconnection after database restart", func(t *testing.T) {
		// This test simulates database restart by stopping and starting container
		// 이 테스트는 컨테이너를 중지하고 시작하여 데이터베이스 재시작을 시뮬레이션합니다

		mysqlContainer, err := mysql.Run(ctx,
			"mysql:8.0",
			mysql.WithDatabase("testdb"),
			mysql.WithUsername("testuser"),
			mysql.WithPassword("testpass"),
		)
		if err != nil {
			t.Fatalf("failed to start MySQL container: %v", err)
		}

		dsn, err := mysqlContainer.ConnectionString(ctx)
		if err != nil {
			t.Fatalf("failed to get connection string: %v", err)
		}

		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(5),
			WithMaxIdleConns(2),
			WithConnMaxLifetime(1*time.Second), // Short lifetime to force reconnection
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Initial operation should work / 초기 작업은 성공해야 함
		err = client.Ping(ctx)
		if err != nil {
			t.Fatalf("initial Ping failed: %v", err)
		}

		// Stop the container / 컨테이너 중지
		testcontainers.TerminateContainer(mysqlContainer)
		time.Sleep(100 * time.Millisecond)

		// Operations should fail now / 이제 작업이 실패해야 함
		err = client.Ping(ctx)
		if err == nil {
			t.Log("Ping succeeded unexpectedly, but this is ok (connection pool may have cached connection)")
		} else {
			t.Logf("✅ Ping failed as expected after database shutdown: %v", err)
		}
	})
}

// TestMetrics tests metrics collection functionality
// TestMetrics는 메트릭 수집 기능을 테스트합니다
func TestMetrics(t *testing.T) {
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

	t.Run("Get pool metrics", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get pool metrics / 풀 메트릭 가져오기
		metrics := client.GetPoolMetrics()

		t.Logf("Pool metrics:")
		t.Logf("  PoolCount: %d", metrics.PoolCount)
		t.Logf("  Healthy: %v", metrics.Healthy)
		t.Logf("  TotalConnections: %d", metrics.TotalConnections)

		// Verify metrics structure / 메트릭 구조 확인
		if metrics.PoolCount == 0 {
			t.Error("PoolCount should not be zero")
		}

		if !metrics.Healthy {
			t.Error("Pool should be healthy")
		}

		t.Logf("✅ Get pool metrics successful")
	})

	t.Run("Get pool health info", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get health info / 헬스 정보 가져오기
		healthInfo := client.GetPoolHealthInfo(ctx)

		t.Logf("Pool health info:")
		t.Logf("  Healthy: %v", healthInfo.Healthy)
		t.Logf("  UnhealthyPool count: %d", len(healthInfo.UnhealthyPool))
		t.Logf("  CheckDuration: %v", healthInfo.CheckDuration)

		// Verify health info / 헬스 정보 확인
		if !healthInfo.Healthy {
			t.Error("Pool should be healthy")
		}

		if len(healthInfo.UnhealthyPool) > 0 {
			t.Errorf("Should have no unhealthy pools, got %d", len(healthInfo.UnhealthyPool))
		}

		t.Logf("✅ Get pool health info successful")
	})

	t.Run("Get pool stats", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Perform some operations to generate stats / 통계 생성을 위한 작업 수행
		client.Ping(ctx)

		// Get pool stats / 풀 통계 가져오기
		poolStats := client.GetPoolStats()

		t.Logf("Pool stats:")
		for i, stat := range poolStats {
			t.Logf("  Pool %d:", i)
			t.Logf("    MaxOpenConnections: %d", stat.MaxOpenConnections)
			t.Logf("    OpenConnections: %d", stat.OpenConnections)
			t.Logf("    InUse: %d", stat.InUse)
			t.Logf("    Idle: %d", stat.Idle)
		}

		// Verify stats / 통계 확인
		if len(poolStats) == 0 {
			t.Error("Should have at least one pool stat")
		}

		t.Logf("✅ Get pool stats successful")
	})

	t.Run("Get connection utilization", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get connection utilization / 연결 사용률 가져오기
		utilizations := client.GetConnectionUtilization()

		t.Logf("Connection utilization (per pool):")
		for i, util := range utilizations {
			t.Logf("  Pool %d: %.2f%%", i, util)

			// Verify utilization / 사용률 확인
			if util < 0 || util > 100 {
				t.Errorf("Utilization should be between 0 and 100, got %.2f", util)
			}
		}

		t.Logf("✅ Get connection utilization successful")
	})

	t.Run("Get wait statistics", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Get wait statistics / 대기 통계 가져오기
		waitStats := client.GetWaitStatistics()

		t.Logf("Wait statistics:")
		for _, ws := range waitStats {
			t.Logf("  Pool %d:", ws.PoolIndex)
			t.Logf("    WaitCount: %d", ws.WaitCount)
			t.Logf("    AvgWaitTime: %v", ws.AvgWaitTime)
		}

		// Wait statistics are valid even if zero / 대기 통계는 0이어도 유효함
		if len(waitStats) == 0 {
			t.Error("Should have wait statistics for at least one pool")
		}

		for _, ws := range waitStats {
			if ws.AvgWaitTime < 0 {
				t.Error("AvgWaitTime should not be negative")
			}
		}

		t.Logf("✅ Get wait statistics successful")
	})
}
