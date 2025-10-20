//go:build integration
// +build integration

package mysql

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestSoftDelete tests soft delete functionality
// TestSoftDelete는 소프트 삭제 기능을 테스트합니다
func TestSoftDelete(t *testing.T) {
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

	client, err := New(
		WithDSN(dsn),
		WithMaxOpenConns(5),
		WithMaxIdleConns(2),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	t.Run("SoftDelete basic operation", func(t *testing.T) {
		// Create test table with deleted_at column / deleted_at 컬럼이 있는 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_soft_delete (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				deleted_at TIMESTAMP NULL DEFAULT NULL
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_soft_delete")

		// Insert test data / 테스트 데이터 삽입
		result, err := client.InsertContext(ctx, "test_soft_delete", map[string]interface{}{
			"name": "Alice",
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}
		id, _ := result.LastInsertId()

		// Soft delete / 소프트 삭제
		_, err = client.SoftDelete(ctx, "test_soft_delete", "id = ?", id)
		if err != nil {
			t.Fatalf("SoftDelete failed: %v", err)
		}

		// Verify row is not returned by normal select / 일반 select에서 반환되지 않음을 확인
		rows, err := client.SelectAll("test_soft_delete")
		if err != nil {
			t.Fatalf("SelectAll failed: %v", err)
		}
		if len(rows) != 0 {
			t.Errorf("expected 0 rows (soft deleted), got %d", len(rows))
		}

		// Verify deleted_at is set / deleted_at이 설정되었는지 확인
		row, err := client.SelectOne("test_soft_delete WHERE deleted_at IS NOT NULL")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}
		if row == nil {
			t.Error("expected to find soft deleted row")
		} else {
			t.Logf("Soft deleted row: %v", row)
		}

		t.Logf("✅ SoftDelete basic operation successful")
	})

	t.Run("Restore soft deleted record", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_restore (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				deleted_at TIMESTAMP NULL DEFAULT NULL
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_restore")

		// Insert and soft delete / 삽입 후 소프트 삭제
		result, err := client.InsertContext(ctx, "test_restore", map[string]interface{}{
			"name": "Bob",
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}
		id, _ := result.LastInsertId()

		_, err = client.SoftDelete(ctx, "test_restore", "id = ?", id)
		if err != nil {
			t.Fatalf("SoftDelete failed: %v", err)
		}

		// Restore / 복원
		_, err = client.Restore(ctx, "test_restore", "id = ?", id)
		if err != nil {
			t.Fatalf("Restore failed: %v", err)
		}

		// Verify row is returned / 행이 반환되는지 확인
		rows, err := client.SelectAll("test_restore")
		if err != nil {
			t.Fatalf("SelectAll failed: %v", err)
		}
		if len(rows) != 1 {
			t.Errorf("expected 1 row (restored), got %d", len(rows))
		}

		t.Logf("✅ Restore successful")
	})

	t.Run("SelectAllWithTrashed", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_with_trashed (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				deleted_at TIMESTAMP NULL DEFAULT NULL
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_with_trashed")

		// Insert multiple records / 여러 레코드 삽입
		client.InsertContext(ctx, "test_with_trashed", map[string]interface{}{"name": "Alice"})
		result, _ := client.InsertContext(ctx, "test_with_trashed", map[string]interface{}{"name": "Bob"})
		id, _ := result.LastInsertId()
		client.InsertContext(ctx, "test_with_trashed", map[string]interface{}{"name": "Charlie"})

		// Soft delete one / 하나 소프트 삭제
		client.SoftDelete(ctx, "test_with_trashed", "id = ?", id)

		// SelectAll should return 2 / SelectAll은 2개 반환해야 함
		rows, err := client.SelectAll("test_with_trashed")
		if err != nil {
			t.Fatalf("SelectAll failed: %v", err)
		}
		if len(rows) != 2 {
			t.Errorf("SelectAll: expected 2 rows, got %d", len(rows))
		}

		// SelectAllWithTrashed should return 3 / SelectAllWithTrashed는 3개 반환해야 함
		rowsWithTrashed, err := client.SelectAllWithTrashed(ctx, "test_with_trashed")
		if err != nil {
			t.Fatalf("SelectAllWithTrashed failed: %v", err)
		}
		if len(rowsWithTrashed) != 3 {
			t.Errorf("SelectAllWithTrashed: expected 3 rows, got %d", len(rowsWithTrashed))
		}

		t.Logf("✅ SelectAllWithTrashed successful")
	})

	t.Run("SelectAllOnlyTrashed", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_only_trashed (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				deleted_at TIMESTAMP NULL DEFAULT NULL
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_only_trashed")

		// Insert and soft delete some records / 일부 레코드 삽입 및 소프트 삭제
		result1, _ := client.InsertContext(ctx, "test_only_trashed", map[string]interface{}{"name": "Alice"})
		id1, _ := result1.LastInsertId()
		client.InsertContext(ctx, "test_only_trashed", map[string]interface{}{"name": "Bob"})
		result3, _ := client.InsertContext(ctx, "test_only_trashed", map[string]interface{}{"name": "Charlie"})
		id3, _ := result3.LastInsertId()

		// Soft delete Alice and Charlie / Alice와 Charlie 소프트 삭제
		client.SoftDelete(ctx, "test_only_trashed", "id = ?", id1)
		client.SoftDelete(ctx, "test_only_trashed", "id = ?", id3)

		// SelectAllOnlyTrashed should return 2 / SelectAllOnlyTrashed는 2개 반환해야 함
		trashedRows, err := client.SelectAllOnlyTrashed(ctx, "test_only_trashed")
		if err != nil {
			t.Fatalf("SelectAllOnlyTrashed failed: %v", err)
		}
		if len(trashedRows) != 2 {
			t.Errorf("SelectAllOnlyTrashed: expected 2 rows, got %d", len(trashedRows))
		}

		t.Logf("✅ SelectAllOnlyTrashed successful")
	})

	t.Run("PermanentDelete", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_permanent_delete (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				deleted_at TIMESTAMP NULL DEFAULT NULL
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_permanent_delete")

		// Insert and soft delete / 삽입 후 소프트 삭제
		result, err := client.InsertContext(ctx, "test_permanent_delete", map[string]interface{}{
			"name": "ToDelete",
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}
		id, _ := result.LastInsertId()

		_, err = client.SoftDelete(ctx, "test_permanent_delete", "id = ?", id)
		if err != nil {
			t.Fatalf("SoftDelete failed: %v", err)
		}

		// Verify soft deleted / 소프트 삭제 확인
		trashedRows, _ := client.SelectAllOnlyTrashed(ctx, "test_permanent_delete")
		if len(trashedRows) != 1 {
			t.Errorf("expected 1 soft deleted row, got %d", len(trashedRows))
		}

		// Permanent delete / 영구 삭제
		_, err = client.PermanentDelete(ctx, "test_permanent_delete", "id = ?", id)
		if err != nil {
			t.Fatalf("PermanentDelete failed: %v", err)
		}

		// Verify permanently deleted / 영구 삭제 확인
		trashedRows, _ = client.SelectAllOnlyTrashed(ctx, "test_permanent_delete")
		if len(trashedRows) != 0 {
			t.Errorf("expected 0 rows after permanent delete, got %d", len(trashedRows))
		}

		t.Logf("✅ PermanentDelete successful")
	})

	t.Run("CountWithTrashed", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_count_trashed (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				deleted_at TIMESTAMP NULL DEFAULT NULL
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_count_trashed")

		// Insert records / 레코드 삽입
		client.InsertContext(ctx, "test_count_trashed", map[string]interface{}{"name": "Alice"})
		result, _ := client.InsertContext(ctx, "test_count_trashed", map[string]interface{}{"name": "Bob"})
		id, _ := result.LastInsertId()
		client.InsertContext(ctx, "test_count_trashed", map[string]interface{}{"name": "Charlie"})

		// Soft delete one / 하나 소프트 삭제
		client.SoftDelete(ctx, "test_count_trashed", "id = ?", id)

		// Count should return 2 / Count는 2 반환해야 함
		count, err := client.Count("test_count_trashed")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 2 {
			t.Errorf("Count: expected 2, got %d", count)
		}

		// CountWithTrashed should return 3 / CountWithTrashed는 3 반환해야 함
		countWithTrashed, err := client.CountWithTrashed(ctx, "test_count_trashed")
		if err != nil {
			t.Fatalf("CountWithTrashed failed: %v", err)
		}
		if countWithTrashed != 3 {
			t.Errorf("CountWithTrashed: expected 3, got %d", countWithTrashed)
		}

		t.Logf("✅ CountWithTrashed successful")
	})

	t.Run("CountOnlyTrashed", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_count_only_trashed (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				deleted_at TIMESTAMP NULL DEFAULT NULL
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_count_only_trashed")

		// Insert and soft delete some / 일부 삽입 및 소프트 삭제
		result1, _ := client.InsertContext(ctx, "test_count_only_trashed", map[string]interface{}{"name": "Alice"})
		id1, _ := result1.LastInsertId()
		client.InsertContext(ctx, "test_count_only_trashed", map[string]interface{}{"name": "Bob"})
		result3, _ := client.InsertContext(ctx, "test_count_only_trashed", map[string]interface{}{"name": "Charlie"})
		id3, _ := result3.LastInsertId()

		client.SoftDelete(ctx, "test_count_only_trashed", "id = ?", id1)
		client.SoftDelete(ctx, "test_count_only_trashed", "id = ?", id3)

		// CountOnlyTrashed should return 2 / CountOnlyTrashed는 2 반환해야 함
		countOnlyTrashed, err := client.CountOnlyTrashed(ctx, "test_count_only_trashed")
		if err != nil {
			t.Fatalf("CountOnlyTrashed failed: %v", err)
		}
		if countOnlyTrashed != 2 {
			t.Errorf("CountOnlyTrashed: expected 2, got %d", countOnlyTrashed)
		}

		t.Logf("✅ CountOnlyTrashed successful")
	})

	t.Run("Soft delete without deleted_at column", func(t *testing.T) {
		// Create table WITHOUT deleted_at column / deleted_at 컬럼 없이 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_no_deleted_at (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_no_deleted_at")

		// Insert data / 데이터 삽입
		result, err := client.InsertContext(ctx, "test_no_deleted_at", map[string]interface{}{
			"name": "Test",
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}
		id, _ := result.LastInsertId()

		// SoftDelete should fail / SoftDelete는 실패해야 함
		_, err = client.SoftDelete(ctx, "test_no_deleted_at", "id = ?", id)
		if err == nil {
			t.Error("expected error for soft delete without deleted_at column")
		} else {
			t.Logf("✅ Expected error: %v", err)
		}
	})
}
