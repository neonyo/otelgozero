package otelgozero

import (
	"bytes"
	jsoniter "github.com/json-iterator/go"
	"sync"
)

var (
	json       = jsoniter.ConfigCompatibleWithStandardLibrary
	bufferPool = sync.Pool{
		New: func() interface{} {
			return &bytes.Buffer{}
		},
	}
)

func FastHeaderToJSON(m map[string][]string) (string, error) {
	// 从池中获取 buffer
	buf := bufferPool.Get().(*bytes.Buffer)
	defer bufferPool.Put(buf)
	defer buf.Reset() // 重要：使用后重置

	// 使用 jsoniter 直接编码到 buffer
	encoder := json.NewEncoder(buf)
	encoder.SetEscapeHTML(false) // 禁用 HTML 转义，提升性能

	if err := encoder.Encode(m); err != nil {
		return "", err
	}

	// 直接返回 buffer 的字符串，避免额外分配
	return buf.String(), nil
}
