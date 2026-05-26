package proxy

import (
	"errors"
	"testing"
	"time"
)

// TestCircuitBreakerAllowsInitially 新建的熔断器应该允许所有请求
func TestCircuitBreakerAllowsInitially(t *testing.T) {
	cb := NewCircuitBreaker(3, 30*time.Second)
	if !cb.Allow("provider-1") {
		t.Error("初始状态应该允许请求通过")
	}
}

// TestCircuitBreakerOpensAfterThreshold 连续失败达到阈值后进入 Open 状态
func TestCircuitBreakerOpensAfterThreshold(t *testing.T) {
	cb := NewCircuitBreaker(3, 30*time.Second)
	id := "provider-x"

	cb.RecordFailure(id)
	cb.RecordFailure(id)
	if !cb.Allow(id) {
		t.Error("2 次失败（阈值 3）不应该触发熔断")
	}

	cb.RecordFailure(id) // 第 3 次触发
	if cb.Allow(id) {
		t.Error("达到阈值后应该拒绝请求")
	}
}

// TestCircuitBreakerRecovery 熔断期过后应该恢复（HalfOpen）
func TestCircuitBreakerRecovery(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)
	id := "provider-y"

	cb.RecordFailure(id)
	cb.RecordFailure(id)
	if cb.Allow(id) {
		t.Error("熔断期内应该拒绝")
	}

	time.Sleep(60 * time.Millisecond)
	if !cb.Allow(id) {
		t.Error("熔断期过后应该允许（HalfOpen 探测）")
	}
}

// TestCircuitBreakerResetOnSuccess 成功后重置失败计数
func TestCircuitBreakerResetOnSuccess(t *testing.T) {
	cb := NewCircuitBreaker(3, 30*time.Second)
	id := "provider-z"

	cb.RecordFailure(id)
	cb.RecordFailure(id)
	cb.RecordSuccess(id) // 重置

	cb.RecordFailure(id)
	cb.RecordFailure(id)
	// 虽然总共 4 次失败，但被 success 打断，应该还差 1 次
	if !cb.Allow(id) {
		t.Error("success 重置后不应该熔断")
	}
}

// TestCircuitBreakerIndependentProviders 不同供应商状态独立
func TestCircuitBreakerIndependentProviders(t *testing.T) {
	cb := NewCircuitBreaker(2, 30*time.Second)

	cb.RecordFailure("p1")
	cb.RecordFailure("p1") // p1 熔断

	if cb.Allow("p1") {
		t.Error("p1 应该被熔断")
	}
	if !cb.Allow("p2") {
		t.Error("p2 不应该受 p1 影响")
	}
}

// TestForwardWithRetrySkipsOpenCircuit 被熔断的供应商应该被跳过
func TestForwardWithRetrySkipsOpenCircuit(t *testing.T) {
	cb := NewCircuitBreaker(1, 30*time.Second)
	cb.RecordFailure("bad-provider") // 立即熔断

	providers := []ProviderInfo{
		{ID: "bad-provider", Name: "Bad"},
		{ID: "good-provider", Name: "Good"},
	}

	callOrder := []string{}
	result, err := ForwardWithRetry(providers, cb, func(p ProviderInfo) (*ForwardResult, error) {
		callOrder = append(callOrder, p.ID)
		if p.ID == "bad-provider" {
			return nil, errors.New("should not be called")
		}
		return &ForwardResult{ProviderID: p.ID}, nil
	})

	if err != nil {
		t.Fatalf("ForwardWithRetry 失败: %v", err)
	}
	if result.ProviderID != "good-provider" {
		t.Errorf("应该路由到 good-provider，实际路由到 %s", result.ProviderID)
	}
	if len(callOrder) != 1 || callOrder[0] != "good-provider" {
		t.Errorf("被熔断的供应商不应该被调用，调用顺序: %v", callOrder)
	}
}

// TestForwardWithRetryAllFail 所有供应商失败时返回最后一个错误
func TestForwardWithRetryAllFail(t *testing.T) {
	providers := []ProviderInfo{
		{ID: "p1", Name: "P1"},
		{ID: "p2", Name: "P2"},
	}

	_, err := ForwardWithRetry(providers, nil, func(p ProviderInfo) (*ForwardResult, error) {
		return nil, errors.New("fail-" + p.ID)
	})

	if err == nil {
		t.Error("所有供应商失败时应该返回错误")
	}
	if err.Error() != "fail-p2" {
		t.Errorf("应该返回最后一个错误，得到: %v", err)
	}
}

// TestForwardWithRetryEmpty 无供应商时返回错误
func TestForwardWithRetryEmpty(t *testing.T) {
	_, err := ForwardWithRetry(nil, nil, func(p ProviderInfo) (*ForwardResult, error) {
		return &ForwardResult{}, nil
	})
	if err == nil {
		t.Error("无供应商时应该返回错误")
	}
}
