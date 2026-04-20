-- YashanRest Demo Stored Procedures
-- Compatible with YashanDB PL/SQL syntax
-- Note: Only IN parameters (no OUT) for compatibility with database/sql driver

-- sp_create_order: Create an order with one line item
CREATE OR REPLACE PROCEDURE sp_create_order(
    p_customer_id NUMBER,
    p_region_id NUMBER,
    p_product_id NUMBER,
    p_quantity NUMBER,
    p_address VARCHAR2
) IS
    v_order_id NUMBER;
    v_price NUMBER;
    v_total NUMBER;
    v_item_id NUMBER;
BEGIN
    SELECT NVL(MAX(id), 0) + 1 INTO v_order_id FROM orders;

    SELECT price INTO v_price FROM products WHERE id = p_product_id;

    v_total := p_quantity * v_price;

    INSERT INTO orders (id, customer_id, region_id, shipping_address, status, total_amount)
    VALUES (v_order_id, p_customer_id, p_region_id, p_address, 'pending', v_total);

    SELECT NVL(MAX(id), 0) + 1 INTO v_item_id FROM order_items;

    INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total)
    VALUES (v_item_id, v_order_id, p_product_id, p_quantity, v_price, v_total);

    COMMIT;
END sp_create_order;
/

-- sp_product_stats: Get product sales statistics
-- Results are written to sp_stats_result for retrieval
CREATE OR REPLACE PROCEDURE sp_product_stats(
    p_product_id NUMBER
) IS
    v_total_sold NUMBER;
    v_total_revenue NUMBER;
    v_avg_quantity NUMBER;
BEGIN
    DELETE FROM sp_stats_result;

    SELECT
        NVL(SUM(oi.quantity), 0),
        NVL(SUM(oi.line_total), 0),
        NVL(AVG(oi.quantity), 0)
    INTO v_total_sold, v_total_revenue, v_avg_quantity
    FROM order_items oi
    JOIN orders o ON oi.order_id = o.id
    WHERE oi.product_id = p_product_id
      AND o.status <> 'cancelled';

    INSERT INTO sp_stats_result (id, total_sold, total_revenue, avg_quantity)
    VALUES (1, v_total_sold, v_total_revenue, v_avg_quantity);

    COMMIT;
END sp_product_stats;
/
