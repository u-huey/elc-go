package application

import (
	"encoding/json"
	"strings"
)

var confirmedBy = map[string]string{"faq": "question", "contact": "value", "branch": "name"}

func confirmName(in Proposal, current json.RawMessage) error {
	field := confirmedBy[in.Type]
	if field == "" {
		return nil
	}
	var item map[string]any
	if err := json.Unmarshal(current, &item); err != nil {
		return err
	}
	name, _ := item[field].(string)
	if strings.TrimSpace(in.ConfirmName) != strings.TrimSpace(name) {
		return invalid("confirm_name: " + in.Type + " xoá là mất hẳn, gõ lại đúng " + field + " để xác nhận")
	}
	return nil
}
