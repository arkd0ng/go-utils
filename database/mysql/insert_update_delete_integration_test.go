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

// TestInsertOperations tests Insert and InsertContext methods
// TestInsertOperations는 Insert와 InsertContext 메서드를 테스트합니다
func TestInsertOperations(t *testing.T) {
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
			email VARCHAR(100) UNIQUE NOT NULL,
			age INT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("Insert single record", func(t *testing.T) {
		data := map[string]interface{}{
			"name":  "Alice",
			"email": "alice@example.com",
			"age":   30,
		}

		result, err := client.Insert("users", data)
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}

		// Verify LastInsertId / LastInsertId 검증
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("failed to get LastInsertId: %v", err)
		}

		if id <= 0 {
			t.Errorf("expected positive id, got %d", id)
		}

		// Verify RowsAffected / RowsAffected 검증
		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 1 {
			t.Errorf("expected 1 affected row, got %d", affected)
		}

		// Verify data persisted / 데이터 유지 검증
		user, err := client.SelectOne("users", "email = ?", "alice@example.com")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if user["name"] != "Alice" {
			t.Errorf("expected name Alice, got %v", user["name"])
		}

		t.Logf("✅ Inserted user with ID: %d", id)
	})

	t.Run("InsertContext with data", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		data := map[string]interface{}{
			"name":  "Bob",
			"email": "bob@example.com",
			"age":   25,
		}

		result, err := client.InsertContext(ctx, "users", data)
		if err != nil {
			t.Fatalf("InsertContext failed: %v", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("failed to get LastInsertId: %v", err)
		}

		if id <= 0 {
			t.Errorf("expected positive id, got %d", id)
		}

		t.Logf("✅ InsertContext successful, ID: %d", id)
	})

	t.Run("Insert with auto-increment", func(t *testing.T) {
		data1 := map[string]interface{}{
			"name":  "Charlie",
			"email": "charlie@example.com",
			"age":   35,
		}

		result1, err := client.Insert("users", data1)
		if err != nil {
			t.Fatalf("first Insert failed: %v", err)
		}

		id1, _ := result1.LastInsertId()

		data2 := map[string]interface{}{
			"name":  "David",
			"email": "david@example.com",
			"age":   40,
		}

		result2, err := client.Insert("users", data2)
		if err != nil {
			t.Fatalf("second Insert failed: %v", err)
		}

		id2, _ := result2.LastInsertId()

		// Auto-increment should produce sequential IDs / Auto-increment는 순차적 ID 생성
		if id2 <= id1 {
			t.Errorf("expected id2 (%d) > id1 (%d)", id2, id1)
		}

		t.Logf("✅ Auto-increment working: %d → %d", id1, id2)
	})

	t.Run("Insert duplicate key error", func(t *testing.T) {
		data := map[string]interface{}{
			"name":  "Eve",
			"email": "eve@example.com",
			"age":   28,
		}

		// First insert / 첫 번째 삽입
		_, err := client.Insert("users", data)
		if err != nil {
			t.Fatalf("first Insert failed: %v", err)
		}

		// Second insert with same email (duplicate) / 같은 이메일로 두 번째 삽입 (중복)
		_, err = client.Insert("users", data)
		if err == nil {
			t.Error("expected duplicate key error, but got nil")
		} else {
			t.Logf("✅ Expected duplicate key error: %v", err)
		}
	})

	t.Run("Insert with nil value", func(t *testing.T) {
		data := map[string]interface{}{
			"name":  "Frank",
			"email": "frank@example.com",
			"age":   nil, // NULL value
		}

		result, err := client.Insert("users", data)
		if err != nil {
			t.Fatalf("Insert with nil failed: %v", err)
		}

		id, _ := result.LastInsertId()

		// Verify nil was stored as NULL / nil이 NULL로 저장되었는지 검증
		user, err := client.SelectOne("users", "id = ?", id)
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if user["age"] != nil {
			t.Errorf("expected age to be nil, got %v", user["age"])
		}

		t.Logf("✅ NULL value handled correctly")
	})

	t.Run("Insert empty map", func(t *testing.T) {
		data := map[string]interface{}{}

		_, err := client.Insert("users", data)
		if err == nil {
			t.Error("expected error for empty data map")
		} else {
			t.Logf("✅ Expected error for empty map: %v", err)
		}
	})

	t.Run("InsertContext timeout", func(t *testing.T) {
		// Create a context that times out immediately / 즉시 타임아웃되는 컨텍스트 생성
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
		defer cancel()

		time.Sleep(10 * time.Millisecond) // Ensure timeout / 타임아웃 보장

		data := map[string]interface{}{
			"name":  "Grace",
			"email": "grace@example.com",
			"age":   33,
		}

		_, err := client.InsertContext(ctx, "users", data)
		if err == nil {
			t.Error("expected timeout error")
		} else {
			t.Logf("✅ Expected timeout error: %v", err)
		}
	})
}

// TestUpdateOperations tests Update and UpdateContext methods
// TestUpdateOperations는 Update와 UpdateContext 메서드를 테스트합니다
func TestUpdateOperations(t *testing.T) {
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
			price DECIMAL(10, 2) NOT NULL,
			stock INT NOT NULL DEFAULT 0,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Insert test data / 테스트 데이터 삽입
	_, err = client.Exec(ctx, `
		INSERT INTO products (name, price, stock) VALUES
		('Product A', 10.99, 100),
		('Product B', 20.99, 50),
		('Product C', 30.99, 25)
	`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	t.Run("Update single record", func(t *testing.T) {
		data := map[string]interface{}{
			"price": 12.99,
			"stock": 120,
		}

		result, err := client.Update("products", data, "name = ?", "Product A")
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 1 {
			t.Errorf("expected 1 affected row, got %d", affected)
		}

		// Verify update / 업데이트 검증
		product, err := client.SelectOne("products", "name = ?", "Product A")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		priceBytes := product["price"].([]byte)
		price := string(priceBytes)
		if price != "12.99" {
			t.Errorf("expected price 12.99, got %s", price)
		}

		stock := product["stock"].(int64)
		if stock != 120 {
			t.Errorf("expected stock 120, got %d", stock)
		}

		t.Logf("✅ Update successful, price: %s, stock: %d", price, stock)
	})

	t.Run("UpdateContext with timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		data := map[string]interface{}{
			"price": 22.99,
		}

		result, err := client.UpdateContext(ctx, "products", data, "name = ?", "Product B")
		if err != nil {
			t.Fatalf("UpdateContext failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 1 {
			t.Errorf("expected 1 affected row, got %d", affected)
		}

		t.Logf("✅ UpdateContext successful")
	})

	t.Run("Update multiple records", func(t *testing.T) {
		data := map[string]interface{}{
			"stock": 0, // Set all stock to 0
		}

		result, err := client.Update("products", data, "stock < ?", 100)
		if err != nil {
			t.Fatalf("Update multiple failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// Should update Product B (50) and Product C (25), not Product A (120)
		if affected != 2 {
			t.Errorf("expected 2 affected rows, got %d", affected)
		}

		t.Logf("✅ Updated %d records", affected)
	})

	t.Run("Update with no matching records", func(t *testing.T) {
		data := map[string]interface{}{
			"price": 99.99,
		}

		result, err := client.Update("products", data, "name = ?", "NonExistent")
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 0 {
			t.Errorf("expected 0 affected rows, got %d", affected)
		}

		t.Logf("✅ Update with no matches returned 0 affected rows")
	})

	t.Run("Update with nil value", func(t *testing.T) {
		// Add nullable column / nullable 컬럼 추가
		_, err := client.Exec(ctx, "ALTER TABLE products ADD COLUMN description TEXT NULL")
		if err != nil {
			t.Fatalf("failed to add column: %v", err)
		}

		data := map[string]interface{}{
			"description": "Test description",
		}

		_, err = client.Update("products", data, "name = ?", "Product A")
		if err != nil {
			t.Fatalf("Update failed: %v", err)
		}

		// Now set to NULL / 이제 NULL로 설정
		data["description"] = nil
		_, err = client.Update("products", data, "name = ?", "Product A")
		if err != nil {
			t.Fatalf("Update with nil failed: %v", err)
		}

		product, err := client.SelectOne("products", "name = ?", "Product A")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if product["description"] != nil {
			t.Errorf("expected description to be nil, got %v", product["description"])
		}

		t.Logf("✅ NULL value update successful")
	})

	t.Run("Update empty data map", func(t *testing.T) {
		data := map[string]interface{}{}

		_, err := client.Update("products", data, "name = ?", "Product A")
		if err == nil {
			t.Error("expected error for empty data map")
		} else {
			t.Logf("✅ Expected error for empty map: %v", err)
		}
	})

	t.Run("UpdateContext timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
		defer cancel()

		time.Sleep(10 * time.Millisecond)

		data := map[string]interface{}{
			"price": 99.99,
		}

		_, err := client.UpdateContext(ctx, "products", data, "name = ?", "Product A")
		if err == nil {
			t.Error("expected timeout error")
		} else {
			t.Logf("✅ Expected timeout error: %v", err)
		}
	})
}

// TestDeleteOperations tests Delete and DeleteContext methods
// TestDeleteOperations는 Delete와 DeleteContext 메서드를 테스트합니다
func TestDeleteOperations(t *testing.T) {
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
		CREATE TABLE orders (
			id INT AUTO_INCREMENT PRIMARY KEY,
			order_number VARCHAR(50) UNIQUE NOT NULL,
			customer_name VARCHAR(100) NOT NULL,
			total DECIMAL(10, 2) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending'
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Insert test data / 테스트 데이터 삽입
	_, err = client.Exec(ctx, `
		INSERT INTO orders (order_number, customer_name, total, status) VALUES
		('ORD-001', 'Alice', 100.00, 'completed'),
		('ORD-002', 'Bob', 200.00, 'pending'),
		('ORD-003', 'Charlie', 300.00, 'pending'),
		('ORD-004', 'David', 400.00, 'cancelled'),
		('ORD-005', 'Eve', 500.00, 'completed')
	`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	t.Run("Delete single record", func(t *testing.T) {
		result, err := client.Delete("orders", "order_number = ?", "ORD-001")
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 1 {
			t.Errorf("expected 1 affected row, got %d", affected)
		}

		// Verify deletion / 삭제 검증
		_, err = client.SelectOne("orders", "order_number = ?", "ORD-001")
		if err == nil {
			t.Error("expected error (no record), but record still exists")
		}

		t.Logf("✅ Delete successful, %d row deleted", affected)
	})

	t.Run("DeleteContext with timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		result, err := client.DeleteContext(ctx, "orders", "order_number = ?", "ORD-002")
		if err != nil {
			t.Fatalf("DeleteContext failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 1 {
			t.Errorf("expected 1 affected row, got %d", affected)
		}

		t.Logf("✅ DeleteContext successful")
	})

	t.Run("Delete multiple records", func(t *testing.T) {
		result, err := client.Delete("orders", "status = ?", "pending")
		if err != nil {
			t.Fatalf("Delete multiple failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// Should delete ORD-003 (ORD-002 already deleted in previous test)
		if affected != 1 {
			t.Errorf("expected 1 affected row (ORD-003), got %d", affected)
		}

		t.Logf("✅ Deleted %d pending orders", affected)
	})

	t.Run("Delete with no matching records", func(t *testing.T) {
		result, err := client.Delete("orders", "status = ?", "shipped")
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != 0 {
			t.Errorf("expected 0 affected rows, got %d", affected)
		}

		t.Logf("✅ Delete with no matches returned 0 affected rows")
	})

	t.Run("Delete with complex condition", func(t *testing.T) {
		result, err := client.Delete("orders", "status = ? AND total > ?", "completed", 400.00)
		if err != nil {
			t.Fatalf("Delete with complex condition failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// Should delete ORD-005 (total=500, status=completed)
		if affected != 1 {
			t.Errorf("expected 1 affected row, got %d", affected)
		}

		t.Logf("✅ Complex condition delete successful")
	})

	t.Run("Delete all records", func(t *testing.T) {
		// Count remaining records / 남은 레코드 수 확인
		countBefore, err := client.Count("orders")
		if err != nil {
			t.Fatalf("Count before failed: %v", err)
		}

		// Delete all / 전체 삭제
		result, err := client.Delete("orders", "1 = 1") // Always true condition
		if err != nil {
			t.Fatalf("Delete all failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		if affected != countBefore {
			t.Errorf("expected %d affected rows, got %d", countBefore, affected)
		}

		// Verify all deleted / 전체 삭제 검증
		countAfter, err := client.Count("orders")
		if err != nil {
			t.Fatalf("Count after failed: %v", err)
		}

		if countAfter != 0 {
			t.Errorf("expected 0 records, got %d", countAfter)
		}

		t.Logf("✅ Deleted all %d records", affected)
	})

	t.Run("DeleteContext timeout", func(t *testing.T) {
		// Re-insert a record for this test / 이 테스트를 위해 레코드 재삽입
		_, err := client.Exec(ctx, "INSERT INTO orders (order_number, customer_name, total) VALUES (?, ?, ?)",
			"ORD-999", "Test", 100.00)
		if err != nil {
			t.Fatalf("failed to insert test record: %v", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
		defer cancel()

		time.Sleep(10 * time.Millisecond)

		_, err = client.DeleteContext(ctx, "orders", "order_number = ?", "ORD-999")
		if err == nil {
			t.Error("expected timeout error")
		} else {
			t.Logf("✅ Expected timeout error: %v", err)
		}
	})
}
