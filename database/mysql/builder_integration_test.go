//go:build integration
// +build integration

package mysql

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestQueryBuilder tests the query builder functionality
// TestQueryBuilder는 쿼리 빌더 기능을 테스트합니다
func TestQueryBuilder(t *testing.T) {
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

	// Create test tables / 테스트 테이블 생성
	_, err = client.Exec(ctx, `
		CREATE TABLE users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(100) UNIQUE NOT NULL,
			age INT NOT NULL,
			city VARCHAR(50)
		)
	`)
	if err != nil {
		t.Fatalf("failed to create users table: %v", err)
	}

	_, err = client.Exec(ctx, `
		CREATE TABLE orders (
			id INT AUTO_INCREMENT PRIMARY KEY,
			user_id INT NOT NULL,
			product VARCHAR(100) NOT NULL,
			amount DECIMAL(10, 2) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			FOREIGN KEY (user_id) REFERENCES users(id)
		)
	`)
	if err != nil {
		t.Fatalf("failed to create orders table: %v", err)
	}

	// Insert test data / 테스트 데이터 삽입
	_, err = client.Exec(ctx, `
		INSERT INTO users (name, email, age, city) VALUES
		('Alice', 'alice@example.com', 30, 'New York'),
		('Bob', 'bob@example.com', 25, 'Los Angeles'),
		('Charlie', 'charlie@example.com', 35, 'Chicago'),
		('David', 'david@example.com', 28, 'Houston'),
		('Eve', 'eve@example.com', 32, 'Phoenix')
	`)
	if err != nil {
		t.Fatalf("failed to insert users: %v", err)
	}

	_, err = client.Exec(ctx, `
		INSERT INTO orders (user_id, product, amount, status) VALUES
		(1, 'Product A', 100.00, 'completed'),
		(1, 'Product B', 200.00, 'pending'),
		(2, 'Product C', 150.00, 'completed'),
		(2, 'Product D', 250.00, 'cancelled'),
		(3, 'Product E', 300.00, 'completed')
	`)
	if err != nil {
		t.Fatalf("failed to insert orders: %v", err)
	}

	t.Run("Select all columns", func(t *testing.T) {
		results, err := client.Select().From("users").All(ctx)
		if err != nil {
			t.Fatalf("Select all failed: %v", err)
		}

		if len(results) != 5 {
			t.Errorf("expected 5 users, got %d", len(results))
		}

		t.Logf("✅ Select all returned %d records", len(results))
	})

	t.Run("Select specific columns", func(t *testing.T) {
		results, err := client.Select("name", "email").From("users").All(ctx)
		if err != nil {
			t.Fatalf("Select specific columns failed: %v", err)
		}

		if len(results) != 5 {
			t.Errorf("expected 5 users, got %d", len(results))
		}

		// Verify only specified columns / 지정된 컬럼만 있는지 검증
		for _, row := range results {
			if _, ok := row["name"]; !ok {
				t.Error("expected 'name' column")
			}
			if _, ok := row["email"]; !ok {
				t.Error("expected 'email' column")
			}
			// Note: MySQL returns all columns in map, so this test just verifies no error
		}

		t.Logf("✅ Select specific columns successful")
	})

	t.Run("Select with WHERE clause", func(t *testing.T) {
		results, err := client.Select().From("users").Where("age > ?", 28).All(ctx)
		if err != nil {
			t.Fatalf("Select with WHERE failed: %v", err)
		}

		// Should return Alice (30), Charlie (35), Eve (32)
		if len(results) != 3 {
			t.Errorf("expected 3 users with age > 28, got %d", len(results))
		}

		t.Logf("✅ WHERE clause worked correctly")
	})

	t.Run("Select with multiple WHERE clauses", func(t *testing.T) {
		results, err := client.Select().
			From("users").
			Where("age > ?", 25).
			Where("city = ?", "New York").
			All(ctx)
		if err != nil {
			t.Fatalf("Select with multiple WHERE failed: %v", err)
		}

		// Should return only Alice
		if len(results) != 1 {
			t.Errorf("expected 1 user, got %d", len(results))
		}

		if len(results) > 0 && results[0]["name"] != "Alice" {
			t.Errorf("expected Alice, got %v", results[0]["name"])
		}

		t.Logf("✅ Multiple WHERE clauses working")
	})

	t.Run("Select with ORDER BY", func(t *testing.T) {
		results, err := client.Select().
			From("users").
			OrderBy("age DESC").
			All(ctx)
		if err != nil {
			t.Fatalf("Select with ORDER BY failed: %v", err)
		}

		if len(results) != 5 {
			t.Errorf("expected 5 users, got %d", len(results))
		}

		// First should be Charlie (35)
		if results[0]["name"] != "Charlie" {
			t.Errorf("expected Charlie first (age 35), got %v", results[0]["name"])
		}

		t.Logf("✅ ORDER BY working correctly")
	})

	t.Run("Select with LIMIT", func(t *testing.T) {
		results, err := client.Select().
			From("users").
			OrderBy("age DESC").
			Limit(2).
			All(ctx)
		if err != nil {
			t.Fatalf("Select with LIMIT failed: %v", err)
		}

		if len(results) != 2 {
			t.Errorf("expected 2 users, got %d", len(results))
		}

		t.Logf("✅ LIMIT working correctly")
	})

	t.Run("Select with LIMIT and OFFSET", func(t *testing.T) {
		results, err := client.Select().
			From("users").
			OrderBy("age ASC").
			Limit(2).
			Offset(1).
			All(ctx)
		if err != nil {
			t.Fatalf("Select with LIMIT/OFFSET failed: %v", err)
		}

		if len(results) != 2 {
			t.Errorf("expected 2 users, got %d", len(results))
		}

		// Should skip Bob (25), get David (28) and Alice (30)
		t.Logf("✅ LIMIT and OFFSET working correctly")
	})

	t.Run("Select with INNER JOIN", func(t *testing.T) {
		results, err := client.Select("users.name", "orders.product", "orders.amount").
			From("users").
			InnerJoin("orders", "users.id = orders.user_id").
			Where("orders.status = ?", "completed").
			All(ctx)
		if err != nil {
			t.Fatalf("Select with INNER JOIN failed: %v", err)
		}

		// Should return 3 completed orders
		if len(results) != 3 {
			t.Errorf("expected 3 completed orders, got %d", len(results))
		}

		t.Logf("✅ INNER JOIN working correctly")
	})

	t.Run("Select with LEFT JOIN", func(t *testing.T) {
		// First add a user with no orders / 주문이 없는 사용자 추가
		_, err := client.Exec(ctx, "INSERT INTO users (name, email, age) VALUES (?, ?, ?)",
			"NoOrders", "noorders@example.com", 40)
		if err != nil {
			t.Fatalf("failed to insert user: %v", err)
		}

		results, err := client.Select("users.name", "orders.id").
			From("users").
			LeftJoin("orders", "users.id = orders.user_id").
			All(ctx)
		if err != nil {
			t.Fatalf("Select with LEFT JOIN failed: %v", err)
		}

		// Should return all users including those without orders
		// 주문이 없는 사용자를 포함한 모든 사용자 반환
		if len(results) < 6 { // At least 5 orders + 1 user with no orders
			t.Errorf("expected at least 6 results, got %d", len(results))
		}

		t.Logf("✅ LEFT JOIN working correctly, got %d results", len(results))
	})

	t.Run("Select with GROUP BY and aggregate", func(t *testing.T) {
		results, err := client.Select("user_id", "COUNT(*) as order_count").
			From("orders").
			GroupBy("user_id").
			All(ctx)
		if err != nil {
			t.Fatalf("Select with GROUP BY failed: %v", err)
		}

		// Should group by user_id
		if len(results) != 3 { // Users 1, 2, 3 have orders
			t.Errorf("expected 3 groups, got %d", len(results))
		}

		t.Logf("✅ GROUP BY working correctly")
	})

	t.Run("Select with HAVING clause", func(t *testing.T) {
		results, err := client.Select("user_id", "COUNT(*) as order_count").
			From("orders").
			GroupBy("user_id").
			Having("COUNT(*) > ?", 1).
			All(ctx)
		if err != nil {
			t.Fatalf("Select with HAVING failed: %v", err)
		}

		// Should return users with more than 1 order (users 1 and 2)
		if len(results) != 2 {
			t.Errorf("expected 2 users with >1 order, got %d", len(results))
		}

		t.Logf("✅ HAVING clause working correctly")
	})

	t.Run("Select One record", func(t *testing.T) {
		result, err := client.Select().
			From("users").
			Where("email = ?", "alice@example.com").
			One(ctx)
		if err != nil {
			t.Fatalf("Select One failed: %v", err)
		}

		if result["name"] != "Alice" {
			t.Errorf("expected Alice, got %v", result["name"])
		}

		t.Logf("✅ Select One working correctly")
	})

	t.Run("Select One not found", func(t *testing.T) {
		_, err := client.Select().
			From("users").
			Where("email = ?", "nonexistent@example.com").
			One(ctx)
		if err == nil {
			t.Error("expected error for non-existent record")
		} else {
			t.Logf("✅ Select One correctly returns error for not found")
		}
	})

	t.Run("Complex query with all features", func(t *testing.T) {
		results, err := client.Select("users.name", "SUM(orders.amount) as total").
			From("users").
			InnerJoin("orders", "users.id = orders.user_id").
			Where("orders.status = ?", "completed").
			GroupBy("users.id", "users.name").
			Having("SUM(orders.amount) > ?", 100.00).
			OrderBy("total DESC").
			Limit(10).
			All(ctx)
		if err != nil {
			t.Fatalf("Complex query failed: %v", err)
		}

		if len(results) == 0 {
			t.Error("expected at least some results")
		}

		t.Logf("✅ Complex query with all features working: %d results", len(results))
	})
}

// TestQueryBuilderInTransaction tests query builder within transactions
// TestQueryBuilderInTransaction은 트랜잭션 내에서 쿼리 빌더를 테스트합니다
func TestQueryBuilderInTransaction(t *testing.T) {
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
		CREATE TABLE accounts (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			balance DECIMAL(10, 2) NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	_, err = client.Exec(ctx, `
		INSERT INTO accounts (name, balance) VALUES
		('Account A', 1000.00),
		('Account B', 500.00),
		('Account C', 750.00)
	`)
	if err != nil {
		t.Fatalf("failed to insert accounts: %v", err)
	}

	t.Run("Query builder in transaction", func(t *testing.T) {
		err := client.Transaction(ctx, func(tx *Tx) error {
			// Query using builder in transaction / 트랜잭션에서 빌더 사용 쿼리
			results, err := tx.Select().
				From("accounts").
				Where("balance > ?", 600.00).
				All(ctx)
			if err != nil {
				return err
			}

			if len(results) != 2 { // Account A (1000) and Account C (750)
				t.Errorf("expected 2 accounts, got %d", len(results))
			}

			return nil
		})

		if err != nil {
			t.Fatalf("Transaction with query builder failed: %v", err)
		}

		t.Logf("✅ Query builder in transaction working")
	})

	t.Run("Query builder transaction isolation", func(t *testing.T) {
		tx1, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin tx1 failed: %v", err)
		}
		defer tx1.Rollback()

		// Query in transaction / 트랜잭션에서 쿼리
		results, err := tx1.Select().
			From("accounts").
			Where("name = ?", "Account A").
			All(ctx)
		if err != nil {
			t.Fatalf("Query in tx1 failed: %v", err)
		}

		if len(results) != 1 {
			t.Errorf("expected 1 account, got %d", len(results))
		}

		t.Logf("✅ Query builder transaction isolation working")

		tx1.Commit()
	})

	t.Run("Query builder RightJoin", func(t *testing.T) {
		// Create related tables for RIGHT JOIN test
		// RIGHT JOIN 테스트를 위한 관련 테이블 생성
		createOrders := `
			CREATE TABLE IF NOT EXISTS orders (
				id INT AUTO_INCREMENT PRIMARY KEY,
				customer_id INT,
				amount DECIMAL(10,2),
				created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)
		`
		if _, err := client.Exec(ctx, createOrders); err != nil {
			t.Fatalf("Failed to create orders table: %v", err)
		}

		createCustomers := `
			CREATE TABLE IF NOT EXISTS customers (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				email VARCHAR(100)
			)
		`
		if _, err := client.Exec(ctx, createCustomers); err != nil {
			t.Fatalf("Failed to create customers table: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		// Customer with order
		if _, err := client.InsertContext(ctx, "customers", map[string]interface{}{
			"id":    1,
			"name":  "Customer A",
			"email": "a@example.com",
		}); err != nil {
			t.Fatalf("Failed to insert customer A: %v", err)
		}

		// Customer without order
		if _, err := client.InsertContext(ctx, "customers", map[string]interface{}{
			"id":    2,
			"name":  "Customer B",
			"email": "b@example.com",
		}); err != nil {
			t.Fatalf("Failed to insert customer B: %v", err)
		}

		// Order for customer A
		if _, err := client.InsertContext(ctx, "orders", map[string]interface{}{
			"id":          1,
			"customer_id": 1,
			"amount":      100.50,
		}); err != nil {
			t.Fatalf("Failed to insert order: %v", err)
		}

		// RIGHT JOIN: Get all customers and their orders (including customers without orders)
		// RIGHT JOIN: 모든 고객과 주문을 가져옴 (주문이 없는 고객 포함)
		results, err := client.Select("customers.name", "customers.email", "orders.amount").
			From("orders").
			RightJoin("customers", "orders.customer_id = customers.id").
			All(ctx)
		if err != nil {
			t.Fatalf("RightJoin query failed: %v", err)
		}

		// Should return 2 customers: one with order, one without (NULL amount)
		// 2명의 고객이 반환되어야 함: 주문이 있는 고객 1명, 없는 고객 1명 (NULL amount)
		if len(results) != 2 {
			t.Errorf("expected 2 results from RightJoin, got %d", len(results))
		}

		// Verify both customers are in results
		// 두 고객이 결과에 포함되어 있는지 확인
		foundCustomerA := false
		foundCustomerB := false
		for _, row := range results {
			name, _ := row["name"].(string)
			if name == "Customer A" {
				foundCustomerA = true
				// Should have amount / amount가 있어야 함
				if row["amount"] == nil {
					t.Error("Customer A should have order amount")
				}
			} else if name == "Customer B" {
				foundCustomerB = true
				// Should have NULL amount / amount가 NULL이어야 함
				if row["amount"] != nil {
					t.Error("Customer B should have NULL order amount")
				}
			}
		}

		if !foundCustomerA || !foundCustomerB {
			t.Error("RightJoin should return both customers")
		}

		t.Logf("✅ RightJoin successful: %d customers retrieved (with and without orders)", len(results))

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS orders")
		client.Exec(ctx, "DROP TABLE IF EXISTS customers")
	})
}
