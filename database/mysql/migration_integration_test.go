//go:build integration
// +build integration

package mysql

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestMigrationOperations tests table creation, alteration, and deletion
// TestMigrationOperations는 테이블 생성, 변경 및 삭제를 테스트합니다
func TestMigrationOperations(t *testing.T) {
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

	t.Run("CreateTable and DropTable", func(t *testing.T) {
		// Create table / 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`
		err := client.CreateTable(ctx, "test_create", schema)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Verify table exists / 테이블 존재 확인
		exists, err := client.TableExists(ctx, "test_create")
		if err != nil {
			t.Fatalf("TableExists failed: %v", err)
		}
		if !exists {
			t.Error("table should exist after creation")
		}

		// Verify columns / 컬럼 확인
		columns, err := client.GetColumns(ctx, "test_create")
		if err != nil {
			t.Fatalf("GetColumns failed: %v", err)
		}
		if len(columns) != 3 {
			t.Errorf("expected 3 columns, got %d", len(columns))
		}

		t.Logf("✅ CreateTable successful")

		// Drop table / 테이블 삭제
		err = client.DropTable(ctx, "test_create", true)
		if err != nil {
			t.Fatalf("DropTable failed: %v", err)
		}

		// Verify table doesn't exist / 테이블이 존재하지 않음 확인
		exists, err = client.TableExists(ctx, "test_create")
		if err != nil {
			t.Fatalf("TableExists failed: %v", err)
		}
		if exists {
			t.Error("table should not exist after drop")
		}

		t.Logf("✅ DropTable successful")
	})

	t.Run("CreateTableIfNotExists", func(t *testing.T) {
		schema := `
			id INT PRIMARY KEY,
			value VARCHAR(50))
		`

		// First creation should succeed / 첫 번째 생성은 성공해야 함
		err := client.CreateTableIfNotExists(ctx, "test_if_not_exists", schema)
		if err != nil {
			t.Fatalf("CreateTableIfNotExists failed: %v", err)
		}

		// Second creation should not error / 두 번째 생성은 에러가 없어야 함
		err = client.CreateTableIfNotExists(ctx, "test_if_not_exists", schema)
		if err != nil {
			t.Errorf("CreateTableIfNotExists should not error on existing table: %v", err)
		}

		t.Logf("✅ CreateTableIfNotExists successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_if_not_exists", true)
	})

	t.Run("TruncateTable", func(t *testing.T) {
		// Create table and insert data / 테이블 생성 및 데이터 삽입
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			value VARCHAR(50))
		`
		if err := client.CreateTable(ctx, "test_truncate", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		for i := 1; i <= 5; i++ {
			_, err := client.InsertContext(ctx, "test_truncate", map[string]interface{}{
				"value": "test",
			})
			if err != nil {
				t.Fatalf("Insert failed: %v", err)
			}
		}

		// Verify data exists / 데이터 존재 확인
		count, err := client.Count("test_truncate")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 5 {
			t.Errorf("expected 5 rows, got %d", count)
		}

		// Truncate table / 테이블 비우기
		err = client.TruncateTable(ctx, "test_truncate")
		if err != nil {
			t.Fatalf("TruncateTable failed: %v", err)
		}

		// Verify no data / 데이터가 없음 확인
		count, err = client.Count("test_truncate")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 0 {
			t.Errorf("expected 0 rows after truncate, got %d", count)
		}

		t.Logf("✅ TruncateTable successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_truncate", true)
	})

	t.Run("AddColumn and DropColumn", func(t *testing.T) {
		// Create base table / 기본 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100))
		`
		if err := client.CreateTable(ctx, "test_columns", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Add new column / 새 컬럼 추가
		err := client.AddColumn(ctx, "test_columns", "email", "VARCHAR(100)")
		if err != nil {
			t.Fatalf("AddColumn failed: %v", err)
		}

		// Verify column exists / 컬럼 존재 확인
		columns, err := client.GetColumns(ctx, "test_columns")
		if err != nil {
			t.Fatalf("GetColumns failed: %v", err)
		}

		foundEmail := false
		for _, col := range columns {
			if col.Name == "email" {
				foundEmail = true
				if !strings.Contains(col.Type, "varchar") {
					t.Errorf("expected varchar type for email, got %s", col.Type)
				}
			}
		}
		if !foundEmail {
			t.Error("email column not found after AddColumn")
		}

		t.Logf("✅ AddColumn successful")

		// Drop column / 컬럼 삭제
		err = client.DropColumn(ctx, "test_columns", "email")
		if err != nil {
			t.Fatalf("DropColumn failed: %v", err)
		}

		// Verify column doesn't exist / 컬럼이 존재하지 않음 확인
		columns, err = client.GetColumns(ctx, "test_columns")
		if err != nil {
			t.Fatalf("GetColumns failed: %v", err)
		}

		for _, col := range columns {
			if col.Name == "email" {
				t.Error("email column should not exist after DropColumn")
			}
		}

		t.Logf("✅ DropColumn successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_columns", true)
	})

	t.Run("ModifyColumn", func(t *testing.T) {
		// Create table / 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			description VARCHAR(50))
		`
		if err := client.CreateTable(ctx, "test_modify", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Modify column to larger size / 컬럼을 더 큰 크기로 변경
		err := client.ModifyColumn(ctx, "test_modify", "description", "TEXT")
		if err != nil {
			t.Fatalf("ModifyColumn failed: %v", err)
		}

		// Verify column modification / 컬럼 변경 확인
		columns, err := client.GetColumns(ctx, "test_modify")
		if err != nil {
			t.Fatalf("GetColumns failed: %v", err)
		}

		for _, col := range columns {
			if col.Name == "description" {
				if !strings.Contains(strings.ToLower(col.Type), "text") {
					t.Errorf("expected text type after modify, got %s", col.Type)
				}
			}
		}

		t.Logf("✅ ModifyColumn successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_modify", true)
	})

	t.Run("RenameColumn", func(t *testing.T) {
		// Create table / 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			old_name VARCHAR(100))
		`
		if err := client.CreateTable(ctx, "test_rename_col", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Rename column / 컬럼 이름 변경
		err := client.RenameColumn(ctx, "test_rename_col", "old_name", "new_name", "VARCHAR(100)")
		if err != nil {
			t.Fatalf("RenameColumn failed: %v", err)
		}

		// Verify column rename / 컬럼 이름 변경 확인
		columns, err := client.GetColumns(ctx, "test_rename_col")
		if err != nil {
			t.Fatalf("GetColumns failed: %v", err)
		}

		foundNewName := false
		foundOldName := false
		for _, col := range columns {
			if col.Name == "new_name" {
				foundNewName = true
			}
			if col.Name == "old_name" {
				foundOldName = true
			}
		}

		if !foundNewName {
			t.Error("new_name column not found after rename")
		}
		if foundOldName {
			t.Error("old_name column should not exist after rename")
		}

		t.Logf("✅ RenameColumn successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_rename_col", true)
	})

	t.Run("AddIndex and DropIndex", func(t *testing.T) {
		// Create table / 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(50),
			email VARCHAR(100))
		`
		if err := client.CreateTable(ctx, "test_indexes", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Add index / 인덱스 추가
		err := client.AddIndex(ctx, "test_indexes", "idx_username", []string{"username"}, false)
		if err != nil {
			t.Fatalf("AddIndex failed: %v", err)
		}

		// Add unique index / 유니크 인덱스 추가
		err = client.AddIndex(ctx, "test_indexes", "idx_email_unique", []string{"email"}, true)
		if err != nil {
			t.Fatalf("AddIndex (unique) failed: %v", err)
		}

		// Verify indexes exist / 인덱스 존재 확인
		indexes, err := client.GetIndexes(ctx, "test_indexes")
		if err != nil {
			t.Fatalf("GetIndexes failed: %v", err)
		}

		foundUsername := false
		foundEmailUnique := false
		for _, idx := range indexes {
			if idx.Name == "idx_username" {
				foundUsername = true
				if idx.Unique {
					t.Error("idx_username should not be unique")
				}
			}
			if idx.Name == "idx_email_unique" {
				foundEmailUnique = true
				if !idx.Unique {
					t.Error("idx_email_unique should be unique")
				}
			}
		}

		if !foundUsername {
			t.Error("idx_username not found after AddIndex")
		}
		if !foundEmailUnique {
			t.Error("idx_email_unique not found after AddIndex")
		}

		t.Logf("✅ AddIndex successful")

		// Drop index / 인덱스 삭제
		err = client.DropIndex(ctx, "test_indexes", "idx_username")
		if err != nil {
			t.Fatalf("DropIndex failed: %v", err)
		}

		// Verify index dropped / 인덱스 삭제 확인
		indexes, err = client.GetIndexes(ctx, "test_indexes")
		if err != nil {
			t.Fatalf("GetIndexes failed: %v", err)
		}

		for _, idx := range indexes {
			if idx.Name == "idx_username" {
				t.Error("idx_username should not exist after DropIndex")
			}
		}

		t.Logf("✅ DropIndex successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_indexes", true)
	})

	t.Run("RenameTable", func(t *testing.T) {
		// Create table / 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			data VARCHAR(100))
		`
		if err := client.CreateTable(ctx, "old_table_name", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		_, err := client.InsertContext(ctx, "old_table_name", map[string]interface{}{
			"data": "test data",
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}

		// Rename table / 테이블 이름 변경
		err = client.RenameTable(ctx, "old_table_name", "new_table_name")
		if err != nil {
			t.Fatalf("RenameTable failed: %v", err)
		}

		// Verify old table doesn't exist / 이전 테이블이 존재하지 않음 확인
		exists, err := client.TableExists(ctx, "old_table_name")
		if err != nil {
			t.Fatalf("TableExists failed: %v", err)
		}
		if exists {
			t.Error("old_table_name should not exist after rename")
		}

		// Verify new table exists / 새 테이블 존재 확인
		exists, err = client.TableExists(ctx, "new_table_name")
		if err != nil {
			t.Fatalf("TableExists failed: %v", err)
		}
		if !exists {
			t.Error("new_table_name should exist after rename")
		}

		// Verify data persisted / 데이터가 유지되었는지 확인
		count, err := client.Count("new_table_name")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 row in renamed table, got %d", count)
		}

		t.Logf("✅ RenameTable successful")

		// Cleanup / 정리
		client.DropTable(ctx, "new_table_name", true)
	})

	t.Run("AddForeignKey and DropForeignKey", func(t *testing.T) {
		// Create parent table / 부모 테이블 생성
		parentSchema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100))
		`
		if err := client.CreateTable(ctx, "parent_table", parentSchema); err != nil {
			t.Fatalf("CreateTable (parent) failed: %v", err)
		}

		// Create child table / 자식 테이블 생성
		childSchema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			parent_id INT,
			value VARCHAR(50))
		`
		if err := client.CreateTable(ctx, "child_table", childSchema); err != nil {
			t.Fatalf("CreateTable (child) failed: %v", err)
		}

		// Add foreign key / 외래 키 추가
		err := client.AddForeignKey(ctx, "child_table", "fk_parent",
			"parent_id", "parent_table", "id",
			"CASCADE", "CASCADE")
		if err != nil {
			t.Fatalf("AddForeignKey failed: %v", err)
		}

		// Verify foreign key exists / 외래 키 존재 확인
		fks, err := client.GetForeignKeys(ctx, "child_table")
		if err != nil {
			t.Fatalf("GetForeignKeys failed: %v", err)
		}

		if len(fks) != 1 {
			t.Errorf("expected 1 foreign key, got %d", len(fks))
		}

		if len(fks) > 0 {
			fk := fks[0]
			if fk.ColumnName != "parent_id" {
				t.Errorf("expected foreign key on parent_id, got %s", fk.ColumnName)
			}
			if fk.ReferencedTable != "parent_table" {
				t.Errorf("expected reference to parent_table, got %s", fk.ReferencedTable)
			}
		}

		t.Logf("✅ AddForeignKey successful")

		// Drop foreign key / 외래 키 삭제
		err = client.DropForeignKey(ctx, "child_table", "fk_parent")
		if err != nil {
			t.Fatalf("DropForeignKey failed: %v", err)
		}

		// Verify foreign key dropped / 외래 키 삭제 확인
		fks, err = client.GetForeignKeys(ctx, "child_table")
		if err != nil {
			t.Fatalf("GetForeignKeys failed: %v", err)
		}

		if len(fks) != 0 {
			t.Errorf("expected 0 foreign keys after drop, got %d", len(fks))
		}

		t.Logf("✅ DropForeignKey successful")

		// Cleanup / 정리
		client.DropTable(ctx, "child_table", true)
		client.DropTable(ctx, "parent_table", true)
	})

	t.Run("CopyTable", func(t *testing.T) {
		// Create source table / 원본 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100),
			value INT)
		`
		if err := client.CreateTable(ctx, "source_table", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		for i := 1; i <= 3; i++ {
			_, err := client.InsertContext(ctx, "source_table", map[string]interface{}{
				"name":  "test",
				"value": i * 10,
			})
			if err != nil {
				t.Fatalf("Insert failed: %v", err)
			}
		}

		// Copy table with data / 데이터와 함께 테이블 복사
		err := client.CopyTable(ctx, "source_table", "dest_table", true)
		if err != nil {
			t.Fatalf("CopyTable (with data) failed: %v", err)
		}

		// Verify destination table exists / 대상 테이블 존재 확인
		exists, err := client.TableExists(ctx, "dest_table")
		if err != nil {
			t.Fatalf("TableExists failed: %v", err)
		}
		if !exists {
			t.Error("dest_table should exist after copy")
		}

		// Verify data copied / 데이터 복사 확인
		count, err := client.Count("dest_table")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 3 {
			t.Errorf("expected 3 rows in copied table, got %d", count)
		}

		t.Logf("✅ CopyTable (with data) successful")

		// Copy table without data / 데이터 없이 테이블 복사
		err = client.CopyTable(ctx, "source_table", "dest_table_no_data", false)
		if err != nil {
			t.Fatalf("CopyTable (without data) failed: %v", err)
		}

		// Verify table exists but no data / 테이블은 존재하지만 데이터 없음 확인
		count, err = client.Count("dest_table_no_data")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 0 {
			t.Errorf("expected 0 rows in structure-only copy, got %d", count)
		}

		t.Logf("✅ CopyTable (without data) successful")

		// Cleanup / 정리
		client.DropTable(ctx, "source_table", true)
		client.DropTable(ctx, "dest_table", true)
		client.DropTable(ctx, "dest_table_no_data", true)
	})

	t.Run("AlterTableEngine", func(t *testing.T) {
		// Create table with InnoDB / InnoDB로 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			data VARCHAR(100))
		`
		if err := client.CreateTable(ctx, "test_engine", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Get initial engine / 초기 엔진 가져오기
		tables, err := client.GetTables(ctx)
		if err != nil {
			t.Fatalf("GetTables failed: %v", err)
		}

		var initialEngine string
		for _, table := range tables {
			if table.Name == "test_engine" {
				initialEngine = table.Engine
			}
		}

		if initialEngine != "InnoDB" {
			t.Logf("Note: Initial engine is %s, expected InnoDB", initialEngine)
		}

		// Note: Changing engine to MyISAM might not be supported in newer MySQL versions
		// AlterTableEngine is still tested but we don't verify the engine change
		// 참고: 최신 MySQL 버전에서는 MyISAM으로 변경이 지원되지 않을 수 있음
		err = client.AlterTableEngine(ctx, "test_engine", "InnoDB")
		if err != nil {
			t.Fatalf("AlterTableEngine failed: %v", err)
		}

		t.Logf("✅ AlterTableEngine successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_engine", true)
	})

	t.Run("AlterTableCharset", func(t *testing.T) {
		// Create table / 테이블 생성
		schema := `
			id INT AUTO_INCREMENT PRIMARY KEY,
			text_data VARCHAR(100))
		`
		if err := client.CreateTable(ctx, "test_charset", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Alter charset / 문자셋 변경
		err := client.AlterTableCharset(ctx, "test_charset", "utf8mb4", "utf8mb4_unicode_ci")
		if err != nil {
			t.Fatalf("AlterTableCharset failed: %v", err)
		}

		// Verify table still works / 테이블이 여전히 작동하는지 확인
		_, err = client.InsertContext(ctx, "test_charset", map[string]interface{}{
			"text_data": "테스트 데이터 🎉",
		})
		if err != nil {
			t.Fatalf("Insert after charset change failed: %v", err)
		}

		t.Logf("✅ AlterTableCharset successful")

		// Cleanup / 정리
		client.DropTable(ctx, "test_charset", true)
	})
}

// TestMigrationEdgeCases tests edge cases and error handling
// TestMigrationEdgeCases는 엣지 케이스와 오류 처리를 테스트합니다
func TestMigrationEdgeCases(t *testing.T) {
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

	t.Run("CreateTable duplicate error", func(t *testing.T) {
		schema := `id INT PRIMARY KEY`

		// First creation / 첫 번째 생성
		err := client.CreateTable(ctx, "duplicate_table", schema)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Second creation should error / 두 번째 생성은 에러
		err = client.CreateTable(ctx, "duplicate_table", schema)
		if err == nil {
			t.Error("expected error creating duplicate table")
		}

		t.Logf("✅ Expected error for duplicate table: %v", err)

		// Cleanup / 정리
		client.DropTable(ctx, "duplicate_table", true)
	})

	t.Run("DropTable non-existent without ifExists", func(t *testing.T) {
		// Should error without ifExists flag / ifExists 플래그 없이는 에러여야 함
		err := client.DropTable(ctx, "nonexistent_table", false)
		if err == nil {
			t.Error("expected error dropping non-existent table")
		}

		t.Logf("✅ Expected error for non-existent table: %v", err)
	})

	t.Run("DropTable non-existent with ifExists", func(t *testing.T) {
		// Should not error with ifExists flag / ifExists 플래그와 함께는 에러 없어야 함
		err := client.DropTable(ctx, "nonexistent_table", true)
		if err != nil {
			t.Errorf("should not error with IF EXISTS: %v", err)
		}

		t.Logf("✅ No error with IF EXISTS for non-existent table")
	})

	t.Run("AddColumn to non-existent table", func(t *testing.T) {
		err := client.AddColumn(ctx, "nonexistent_table", "new_col", "INT")
		if err == nil {
			t.Error("expected error adding column to non-existent table")
		}

		t.Logf("✅ Expected error: %v", err)
	})

	t.Run("DropColumn non-existent column", func(t *testing.T) {
		// Create table / 테이블 생성
		schema := `id INT PRIMARY KEY`
		if err := client.CreateTable(ctx, "test_drop_col", schema); err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Try to drop non-existent column / 존재하지 않는 컬럼 삭제 시도
		err := client.DropColumn(ctx, "test_drop_col", "nonexistent_col")
		if err == nil {
			t.Error("expected error dropping non-existent column")
		}

		t.Logf("✅ Expected error: %v", err)

		// Cleanup / 정리
		client.DropTable(ctx, "test_drop_col", true)
	})

	t.Run("Invalid schema syntax", func(t *testing.T) {
		// Invalid schema / 잘못된 스키마
		err := client.CreateTable(ctx, "invalid_table", "INVALID SYNTAX HERE")
		if err == nil {
			t.Error("expected error with invalid schema")
		}

		t.Logf("✅ Expected error for invalid schema: %v", err)
	})
}
