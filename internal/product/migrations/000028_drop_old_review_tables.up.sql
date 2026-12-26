DO $$
DECLARE
    waiting  bigint;
    history  bigint;
BEGIN
    SELECT count(*) INTO waiting FROM products WHERE status IN ('draft', 'proposed');
    SELECT (SELECT count(*) FROM product_revisions) + (SELECT count(*) FROM product_rejections) INTO history;
    IF waiting > 0 OR history > 0 THEN
        RAISE EXCEPTION 'Không xoá bảng duyệt cũ: còn % sản phẩm draft/proposed, % dòng trong product_revisions và product_rejections. Xử lý hết rồi chạy lại.', waiting, history;
    END IF;
END $$;

DROP TABLE product_rejections;
DROP TABLE product_revisions;
DROP TYPE product_revision_status;
