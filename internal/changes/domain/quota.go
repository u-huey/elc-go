package domain

import (
	"fmt"
	"net/http"
)

const (
	MaxMCPWritesPerDay = 50
	MaxMCPOpen         = 20
)

type MCPUsage struct {
	WritesToday int
	Open        int
}

func (u MCPUsage) Check(opensNew bool) error {
	switch {
	case u.WritesToday >= MaxMCPWritesPerDay:
		return fail(http.StatusTooManyRequests, "LIMIT_REACHED", fmt.Sprintf("đã đủ %d đề xuất hôm nay, mai gửi tiếp", MaxMCPWritesPerDay))
	case opensNew && u.Open >= MaxMCPOpen:
		return fail(http.StatusTooManyRequests, "LIMIT_REACHED", fmt.Sprintf("đang có %d yêu cầu mở, chờ duyệt bớt hoặc rút bớt", MaxMCPOpen))
	}
	return nil
}
