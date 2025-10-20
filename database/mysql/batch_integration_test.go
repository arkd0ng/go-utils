//go:build integration
// +build integration

package mysql

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestBatchInsert tests batch insert operations
// TestBatchInsert는 배치 삽입 작업을 테스트합니다
func TestBatchInsert(t *testing.T) {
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
		CREATE TABLE employees (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			department VARCHAR(50) NOT NULL,
			salary DECIMAL(10, 2) NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("BatchInsert multiple records", func(t *testing.T) {
		data := []map[string]interface{}{
			{"name": "Alice", "department": "Engineering", "salary": 80000.00},
			{"name": "Bob", "department": "Marketing", "salary": 65000.00},
			{"name": "Charlie", "department": "Sales", "salary": 70000.00},
			{"name": "David", "department": "Engineering", "salary": 85000.00},
			{"name": "Eve", "department": "HR", "salary": 60000.00},
		}

		result, err := client.BatchInsert(ctx, "employees", data)
		if err != nil {
			t.Fatalf("BatchInsert failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 5 {
			t.Errorf("expected 5 affected rows, got %d", affected)
		}

		// Verify count / 개수 검증
		count, err := client.Count("employees")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}

		if count != 5 {
			t.Errorf("expected 5 employees, got %d", count)
		}

		t.Logf("✅ BatchInsert successful: %d records inserted", affected)
	})

	t.Run("BatchInsert with empty list", func(t *testing.T) {
		data := []map[string]interface{}{}

		_, err := client.BatchInsert(ctx, "employees", data)
		if err == nil {
			t.Error("expected error for empty data list")
		} else {
			t.Logf("✅ Expected error for empty list: %v", err)
		}
	})

	t.Run("BatchInsert large batch", func(t *testing.T) {
		// Generate large data set / 대규모 데이터 세트 생성
		var data []map[string]interface{}
		for i := 0; i < 100; i++ {
			data = append(data, map[string]interface{}{
				"name":       "Employee " + string(rune('A'+i%26)),
				"department": "Dept " + string(rune('1'+i%9)),
				"salary":     50000.00 + float64(i*100),
			})
		}

		result, err := client.BatchInsert(ctx, "employees", data)
		if err != nil {
			t.Fatalf("Large BatchInsert failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 100 {
			t.Errorf("expected 100 affected rows, got %d", affected)
		}

		t.Logf("✅ Large BatchInsert successful: %d records", affected)
	})
}

// TestBatchUpdate tests batch update operations
// TestBatchUpdate는 배치 업데이트 작업을 테스트합니다
func TestBatchUpdate(t *testing.T) {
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
		CREATE TABLE inventory (
			id INT AUTO_INCREMENT PRIMARY KEY,
			product_id INT UNIQUE NOT NULL,
			quantity INT NOT NULL DEFAULT 0,
			price DECIMAL(10, 2) NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Insert initial data / 초기 데이터 삽입
	_, err = client.Exec(ctx, `
		INSERT INTO inventory (product_id, quantity, price) VALUES
		(101, 10, 9.99),
		(102, 20, 19.99),
		(103, 30, 29.99),
		(104, 40, 39.99),
		(105, 50, 49.99)
	`)
	if err != nil {
		t.Fatalf("failed to insert initial data: %v", err)
	}

	t.Run("BatchUpdate by IDs", func(t *testing.T) {
		updates := []BatchUpdateItem{
			{
				Data:             map[string]interface{}{"quantity": 15, "price": 10.99},
				ConditionAndArgs: []interface{}{"id = ?", 1},
			},
			{
				Data:             map[string]interface{}{"quantity": 25, "price": 20.99},
				ConditionAndArgs: []interface{}{"id = ?", 2},
			},
			{
				Data:             map[string]interface{}{"quantity": 35, "price": 30.99},
				ConditionAndArgs: []interface{}{"id = ?", 3},
			},
		}

		err := client.BatchUpdate(ctx, "inventory", updates)
		if err != nil {
			t.Fatalf("BatchUpdate failed: %v", err)
		}

		// Verify one update / 하나의 업데이트 검증
		product, err := client.SelectOne("inventory", "id = ?", 1)
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		quantity := product["quantity"].(int64)
		if quantity != 15 {
			t.Errorf("expected quantity 15, got %d", quantity)
		}

		t.Logf("✅ BatchUpdate successful: 3 records updated")
	})

	t.Run("BatchUpdate empty list", func(t *testing.T) {
		updates := []BatchUpdateItem{}

		err := client.BatchUpdate(ctx, "inventory", updates)
		if err == nil {
			t.Error("expected error for empty updates list")
		} else {
			t.Logf("✅ Expected error for empty list: %v", err)
		}
	})
}

// TestBatchDelete tests batch delete operations
// TestBatchDelete는 배치 삭제 작업을 테스트합니다
func TestBatchDelete(t *testing.T) {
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
		CREATE TABLE logs (
			id INT AUTO_INCREMENT PRIMARY KEY,
			log_level VARCHAR(20) NOT NULL,
			message TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Insert test data / 테스트 데이터 삽입
	for i := 0; i < 20; i++ {
		level := "INFO"
		if i%3 == 0 {
			level = "ERROR"
		} else if i%5 == 0 {
			level = "WARNING"
		}
		_, err := client.Exec(ctx, "INSERT INTO logs (log_level, message) VALUES (?, ?)",
			level, "Log message "+string(rune('A'+i%26)))
		if err != nil {
			t.Fatalf("failed to insert log: %v", err)
		}
	}

	t.Run("BatchDelete by IDs", func(t *testing.T) {
		ids := []interface{}{1, 3, 5, 7, 9}

		result, err := client.BatchDelete(ctx, "logs", "id", ids)
		if err != nil {
			t.Fatalf("BatchDelete failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 5 {
			t.Errorf("expected 5 affected rows, got %d", affected)
		}

		// Verify deletion / 삭제 검증
		count, err := client.Count("logs")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}

		if count != 15 { // 20 - 5 = 15
			t.Errorf("expected 15 remaining logs, got %d", count)
		}

		t.Logf("✅ BatchDelete successful: %d records deleted", affected)
	})

	t.Run("BatchDelete empty list", func(t *testing.T) {
		ids := []interface{}{}

		_, err := client.BatchDelete(ctx, "logs", "id", ids)
		if err == nil {
			t.Error("expected error for empty ID list")
		} else {
			t.Logf("✅ Expected error for empty list: %v", err)
		}
	})

	t.Run("BatchDelete with non-existent IDs", func(t *testing.T) {
		ids := []interface{}{999, 1000, 1001}

		result, err := client.BatchDelete(ctx, "logs", "id", ids)
		if err != nil {
			t.Fatalf("BatchDelete failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// Should affect 0 rows
		if affected != 0 {
			t.Errorf("expected 0 affected rows, got %d", affected)
		}

		t.Logf("✅ BatchDelete with non-existent IDs returned 0 affected rows")
	})
}

// TestBatchSelectByIDs tests batch select by IDs
// TestBatchSelectByIDs는 ID 기반 배치 select를 테스트합니다
func TestBatchSelectByIDs(t *testing.T) {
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
		CREATE TABLE products (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			price DECIMAL(10, 2) NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Insert test data / 테스트 데이터 삽입
	for i := 1; i <= 10; i++ {
		_, err := client.Exec(ctx, "INSERT INTO products (name, price) VALUES (?, ?)",
			"Product "+string(rune('A'+i-1)), float64(i*10))
		if err != nil {
			t.Fatalf("failed to insert product: %v", err)
		}
	}

	t.Run("BatchSelectByIDs retrieve multiple records", func(t *testing.T) {
		ids := []interface{}{1, 3, 5, 7}

		results, err := client.BatchSelectByIDs(ctx, "products", "id", ids)
		if err != nil {
			t.Fatalf("BatchSelectByIDs failed: %v", err)
		}

		if len(results) != 4 {
			t.Errorf("expected 4 products, got %d", len(results))
		}

		// Verify IDs / ID 검증
		for _, row := range results {
			id := row["id"].(int64)
			found := false
			for _, expectedID := range ids {
				if expectedID.(int) == int(id) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("unexpected ID %d in results", id)
			}
		}

		t.Logf("✅ BatchSelectByIDs successful: %d records retrieved", len(results))
	})

	t.Run("BatchSelectByIDs empty list", func(t *testing.T) {
		ids := []interface{}{}

		results, err := client.BatchSelectByIDs(ctx, "products", "id", ids)
		if err != nil {
			t.Fatalf("BatchSelectByIDs failed: %v", err)
		}

		// Should return empty result set, not error
		if len(results) != 0 {
			t.Errorf("expected 0 products, got %d", len(results))
		}

		t.Logf("✅ BatchSelectByIDs with empty list returned empty result set")
	})

	t.Run("BatchSelectByIDs with non-existent IDs", func(t *testing.T) {
		ids := []interface{}{999, 1000}

		results, err := client.BatchSelectByIDs(ctx, "products", "id", ids)
		if err != nil {
			t.Fatalf("BatchSelectByIDs failed: %v", err)
		}

		// Should return empty result set
		if len(results) != 0 {
			t.Errorf("expected 0 products, got %d", len(results))
		}

		t.Logf("✅ BatchSelectByIDs with non-existent IDs returned 0 records")
	})
}
