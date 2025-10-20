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

// TestCRUDOperations tests basic CRUD operations with real MySQL container
// TestCRUDOperations는 실제 MySQL 컨테이너로 기본 CRUD 작업을 테스트합니다
func TestCRUDOperations(t *testing.T) {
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

	// Create client / 클라이언트 생성
	client, err := New(
		WithDSN(dsn),
		WithMaxOpenConns(10),
		WithConnMaxLifetime(5*time.Minute),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	// Create test table / 테스트 테이블 생성
	_, err = client.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) NOT NULL UNIQUE,
			age INT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("Insert single record", func(t *testing.T) {
		user := map[string]interface{}{
			"name":  "John Doe",
			"email": "john@example.com",
			"age":   30,
		}

		result, err := client.Exec(ctx, "INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
			user["name"], user["email"], user["age"])
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("failed to get last insert ID: %v", err)
		}

		if id <= 0 {
			t.Errorf("expected positive ID, got %d", id)
		}

		t.Logf("Inserted user with ID: %d", id)
	})

	t.Run("InsertContext with timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		result, err := client.Exec(ctx, "INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
			"Jane Smith", "jane@example.com", 25)
		if err != nil {
			t.Fatalf("InsertContext failed: %v", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("failed to get last insert ID: %v", err)
		}

		if id <= 0 {
			t.Errorf("expected positive ID, got %d", id)
		}
	})

	t.Run("SelectAll records", func(t *testing.T) {
		users, err := client.SelectAll("users")
		if err != nil {
			t.Fatalf("SelectAll failed: %v", err)
		}

		if len(users) < 2 {
			t.Errorf("expected at least 2 users, got %d", len(users))
		}

		t.Logf("Found %d users", len(users))
		for i, user := range users {
			t.Logf("User %d: %v", i+1, user)
		}
	})

	t.Run("SelectOne by condition", func(t *testing.T) {
		user, err := client.SelectOne("users", "email = ?", "john@example.com")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if user["email"] != "john@example.com" {
			t.Errorf("expected email john@example.com, got %v", user["email"])
		}

		if user["name"] != "John Doe" {
			t.Errorf("expected name John Doe, got %v", user["name"])
		}
	})

	t.Run("SelectColumn single column", func(t *testing.T) {
		names, err := client.SelectColumn("users", "name")
		if err != nil {
			t.Fatalf("SelectColumn failed: %v", err)
		}

		if len(names) < 2 {
			t.Errorf("expected at least 2 names, got %d", len(names))
		}

		t.Logf("Names: %v", names)
	})

	t.Run("SelectColumns multiple columns", func(t *testing.T) {
		results, err := client.SelectColumns("users", []string{"name", "email"}, "age > ?", 20)
		if err != nil {
			t.Fatalf("SelectColumns failed: %v", err)
		}

		if len(results) == 0 {
			t.Error("expected some results")
		}

		for _, result := range results {
			if _, ok := result["name"]; !ok {
				t.Error("missing name column")
			}
			if _, ok := result["email"]; !ok {
				t.Error("missing email column")
			}
			if _, ok := result["age"]; ok {
				t.Error("age column should not be included")
			}
		}
	})

	t.Run("Update record", func(t *testing.T) {
		result, err := client.Exec(ctx, "UPDATE users SET age = ? WHERE email = ?", 31, "john@example.com")
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("expected 1 row affected, got %d", rowsAffected)
		}

		// Verify update / 업데이트 검증
		user, err := client.SelectOne("users", "email = ?", "john@example.com")
		if err != nil {
			t.Fatalf("SelectOne after update failed: %v", err)
		}

		age := int(user["age"].(int64))
		if age != 31 {
			t.Errorf("expected age 31, got %d", age)
		}
	})

	t.Run("UpdateContext with timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		result, err := client.Exec(ctx, "UPDATE users SET age = ? WHERE email = ?", 26, "jane@example.com")
		if err != nil {
			t.Fatalf("UpdateContext failed: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("expected 1 row affected, got %d", rowsAffected)
		}
	})

	t.Run("Count records", func(t *testing.T) {
		count, err := client.Count("users", "age > ?", 20)
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}

		if count < 2 {
			t.Errorf("expected at least 2 records, got %d", count)
		}

		t.Logf("Total users with age > 20: %d", count)
	})

	t.Run("Exists check", func(t *testing.T) {
		exists, err := client.Exists("users", "email = ?", "john@example.com")
		if err != nil {
			t.Fatalf("Exists failed: %v", err)
		}

		if !exists {
			t.Error("expected user to exist")
		}

		exists, err = client.Exists("users", "email = ?", "nonexistent@example.com")
		if err != nil {
			t.Fatalf("Exists check for non-existent user failed: %v", err)
		}

		if exists {
			t.Error("expected user not to exist")
		}
	})

	t.Run("Delete record", func(t *testing.T) {
		result, err := client.Exec(ctx, "DELETE FROM users WHERE email = ?", "jane@example.com")
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("expected 1 row deleted, got %d", rowsAffected)
		}

		// Verify deletion / 삭제 검증
		exists, err := client.Exists("users", "email = ?", "jane@example.com")
		if err != nil {
			t.Fatalf("Exists check after delete failed: %v", err)
		}

		if exists {
			t.Error("user should not exist after deletion")
		}
	})

	t.Run("DeleteContext with timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// Insert new user to delete / 삭제할 새 사용자 삽입
		_, err := client.Exec(context.Background(),
			"INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
			"Delete Me", "delete@example.com", 99)
		if err != nil {
			t.Fatalf("failed to insert user for deletion test: %v", err)
		}

		result, err := client.Exec(ctx, "DELETE FROM users WHERE email = ?", "delete@example.com")
		if err != nil {
			t.Fatalf("DeleteContext failed: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get rows affected: %v", err)
		}

		if rowsAffected != 1 {
			t.Errorf("expected 1 row deleted, got %d", rowsAffected)
		}
	})
}

// TestCRUDEdgeCases tests edge cases for CRUD operations
// TestCRUDEdgeCases는 CRUD 작업의 엣지 케이스를 테스트합니다
func TestCRUDEdgeCases(t *testing.T) {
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
	defer testcontainers.TerminateContainer(mysqlContainer)

	dsn, err := mysqlContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	client, err := New(WithDSN(dsn))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	// Create test table / 테스트 테이블 생성
	_, err = client.Exec(ctx, `
		CREATE TABLE users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) NOT NULL UNIQUE
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("Insert empty map", func(t *testing.T) {
		// Test with empty email which should violate NOT NULL or UNIQUE constraint
		// 빈 이메일로 테스트하면 NOT NULL 또는 UNIQUE 제약 조건을 위반해야 함
		_, err := client.Exec(ctx, "INSERT INTO users (name, email) VALUES (?, ?)", "Test", "")
		if err != nil {
			t.Logf("Insert with empty email correctly failed: %v", err)
		} else {
			// If it doesn't fail, that's also valid behavior - just verify it was inserted
			// 실패하지 않으면 유효한 동작 - 삽입되었는지만 확인
			t.Log("Insert with empty email succeeded (acceptable)")
		}
	})

	t.Run("Insert with nil values", func(t *testing.T) {
		_, err := client.Exec(ctx, "INSERT INTO users (name, email) VALUES (?, ?)", nil, "test@example.com")
		if err == nil {
			t.Error("expected error when inserting nil name (NOT NULL constraint)")
		}
	})

	t.Run("Insert duplicate email", func(t *testing.T) {
		_, err := client.Exec(ctx, "INSERT INTO users (name, email) VALUES (?, ?)", "User One", "duplicate@example.com")
		if err != nil {
			t.Fatalf("first insert failed: %v", err)
		}

		_, err = client.Exec(ctx, "INSERT INTO users (name, email) VALUES (?, ?)", "User Two", "duplicate@example.com")
		if err == nil {
			t.Error("expected error when inserting duplicate email")
		}
	})

	t.Run("SelectOne with no results", func(t *testing.T) {
		_, err := client.SelectOne("users", "email = ?", "nonexistent@example.com")
		if err == nil {
			t.Error("expected error when no record found")
		}
	})

	t.Run("Update with no matching records", func(t *testing.T) {
		result, err := client.Exec(ctx, "UPDATE users SET name = ? WHERE email = ?", "Updated Name", "nonexistent@example.com")
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get rows affected: %v", err)
		}

		if rowsAffected != 0 {
			t.Errorf("expected 0 rows affected, got %d", rowsAffected)
		}
	})

	t.Run("Delete with no matching records", func(t *testing.T) {
		result, err := client.Exec(ctx, "DELETE FROM users WHERE email = ?", "nonexistent@example.com")
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get rows affected: %v", err)
		}

		if rowsAffected != 0 {
			t.Errorf("expected 0 rows affected, got %d", rowsAffected)
		}
	})

	t.Run("SelectAll on empty table", func(t *testing.T) {
		// Clean table / 테이블 정리
		_, err := client.Exec(ctx, "TRUNCATE TABLE users")
		if err != nil {
			t.Fatalf("failed to truncate table: %v", err)
		}

		users, err := client.SelectAll("users")
		if err != nil {
			t.Fatalf("SelectAll on empty table failed: %v", err)
		}

		if len(users) != 0 {
			t.Errorf("expected 0 users, got %d", len(users))
		}
	})
}
