# elc-go

API (Go, Postgres) của dienmayelc.com.vn. Giao diện ở [elc-temp](https://github.com/u-huey/elc-temp).

## Chạy từ máy trắng

Cần Git, Go 1.26+, Docker và `make`.

```sh
git clone https://github.com/u-huey/elc-go && cd elc-go
git config core.hooksPath .githooks

docker run -d --name elc-dev-pg -e POSTGRES_USER=elc -e POSTGRES_PASSWORD=elc -e POSTGRES_DB=elc \
  -p 127.0.0.1:5432:5432 postgres:17-alpine

go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.1
export PATH="$(go env GOPATH)/bin:$PATH"

sed -e 's/<POSTGRES_PASSWORD>/elc/' -e 's/?sslmode=disable//' \
  -e 's#^APP_BASE_URL=.*#APP_BASE_URL=http://localhost:3100#' .env.example > .env

until docker exec elc-dev-pg pg_isready -h 127.0.0.1 -U elc; do sleep 1; done
make migrate-up-all
go run ./cmd/server
```

Terminal khác: `curl localhost:8090/readyz` trả `{"status":"ok"}`.

- Cổng 5432 đã bận thì đổi cổng ở cả lệnh `docker run` và `DATABASE_URL` trong `.env`.
- `DATABASE_URL` trong `.env` không được có `?sslmode=...`: `Makefile` tự nối tham số, có sẵn thì migration lỗi.
- Database trống, chưa có sản phẩm hay bài viết.
- Chưa cấu hình SMTP: link đăng nhập nằm trong log của API.
- Chưa cấu hình R2: tải ảnh và file sẽ lỗi.

Tạo tài khoản super_admin:

```sh
ADMIN_EMAIL=you@example.com ADMIN_NAME=Dev make seed-admin
```

## Đọc tiếp

- [Cách làm việc, deploy, rollback](CONTRIBUTING.md)
- [Kiến trúc](docs/architecture/tong-quan.md) và [ADR định tuyến](docs/architecture/routing/)
- [Đề xuất (RFC)](docs/rfc/)
- [Backup và khôi phục](docs/backup-restore.md), [cảnh báo sự cố](docs/alerts.md)
- [Báo lỗ hổng bảo mật](SECURITY.md)
