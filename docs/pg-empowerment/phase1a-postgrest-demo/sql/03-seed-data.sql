-- ==============================================
-- Phase 1A: Seed data — Powerbank Overseas Sales
-- 20 customers, 15 products, 50 orders, 100+ line items
-- ==============================================

-- ========== Customers (20) ==========
INSERT INTO customers (name, country, channel, contact) VALUES
('PowerHub America Inc.', 'US', 'Amazon', '{"phone": "+1-408-555-0101", "email": "purchase@powerhub-us.com", "address": "San Jose, CA 95134"}'),
('TechDirect USA LLC', 'US', 'Retail', '{"phone": "+1-212-555-0102", "email": "orders@techdirect-us.com", "address": "New York, NY 10001"}'),
('BrightCharge US Corp.', 'US', 'Distributor', '{"phone": "+1-310-555-0103", "email": "buy@brightcharge.com", "address": "Los Angeles, CA 90001"}'),
('London Power Solutions Ltd', 'UK', 'Amazon', '{"phone": "+44-20-7946-0104", "email": "procurement@londonpower.co.uk", "address": "London EC2A 4NE"}'),
('UK Mobile Accessories PLC', 'UK', 'Retail', '{"phone": "+44-161-555-0105", "email": "orders@ukmobile.co.uk", "address": "Manchester M1 1AD"}'),
('ElektroMarkt GmbH', 'Germany', 'Retail', '{"phone": "+49-30-555-0106", "email": "einkauf@elektromarkt.de", "address": "Berlin 10115"}'),
('TechWelt Distribution AG', 'Germany', 'Distributor', '{"phone": "+49-89-555-0107", "email": "order@techwelt.de", "address": "Munich 80331"}'),
('Akihabara Electronics Co.', 'Japan', 'Retail', '{"phone": "+81-3-5555-0108", "email": "sales@akiba-elec.jp", "address": "Tokyo, Chiyoda-ku 101-0021"}'),
('Nihon Power Trading Ltd', 'Japan', 'Distributor', '{"phone": "+81-6-5555-0109", "email": "buy@nihonpower.jp", "address": "Osaka, Chuo-ku 541-0041"}'),
('Brasil Energia Digital Ltda', 'Brazil', 'E-commerce', '{"phone": "+55-11-5555-0110", "email": "compras@brasilenergia.com.br", "address": "Sao Paulo, SP 01310-100"}'),
('Rio Tech Distribuidora', 'Brazil', 'Distributor', '{"phone": "+55-21-5555-0111", "email": "pedidos@riotech.com.br", "address": "Rio de Janeiro, RJ 20040-020"}'),
('OzPower Distributors Pty', 'Australia', 'Distributor', '{"phone": "+61-2-5555-0112", "email": "orders@ozpower.com.au", "address": "Sydney, NSW 2000"}'),
('Aussie Gadgets Online', 'Australia', 'E-commerce', '{"phone": "+61-3-5555-0113", "email": "buy@aussiegadgets.com.au", "address": "Melbourne, VIC 3000"}'),
('Gulf Electronics Trading', 'UAE', 'Distributor', '{"phone": "+971-4-555-0114", "email": "procurement@gulfelectronics.ae", "address": "Dubai, JAFZA"}'),
('Abu Dhabi Tech Mall LLC', 'UAE', 'Retail', '{"phone": "+971-2-555-0115", "email": "orders@adtechmall.ae", "address": "Abu Dhabi, Al Wahda"}'),
('Seoul Smart Devices Co.', 'South Korea', 'Amazon', '{"phone": "+82-2-5555-0116", "email": "order@seoulsmart.kr", "address": "Seoul, Gangnam-gu 06164"}'),
('K-Power Distribution Ltd', 'South Korea', 'Distributor', '{"phone": "+82-2-5555-0117", "email": "buy@kpower.kr", "address": "Seoul, Yongsan-gu 04383"}'),
('MegaCharge India Pvt Ltd', 'India', 'E-commerce', '{"phone": "+91-80-5555-0118", "email": "orders@megacharge.in", "address": "Bangalore, Karnataka 560001"}'),
('Delhi Power Mart', 'India', 'Retail', '{"phone": "+91-11-5555-0119", "email": "purchase@delhipowermart.in", "address": "New Delhi 110001"}'),
('Paris Mobile Accessories SARL', 'France', 'Amazon', '{"phone": "+33-1-5555-0120", "email": "achats@parismobile.fr", "address": "Paris 75001"}');

-- ========== Products (15 powerbanks) ==========
INSERT INTO products (sku, name, category, specs, unit_price) VALUES
('PB-5000S', '5000mAh Slim Powerbank', 'Slim', '{"capacity_mah": 5000, "output_w": 15, "ports": 1, "weight_g": 110, "usb_c": true, "color": "Black"}', 12.99),
('PB-10K', '10000mAh Classic Powerbank', 'Standard', '{"capacity_mah": 10000, "output_w": 18, "ports": 2, "weight_g": 210, "usb_c": true, "usb_a": true, "color": "White"}', 19.99),
('PB-10KP', '10000mAh PD Fast Charge', 'Fast Charge', '{"capacity_mah": 10000, "output_w": 30, "ports": 2, "weight_g": 220, "usb_c_pd": true, "fast_charge": "PD3.0"}', 29.99),
('PB-20K', '20000mAh High Capacity', 'Standard', '{"capacity_mah": 20000, "output_w": 22.5, "ports": 3, "weight_g": 380, "usb_c": true, "usb_a": 2, "display": true}', 34.99),
('PB-20KP', '20000mAh PD 65W Laptop Powerbank', 'Fast Charge', '{"capacity_mah": 20000, "output_w": 65, "ports": 3, "weight_g": 420, "usb_c_pd": true, "laptop_charge": true, "fast_charge": "PD3.0+QC4.0"}', 59.99),
('PB-5KSO', '5000mAh Solar Powerbank', 'Solar', '{"capacity_mah": 5000, "output_w": 15, "ports": 1, "weight_g": 160, "solar_panel": true, "waterproof": "IP65"}', 24.99),
('PB-10KSO', '10000mAh Solar Powerbank', 'Solar', '{"capacity_mah": 10000, "output_w": 18, "ports": 2, "weight_g": 290, "solar_panel": true, "waterproof": "IP67", "led_light": true}', 39.99),
('PB-3KMG', '3000mAh MagSafe Powerbank', 'MagSafe', '{"capacity_mah": 3000, "output_w": 15, "ports": 0, "weight_g": 90, "magsafe": true, "wireless_w": 15, "color": "Space Gray"}', 29.99),
('PB-5KMG', '5000mAh MagSafe Powerbank', 'MagSafe', '{"capacity_mah": 5000, "output_w": 15, "ports": 1, "weight_g": 130, "magsafe": true, "wireless_w": 15, "kickstand": true}', 39.99),
('PB-10KW', '10000mAh Wireless Powerbank', 'Wireless', '{"capacity_mah": 10000, "output_w": 22.5, "ports": 2, "weight_g": 240, "wireless_w": 15, "qi2": true, "display": true}', 35.99),
('PB-30K', '30000mAh Power Station', 'Power Station', '{"capacity_mah": 30000, "output_w": 100, "ports": 4, "weight_g": 650, "usb_c_pd": true, "ac_output": true, "display": true}', 89.99),
('PB-5KC', '5000mAh Built-in Cable Powerbank', 'Slim', '{"capacity_mah": 5000, "output_w": 20, "ports": 0, "weight_g": 125, "built_in_cable": "USB-C+Lightning", "color": "Navy"}', 22.99),
('PB-10KT', '10000mAh Transparent Powerbank', 'Design', '{"capacity_mah": 10000, "output_w": 22.5, "ports": 2, "weight_g": 225, "transparent": true, "display": true, "color": "Clear"}', 27.99),
('PB-20KR', '20000mAh Rugged Outdoor Powerbank', 'Outdoor', '{"capacity_mah": 20000, "output_w": 30, "ports": 3, "weight_g": 480, "waterproof": "IP68", "dustproof": true, "drop_proof_m": 1.5, "led_light": true}', 49.99),
('PB-10KD', '10000mAh Designer Collection', 'Design', '{"capacity_mah": 10000, "output_w": 22.5, "ports": 2, "weight_g": 215, "color": "Gradient Sunset", "limited_edition": true, "gift_box": true}', 32.99);

-- ========== Orders (50, spanning 6 months) ==========
INSERT INTO orders (order_no, customer_id, order_date, status, total_amount, shipping_address, extra) VALUES
-- Oct 2025 (8 orders)
('ORD-2025-10001', 1,  '2025-10-03', 'delivered',  2599.00,  'PowerHub America, 2055 Gateway Pl, San Jose, CA 95134', '{"tracking":"UPS-1Z999AA10101","note":"Launch promo order"}'),
('ORD-2025-10002', 4,  '2025-10-08', 'delivered',  1799.40,  'London Power Solutions, 100 Bishopsgate, London EC2N 4AG', '{"tracking":"RM-GB00102030","note":"UK Amazon FBA"}'),
('ORD-2025-10003', 8,  '2025-10-12', 'delivered',  3149.00,  'Akihabara Electronics, 1-1 Kanda, Chiyoda-ku, Tokyo', '{"tracking":"JP-POST-10030","note":"Retail store stock"}'),
('ORD-2025-10004', 14, '2025-10-15', 'delivered',  4299.00,  'Gulf Electronics, Office 501, JAFZA One, Dubai', '{"tracking":"DHL-AE10040","note":"Dubai distribution center"}'),
('ORD-2025-10005', 6,  '2025-10-18', 'delivered',  2099.40,  'ElektroMarkt GmbH, Alexanderplatz 5, 10115 Berlin', '{"tracking":"DPD-DE10050","note":"Berlin flagship store"}'),
('ORD-2025-10006', 10, '2025-10-22', 'delivered',  1649.50,  'Brasil Energia Digital, Av Paulista 1000, Sao Paulo', '{"tracking":"SEDEX-BR10060","note":"Online flash sale"}'),
('ORD-2025-10007', 16, '2025-10-25', 'delivered',  2849.25,  'Seoul Smart Devices, 123 Teheran-ro, Gangnam-gu, Seoul', '{"tracking":"CJ-KR10070","note":"Coupang marketplace"}'),
('ORD-2025-10008', 2,  '2025-10-28', 'cancelled',  699.80,   'TechDirect USA, 350 5th Ave, New York, NY 10001', '{"cancel_reason":"Duplicate order"}'),
-- Nov 2025 (10 orders)
('ORD-2025-11001', 3,  '2025-11-02', 'delivered',  5999.00,  'BrightCharge, 1100 S Hope St, Los Angeles, CA 90015', '{"tracking":"FEDEX-US11010","note":"Black Friday prep"}'),
('ORD-2025-11002', 7,  '2025-11-05', 'delivered',  3599.40,  'TechWelt, Marienplatz 1, 80331 Munich', '{"tracking":"DPD-DE11020","promotion":"Black Friday"}'),
('ORD-2025-11003', 12, '2025-11-08', 'delivered',  2249.40,  'OzPower Distributors, 200 George St, Sydney NSW 2000', '{"tracking":"AUSPOST-AU11030","note":"Summer season stock"}'),
('ORD-2025-11004', 9,  '2025-11-11', 'delivered',  4499.25,  'Nihon Power Trading, 2-1 Nakanoshima, Osaka', '{"tracking":"YAMATO-JP11040","promotion":"Singles Day"}'),
('ORD-2025-11005', 18, '2025-11-14', 'delivered',  1949.40,  'MegaCharge India, MG Road, Bangalore 560001', '{"tracking":"DELHIVERY-IN11050","note":"Diwali clearance follow-up"}'),
('ORD-2025-11006', 1,  '2025-11-18', 'delivered',  8997.00,  'PowerHub America, 2055 Gateway Pl, San Jose, CA 95134', '{"tracking":"UPS-1Z999AA11060","note":"Holiday bulk order"}'),
('ORD-2025-11007', 15, '2025-11-20', 'delivered',  2699.40,  'Abu Dhabi Tech Mall, Al Wahda Mall, Abu Dhabi', '{"tracking":"ARAMEX-AE11070","note":"National Day promo"}'),
('ORD-2025-11008', 5,  '2025-11-22', 'delivered',  1399.60,  'UK Mobile Accessories, 100 Deansgate, Manchester M3 2GP', '{"tracking":"DPD-UK11080","note":"Christmas prep"}'),
('ORD-2025-11009', 20, '2025-11-25', 'delivered',  2099.40,  'Paris Mobile Accessories, 55 Rue de Rivoli, Paris 75001', '{"tracking":"COLISSIMO-FR11090","note":"Amazon FR FBA"}'),
('ORD-2025-11010', 13, '2025-11-28', 'cancelled',  1049.70,  'Aussie Gadgets Online, 500 Collins St, Melbourne VIC 3000', '{"cancel_reason":"Budget revised"}'),
-- Dec 2025 (10 orders)
('ORD-2025-12001', 2,  '2025-12-01', 'delivered',  5399.10,  'TechDirect USA, 350 5th Ave, New York, NY 10001', '{"tracking":"FEDEX-US12010","promotion":"Holiday season"}'),
('ORD-2025-12002', 11, '2025-12-04', 'delivered',  1999.60,  'Rio Tech, Av Rio Branco 156, Rio de Janeiro', '{"tracking":"SEDEX-BR12020","note":"Year-end restock"}'),
('ORD-2025-12003', 17, '2025-12-07', 'delivered',  3449.25,  'K-Power Distribution, 456 Itaewon-ro, Yongsan-gu, Seoul', '{"tracking":"CJ-KR12030","note":"Christmas gift bundles"}'),
('ORD-2025-12004', 6,  '2025-12-10', 'delivered',  4199.30,  'ElektroMarkt GmbH, Alexanderplatz 5, 10115 Berlin', '{"tracking":"DPD-DE12040","promotion":"Weihnachten sale"}'),
('ORD-2025-12005', 19, '2025-12-13', 'delivered',  1749.30,  'Delhi Power Mart, Connaught Place, New Delhi 110001', '{"tracking":"BLUEDART-IN12050","note":"Winter sale"}'),
('ORD-2025-12006', 14, '2025-12-16', 'delivered',  7198.80,  'Gulf Electronics, Office 501, JAFZA One, Dubai', '{"tracking":"DHL-AE12060","note":"Year-end mega order"}'),
('ORD-2025-12007', 4,  '2025-12-19', 'delivered',  1199.60,  'London Power Solutions, 100 Bishopsgate, London EC2N 4AG', '{"tracking":"RM-GB12070","note":"Gift season"}'),
('ORD-2025-12008', 8,  '2025-12-22', 'delivered',  2999.25,  'Akihabara Electronics, 1-1 Kanda, Chiyoda-ku, Tokyo', '{"tracking":"JP-POST-12080","promotion":"Year-end sale"}'),
('ORD-2025-12009', 1,  '2025-12-26', 'delivered',  6599.10,  'PowerHub America, 2055 Gateway Pl, San Jose, CA 95134', '{"tracking":"UPS-1Z999AA12090","promotion":"After-Christmas sale"}'),
('ORD-2025-12010', 10, '2025-12-28', 'delivered',  849.80,   'Brasil Energia Digital, Av Paulista 1000, Sao Paulo', '{"tracking":"SEDEX-BR12100","note":"Small reorder"}'),
-- Jan 2026 (8 orders)
('ORD-2026-01001', 7,  '2026-01-03', 'delivered',  3299.45,  'TechWelt, Marienplatz 1, 80331 Munich', '{"tracking":"DPD-DE01010","note":"New year first order"}'),
('ORD-2026-01002', 3,  '2026-01-06', 'delivered',  2399.60,  'BrightCharge, 1100 S Hope St, Los Angeles, CA 90015', '{"tracking":"FEDEX-US01020","note":"CES 2026 demo stock"}'),
('ORD-2026-01003', 12, '2026-01-10', 'delivered',  3599.30,  'OzPower Distributors, 200 George St, Sydney NSW 2000', '{"tracking":"AUSPOST-AU01030","note":"Australia Day promo prep"}'),
('ORD-2026-01004', 16, '2026-01-13', 'shipped',    1799.25,  'Seoul Smart Devices, 123 Teheran-ro, Gangnam-gu, Seoul', '{"tracking":"CJ-KR01040"}'),
('ORD-2026-01005', 14, '2026-01-16', 'delivered',  8998.80,  'Gulf Electronics, Office 501, JAFZA One, Dubai', '{"tracking":"DHL-AE01050","note":"Q1 distribution stock"}'),
('ORD-2026-01006', 2,  '2026-01-20', 'delivered',  2599.30,  'TechDirect USA, 350 5th Ave, New York, NY 10001', '{"tracking":"FEDEX-US01060"}'),
('ORD-2026-01007', 9,  '2026-01-23', 'delivered',  1599.60,  'Nihon Power Trading, 2-1 Nakanoshima, Osaka', '{"tracking":"YAMATO-JP01070","note":"Valentine prep"}'),
('ORD-2026-01008', 5,  '2026-01-27', 'shipped',    2249.55,  'UK Mobile Accessories, 100 Deansgate, Manchester M3 2GP', '{"tracking":"DPD-UK01080"}'),
-- Feb 2026 (7 orders)
('ORD-2026-02001', 1,  '2026-02-05', 'delivered',  4499.25,  'PowerHub America, 555 Market St, San Jose, CA 95113', '{"tracking":"UPS-1Z999AA02010","note":"Valentine promo"}'),
('ORD-2026-02002', 6,  '2026-02-10', 'delivered',  2799.30,  'ElektroMarkt GmbH, Alexanderplatz 5, 10115 Berlin', '{"tracking":"DPD-DE02020"}'),
('ORD-2026-02003', 18, '2026-02-13', 'delivered',  3499.45,  'MegaCharge India, MG Road, Bangalore 560001', '{"tracking":"DELHIVERY-IN02030","note":"Republic Day follow-up"}'),
('ORD-2026-02004', 20, '2026-02-17', 'shipped',    1599.60,  'Paris Mobile Accessories, 55 Rue de Rivoli, Paris 75001', '{"tracking":"COLISSIMO-FR02040"}'),
('ORD-2026-02005', 17, '2026-02-20', 'confirmed',  4199.30,  'K-Power Distribution, 456 Itaewon-ro, Yongsan-gu, Seoul', '{"note":"Awaiting payment confirmation"}'),
('ORD-2026-02006', 11, '2026-02-24', 'delivered',  1749.50,  'Rio Tech, Av Rio Branco 156, Rio de Janeiro', '{"tracking":"SEDEX-BR02060"}'),
('ORD-2026-02007', 13, '2026-02-27', 'shipped',    899.70,   'Aussie Gadgets Online, 500 Collins St, Melbourne VIC 3000', '{"tracking":"AUSPOST-AU02070"}'),
-- Mar 2026 (7 orders)
('ORD-2026-03001', 4,  '2026-03-03', 'delivered',  2999.25,  'London Power Solutions, 100 Bishopsgate, London EC2N 4AG', '{"tracking":"RM-GB03010"}'),
('ORD-2026-03002', 8,  '2026-03-07', 'shipped',    4799.10,  'Akihabara Electronics, 1-1 Kanda, Chiyoda-ku, Tokyo', '{"tracking":"JP-POST-03020","note":"Spring collection"}'),
('ORD-2026-03003', 19, '2026-03-11', 'confirmed',  2099.40,  'Delhi Power Mart, Connaught Place, New Delhi 110001', '{"note":"Pending shipment"}'),
('ORD-2026-03004', 14, '2026-03-15', 'pending',    5999.00,  'Gulf Electronics, Office 501, JAFZA One, Dubai', '{"note":"Large order under review"}'),
('ORD-2026-03005', 3,  '2026-03-19', 'shipped',    3899.30,  'BrightCharge, 1100 S Hope St, Los Angeles, CA 90015', '{"tracking":"FEDEX-US03050"}'),
('ORD-2026-03006', 7,  '2026-03-22', 'confirmed',  5399.10,  'TechWelt, Marienplatz 1, 80331 Munich', '{"note":"Quarterly framework order"}'),
('ORD-2026-03007', 1,  '2026-03-27', 'pending',    1999.00,  'PowerHub America, 2055 Gateway Pl, San Jose, CA 95134', '{"note":"New product trial order"}');

-- ========== Order line items (100+) ==========

-- Oct 2025
INSERT INTO order_items (order_id, product_id, quantity, unit_price) VALUES
(1,  2, 100, 19.99),               -- ORD-10001: 10K Classic x100 + 5K Slim x100
(1,  1, 100, 5.99),
(2,  3,  60, 29.99),               -- ORD-10002: 10K PD x60
(3,  5,  30, 59.99),               -- ORD-10003: 20K PD65W x30 + 10K Wireless x25
(3, 10,  25, 35.99),
(4,  4,  80, 34.99),               -- ORD-10004: 20K Standard x80 + 30K Station x10
(4, 11,  10, 89.99),
(5,  3,  40, 29.99),               -- ORD-10005: 10K PD x40 + 5K MagSafe x30
(5,  9,  30, 39.99),
(6,  2,  50, 19.99),               -- ORD-10006: 10K Classic x50 + 5K Cable x30
(6, 12,  30, 22.99),
(7,  8,  45, 29.99),               -- ORD-10007: 3K MagSafe x45 + 10K Transparent x40
(7, 13,  40, 27.99),
(8,  1,  40, 12.99),               -- ORD-10008 (cancelled): 5K Slim x40 + 10K Classic x10
(8,  2,  10, 19.99),

-- Nov 2025
(9,  5, 100, 59.99),               -- ORD-11001: 20K PD65W x100
(10, 4,  60, 34.99),               -- ORD-11002: 20K Standard x60 + 10K PD x40
(10, 3,  40, 29.99),
(11, 3,  30, 29.99),               -- ORD-11003: 10K PD x30 + 5K Solar x30
(11, 6,  30, 24.99),
(12, 5,  50, 59.99),               -- ORD-11004: 20K PD65W x50 + 10K Wireless x25
(12,10,  25, 35.99),
(13, 9,  30, 39.99),               -- ORD-11005: 5K MagSafe x30 + 10K Classic x30
(13, 2,  30, 19.99),
(14,11,  50, 89.99),               -- ORD-11006: 30K Station x50 + 20K PD65W x50
(14, 5,  50, 59.99),
(15,15,  50, 32.99),               -- ORD-11007: Designer x50 + 10K Transparent x30
(15,13,  30, 27.99),
(16, 1,  80, 12.99),               -- ORD-11008: 5K Slim x80 + 5K Cable x20
(16,12,  20, 22.99),
(17, 3,  40, 29.99),               -- ORD-11009: 10K PD x40 + 5K MagSafe x20
(17, 9,  20, 39.99),
(18, 7,  30, 39.99),               -- ORD-11010 (cancelled): 10K Solar x30

-- Dec 2025
(19, 5,  50, 59.99),               -- ORD-12001: 20K PD65W x50 + 10K PD x60
(19, 3,  60, 29.99),
(20,14,  40, 49.99),               -- ORD-12002: 20K Rugged x40
(21, 8,  60, 29.99),               -- ORD-12003: 3K MagSafe x60 + 5K MagSafe x25
(21, 9,  25, 39.99),
(22,11,  30, 89.99),               -- ORD-12004: 30K Station x30 + 10K Wireless x30
(22,10,  30, 35.99),
(23, 1, 100, 12.99),               -- ORD-12005: 5K Slim x100 + 10K Classic x25
(23, 2,  25, 19.99),
(24, 4, 100, 34.99),               -- ORD-12006: 20K Standard x100 + 20K PD65W x40
(24, 5,  40, 59.99),
(25,12,  40, 22.99),               -- ORD-12007: 5K Cable x40 + 5K Slim x20
(25, 1,  20, 12.99),
(26, 9,  45, 39.99),               -- ORD-12008: 5K MagSafe x45 + 3K MagSafe x30
(26, 8,  30, 29.99),
(27, 5,  60, 59.99),               -- ORD-12009: 20K PD65W x60 + 10K PD x80
(27, 3,  80, 29.99),
(28, 2,  30, 19.99),               -- ORD-12010: 10K Classic x30 + 5K Slim x20
(28, 1,  20, 12.99),

-- Jan 2026
(29, 4,  45, 34.99),               -- ORD-01001: 20K Standard x45 + 10K PD x40
(29, 3,  40, 29.99),
(30, 5,  40, 59.99),               -- ORD-01002: 20K PD65W x40
(31,14,  40, 49.99),               -- ORD-01003: 20K Rugged x40 + 10K Solar x20 + 5K Solar x20
(31, 7,  20, 39.99),
(31, 6,  20, 24.99),
(32, 9,  30, 39.99),               -- ORD-01004: 5K MagSafe x30 + 3K MagSafe x15
(32, 8,  15, 29.99),
(33, 4, 100, 34.99),               -- ORD-01005: 20K Standard x100 + 30K Station x50 + 20K PD65W x5
(33,11,  50, 89.99),
(33, 5,   5, 59.99),
(34, 3,  50, 29.99),               -- ORD-01006: 10K PD x50 + 10K Wireless x20
(34,10,  20, 35.99),
(35,13,  40, 27.99),               -- ORD-01007: 10K Transparent x40 + 5K Slim x40
(35, 1,  40, 12.99),
(36, 5,  25, 59.99),               -- ORD-01008: 20K PD65W x25 + 10K PD x20 + 5K Cable x15
(36, 3,  20, 29.99),
(36,12,  15, 22.99),

-- Feb 2026
(37, 5,  50, 59.99),               -- ORD-02001: 20K PD65W x50 + 10K Wireless x25
(37,10,  25, 35.99),
(38, 4,  50, 34.99),               -- ORD-02002: 20K Standard x50 + 10K PD x20
(38, 3,  20, 29.99),
(39,11,  20, 89.99),               -- ORD-02003: 30K Station x20 + 20K PD65W x15 + 10K PD x20
(39, 5,  15, 59.99),
(39, 3,  20, 29.99),
(40, 9,  40, 39.99),               -- ORD-02004: 5K MagSafe x40
(41,14,  50, 49.99),               -- ORD-02005: 20K Rugged x50 + 10K Solar x30
(41, 7,  30, 39.99),
(42, 2,  50, 19.99),               -- ORD-02006: 10K Classic x50 + 5K Slim x50
(42, 1,  50, 12.99),
(43,15,  20, 32.99),               -- ORD-02007: Designer x20 + 5K Slim x10
(43, 1,  10, 12.99),

-- Mar 2026
(44, 9,  45, 39.99),               -- ORD-03001: 5K MagSafe x45 + 3K MagSafe x30
(44, 8,  30, 29.99),
(45, 5,  60, 59.99),               -- ORD-03002: 20K PD65W x60 + 10K PD x20
(45, 3,  20, 29.99),
(46, 3,  40, 29.99),               -- ORD-03003: 10K PD x40 + 10K Classic x30
(46, 2,  30, 19.99),
(47,11,  50, 89.99),               -- ORD-03004: 30K Station x50 + 20K PD65W x10
(47, 5,  10, 59.99),
(48, 5,  30, 59.99),               -- ORD-03005: 20K PD65W x30 + 10K PD x40
(48, 3,  40, 29.99),
(49, 4, 100, 34.99),               -- ORD-03006: 20K Standard x100 + 10K Wireless x30 + 5K Cable x10
(49,10,  30, 35.99),
(49,12,  10, 22.99),
(50, 2, 100, 19.99);               -- ORD-03007: 10K Classic x100

-- Refresh materialized view
REFRESH MATERIALIZED VIEW monthly_dashboard;
