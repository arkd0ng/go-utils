//go:build integration
// +build integration

package mysql

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestSelectOptions tests Select option functions
// TestSelectOptions는 Select 옵션 함수를 테스트합니다
func TestSelectOptions(t *testing.T) {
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

	// Create and populate test table / 테스트 테이블 생성 및 데이터 채우기
	_, err = client.Exec(ctx, `
		CREATE TABLE test_select_options (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100),
			age INT,
			city VARCHAR(100),
			score DECIMAL(5,2)
		)
	`)
	if err != nil {
		t.Fatalf("CreateTable failed: %v", err)
	}
	defer client.Exec(ctx, "DROP TABLE IF EXISTS test_select_options")

	// Insert test data / 테스트 데이터 삽입
	testData := []map[string]interface{}{
		{"name": "Alice", "age": 30, "city": "Seoul", "score": 95.5},
		{"name": "Bob", "age": 25, "city": "Busan", "score": 88.0},
		{"name": "Charlie", "age": 35, "city": "Seoul", "score": 92.3},
		{"name": "David", "age": 28, "city": "Incheon", "score": 85.7},
		{"name": "Eve", "age": 32, "city": "Busan", "score": 90.2},
	}

	for _, data := range testData {
		_, err := client.InsertContext(ctx, "test_select_options", data)
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}
	}

	t.Run("WithColumns option", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options", "",
			WithColumns("name", "age"),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithColumns failed: %v", err)
		}

		if len(rows) != 5 {
			t.Errorf("expected 5 rows, got %d", len(rows))
		}

		// Verify only specified columns exist / 지정된 컬럼만 존재하는지 확인
		for _, row := range rows {
			if _, ok := row["name"]; !ok {
				t.Error("expected 'name' column")
			}
			if _, ok := row["age"]; !ok {
				t.Error("expected 'age' column")
			}
			if _, ok := row["city"]; ok {
				t.Error("unexpected 'city' column (not selected)")
			}
		}

		t.Logf("✅ WithColumns option successful")
	})

	t.Run("WithOrderBy option", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options", "",
			WithOrderBy("age DESC"),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithOrderBy failed: %v", err)
		}

		if len(rows) != 5 {
			t.Errorf("expected 5 rows, got %d", len(rows))
		}

		// Verify order (should be descending by age: Charlie(35), Eve(32), Alice(30), David(28), Bob(25))
		// 순서 확인 (나이 내림차순이어야 함)
		if rows[0]["name"] != "Charlie" {
			t.Errorf("expected first row name=Charlie, got %v", rows[0]["name"])
		}

		t.Logf("✅ WithOrderBy option successful")
	})

	t.Run("WithGroupBy option", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options", "",
			WithColumns("city", "COUNT(*) as count"),
			WithGroupBy("city"),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithGroupBy failed: %v", err)
		}

		// Should have 3 groups: Seoul, Busan, Incheon
		// 3개 그룹이 있어야 함
		if len(rows) != 3 {
			t.Errorf("expected 3 groups, got %d", len(rows))
		}

		t.Logf("✅ WithGroupBy option successful")
	})

	t.Run("WithHaving option", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options", "",
			WithColumns("city", "COUNT(*) as count"),
			WithGroupBy("city"),
			WithHaving("COUNT(*) > ?", 1),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithHaving failed: %v", err)
		}

		// Should only have Seoul and Busan (both have 2 records)
		// Seoul과 Busan만 있어야 함 (각각 2개 레코드)
		if len(rows) != 2 {
			t.Errorf("expected 2 groups with count > 1, got %d", len(rows))
		}

		t.Logf("✅ WithHaving option successful")
	})

	t.Run("WithDistinct option", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options", "",
			WithColumns("city"),
			WithDistinct(),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithDistinct failed: %v", err)
		}

		// Should have 3 distinct cities
		// 3개의 고유한 도시가 있어야 함
		if len(rows) != 3 {
			t.Errorf("expected 3 distinct cities, got %d", len(rows))
		}

		t.Logf("✅ WithDistinct option successful")
	})

	t.Run("SelectWhere function", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options", "age > ?", 30)
		if err != nil {
			t.Fatalf("SelectWhere failed: %v", err)
		}

		// Should return Charlie(35) and Eve(32)
		// Charlie(35)와 Eve(32)를 반환해야 함
		if len(rows) != 2 {
			t.Errorf("expected 2 rows where age > 30, got %d", len(rows))
		}

		t.Logf("✅ SelectWhere function successful")
	})

	t.Run("SelectWhere with options", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options",
			"city = ?",
			"Seoul",
			WithColumns("name", "age"),
			WithOrderBy("age ASC"),
		)
		if err != nil {
			t.Fatalf("SelectWhere with options failed: %v", err)
		}

		// Should return Alice and Charlie from Seoul, ordered by age
		// Seoul의 Alice와 Charlie를 나이순으로 반환해야 함
		if len(rows) != 2 {
			t.Errorf("expected 2 rows from Seoul, got %d", len(rows))
		}

		if rows[0]["name"] != "Alice" {
			t.Errorf("expected first row name=Alice, got %v", rows[0]["name"])
		}

		t.Logf("✅ SelectWhere with options successful")
	})

	t.Run("SelectOneWhere function", func(t *testing.T) {
		row, err := client.SelectOneWhere(ctx, "test_select_options", "name = ?", "Bob")
		if err != nil {
			t.Fatalf("SelectOneWhere failed: %v", err)
		}

		if row == nil {
			t.Error("expected to find row for Bob")
		} else if row["name"] != "Bob" {
			t.Errorf("expected name=Bob, got %v", row["name"])
		}

		t.Logf("✅ SelectOneWhere function successful")
	})

	t.Run("Combined options", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "test_select_options",
			"score >= ?",
			90.0,
			WithColumns("name", "score"),
			WithOrderBy("score DESC"),
			WithLimit(2),
		)
		if err != nil {
			t.Fatalf("SelectWhere with combined options failed: %v", err)
		}

		// Should return top 2 with score >= 90 (Alice: 95.5, Charlie: 92.3)
		// 점수 >= 90인 상위 2개 반환해야 함
		if len(rows) != 2 {
			t.Errorf("expected 2 rows (limit 2), got %d", len(rows))
		}

		if rows[0]["name"] != "Alice" {
			t.Errorf("expected first row name=Alice (highest score), got %v", rows[0]["name"])
		}

		t.Logf("✅ Combined options successful")
	})
}

// TestJoinOptions tests Join option functions
// TestJoinOptions는 Join 옵션 함수를 테스트합니다
func TestJoinOptions(t *testing.T) {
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

	// Create users table / users 테이블 생성
	_, err = client.Exec(ctx, `
		CREATE TABLE join_users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100)
		)
	`)
	if err != nil {
		t.Fatalf("Create users table failed: %v", err)
	}
	defer client.Exec(ctx, "DROP TABLE IF EXISTS join_users")

	// Create orders table / orders 테이블 생성
	_, err = client.Exec(ctx, `
		CREATE TABLE join_orders (
			id INT AUTO_INCREMENT PRIMARY KEY,
			user_id INT,
			amount DECIMAL(10,2)
		)
	`)
	if err != nil {
		t.Fatalf("Create orders table failed: %v", err)
	}
	defer client.Exec(ctx, "DROP TABLE IF EXISTS join_orders")

	// Insert test data / 테스트 데이터 삽입
	client.InsertContext(ctx, "join_users", map[string]interface{}{"id": 1, "name": "Alice"})
	client.InsertContext(ctx, "join_users", map[string]interface{}{"id": 2, "name": "Bob"})
	client.InsertContext(ctx, "join_users", map[string]interface{}{"id": 3, "name": "Charlie"})

	client.InsertContext(ctx, "join_orders", map[string]interface{}{"user_id": 1, "amount": 100.0})
	client.InsertContext(ctx, "join_orders", map[string]interface{}{"user_id": 1, "amount": 200.0})
	client.InsertContext(ctx, "join_orders", map[string]interface{}{"user_id": 2, "amount": 150.0})

	t.Run("WithJoin (INNER JOIN)", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "join_users", "",
			WithColumns("join_users.name", "join_orders.amount"),
			WithJoin("join_orders", "join_users.id = join_orders.user_id"),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithJoin failed: %v", err)
		}

		// Should return 3 rows (Alice: 2 orders, Bob: 1 order)
		// 3개 행 반환해야 함
		if len(rows) != 3 {
			t.Errorf("expected 3 rows (INNER JOIN), got %d", len(rows))
		}

		t.Logf("✅ WithJoin (INNER JOIN) successful")
	})

	t.Run("WithLeftJoin", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "join_users", "",
			WithColumns("join_users.name", "join_orders.amount"),
			WithLeftJoin("join_orders", "join_users.id = join_orders.user_id"),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithLeftJoin failed: %v", err)
		}

		// Should return 4 rows (Alice: 2, Bob: 1, Charlie: 1 with NULL amount)
		// 4개 행 반환해야 함 (Charlie도 포함, amount는 NULL)
		if len(rows) != 4 {
			t.Errorf("expected 4 rows (LEFT JOIN), got %d", len(rows))
		}

		t.Logf("✅ WithLeftJoin successful")
	})

	t.Run("WithRightJoin", func(t *testing.T) {
		rows, err := client.SelectWhere(ctx, "join_orders", "",
			WithColumns("join_users.name", "join_orders.amount"),
			WithRightJoin("join_users", "join_users.id = join_orders.user_id"),
		)
		if err != nil {
			t.Fatalf("SelectWhere with WithRightJoin failed: %v", err)
		}

		// Should return 4 rows (all users, some with NULL amount)
		// 4개 행 반환해야 함
		if len(rows) != 4 {
			t.Errorf("expected 4 rows (RIGHT JOIN), got %d", len(rows))
		}

		t.Logf("✅ WithRightJoin successful")
	})
}
