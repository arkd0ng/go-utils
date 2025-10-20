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

// TestConfigurationOptions tests configuration option functions
// TestConfigurationOptions는 설정 옵션 함수를 테스트합니다
func TestConfigurationOptions(t *testing.T) {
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

	t.Run("WithConnMaxIdleTime option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithConnMaxIdleTime(5*time.Minute),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithConnMaxIdleTime: %v", err)
		}
		defer client.Close()

		if client.config.connMaxIdleTime != 5*time.Minute {
			t.Errorf("expected connMaxIdleTime=5m, got %v", client.config.connMaxIdleTime)
		}

		t.Logf("✅ WithConnMaxIdleTime option successful")
	})

	t.Run("WithConnectTimeout option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithConnectTimeout(10*time.Second),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithConnectTimeout: %v", err)
		}
		defer client.Close()

		if client.config.connectTimeout != 10*time.Second {
			t.Errorf("expected connectTimeout=10s, got %v", client.config.connectTimeout)
		}

		t.Logf("✅ WithConnectTimeout option successful")
	})

	t.Run("WithQueryTimeout option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithQueryTimeout(30*time.Second),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithQueryTimeout: %v", err)
		}
		defer client.Close()

		if client.config.queryTimeout != 30*time.Second {
			t.Errorf("expected queryTimeout=30s, got %v", client.config.queryTimeout)
		}

		t.Logf("✅ WithQueryTimeout option successful")
	})

	t.Run("WithMaxRetries option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxRetries(5),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithMaxRetries: %v", err)
		}
		defer client.Close()

		if client.config.maxRetries != 5 {
			t.Errorf("expected maxRetries=5, got %d", client.config.maxRetries)
		}

		t.Logf("✅ WithMaxRetries option successful")
	})

	t.Run("WithRetryDelay option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithRetryDelay(2*time.Second),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithRetryDelay: %v", err)
		}
		defer client.Close()

		if client.config.retryDelay != 2*time.Second {
			t.Errorf("expected retryDelay=2s, got %v", client.config.retryDelay)
		}

		t.Logf("✅ WithRetryDelay option successful")
	})

	t.Run("WithLogger option", func(t *testing.T) {
		// WithLogger requires logging.Logger, test that it accepts a logger
		// WithLogger는 logging.Logger가 필요하며, 로거를 받는지 테스트
		client, err := New(
			WithDSN(dsn),
			WithLogger(nil), // nil logger is allowed
		)
		if err != nil {
			t.Fatalf("failed to create client with WithLogger: %v", err)
		}
		defer client.Close()

		// Logger can be nil
		// Logger는 nil일 수 있음
		t.Logf("✅ WithLogger option successful")
	})

	t.Run("WithQueryLogging option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithQueryLogging(true),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithQueryLogging: %v", err)
		}
		defer client.Close()

		if !client.config.logQueries {
			t.Error("expected queryLogging=true")
		}

		t.Logf("✅ WithQueryLogging option successful")
	})

	t.Run("WithSlowQueryLogging option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithSlowQueryLogging(true),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithSlowQueryLogging: %v", err)
		}
		defer client.Close()

		if !client.config.logSlowQueries {
			t.Error("expected slowQueryLogging=true")
		}

		t.Logf("✅ WithSlowQueryLogging option successful")
	})

	t.Run("WithSlowQueryThreshold option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithSlowQueryThreshold(500*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithSlowQueryThreshold: %v", err)
		}
		defer client.Close()

		if client.config.slowQueryThreshold != 500*time.Millisecond {
			t.Errorf("expected slowQueryThreshold=500ms, got %v", client.config.slowQueryThreshold)
		}

		t.Logf("✅ WithSlowQueryThreshold option successful")
	})

	t.Run("WithHealthCheck option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithHealthCheck(true),
		)
		if err != nil {
			t.Fatalf("failed to create client with WithHealthCheck: %v", err)
		}
		defer client.Close()

		if !client.config.enableHealthCheck {
			t.Error("expected healthCheck=true")
		}

		t.Logf("✅ WithHealthCheck option successful")
	})

	t.Run("WithTLS option", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithTLS(nil), // nil means skip TLS config
		)
		if err != nil {
			t.Fatalf("failed to create client with WithTLS: %v", err)
		}
		defer client.Close()

		// TLS config set (even if nil)
		// TLS 설정이 적용됨 (nil이어도)
		t.Logf("✅ WithTLS option successful")
	})

	t.Run("Combined configuration options", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxOpenConns(10),
			WithMaxIdleConns(5),
			WithConnMaxIdleTime(10*time.Minute),
			WithConnectTimeout(15*time.Second),
			WithQueryTimeout(20*time.Second),
			WithMaxRetries(3),
			WithRetryDelay(1*time.Second),
			WithQueryLogging(true),
			WithSlowQueryLogging(true),
			WithSlowQueryThreshold(200*time.Millisecond),
			WithHealthCheck(true),
		)
		if err != nil {
			t.Fatalf("failed to create client with combined options: %v", err)
		}
		defer client.Close()

		// Verify all settings / 모든 설정 확인
		if client.config.maxOpenConns != 10 {
			t.Errorf("expected maxOpenConns=10, got %d", client.config.maxOpenConns)
		}
		if client.config.maxIdleConns != 5 {
			t.Errorf("expected maxIdleConns=5, got %d", client.config.maxIdleConns)
		}
		if client.config.connMaxIdleTime != 10*time.Minute {
			t.Errorf("expected connMaxIdleTime=10m, got %v", client.config.connMaxIdleTime)
		}
		if client.config.connectTimeout != 15*time.Second {
			t.Errorf("expected connectTimeout=15s, got %v", client.config.connectTimeout)
		}
		if client.config.queryTimeout != 20*time.Second {
			t.Errorf("expected queryTimeout=20s, got %v", client.config.queryTimeout)
		}
		if client.config.maxRetries != 3 {
			t.Errorf("expected maxRetries=3, got %d", client.config.maxRetries)
		}
		if client.config.retryDelay != 1*time.Second {
			t.Errorf("expected retryDelay=1s, got %v", client.config.retryDelay)
		}
		if !client.config.logQueries {
			t.Error("expected queryLogging=true")
		}
		if !client.config.logSlowQueries {
			t.Error("expected slowQueryLogging=true")
		}
		if client.config.slowQueryThreshold != 200*time.Millisecond {
			t.Errorf("expected slowQueryThreshold=200ms, got %v", client.config.slowQueryThreshold)
		}
		if !client.config.enableHealthCheck {
			t.Error("expected healthCheck=true")
		}

		// Test that client works with all options / 모든 옵션으로 클라이언트가 작동하는지 테스트
		_, err = client.Exec(ctx, "CREATE TABLE test_config (id INT PRIMARY KEY)")
		if err != nil {
			t.Fatalf("failed to create table with configured client: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_config")

		t.Logf("✅ Combined configuration options successful")
	})
}
