DROP VIEW v_products;

CREATE VIEW v_products AS
SELECT
    p.id,
    p.name,
    p.price,
    p.member_price,
    p.member_only,
    p.borrow_only,
    p.summary,
    p.description,
    p.details,
    p.category_id,
    p.inventory,
    p.cart_limit,
    p.tax_code,
    p.featured,
    p.negotiable,
    p.sort_order,
    c.slug AS category_slug,
    p.created_at,
    p.status
FROM products p
LEFT JOIN categories c ON p.category_id = c.id
WHERE p.status <> 'archived';
