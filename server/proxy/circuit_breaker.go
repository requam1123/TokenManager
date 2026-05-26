// Package proxy 提供 HTTP 转发、熔断器和故障转移功能
package proxy

import (
	"sync"
	"time"
)

// CircuitBreaker 每个供应商独立的熔断器
// 状态机: Closed（正常）→ Open（熔断，拒绝请求）→ HalfOpen（探测恢复）
// 连续 threshold 次失败后熔断，openDuration 后进入 HalfOpen 探测状态。
type CircuitBreaker struct {
	mu            sync.RWMutex
	failureCounts map[string]int       // provider ID → 连续失败次数
	openUntil     map[string]time.Time // provider ID → 熔断截止时间
	threshold     int                  // 连续失败多少次触发熔断
	openDuration  time.Duration        // 熔断持续时间
}

// NewCircuitBreaker 创建熔断器
// threshold: 连续失败次数阈值
// openDuration: 熔断持续时间
func NewCircuitBreaker(threshold int, openDuration time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		failureCounts: make(map[string]int),
		openUntil:     make(map[string]time.Time),
		threshold:     threshold,
		openDuration:  openDuration,
	}
}

// Allow 检查该供应商是否允许请求通过
// 返回 false 表示熔断中（Open 状态），true 表示正常或探测中（HalfOpen）
func (cb *CircuitBreaker) Allow(providerID string) bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	until, ok := cb.openUntil[providerID]
	if !ok {
		return true
	}
	if time.Now().After(until) {
		return true // 熔断期已过，进入 HalfOpen 探测状态
	}
	return false // 仍在熔断期（Open 状态）
}

// RecordSuccess 记录成功，重置失败计数和熔断状态
func (cb *CircuitBreaker) RecordSuccess(providerID string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	delete(cb.failureCounts, providerID)
	delete(cb.openUntil, providerID)
}

// RecordFailure 记录失败，达到阈值则开启熔断
func (cb *CircuitBreaker) RecordFailure(providerID string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCounts[providerID]++
	if cb.failureCounts[providerID] >= cb.threshold {
		cb.openUntil[providerID] = time.Now().Add(cb.openDuration)
		cb.failureCounts[providerID] = 0 // 重置，到期后进入 HalfOpen 探测
	}
}
