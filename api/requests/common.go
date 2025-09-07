package requests

import (
	"strings"
	"time"
)

const customLayout = "2006-01-02 15:04:05"

type CustomTime time.Time

func (ct *CustomTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" {
		return nil
	}
	t, err := time.ParseInLocation(customLayout, s, time.Local)
	if err != nil {
		return err
	}
	*ct = CustomTime(t)
	return nil
}

func (ct *CustomTime) UnmarshalText(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" {
		return nil
	}
	t, err := time.ParseInLocation(customLayout, s, time.Local)
	if err != nil {
		return err
	}
	*ct = CustomTime(t)
	return nil
}
