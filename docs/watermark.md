# Đóng logo và tên miền lên ảnh công trình

Áp dụng cho object `projects/` trong bucket công khai. Ảnh gốc nằm ở `originals/projects/` trong bucket riêng.

- Ảnh mới: API tự lưu bản gốc rồi mới công khai bản đã đóng. Không lưu được bản gốc thì không công khai gì.
- Ảnh cũ: chạy trên server, trong thư mục compose.

```sh
docker compose exec elc-go watermark apply
docker compose exec elc-go watermark apply -write
docker compose exec elc-go watermark restore
docker compose exec elc-go watermark restore -write
```

Không có `-write` thì chỉ đọc và in ra. `apply` luôn đóng từ bản gốc đã lưu, nên chạy lại không đóng chồng.

`restore` bỏ qua ảnh không còn trong bucket công khai. Thay tay một object ngay trên R2 thì phải thay cả bản gốc ở `originals/`, nếu không `apply` và `restore` sẽ ghi đè bằng bản cũ.

Sau khi ghi: purge cache Cloudflare cho `img.dienmayelc.com.vn` và `dienmayelc.com.vn/_next/image`. Cache ảnh của Next trên server và cache trình duyệt tự làm mới sau tối đa 4 giờ.

Xem thử trên máy, chỉ tải ảnh công khai (cần `cwebp`):

```sh
go run ./cmd/watermark preview -urls urls.txt -out /tmp/wm
```

Bucket riêng không được có luật tự xoá trùm lên `originals/`.
