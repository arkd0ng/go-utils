# Test Improvement Roadmap / 테스트 개선 로드맵

**Version / 버전**: v1.14.x  
**Created / 생성일**: 2025-10-20  
**Status / 상태**: In Progress / 진행 중  
**Reference / 참조**: [CODE_TEST_MAKE_GUIDE.md](CODE_TEST_MAKE_GUIDE.md)

---

## Overview / 개요

This document outlines the comprehensive test improvement plan for go-utils v1.14.x.  
이 문서는 go-utils v1.14.x의 포괄적인 테스트 개선 계획을 설명합니다.

**Primary Goal / 주요 목표**: Achieve 90%+ test coverage for all packages with comprehensive test scenarios  
**주요 목표**: 포괄적인 테스트 시나리오로 모든 패키지의 90% 이상 테스트 커버리지 달성

---

## Current Coverage Status / 현재 커버리지 현황

| Package | Current Coverage | Target Coverage | Priority | Status |
|---------|-----------------|-----------------|----------|---------|
| database/mysql | 1.3% | 85%+ | 🔴 Critical | Pending |
| database/redis | 0% | 80%+ | 🔴 Critical | Pending |
| fileutil | 55.2% | 90%+ | 🟠 High | Pending |
| httputil | 61.2% | 90%+ | 🟠 High | Pending |
| timeutil | 62.0% | 90%+ | 🟠 High | Pending |
| random | 86.0% | 95%+ | 🟡 Medium | Pending |
| stringutil | 89.2% | 95%+ | 🟡 Medium | Pending |
| websvrutil | 89.5% | 95%+ | 🟡 Medium | Pending |
| errorutil | 99.3% | 100% | 🟢 Low | Pending |
| sliceutil | 100% | 100% | ✅ Complete | Complete |
| validation | 100% | 100% | ✅ Complete | Complete |
| maputil | ~95% | 98%+ | 🟡 Medium | Pending |
| logging | TBD | 90%+ | 🟡 Medium | Pending |

---

## Test Improvement Tasks / 테스트 개선 작업

### Phase 1: Critical Priority Packages (v1.14.003 - v1.14.006)

#### 🔴 Task 1.1: database/mysql Package (v1.14.003) - ⏳ **IN PROGRESS**
**Current Coverage**: 1.3% → 16.2% → 21.4% → 26.4% → 30.5% → **35.7%** → **Target**: 100%  
**Priority**: Critical / 최우선  
**Progress**: 89 integration tests added (CRUD + Transactions + Insert/Update/Delete + Upsert + Query Builder + Batch) / 89개 통합 테스트 추가됨

**v1.14.003 Completion Status / 완료 상태**:
- ✅ **DONE**: CRUD operations (SelectAll, SelectOne, SelectColumn, SelectColumns, Count, Exists) - 19 subtests
- ✅ **DONE**: Transaction management (Begin, Commit, Rollback, concurrent transactions, isolation) - 8 subtests
- ✅ **DONE**: Edge case testing (nil values, empty strings, duplicates, errors) - included in all tests
- ✅ **DONE**: Insert/Update/Delete operations (InsertContext, UpdateContext, DeleteContext) - 21 subtests
- ✅ **DONE**: Upsert operations (Upsert, UpsertBatch, Replace) - 14 subtests
- ✅ **DONE**: Query Builder integration (Select, Where, Join, GroupBy, Having, OrderBy, Limit, Offset) - 16 subtests
- ✅ **DONE**: Batch operations (BatchInsert, BatchUpdate, BatchDelete, BatchSelectByIDs) - 11 subtests
- ⏳ **TODO**: Schema inspection (GetTables, GetColumns, GetIndexes, TableExists, etc.)
- ⏳ **TODO**: Migration operations (CreateTable, AlterTable, DropTable, AddColumn, etc.)
- ⏳ **TODO**: Pagination (Paginate, PaginateQuery, GetPage, etc.)
- ⏳ **TODO**: Connection management (Ping, Stats, health checks)
- ⏳ **TODO**: Metrics (GetPoolMetrics, GetQueryStats)
- ⏳ **TODO**: Export/Import (ExportTableToCSV, ImportFromCSV)
- ⏳ **TODO**: Configuration options (With* functions)
- ⏳ **TODO**: Soft delete operations
- ⏳ **TODO**: Error handling & retry mechanisms

**Test Files Created / 생성된 테스트 파일**:
1. `crud_integration_test.go` (12K, 19 subtests) - ✅ PASSING
2. `transaction_integration_test.go` (13K, 8 subtests) - ✅ PASSING
3. `insert_update_delete_integration_test.go` (17K, 21 subtests) - ✅ PASSING
4. `upsert_integration_test.go` (15K, 14 subtests) - ✅ PASSING
5. `builder_integration_test.go` (12K, 16 subtests) - ✅ PASSING
6. `batch_integration_test.go` (11K, 11 subtests) - ✅ PASSING

**Coverage Achievements / 커버리지 달성**:
- BatchInsert: 86.1%
- BatchUpdate: 87.5%
- BatchDelete: 82.6%
- BatchSelectByIDs: 77.8%
- InsertContext: 92.9%
- UpdateContext: 93.5%
- DeleteContext: 92.0%
- Upsert: 94.4%
- UpsertBatch: 83.7%
- Replace: 86.2%
- All Query Builder methods: 80-100% (except RightJoin: 0%)
- Transaction(): 60%, Begin(): 70%, Tx methods: 66-100%

**Problem Analysis / 문제 분석**:
- ~~`transaction.go`: All CRUD methods at 0% coverage~~ → ✅ Now 60%+ (Transaction helper tested)
- ~~`types.go`: Query/QueryRow/Exec/Commit/Rollback interfaces at 0%~~  → ✅ Now 66-100% (Tx methods tested)
- ~~`upsert.go`: Upsert/UpsertBatch/Replace functions at 0%~~ → ✅ Now 83-94% (all upsert functions tested)
- ~~`batch.go`: All batch functions at 0%~~ → ✅ Now 77-87% (all batch functions tested)
- ~~Only basic connection/config tests exist~~ → ✅ Now comprehensive integration tests with testcontainers
- Schema inspection functions still at 0% ⏳ **NEXT PRIORITY**
- Migration operations still at 0% ⏳
- Pagination functions still at 0% ⏳

**Required Test Coverage / 필요 테스트 커버리지**:

1. **Connection & Configuration Tests** (10%) - ✅ **80% DONE (v1.14.003)**
   - [x] Connection pool limits (MaxOpenConns, MaxIdleConns) ✅
   - [x] Connection timeout scenarios ✅
   - [x] DSN parsing and validation ✅
   - [ ] SSL/TLS connection options ⏳
   - [ ] Connection retry mechanism ⏳
   - [ ] Ping and health check ⏳

2. **Basic CRUD Operations** (25%) - ✅ **100% DONE (v1.14.003)**
   - [x] Insert single record ✅
   - [x] Insert with auto-increment ID ✅
   - [x] InsertContext with timeout/cancellation ✅
   - [x] Update single/multiple records ✅
   - [x] UpdateContext with conditions ✅
   - [x] Delete with WHERE clause ✅
   - [x] DeleteContext operations ✅
   - [x] Batch insert operations ✅

3. **Select Operations** (20%) - ✅ **100% DONE (v1.14.003)**
   - [x] SelectAll with various conditions ✅
   - [x] SelectOne with exact match ✅
   - [x] SelectColumn single column extraction ✅
   - [x] SelectColumns multiple columns ✅
   - [x] Complex WHERE clauses (AND, OR, IN, LIKE) ✅
   - [x] JOIN operations (INNER, LEFT) ✅
   - [x] ORDER BY and LIMIT ✅
   - [x] OFFSET and pagination basics ✅

4. **Transaction Management** (15%) - ✅ **100% DONE (v1.14.003)**
   - [x] Begin transaction ✅
   - [x] Commit successful transaction ✅
   - [x] Rollback on error ✅
   - [x] Nested transactions (savepoints) - via Transaction() helper ✅
   - [x] Transaction timeout ✅
   - [x] Concurrent transaction handling (10 goroutines with row locking) ✅

5. **Upsert Operations** (10%) - ✅ **100% DONE (v1.14.003)**
   - [x] Upsert single record (INSERT ... ON DUPLICATE KEY UPDATE) ✅
   - [x] UpsertBatch multiple records ✅
   - [x] Replace operation ✅
   - [x] Conflict resolution strategies ✅

6. **Edge Cases & Error Handling** (10%) - ✅ **100% DONE (v1.14.003)**
   - [x] Nil/empty input parameters ✅
   - [x] SQL syntax errors ✅
   - [x] Constraint violations (UNIQUE, FOREIGN KEY) ✅
   - [x] Context cancellation/timeout ✅
   - [x] Empty batch operations ✅
   - [x] Invalid column names/table names ✅
   - [x] Type mismatch errors ✅

7. **Advanced Features** (10%) - ✅ **70% DONE (v1.14.003)**
   - [x] Batch operations (BatchInsert, BatchUpdate, BatchDelete, BatchSelectByIDs) ✅
   - [x] Exists() check ✅
   - [x] Count() operations ✅
   - [x] ExecuteInTransaction helper (Transaction()) ✅
   - [x] Query builder integration (Select, Where, Join, GroupBy, Having, OrderBy, Limit, Offset) ✅
   - [ ] Prepared statements ⏳
   - [ ] Schema inspection (GetTables, GetColumns, GetIndexes) ⏳
   - [ ] Migration operations (CreateTable, AlterTable, DropTable) ⏳
   - [ ] Pagination helpers (Paginate, PaginateQuery) ⏳
   - [ ] Metrics and monitoring (GetPoolMetrics, GetQueryStats) ⏳

**Implementation Strategy / 구현 전략**:
```go
// Use testcontainers for real MySQL integration tests
// testcontainers를 사용한 실제 MySQL 통합 테스트

import (
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func setupTestDatabase(t *testing.T) *Client {
    ctx := context.Background()
    
    req := testcontainers.ContainerRequest{
        Image:        "mysql:8.0",
        ExposedPorts: []string{"3306/tcp"},
        Env: map[string]string{
            "MYSQL_ROOT_PASSWORD": "testpass",
            "MYSQL_DATABASE":      "testdb",
        },
        WaitingFor: wait.ForLog("ready for connections"),
    }
    
    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    require.NoError(t, err)
    t.Cleanup(func() { container.Terminate(ctx) })
    
    // Get connection details and create client
    // 연결 정보 가져오고 클라이언트 생성
}
```

**Test File Structure / 테스트 파일 구조**:
```
database/mysql/
├── client_test.go          # Existing basic tests
├── connection_test.go      # New: Connection & config tests
├── crud_test.go           # New: Basic CRUD operations
├── select_test.go         # New: Select operations
├── transaction_test.go    # New: Transaction tests
├── upsert_test.go         # New: Upsert operations
├── edge_cases_test.go     # New: Error handling & edge cases
├── integration_test.go    # New: Full integration scenarios
└── testhelper_test.go     # New: Test utilities
```

**Deliverables / 산출물**:
- [ ] Complete test coverage for all public methods
- [ ] Integration tests with real MySQL container
- [ ] Benchmark tests for performance-critical operations
- [ ] Updated package README with test examples
- [ ] Coverage report: 85%+ achieved

---

#### 🔴 Task 1.2: database/redis Package (v1.14.004)
**Current Coverage**: 0% → **Target**: 80%+  
**Priority**: Critical / 최우선

**Problem Analysis / 문제 분석**:
- No test files exist for Redis package
- All Redis operations untested
- Connection pooling, retry logic, error handling untested

**Required Test Coverage / 필요 테스트 커버리지**:

1. **Connection & Configuration** (15%)
   - [ ] Redis connection with password
   - [ ] Connection pool configuration
   - [ ] Connection timeout
   - [ ] Ping and health check
   - [ ] Reconnection on failure
   - [ ] Sentinel/Cluster mode setup

2. **Basic Key-Value Operations** (25%)
   - [ ] SET/GET operations
   - [ ] SETEX with expiration
   - [ ] SETNX (set if not exists)
   - [ ] DEL delete keys
   - [ ] EXISTS check
   - [ ] EXPIRE/TTL operations
   - [ ] Multiple key operations (MGET, MSET)

3. **Data Structure Operations** (25%)
   - [ ] Lists: LPUSH, RPUSH, LPOP, RPOP, LRANGE
   - [ ] Sets: SADD, SREM, SMEMBERS, SISMEMBER
   - [ ] Sorted Sets: ZADD, ZREM, ZRANGE, ZRANK
   - [ ] Hashes: HSET, HGET, HGETALL, HDEL
   - [ ] HyperLogLog: PFADD, PFCOUNT
   - [ ] Bitmaps: SETBIT, GETBIT

4. **Advanced Features** (15%)
   - [ ] Pipeline operations
   - [ ] Transaction (MULTI/EXEC)
   - [ ] Pub/Sub messaging
   - [ ] Lua script execution
   - [ ] Scan operations

5. **Edge Cases & Error Handling** (10%)
   - [ ] Nil key operations
   - [ ] Empty string values
   - [ ] Very large values (>512MB)
   - [ ] Connection timeout scenarios
   - [ ] Authentication failures
   - [ ] Invalid commands
   - [ ] Memory limit scenarios

6. **Performance & Concurrent Access** (10%)
   - [ ] Concurrent read/write operations
   - [ ] Connection pool stress test
   - [ ] Benchmark for common operations
   - [ ] Memory usage monitoring

**Implementation Strategy / 구현 전략**:
```go
// Option 1: Use miniredis for unit tests
import "github.com/alicebob/miniredis/v2"

func setupMiniredis(t *testing.T) *Client {
    mr := miniredis.RunT(t)
    client, err := New(WithAddr(mr.Addr()))
    require.NoError(t, err)
    t.Cleanup(func() { mr.Close() })
    return client
}

// Option 2: Use testcontainers for integration tests
func setupRedisContainer(t *testing.T) *Client {
    ctx := context.Background()
    req := testcontainers.ContainerRequest{
        Image:        "redis:7-alpine",
        ExposedPorts: []string{"6379/tcp"},
        WaitingFor:   wait.ForLog("Ready to accept connections"),
    }
    // ... container setup
}
```

**Test File Structure / 테스트 파일 구조**:
```
database/redis/
├── client_test.go         # New: Connection & config tests
├── keyvalue_test.go       # New: Basic key-value operations
├── datastructure_test.go  # New: Lists, sets, hashes, etc.
├── advanced_test.go       # New: Pipeline, transactions, pub/sub
├── edge_cases_test.go     # New: Error handling
├── benchmark_test.go      # New: Performance benchmarks
└── testhelper_test.go     # New: Test utilities
```

**Deliverables / 산출물**:
- [ ] Complete test suite with miniredis and testcontainers
- [ ] Coverage for all Redis data structures
- [ ] Concurrent access tests
- [ ] Benchmark tests
- [ ] Coverage report: 80%+ achieved

---

#### 🟠 Task 1.3: fileutil Package (v1.14.005)
**Current Coverage**: 55.2% → **Target**: 90%+  
**Priority**: High / 높음

**Problem Analysis / 문제 분석**:
- `write.go`: AppendBytes(0%), CreateFile(0%), NewWriter(0%)
- Missing edge cases for file permissions
- Large file handling not tested
- Temp file cleanup scenarios missing

**Required Test Coverage / 필요 테스트 커버리지**:

1. **Write Operations** (20%)
   - [ ] WriteFile with various content types
   - [ ] WriteString with unicode
   - [ ] WriteLines array of strings
   - [ ] WriteJSON with complex structures
   - [ ] WriteYAML formatting
   - [ ] WriteCSV with headers
   - [ ] WriteAtomic for concurrent writes
   - [ ] AppendFile existing file
   - [ ] AppendString to file
   - [ ] AppendLines multiple lines
   - [ ] AppendBytes binary data (NEW - 0%)
   - [ ] CreateFile with permissions (NEW - 0%)
   - [ ] NewWriter buffered writer (NEW - 0%)

2. **Read Operations** (15%)
   - [ ] ReadFile various encodings
   - [ ] ReadLines with line breaks
   - [ ] ReadJSON parsing
   - [ ] ReadYAML parsing
   - [ ] ReadCSV with custom delimiter
   - [ ] ReadBytes binary files
   - [ ] ReadChunk partial file reading

3. **File Information & Path** (15%)
   - [ ] Exists file/directory check
   - [ ] IsFile vs IsDir
   - [ ] Size calculation
   - [ ] ModTime timestamp
   - [ ] AbsolutePath resolution
   - [ ] JoinPath cross-platform
   - [ ] ExtensionName extraction

4. **Directory Operations** (15%)
   - [ ] CreateDir with parents
   - [ ] ListFiles in directory
   - [ ] WalkDir recursive traversal
   - [ ] RemoveDir with contents
   - [ ] EmptyDir cleanup

5. **Copy & Move Operations** (10%)
   - [ ] CopyFile preserve permissions
   - [ ] CopyDir recursive copy
   - [ ] MoveFile rename
   - [ ] MoveDir relocate

6. **Hash & Checksum** (10%)
   - [ ] MD5Hash calculation
   - [ ] SHA256Hash
   - [ ] VerifyChecksum

7. **Edge Cases & Error Handling** (15%)
   - [ ] Permission denied errors
   - [ ] Disk full scenarios
   - [ ] Non-existent file operations
   - [ ] Symlink handling
   - [ ] Very long file paths (>260 chars on Windows)
   - [ ] Special characters in filenames
   - [ ] Large files (>1GB)
   - [ ] Empty file operations
   - [ ] Concurrent file access
   - [ ] Temp file cleanup on panic

**Implementation Strategy / 구현 전략**:
```go
// Use t.TempDir() for isolated test environments
func TestWriteOperations(t *testing.T) {
    tmpDir := t.TempDir() // Auto-cleanup on test end
    
    tests := []struct {
        name    string
        content string
        wantErr bool
    }{
        {"normal write", "Hello World", false},
        {"unicode", "안녕하세요 🎉", false},
        {"large file", strings.Repeat("x", 10*1024*1024), false},
        {"empty content", "", false},
    }
    // ... test implementation
}

// Test file permissions
func TestFilePermissions(t *testing.T) {
    if runtime.GOOS == "windows" {
        t.Skip("skipping permission test on Windows")
    }
    
    tmpDir := t.TempDir()
    readOnlyDir := filepath.Join(tmpDir, "readonly")
    os.Mkdir(readOnlyDir, 0444) // Read-only
    
    err := WriteFile(filepath.Join(readOnlyDir, "test.txt"), "data")
    if err == nil {
        t.Error("expected permission error")
    }
}
```

**Test File Structure / 테스트 파일 구조**:
```
fileutil/
├── fileutil_test.go       # Existing general tests
├── write_test.go          # New: Comprehensive write tests
├── read_test.go           # Enhanced: More edge cases
├── path_test.go           # Enhanced: Cross-platform paths
├── dir_test.go            # Enhanced: Directory operations
├── copy_move_test.go      # New: Copy/move operations
├── hash_test.go           # Enhanced: Hash calculations
├── permissions_test.go    # New: Permission handling
├── large_file_test.go     # New: Large file scenarios
└── benchmark_test.go      # New: I/O performance tests
```

**Deliverables / 산출물**:
- [ ] 0% coverage functions fully tested
- [ ] Cross-platform compatibility tests
- [ ] Large file handling tests
- [ ] Permission error scenarios
- [ ] Coverage report: 90%+ achieved

---

#### 🟠 Task 1.4: httputil Package (v1.14.006)
**Current Coverage**: 61.2% → **Target**: 90%+  
**Priority**: High / 높음

**Problem Analysis / 문제 분석**:
- `simple.go`: DoRawContext at 0%
- `url.go`: String/ParseURL/GetQueryParam/GetAllQueryParams/RemoveQueryParam/GetPath all at 0%
- Missing timeout/retry edge cases
- HTTP error status code handling incomplete

**Required Test Coverage / 필요 테스트 커버리지**:

1. **Simple HTTP Operations** (20%)
   - [ ] Get simple request
   - [ ] Post with JSON body
   - [ ] Put/Patch operations
   - [ ] Delete requests
   - [ ] DoRaw custom request (NEW - 0%)
   - [ ] DoRawContext with timeout (NEW - 0%)
   - [ ] Custom headers
   - [ ] Query parameters

2. **URL Building & Parsing** (25%)
   - [ ] NewURL builder
   - [ ] Path append
   - [ ] Param add single query param
   - [ ] Params add multiple params
   - [ ] ParamIf conditional param
   - [ ] Build final URL
   - [ ] String URL representation (NEW - 0%)
   - [ ] JoinURL combine paths
   - [ ] AddQueryParams to existing URL
   - [ ] ParseURL from string (NEW - 0%)
   - [ ] GetQueryParam extract param (NEW - 0%)
   - [ ] GetAllQueryParams extract all (NEW - 0%)
   - [ ] RemoveQueryParam delete param (NEW - 0%)
   - [ ] IsAbsoluteURL validation
   - [ ] NormalizeURL formatting
   - [ ] GetDomain extraction
   - [ ] GetScheme extraction
   - [ ] GetPath extraction (NEW - 0%)

3. **Client Configuration** (10%)
   - [ ] WithTimeout option
   - [ ] WithRetry option
   - [ ] WithHeaders option
   - [ ] WithBaseURL option
   - [ ] WithUserAgent option
   - [ ] WithProxy option

4. **Response Handling** (15%)
   - [ ] JSON response parsing
   - [ ] XML response parsing
   - [ ] Plain text response
   - [ ] Binary response
   - [ ] Error response handling
   - [ ] Status code checking

5. **File Operations** (10%)
   - [ ] UploadFile multipart form
   - [ ] DownloadFile to disk
   - [ ] Upload with progress
   - [ ] Download with resume

6. **Cookie & Form Handling** (10%)
   - [ ] SetCookie in request
   - [ ] GetCookie from response
   - [ ] Form POST data
   - [ ] Multipart form data

7. **Edge Cases & Error Handling** (10%)
   - [ ] Connection timeout
   - [ ] Read timeout
   - [ ] Retry on failure
   - [ ] Max retry exceeded
   - [ ] Invalid URL format
   - [ ] DNS resolution failure
   - [ ] SSL certificate errors
   - [ ] Redirect handling (301, 302, 307, 308)
   - [ ] 4xx client errors
   - [ ] 5xx server errors
   - [ ] Network unreachable
   - [ ] Concurrent requests

**Implementation Strategy / 구현 전략**:
```go
// Use httptest for mock HTTP server
import "net/http/httptest"

func TestHTTPOperations(t *testing.T) {
    // Create test server
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        switch r.URL.Path {
        case "/success":
            w.WriteHeader(http.StatusOK)
            json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
        case "/error":
            w.WriteHeader(http.StatusInternalServerError)
        case "/timeout":
            time.Sleep(5 * time.Second) // Simulate slow response
        }
    }))
    defer server.Close()
    
    // Test against mock server
    client := NewClient()
    resp, err := client.Get(server.URL + "/success")
    // ... assertions
}

// Test URL parsing edge cases
func TestURLParsing(t *testing.T) {
    tests := []struct {
        name    string
        url     string
        wantErr bool
    }{
        {"valid http", "http://example.com", false},
        {"valid https", "https://example.com:8080/path", false},
        {"with query", "http://example.com?key=value", false},
        {"invalid scheme", "ftp://example.com", true},
        {"malformed", "http://[invalid", true},
        {"empty", "", true},
    }
    // ... test implementation
}
```

**Test File Structure / 테스트 파일 구조**:
```
httputil/
├── httputil_test.go       # Existing general tests
├── simple_test.go         # Enhanced: All simple operations
├── url_test.go            # Enhanced: Complete URL handling
├── client_test.go         # Enhanced: Client configuration
├── response_test.go       # Enhanced: Response parsing
├── file_test.go           # Enhanced: File upload/download
├── cookie_test.go         # Existing cookie tests
├── form_test.go           # Enhanced: Form handling
├── timeout_test.go        # New: Timeout scenarios
├── retry_test.go          # New: Retry logic
├── error_test.go          # New: Error handling
└── benchmark_test.go      # New: HTTP performance tests
```

**Deliverables / 산출물**:
- [ ] All 0% coverage functions tested
- [ ] Mock HTTP server tests
- [ ] Timeout and retry scenarios
- [ ] URL parsing edge cases
- [ ] Coverage report: 90%+ achieved

---

### Phase 2: Medium Priority Packages (v1.14.007 - v1.14.012)

#### 🟠 Task 2.1: timeutil Package (v1.14.007)
**Current Coverage**: 62.0% → **Target**: 90%+

**Required Test Coverage**:
1. **Timezone Operations** (20%)
   - [ ] NowInTimezone conversion (NEW - 0%)
   - [ ] ConvertTimezone between zones
   - [ ] KST timezone operations
   - [ ] UTC conversion
   - [ ] DST (Daylight Saving Time) handling
   - [ ] Invalid timezone handling

2. **Format & Parse** (20%)
   - [ ] Format with custom layout
   - [ ] Parse various formats
   - [ ] ParseWithTimezone
   - [ ] RFC3339 format
   - [ ] Custom format layouts
   - [ ] Invalid format errors
   - [ ] Locale-specific formatting

3. **Date Calculations** (20%)
   - [ ] Add/Sub duration
   - [ ] AddDays/AddMonths/AddYears
   - [ ] Difference between dates
   - [ ] Business days calculation
   - [ ] Weekend check
   - [ ] Holiday handling

4. **Range & Boundaries** (15%)
   - [ ] StartOfDay/EndOfDay
   - [ ] StartOfWeek/EndOfWeek
   - [ ] StartOfMonth/EndOfMonth
   - [ ] StartOfYear/EndOfYear
   - [ ] WeekOfYear calculation
   - [ ] WeekOfMonth calculation
   - [ ] DaysInMonth leap year handling
   - [ ] DaysInYear calculation

5. **Unix Timestamp** (10%)
   - [ ] Now/NowMilli/NowMicro/NowNano
   - [ ] FromUnix/FromUnixMilli/FromUnixMicro/FromUnixNano
   - [ ] ToUnix/ToUnixMilli/ToUnixMicro/ToUnixNano
   - [ ] Negative timestamps

6. **Comparison** (10%)
   - [ ] IsBefore/IsAfter
   - [ ] IsBetween range check
   - [ ] IsSameDay comparison
   - [ ] IsWeekend check
   - [ ] IsLeapYear validation

7. **Edge Cases** (5%)
   - [ ] Zero time value
   - [ ] Leap year boundary (Feb 29)
   - [ ] Month end boundaries (28, 30, 31 days)
   - [ ] Year 2000/2100 leap year
   - [ ] Negative year values
   - [ ] Time mock for testing

**Implementation Strategy**:
```go
// Mock current time for deterministic tests
var timeNow = time.Now

func TestWithMockedTime(t *testing.T) {
    // Mock time to fixed value
    fixedTime := time.Date(2024, 10, 20, 15, 30, 0, 0, time.UTC)
    oldTimeNow := timeNow
    timeNow = func() time.Time { return fixedTime }
    defer func() { timeNow = oldTimeNow }()
    
    // Now tests are deterministic
    result := Now()
    if result != fixedTime.Unix() {
        t.Errorf("expected %d, got %d", fixedTime.Unix(), result)
    }
}

// Test DST transitions
func TestDSTTransition(t *testing.T) {
    loc, _ := time.LoadLocation("America/New_York")
    
    // Spring forward: 2024-03-10 02:00 -> 03:00
    beforeDST := time.Date(2024, 3, 10, 1, 30, 0, 0, loc)
    afterDST := time.Date(2024, 3, 10, 3, 30, 0, 0, loc)
    
    diff := afterDST.Sub(beforeDST)
    expected := 1 * time.Hour // Lost 1 hour
    if diff != expected {
        t.Errorf("DST transition incorrect: got %v, want %v", diff, expected)
    }
}
```

**Deliverables**:
- [ ] NowInTimezone fully tested
- [ ] DST handling verified
- [ ] Leap year edge cases covered
- [ ] Time mocking for tests
- [ ] Coverage: 90%+

---

#### 🟡 Task 2.2: stringutil Package (v1.14.008)
**Current Coverage**: 89.2% → **Target**: 95%+

**Required Test Coverage**:
1. **Unicode & Multibyte** (15%)
   - [ ] CJK characters (中文, 日本語, 한글)
   - [ ] Emoji handling (🎉, 👍, 🌟)
   - [ ] RTL languages (Arabic, Hebrew)
   - [ ] Combining characters
   - [ ] Zero-width characters
   - [ ] Surrogate pairs

2. **Large String Operations** (10%)
   - [ ] 1MB+ string processing
   - [ ] 10MB+ string operations
   - [ ] Memory efficiency validation
   - [ ] Performance benchmarks

3. **Regex & Pattern Matching** (15%)
   - [ ] Complex regex patterns
   - [ ] Greedy vs non-greedy matching
   - [ ] Capture groups
   - [ ] Invalid regex handling
   - [ ] Performance with large input

4. **Edge Cases** (10%)
   - [ ] Empty string operations
   - [ ] Single character strings
   - [ ] Very long strings (1M+ chars)
   - [ ] Null bytes in string
   - [ ] Control characters
   - [ ] Whitespace-only strings

5. **Fuzz Testing** (5%)
   - [ ] FuzzReverse
   - [ ] FuzzTruncate
   - [ ] FuzzSplit
   - [ ] FuzzRegex

**Implementation**:
```go
func FuzzReverse(f *testing.F) {
    f.Add("Hello")
    f.Add("안녕하세요")
    f.Add("🎉🎊🎈")
    
    f.Fuzz(func(t *testing.T, input string) {
        result := Reverse(input)
        doubleReverse := Reverse(result)
        
        if input != doubleReverse {
            t.Errorf("Reverse(Reverse(%q)) != %q", input, input)
        }
    })
}
```

**Deliverables**:
- [ ] Fuzz tests for key functions
- [ ] Unicode edge cases
- [ ] Performance benchmarks
- [ ] Coverage: 95%+

---

#### 🟡 Task 2.3: random Package (v1.14.009)
**Current Coverage**: 86.0% → **Target**: 95%+

**Required Test Coverage**:
1. **Distribution Testing** (20%)
   - [ ] Character distribution uniformity
   - [ ] Number distribution validation
   - [ ] Statistical tests (Chi-square)
   - [ ] Entropy calculation

2. **Concurrency Safety** (15%)
   - [ ] Concurrent generation (100 goroutines)
   - [ ] Race condition detection
   - [ ] Thread-safe validation

3. **Special Character Sets** (15%)
   - [ ] Unicode character generation
   - [ ] Custom character sets
   - [ ] Special symbols
   - [ ] Mixed character sets

4. **Edge Cases** (10%)
   - [ ] Length 0 (should error or return empty)
   - [ ] Length 1
   - [ ] Very large length (1M+)
   - [ ] Negative length
   - [ ] Max int length

5. **Reproducibility** (10%)
   - [ ] Seeded random for testing
   - [ ] Same seed = same output
   - [ ] Different seed = different output

**Implementation**:
```go
// Test distribution uniformity
func TestAlnumDistribution(t *testing.T) {
    const samples = 100000
    const length = 1
    charCount := make(map[rune]int)
    
    for i := 0; i < samples; i++ {
        s, _ := GenString.Alnum(length)
        charCount[rune(s[0])]++
    }
    
    // Expected: ~62 alphanumeric chars (a-z, A-Z, 0-9)
    // Each should appear ~1613 times (100000/62)
    // Allow 20% deviation
    expected := samples / 62
    tolerance := expected * 20 / 100
    
    for char, count := range charCount {
        if abs(count-expected) > tolerance {
            t.Errorf("char %c: count=%d, expected=%d±%d", 
                char, count, expected, tolerance)
        }
    }
}

// Test concurrent access
func TestConcurrentGeneration(t *testing.T) {
    const goroutines = 100
    const iterations = 1000
    
    var wg sync.WaitGroup
    results := make(chan string, goroutines*iterations)
    
    for i := 0; i < goroutines; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := 0; j < iterations; j++ {
                s, _ := GenString.Alnum(32)
                results <- s
            }
        }()
    }
    
    wg.Wait()
    close(results)
    
    // Verify uniqueness
    seen := make(map[string]bool)
    for s := range results {
        if seen[s] {
            t.Errorf("duplicate random string: %s", s)
        }
        seen[s] = true
    }
}
```

**Deliverables**:
- [ ] Statistical distribution tests
- [ ] Concurrency tests
- [ ] Edge case coverage
- [ ] Coverage: 95%+

---

#### 🟡 Task 2.4: websvrutil Package (v1.14.010)
**Current Coverage**: 89.5% → **Target**: 95%+

**Required Test Coverage**:
1. **Template Rendering** (10%)
   - [ ] Template not found errors
   - [ ] Template parsing errors
   - [ ] Data binding edge cases
   - [ ] Layout inheritance
   - [ ] Partial templates
   - [ ] Auto-reload during development

2. **Middleware Chain** (15%)
   - [ ] Multiple middleware execution order
   - [ ] Middleware error handling
   - [ ] RequestID middleware
   - [ ] CORS middleware with various origins
   - [ ] JWT validation failures
   - [ ] BasicAuth rejection
   - [ ] Recovery from panic

3. **Session Management** (10%)
   - [ ] Concurrent session access
   - [ ] Session expiration
   - [ ] Session data serialization
   - [ ] Session cleanup
   - [ ] Multiple sessions

4. **File Upload/Download** (10%)
   - [ ] Large file upload (>100MB)
   - [ ] Multiple file upload
   - [ ] Invalid file type rejection
   - [ ] File size limit enforcement
   - [ ] Download with range requests
   - [ ] Download resume

5. **Context Operations** (5%)
   - [ ] Context value storage/retrieval
   - [ ] Context timeout
   - [ ] Context cancellation
   - [ ] Request ID propagation

**Implementation**:
```go
func TestMiddlewareChain(t *testing.T) {
    var executionOrder []string
    
    m1 := func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            executionOrder = append(executionOrder, "m1-before")
            next.ServeHTTP(w, r)
            executionOrder = append(executionOrder, "m1-after")
        })
    }
    
    m2 := func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            executionOrder = append(executionOrder, "m2-before")
            next.ServeHTTP(w, r)
            executionOrder = append(executionOrder, "m2-after")
        })
    }
    
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        executionOrder = append(executionOrder, "handler")
    })
    
    chain := m1(m2(handler))
    
    req := httptest.NewRequest("GET", "/", nil)
    w := httptest.NewRecorder()
    chain.ServeHTTP(w, req)
    
    expected := []string{"m1-before", "m2-before", "handler", "m2-after", "m1-after"}
    if !reflect.DeepEqual(executionOrder, expected) {
        t.Errorf("execution order = %v, want %v", executionOrder, expected)
    }
}
```

**Deliverables**:
- [ ] Middleware chain tests
- [ ] Template edge cases
- [ ] File operations tests
- [ ] Coverage: 95%+

---

#### 🟡 Task 2.5: maputil Package (v1.14.011)
**Current Coverage**: ~95% → **Target**: 98%+

**Required Test Coverage**:
1. **Nested Operations** (10%)
   - [ ] Deep nesting (10+ levels)
   - [ ] Nested nil maps
   - [ ] Mixed type nesting
   - [ ] Circular reference detection

2. **Type Conversion** (10%)
   - [ ] String to int/float conversion failures
   - [ ] Interface{} type assertions
   - [ ] Generic type constraints
   - [ ] Invalid type conversions

3. **Edge Cases** (5%)
   - [ ] Very large maps (1M+ keys)
   - [ ] Empty key strings
   - [ ] Nil value handling
   - [ ] Duplicate key handling

**Deliverables**:
- [ ] Nested map edge cases
- [ ] Type conversion errors
- [ ] Large map performance
- [ ] Coverage: 98%+

---

#### 🟡 Task 2.6: logging Package (v1.14.012)
**Current Coverage**: TBD → **Target**: 90%+

**Required Test Coverage**:
1. **Log Level Filtering** (15%)
   - [ ] DEBUG level
   - [ ] INFO level
   - [ ] WARN level
   - [ ] ERROR level
   - [ ] FATAL level
   - [ ] Level threshold filtering

2. **File Rotation** (15%)
   - [ ] Size-based rotation
   - [ ] Time-based rotation
   - [ ] Max backup files
   - [ ] Compression of old logs
   - [ ] Cleanup of old logs

3. **Output Formatting** (15%)
   - [ ] JSON format
   - [ ] Plain text format
   - [ ] Colorized output
   - [ ] Custom format templates
   - [ ] Timestamp formats

4. **Banner & Config** (10%)
   - [ ] Banner display
   - [ ] Config file loading
   - [ ] Config validation
   - [ ] Default config

5. **Concurrency** (10%)
   - [ ] Concurrent logging (100 goroutines)
   - [ ] File lock handling
   - [ ] Buffer overflow handling

6. **Error Handling** (10%)
   - [ ] File permission errors
   - [ ] Disk full scenarios
   - [ ] Invalid log directory
   - [ ] Failed rotation

**Implementation**:
```go
func TestLogOutput(t *testing.T) {
    var buf bytes.Buffer
    logger := NewLogger(
        WithOutput(&buf),
        WithLevel(DEBUG),
    )
    
    logger.Info("test message")
    
    output := buf.String()
    if !strings.Contains(output, "test message") {
        t.Error("log output missing message")
    }
}

func TestConcurrentLogging(t *testing.T) {
    var buf bytes.Buffer
    logger := NewLogger(WithOutput(&buf))
    
    const goroutines = 100
    const messages = 100
    
    var wg sync.WaitGroup
    for i := 0; i < goroutines; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for j := 0; j < messages; j++ {
                logger.Info(fmt.Sprintf("goroutine %d message %d", id, j))
            }
        }(i)
    }
    
    wg.Wait()
    
    lines := strings.Split(buf.String(), "\n")
    expected := goroutines * messages
    if len(lines)-1 != expected { // -1 for trailing newline
        t.Errorf("expected %d log lines, got %d", expected, len(lines)-1)
    }
}
```

**Deliverables**:
- [ ] File rotation tests
- [ ] Concurrent logging tests
- [ ] Format validation
- [ ] Coverage: 90%+

---

### Phase 3: Infrastructure & Quality (v1.14.013 - v1.14.016)

#### 🔧 Task 3.1: Test Helper Package (v1.14.013)
**Target**: Create `internal/testhelper` package

**Required Utilities / 필요 유틸리티**:

1. **Assertion Helpers**
   ```go
   package testhelper
   
   func AssertEqual(t *testing.T, got, want interface{})
   func AssertNotEqual(t *testing.T, got, want interface{})
   func AssertTrue(t *testing.T, condition bool, msg string)
   func AssertFalse(t *testing.T, condition bool, msg string)
   func AssertNil(t *testing.T, value interface{})
   func AssertNotNil(t *testing.T, value interface{})
   func AssertError(t *testing.T, err error, msg string)
   func AssertNoError(t *testing.T, err error)
   func AssertPanic(t *testing.T, f func())
   func AssertNoPanic(t *testing.T, f func())
   ```

2. **File System Helpers**
   ```go
   func CreateTempFile(t *testing.T, content string) string
   func CreateTempDir(t *testing.T) string
   func WriteTestFile(t *testing.T, path, content string)
   func ReadTestFile(t *testing.T, path string) string
   ```

3. **Database Helpers**
   ```go
   func SetupMySQLContainer(t *testing.T) *mysql.Client
   func SetupRedisContainer(t *testing.T) *redis.Client
   func CleanupDatabase(t *testing.T, client *mysql.Client, tables []string)
   ```

4. **Time Helpers**
   ```go
   func FixedTime(year, month, day, hour, min, sec int) time.Time
   func MockNow(t *testing.T, fixedTime time.Time) func()
   ```

5. **HTTP Helpers**
   ```go
   func NewTestServer(t *testing.T, handler http.Handler) *httptest.Server
   func NewTestRequest(method, url string, body interface{}) *http.Request
   func GetJSON(t *testing.T, url string, target interface{})
   func PostJSON(t *testing.T, url string, body interface{}) *http.Response
   ```

**Deliverables**:
- [ ] Complete testhelper package
- [ ] Documentation with examples
- [ ] Integration into existing tests
- [ ] Reduced test code duplication

---

#### 🔧 Task 3.2: Integration Test Environment (v1.14.014)
**Target**: Docker-based integration test infrastructure

**Required Infrastructure / 필요 인프라**:

1. **Docker Compose for Tests**
   ```yaml
   # docker-compose.test.yaml
   version: '3.8'
   services:
     mysql:
       image: mysql:8.0
       environment:
         MYSQL_ROOT_PASSWORD: testpass
         MYSQL_DATABASE: testdb
       ports:
         - "3307:3306"
       healthcheck:
         test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
         interval: 5s
         timeout: 3s
         retries: 5
     
     redis:
       image: redis:7-alpine
       ports:
         - "6380:6379"
       healthcheck:
         test: ["CMD", "redis-cli", "ping"]
         interval: 5s
         timeout: 3s
         retries: 5
   ```

2. **Integration Test Scripts**
   ```bash
   #!/bin/bash
   # scripts/run-integration-tests.sh
   
   set -e
   
   echo "Starting test infrastructure..."
   docker-compose -f docker-compose.test.yaml up -d
   
   echo "Waiting for services to be ready..."
   docker-compose -f docker-compose.test.yaml exec -T mysql mysqladmin ping -h localhost
   docker-compose -f docker-compose.test.yaml exec -T redis redis-cli ping
   
   echo "Running integration tests..."
   export MYSQL_DSN="root:testpass@tcp(localhost:3307)/testdb"
   export REDIS_ADDR="localhost:6380"
   go test -tags=integration -v ./...
   
   echo "Cleaning up..."
   docker-compose -f docker-compose.test.yaml down -v
   ```

3. **Build Tags for Integration Tests**
   ```go
   // +build integration
   
   package mysql
   
   import "testing"
   
   func TestIntegrationFullCRUD(t *testing.T) {
       // Only runs with: go test -tags=integration
   }
   ```

**Deliverables**:
- [ ] docker-compose.test.yaml
- [ ] Integration test scripts
- [ ] CI/CD integration
- [ ] Documentation for running tests

---

#### 🔧 Task 3.3: Benchmark Test Suite (v1.14.015)
**Target**: Comprehensive performance benchmarks

**Required Benchmarks / 필요 벤치마크**:

1. **sliceutil Benchmarks**
   ```go
   func BenchmarkFilter(b *testing.B)
   func BenchmarkMap(b *testing.B)
   func BenchmarkReduce(b *testing.B)
   func BenchmarkSort(b *testing.B)
   func BenchmarkUnique(b *testing.B)
   ```

2. **stringutil Benchmarks**
   ```go
   func BenchmarkReverse(b *testing.B)
   func BenchmarkTruncate(b *testing.B)
   func BenchmarkSplit(b *testing.B)
   func BenchmarkRegexMatch(b *testing.B)
   ```

3. **maputil Benchmarks**
   ```go
   func BenchmarkMerge(b *testing.B)
   func BenchmarkTransform(b *testing.B)
   func BenchmarkFilter(b *testing.B)
   func BenchmarkDeepCopy(b *testing.B)
   ```

4. **fileutil Benchmarks**
   ```go
   func BenchmarkWriteFile(b *testing.B)
   func BenchmarkReadFile(b *testing.B)
   func BenchmarkCopyFile(b *testing.B)
   func BenchmarkHash(b *testing.B)
   ```

5. **Benchmark Regression Detection**
   ```bash
   # Save baseline
   go test -bench=. -benchmem ./... > baseline.txt
   
   # Compare after changes
   go test -bench=. -benchmem ./... > new.txt
   benchstat baseline.txt new.txt
   ```

**Deliverables**:
- [ ] Benchmarks for all performance-critical functions
- [ ] Baseline performance metrics documented
- [ ] Regression detection in CI/CD
- [ ] Performance optimization guide

---

#### 🔧 Task 3.4: CI/CD Enhancement (v1.14.016)
**Target**: Automated testing and quality gates

**Required CI/CD Improvements / 필요 CI/CD 개선**:

1. **GitHub Actions Workflow**
   ```yaml
   # .github/workflows/test.yml
   name: Test & Coverage
   
   on:
     push:
       branches: [main, develop]
     pull_request:
       branches: [main, develop]
   
   jobs:
     test:
       runs-on: ubuntu-latest
       
       services:
         mysql:
           image: mysql:8.0
           env:
             MYSQL_ROOT_PASSWORD: testpass
             MYSQL_DATABASE: testdb
           ports:
             - 3306:3306
           options: >-
             --health-cmd="mysqladmin ping"
             --health-interval=10s
             --health-timeout=5s
             --health-retries=3
         
         redis:
           image: redis:7-alpine
           ports:
             - 6379:6379
           options: >-
             --health-cmd="redis-cli ping"
             --health-interval=10s
             --health-timeout=5s
             --health-retries=3
       
       steps:
         - uses: actions/checkout@v4
         
         - name: Set up Go
           uses: actions/setup-go@v5
           with:
             go-version: '1.24'
         
         - name: Run tests
           run: go test -v -race -coverprofile=coverage.out ./...
           env:
             MYSQL_DSN: root:testpass@tcp(localhost:3306)/testdb
             REDIS_ADDR: localhost:6379
         
         - name: Check coverage
           run: |
             go tool cover -func=coverage.out | tee coverage.txt
             TOTAL=$(grep total coverage.txt | awk '{print $3}' | sed 's/%//')
             echo "Total coverage: $TOTAL%"
             if (( $(echo "$TOTAL < 90" | bc -l) )); then
               echo "❌ Coverage $TOTAL% is below 90% threshold"
               exit 1
             fi
             echo "✅ Coverage $TOTAL% meets threshold"
         
         - name: Upload coverage
           uses: codecov/codecov-action@v4
           with:
             files: ./coverage.out
             flags: unittests
         
         - name: Run benchmarks
           run: go test -bench=. -benchmem ./... | tee benchmark.txt
         
         - name: Comment PR
           if: github.event_name == 'pull_request'
           uses: actions/github-script@v7
           with:
             script: |
               const fs = require('fs');
               const coverage = fs.readFileSync('coverage.txt', 'utf8');
               const benchmark = fs.readFileSync('benchmark.txt', 'utf8');
               
               const body = `## Test Results\n\n### Coverage\n\`\`\`\n${coverage}\n\`\`\`\n\n### Benchmarks\n\`\`\`\n${benchmark}\n\`\`\``;
               
               github.rest.issues.createComment({
                 issue_number: context.issue.number,
                 owner: context.repo.owner,
                 repo: context.repo.repo,
                 body: body
               });
   ```

2. **Quality Gates**
   - Minimum 90% coverage requirement
   - All tests must pass
   - No race conditions detected
   - Benchmark regression check (±10%)
   - Go vet passes
   - golangci-lint passes

**Deliverables**:
- [ ] Complete GitHub Actions workflow
- [ ] Coverage reporting and commenting
- [ ] Benchmark tracking
- [ ] Quality gate enforcement

---

### Phase 4: Final Validation (v1.14.017)

#### ✅ Task 4.1: Final Coverage Validation (v1.14.017)
**Target**: Verify 90%+ coverage across all packages

**Validation Checklist / 검증 체크리스트**:

1. **Generate Coverage Report**
   ```bash
   # Full coverage analysis
   go test -coverprofile=coverage.out ./...
   go tool cover -func=coverage.out > coverage-report.txt
   go tool cover -html=coverage.out -o coverage.html
   ```

2. **Package-by-Package Verification**
   - [ ] database/mysql: 85%+
   - [ ] database/redis: 80%+
   - [ ] fileutil: 90%+
   - [ ] httputil: 90%+
   - [ ] timeutil: 90%+
   - [ ] random: 95%+
   - [ ] stringutil: 95%+
   - [ ] websvrutil: 95%+
   - [ ] maputil: 98%+
   - [ ] logging: 90%+
   - [ ] errorutil: 100%
   - [ ] sliceutil: 100%
   - [ ] validation: 100%

3. **Documentation Updates**
   - [ ] Update README.md with coverage badges
   - [ ] Update CHANGELOG-v1.14.md with final results
   - [ ] Create TEST_COVERAGE_REPORT.md
   - [ ] Update package READMEs

4. **Final Quality Checks**
   - [ ] All tests passing
   - [ ] No race conditions
   - [ ] Benchmark baselines documented
   - [ ] Integration tests passing
   - [ ] CI/CD pipeline green

**Deliverables**:
- [ ] Comprehensive coverage report
- [ ] Updated documentation
- [ ] v1.14.x milestone completion
- [ ] Git tag: v1.14.017

---

## Workflow for Each Task / 각 작업 워크플로우

### Standard Development Cycle / 표준 개발 주기

```bash
# 1. Version bump in cfg/app.yaml
# v1.14.002 → v1.14.003

# 2. Create/enhance tests
# Write test code following CODE_TEST_MAKE_GUIDE.md

# 3. Run tests
make test
make coverage

# 4. Verify coverage improvement
go test -coverprofile=coverage.out ./[package]
go tool cover -func=coverage.out

# 5. Commit changes
git add .
git commit -m "test: improve [package] coverage to X% (v1.14.XXX)

- Add tests for [functionality]
- Cover edge cases: [list]
- Add integration tests for [feature]
- Benchmark tests for performance
- Coverage: Y% → X%

Refs: #issue-number"

# 6. Update CHANGELOG
# Add entry to docs/CHANGELOG/CHANGELOG-v1.14.md

# 7. Push changes
git push origin main

# 8. Verify CI/CD
# Check GitHub Actions results
```

---

## Success Criteria / 성공 기준

### Package-Level Criteria / 패키지 레벨 기준

For each package to be considered complete:
각 패키지가 완료된 것으로 간주되기 위한 기준:

1. ✅ **Coverage Target Met** / 커버리지 목표 달성
   - Target coverage percentage achieved
   - 목표 커버리지 비율 달성

2. ✅ **All Code Paths Tested** / 모든 코드 경로 테스트
   - Success paths
   - Error paths
   - Edge cases
   - Boundary conditions

3. ✅ **Integration Tests** / 통합 테스트
   - Where applicable (database, HTTP)
   - Real environment testing

4. ✅ **Benchmark Tests** / 벤치마크 테스트
   - Performance-critical functions benchmarked
   - Baseline metrics documented

5. ✅ **Documentation Updated** / 문서 업데이트
   - Test examples in package README
   - Coverage report included

### Project-Level Criteria / 프로젝트 레벨 기준

For v1.14.x to be considered complete:
v1.14.x가 완료된 것으로 간주되기 위한 기준:

1. ✅ **Overall Coverage 90%+** / 전체 커버리지 90% 이상
2. ✅ **All Critical Packages 85%+** / 모든 중요 패키지 85% 이상
3. ✅ **CI/CD Fully Automated** / CI/CD 완전 자동화
4. ✅ **Test Helper Package Created** / 테스트 헬퍼 패키지 생성
5. ✅ **Integration Test Environment** / 통합 테스트 환경
6. ✅ **Benchmark Suite Complete** / 벤치마크 스위트 완성
7. ✅ **Documentation Complete** / 문서 완성

---

## Timeline Estimate / 일정 예상

| Phase | Tasks | Estimated Effort | Target Completion |
|-------|-------|------------------|-------------------|
| Phase 1 | Tasks 1.1-1.4 | 8-12 hours | Week 1-2 |
| Phase 2 | Tasks 2.1-2.6 | 10-15 hours | Week 2-3 |
| Phase 3 | Tasks 3.1-3.4 | 6-8 hours | Week 3-4 |
| Phase 4 | Task 4.1 | 2-3 hours | Week 4 |
| **Total** | **16 tasks** | **26-38 hours** | **4 weeks** |

---

## References / 참조

- [CODE_TEST_MAKE_GUIDE.md](CODE_TEST_MAKE_GUIDE.md) - Comprehensive testing standards
- [DEVELOPMENT_WORKFLOW_GUIDE.md](DEVELOPMENT_WORKFLOW_GUIDE.md) - Development workflow
- [CLAUDE.md](../CLAUDE.md) - Project structure and commands
- [Go Testing Package](https://pkg.go.dev/testing) - Official Go testing docs
- [testcontainers-go](https://github.com/testcontainers/testcontainers-go) - Integration testing
- [go-fuzz](https://github.com/dvyukov/go-fuzz) - Fuzz testing

---

**Document Status / 문서 상태**: Active / 활성  
**Last Updated / 최종 업데이트**: 2025-10-20  
**Next Review / 다음 검토**: After each phase completion / 각 단계 완료 후
