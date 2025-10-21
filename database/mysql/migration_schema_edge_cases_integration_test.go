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

// TestMigrationOperationsEdgeCases tests edge cases for table migration operations
func TestMigrationOperationsEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container
	container, dsn, err := setupMySQLTestContainer(ctx)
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

	t.Run("CreateTable_with_engine_options", func(t *testing.T) {
		// Test creating table with ENGINE options in schema
		schema := `
			id INT PRIMARY KEY,
			name VARCHAR(100)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

		err := client.CreateTable(ctx, "test_with_options", schema)
		if err != nil {
			t.Fatalf("Failed to create table with options: %v", err)
		}

		// Verify table was created
		exists, err := client.TableExists(ctx, "test_with_options")
		if err != nil {
			t.Fatalf("Failed to check table existence: %v", err)
		}
		if !exists {
			t.Error("Expected table to exist")
		}

		// Cleanup
		client.DropTable(ctx, "test_with_options", false)
	})

	t.Run("CreateTable_without_closing_paren", func(t *testing.T) {
		// Test schema with closing parenthesis explicitly included
		schema := `
			id INT PRIMARY KEY,
			name VARCHAR(100)
		)`

		err := client.CreateTable(ctx, "test_auto_close", schema)
		if err != nil {
			t.Fatalf("Failed to create table: %v", err)
		}

		// Verify table was created
		exists, err := client.TableExists(ctx, "test_auto_close")
		if err != nil {
			t.Fatalf("Failed to check table existence: %v", err)
		}
		if !exists {
			t.Error("Expected table to exist")
		}

		// Cleanup
		client.DropTable(ctx, "test_auto_close", false)
	})

	t.Run("CreateTable_invalid_syntax", func(t *testing.T) {
		// Test creating table with invalid SQL syntax
		schema := `INVALID SYNTAX HERE`

		err := client.CreateTable(ctx, "test_invalid", schema)
		if err == nil {
			t.Fatal("Expected error for invalid syntax, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("CreateTableIfNotExists_new_table", func(t *testing.T) {
		// Test creating new table with IF NOT EXISTS
		schema := `id INT PRIMARY KEY, name VARCHAR(100))`

		err := client.CreateTableIfNotExists(ctx, "test_if_not_exists_new", schema)
		if err != nil {
			t.Fatalf("Failed to create table if not exists: %v", err)
		}

		// Verify table was created
		exists, err := client.TableExists(ctx, "test_if_not_exists_new")
		if err != nil {
			t.Fatalf("Failed to check table existence: %v", err)
		}
		if !exists {
			t.Error("Expected table to exist")
		}

		// Cleanup
		client.DropTable(ctx, "test_if_not_exists_new", false)
	})

	t.Run("CreateTableIfNotExists_existing_table", func(t *testing.T) {
		// Create table first
		schema := `id INT PRIMARY KEY, name VARCHAR(100))`
		err := client.CreateTable(ctx, "test_if_not_exists_existing", schema)
		if err != nil {
			t.Fatalf("Failed to create initial table: %v", err)
		}

		// Try to create again with IF NOT EXISTS (should skip)
		err = client.CreateTableIfNotExists(ctx, "test_if_not_exists_existing", schema)
		if err != nil {
			t.Fatalf("Failed on CreateTableIfNotExists for existing table: %v", err)
		}

		// Verify table still exists
		exists, err := client.TableExists(ctx, "test_if_not_exists_existing")
		if err != nil {
			t.Fatalf("Failed to check table existence: %v", err)
		}
		if !exists {
			t.Error("Expected table to exist")
		}

		// Cleanup
		client.DropTable(ctx, "test_if_not_exists_existing", false)
	})

	t.Run("DropTable_existing_table", func(t *testing.T) {
		// Create table first
		schema := `id INT PRIMARY KEY)`
		err := client.CreateTable(ctx, "test_drop_existing", schema)
		if err != nil {
			t.Fatalf("Failed to create table: %v", err)
		}

		// Drop the table
		err = client.DropTable(ctx, "test_drop_existing", false)
		if err != nil {
			t.Fatalf("Failed to drop table: %v", err)
		}

		// Verify table was dropped
		exists, err := client.TableExists(ctx, "test_drop_existing")
		if err != nil {
			t.Fatalf("Failed to check table existence: %v", err)
		}
		if exists {
			t.Error("Expected table to not exist")
		}
	})

	t.Run("DropTable_nonexistent_without_ifExists", func(t *testing.T) {
		// Try to drop non-existent table without IF EXISTS
		err := client.DropTable(ctx, "nonexistent_table_drop", false)
		if err == nil {
			t.Fatal("Expected error dropping non-existent table, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("DropTable_nonexistent_with_ifExists", func(t *testing.T) {
		// Try to drop non-existent table with IF EXISTS (should not error)
		err := client.DropTable(ctx, "nonexistent_table_drop_safe", true)
		if err != nil {
			t.Fatalf("Expected no error with IF EXISTS, got: %v", err)
		}
	})

	t.Run("TruncateTable_with_data", func(t *testing.T) {
		// Create table and insert data
		schema := `id INT PRIMARY KEY, name VARCHAR(100))`
		err := client.CreateTable(ctx, "test_truncate", schema)
		if err != nil {
			t.Fatalf("Failed to create table: %v", err)
		}

		// Insert some data
		for i := 1; i <= 10; i++ {
			_, err = client.Exec(ctx, "INSERT INTO test_truncate (id, name) VALUES (?, ?)", i, fmt.Sprintf("Name %d", i))
			if err != nil {
				t.Fatalf("Failed to insert data: %v", err)
			}
		}

		// Verify data exists
		var count int
		err = client.QueryRow(ctx, "SELECT COUNT(*) FROM test_truncate").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to count rows: %v", err)
		}
		if count != 10 {
			t.Errorf("Expected 10 rows, got %d", count)
		}

		// Truncate the table
		err = client.TruncateTable(ctx, "test_truncate")
		if err != nil {
			t.Fatalf("Failed to truncate table: %v", err)
		}

		// Verify all data was removed
		err = client.QueryRow(ctx, "SELECT COUNT(*) FROM test_truncate").Scan(&count)
		if err != nil {
			t.Fatalf("Failed to count rows after truncate: %v", err)
		}
		if count != 0 {
			t.Errorf("Expected 0 rows after truncate, got %d", count)
		}

		// Cleanup
		client.DropTable(ctx, "test_truncate", false)
	})

	t.Run("TruncateTable_nonexistent", func(t *testing.T) {
		// Try to truncate non-existent table
		err := client.TruncateTable(ctx, "nonexistent_truncate")
		if err == nil {
			t.Fatal("Expected error truncating non-existent table, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})
}

// TestColumnOperationEdgeCases tests edge cases for column operations
func TestColumnOperationEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container
	container, dsn, err := setupMySQLTestContainer(ctx)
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
	schema := `
		id INT PRIMARY KEY,
		name VARCHAR(100),
		age INT
	`
	err = client.CreateTable(ctx, "column_test", schema)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}
	defer client.DropTable(ctx, "column_test", true)

	t.Run("AddColumn_basic", func(t *testing.T) {
		// Add a new column
		err := client.AddColumn(ctx, "column_test", "email", "VARCHAR(255)")
		if err != nil {
			t.Fatalf("Failed to add column: %v", err)
		}

		// Verify column was added
		columns, err := client.GetColumns(ctx, "column_test")
		if err != nil {
			t.Fatalf("Failed to get columns: %v", err)
		}

		hasEmail := false
		for _, col := range columns {
			if col.Name == "email" {
				hasEmail = true
				if !strings.Contains(strings.ToLower(col.Type), "varchar") {
					t.Errorf("Expected VARCHAR type for email, got: %s", col.Type)
				}
				break
			}
		}
		if !hasEmail {
			t.Error("Expected email column to exist")
		}
	})

	t.Run("AddColumn_with_position_AFTER", func(t *testing.T) {
		// Add column after 'name'
		err := client.AddColumn(ctx, "column_test", "middle_name", "VARCHAR(100) AFTER name")
		if err != nil {
			t.Fatalf("Failed to add column with AFTER: %v", err)
		}

		// Verify column was added
		columns, err := client.GetColumns(ctx, "column_test")
		if err != nil {
			t.Fatalf("Failed to get columns: %v", err)
		}

		hasMiddleName := false
		for _, col := range columns {
			if col.Name == "middle_name" {
				hasMiddleName = true
				break
			}
		}
		if !hasMiddleName {
			t.Error("Expected middle_name column to exist")
		}
	})

	t.Run("AddColumn_with_position_FIRST", func(t *testing.T) {
		// Add column at the beginning
		err := client.AddColumn(ctx, "column_test", "row_id", "BIGINT FIRST")
		if err != nil {
			t.Fatalf("Failed to add column with FIRST: %v", err)
		}

		// Verify column was added
		columns, err := client.GetColumns(ctx, "column_test")
		if err != nil {
			t.Fatalf("Failed to get columns: %v", err)
		}

		if len(columns) > 0 && columns[0].Name != "row_id" {
			t.Errorf("Expected row_id to be first column, got: %s", columns[0].Name)
		}
	})

	t.Run("AddColumn_duplicate", func(t *testing.T) {
		// Try to add column that already exists
		err := client.AddColumn(ctx, "column_test", "name", "VARCHAR(100)")
		if err == nil {
			t.Fatal("Expected error adding duplicate column, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("AddColumn_to_nonexistent_table", func(t *testing.T) {
		// Try to add column to non-existent table
		err := client.AddColumn(ctx, "nonexistent_column_table", "test", "VARCHAR(100)")
		if err == nil {
			t.Fatal("Expected error adding column to non-existent table, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("DropColumn_existing", func(t *testing.T) {
		// Add a column first
		err := client.AddColumn(ctx, "column_test", "temp_col", "VARCHAR(50)")
		if err != nil {
			t.Fatalf("Failed to add temp column: %v", err)
		}

		// Drop the column
		err = client.DropColumn(ctx, "column_test", "temp_col")
		if err != nil {
			t.Fatalf("Failed to drop column: %v", err)
		}

		// Verify column was dropped
		columns, err := client.GetColumns(ctx, "column_test")
		if err != nil {
			t.Fatalf("Failed to get columns: %v", err)
		}

		for _, col := range columns {
			if col.Name == "temp_col" {
				t.Error("Expected temp_col to be dropped")
			}
		}
	})

	t.Run("DropColumn_nonexistent", func(t *testing.T) {
		// Try to drop non-existent column
		err := client.DropColumn(ctx, "column_test", "nonexistent_column")
		if err == nil {
			t.Fatal("Expected error dropping non-existent column, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("DropColumn_from_nonexistent_table", func(t *testing.T) {
		// Try to drop column from non-existent table
		err := client.DropColumn(ctx, "nonexistent_table", "some_column")
		if err == nil {
			t.Fatal("Expected error dropping column from non-existent table, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("ModifyColumn_change_type", func(t *testing.T) {
		// Modify age column type from INT to SMALLINT
		err := client.ModifyColumn(ctx, "column_test", "age", "SMALLINT")
		if err != nil {
			t.Fatalf("Failed to modify column: %v", err)
		}

		// Verify column type was changed
		columns, err := client.GetColumns(ctx, "column_test")
		if err != nil {
			t.Fatalf("Failed to get columns: %v", err)
		}

		for _, col := range columns {
			if col.Name == "age" {
				if !strings.Contains(strings.ToLower(col.Type), "smallint") {
					t.Errorf("Expected SMALLINT type, got: %s", col.Type)
				}
				break
			}
		}
	})

	t.Run("ModifyColumn_nonexistent", func(t *testing.T) {
		// Try to modify non-existent column
		err := client.ModifyColumn(ctx, "column_test", "nonexistent_col", "INT")
		if err == nil {
			t.Fatal("Expected error modifying non-existent column, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})
}

// TestSchemaInspectionEdgeCases tests edge cases for schema inspection
func TestSchemaInspectionEdgeCases(t *testing.T) {
	ctx := context.Background()

	// Start MySQL container
	container, dsn, err := setupMySQLTestContainer(ctx)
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

	// Create complex test table with indexes, foreign keys, etc.
	_, err = client.Exec(ctx, `
		CREATE TABLE schema_test_parent (
			id INT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(100) NOT NULL,
			code VARCHAR(50) UNIQUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_name (name),
			INDEX idx_created (created_at)
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create parent table: %v", err)
	}
	defer client.DropTable(ctx, "schema_test_parent", true)

	_, err = client.Exec(ctx, `
		CREATE TABLE schema_test_child (
			id INT PRIMARY KEY AUTO_INCREMENT,
			parent_id INT,
			title VARCHAR(200),
			status ENUM('active', 'inactive') DEFAULT 'active',
			FOREIGN KEY (parent_id) REFERENCES schema_test_parent(id) ON DELETE CASCADE,
			INDEX idx_parent (parent_id),
			INDEX idx_status (status)
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create child table: %v", err)
	}
	defer client.DropTable(ctx, "schema_test_child", true)

	t.Run("GetColumns_with_various_types", func(t *testing.T) {
		// Get columns from parent table
		columns, err := client.GetColumns(ctx, "schema_test_parent")
		if err != nil {
			t.Fatalf("Failed to get columns: %v", err)
		}

		if len(columns) < 4 {
			t.Errorf("Expected at least 4 columns, got %d", len(columns))
		}

		// Verify column properties
		columnMap := make(map[string]ColumnInfo)
		for _, col := range columns {
			columnMap[col.Name] = col
		}

		// Check id column (primary key, auto increment)
		if idCol, ok := columnMap["id"]; ok {
			if !strings.Contains(strings.ToLower(idCol.Extra), "auto_increment") {
				t.Errorf("Expected auto_increment in id column extra, got: %s", idCol.Extra)
			}
		} else {
			t.Error("Expected id column to exist")
		}

		// Check name column (not null)
		if nameCol, ok := columnMap["name"]; ok {
			if nameCol.Nullable {
				t.Error("Expected name column to be NOT NULL")
			}
		} else {
			t.Error("Expected name column to exist")
		}

		// Check created_at column (default value)
		if createdCol, ok := columnMap["created_at"]; ok {
			if createdCol.Default.Valid && !strings.Contains(strings.ToLower(createdCol.Default.String), "current_timestamp") {
				t.Errorf("Expected CURRENT_TIMESTAMP default, got: %v", createdCol.Default.String)
			}
		} else {
			t.Error("Expected created_at column to exist")
		}
	})

	t.Run("GetColumns_nonexistent_table", func(t *testing.T) {
		// Try to get columns from non-existent table
		_, err := client.GetColumns(ctx, "nonexistent_table_schema")
		if err == nil {
			t.Fatal("Expected error getting columns from non-existent table, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("GetIndexes_multiple_indexes", func(t *testing.T) {
		// Get indexes from parent table
		indexes, err := client.GetIndexes(ctx, "schema_test_parent")
		if err != nil {
			t.Fatalf("Failed to get indexes: %v", err)
		}

		if len(indexes) < 3 {
			t.Errorf("Expected at least 3 indexes (PRIMARY, idx_name, idx_created), got %d", len(indexes))
		}

		// Check for PRIMARY key
		hasPrimary := false
		hasNameIdx := false
		hasUniqueCode := false
		for _, idx := range indexes {
			if idx.Name == "PRIMARY" {
				hasPrimary = true
				if !idx.Unique {
					t.Error("Expected PRIMARY key to be unique")
				}
			}
			if idx.Name == "idx_name" {
				hasNameIdx = true
			}
			if idx.Name == "code" { // UNIQUE constraint creates an index
				hasUniqueCode = true
				if !idx.Unique {
					t.Error("Expected code index to be unique")
				}
			}
		}

		if !hasPrimary {
			t.Error("Expected PRIMARY key index")
		}
		if !hasNameIdx {
			t.Error("Expected idx_name index")
		}
		if !hasUniqueCode {
			t.Error("Expected code unique index")
		}
	})

	t.Run("GetIndexes_nonexistent_table", func(t *testing.T) {
		// Try to get indexes from non-existent table
		_, err := client.GetIndexes(ctx, "nonexistent_table_indexes")
		if err == nil {
			t.Fatal("Expected error getting indexes from non-existent table, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("GetPrimaryKey_exists", func(t *testing.T) {
		// Get primary key from parent table
		pkCols, err := client.GetPrimaryKey(ctx, "schema_test_parent")
		if err != nil {
			t.Fatalf("Failed to get primary key: %v", err)
		}

		if len(pkCols) == 0 {
			t.Fatal("Expected primary key to exist")
		}

		if len(pkCols) != 1 {
			t.Errorf("Expected 1 primary key column, got %d", len(pkCols))
		}

		if pkCols[0] != "id" {
			t.Errorf("Expected primary key column 'id', got '%s'", pkCols[0])
		}
	})

	t.Run("GetPrimaryKey_nonexistent_table", func(t *testing.T) {
		// Try to get primary key from non-existent table
		_, err := client.GetPrimaryKey(ctx, "nonexistent_table_pk")
		if err == nil {
			t.Fatal("Expected error getting primary key from non-existent table, got nil")
		}

		var dbErr *DBError
		if !errors.As(err, &dbErr) {
			t.Errorf("Expected DBError, got: %T", err)
		}
	})

	t.Run("GetForeignKeys_exists", func(t *testing.T) {
		// Get foreign keys from child table
		fks, err := client.GetForeignKeys(ctx, "schema_test_child")
		if err != nil {
			t.Fatalf("Failed to get foreign keys: %v", err)
		}

		if len(fks) == 0 {
			t.Fatal("Expected at least one foreign key")
		}

		// Verify foreign key properties
		foundParentFK := false
		for _, fk := range fks {
			if fk.ReferencedTable == "schema_test_parent" {
				foundParentFK = true
				if fk.ColumnName == "" {
					t.Error("Expected foreign key to have column name")
				}
				if fk.ReferencedColumn != "id" {
					t.Errorf("Expected foreign key to reference 'id', got: %s", fk.ReferencedColumn)
				}
				break
			}
		}

		if !foundParentFK {
			t.Error("Expected foreign key referencing schema_test_parent")
		}
	})

	t.Run("GetForeignKeys_nonexistent_table", func(t *testing.T) {
		// Try to get foreign keys from non-existent table
		// Note: GetForeignKeys returns empty slice for non-existent tables (not an error)
		fks, err := client.GetForeignKeys(ctx, "nonexistent_table_fk")
		if err != nil {
			t.Fatalf("Unexpected error getting foreign keys: %v", err)
		}

		// Should return empty slice
		if len(fks) != 0 {
			t.Errorf("Expected 0 foreign keys for non-existent table, got %d", len(fks))
		}
	})

	t.Run("GetForeignKeys_table_without_fk", func(t *testing.T) {
		// Get foreign keys from parent table (has no FKs)
		fks, err := client.GetForeignKeys(ctx, "schema_test_parent")
		if err != nil {
			t.Fatalf("Failed to get foreign keys: %v", err)
		}

		if len(fks) != 0 {
			t.Errorf("Expected 0 foreign keys for parent table, got %d", len(fks))
		}
	})
}

// setupMySQLTestContainer creates a test MySQL container
func setupMySQLTestContainer(ctx context.Context) (testcontainers.Container, string, error) {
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
