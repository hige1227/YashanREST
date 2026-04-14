package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const yacAttrGetDataSupport = 114

func main() {
	dllDir := `D:\myproject\YashanRest\local\yasclient\bin`
	currentPath, _ := syscall.Getenv("PATH")
	syscall.Setenv("PATH", dllDir+";"+currentPath)

	dll := syscall.MustLoadDLL("yascli.dll")
	allocHandle := dll.MustFindProc("yacAllocHandle")
	freeHandle := dll.MustFindProc("yacFreeHandle")
	setEnvAttr := dll.MustFindProc("yacSetEnvAttr")
	setStmtAttr := dll.MustFindProc("yacSetStmtAttr")
	connect := dll.MustFindProc("yacConnect")
	disconnect := dll.MustFindProc("yacDisconnect")
	directExec := dll.MustFindProc("yacDirectExecute")
	fetch := dll.MustFindProc("yacFetch")
	getData := dll.MustFindProc("yacGetData")
	numCols := dll.MustFindProc("yacNumResultCols")
	colAttr := dll.MustFindProc("yacColAttribute")
	getDiagRec := dll.MustFindProc("yacGetDiagRec")

	getErr := func() string {
		var code int32
		buf := make([]byte, 1024)
		var ind int32
		sqlSt := make([]byte, 16)
		getDiagRec.Call(uintptr(unsafe.Pointer(&code)), uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)), uintptr(unsafe.Pointer(&ind)), uintptr(unsafe.Pointer(&sqlSt[0])),
			uintptr(len(sqlSt)), 0)
		n := 0
		for n < len(buf) && buf[n] != 0 { n++ }
		return fmt.Sprintf("YAS-%05d %s", code, string(buf[:n]))
	}

	var hEnv, hConn uintptr
	allocHandle.Call(1, 0, uintptr(unsafe.Pointer(&hEnv)))
	charset := uintptr(2)
	setEnvAttr.Call(hEnv, 62, uintptr(unsafe.Pointer(&charset)), 4)
	allocHandle.Call(2, hEnv, uintptr(unsafe.Pointer(&hConn)))

	nts := ^uintptr(1)
	urlPtr, _ := syscall.BytePtrFromString("127.0.0.1:1688")
	userPtr, _ := syscall.BytePtrFromString("yashanrest")
	pwdPtr, _ := syscall.BytePtrFromString("YashanRest2026")
	ret, _, _ := connect.Call(hConn,
		uintptr(unsafe.Pointer(urlPtr)), nts,
		uintptr(unsafe.Pointer(userPtr)), nts,
		uintptr(unsafe.Pointer(pwdPtr)), nts)
	if int32(ret) != 0 {
		fmt.Println("Connect error:", getErr())
		return
	}
	fmt.Println("Connected!")

	// --- Test: DirectExecute + SetGetDataSupport + Fetch + GetData ---
	fmt.Println("\n=== Test: GetData with GET_DATA_SUPPORT ===")
	var hStmt uintptr
	allocHandle.Call(3, hConn, uintptr(unsafe.Pointer(&hStmt)))

	// Enable GetData support on the statement
	enable := uintptr(1)
	ret, _, _ = setStmtAttr.Call(hStmt, yacAttrGetDataSupport, uintptr(unsafe.Pointer(&enable)), 4)
	fmt.Printf("SetGetDataSupport: %d\n", int32(ret))

	sql, _ := syscall.BytePtrFromString("SELECT USER FROM DUAL")
	ret, _, _ = directExec.Call(hStmt, uintptr(unsafe.Pointer(sql)), nts)
	fmt.Printf("Exec: %d\n", int32(ret))

	var cc int16
	numCols.Call(hStmt, uintptr(unsafe.Pointer(&cc)))
	fmt.Printf("Cols: %d\n", cc)

	// Get column name (0-indexed!)
	nameBuf := make([]byte, 128); var nameLen int32
	ret, _, _ = colAttr.Call(hStmt, 0, 1, uintptr(unsafe.Pointer(&nameBuf[0])), 128, uintptr(unsafe.Pointer(&nameLen)))
	fmt.Printf("Col0 name: ret=%d, name=%q\n", int32(ret), func() string {
		n := 0; for n < len(nameBuf) && nameBuf[n] != 0 { n++ }; return string(nameBuf[:n])
	}())

	// Fetch
	var rows uint32
	fetch.Call(hStmt, uintptr(unsafe.Pointer(&rows)))
	fmt.Printf("Fetch: rows=%d\n", rows)

	// GetData after fetch (0-indexed column!)
	dataBuf := make([]byte, 256); var dataInd int32
	ret, _, _ = getData.Call(hStmt, 0, 1, 26, uintptr(unsafe.Pointer(&dataBuf[0])), 256, uintptr(unsafe.Pointer(&dataInd)))
	fmt.Printf("GetData: ret=%d, ind=%d\n", int32(ret), dataInd)
	if int32(ret) == 0 {
		n := 0; for n < len(dataBuf) && dataBuf[n] != 0 { n++ }
		fmt.Printf("Data: %q\n", string(dataBuf[:n]))
	} else {
		fmt.Println("GetData error:", getErr())
	}

	freeHandle.Call(3, hStmt)

	// --- Test 2: Multi-column query ---
	fmt.Println("\n=== Test 2: Multi-column ===")
	allocHandle.Call(3, hConn, uintptr(unsafe.Pointer(&hStmt)))

	enable = 1
	setStmtAttr.Call(hStmt, yacAttrGetDataSupport, uintptr(unsafe.Pointer(&enable)), 4)

	sql2, _ := syscall.BytePtrFromString("SELECT 1 AS ID, 'hello' AS MSG FROM DUAL")
	directExec.Call(hStmt, uintptr(unsafe.Pointer(sql2)), nts)
	numCols.Call(hStmt, uintptr(unsafe.Pointer(&cc)))
	fmt.Printf("Cols: %d\n", cc)

	// Get all column names (0-indexed!)
	for i := int16(0); i < cc; i++ {
		nb := make([]byte, 128); var nl int32
		colAttr.Call(hStmt, uintptr(i), 1, uintptr(unsafe.Pointer(&nb[0])), 128, uintptr(unsafe.Pointer(&nl)))
		n := 0; for n < len(nb) && nb[n] != 0 { n++ }
		fmt.Printf("  Col %d: %q\n", i, string(nb[:n]))
	}

	fetch.Call(hStmt, uintptr(unsafe.Pointer(&rows)))
	fmt.Printf("Rows: %d\n", rows)

	for i := int16(0); i < cc; i++ {
		db := make([]byte, 256); var di int32
		ret, _, _ = getData.Call(hStmt, uintptr(i), 1, 26, uintptr(unsafe.Pointer(&db[0])), 256, uintptr(unsafe.Pointer(&di)))
		if int32(ret) == 0 {
			n := 0; for n < len(db) && db[n] != 0 { n++ }
			fmt.Printf("  Data[%d]: ind=%d, val=%q\n", i, di, string(db[:n]))
		} else {
			fmt.Printf("  Data[%d]: error - %s\n", i, getErr())
		}
	}

	freeHandle.Call(3, hStmt)

	// --- Test 3: V$INSTANCE ---
	fmt.Println("\n=== Test 3: V$INSTANCE ===")
	allocHandle.Call(3, hConn, uintptr(unsafe.Pointer(&hStmt)))
	enable = 1
	setStmtAttr.Call(hStmt, yacAttrGetDataSupport, uintptr(unsafe.Pointer(&enable)), 4)
	sql3, _ := syscall.BytePtrFromString("SELECT VERSION FROM V$INSTANCE")
	directExec.Call(hStmt, uintptr(unsafe.Pointer(sql3)), nts)
	numCols.Call(hStmt, uintptr(unsafe.Pointer(&cc)))
	fetch.Call(hStmt, uintptr(unsafe.Pointer(&rows)))
	fmt.Printf("Cols=%d, Rows=%d\n", cc, rows)
	for i := int16(0); i < cc; i++ {
		db := make([]byte, 256); var di int32
		ret, _, _ = getData.Call(hStmt, uintptr(i), 1, 26, uintptr(unsafe.Pointer(&db[0])), 256, uintptr(unsafe.Pointer(&di)))
		if int32(ret) == 0 {
			n := 0; for n < len(db) && db[n] != 0 { n++ }
			fmt.Printf("  Version: %q\n", string(db[:n]))
		}
	}

	freeHandle.Call(3, hStmt)
	disconnect.Call(hConn)
	freeHandle.Call(2, hConn)
	freeHandle.Call(1, hEnv)
	fmt.Println("Done!")
}
