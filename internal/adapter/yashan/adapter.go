package yashan

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// DriverName is the registered name for our YashanDB native driver.
const DriverName = "yashan"

func init() {
	sql.Register(DriverName, &yasDriver{})
}

// yasDriver implements database/sql/driver.Driver.
type yasDriver struct{}

func (d *yasDriver) Open(dsn string) (driver.Conn, error) {
	cfg, err := parseDSN(dsn)
	if err != nil {
		return nil, err
	}
	return openConn(cfg)
}

// connConfig holds parsed DSN parameters.
type connConfig struct {
	server string
	port   int
	uid    string
	pwd    string
}

func parseDSN(dsn string) (*connConfig, error) {
	cfg := &connConfig{}
	pairs := strings.Split(dsn, ";")
	for _, p := range pairs {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		kv := strings.SplitN(p, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		switch strings.ToUpper(key) {
		case "SERVER":
			cfg.server = val
		case "PORT":
			fmt.Sscanf(val, "%d", &cfg.port)
		case "UID":
			cfg.uid = val
		case "PWD":
			cfg.pwd = val
		}
	}
	if cfg.server == "" || cfg.port == 0 || cfg.uid == "" || cfg.pwd == "" {
		return nil, fmt.Errorf("incomplete DSN: need SERVER, PORT, UID, PWD")
	}
	return cfg, nil
}

// --- YashanDB C client API via syscall ---

var (
	yascli     *syscall.DLL
	yascliOnce sync.Once
	yascliErr  error

	procAllocHandle   *syscall.Proc
	procFreeHandle    *syscall.Proc
	procSetEnvAttr    *syscall.Proc
	procSetStmtAttr   *syscall.Proc
	procConnect       *syscall.Proc
	procDisconnect    *syscall.Proc
	procDirectExecute *syscall.Proc
	procPrepare       *syscall.Proc
	procExecute       *syscall.Proc
	procFetch         *syscall.Proc
	procBindColumn    *syscall.Proc
	procGetData       *syscall.Proc
	procColAttribute  *syscall.Proc
	procNumResultCols *syscall.Proc
	procCommit        *syscall.Proc
	procRollback      *syscall.Proc
	procGetDiagRec    *syscall.Proc
	procBindParam     *syscall.Proc
)

func loadYascli() error {
	yascliOnce.Do(func() {
		dllDir := `D:\myproject\YashanRest\local\yasclient\bin`
		currentPath, _ := syscall.Getenv("PATH")
		syscall.Setenv("PATH", dllDir+";"+currentPath)

		paths := []string{
			"yascli.dll",
			"D:\\myproject\\YashanRest\\local\\yasclient\\bin\\yascli.dll",
		}
		for _, p := range paths {
			yascli, yascliErr = syscall.LoadDLL(p)
			if yascliErr == nil {
				break
			}
		}
		if yascliErr != nil {
			return
		}

		procAllocHandle = yascli.MustFindProc("yacAllocHandle")
		procFreeHandle = yascli.MustFindProc("yacFreeHandle")
		procSetEnvAttr = yascli.MustFindProc("yacSetEnvAttr")
		procSetStmtAttr = yascli.MustFindProc("yacSetStmtAttr")
		procConnect = yascli.MustFindProc("yacConnect")
		procDisconnect = yascli.MustFindProc("yacDisconnect")
		procDirectExecute = yascli.MustFindProc("yacDirectExecute")
		procPrepare = yascli.MustFindProc("yacPrepare")
		procExecute = yascli.MustFindProc("yacExecute")
		procFetch = yascli.MustFindProc("yacFetch")
		procBindColumn = yascli.MustFindProc("yacBindColumn")
		procGetData = yascli.MustFindProc("yacGetData")
		procColAttribute = yascli.MustFindProc("yacColAttribute")
		procNumResultCols = yascli.MustFindProc("yacNumResultCols")
		procCommit = yascli.MustFindProc("yacCommit")
		procRollback = yascli.MustFindProc("yacRollback")
		procGetDiagRec = yascli.MustFindProc("yacGetDiagRec")
		procBindParam = yascli.MustFindProc("yacBindParameter")
	})
	return yascliErr
}

// YACLI constants
const (
	yacHandleEnv  = 1
	yacHandleDBC  = 2
	yacHandleStmt = 3

	yacSuccess = 0
	yacError   = -1

	yacAttrCharsetCode     = 62
	yacCharsetUTF8         = 2
	yacAttrGetDataSupport  = 114

	yacSQLTVarchar = 26

	yacColAttrName = 1

	yacNullData = -1
	yacNTS      = ^uintptr(1) // -2 = YAC_NULL_TERM_STR

	yacParamInput = 1 // YAC_PARAM_INPUT
)

func getDiagError() string {
	var errCode int32
	buf := make([]byte, 1024)
	var indicator int32
	sqlState := make([]byte, 16)
	ret, _, _ := procGetDiagRec.Call(
		uintptr(unsafe.Pointer(&errCode)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&indicator)),
		uintptr(unsafe.Pointer(&sqlState[0])),
		uintptr(len(sqlState)),
		0,
	)
	if int32(ret) == yacSuccess {
		n := 0
		for n < len(buf) && buf[n] != 0 {
			n++
		}
		return fmt.Sprintf("YAS-%05d %s", errCode, string(buf[:n]))
	}
	return fmt.Sprintf("diag error (ret=%d)", ret)
}

// yasConn wraps a YashanDB connection.
type yasConn struct {
	hEnv   uintptr
	hConn  uintptr
	cfg    *connConfig
	mu     sync.Mutex
	closed bool
}

func openConn(cfg *connConfig) (*yasConn, error) {
	if err := loadYascli(); err != nil {
		return nil, fmt.Errorf("loading yascli.dll: %w", err)
	}

	var hEnv uintptr
	ret, _, _ := procAllocHandle.Call(uintptr(yacHandleEnv), 0, uintptr(unsafe.Pointer(&hEnv)))
	if int32(ret) != yacSuccess {
		return nil, fmt.Errorf("yacAllocHandle(ENV) failed: %d", ret)
	}

	// Set UTF-8 charset
	charset := uintptr(yacCharsetUTF8)
	procSetEnvAttr.Call(hEnv, uintptr(yacAttrCharsetCode), uintptr(unsafe.Pointer(&charset)), 4)

	var hConn uintptr
	ret, _, _ = procAllocHandle.Call(uintptr(yacHandleDBC), hEnv, uintptr(unsafe.Pointer(&hConn)))
	if int32(ret) != yacSuccess {
		procFreeHandle.Call(uintptr(yacHandleEnv), hEnv)
		return nil, fmt.Errorf("yacAllocHandle(DBC) failed: %d", ret)
	}

	// Connect - URL must include port
	url := fmt.Sprintf("%s:%d", cfg.server, cfg.port)
	urlPtr, _ := syscall.BytePtrFromString(url)
	userPtr, _ := syscall.BytePtrFromString(cfg.uid)
	pwdPtr, _ := syscall.BytePtrFromString(cfg.pwd)

	ret, _, _ = procConnect.Call(hConn,
		uintptr(unsafe.Pointer(urlPtr)), yacNTS,
		uintptr(unsafe.Pointer(userPtr)), yacNTS,
		uintptr(unsafe.Pointer(pwdPtr)), yacNTS,
	)
	if int32(ret) != yacSuccess {
		errMsg := getDiagError()
		procFreeHandle.Call(uintptr(yacHandleDBC), hConn)
		procFreeHandle.Call(uintptr(yacHandleEnv), hEnv)
		return nil, fmt.Errorf("yacConnect(%s@%s) failed: %s", cfg.uid, url, errMsg)
	}

	return &yasConn{hEnv: hEnv, hConn: hConn, cfg: cfg}, nil
}

// driver.Conn interface

func (c *yasConn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(nil, query)
}

func (c *yasConn) PrepareContext(_ context.Context, query string) (driver.Stmt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, driver.ErrBadConn
	}

	var hStmt uintptr
	ret, _, _ := procAllocHandle.Call(uintptr(yacHandleStmt), c.hConn, uintptr(unsafe.Pointer(&hStmt)))
	if int32(ret) != yacSuccess {
		return nil, fmt.Errorf("alloc stmt failed")
	}

	// Enable GetData support
	enable := uintptr(1)
	procSetStmtAttr.Call(hStmt, uintptr(yacAttrGetDataSupport), uintptr(unsafe.Pointer(&enable)), 4)

	sqlPtr, _ := syscall.BytePtrFromString(query)
	ret, _, _ = procPrepare.Call(hStmt, uintptr(unsafe.Pointer(sqlPtr)), yacNTS)
	if int32(ret) != yacSuccess {
		procFreeHandle.Call(uintptr(yacHandleStmt), hStmt)
		return nil, fmt.Errorf("prepare failed: %s", getDiagError())
	}

	return &yasStmt{hStmt: hStmt, conn: c, query: query}, nil
}

func (c *yasConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	procDisconnect.Call(c.hConn)
	procFreeHandle.Call(uintptr(yacHandleDBC), c.hConn)
	procFreeHandle.Call(uintptr(yacHandleEnv), c.hEnv)
	return nil
}

func (c *yasConn) Begin() (driver.Tx, error) {
	return c, nil
}

// driver.Tx
func (c *yasConn) Commit() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	ret, _, _ := procCommit.Call(c.hConn)
	if int32(ret) != yacSuccess {
		return fmt.Errorf("commit failed: %s", getDiagError())
	}
	return nil
}

func (c *yasConn) Rollback() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	ret, _, _ := procRollback.Call(c.hConn)
	if int32(ret) != yacSuccess {
		return fmt.Errorf("rollback failed: %s", getDiagError())
	}
	return nil
}

// Exec implements driver.Execer.
func (c *yasConn) Exec(query string, args []driver.Value) (driver.Result, error) {
	return c.ExecContext(nil, query, toNamedValues(args))
}

func (c *yasConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, driver.ErrBadConn
	}

	var hStmt uintptr
	ret, _, _ := procAllocHandle.Call(uintptr(yacHandleStmt), c.hConn, uintptr(unsafe.Pointer(&hStmt)))
	if int32(ret) != yacSuccess {
		return nil, fmt.Errorf("alloc stmt failed")
	}

	sqlPtr, _ := syscall.BytePtrFromString(query)
	ret, _, _ = procDirectExecute.Call(hStmt, uintptr(unsafe.Pointer(sqlPtr)), yacNTS)
	if int32(ret) != yacSuccess {
		errMsg := getDiagError()
		procFreeHandle.Call(uintptr(yacHandleStmt), hStmt)
		return nil, fmt.Errorf("exec failed: %s", errMsg)
	}

	// Auto-commit DML statements (YashanDB is not autocommit by default)
	procCommit.Call(c.hConn)

	procFreeHandle.Call(uintptr(yacHandleStmt), hStmt)
	return driver.RowsAffected(0), nil
}

// Query implements driver.Queryer.
func (c *yasConn) Query(query string, args []driver.Value) (driver.Rows, error) {
	return c.QueryContext(nil, query, toNamedValues(args))
}

func (c *yasConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, driver.ErrBadConn
	}

	var hStmt uintptr
	ret, _, _ := procAllocHandle.Call(uintptr(yacHandleStmt), c.hConn, uintptr(unsafe.Pointer(&hStmt)))
	if int32(ret) != yacSuccess {
		return nil, fmt.Errorf("alloc stmt failed")
	}

	// Enable GetData support (required for yacGetData to work)
	enable := uintptr(1)
	procSetStmtAttr.Call(hStmt, uintptr(yacAttrGetDataSupport), uintptr(unsafe.Pointer(&enable)), 4)

	sqlPtr, _ := syscall.BytePtrFromString(query)
	ret, _, _ = procDirectExecute.Call(hStmt, uintptr(unsafe.Pointer(sqlPtr)), yacNTS)
	if int32(ret) != yacSuccess {
		errMsg := getDiagError()
		procFreeHandle.Call(uintptr(yacHandleStmt), hStmt)
		return nil, fmt.Errorf("query failed: %s", errMsg)
	}

	// Get column count
	var colCount int16
	procNumResultCols.Call(hStmt, uintptr(unsafe.Pointer(&colCount)))

	// Get column names (0-indexed!)
	cols := make([]string, colCount)
	for i := int16(0); i < colCount; i++ {
		nameBuf := make([]byte, 256)
		var nameLen int32
		procColAttribute.Call(hStmt, uintptr(i), uintptr(yacColAttrName),
			uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(len(nameBuf)),
			uintptr(unsafe.Pointer(&nameLen)))
		n := 0
		for n < len(nameBuf) && nameBuf[n] != 0 {
			n++
		}
		cols[i] = string(nameBuf[:n])
	}

	return &yasRows{
		hStmt:    hStmt,
		cols:     cols,
		colCount: int(colCount),
	}, nil
}

// Ping implements driver.Pinger.
func (c *yasConn) Ping(_ context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return driver.ErrBadConn
	}

	var hStmt uintptr
	ret, _, _ := procAllocHandle.Call(uintptr(yacHandleStmt), c.hConn, uintptr(unsafe.Pointer(&hStmt)))
	if int32(ret) != yacSuccess {
		return fmt.Errorf("ping: alloc stmt failed")
	}
	defer procFreeHandle.Call(uintptr(yacHandleStmt), hStmt)

	sqlPtr, _ := syscall.BytePtrFromString("SELECT 1 FROM DUAL")
	ret, _, _ = procDirectExecute.Call(hStmt, uintptr(unsafe.Pointer(sqlPtr)), yacNTS)
	if int32(ret) != yacSuccess {
		return fmt.Errorf("ping: %s", getDiagError())
	}
	return nil
}

// --- yasStmt ---

type yasStmt struct {
	hStmt uintptr
	conn  *yasConn
	query string
}

func (s *yasStmt) Close() error {
	procFreeHandle.Call(uintptr(yacHandleStmt), s.hStmt)
	return nil
}

func (s *yasStmt) NumInput() int { return -1 }

func (s *yasStmt) Exec(args []driver.Value) (driver.Result, error) {
	// Bind parameters if provided
	for i, arg := range args {
		if err := bindValue(s.hStmt, uint16(i+1), arg); err != nil {
			return nil, err
		}
	}
	ret, _, _ := procExecute.Call(s.hStmt)
	if int32(ret) != yacSuccess {
		return nil, fmt.Errorf("execute failed: %s", getDiagError())
	}

	// Auto-commit DML statements
	s.conn.mu.Lock()
	procCommit.Call(s.conn.hConn)
	s.conn.mu.Unlock()

	return driver.RowsAffected(0), nil
}

func (s *yasStmt) Query(args []driver.Value) (driver.Rows, error) {
	// Bind parameters if provided
	for i, arg := range args {
		if err := bindValue(s.hStmt, uint16(i+1), arg); err != nil {
			return nil, err
		}
	}
	ret, _, _ := procExecute.Call(s.hStmt)
	if int32(ret) != yacSuccess {
		return nil, fmt.Errorf("execute query failed: %s", getDiagError())
	}

	var colCount int16
	procNumResultCols.Call(s.hStmt, uintptr(unsafe.Pointer(&colCount)))

	cols := make([]string, colCount)
	for i := int16(0); i < colCount; i++ {
		nameBuf := make([]byte, 256)
		var nameLen int32
		procColAttribute.Call(s.hStmt, uintptr(i), uintptr(yacColAttrName),
			uintptr(unsafe.Pointer(&nameBuf[0])), uintptr(len(nameBuf)),
			uintptr(unsafe.Pointer(&nameLen)))
		n := 0
		for n < len(nameBuf) && nameBuf[n] != 0 {
			n++
		}
		cols[i] = string(nameBuf[:n])
	}

	return &yasRows{
		hStmt:    s.hStmt,
		cols:     cols,
		colCount: int(colCount),
	}, nil
}

// --- yasRows ---

type yasRows struct {
	hStmt    uintptr
	cols     []string
	colCount int
	done     bool
}

func (r *yasRows) Columns() []string {
	return r.cols
}

func (r *yasRows) Close() error {
	r.done = true
	procFreeHandle.Call(uintptr(yacHandleStmt), r.hStmt)
	return nil
}

func (r *yasRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}

	var rows uint32
	ret, _, _ := procFetch.Call(r.hStmt, uintptr(unsafe.Pointer(&rows)))
	if int32(ret) != yacSuccess || rows == 0 {
		r.done = true
		return io.EOF
	}

	for i := 0; i < r.colCount; i++ {
		buf := make([]byte, 4096)
		var indicator int32
		ret, _, _ := procGetData.Call(
			r.hStmt,
			uintptr(i),   // column (0-indexed)
			uintptr(1),   // row number (1-based)
			uintptr(yacSQLTVarchar),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&indicator)),
		)
		if int32(ret) != yacSuccess || indicator == yacNullData {
			dest[i] = nil
			continue
		}
		n := 0
		for n < len(buf) && buf[n] != 0 {
			n++
		}
		dest[i] = string(buf[:n])
	}
	return nil
}

// --- Open function for backward compatibility ---

func Open(dsn string) (*sql.DB, error) {
	db, err := sql.Open(DriverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("opening yashandb native connection: %w", err)
	}
	return db, nil
}

func SetLogger(_ *slog.Logger) {}

// bindValue binds a Go value to a prepared statement parameter using yacBindParameter.
func bindValue(hStmt uintptr, idx uint16, val interface{}) error {
	var buf []byte
	var indicator int32

	switch v := val.(type) {
	case string:
		buf = []byte(v)
	case int64:
		buf = []byte(strconv.FormatInt(v, 10))
	case float64:
		buf = []byte(strconv.FormatFloat(v, 'f', -1, 64))
	case bool:
		if v {
			buf = []byte("1")
		} else {
			buf = []byte("0")
		}
	case nil:
		indicator = yacNullData
		buf = make([]byte, 1)
	default:
		buf = []byte(fmt.Sprintf("%v", v))
	}

	if len(buf) == 0 {
		buf = make([]byte, 1)
	}

	ret, _, _ := procBindParam.Call(
		hStmt,
		uintptr(idx),
		uintptr(yacParamInput),
		uintptr(yacSQLTVarchar),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&indicator)),
	)
	if int32(ret) != yacSuccess {
		return fmt.Errorf("bind param %d failed: %s", idx, getDiagError())
	}
	return nil
}

func toNamedValues(args []driver.Value) []driver.NamedValue {
	nv := make([]driver.NamedValue, len(args))
	for i, v := range args {
		nv[i] = driver.NamedValue{Ordinal: i, Value: v}
	}
	return nv
}
