# Cách làm việc

Áp dụng cho mọi người và AI.

## Một việc đi như thế nào

Mỗi việc là một issue, một nhánh, một PR. Đợt nhiều việc thì gom vào một milestone.

1. **Issue.** Hai dòng: `Việc` và `Xong khi`.
2. **Nhánh** `feat/N-ten` hoặc `fix/N-ten`.
3. **Code**, diff khoảng 200 dòng. Xoá hoặc di chuyển code thuần để PR riêng.
4. **PR** đủ bốn mục Problem, Change, Scope, Verification, có `Closes #N` và bằng chứng.
5. **CI xanh**, gồm job `pr-check`.
6. **Agent sạch review**, chỉ nhận diff và spec.
7. **Squash merge** và xoá nhánh bằng label `land`, xem [Land](#land). Review sạch thì AI tự gộp rồi báo một dòng.

**Merge vào `main` là deploy lên server thật**, trừ PR chỉ đổi file `.md` hoặc thư mục `docs/`.

Commit và tiêu đề PR theo [Conventional Commits](https://www.conventionalcommits.org/). Không có `Co-Authored-By` hay dòng nhắc tới AI.

## Land

Review sạch thì agent chạy, trong checkout của repo:

```
.github/scripts/land.sh <PR> <SHA đầy đủ đã review>
```

Script ghi comment SHA đã review, gắn label `land`, chờ mọi check xanh trên đúng SHA đó rồi squash merge. Nhánh tự xoá. PR draft, conflict, từ fork, check đỏ hoặc head đã đổi thì không gộp.

- Gắn `land` là đồng ý gộp, **kể cả PR có deploy**: merge chạy bằng tài khoản trên máy nên deploy chạy như gộp tay. Chủ dự án muốn đọc trước thì dặn agent không chạy script.
- Push commit mới thì workflow `land-reset` gỡ label: review lại rồi chạy lại lệnh.
- Đang chờ mà muốn dừng: gỡ label `land`.
- Gắn label bằng tay trên web không làm PR tự gộp; không có server nào gộp thay.

## Type và label của issue

Dùng chung cho `elc-go` và `elc-temp`. Mỗi issue có **một type**, **ít nhất một `area:`**, **một `priority:`**.

**Type**, xét từ trên xuống, khớp thì dừng:

1. `Bug`: đang sai hoặc không an toàn.
2. `Feature`: thêm hoặc đổi thứ khách, nhân viên hoặc API client nhìn thấy.
3. `Task`: còn lại (refactor, docs, hạ tầng, quy trình, công cụ vận hành nội bộ).

**Vùng** chia theo nghiệp vụ, không theo module:

| Label | Module hiện có |
|---|---|
| `area:catalog` | product, brand, category, group, attribute, attribute-definition, project-type, product-line, catalog, search |
| `area:content` | news, page, hp-page, faq, contact, branch, service, project, review, contentvar |
| `area:leads` | inquiry, event, adsconversion, recently-viewed |
| `area:seo` | redirect, urls, mcp; cả sitemap, llms.txt, `platform/seo` |
| `area:auth` | auth, admin-users, oauth |
| `area:platform` | changes, platform, upload, settings, dashboard (code dùng chung) |
| `area:ops` | CI, VPS, quy trình |
| `area:ui` | design system, component dùng chung |

PR thêm, xoá hoặc đổi tên module phải sửa bảng này. Cần bỏ một vùng thì đổi tên hoặc gộp label, đừng xoá.

**Ưu tiên:** `priority:high` đang hại người dùng, dữ liệu hoặc bảo mật; `priority:medium` làm trong đợt hiện tại; `priority:low` để sau.

**Thêm khi đúng:** `refactor`, `docs`, `security`, `performance`, `dependencies`, `database` (đổi bảng hoặc cột), `breaking-change`, `needs-decision`, `blocked`.

Không làm hoặc trùng thì đóng issue kèm lý do. Chỉ thêm label mới khi có vài issue cần nó.

**Việc lớn** (định tuyến, migration, auth, bảo mật, deploy/CI/VPS, xoá dữ liệu): ghi trong issue hiện chạy thế nào, khó ở đâu, định đổi gì; chờ duyệt rồi mới sửa.

- API đổi hành vi phải tương thích ngược: hành vi mới bật bằng header, client cũ không đổi.
- Việc phải chờ chuyển xong giao diện mới: gắn nhãn `cho-chuyen-doi`, theo dõi ở u-huey/elc-temp#171.
- PR xếp chồng: đổi base PR con sang `main` trước khi xoá nhánh cha, không thì GitHub tự đóng PR con.
- Sau khi merge, người mở PR theo dõi và báo kết quả.

## Bằng chứng

Verification ghi: kiểm bằng cách nào, thấy gì. "Test pass" một mình không tính.

Kết quả lệnh trong khối code, fail trước rồi pass sau. Deploy thì thêm kết quả lệnh kiểm trên bản chạy thật.

- Ảnh tải lên PR (`gh pr edit N --attach './sau.png#Sau'`), không commit vào repo, không chụp dữ liệu khách.
- Một PR một vấn đề. Dọn code và lỗi thứ hai đi PR riêng.
- Test chạy code thật, không chép logic vào trong test. Chỉ giữ test bắt được lỗi thật ở chỗ đắt: auth, tiền, mất hoặc hỏng dữ liệu, migration.

## Lỗ hổng bảo mật

Không ghi chi tiết vào issue hay PR. Làm theo [SECURITY.md](SECURITY.md).

## Code

- **Không viết comment** trong code, script và cấu hình mới hoặc đang sửa. Đặt tên cho rõ; lý do thì viết trong commit message. Ngoại lệ: shebang, chỉ thị cho công cụ (`@ts-expect-error`, `//go:build`, `//go:embed`), header giấy phép.
- Viết thẳng: ít tầng, không thêm abstraction khi chỉ có một chỗ dùng.
- Docs sai vì thay đổi của mình thì sửa trong cùng PR.
- Trước khi mở PR: `go build ./... && go vet ./... && go test ./...`

## Chặn đẩy thẳng `main`

GitHub gói Free không bảo vệ được `main` của repo private, nên có hai lớp:

- Trên máy, **mỗi người bật một lần sau khi clone**: `git config core.hooksPath .githooks`
- Trên GitHub Actions: commit không đến từ PR đã merge thì không được deploy.

Hai lớp này chặn nhầm lẫn, không chặn được người cố tình lách.

### Deploy bị chặn vì có commit đẩy thẳng

Mọi lần deploy sau đó đều đỏ, kể cả khi đã revert, vì commit vẫn nằm trong lịch sử. Cách gỡ:

1. Đọc commit mà log của `verify` nêu tên. Nội dung sai thì revert bằng một PR và merge trước.
2. Vào Actions → Deploy to VPS → Run workflow trên `main`. Lần chạy tay này không kiểm PR.
3. Sau khi nó xanh, các PR tiếp theo deploy bình thường.

Chỉ chạy tay khi đã đọc hết những gì sắp lên server.

## Rollback

Revert PR bằng một PR mới rồi merge. Migration phải tương thích ngược để bản cũ chạy được trên schema mới. `migrate down` tới baseline sẽ xoá bảng thật: không chạy trên production. Đổi tên thư mục module làm mất lịch sử migration (bảng `schema_migrations_<tên>`): chép `(version, dirty)` sang bảng mới ở cả dev và production trước khi deploy.

thử land push
