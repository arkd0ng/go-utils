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

// TestPaginationOperations tests pagination functionality
// TestPaginationOperations는 페이지네이션 기능을 테스트합니다
func TestPaginationOperations(t *testing.T) {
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
	createTable := `
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100),
		age INT,
		city VARCHAR(50)
	)`
	if err := client.CreateTable(ctx, "users", createTable); err != nil {
		t.Fatalf("CreateTable failed: %v", err)
	}

	// Insert test data (50 records) / 테스트 데이터 삽입 (50개 레코드)
	cities := []string{"Seoul", "Busan", "Incheon", "Daegu", "Daejeon"}
	for i := 1; i <= 50; i++ {
		_, err := client.InsertContext(ctx, "users", map[string]interface{}{
			"name": "User " + string(rune(64+i)),
			"age":  20 + (i % 30),
			"city": cities[i%5],
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}
	}

	t.Run("Paginate basic pagination", func(t *testing.T) {
		// Get first page with 10 items / 10개 항목의 첫 페이지 가져오기
		result, err := client.Paginate(ctx, "users", 1, 10)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		// Verify result / 결과 확인
		if len(result.Data) != 10 {
			t.Errorf("expected 10 items on page 1, got %d", len(result.Data))
		}
		if result.TotalRows != 50 {
			t.Errorf("expected 50 total rows, got %d", result.TotalRows)
		}
		if result.TotalPages != 5 {
			t.Errorf("expected 5 total pages, got %d", result.TotalPages)
		}
		if result.Page != 1 {
			t.Errorf("expected page 1, got %d", result.Page)
		}
		if result.PageSize != 10 {
			t.Errorf("expected page size 10, got %d", result.PageSize)
		}
		if !result.HasNext {
			t.Error("page 1 should have next page")
		}
		if result.HasPrev {
			t.Error("page 1 should not have previous page")
		}

		t.Logf("✅ Basic pagination successful: page %d/%d with %d items",
			result.Page, result.TotalPages, len(result.Data))
	})

	t.Run("Paginate with WHERE condition", func(t *testing.T) {
		// Get users from Seoul / Seoul의 사용자 가져오기
		result, err := client.Paginate(ctx, "users", 1, 5, "city = ?", "Seoul")
		if err != nil {
			t.Fatalf("Paginate with condition failed: %v", err)
		}

		// Verify all results are from Seoul / 모든 결과가 Seoul인지 확인
		if len(result.Data) > 5 {
			t.Errorf("expected max 5 items, got %d", len(result.Data))
		}

		for _, row := range result.Data {
			if city, ok := row["city"].(string); ok {
				if city != "Seoul" {
					t.Errorf("expected city Seoul, got %s", city)
				}
			}
		}

		if result.TotalRows != 10 {
			t.Errorf("expected 10 total rows (50/5 cities), got %d", result.TotalRows)
		}

		t.Logf("✅ Paginate with WHERE condition successful: %d/%d rows",
			len(result.Data), result.TotalRows)
	})

	t.Run("Paginate middle page", func(t *testing.T) {
		// Get middle page (page 3 of 5) / 중간 페이지 가져오기 (5페이지 중 3페이지)
		result, err := client.Paginate(ctx, "users", 3, 10)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		if result.Page != 3 {
			t.Errorf("expected page 3, got %d", result.Page)
		}
		if !result.HasNext {
			t.Error("page 3 should have next page")
		}
		if !result.HasPrev {
			t.Error("page 3 should have previous page")
		}
		if len(result.Data) != 10 {
			t.Errorf("expected 10 items on page 3, got %d", len(result.Data))
		}

		t.Logf("✅ Middle page pagination successful: page %d/%d", result.Page, result.TotalPages)
	})

	t.Run("Paginate last page", func(t *testing.T) {
		// Get last page / 마지막 페이지 가져오기
		result, err := client.Paginate(ctx, "users", 5, 10)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		if result.Page != 5 {
			t.Errorf("expected page 5, got %d", result.Page)
		}
		if result.HasNext {
			t.Error("last page should not have next page")
		}
		if !result.HasPrev {
			t.Error("last page should have previous page")
		}
		if len(result.Data) != 10 {
			t.Errorf("expected 10 items on last page, got %d", len(result.Data))
		}

		t.Logf("✅ Last page pagination successful")
	})

	t.Run("Paginate with partial last page", func(t *testing.T) {
		// Get page with only 7 items (47 total items, page size 20) / 7개 항목만 있는 페이지
		result, err := client.Paginate(ctx, "users", 3, 20)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		if result.TotalPages != 3 {
			t.Errorf("expected 3 total pages (50/20 = 2.5 -> 3), got %d", result.TotalPages)
		}
		if result.HasNext {
			t.Error("last page should not have next page")
		}
		if len(result.Data) != 10 {
			t.Errorf("expected 10 items on page 3 (remaining items), got %d", len(result.Data))
		}

		t.Logf("✅ Partial last page pagination successful: %d items on last page", len(result.Data))
	})

	t.Run("Paginate empty result", func(t *testing.T) {
		// Query with condition that returns no results / 결과가 없는 조건으로 쿼리
		result, err := client.Paginate(ctx, "users", 1, 10, "age > ?", 1000)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		if result.TotalRows != 0 {
			t.Errorf("expected 0 total rows, got %d", result.TotalRows)
		}
		if result.TotalPages != 0 {
			t.Errorf("expected 0 total pages, got %d", result.TotalPages)
		}
		if len(result.Data) != 0 {
			t.Errorf("expected 0 items, got %d", len(result.Data))
		}
		if result.HasNext {
			t.Error("empty result should not have next page")
		}
		if result.HasPrev {
			t.Error("empty result should not have previous page")
		}

		t.Logf("✅ Empty result pagination successful")
	})

	t.Run("PaginateQuery custom query", func(t *testing.T) {
		// Custom query with aggregation / 집계가 포함된 사용자 정의 쿼리
		baseQuery := "SELECT city, COUNT(*) as user_count FROM users GROUP BY city ORDER BY user_count DESC"
		countQuery := "SELECT COUNT(DISTINCT city) FROM users"

		result, err := client.PaginateQuery(ctx, baseQuery, countQuery, 1, 3)
		if err != nil {
			t.Fatalf("PaginateQuery failed: %v", err)
		}

		// Should have 5 cities total, getting 3 per page / 총 5개 도시, 페이지당 3개
		if result.TotalRows != 5 {
			t.Errorf("expected 5 total rows (cities), got %d", result.TotalRows)
		}
		if result.TotalPages != 2 {
			t.Errorf("expected 2 total pages (5/3 = 1.67 -> 2), got %d", result.TotalPages)
		}
		if len(result.Data) != 3 {
			t.Errorf("expected 3 items on page 1, got %d", len(result.Data))
		}

		// Verify aggregation result / 집계 결과 확인
		for _, row := range result.Data {
			if _, ok := row["city"]; !ok {
				t.Error("expected city column in result")
			}
			if _, ok := row["user_count"]; !ok {
				t.Error("expected user_count column in result")
			}
		}

		t.Logf("✅ PaginateQuery custom query successful: %d groups found", result.TotalRows)
	})

	t.Run("PaginationResult helper methods", func(t *testing.T) {
		// Get a middle page / 중간 페이지 가져오기
		result, err := client.Paginate(ctx, "users", 3, 10)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		// Test GetPage / GetPage 테스트
		if result.GetPage() != 3 {
			t.Errorf("GetPage() expected 3, got %d", result.GetPage())
		}

		// Test GetTotalPages / GetTotalPages 테스트
		if result.GetTotalPages() != 5 {
			t.Errorf("GetTotalPages() expected 5, got %d", result.GetTotalPages())
		}

		// Test GetTotalRows / GetTotalRows 테스트
		if result.GetTotalRows() != 50 {
			t.Errorf("GetTotalRows() expected 50, got %d", result.GetTotalRows())
		}

		// Test IsFirstPage / IsFirstPage 테스트
		if result.IsFirstPage() {
			t.Error("IsFirstPage() should be false for page 3")
		}

		// Test IsLastPage / IsLastPage 테스트
		if result.IsLastPage() {
			t.Error("IsLastPage() should be false for page 3")
		}

		// Test NextPage / NextPage 테스트
		if result.NextPage() != 4 {
			t.Errorf("NextPage() expected 4, got %d", result.NextPage())
		}

		// Test PrevPage / PrevPage 테스트
		if result.PrevPage() != 2 {
			t.Errorf("PrevPage() expected 2, got %d", result.PrevPage())
		}

		t.Logf("✅ PaginationResult helper methods working correctly")
	})

	t.Run("PaginationResult edge cases", func(t *testing.T) {
		// Test first page / 첫 페이지 테스트
		firstPage, err := client.Paginate(ctx, "users", 1, 10)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		if !firstPage.IsFirstPage() {
			t.Error("IsFirstPage() should be true for page 1")
		}
		if firstPage.PrevPage() != 0 {
			t.Errorf("PrevPage() should be 0 for first page, got %d", firstPage.PrevPage())
		}

		// Test last page / 마지막 페이지 테스트
		lastPage, err := client.Paginate(ctx, "users", 5, 10)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		if !lastPage.IsLastPage() {
			t.Error("IsLastPage() should be true for page 5")
		}
		if lastPage.NextPage() != 0 {
			t.Errorf("NextPage() should be 0 for last page, got %d", lastPage.NextPage())
		}

		// Test empty result / 빈 결과 테스트
		emptyResult, err := client.Paginate(ctx, "users", 1, 10, "age > ?", 1000)
		if err != nil {
			t.Fatalf("Paginate failed: %v", err)
		}

		if !emptyResult.IsLastPage() {
			t.Error("IsLastPage() should be true for empty result")
		}
		if emptyResult.NextPage() != 0 {
			t.Error("NextPage() should be 0 for empty result")
		}
		if emptyResult.PrevPage() != 0 {
			t.Error("PrevPage() should be 0 for empty result")
		}

		t.Logf("✅ PaginationResult edge cases handled correctly")
	})
}

// TestPaginationErrors tests pagination error handling
// TestPaginationErrors는 페이지네이션 오류 처리를 테스트합니다
func TestPaginationErrors(t *testing.T) {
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
	createTable := `
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100)
	)`
	if err := client.CreateTable(ctx, "test_table", createTable); err != nil {
		t.Fatalf("CreateTable failed: %v", err)
	}

	t.Run("Paginate invalid page number", func(t *testing.T) {
		// Page < 1 should error / Page < 1은 에러여야 함
		_, err := client.Paginate(ctx, "test_table", 0, 10)
		if err == nil {
			t.Error("expected error for page < 1")
		}
		t.Logf("✅ Expected error for invalid page: %v", err)

		// Negative page should error / 음수 페이지는 에러여야 함
		_, err = client.Paginate(ctx, "test_table", -1, 10)
		if err == nil {
			t.Error("expected error for negative page")
		}
		t.Logf("✅ Expected error for negative page: %v", err)
	})

	t.Run("Paginate invalid page size", func(t *testing.T) {
		// PageSize < 1 should error / PageSize < 1은 에러여야 함
		_, err := client.Paginate(ctx, "test_table", 1, 0)
		if err == nil {
			t.Error("expected error for pageSize < 1")
		}
		t.Logf("✅ Expected error for invalid pageSize: %v", err)

		// Negative page size should error / 음수 페이지 크기는 에러여야 함
		_, err = client.Paginate(ctx, "test_table", 1, -10)
		if err == nil {
			t.Error("expected error for negative pageSize")
		}
		t.Logf("✅ Expected error for negative pageSize: %v", err)
	})

	t.Run("Paginate non-existent table", func(t *testing.T) {
		_, err := client.Paginate(ctx, "nonexistent_table", 1, 10)
		if err == nil {
			t.Error("expected error for non-existent table")
		}
		t.Logf("✅ Expected error for non-existent table: %v", err)
	})

	t.Run("PaginateQuery invalid page number", func(t *testing.T) {
		baseQuery := "SELECT * FROM test_table"
		countQuery := "SELECT COUNT(*) FROM test_table"

		_, err := client.PaginateQuery(ctx, baseQuery, countQuery, 0, 10)
		if err == nil {
			t.Error("expected error for page < 1")
		}
		t.Logf("✅ Expected error for invalid page: %v", err)
	})

	t.Run("PaginateQuery invalid page size", func(t *testing.T) {
		baseQuery := "SELECT * FROM test_table"
		countQuery := "SELECT COUNT(*) FROM test_table"

		_, err := client.PaginateQuery(ctx, baseQuery, countQuery, 1, 0)
		if err == nil {
			t.Error("expected error for pageSize < 1")
		}
		t.Logf("✅ Expected error for invalid pageSize: %v", err)
	})

	t.Run("PaginateQuery invalid count query", func(t *testing.T) {
		baseQuery := "SELECT * FROM test_table"
		countQuery := "INVALID SQL QUERY"

		_, err := client.PaginateQuery(ctx, baseQuery, countQuery, 1, 10)
		if err == nil {
			t.Error("expected error for invalid count query")
		}
		t.Logf("✅ Expected error for invalid count query: %v", err)
	})

	t.Run("PaginateQuery invalid base query", func(t *testing.T) {
		baseQuery := "INVALID SQL QUERY"
		countQuery := "SELECT COUNT(*) FROM test_table"

		_, err := client.PaginateQuery(ctx, baseQuery, countQuery, 1, 10)
		if err == nil {
			t.Error("expected error for invalid base query")
		}
		t.Logf("✅ Expected error for invalid base query: %v", err)
	})
}
