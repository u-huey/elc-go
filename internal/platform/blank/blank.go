package blank

func ToNil(s *string) *string {
	if s != nil && *s == "" {
		return nil
	}
	return s
}
