# ADR-0004: thay đổi nội dung đi qua pool chờ duyệt

Trạng thái: chủ dự án duyệt đợt 1 (#174), 12/2026. Thay luật "admin lưu thẳng" cho các module đã chuyển.

## Bối cảnh
Lưu trong admin là web đổi ngay, không ai xem lại.

## Quyết định
- Tạo, sửa, xoá, khôi phục (sản phẩm có thêm ngừng bán, mở bán) ghi vào `content_changes`. Bảng thật chỉ đổi khi người khác duyệt.
- Mỗi nội dung một yêu cầu mở; chỉ tác giả của nó gửi thêm hoặc sửa được, người khác nhận 409 `OPEN_BY_OTHER`.
- Quyền duyệt là cột `users.can_approve`, chỉ super_admin cấp, đọc từ database mỗi lần duyệt.
- Không ai duyệt hay trả về yêu cầu mình đã viết hoặc sửa. Use case chặn và database chặn (`content_changes_no_self_approval`).
- Module nối vào bằng hai hàm: `Snapshot` và `Apply`, đều nhận `db.Querier`. `Apply` và đánh dấu `applied` chung một transaction.
- Module có payload tự do (sản phẩm) thêm `Normalize`: bỏ khoá lạ cả lúc gửi lẫn lúc sửa, nên người duyệt thấy đúng thứ được áp.
- Kiểm dữ liệu lúc gửi là chạy `Apply` rồi huỷ transaction, không viết bộ kiểm thứ hai.
- Sản phẩm: duyệt tạo là đăng luôn (`published`), id chính là `entity_id`.
- Bản gốc đổi: so `Snapshot` hiện tại với bản lưu lúc gửi (`before`).
- Gửi có điều kiện (`SubmitInput.Guard`, cho MCP), kiểm trong transaction ghi yêu cầu: đã có yêu cầu mở của mình thì 409 `OPEN_EXISTS`, muốn sửa phải gửi đúng `change_id` và `version`. Trừ tạo mới, phải gửi `updated_at` đã đọc (`faq_order`: danh sách id đã đọc), lệch thì 409 `BASE_CHANGED`. Rút qua MCP kiểm `version`. REST không dùng các điều kiện này.
- `via` (`admin` hoặc `mcp`) ở yêu cầu và từng sự kiện cho biết gửi từ đâu. Yêu cầu đã có lần gửi hay sửa qua MCP thì giữ `mcp`, kể cả khi sau đó sửa trên admin. Giá trị do code đặt, client không gửi được.

## Hệ quả
- `Apply` chỉ được ghi vào database qua `db.Querier` được đưa: gọi ra ngoài (mail, R2) sẽ chạy cả lúc kiểm thử.
- Script SQL chạy tay vẫn ghi thẳng, không qua pool.
- Ai giữ super_admin tạo được tài khoản thứ hai rồi tự duyệt. Chấp nhận khi chỉ chủ dự án giữ super_admin.
- Chi nhánh, kênh liên hệ, chuyển hướng đã vào pool (đợt 5). Content-variables chỉ đọc nên không có gì để duyệt.
- Chuyển hướng: nháp, xem trước, bỏ nháp, khôi phục phiên bản vẫn ghi thẳng vì không đổi trang công khai. Đưa nháp lên là yêu cầu `redirect_release` (`entity_id` cố định `00000000-0000-4000-8000-000000000002`), quyết định 410 là `url_decision` (`entity_id` là md5 của đường dẫn).
- Người viết dòng nháp nào cũng là tác giả của lần đưa lên, không duyệt được. Nháp đổi sau khi gửi thì `BASE_CHANGED`. Phiên bản và lịch sử đứng tên người duyệt.
- Redirect tự sinh do đổi slug vẫn có hiệu lực ngay khi yêu cầu đổi slug được duyệt.
- Danh mục, nhóm, thương hiệu, thuộc tính đã vào pool (đợt 3). Tạo trùng slug với danh mục hoặc nhóm đã xoá vẫn hồi sinh dòng cũ: `entity_id` của yêu cầu là dòng đó.
- Tin, trang tĩnh, trang Tất cả sản phẩm, dịch vụ, dự án, loại công trình, trang công suất, FAQ đã vào pool (đợt 4). Trang Tất cả sản phẩm chỉ sửa, `entity_id` cố định `00000000-0000-4000-8000-000000000001`. FAQ xoá hẳn, không khôi phục.
- Đổi thứ tự FAQ là một yêu cầu `faq_order` cho cả danh sách của một chủ sở hữu (`entity_id` là id chủ sở hữu). Danh sách hoặc câu hỏi đổi sau khi gửi thì `BASE_CHANGED`.
- Đổi thứ tự, đăng, nổi bật của dự án cũng là yêu cầu sửa, gộp vào yêu cầu sửa đang mở.
