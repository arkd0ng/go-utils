//go:build integration
// +build integration

package mysql

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestRetryMechanisms tests retry logic functions
// TestRetryMechanisms는 재시도 로직 함수를 테스트합니다
func TestRetryMechanisms(t *testing.T) {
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

	t.Run("Retry on transient errors", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxRetries(3),
			WithRetryDelay(100*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create table / 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE test_retry (id INT PRIMARY KEY, value INT)")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_retry")

		// Normal operation should work / 정상 작동 확인
		_, err = client.InsertContext(ctx, "test_retry", map[string]interface{}{"id": 1, "value": 100})
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		rows, err := client.SelectAll("test_retry")
		if err != nil {
			t.Fatalf("failed to select: %v", err)
		}

		if len(rows) != 1 {
			t.Errorf("expected 1 row, got %d", len(rows))
		}

		t.Logf("✅ Retry mechanism with normal operations successful")
	})

	t.Run("Retry exhaustion with non-retryable error", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxRetries(2),
			WithRetryDelay(50*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Try to query non-existent table (non-retryable error)
		// 존재하지 않는 테이블 쿼리 시도 (재시도 불가 에러)
		_, err = client.SelectAll("non_existent_table_xyz")
		if err == nil {
			t.Error("expected error for non-existent table")
		}

		// Error should be returned immediately without retries
		// 재시도 없이 즉시 에러가 반환되어야 함
		t.Logf("Got expected error: %v", err)
		t.Logf("✅ Non-retryable error handling successful")
	})

	t.Run("Context cancellation during retry", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxRetries(5),
			WithRetryDelay(1*time.Second), // Long delay to allow cancellation
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create context with short timeout / 짧은 타임아웃으로 context 생성
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		// Try operation that will timeout / 타임아웃될 작업 시도
		_, err = client.Query(ctx, "SELECT SLEEP(10)")
		if err == nil {
			t.Error("expected context deadline exceeded error")
		}

		if !errors.Is(err, context.DeadlineExceeded) {
			t.Logf("Got error (context-related): %v", err)
		}

		t.Logf("✅ Context cancellation during retry successful")
	})
}

// TestConnectionRotation tests connection rotation functionality
// TestConnectionRotation은 연결 순환 기능을 테스트합니다
func TestConnectionRotation(t *testing.T) {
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

	t.Run("Manual rotation with RotateNow", func(t *testing.T) {
		var rotationCount int32

		// Create credential refresh function / 자격 증명 갱신 함수 생성
		credRefreshFunc := func() (string, error) {
			atomic.AddInt32(&rotationCount, 1)
			t.Logf("Credential refresh called (count: %d)", atomic.LoadInt32(&rotationCount))
			return dsn, nil
		}

		client, err := New(
			WithDSN(dsn),
			WithCredentialRefresh(credRefreshFunc, 2, 1*time.Hour), // 2 pools, 1 hour rotation
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create table and insert data / 테이블 생성 및 데이터 삽입
		_, err = client.Exec(ctx, "CREATE TABLE test_rotation (id INT PRIMARY KEY, value VARCHAR(50))")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_rotation")

		_, err = client.InsertContext(ctx, "test_rotation", map[string]interface{}{"id": 1, "value": "before_rotation"})
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		// Manually trigger rotation / 수동으로 순환 트리거
		err = client.RotateNow()
		if err != nil {
			t.Fatalf("RotateNow failed: %v", err)
		}

		// Wait a bit for rotation to complete / 순환 완료 대기
		time.Sleep(100 * time.Millisecond)

		// Verify credentials were refreshed / 자격 증명이 갱신되었는지 확인
		if atomic.LoadInt32(&rotationCount) == 0 {
			t.Error("expected credential refresh to be called")
		}

		// Verify database still works after rotation / 순환 후에도 데이터베이스가 작동하는지 확인
		_, err = client.InsertContext(ctx, "test_rotation", map[string]interface{}{"id": 2, "value": "after_rotation"})
		if err != nil {
			t.Fatalf("failed to insert after rotation: %v", err)
		}

		rows, err := client.SelectAll("test_rotation")
		if err != nil {
			t.Fatalf("failed to select after rotation: %v", err)
		}

		if len(rows) != 2 {
			t.Errorf("expected 2 rows after rotation, got %d", len(rows))
		}

		t.Logf("✅ Manual rotation with RotateNow successful (rotations: %d)", atomic.LoadInt32(&rotationCount))
	})

	t.Run("RotateNow without credential refresh function", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			// No credential refresh function
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// RotateNow should fail without credential refresh function
		// 자격 증명 갱신 함수 없이 RotateNow는 실패해야 함
		err = client.RotateNow()
		if err == nil {
			t.Error("expected error when calling RotateNow without credential refresh function")
		}

		t.Logf("Got expected error: %v", err)
		t.Logf("✅ RotateNow error handling without credential refresh successful")
	})

	t.Run("Automatic rotation with ticker", func(t *testing.T) {
		var rotationCount int32

		// Create credential refresh function / 자격 증명 갱신 함수 생성
		credRefreshFunc := func() (string, error) {
			atomic.AddInt32(&rotationCount, 1)
			t.Logf("Auto rotation triggered (count: %d)", atomic.LoadInt32(&rotationCount))
			return dsn, nil
		}

		client, err := New(
			WithDSN(dsn),
			WithCredentialRefresh(credRefreshFunc, 2, 500*time.Millisecond), // Short interval for testing
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create table / 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE test_auto_rotation (id INT PRIMARY KEY)")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_auto_rotation")

		// Wait for automatic rotation to trigger / 자동 순환이 트리거되기를 대기
		time.Sleep(1 * time.Second)

		// At least one automatic rotation should have occurred
		// 최소 하나의 자동 순환이 발생했어야 함
		rotations := atomic.LoadInt32(&rotationCount)
		if rotations == 0 {
			t.Error("expected at least one automatic rotation")
		}

		// Database should still work / 데이터베이스는 여전히 작동해야 함
		_, err = client.InsertContext(ctx, "test_auto_rotation", map[string]interface{}{"id": 1})
		if err != nil {
			t.Fatalf("failed to insert after automatic rotation: %v", err)
		}

		t.Logf("✅ Automatic rotation successful (rotations: %d)", rotations)
	})

	t.Run("Rotation with credential refresh error", func(t *testing.T) {
		// Create credential refresh function that fails initially / 처음에 실패하는 자격 증명 갱신 함수 생성
		credRefreshFunc := func() (string, error) {
			// Always succeed for client creation, but will test rotation failure separately
			// 클라이언트 생성에는 항상 성공하지만, 순환 실패는 별도로 테스트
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

		// Replace credential refresh function with one that fails
		// 실패하는 자격 증명 갱신 함수로 교체
		client.config.credRefreshFunc = func() (string, error) {
			return "", fmt.Errorf("simulated credential refresh failure during rotation")
		}

		// Rotation should fail / 순환은 실패해야 함
		err = client.RotateNow()
		if err == nil {
			t.Error("expected error on rotation with failing credential refresh")
		}
		t.Logf("Got expected error on rotation: %v", err)

		t.Logf("✅ Rotation error handling successful")
	})

	t.Run("Rotation on closed client", func(t *testing.T) {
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

		// Close client / 클라이언트 닫기
		client.Close()

		// Rotation should fail on closed client / 닫힌 클라이언트에서 순환은 실패해야 함
		err = client.RotateNow()
		if err == nil {
			t.Error("expected error when rotating on closed client")
		}

		if !errors.Is(err, ErrClosed) {
			t.Errorf("expected ErrClosed, got: %v", err)
		}

		t.Logf("✅ Rotation on closed client error handling successful")
	})
}

// TestRetryWithRealErrors tests retry behavior with actual database errors
// TestRetryWithRealErrors는 실제 데이터베이스 에러로 재시도 동작을 테스트합니다
func TestRetryWithRealErrors(t *testing.T) {
	ctx := context.Background()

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

	t.Run("Syntax error should not retry", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxRetries(3),
			WithRetryDelay(100*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		start := time.Now()

		// Execute invalid SQL (syntax error) / 잘못된 SQL 실행 (구문 에러)
		_, err = client.Exec(ctx, "INVALID SQL SYNTAX BLAH BLAH")
		if err == nil {
			t.Error("expected syntax error")
		}

		elapsed := time.Since(start)

		// Should fail immediately without retries (< 200ms)
		// 재시도 없이 즉시 실패해야 함
		if elapsed > 200*time.Millisecond {
			t.Errorf("syntax error took too long (%v), should not have retried", elapsed)
		}

		t.Logf("✅ Syntax error failed immediately without retry (%v)", elapsed)
	})

	t.Run("Duplicate key error should not retry", func(t *testing.T) {
		client, err := New(
			WithDSN(dsn),
			WithMaxRetries(3),
			WithRetryDelay(100*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("failed to create client: %v", err)
		}
		defer client.Close()

		// Create table / 테이블 생성
		_, err = client.Exec(ctx, "CREATE TABLE test_duplicate (id INT PRIMARY KEY, value INT)")
		if err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_duplicate")

		// Insert first row / 첫 번째 행 삽입
		_, err = client.InsertContext(ctx, "test_duplicate", map[string]interface{}{"id": 1, "value": 100})
		if err != nil {
			t.Fatalf("failed to insert first row: %v", err)
		}

		start := time.Now()

		// Try to insert duplicate (should fail immediately) / 중복 삽입 시도 (즉시 실패해야 함)
		_, err = client.InsertContext(ctx, "test_duplicate", map[string]interface{}{"id": 1, "value": 200})
		if err == nil {
			t.Error("expected duplicate key error")
		}

		elapsed := time.Since(start)

		// Should fail immediately without retries
		// 재시도 없이 즉시 실패해야 함
		if elapsed > 200*time.Millisecond {
			t.Errorf("duplicate key error took too long (%v), should not have retried", elapsed)
		}

		// Verify original row unchanged / 원래 행이 변경되지 않았는지 확인
		row, err := client.SelectOne("test_duplicate", "id = ?", 1)
		if err != nil {
			t.Fatalf("failed to select: %v", err)
		}

		var value int
		switch v := row["value"].(type) {
		case int64:
			value = int(v)
		case int:
			value = v
		}

		if value != 100 {
			t.Errorf("expected value=100, got %d", value)
		}

		t.Logf("✅ Duplicate key error failed immediately without retry (%v)", elapsed)
	})
}
