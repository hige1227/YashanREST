-- ==============================================
-- Phase 1A: Powerbank Overseas Sales — Schema
-- Demo: PostgREST auto-generates REST API from tables
-- ==============================================

-- Customers (overseas distributors/retailers)
CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    country VARCHAR(60) NOT NULL,
    channel VARCHAR(50),
    contact JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

COMMENT ON TABLE customers IS 'Overseas customer/distributor';
COMMENT ON COLUMN customers.country IS 'Country: US / UK / Germany / Japan / Brazil / Australia / UAE / South Korea / India / France';
COMMENT ON COLUMN customers.channel IS 'Channel: Amazon / Retail / Distributor / E-commerce';
COMMENT ON COLUMN customers.contact IS 'Contact info JSON: {"phone","email","address"}';

-- Products (powerbank product line)
CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    sku VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    category VARCHAR(50),
    specs JSONB,
    unit_price DECIMAL(10,2),
    status VARCHAR(20) DEFAULT 'active'
);

COMMENT ON TABLE products IS 'Powerbank product catalog';
COMMENT ON COLUMN products.specs IS 'Product specs JSONB: {"capacity","output","weight","features",...}';

-- Sales orders
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    order_no VARCHAR(50) UNIQUE NOT NULL,
    customer_id INT REFERENCES customers(id),
    order_date DATE NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    total_amount DECIMAL(12,2),
    shipping_address TEXT,
    extra JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

COMMENT ON TABLE orders IS 'Sales orders';
COMMENT ON COLUMN orders.status IS 'Status: pending / confirmed / shipped / delivered / cancelled';
COMMENT ON COLUMN orders.extra IS 'Extra JSONB: tracking number, notes, promotion, etc.';

-- Order line items
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INT REFERENCES orders(id) ON DELETE CASCADE,
    product_id INT REFERENCES products(id),
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price DECIMAL(10,2) NOT NULL,
    subtotal DECIMAL(12,2) GENERATED ALWAYS AS (quantity * unit_price) STORED
);

COMMENT ON TABLE order_items IS 'Order line items';
COMMENT ON COLUMN order_items.subtotal IS 'Auto-calculated: quantity * unit_price';

-- Indexes
CREATE INDEX idx_orders_customer ON orders (customer_id);
CREATE INDEX idx_orders_date ON orders (order_date);
CREATE INDEX idx_orders_status ON orders (status);
CREATE INDEX idx_orders_extra ON orders USING GIN (extra);
CREATE INDEX idx_order_items_order ON order_items (order_id);
CREATE INDEX idx_order_items_product ON order_items (product_id);
CREATE INDEX idx_products_category ON products (category);
CREATE INDEX idx_products_specs ON products USING GIN (specs);
CREATE INDEX idx_customers_country ON customers (country);

-- Auto-update updated_at trigger
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_orders_updated_at
    BEFORE UPDATE ON orders
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at();
