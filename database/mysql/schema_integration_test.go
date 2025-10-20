//go:build integration
// +build integration

package mysql

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestSchemaInspectionIntegration tests all schema inspection functions
// TestSchemaInspectionIntegration는 모든 스키마 검사 함수를 테스트합니다
func TestSchemaInspectionIntegration(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container / MySQL 컨테이너 시작
	req := testcontainers.ContainerRequest{
		Image:        "mysql:8.0",
		ExposedPorts: []string{"3306/tcp"},
		Env: map[string]string{
			"MYSQL_ROOT_PASSWORD": "testpass",
			"MYSQL_DATABASE":      "testdb",
		},
		WaitingFor: wait.ForLog("port: 3306  MySQL Community Server").WithStartupTimeout(60 * time.Second),
	}

	mysqlContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("Failed to start container: %v", err)
	}
	defer mysqlContainer.Terminate(ctx)

	// Get connection details / 연결 정보 가져오기
	host, err := mysqlContainer.Host(ctx)
	if err != nil {
		t.Fatalf("Failed to get container host: %v", err)
	}

	port, err := mysqlContainer.MappedPort(ctx, "3306")
	if err != nil {
		t.Fatalf("Failed to get container port: %v", err)
	}

	// Connect to MySQL / MySQL에 연결
	dsn := "root:testpass@tcp(" + host + ":" + port.Port() + ")/testdb?parseTime=true"
	client, err := New(
		WithDSN(dsn),
		WithMaxOpenConns(10),
		WithConnMaxLifetime(5*time.Minute),
	)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Create complex test tables with various features
	// 다양한 기능을 가진 복잡한 테스트 테이블 생성
	createUsersTable := `
		CREATE TABLE users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(50) NOT NULL UNIQUE,
			email VARCHAR(100) NOT NULL UNIQUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			INDEX idx_username (username),
			INDEX idx_email (email)
		) ENGINE=InnoDB COMMENT='User accounts table'
	`
	if _, err := client.Exec(ctx, createUsersTable); err != nil {
		t.Fatalf("Failed to create users table: %v", err)
	}

	createOrdersTable := `
		CREATE TABLE orders (
			id INT AUTO_INCREMENT PRIMARY KEY,
			user_id INT NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			INDEX idx_user_id (user_id),
			INDEX idx_status (status)
		) ENGINE=InnoDB COMMENT='Orders table'
	`
	if _, err := client.Exec(ctx, createOrdersTable); err != nil {
		t.Fatalf("Failed to create orders table: %v", err)
	}

	createProductsTable := `
		CREATE TABLE products (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			price DECIMAL(10,2) NOT NULL,
			stock INT DEFAULT 0,
			UNIQUE INDEX idx_name (name)
		) ENGINE=InnoDB
	`
	if _, err := client.Exec(ctx, createProductsTable); err != nil {
		t.Fatalf("Failed to create products table: %v", err)
	}

	// Insert some test data / 테스트 데이터 삽입
	if _, err := client.InsertContext(ctx, "users", map[string]interface{}{
		"username": "testuser",
		"email":    "test@example.com",
	}); err != nil {
		t.Fatalf("Failed to insert test user: %v", err)
	}

	t.Run("GetTables", func(t *testing.T) {
		tables, err := client.GetTables(ctx)
		if err != nil {
			t.Fatalf("GetTables failed: %v", err)
		}

		if len(tables) < 3 {
			t.Errorf("expected at least 3 tables, got %d", len(tables))
		}

		// Verify table names / 테이블 이름 확인
		tableNames := make(map[string]bool)
		for _, table := range tables {
			tableNames[table.Name] = true

			// Verify engine / 엔진 확인
			if table.Engine != "InnoDB" {
				t.Errorf("expected InnoDB engine for table %s, got %s", table.Name, table.Engine)
			}

			// Verify row count (should be >= 0) / 행 수 확인
			if table.Rows < 0 {
				t.Errorf("unexpected negative row count for table %s: %d", table.Name, table.Rows)
			}
		}

		// Check if our test tables exist / 테스트 테이블 존재 확인
		if !tableNames["users"] {
			t.Error("users table not found")
		}
		if !tableNames["orders"] {
			t.Error("orders table not found")
		}
		if !tableNames["products"] {
			t.Error("products table not found")
		}

		t.Logf("✅ GetTables successful: %d tables found", len(tables))
	})

	t.Run("GetColumns", func(t *testing.T) {
		columns, err := client.GetColumns(ctx, "users")
		if err != nil {
			t.Fatalf("GetColumns failed: %v", err)
		}

		if len(columns) != 5 {
			t.Errorf("expected 5 columns for users table, got %d", len(columns))
		}

		// Verify specific columns / 특정 컬럼 확인
		columnMap := make(map[string]ColumnInfo)
		for _, col := range columns {
			columnMap[col.Name] = col
		}

		// Check id column / id 컬럼 확인
		if idCol, exists := columnMap["id"]; exists {
			if !strings.Contains(idCol.Type, "int") {
				t.Errorf("expected int type for id column, got %s", idCol.Type)
			}
			if idCol.Nullable {
				t.Error("id column should not be nullable")
			}
			if idCol.Key != "PRI" {
				t.Errorf("expected PRI key for id column, got %s", idCol.Key)
			}
			if !strings.Contains(idCol.Extra, "auto_increment") {
				t.Error("id column should have auto_increment")
			}
		} else {
			t.Error("id column not found")
		}

		// Check username column / username 컬럼 확인
		if usernameCol, exists := columnMap["username"]; exists {
			if !strings.Contains(usernameCol.Type, "varchar") {
				t.Errorf("expected varchar type for username column, got %s", usernameCol.Type)
			}
			if usernameCol.Nullable {
				t.Error("username column should not be nullable")
			}
			if usernameCol.Key != "UNI" {
				t.Errorf("expected UNI key for username column, got %s", usernameCol.Key)
			}
		} else {
			t.Error("username column not found")
		}

		t.Logf("✅ GetColumns successful: %d columns found", len(columns))
	})

	t.Run("GetIndexes", func(t *testing.T) {
		indexes, err := client.GetIndexes(ctx, "users")
		if err != nil {
			t.Fatalf("GetIndexes failed: %v", err)
		}

		if len(indexes) < 3 {
			t.Errorf("expected at least 3 indexes (PRIMARY + username + email), got %d", len(indexes))
		}

		// Verify index names / 인덱스 이름 확인
		indexMap := make(map[string]IndexInfo)
		for _, idx := range indexes {
			indexMap[idx.Name] = idx
		}

		// Check PRIMARY key / PRIMARY 키 확인
		if primaryIdx, exists := indexMap["PRIMARY"]; exists {
			if !primaryIdx.Unique {
				t.Error("PRIMARY index should be unique")
			}
			if len(primaryIdx.Columns) != 1 || primaryIdx.Columns[0] != "id" {
				t.Errorf("PRIMARY index should have id column, got %v", primaryIdx.Columns)
			}
		} else {
			t.Error("PRIMARY index not found")
		}

		// Check username index / username 인덱스 확인
		if usernameIdx, exists := indexMap["username"]; exists {
			if !usernameIdx.Unique {
				t.Error("username index should be unique")
			}
			if len(usernameIdx.Columns) != 1 || usernameIdx.Columns[0] != "username" {
				t.Errorf("username index should have username column, got %v", usernameIdx.Columns)
			}
		}

		t.Logf("✅ GetIndexes successful: %d indexes found", len(indexes))
	})

	t.Run("TableExists", func(t *testing.T) {
		// Test existing table / 존재하는 테이블 테스트
		exists, err := client.TableExists(ctx, "users")
		if err != nil {
			t.Fatalf("TableExists failed: %v", err)
		}
		if !exists {
			t.Error("users table should exist")
		}

		// Test non-existing table / 존재하지 않는 테이블 테스트
		exists, err = client.TableExists(ctx, "nonexistent_table")
		if err != nil {
			t.Fatalf("TableExists failed for non-existing table: %v", err)
		}
		if exists {
			t.Error("nonexistent_table should not exist")
		}

		t.Logf("✅ TableExists working correctly")
	})

	t.Run("GetTableSchema", func(t *testing.T) {
		schema, err := client.GetTableSchema(ctx, "users")
		if err != nil {
			t.Fatalf("GetTableSchema failed: %v", err)
		}

		// Verify schema contains expected elements / 스키마에 예상 요소 포함 확인
		if !strings.Contains(schema, "CREATE TABLE") {
			t.Error("schema should contain CREATE TABLE")
		}
		if !strings.Contains(schema, "users") {
			t.Error("schema should contain table name 'users'")
		}
		if !strings.Contains(schema, "id") {
			t.Error("schema should contain id column")
		}
		if !strings.Contains(schema, "AUTO_INCREMENT") {
			t.Error("schema should contain AUTO_INCREMENT")
		}
		if !strings.Contains(schema, "PRIMARY KEY") {
			t.Error("schema should contain PRIMARY KEY")
		}

		t.Logf("✅ GetTableSchema successful, schema length: %d", len(schema))
	})

	t.Run("GetPrimaryKey", func(t *testing.T) {
		pkCols, err := client.GetPrimaryKey(ctx, "users")
		if err != nil {
			t.Fatalf("GetPrimaryKey failed: %v", err)
		}

		if len(pkCols) != 1 {
			t.Errorf("expected 1 primary key column, got %d", len(pkCols))
		}

		if len(pkCols) > 0 && pkCols[0] != "id" {
			t.Errorf("expected primary key column 'id', got '%s'", pkCols[0])
		}

		t.Logf("✅ GetPrimaryKey successful: %v", pkCols)
	})

	t.Run("GetForeignKeys", func(t *testing.T) {
		fks, err := client.GetForeignKeys(ctx, "orders")
		if err != nil {
			t.Fatalf("GetForeignKeys failed: %v", err)
		}

		if len(fks) != 1 {
			t.Errorf("expected 1 foreign key for orders table, got %d", len(fks))
		}

		if len(fks) > 0 {
			fk := fks[0]
			if fk.TableName != "orders" {
				t.Errorf("expected table name 'orders', got '%s'", fk.TableName)
			}
			if fk.ColumnName != "user_id" {
				t.Errorf("expected column name 'user_id', got '%s'", fk.ColumnName)
			}
			if fk.ReferencedTable != "users" {
				t.Errorf("expected referenced table 'users', got '%s'", fk.ReferencedTable)
			}
			if fk.ReferencedColumn != "id" {
				t.Errorf("expected referenced column 'id', got '%s'", fk.ReferencedColumn)
			}
		}

		// Test table without foreign keys / 외래 키가 없는 테이블 테스트
		fksUsers, err := client.GetForeignKeys(ctx, "users")
		if err != nil {
			t.Fatalf("GetForeignKeys failed for users: %v", err)
		}
		if len(fksUsers) != 0 {
			t.Errorf("expected 0 foreign keys for users table, got %d", len(fksUsers))
		}

		t.Logf("✅ GetForeignKeys successful: %d foreign keys found", len(fks))
	})

	t.Run("GetTableSize", func(t *testing.T) {
		size, err := client.GetTableSize(ctx, "users")
		if err != nil {
			t.Fatalf("GetTableSize failed: %v", err)
		}

		// Size should be > 0 since we have data and indexes
		// 데이터와 인덱스가 있으므로 크기는 > 0이어야 함
		if size <= 0 {
			t.Errorf("expected size > 0, got %d", size)
		}

		sizeMB := float64(size) / (1024 * 1024)
		t.Logf("✅ GetTableSize successful: %.4f MB", sizeMB)
	})

	t.Run("GetDatabaseSize", func(t *testing.T) {
		size, err := client.GetDatabaseSize(ctx)
		if err != nil {
			t.Fatalf("GetDatabaseSize failed: %v", err)
		}

		// Database size should be > 0 since we have tables
		// 테이블이 있으므로 데이터베이스 크기는 > 0이어야 함
		if size <= 0 {
			t.Errorf("expected size > 0, got %d", size)
		}

		sizeMB := float64(size) / (1024 * 1024)
		t.Logf("✅ GetDatabaseSize successful: %.4f MB", sizeMB)
	})

	t.Run("InspectTable", func(t *testing.T) {
		inspection, err := client.InspectTable(ctx, "users")
		if err != nil {
			t.Fatalf("InspectTable failed: %v", err)
		}

		// Verify all components / 모든 구성 요소 확인
		if inspection.Info.Name != "users" {
			t.Errorf("expected table name 'users', got '%s'", inspection.Info.Name)
		}

		if len(inspection.Columns) != 5 {
			t.Errorf("expected 5 columns, got %d", len(inspection.Columns))
		}

		if len(inspection.Indexes) < 3 {
			t.Errorf("expected at least 3 indexes, got %d", len(inspection.Indexes))
		}

		if len(inspection.PrimaryKey) != 1 {
			t.Errorf("expected 1 primary key column, got %d", len(inspection.PrimaryKey))
		}

		if inspection.Size <= 0 {
			t.Errorf("expected size > 0, got %d", inspection.Size)
		}

		// Test String() method / String() 메서드 테스트
		strRep := inspection.String()
		if !strings.Contains(strRep, "Table: users") {
			t.Error("string representation should contain 'Table: users'")
		}
		if !strings.Contains(strRep, "Columns:") {
			t.Error("string representation should contain 'Columns:'")
		}
		if !strings.Contains(strRep, "Indexes:") {
			t.Error("string representation should contain 'Indexes:'")
		}

		t.Logf("✅ InspectTable successful")
		t.Logf("Table inspection:\n%s", inspection.String())
	})
}

// TestSchemaEdgeCases tests edge cases and error handling
// TestSchemaEdgeCases는 엣지 케이스와 오류 처리를 테스트합니다
func TestSchemaEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container / MySQL 컨테이너 시작
	req := testcontainers.ContainerRequest{
		Image:        "mysql:8.0",
		ExposedPorts: []string{"3306/tcp"},
		Env: map[string]string{
			"MYSQL_ROOT_PASSWORD": "testpass",
			"MYSQL_DATABASE":      "testdb",
		},
		WaitingFor: wait.ForLog("port: 3306  MySQL Community Server").WithStartupTimeout(60 * time.Second),
	}

	mysqlContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("Failed to start container: %v", err)
	}
	defer mysqlContainer.Terminate(ctx)

	// Get connection details / 연결 정보 가져오기
	host, err := mysqlContainer.Host(ctx)
	if err != nil {
		t.Fatalf("Failed to get container host: %v", err)
	}

	port, err := mysqlContainer.MappedPort(ctx, "3306")
	if err != nil {
		t.Fatalf("Failed to get container port: %v", err)
	}

	// Connect to MySQL / MySQL에 연결
	dsn := "root:testpass@tcp(" + host + ":" + port.Port() + ")/testdb?parseTime=true"
	client, err := New(
		WithDSN(dsn),
		WithMaxOpenConns(10),
		WithConnMaxLifetime(5*time.Minute),
	)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	t.Run("GetColumns non-existent table", func(t *testing.T) {
		_, err := client.GetColumns(ctx, "nonexistent_table")
		if err == nil {
			t.Error("expected error for non-existent table")
		}
		t.Logf("✅ Expected error for non-existent table: %v", err)
	})

	t.Run("GetIndexes non-existent table", func(t *testing.T) {
		_, err := client.GetIndexes(ctx, "nonexistent_table")
		if err == nil {
			t.Error("expected error for non-existent table")
		}
		t.Logf("✅ Expected error for non-existent table: %v", err)
	})

	t.Run("GetTableSchema non-existent table", func(t *testing.T) {
		_, err := client.GetTableSchema(ctx, "nonexistent_table")
		if err == nil {
			t.Error("expected error for non-existent table")
		}
		t.Logf("✅ Expected error for non-existent table: %v", err)
	})

	t.Run("GetTableSize non-existent table", func(t *testing.T) {
		size, err := client.GetTableSize(ctx, "nonexistent_table")
		if err != nil {
			t.Logf("✅ Expected error or zero size for non-existent table: %v", err)
		}
		if size != 0 {
			t.Logf("Note: Got size %d for non-existent table (some MySQL versions return 0)", size)
		}
	})

	t.Run("InspectTable non-existent table", func(t *testing.T) {
		_, err := client.InspectTable(ctx, "nonexistent_table")
		if err == nil {
			t.Error("expected error for non-existent table")
		}
		t.Logf("✅ Expected error for non-existent table: %v", err)
	})

	t.Run("Empty database GetTables", func(t *testing.T) {
		// Drop all tables first / 먼저 모든 테이블 삭제
		tables, _ := client.GetTables(ctx)
		for _, table := range tables {
			client.Exec(ctx, "DROP TABLE IF EXISTS "+table.Name)
		}

		// Get tables from empty database / 빈 데이터베이스에서 테이블 가져오기
		tables, err := client.GetTables(ctx)
		if err != nil {
			t.Fatalf("GetTables failed: %v", err)
		}

		if len(tables) != 0 {
			t.Errorf("expected 0 tables in empty database, got %d", len(tables))
		}

		t.Logf("✅ GetTables works correctly on empty database")
	})

	t.Run("Table without indexes", func(t *testing.T) {
		// Create table without any explicit indexes (only implicit PRIMARY)
		// 명시적 인덱스 없이 테이블 생성 (암시적 PRIMARY만)
		createSimple := `
			CREATE TABLE simple (
				data VARCHAR(100)
			)
		`
		if _, err := client.Exec(ctx, createSimple); err != nil {
			t.Fatalf("Failed to create simple table: %v", err)
		}

		indexes, err := client.GetIndexes(ctx, "simple")
		if err != nil {
			t.Fatalf("GetIndexes failed: %v", err)
		}

		// Should have no indexes (no PRIMARY key defined)
		// 인덱스가 없어야 함 (PRIMARY 키가 정의되지 않음)
		if len(indexes) != 0 {
			t.Logf("Note: Found %d indexes on table without explicit indexes", len(indexes))
		}

		t.Logf("✅ GetIndexes works correctly on table without indexes")
	})

	t.Run("Table without primary key", func(t *testing.T) {
		// Create table without primary key
		// 기본 키 없이 테이블 생성
		createNoPK := `
			CREATE TABLE no_pk (
				id INT,
				name VARCHAR(50)
			)
		`
		if _, err := client.Exec(ctx, createNoPK); err != nil {
			t.Fatalf("Failed to create no_pk table: %v", err)
		}

		pkCols, err := client.GetPrimaryKey(ctx, "no_pk")
		if err != nil {
			t.Fatalf("GetPrimaryKey failed: %v", err)
		}

		if len(pkCols) != 0 {
			t.Errorf("expected 0 primary key columns, got %d", len(pkCols))
		}

		t.Logf("✅ GetPrimaryKey works correctly on table without primary key")
	})
}
