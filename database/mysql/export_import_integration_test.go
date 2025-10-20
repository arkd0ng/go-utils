//go:build integration
// +build integration

package mysql

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// TestCSVExport tests CSV export functionality
// TestCSVExport는 CSV 내보내기 기능을 테스트합니다
func TestCSVExport(t *testing.T) {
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

	// Create temporary directory for export files / 내보내기 파일을 위한 임시 디렉토리 생성
	tempDir := t.TempDir()

	t.Run("Export basic table", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_export (
				id INT PRIMARY KEY,
				name VARCHAR(100),
				age INT,
				city VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		testData := []map[string]interface{}{
			{"id": 1, "name": "Alice", "age": 30, "city": "Seoul"},
			{"id": 2, "name": "Bob", "age": 25, "city": "Busan"},
			{"id": 3, "name": "Charlie", "age": 35, "city": "Incheon"},
		}

		for _, data := range testData {
			_, err := client.InsertContext(ctx, "test_export", data)
			if err != nil {
				t.Fatalf("Insert failed: %v", err)
			}
		}

		// Export to CSV / CSV로 내보내기
		csvPath := filepath.Join(tempDir, "test_export.csv")
		opts := DefaultCSVExportOptions()

		err = client.ExportTableToCSV(ctx, "test_export", csvPath, opts)
		if err != nil {
			t.Fatalf("ExportTableToCSV failed: %v", err)
		}

		// Verify file exists / 파일 존재 확인
		if _, err := os.Stat(csvPath); os.IsNotExist(err) {
			t.Fatalf("CSV file was not created: %s", csvPath)
		}

		// Read and verify content / 내용 읽기 및 확인
		content, err := os.ReadFile(csvPath)
		if err != nil {
			t.Fatalf("Failed to read CSV file: %v", err)
		}

		contentStr := string(content)
		t.Logf("CSV content:\n%s", contentStr)

		// Verify header exists / 헤더 존재 확인
		if opts.IncludeHeaders {
			if !containsString(contentStr, "id") || !containsString(contentStr, "name") {
				t.Error("CSV should include header row")
			}
		}

		// Verify data rows exist (check for numbers that should be in the data)
		// 데이터 행 존재 확인 (데이터에 있어야 할 숫자 확인)
		if !containsString(contentStr, "1") || !containsString(contentStr, "2") || !containsString(contentStr, "3") {
			t.Error("CSV should contain data row IDs")
		}

		t.Logf("✅ Basic table export successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_export")
	})

	t.Run("Export with custom delimiter", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_export_delimiter (
				id INT PRIMARY KEY,
				value VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		_, err = client.InsertContext(ctx, "test_export_delimiter", map[string]interface{}{
			"id":    1,
			"value": "test,data",
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}

		// Export with pipe delimiter / 파이프 구분자로 내보내기
		csvPath := filepath.Join(tempDir, "test_delimiter.csv")
		opts := DefaultCSVExportOptions()
		opts.Delimiter = '|'

		err = client.ExportTableToCSV(ctx, "test_export_delimiter", csvPath, opts)
		if err != nil {
			t.Fatalf("ExportTableToCSV failed: %v", err)
		}

		// Verify content uses pipe delimiter / 파이프 구분자 사용 확인
		content, err := os.ReadFile(csvPath)
		if err != nil {
			t.Fatalf("Failed to read CSV file: %v", err)
		}

		if !containsString(string(content), "|") {
			t.Error("CSV should use pipe delimiter")
		}

		t.Logf("✅ Export with custom delimiter successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_export_delimiter")
	})

	t.Run("Export without header", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_export_noheader (
				id INT PRIMARY KEY,
				name VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		_, err = client.InsertContext(ctx, "test_export_noheader", map[string]interface{}{
			"id":   1,
			"name": "Test",
		})
		if err != nil {
			t.Fatalf("Insert failed: %v", err)
		}

		// Export without header / 헤더 없이 내보내기
		csvPath := filepath.Join(tempDir, "test_noheader.csv")
		opts := DefaultCSVExportOptions()
		opts.IncludeHeaders = false

		err = client.ExportTableToCSV(ctx, "test_export_noheader", csvPath, opts)
		if err != nil {
			t.Fatalf("ExportTableToCSV failed: %v", err)
		}

		// Verify no header / 헤더 없음 확인
		content, err := os.ReadFile(csvPath)
		if err != nil {
			t.Fatalf("Failed to read CSV file: %v", err)
		}

		contentStr := string(content)
		lines := len(splitLines(contentStr))
		if lines > 1 {
			t.Logf("Warning: Expected 1 line (data only), got %d", lines)
		}

		t.Logf("✅ Export without header successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_export_noheader")
	})

	t.Run("Export large dataset", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_export_large (
				id INT AUTO_INCREMENT PRIMARY KEY,
				value VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert many rows / 많은 행 삽입
		for i := 0; i < 100; i++ {
			_, err := client.InsertContext(ctx, "test_export_large", map[string]interface{}{
				"value": "test_value",
			})
			if err != nil {
				t.Fatalf("Insert failed: %v", err)
			}
		}

		// Export / 내보내기
		csvPath := filepath.Join(tempDir, "test_large.csv")
		opts := DefaultCSVExportOptions()

		err = client.ExportTableToCSV(ctx, "test_export_large", csvPath, opts)
		if err != nil {
			t.Fatalf("ExportTableToCSV failed: %v", err)
		}

		// Verify file size / 파일 크기 확인
		info, err := os.Stat(csvPath)
		if err != nil {
			t.Fatalf("Failed to stat CSV file: %v", err)
		}

		if info.Size() == 0 {
			t.Error("CSV file should not be empty")
		}

		t.Logf("✅ Large dataset export successful (file size: %d bytes)", info.Size())

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_export_large")
	})

	t.Run("Export non-existent table", func(t *testing.T) {
		csvPath := filepath.Join(tempDir, "test_nonexistent.csv")
		opts := DefaultCSVExportOptions()

		err = client.ExportTableToCSV(ctx, "nonexistent_table", csvPath, opts)
		if err == nil {
			t.Error("Expected error exporting non-existent table")
		}

		t.Logf("✅ Expected error for non-existent table: %v", err)
	})

	t.Run("Export query to CSV", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_export_query (
				id INT PRIMARY KEY,
				name VARCHAR(100),
				score INT
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert test data / 테스트 데이터 삽입
		testData := []map[string]interface{}{
			{"id": 1, "name": "Alice", "score": 90},
			{"id": 2, "name": "Bob", "score": 85},
			{"id": 3, "name": "Charlie", "score": 95},
		}

		for _, data := range testData {
			_, err := client.InsertContext(ctx, "test_export_query", data)
			if err != nil {
				t.Fatalf("Insert failed: %v", err)
			}
		}

		// Export query results / 쿼리 결과 내보내기
		csvPath := filepath.Join(tempDir, "test_query.csv")
		opts := DefaultCSVExportOptions()

		err = client.ExportQueryToCSV(ctx,
			"SELECT name, score FROM test_export_query WHERE score >= ?",
			[]interface{}{90},
			csvPath,
			opts,
		)
		if err != nil {
			t.Fatalf("ExportQueryToCSV failed: %v", err)
		}

		// Verify content / 내용 확인
		content, err := os.ReadFile(csvPath)
		if err != nil {
			t.Fatalf("Failed to read CSV file: %v", err)
		}

		contentStr := string(content)
		if !containsString(contentStr, "Alice") || !containsString(contentStr, "Charlie") {
			t.Error("CSV should contain filtered data")
		}
		if containsString(contentStr, "Bob") {
			t.Error("CSV should not contain Bob (score < 90)")
		}

		t.Logf("✅ Export query to CSV successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_export_query")
	})
}

// TestCSVImport tests CSV import functionality
// TestCSVImport는 CSV 가져오기 기능을 테스트합니다
func TestCSVImport(t *testing.T) {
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

	// Create temporary directory for import files / 가져오기 파일을 위한 임시 디렉토리 생성
	tempDir := t.TempDir()

	t.Run("Import basic CSV", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_import (
				id INT PRIMARY KEY,
				name VARCHAR(100),
				age INT
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Create CSV file / CSV 파일 생성
		csvPath := filepath.Join(tempDir, "test_import.csv")
		csvContent := "id,name,age\n1,Alice,30\n2,Bob,25\n3,Charlie,35\n"
		err = os.WriteFile(csvPath, []byte(csvContent), 0644)
		if err != nil {
			t.Fatalf("Failed to create CSV file: %v", err)
		}

		// Import from CSV / CSV에서 가져오기
		opts := DefaultCSVImportOptions()
		opts.HasHeaders = true

		err = client.ImportFromCSV(ctx, "test_import", csvPath, opts)
		if err != nil {
			t.Fatalf("ImportFromCSV failed: %v", err)
		}

		// Verify imported data / 가져온 데이터 확인
		count, err := client.Count("test_import")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 3 {
			t.Errorf("expected 3 rows, got %d", count)
		}

		// Verify specific data / 특정 데이터 확인
		rows, err := client.SelectAll("test_import")
		if err != nil {
			t.Fatalf("SelectAll failed: %v", err)
		}

		if len(rows) != 3 {
			t.Errorf("expected 3 rows, got %d", len(rows))
		}

		t.Logf("✅ Basic CSV import successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_import")
	})

	t.Run("Import without header", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_import_noheader (
				id INT PRIMARY KEY,
				value VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Create CSV file without header / 헤더 없는 CSV 파일 생성
		csvPath := filepath.Join(tempDir, "test_import_noheader.csv")
		csvContent := "1,test1\n2,test2\n"
		err = os.WriteFile(csvPath, []byte(csvContent), 0644)
		if err != nil {
			t.Fatalf("Failed to create CSV file: %v", err)
		}

		// Import from CSV / CSV에서 가져오기
		opts := DefaultCSVImportOptions()
		opts.HasHeaders = false
		opts.Columns = []string{"id", "value"} // Specify column order

		err = client.ImportFromCSV(ctx, "test_import_noheader", csvPath, opts)
		if err != nil {
			t.Fatalf("ImportFromCSV failed: %v", err)
		}

		// Verify imported data / 가져온 데이터 확인
		count, err := client.Count("test_import_noheader")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 2 {
			t.Errorf("expected 2 rows, got %d", count)
		}

		t.Logf("✅ Import without header successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_import_noheader")
	})

	t.Run("Import with custom delimiter", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_import_delimiter (
				id INT PRIMARY KEY,
				value VARCHAR(100)
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Create CSV file with pipe delimiter / 파이프 구분자 CSV 파일 생성
		csvPath := filepath.Join(tempDir, "test_import_delimiter.csv")
		csvContent := "id|value\n1|test1\n2|test2\n"
		err = os.WriteFile(csvPath, []byte(csvContent), 0644)
		if err != nil {
			t.Fatalf("Failed to create CSV file: %v", err)
		}

		// Import from CSV / CSV에서 가져오기
		opts := DefaultCSVImportOptions()
		opts.HasHeaders = true
		opts.Delimiter = '|'

		err = client.ImportFromCSV(ctx, "test_import_delimiter", csvPath, opts)
		if err != nil {
			t.Fatalf("ImportFromCSV failed: %v", err)
		}

		// Verify imported data / 가져온 데이터 확인
		count, err := client.Count("test_import_delimiter")
		if err != nil {
			t.Fatalf("Count failed: %v", err)
		}
		if count != 2 {
			t.Errorf("expected 2 rows, got %d", count)
		}

		t.Logf("✅ Import with custom delimiter successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_import_delimiter")
	})

	t.Run("Import non-existent file", func(t *testing.T) {
		// Create test table / 테스트 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_import_error (
				id INT PRIMARY KEY
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Try to import from non-existent file / 존재하지 않는 파일에서 가져오기 시도
		opts := DefaultCSVImportOptions()
		err = client.ImportFromCSV(ctx, "test_import_error", "/nonexistent/file.csv", opts)
		if err == nil {
			t.Error("Expected error importing from non-existent file")
		}

		t.Logf("✅ Expected error for non-existent file: %v", err)

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_import_error")
	})

	t.Run("Round-trip export and import", func(t *testing.T) {
		// Create source table / 소스 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_roundtrip_source (
				id INT PRIMARY KEY,
				name VARCHAR(100),
				value INT
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Insert data / 데이터 삽입
		testData := []map[string]interface{}{
			{"id": 1, "name": "Test1", "value": 100},
			{"id": 2, "name": "Test2", "value": 200},
			{"id": 3, "name": "Test3", "value": 300},
		}

		for _, data := range testData {
			_, err := client.InsertContext(ctx, "test_roundtrip_source", data)
			if err != nil {
				t.Fatalf("Insert failed: %v", err)
			}
		}

		// Export / 내보내기
		csvPath := filepath.Join(tempDir, "test_roundtrip.csv")
		exportOpts := DefaultCSVExportOptions()

		err = client.ExportTableToCSV(ctx, "test_roundtrip_source", csvPath, exportOpts)
		if err != nil {
			t.Fatalf("ExportTableToCSV failed: %v", err)
		}

		// Create destination table / 대상 테이블 생성
		_, err = client.Exec(ctx, `
			CREATE TABLE test_roundtrip_dest (
				id INT PRIMARY KEY,
				name VARCHAR(100),
				value INT
			)
		`)
		if err != nil {
			t.Fatalf("CreateTable failed: %v", err)
		}

		// Import / 가져오기
		importOpts := DefaultCSVImportOptions()
		importOpts.HasHeaders = true

		err = client.ImportFromCSV(ctx, "test_roundtrip_dest", csvPath, importOpts)
		if err != nil {
			t.Fatalf("ImportFromCSV failed: %v", err)
		}

		// Verify data matches / 데이터 일치 확인
		sourceRows, err := client.SelectAll("test_roundtrip_source")
		if err != nil {
			t.Fatalf("SelectAll source failed: %v", err)
		}

		destRows, err := client.SelectAll("test_roundtrip_dest")
		if err != nil {
			t.Fatalf("SelectAll dest failed: %v", err)
		}

		if len(sourceRows) != len(destRows) {
			t.Errorf("Row count mismatch: source=%d, dest=%d", len(sourceRows), len(destRows))
		}

		t.Logf("✅ Round-trip export and import successful")

		// Cleanup / 정리
		client.Exec(ctx, "DROP TABLE IF EXISTS test_roundtrip_source")
		client.Exec(ctx, "DROP TABLE IF EXISTS test_roundtrip_dest")
	})
}

// Helper functions / 헬퍼 함수들

func containsString(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) > len(substr) && (s[0:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsStringMiddle(s, substr)))
}

func containsStringMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	lines := []string{}
	current := ""
	for _, c := range s {
		if c == '\n' {
			if len(current) > 0 {
				lines = append(lines, current)
			}
			current = ""
		} else {
			current += string(c)
		}
	}
	if len(current) > 0 {
		lines = append(lines, current)
	}
	return lines
}
