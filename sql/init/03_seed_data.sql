-- YashanRest Demo Seed Data
-- Phase 0.1: Power bank overseas sales sample data

-- Regions (4)
INSERT INTO regions (id, name, code) VALUES (1, 'Southeast Asia', 'SEA');
INSERT INTO regions (id, name, code) VALUES (2, 'Europe', 'EUR');
INSERT INTO regions (id, name, code) VALUES (3, 'North America', 'NAM');
INSERT INTO regions (id, name, code) VALUES (4, 'Middle East', 'MDE');

-- Customers (8, distributed across regions)
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (1, 'TechMart Singapore', 'Singapore', 1, 'sales@techmart.sg');
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (2, 'Bangkok Electronics', 'Thailand', 1, 'info@bkk-elec.co.th');
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (3, 'EuroCharge GmbH', 'Germany', 2, 'orders@eurocharge.de');
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (4, 'London Power Co', 'United Kingdom', 2, 'hello@londonpower.co.uk');
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (5, 'NYC Mobile Accessories', 'United States', 3, 'sales@nycmobile.com');
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (6, 'Maple Tech Solutions', 'Canada', 3, 'info@mapletech.ca');
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (7, 'Dubai Gadgets LLC', 'UAE', 4, 'sales@dubaigadgets.ae');
INSERT INTO customers (id, name, country, region_id, contact_email) VALUES (8, 'Riyadh Electronics', 'Saudi Arabia', 4, 'orders@riyadh-elec.sa');

-- Products (6 power bank models)
INSERT INTO products (id, name, sku, capacity, price, weight_kg, status) VALUES (1, 'PowerCore Lite 5000', 'PC-5000', '5000mAh', 19.99, 0.15, 'active');
INSERT INTO products (id, name, sku, capacity, price, weight_kg, status) VALUES (2, 'PowerCore Standard 10000', 'PC-10000', '10000mAh', 34.99, 0.25, 'active');
INSERT INTO products (id, name, sku, capacity, price, weight_kg, status) VALUES (3, 'PowerCore Plus 20000', 'PC-20000', '20000mAh', 59.99, 0.42, 'active');
INSERT INTO products (id, name, sku, capacity, price, weight_kg, status) VALUES (4, 'PowerCore Ultra 30000', 'PC-30000', '30000mAh', 79.99, 0.58, 'active');
INSERT INTO products (id, name, sku, capacity, price, weight_kg, status) VALUES (5, 'AutoCharge Car 12000', 'AC-12000', '12000mAh', 44.99, 0.35, 'active');
INSERT INTO products (id, name, sku, capacity, price, weight_kg, status) VALUES (6, 'WirelessPower 10000', 'WP-10000', '10000mAh', 49.99, 0.28, 'active');

-- Orders (25+ orders across months and regions)
-- January 2026
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address, notes) VALUES (1, 1, 1, TO_DATE('2026-01-05', 'YYYY-MM-DD'), 'delivered', 174.95, '123 Orchard Road, Singapore', 'Rush order');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (2, 3, 2, TO_DATE('2026-01-10', 'YYYY-MM-DD'), 'delivered', 299.90, 'Hauptstrasse 45, Berlin, Germany');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (3, 5, 3, TO_DATE('2026-01-15', 'YYYY-MM-DD'), 'delivered', 89.97, '350 5th Ave, New York, USA');

-- February 2026
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (4, 2, 1, TO_DATE('2026-02-03', 'YYYY-MM-DD'), 'delivered', 139.96, '88 Sukhumvit Rd, Bangkok, Thailand');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (5, 7, 4, TO_DATE('2026-02-08', 'YYYY-MM-DD'), 'delivered', 239.97, 'Dubai Mall, Sheikh Zayed Rd, UAE');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (6, 4, 2, TO_DATE('2026-02-14', 'YYYY-MM-DD'), 'delivered', 179.94, '10 Downing St, London, UK');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (7, 6, 3, TO_DATE('2026-02-20', 'YYYY-MM-DD'), 'delivered', 59.99, '100 Queen St W, Toronto, Canada');

-- March 2026
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (8, 1, 1, TO_DATE('2026-03-01', 'YYYY-MM-DD'), 'delivered', 319.92, '456 Marina Bay, Singapore');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (9, 3, 2, TO_DATE('2026-03-05', 'YYYY-MM-DD'), 'shipped', 159.96, 'Brandenburger Tor 1, Berlin, Germany');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (10, 8, 4, TO_DATE('2026-03-10', 'YYYY-MM-DD'), 'delivered', 449.94, 'King Fahd Rd, Riyadh, Saudi Arabia');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (11, 5, 3, TO_DATE('2026-03-12', 'YYYY-MM-DD'), 'shipped', 119.98, 'Times Square, New York, USA');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (12, 2, 1, TO_DATE('2026-03-18', 'YYYY-MM-DD'), 'delivered', 209.94, '99 Silom Rd, Bangkok, Thailand');

-- April 2026
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (13, 4, 2, TO_DATE('2026-04-02', 'YYYY-MM-DD'), 'shipped', 134.97, 'Buckingham Palace Rd, London, UK');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (14, 7, 4, TO_DATE('2026-04-05', 'YYYY-MM-DD'), 'pending', 79.99, 'Palm Jumeirah, Dubai, UAE');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (15, 6, 3, TO_DATE('2026-04-08', 'YYYY-MM-DD'), 'pending', 169.98, 'Yonge St, Toronto, Canada');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address, notes) VALUES (16, 1, 1, TO_DATE('2026-04-10', 'YYYY-MM-DD'), 'pending', 249.95, '789 Sentosa, Singapore', 'Include warranty card');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (17, 3, 2, TO_DATE('2026-04-11', 'YYYY-MM-DD'), 'pending', 99.98, 'Kurfurstendamm 100, Berlin, Germany');

-- Cancelled orders
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address, notes) VALUES (18, 8, 4, TO_DATE('2026-02-25', 'YYYY-MM-DD'), 'cancelled', 59.99, 'Olaya St, Riyadh, Saudi Arabia', 'Customer cancelled');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address, notes) VALUES (19, 5, 3, TO_DATE('2026-03-25', 'YYYY-MM-DD'), 'cancelled', 34.99, 'Wall Street, New York, USA', 'Out of stock');

-- More orders for variety
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (20, 2, 1, TO_DATE('2026-01-20', 'YYYY-MM-DD'), 'delivered', 89.98, 'Rama IX Rd, Bangkok, Thailand');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (21, 4, 2, TO_DATE('2026-03-28', 'YYYY-MM-DD'), 'shipped', 159.97, 'Oxford St, London, UK');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (22, 6, 3, TO_DATE('2026-01-28', 'YYYY-MM-DD'), 'delivered', 239.96, 'Robson St, Vancouver, Canada');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (23, 7, 4, TO_DATE('2026-03-15', 'YYYY-MM-DD'), 'delivered', 134.97, 'JBR Walk, Dubai, UAE');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (24, 8, 4, TO_DATE('2026-04-12', 'YYYY-MM-DD'), 'pending', 199.96, 'King Abdullah Rd, Riyadh, Saudi Arabia');
INSERT INTO orders (id, customer_id, region_id, order_date, status, total_amount, shipping_address) VALUES (25, 1, 1, TO_DATE('2026-04-13', 'YYYY-MM-DD'), 'pending', 59.99, 'Clarke Quay, Singapore');

-- Order Items (1-3 items per order)
-- Order 1: 5x PC-5000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (1, 1, 1, 5, 19.99, 99.95);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (2, 1, 2, 1, 34.99, 34.99);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (3, 1, 3, 1, 59.99, 59.99);
-- Order 2: 5x PC-20000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (4, 2, 3, 5, 59.99, 299.95);
-- Order 3: 3x PC-5000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (5, 3, 1, 3, 19.99, 59.97);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (6, 3, 2, 1, 34.99, 34.99);
-- Order 4: 4x PC-10000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (7, 4, 2, 4, 34.99, 139.96);
-- Order 5: 3x AC-12000 + 3x WP-10000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (8, 5, 5, 3, 44.99, 134.97);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (9, 5, 6, 1, 49.99, 49.99);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (10, 5, 3, 1, 59.99, 59.99);
-- Order 6: 3x WP-10000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (11, 6, 6, 3, 49.99, 149.97);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (12, 6, 1, 2, 19.99, 39.98);
-- Order 7: 1x PC-20000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (13, 7, 3, 1, 59.99, 59.99);
-- Order 8: 4x PC-30000 + 2x PC-20000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (14, 8, 4, 4, 79.99, 319.96);
-- Order 9: 2x PC-10000 + 2x WP-10000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (15, 9, 2, 2, 34.99, 69.98);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (16, 9, 6, 2, 49.99, 99.98);
-- Order 10: 6x PC-30000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (17, 10, 4, 6, 79.99, 479.94);
-- Order 11: 2x PC-10000 + 1x PC-5000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (18, 11, 2, 2, 34.99, 69.98);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (19, 11, 1, 2, 19.99, 39.98);
-- Order 12: 3x PC-20000 + 1x AC-12000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (20, 12, 3, 3, 59.99, 179.97);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (21, 12, 5, 1, 44.99, 44.99);
-- Order 13: 3x AC-12000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (22, 13, 5, 3, 44.99, 134.97);
-- Order 14: 1x PC-30000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (23, 14, 4, 1, 79.99, 79.99);
-- Order 15: 2x WP-10000 + 2x PC-5000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (24, 15, 6, 2, 49.99, 99.98);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (25, 15, 1, 2, 19.99, 39.98);
-- Order 16: 2x PC-20000 + 2x AC-12000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (26, 16, 3, 2, 59.99, 119.98);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (27, 16, 5, 2, 44.99, 89.98);
-- Order 17: 2x PC-5000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (28, 17, 1, 2, 19.99, 39.98);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (29, 17, 2, 2, 34.99, 69.98);
-- Order 18: 1x PC-20000 (cancelled)
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (30, 18, 3, 1, 59.99, 59.99);
-- Order 19: 1x PC-10000 (cancelled)
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (31, 19, 2, 1, 34.99, 34.99);
-- Order 20: 2x PC-5000 + 1x PC-10000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (32, 20, 1, 2, 19.99, 39.98);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (33, 20, 2, 1, 34.99, 34.99);
-- Order 21: 3x PC-20000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (34, 21, 3, 3, 59.99, 179.97);
-- Order 22: 4x PC-20000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (35, 22, 3, 4, 59.99, 239.96);
-- Order 23: 3x AC-12000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (36, 23, 5, 3, 44.99, 134.97);
-- Order 24: 2x PC-30000 + 1x WP-10000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (37, 24, 4, 2, 79.99, 159.98);
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (38, 24, 6, 1, 49.99, 49.99);
-- Order 25: 1x PC-20000
INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total) VALUES (39, 25, 3, 1, 59.99, 59.99);

COMMIT;
