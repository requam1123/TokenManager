package handlers

import (
	"errors"
	"fmt"
)

// 代理路由阶段的标准错误，用于向客户端返回有意义的错误消息。
var (
	errNoProviders   = errors.New("没有可用的上游供应商")
	errModelNotFound = errors.New("该模型未在任何供应商的可用模型列表中")
)

// errProviderUnavailable 在指定供应商名不存在或已禁用时返回。
func errProviderUnavailable(name string) error {
	return fmt.Errorf("供应商 %s 不可用", name)
}
