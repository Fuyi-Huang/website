// Package openapi 内嵌各服务的 OpenAPI 契约，供路由契约测试（pkg/apicontract）读取。
// 前端通过 openapi-typescript 从同一文件生成类型，保证前后端字段一致。
package openapi

import _ "embed"

//go:embed plan.yaml
var Plan []byte

//go:embed portal.yaml
var Portal []byte
