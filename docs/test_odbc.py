import pyodbc
import sys

print("pyodbc version:", pyodbc.version)
print("Available drivers:", pyodbc.drivers())
print()

dsns = [
    ("yashanrest user", "DRIVER={YashanDB};SERVER=127.0.0.1;PORT=1688;UID=yashanrest;PWD=YashanRest2026"),
    ("sys user", "DRIVER={YashanDB};SERVER=127.0.0.1;PORT=1688;UID=sys;PWD=YashanRest@2026!"),
    ("simple sys", "DRIVER={YashanDB};SERVER=127.0.0.1;PORT=1688;UID=sys;PWD=YashanRest2026"),
]

for label, dsn in dsns:
    print(f"=== {label} ===")
    print(f"DSN: {dsn}")
    try:
        conn = pyodbc.connect(dsn, timeout=10)
        print("Connection successful!")
        cursor = conn.cursor()
        cursor.execute("SELECT 1 FROM DUAL")
        row = cursor.fetchone()
        print(f"Query result: {row[0]}")
        conn.close()
    except pyodbc.Error as e:
        print(f"Connection failed!")
        # Print full error details
        for i, err in enumerate(e.args):
            print(f"  Error arg {i}: {err}")
            print(f"  Type: {type(err)}")
            if hasattr(err, 'message'):
                print(f"  Message attr: {err.message}")
        # Also try to get diagnostic records
        if hasattr(e, '__context__') and e.__context__:
            print(f"  Context: {e.__context__}")
    print()
