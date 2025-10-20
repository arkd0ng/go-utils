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

// TestTransactionOperations tests transaction commit and rollback
// TestTransactionOperations는 트랜잭션 커밋과 롤백을 테스트합니다
func TestTransactionOperations(t *testing.T) {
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
			balance DECIMAL(10,2) NOT NULL DEFAULT 0.00
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("Transaction commit", func(t *testing.T) {
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin transaction failed: %v", err)
		}

		// Insert within transaction / 트랜잭션 내에서 삽입
		result, err := tx.Exec(ctx, "INSERT INTO accounts (name, balance) VALUES (?, ?)", "Alice", 1000.00)
		if err != nil {
			tx.Rollback()
			t.Fatalf("Insert failed: %v", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			tx.Rollback()
			t.Fatalf("failed to get last insert ID: %v", err)
		}

		t.Logf("Inserted account with ID: %d", id)

		// Commit transaction / 트랜잭션 커밋
		err = tx.Commit()
		if err != nil {
			t.Fatalf("Commit failed: %v", err)
		}

		// Verify data persisted / 데이터가 유지되는지 검증
		account, err := client.SelectOne("accounts", "name = ?", "Alice")
		if err != nil {
			t.Fatalf("SelectOne after commit failed: %v", err)
		}

		if account["name"] != "Alice" {
			t.Errorf("expected name Alice, got %v", account["name"])
		}
	})

	t.Run("Transaction rollback", func(t *testing.T) {
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin transaction failed: %v", err)
		}

		// Insert within transaction / 트랜잭션 내에서 삽입
		_, err = tx.Exec(ctx, "INSERT INTO accounts (name, balance) VALUES (?, ?)", "Bob", 2000.00)
		if err != nil {
			tx.Rollback()
			t.Fatalf("Insert failed: %v", err)
		}

		// Rollback transaction / 트랜잭션 롤백
		err = tx.Rollback()
		if err != nil {
			t.Fatalf("Rollback failed: %v", err)
		}

		// Verify data was not persisted / 데이터가 유지되지 않았는지 검증
		_, err = client.SelectOne("accounts", "name = ?", "Bob")
		if err == nil {
			t.Error("expected error (no record), but got result after rollback")
		}
	})

	t.Run("Transaction with multiple operations", func(t *testing.T) {
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin transaction failed: %v", err)
		}

		// Insert multiple records / 여러 레코드 삽입
		_, err = tx.Exec(ctx, "INSERT INTO accounts (name, balance) VALUES (?, ?)", "Charlie", 500.00)
		if err != nil {
			tx.Rollback()
			t.Fatalf("First insert failed: %v", err)
		}

		_, err = tx.Exec(ctx, "INSERT INTO accounts (name, balance) VALUES (?, ?)", "David", 750.00)
		if err != nil {
			tx.Rollback()
			t.Fatalf("Second insert failed: %v", err)
		}

		// Update a record / 레코드 업데이트
		_, err = tx.Exec(ctx, "UPDATE accounts SET balance = ? WHERE name = ?", 600.00, "Charlie")
		if err != nil {
			tx.Rollback()
			t.Fatalf("Update failed: %v", err)
		}

		// Commit / 커밋
		err = tx.Commit()
		if err != nil {
			t.Fatalf("Commit failed: %v", err)
		}

		// Verify all operations persisted / 모든 작업이 유지되었는지 검증
		charlie, err := client.SelectOne("accounts", "name = ?", "Charlie")
		if err != nil {
			t.Fatalf("SelectOne Charlie failed: %v", err)
		}

		balance := charlie["balance"].([]byte)
		balanceStr := string(balance)
		if balanceStr != "600.00" {
			t.Errorf("expected balance 600.00, got %s", balanceStr)
		}

		david, err := client.SelectOne("accounts", "name = ?", "David")
		if err != nil {
			t.Fatalf("SelectOne David failed: %v", err)
		}

		if david["name"] != "David" {
			t.Errorf("expected name David, got %v", david["name"])
		}
	})

	t.Run("Transaction error handling", func(t *testing.T) {
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin transaction failed: %v", err)
		}
		defer tx.Rollback() // Ensure rollback if test fails / 테스트 실패 시 롤백 보장

		// Valid insert / 유효한 삽입
		_, err = tx.Exec(ctx, "INSERT INTO accounts (name, balance) VALUES (?, ?)", "Eve", 300.00)
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}

		// Invalid SQL (should cause error) / 잘못된 SQL (에러 발생해야 함)
		_, err = tx.Exec(ctx, "INVALID SQL STATEMENT")
		if err == nil {
			t.Error("expected error from invalid SQL")
		}

		// Rollback due to error / 에러로 인한 롤백
		err = tx.Rollback()
		if err != nil {
			t.Fatalf("Rollback failed: %v", err)
		}

		// Verify rollback / 롤백 검증
		_, err = client.SelectOne("accounts", "name = ?", "Eve")
		if err == nil {
			t.Error("expected no record after rollback")
		}
	})
}

// TestTransactionContext tests transaction with context timeout
// TestTransactionContext는 컨텍스트 타임아웃과 함께 트랜잭션을 테스트합니다
func TestTransactionContext(t *testing.T) {
	mainCtx := context.Background()

	mysqlContainer, err := mysql.Run(mainCtx,
		"mysql:8.0",
		mysql.WithDatabase("testdb"),
		mysql.WithUsername("testuser"),
		mysql.WithPassword("testpass"),
	)
	if err != nil {
		t.Fatalf("failed to start MySQL container: %v", err)
	}
	defer testcontainers.TerminateContainer(mysqlContainer)

	dsn, err := mysqlContainer.ConnectionString(mainCtx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	client, err := New(WithDSN(dsn))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	_, err = client.Exec(mainCtx, `
		CREATE TABLE products (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			price DECIMAL(10,2) NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	t.Run("Transaction within context timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		err := client.Transaction(ctx, func(tx *Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO products (name, price) VALUES (?, ?)", "Product A", 29.99)
			if err != nil {
				return err
			}

			_, err = tx.Exec(ctx, "INSERT INTO products (name, price) VALUES (?, ?)", "Product B", 39.99)
			if err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			t.Fatalf("Transaction failed: %v", err)
		}

		// Verify data persisted / 데이터가 유지되는지 검증
		products, err := client.SelectAll("products")
		if err != nil {
			t.Fatalf("SelectAll failed: %v", err)
		}

		if len(products) != 2 {
			t.Errorf("expected 2 products, got %d", len(products))
		}
	})

	t.Run("Transaction with function returning error", func(t *testing.T) {
		ctx := context.Background()

		err := client.Transaction(ctx, func(tx *Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO products (name, price) VALUES (?, ?)", "Product C", 49.99)
			if err != nil {
				return err
			}

			// Simulate error condition / 에러 조건 시뮬레이션
			return ErrClosed // Return error to trigger rollback / 롤백을 트리거하기 위해 에러 반환
		})

		if err != ErrClosed {
			t.Errorf("expected ErrClosed, got %v", err)
		}

		// Verify rollback / 롤백 검증
		_, err = client.SelectOne("products", "name = ?", "Product C")
		if err == nil {
			t.Error("expected no record after rollback")
		}
	})
}

// TestConcurrentTransactions tests concurrent transaction handling
// TestConcurrentTransactions는 동시 트랜잭션 처리를 테스트합니다
func TestConcurrentTransactions(t *testing.T) {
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

	client, err := New(
		WithDSN(dsn),
		WithMaxOpenConns(10),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	defer client.Close()

	_, err = client.Exec(ctx, `
		CREATE TABLE counter (
			id INT PRIMARY KEY,
			value INT NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Initialize counter / 카운터 초기화
	_, err = client.Exec(ctx, "INSERT INTO counter (id, value) VALUES (1, 0)")
	if err != nil {
		t.Fatalf("failed to initialize counter: %v", err)
	}

	t.Run("10 concurrent transactions", func(t *testing.T) {
		const goroutines = 10

		done := make(chan error, goroutines)

		for i := 0; i < goroutines; i++ {
			go func(id int) {
				err := client.Transaction(context.Background(), func(tx *Tx) error {
					// Read current value with row lock / 행 잠금과 함께 현재 값 읽기
					var currentValue int
					row := tx.QueryRow(context.Background(), "SELECT value FROM counter WHERE id = 1 FOR UPDATE")
					if err := row.Scan(&currentValue); err != nil {
						return err
					}

					// Increment / 증가
					newValue := currentValue + 1

					// Update / 업데이트
					_, err := tx.Exec(context.Background(), "UPDATE counter SET value = ? WHERE id = 1", newValue)
					return err
				})
				done <- err
			}(i)
		}

		// Wait for all goroutines / 모든 고루틴 대기
		for i := 0; i < goroutines; i++ {
			if err := <-done; err != nil {
				t.Errorf("transaction %d failed: %v", i, err)
			}
		}

		// Verify final value / 최종 값 검증
		counter, err := client.SelectOne("counter", "id = ?", 1)
		if err != nil {
			t.Fatalf("SelectOne failed: %v", err)
		}

		finalValue := int(counter["value"].(int64))
		if finalValue != goroutines {
			t.Errorf("expected final value %d, got %d", goroutines, finalValue)
		} else {
			t.Logf("✅ All %d concurrent transactions completed successfully, final value: %d",
				goroutines, finalValue)
		}
	})
}

// TestTransactionIsolation tests transaction isolation levels
// TestTransactionIsolation은 트랜잭션 격리 수준을 테스트합니다
func TestTransactionIsolation(t *testing.T) {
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

	_, err = client.Exec(ctx, `
		CREATE TABLE inventory (
			id INT AUTO_INCREMENT PRIMARY KEY,
			item VARCHAR(100) NOT NULL,
			quantity INT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	// Insert initial data / 초기 데이터 삽입
	_, err = client.Exec(ctx, "INSERT INTO inventory (item, quantity) VALUES (?, ?)", "Widget", 100)
	if err != nil {
		t.Fatalf("failed to insert initial data: %v", err)
	}

	t.Run("Dirty read prevention", func(t *testing.T) {
		// Start transaction 1 / 트랜잭션 1 시작
		tx1, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin tx1 failed: %v", err)
		}
		defer tx1.Rollback()

		// Update in tx1 (not committed) / tx1에서 업데이트 (커밋 안 됨)
		_, err = tx1.Exec(ctx, "UPDATE inventory SET quantity = ? WHERE item = ?", 50, "Widget")
		if err != nil {
			t.Fatalf("Update in tx1 failed: %v", err)
		}

		// Read from tx2 (should see old value) / tx2에서 읽기 (이전 값을 봐야 함)
		tx2, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin tx2 failed: %v", err)
		}
		defer tx2.Rollback()

		var quantity int
		row := tx2.QueryRow(ctx, "SELECT quantity FROM inventory WHERE item = ?", "Widget")
		if err := row.Scan(&quantity); err != nil {
			t.Fatalf("Select in tx2 failed: %v", err)
		}

		// Should see original value (100), not uncommitted value (50)
		// 원래 값(100)을 봐야 하며, 커밋되지 않은 값(50)을 보면 안 됨
		if quantity != 100 {
			t.Errorf("expected quantity 100, got %d (dirty read detected!)", quantity)
		} else {
			t.Logf("✅ Dirty read prevented: tx2 saw original value %d", quantity)
		}

		tx2.Commit()
		tx1.Rollback()
	})
}

// TestTransactionMethods tests transaction-specific Insert/Select/Delete methods
// TestTransactionMethods는 트랜잭션 전용 Insert/Select/Delete 메소드를 테스트합니다
func TestTransactionMethods(t *testing.T) {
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

	t.Run("Transaction Insert methods", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_tx_insert (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				value INT
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_tx_insert")

		// Begin transaction / 트랜잭션 시작
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin failed: %v", err)
		}

		// Test Insert / Insert 테스트
		result, err := tx.Insert("test_tx_insert", map[string]interface{}{
			"name":  "Alice",
			"value": 100,
		})
		if err != nil {
			tx.Rollback()
			t.Fatalf("tx.Insert failed: %v", err)
		}
		id1, _ := result.LastInsertId()
		t.Logf("Inserted row with ID: %d", id1)

		// Test InsertContext / InsertContext 테스트
		result, err = tx.InsertContext(ctx, "test_tx_insert", map[string]interface{}{
			"name":  "Bob",
			"value": 200,
		})
		if err != nil {
			tx.Rollback()
			t.Fatalf("tx.InsertContext failed: %v", err)
		}
		id2, _ := result.LastInsertId()
		t.Logf("Inserted row with ID: %d", id2)

		// Commit / 커밋
		err = tx.Commit()
		if err != nil {
			t.Fatalf("Commit failed: %v", err)
		}

		// Verify data / 데이터 확인
		count, err := client.Count("test_tx_insert")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 2 {
			t.Errorf("expected 2 rows, got %d", count)
		}

		t.Logf("✅ Transaction Insert methods test passed")
	})

	t.Run("Transaction Select methods", func(t *testing.T) {
		// Create and populate test table / 테스트 테이블 생성 및 채우기
		_, err = client.Exec(ctx, `
			CREATE TABLE test_tx_select (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100),
				value INT
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_tx_select")

		// Insert test data / 테스트 데이터 삽입
		client.InsertContext(ctx, "test_tx_select", map[string]interface{}{"name": "Alice", "value": 100})
		client.InsertContext(ctx, "test_tx_select", map[string]interface{}{"name": "Bob", "value": 200})
		client.InsertContext(ctx, "test_tx_select", map[string]interface{}{"name": "Charlie", "value": 300})

		// Begin transaction / 트랜잭션 시작
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin failed: %v", err)
		}
		defer tx.Rollback()

		// Test SelectAll / SelectAll 테스트
		rows, err := tx.SelectAll("test_tx_select")
		if err != nil {
			t.Fatalf("tx.SelectAll failed: %v", err)
		}
		if len(rows) != 3 {
			t.Errorf("SelectAll: expected 3 rows, got %d", len(rows))
		}
		t.Logf("SelectAll returned %d rows", len(rows))

		// Test SelectAllContext / SelectAllContext 테스트
		rows, err = tx.SelectAllContext(ctx, "test_tx_select", "value > ?", 100)
		if err != nil {
			t.Fatalf("tx.SelectAllContext failed: %v", err)
		}
		if len(rows) != 2 {
			t.Errorf("SelectAllContext: expected 2 rows, got %d", len(rows))
		}
		t.Logf("SelectAllContext returned %d rows", len(rows))

		// Test SelectOne / SelectOne 테스트
		row, err := tx.SelectOne("test_tx_select", "name = ?", "Alice")
		if err != nil {
			t.Fatalf("tx.SelectOne failed: %v", err)
		}
		if row["name"] != "Alice" {
			t.Errorf("expected Alice, got %v", row["name"])
		}
		t.Logf("SelectOne returned: %v", row["name"])

		// Test SelectOneContext / SelectOneContext 테스트
		row, err = tx.SelectOneContext(ctx, "test_tx_select", "name = ?", "Bob")
		if err != nil {
			t.Fatalf("tx.SelectOneContext failed: %v", err)
		}
		if row["name"] != "Bob" {
			t.Errorf("expected Bob, got %v", row["name"])
		}
		t.Logf("SelectOneContext returned: %v", row["name"])

		// Test SelectColumn / SelectColumn 테스트
		names, err := tx.SelectColumn("test_tx_select", "name")
		if err != nil {
			t.Fatalf("tx.SelectColumn failed: %v", err)
		}
		if len(names) != 3 {
			t.Errorf("SelectColumn: expected 3 names, got %d", len(names))
		}
		t.Logf("SelectColumn returned %d names", len(names))

		// Test SelectColumnContext / SelectColumnContext 테스트
		values, err := tx.SelectColumnContext(ctx, "test_tx_select", "value", "value >= ?", 200)
		if err != nil {
			t.Fatalf("tx.SelectColumnContext failed: %v", err)
		}
		if len(values) != 2 {
			t.Errorf("SelectColumnContext: expected 2 values, got %d", len(values))
		}
		t.Logf("SelectColumnContext returned %d values", len(values))

		// Test SelectColumns / SelectColumns 테스트
		columns, err := tx.SelectColumns("test_tx_select", []string{"name", "value"})
		if err != nil {
			t.Fatalf("tx.SelectColumns failed: %v", err)
		}
		if len(columns) != 3 {
			t.Errorf("SelectColumns: expected 3 rows, got %d", len(columns))
		}
		t.Logf("SelectColumns returned %d rows", len(columns))

		// Test SelectColumnsContext / SelectColumnsContext 테스트
		columns, err = tx.SelectColumnsContext(ctx, "test_tx_select", []string{"name", "value"}, "value < ?", 300)
		if err != nil {
			t.Fatalf("tx.SelectColumnsContext failed: %v", err)
		}
		if len(columns) != 2 {
			t.Errorf("SelectColumnsContext: expected 2 rows, got %d", len(columns))
		}
		t.Logf("SelectColumnsContext returned %d rows", len(columns))

		tx.Commit()
		t.Logf("✅ Transaction Select methods test passed")
	})

	t.Run("Transaction Delete methods", func(t *testing.T) {
		// Create and populate test table / 테스트 테이블 생성 및 채우기
		_, err = client.Exec(ctx, `
			CREATE TABLE test_tx_delete (
				id INT AUTO_INCREMENT PRIMARY KEY,
				name VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}
		defer client.Exec(ctx, "DROP TABLE IF EXISTS test_tx_delete")

		// Insert test data / 테스트 데이터 삽입
		client.InsertContext(ctx, "test_tx_delete", map[string]interface{}{"name": "Alice"})
		client.InsertContext(ctx, "test_tx_delete", map[string]interface{}{"name": "Bob"})
		client.InsertContext(ctx, "test_tx_delete", map[string]interface{}{"name": "Charlie"})

		// Begin transaction / 트랜잭션 시작
		tx, err := client.Begin(ctx)
		if err != nil {
			t.Fatalf("Begin failed: %v", err)
		}

		// Test Delete / Delete 테스트
		result, err := tx.Delete("test_tx_delete", "name = ?", "Alice")
		if err != nil {
			tx.Rollback()
			t.Fatalf("tx.Delete failed: %v", err)
		}
		affected, _ := result.RowsAffected()
		if affected != 1 {
			tx.Rollback()
			t.Errorf("Delete: expected 1 row affected, got %d", affected)
		}
		t.Logf("Delete affected %d rows", affected)

		// Test DeleteContext / DeleteContext 테스트
		result, err = tx.DeleteContext(ctx, "test_tx_delete", "name = ?", "Bob")
		if err != nil {
			tx.Rollback()
			t.Fatalf("tx.DeleteContext failed: %v", err)
		}
		affected, _ = result.RowsAffected()
		if affected != 1 {
			tx.Rollback()
			t.Errorf("DeleteContext: expected 1 row affected, got %d", affected)
		}
		t.Logf("DeleteContext affected %d rows", affected)

		// Commit / 커밋
		err = tx.Commit()
		if err != nil {
			t.Fatalf("Commit failed: %v", err)
		}

		// Verify only Charlie remains / Charlie만 남았는지 확인
		count, err := client.Count("test_tx_delete")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 1 {
			t.Errorf("expected 1 row remaining, got %d", count)
		}

		t.Logf("✅ Transaction Delete methods test passed")
	})
}
