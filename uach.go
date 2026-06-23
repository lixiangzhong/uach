package uach

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/dunglas/httpsfv"
)

// Brand 代表一个浏览器品牌与对应的版本
type Brand struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ClientHints 声明全部可收集的字段，自动通过 tag 绑定 HTTP 头部名称
type ClientHints struct {
	Brands          []Brand `ch:"Sec-Ch-Ua"`
	Mobile          bool    `ch:"Sec-Ch-Ua-Mobile"`
	Platform        string  `ch:"Sec-Ch-Ua-Platform"`
	PlatformVersion string  `ch:"Sec-Ch-Ua-Platform-Version"`
	Arch            string  `ch:"Sec-Ch-Ua-Arch"`
	Bitness         string  `ch:"Sec-Ch-Ua-Bitness"`
	Model           string  `ch:"Sec-Ch-Ua-Model"`
	FullVersionList []Brand `ch:"Sec-Ch-Ua-Full-Version-List"`
}

type fieldInfo struct {
	index      int
	headerName string
	kind       reflect.Kind
}

var cachedFields []fieldInfo

func init() {
	typ := reflect.TypeOf(ClientHints{})
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		headerName := field.Tag.Get("ch")
		if headerName != "" {
			cachedFields = append(cachedFields, fieldInfo{
				index:      i,
				headerName: headerName,
				kind:       field.Type.Kind(),
			})
		}
	}
}

// Parse 从 http.Header 中提取并解析所有的 Client Hints 字段
func Parse(header http.Header) (*ClientHints, error) {
	ch := &ClientHints{}
	val := reflect.ValueOf(ch).Elem()

	for _, info := range cachedFields {
		// 检查 Header 是否存在，如果不存在则跳过并保持零值（高熵字段默认没有）
		if len(header.Values(info.headerName)) == 0 {
			continue
		}

		fieldVal := val.Field(info.index)

		switch info.kind {
		case reflect.Slice:
			brands, err := parseBrands(header.Values(info.headerName))
			if err != nil {
				return nil, fmt.Errorf("parse header %s error: %w", info.headerName, err)
			}
			fieldVal.Set(reflect.ValueOf(brands))
		case reflect.Bool:
			b, err := parseBool(header.Values(info.headerName))
			if err != nil {
				return nil, fmt.Errorf("parse header %s error: %w", info.headerName, err)
			}
			fieldVal.SetBool(b)
		case reflect.String:
			s, err := parseString(header.Values(info.headerName))
			if err != nil {
				return nil, fmt.Errorf("parse header %s error: %w", info.headerName, err)
			}
			fieldVal.SetString(s)
		}
	}

	return ch, nil
}

// ParseRequest 是 Parse 的便捷辅助函数，直接从 *http.Request 中解析
func ParseRequest(r *http.Request) (*ClientHints, error) {
	return Parse(r.Header)
}

// SetAcceptCH 向响应头中写入 Accept-CH，用于指示浏览器在后续请求中主动附带高熵字段
func SetAcceptCH(w http.ResponseWriter) {
	w.Header().Set("Accept-CH", "Sec-Ch-Ua-Arch, Sec-Ch-Ua-Bitness, Sec-Ch-Ua-Full-Version-List, Sec-Ch-Ua-Model, Sec-Ch-Ua-Platform-Version")
}

func parseBrands(values []string) ([]Brand, error) {
	list, err := httpsfv.UnmarshalList(values)
	if err != nil {
		return nil, err
	}
	brands := make([]Brand, 0, len(list))
	for _, member := range list {
		var item *httpsfv.Item
		switch m := member.(type) {
		case *httpsfv.Item:
			item = m
		case httpsfv.Item:
			item = &m
		default:
			continue
		}

		var name string
		switch v := item.Value.(type) {
		case string:
			name = v
		case httpsfv.Token:
			name = string(v)
		default:
			continue
		}
		var version string
		if val, ok := item.Params.Get("v"); ok {
			switch v := val.(type) {
			case string:
				version = v
			case httpsfv.Token:
				version = string(v)
			}
		}
		brands = append(brands, Brand{Name: name, Version: version})
	}
	return brands, nil
}

func parseBool(values []string) (bool, error) {
	item, err := httpsfv.UnmarshalItem(values)
	if err != nil {
		return false, err
	}
	b, ok := item.Value.(bool)
	if !ok {
		return false, fmt.Errorf("expected boolean value, got %T", item.Value)
	}
	return b, nil
}

func parseString(values []string) (string, error) {
	item, err := httpsfv.UnmarshalItem(values)
	if err != nil {
		return "", err
	}
	switch v := item.Value.(type) {
	case string:
		return v, nil
	case httpsfv.Token:
		return string(v), nil
	default:
		return "", fmt.Errorf("expected string or token value, got %T", item.Value)
	}
}
