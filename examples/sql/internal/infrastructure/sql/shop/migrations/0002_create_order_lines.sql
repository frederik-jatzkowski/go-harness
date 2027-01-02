CREATE TABLE order_lines (
    order_id INTEGER NOT NULL REFERENCES orders (id),
    product  TEXT    NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);
