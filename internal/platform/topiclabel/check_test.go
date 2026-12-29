package topiclabel

import "testing"

func TestValidate(t *testing.T) {
	known := append([]Option{{"he:may-lanh", "Máy lạnh"}, {"hang:daikin", "Daikin"}}, fixed...)
	cases := map[string]struct {
		list []string
		ok   bool
	}{
		"mỗi loại một nhãn": {[]string{"he:may-lanh", "hang:daikin", "chu-de:ma-loi", "khong-gian:nha-o"}, true},
		"nhiều không gian":  {[]string{"khong-gian:nha-o", "khong-gian:van-phong"}, true},
		"ngoài danh sách":   {[]string{"he:tivi"}, false},
		"hai chủ đề":        {[]string{"chu-de:ma-loi", "chu-de:su-dung"}, false},
		"lặp":               {[]string{"hang:daikin", "hang:daikin"}, false},
	}
	for name, c := range cases {
		if err := validate(c.list, known); (err == nil) != c.ok {
			t.Errorf("%s: validate(%v) = %v", name, c.list, err)
		}
	}
}

func TestCheckOwnRejectsDerivedLabels(t *testing.T) {
	if CheckOwn([]string{"chu-de:chon-mua", "khong-gian:nha-o"}) != nil {
		t.Error("chủ đề và không gian phải được nhận")
	}
	if CheckOwn([]string{"he:may-lanh"}) == nil || CheckOwn([]string{"hang:daikin"}) == nil {
		t.Error("he và hang phải bị từ chối")
	}
}
