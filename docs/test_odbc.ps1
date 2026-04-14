# Test ODBC connection using .NET
$dsn = "DRIVER={YashanDB};SERVER=127.0.0.1;PORT=1688;UID=yashanrest;PWD=YashanRest2026"

Write-Host "Testing ODBC connection to YashanDB..."
Write-Host "DSN: $dsn"

try {
    $conn = New-Object System.Data.Odbc.OdbcConnection($dsn)
    $conn.Open()
    Write-Host "Connection successful!"
    $cmd = $conn.CreateCommand()
    $cmd.CommandText = "SELECT 1 FROM DUAL"
    $result = $cmd.ExecuteScalar()
    Write-Host "Query result: $result"
    $conn.Close()
} catch {
    Write-Host "Connection failed!"
    Write-Host "Error: $_"
    Write-Host "Error type: $($_.GetType().FullName)"

    # Try to get inner exceptions
    $ex = $_.Exception
    $depth = 0
    while ($ex -ne $null) {
        Write-Host "`n--- Exception depth $depth ---"
        Write-Host "Type: $($ex.GetType().FullName)"
        Write-Host "Message: $($ex.Message)"
        Write-Host "Source: $($ex.Source)"
        if ($ex -is [System.Data.Odbc.OdbcException]) {
            Write-Host "OdbcErrors count: $($ex.Errors.Count)"
            foreach ($oe in $ex.Errors) {
                Write-Host "  SQLState: $($oe.SQLState)"
                Write-Host "  NativeError: $($oe.NativeError)"
                Write-Host "  Message: $($oe.Message)"
            }
        }
        $ex = $ex.InnerException
        $depth++
    }
}

# Also try with a larger buffer approach
Write-Host "`n=== Test 2: sys user ==="
$dsn2 = "DRIVER={YashanDB};SERVER=127.0.0.1;PORT=1688;UID=sys;PWD=YashanRest@2026!"
try {
    $conn2 = New-Object System.Data.Odbc.OdbcConnection($dsn2)
    $conn2.Open()
    Write-Host "Connection successful!"
    $conn2.Close()
} catch {
    $ex2 = $_.Exception
    while ($ex2 -ne $null) {
        if ($ex2 -is [System.Data.Odbc.OdbcException]) {
            foreach ($oe in $ex2.Errors) {
                Write-Host "  SQLState: $($oe.SQLState)"
                Write-Host "  NativeError: $($oe.NativeError)"
                Write-Host "  Message: $($oe.Message)"
            }
        }
        $ex2 = $ex2.InnerException
    }
}
