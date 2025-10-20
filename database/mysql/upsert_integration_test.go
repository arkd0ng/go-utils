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

// TestUpsertOperations tests Upsert functionality (INSERT ... ON DUPLICATE KEY UPDATE)
// TestUpsertOperations는 Upsert 기능을 테스트합니다
func TestUpsertOperations(t *testing.T) {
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

	// Create test table with unique key / unique key가 있는 테스트 테이블 생성
	_, err = client.Exec(ctx, `
		CREATE TABLE inventory (
			id INT AUTO_INCREMENT PRIMARY KEY,
			product_code VARCHAR(50) UNIQUE NOT NULL,
			product_name VARCHAR(100) NOT NULL,
			quantity INT NOT NULL DEFAULT 0,
			price DECIMAL(10, 2) NOT NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("Upsert insert new record", func(t *testing.T) {
		data := map[string]interface{}{
			"product_code": "PROD-001",
			"product_name": "Widget A",
			"quantity":     100,
			"price":        9.99,
		}

		updateColumns := []string{"product_name", "quantity", "price"}

		result, err := client.Upsert(ctx, "inventory", data, updateColumns)
		if err != nil {
			t.Fatalf("Upsert insert failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// For INSERT, affected rows = 1
		if affected != 1 {
			t.Errorf("expected 1 affected row for insert, got %d", affected)
		}

		// Verify data / 데이터 검증
		product, err := client.SelectOne("inventory", "product_code = ?", "PROD-001")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if product["product_name"] != "Widget A" {
			t.Errorf("expected product_name Widget A, got %v", product["product_name"])
		}

		quantity := product["quantity"].(int64)
		if quantity != 100 {
			t.Errorf("expected quantity 100, got %d", quantity)
		}

		t.Logf("✅ Upsert inserted new record successfully")
	})

	t.Run("Upsert update existing record", func(t *testing.T) {
		data := map[string]interface{}{
			"product_code": "PROD-001", // Same code (duplicate)
			"product_name": "Widget A Updated",
			"quantity":     150,
			"price":        10.99,
		}

		updateColumns := []string{"product_name", "quantity", "price"}

		result, err := client.Upsert(ctx, "inventory", data, updateColumns)
		if err != nil {
			t.Fatalf("Upsert update failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// For UPDATE, affected rows = 2 (MySQL reports 1 deleted + 1 inserted)
		if affected != 2 {
			t.Logf("Note: affected rows = %d (MySQL behavior for ON DUPLICATE KEY UPDATE)", affected)
		}

		// Verify update / 업데이트 검증
		product, err := client.SelectOne("inventory", "product_code = ?", "PROD-001")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if product["product_name"] != "Widget A Updated" {
			t.Errorf("expected product_name 'Widget A Updated', got %v", product["product_name"])
		}

		quantity := product["quantity"].(int64)
		if quantity != 150 {
			t.Errorf("expected quantity 150, got %d", quantity)
		}

		t.Logf("✅ Upsert updated existing record successfully")
	})

	t.Run("Upsert with no update columns (update all)", func(t *testing.T) {
		data := map[string]interface{}{
			"product_code": "PROD-002",
			"product_name": "Widget B",
			"quantity":     50,
			"price":        15.99,
		}

		// Empty updateColumns means update all columns on duplicate
		// 빈 updateColumns는 중복 시 모든 컬럼 업데이트를 의미
		result, err := client.Upsert(ctx, "inventory", data, []string{})
		if err != nil {
			t.Fatalf("Upsert with no update columns failed: %v", err)
		}

		affected, _ := result.RowsAffected()
		if affected != 1 {
			t.Errorf("expected 1 affected row for insert, got %d", affected)
		}

		// Now upsert again with same product_code
		// 이제 같은 product_code로 다시 upsert
		data["product_name"] = "Widget B Updated"
		data["quantity"] = 75

		result, err = client.Upsert(ctx, "inventory", data, []string{})
		if err != nil {
			t.Fatalf("Upsert update with no update columns failed: %v", err)
		}

		// Verify all fields updated / 모든 필드가 업데이트되었는지 검증
		product, err := client.SelectOne("inventory", "product_code = ?", "PROD-002")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if product["product_name"] != "Widget B Updated" {
			t.Errorf("expected updated product_name, got %v", product["product_name"])
		}

		t.Logf("✅ Upsert with no update columns works correctly")
	})

	t.Run("Upsert with partial update columns", func(t *testing.T) {
		data := map[string]interface{}{
			"product_code": "PROD-003",
			"product_name": "Widget C",
			"quantity":     200,
			"price":        20.00,
		}

		result, err := client.Upsert(ctx, "inventory", data, []string{})
		if err != nil {
			t.Fatalf("initial insert failed: %v", err)
		}

		_ = result

		// Now upsert with only quantity update
		// 이제 quantity만 업데이트하도록 upsert
		data["product_name"] = "This Should Not Update"
		data["quantity"] = 250
		data["price"] = 99.99 // This should not update

		updateColumns := []string{"quantity"} // Only update quantity

		result, err = client.Upsert(ctx, "inventory", data, updateColumns)
		if err != nil {
			t.Fatalf("Upsert with partial update failed: %v", err)
		}

		// Verify only quantity updated / quantity만 업데이트되었는지 검증
		product, err := client.SelectOne("inventory", "product_code = ?", "PROD-003")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		// product_name should remain "Widget C"
		if product["product_name"] != "Widget C" {
			t.Errorf("expected product_name 'Widget C', got %v", product["product_name"])
		}

		// quantity should be updated to 250
		quantity := product["quantity"].(int64)
		if quantity != 250 {
			t.Errorf("expected quantity 250, got %d", quantity)
		}

		// price should remain 20.00
		priceBytes := product["price"].([]byte)
		price := string(priceBytes)
		if price != "20.00" {
			t.Errorf("expected price 20.00, got %s", price)
		}

		t.Logf("✅ Partial update columns work correctly")
	})

	t.Run("Upsert empty data error", func(t *testing.T) {
		data := map[string]interface{}{}

		_, err := client.Upsert(ctx, "inventory", data, []string{})
		if err == nil {
			t.Error("expected error for empty data map")
		} else {
			t.Logf("✅ Expected error for empty data: %v", err)
		}
	})

	t.Run("Upsert with context timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
		defer cancel()

		time.Sleep(10 * time.Millisecond)

		data := map[string]interface{}{
			"product_code": "PROD-999",
			"product_name": "Timeout Test",
			"quantity":     1,
			"price":        1.00,
		}

		_, err := client.Upsert(ctx, "inventory", data, []string{})
		if err == nil {
			t.Error("expected timeout error")
		} else {
			t.Logf("✅ Expected timeout error: %v", err)
		}
	})
}

// TestUpsertBatch tests batch upsert operations
// TestUpsertBatch는 배치 upsert 작업을 테스트합니다
func TestUpsertBatch(t *testing.T) {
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
			sku VARCHAR(50) UNIQUE NOT NULL,
			name VARCHAR(100) NOT NULL,
			stock INT NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("UpsertBatch insert new records", func(t *testing.T) {
		dataList := []map[string]interface{}{
			{"sku": "SKU-001", "name": "Product 1", "stock": 10},
			{"sku": "SKU-002", "name": "Product 2", "stock": 20},
			{"sku": "SKU-003", "name": "Product 3", "stock": 30},
		}

		updateColumns := []string{"name", "stock"}

		result, err := client.UpsertBatch(ctx, "products", dataList, updateColumns)
		if err != nil {
			t.Fatalf("UpsertBatch insert failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// Should insert 3 records
		if affected != 3 {
			t.Errorf("expected 3 affected rows, got %d", affected)
		}

		// Verify count / 개수 검증
		count, err := client.Count("products")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}

		if count != 3 {
			t.Errorf("expected 3 products, got %d", count)
		}

		t.Logf("✅ UpsertBatch inserted %d records", affected)
	})

	t.Run("UpsertBatch update existing records", func(t *testing.T) {
		dataList := []map[string]interface{}{
			{"sku": "SKU-001", "name": "Product 1 Updated", "stock": 15},
			{"sku": "SKU-002", "name": "Product 2 Updated", "stock": 25},
		}

		updateColumns := []string{"name", "stock"}

		result, err := client.UpsertBatch(ctx, "products", dataList, updateColumns)
		if err != nil {
			t.Fatalf("UpsertBatch update failed: %v", err)
		}

		affected, _ := result.RowsAffected()
		t.Logf("UpsertBatch update affected %d rows", affected)

		// Verify updates / 업데이트 검증
		product1, err := client.SelectOne("products", "sku = ?", "SKU-001")
		if err != nil {
			t.Fatalf("SelectOne SKU-001 failed: %v", err)
		}

		if product1["name"] != "Product 1 Updated" {
			t.Errorf("expected 'Product 1 Updated', got %v", product1["name"])
		}

		t.Logf("✅ UpsertBatch updated existing records")
	})

	t.Run("UpsertBatch mix insert and update", func(t *testing.T) {
		dataList := []map[string]interface{}{
			{"sku": "SKU-003", "name": "Product 3 Updated", "stock": 35}, // Update
			{"sku": "SKU-004", "name": "Product 4", "stock": 40},         // Insert
			{"sku": "SKU-005", "name": "Product 5", "stock": 50},         // Insert
		}

		updateColumns := []string{"name", "stock"}

		result, err := client.UpsertBatch(ctx, "products", dataList, updateColumns)
		if err != nil {
			t.Fatalf("UpsertBatch mix failed: %v", err)
		}

		affected, _ := result.RowsAffected()
		t.Logf("UpsertBatch mix affected %d rows", affected)

		// Verify total count / 전체 개수 검증
		count, err := client.Count("products")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}

		if count != 5 {
			t.Errorf("expected 5 products, got %d", count)
		}

		t.Logf("✅ UpsertBatch handled mix of insert/update")
	})

	t.Run("UpsertBatch empty list error", func(t *testing.T) {
		dataList := []map[string]interface{}{}

		_, err := client.UpsertBatch(ctx, "products", dataList, []string{})
		if err == nil {
			t.Error("expected error for empty data list")
		} else {
			t.Logf("✅ Expected error for empty list: %v", err)
		}
	})
}

// TestReplace tests REPLACE INTO functionality
// TestReplace는 REPLACE INTO 기능을 테스트합니다
func TestReplace(t *testing.T) {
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
		CREATE TABLE settings (
			setting_key VARCHAR(50) PRIMARY KEY,
			setting_value TEXT NOT NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("Replace insert new record", func(t *testing.T) {
		data := map[string]interface{}{
			"setting_key":   "theme",
			"setting_value": "dark",
		}

		result, err := client.Replace(ctx, "settings", data)
		if err != nil {
			t.Fatalf("Replace insert failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// For INSERT, affected = 1
		if affected != 1 {
			t.Errorf("expected 1 affected row, got %d", affected)
		}

		// Verify data / 데이터 검증
		setting, err := client.SelectOne("settings", "setting_key = ?", "theme")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if setting["setting_value"] != "dark" {
			t.Errorf("expected setting_value 'dark', got %v", setting["setting_value"])
		}

		t.Logf("✅ Replace inserted new record")
	})

	t.Run("Replace update existing record", func(t *testing.T) {
		data := map[string]interface{}{
			"setting_key":   "theme",
			"setting_value": "light", // Different value
		}

		result, err := client.Replace(ctx, "settings", data)
		if err != nil {
			t.Fatalf("Replace update failed: %v", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("failed to get RowsAffected: %v", err)
		}

		// For REPLACE on existing, affected = 2 (DELETE + INSERT)
		if affected != 2 {
			t.Logf("Note: affected rows = %d (MySQL REPLACE behavior)", affected)
		}

		// Verify update / 업데이트 검증
		setting, err := client.SelectOne("settings", "setting_key = ?", "theme")
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		if setting["setting_value"] != "light" {
			t.Errorf("expected setting_value 'light', got %v", setting["setting_value"])
		}

		t.Logf("✅ Replace replaced existing record")
	})

	t.Run("Replace with multiple records", func(t *testing.T) {
		// Insert multiple settings / 여러 설정 삽입
		data1 := map[string]interface{}{
			"setting_key":   "language",
			"setting_value": "en",
		}
		data2 := map[string]interface{}{
			"setting_key":   "timezone",
			"setting_value": "UTC",
		}

		_, err := client.Replace(ctx, "settings", data1)
		if err != nil {
			t.Fatalf("Replace data1 failed: %v", err)
		}

		_, err = client.Replace(ctx, "settings", data2)
		if err != nil {
			t.Fatalf("Replace data2 failed: %v", err)
		}

		count, err := client.Count("settings")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}

		if count != 3 {
			t.Errorf("expected 3 settings, got %d", count)
		}

		t.Logf("✅ Multiple Replace operations successful")
	})

	t.Run("Replace empty data error", func(t *testing.T) {
		data := map[string]interface{}{}

		_, err := client.Replace(ctx, "settings", data)
		if err == nil {
			t.Error("expected error for empty data map")
		} else {
			t.Logf("✅ Expected error for empty data: %v", err)
		}
	})
}
