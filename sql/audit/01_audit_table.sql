-- YashanRest Audit Log Table
CREATE TABLE audit_log (
    id           NUMBER PRIMARY KEY,
    action_time  TIMESTAMP DEFAULT SYSTIMESTAMP,
    action       VARCHAR2(20),
    table_name   VARCHAR2(200),
    record_key   VARCHAR2(200),
    old_data     VARCHAR2(4000),
    new_data     VARCHAR2(4000),
    ip_address   VARCHAR2(50),
    request_id   VARCHAR2(100)
)
