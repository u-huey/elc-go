# Luồng sản phẩm: trạng thái, quyền, đường đọc

Mọi đường ghi đi qua pool chờ duyệt (#174, `architecture/approval/02-adr-0004-pool-cho-duyet.md`). Không vai nào lưu thẳng, kể cả `super_admin`.

## a. Sơ đồ trạng thái

```mermaid
stateDiagram-v2
    [*] --> published: duyệt yêu cầu tạo
    published --> archived: duyệt yêu cầu ngừng bán
    archived --> published: duyệt yêu cầu mở bán
```

Xoá mềm và khôi phục là cột `deleted_at`, độc lập với trạng thái. `draft` và `proposed` không còn đường nào tạo ra.

| Yêu cầu | Route | Action trong pool |
|---|---|---|
| Tạo | `POST /products` | `create` |
| Sửa | `PUT /products/{id}` | `update` |
| Xoá mềm | `DELETE /products/{id}` | `delete` |
| Khôi phục | `POST /products/{id}/restore` | `restore` |
| Ngừng bán | `POST /products/{id}/archive` | `archive` |
| Mở bán | `POST /products/{id}/unarchive` | `unarchive` |

- Cả sáu route cần `content:write` và trả `202 {change_id, entity_id}`. Bảng `products` chưa đổi.
- Xem, sửa, duyệt, trả về, rút: `/changes`. Duyệt cần `users.can_approve`, không được là người đã viết hoặc sửa yêu cầu.
- Mỗi sản phẩm tối đa một yêu cầu mở. Gửi tiếp thì yêu cầu mới ghi đè cả hành động lẫn payload của yêu cầu đang mở.

## b. Sequence

### b1. Gửi và duyệt

```mermaid
sequenceDiagram
    actor NV as Người soạn
    actor QT as Người duyệt
    participant API as Go
    participant DB as Postgres
    participant U as bảng urls (trigger)
    NV->>API: PUT /products/{id}
    API->>DB: chạy thử rồi rollback, lưu content_changes pending
    API-->>NV: 202 {change_id, entity_id}
    QT->>API: POST /changes/{change_id}/approve {version}
    API->>DB: một transaction: ghi products, đánh dấu applied
    DB->>U: trigger: đổi slug thì slug cũ thành redirect (308)
```

Nội dung gốc đã đổi từ lúc gửi: `409 BASE_CHANGED`. Trùng đường dẫn hoặc dữ liệu không còn hợp lệ: `409 APPLY_FAILED`, sản phẩm giữ nguyên, yêu cầu vẫn `pending`.

### b3. Khách đọc trang công khai

```mermaid
sequenceDiagram
    actor K as Khách
    participant N as Next (proxy)
    participant U as bảng urls
    participant API as Go /products
    K->>N: GET /san-pham/{slug}
    N->>U: tra đường dẫn (bản trong bộ nhớ, Go đẩy qua /routing-stream)
    alt dòng live
        N->>API: GET /products/slug/{slug}
        API-->>N: sản phẩm published
        N-->>K: 200
    else draft, không có dòng
        N-->>K: 404
    end
```

Phía Next thuộc repo `elc-temp`, không kiểm trong tài liệu này; luật 4 trong `CLAUDE.md` mô tả hành vi. Go phục vụ `/routing-stream` chỉ trên 127.0.0.1 (redirect/presentation/routing_handler.go:16-19).

### b4. Đường đọc của người chưa đăng nhập (sau sửa #93)

```mermaid
sequenceDiagram
    actor K as Khách / token không có content:write
    participant R as routes.go (OptionalAuth)
    participant H as handler
    participant DB as Postgres
    K->>R: GET /products, /count, /slug/{slug}, /{id}; POST /by-ids
    R->>H: gắn role nếu token hợp lệ; token sai hoặc thiếu thì coi là khách
    alt danh sách, count
        H->>DB: filter ép status=published, include_deleted=false (bỏ ?status=)
    else theo id, slug
        H->>DB: đọc theo id/slug
        H-->>K: 404 nếu không phải published
    else by-ids
        H-->>K: bỏ các sản phẩm không phải published
    end
```

Nguồn: `OptionalAuth` routes.go:14-23; `isStaff` handler.go:155; `publicFilter` handler.go:163; `visibleTo` handler.go:172; áp dụng handler.go:194, 214, 235, 251, 272-280. Facet, total, search dùng chung filter nên cùng bị ép. Lý do chọn handler thay vì repo: repo không biết ai đang hỏi; quy tắc "ai thấy gì" nằm một chỗ cạnh `isStaff`; hằng trạng thái chỉ ở `domain.ProductStatusPublished`. Test: `internal/product/presentation/handler_test.go`. Nhân viên (`content:write`) và admin vẫn thấy mọi trạng thái.

Chỗ khác đã kiểm: `capacity_siblings` tự lọc published (infrastructure/capacity_sibling_repository.go:57); sitemap và noindex đi qua `urls.status='live'` (redirect/infrastructure/sitemap_repository.go:58-63); số đếm contentvar và recently-viewed đã thêm lọc published trong #93.

## c. Điểm đã biết (chỉ ghi, chưa sửa)

1. `PUT` có `variants` thì xoá cả cây rồi chèn lại, nên `product_variants.id` đổi mỗi lần duyệt. API không trả `cost_price`, nên payload không gửi `cost_price` thì giá vốn bị xoá.
2. Xoá mềm và khôi phục không đổi `status`: sản phẩm `published` khôi phục xong là `published`.
3. Script SQL chạy tay vẫn ghi thẳng, không qua pool.
