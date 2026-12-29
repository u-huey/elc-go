package topiclabel

type Option struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

const (
	categoryPrefix = "he:"
	brandPrefix    = "hang:"
	topicPrefix    = "chu-de:"
)

var fixed = []Option{
	{"chu-de:chon-mua", "Chọn mua"},
	{"chu-de:su-dung", "Sử dụng"},
	{"chu-de:ve-sinh-bao-tri", "Vệ sinh, bảo trì"},
	{"chu-de:ma-loi", "Mã lỗi"},
	{"chu-de:thiet-ke-thi-cong", "Thiết kế, thi công"},
	{"chu-de:khong-khi-suc-khoe", "Không khí, sức khoẻ"},
	{"chu-de:tiet-kiem-dien", "Tiết kiệm điện"},
	{"chu-de:nha-thong-minh", "Nhà thông minh"},
	{"khong-gian:nha-o", "Nhà ở"},
	{"khong-gian:van-phong", "Văn phòng"},
	{"khong-gian:nha-hang-cafe", "Nhà hàng, cà phê"},
	{"khong-gian:khach-san", "Khách sạn"},
	{"khong-gian:cua-hang", "Cửa hàng"},
	{"khong-gian:giai-tri-the-thao", "Giải trí, thể thao"},
	{"khong-gian:truong-y-te", "Trường học, y tế"},
	{"khong-gian:nha-xuong", "Nhà xưởng"},
}
