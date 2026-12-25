ALTER TABLE products ADD COLUMN rejection_reason text;
UPDATE products p SET rejection_reason = (
    SELECT r.reason FROM product_rejections r
    WHERE r.product_id = p.id AND r.revision_id IS NULL
    ORDER BY r.rejected_at DESC, r.id LIMIT 1
) WHERE p.status IN ('draft', 'proposed');
