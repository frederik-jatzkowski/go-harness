SELECT orders.id, orders.customer, COUNT(order_lines.order_id)
FROM orders
LEFT JOIN order_lines ON order_lines.order_id = orders.id
WHERE orders.id = ?
GROUP BY orders.id, orders.customer;
