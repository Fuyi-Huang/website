package database

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// StringSlice 用于 MySQL JSON 列存储字符串数组：nil 写入为 [] 且序列化为 []，避免前端收到 null。
type StringSlice []string

func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]string(s))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (s *StringSlice) Scan(value any) error {
	if value == nil {
		*s = StringSlice{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("unsupported type for StringSlice")
	}

	if len(bytes) == 0 {
		*s = StringSlice{}
		return nil
	}

	var arr []string
	if err := json.Unmarshal(bytes, &arr); err != nil {
		return err
	}
	if arr == nil {
		arr = []string{}
	}
	*s = StringSlice(arr)
	return nil
}

func (s StringSlice) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(s))
}

func (StringSlice) GormDataType() string {
	return "json"
}
