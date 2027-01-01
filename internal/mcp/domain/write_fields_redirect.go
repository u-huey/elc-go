package domain

var (
	redirectFields = []WriteField{
		{Name: "from_path", Kind: "text", Actions: onCreate, RequiredFor: onCreate, Note: "đường dẫn cũ trong website, bắt đầu bằng /, không có ? hay #; không đổi được sau khi tạo"},
		{Name: "to_path", Kind: "text", Actions: onSave, RequiredFor: onCreate, Note: "đường dẫn trong website bắt đầu bằng /, không có ? hay #; hoặc link https ngoài website"},
		{Name: "note", Kind: "text", Actions: onSave},
		{Name: "is_active", Kind: "boolean", Actions: []string{actionUpdate}, Note: "chỉ nhận khi đã có chuyển hướng đang chạy"},
	}
	releaseFields = []WriteField{
		{Name: "expected_draft", Kind: "text", Actions: []string{actionUpdate}, RequiredFor: []string{actionUpdate}, Note: "chép nguyên draft_digest từ get type redirect_release"},
		{Name: "note", Kind: "text", Actions: []string{actionUpdate}, Note: "ghi chú của phiên bản"},
	}
)
