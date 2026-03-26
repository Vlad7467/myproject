package proxy

import (
    "math/rand"
    "sync"
    "time"
)

type Balancer struct {
    backends []string
    mu       sync.Mutex
    current  int
}

func NewBalancer(backends []string) *Balancer {
    return &Balancer{
        backends: backends,
        current:  rand.Intn(len(backends)),
    }
}

func (b *Balancer) Next() string {
    b.mu.Lock()
    defer b.mu.Unlock()
    next := b.backends[b.current]
    b.current = (b.current + 1) % len(b.backends)
    return next
}

func (b *Balancer) Rotate() {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.current = rand.Intn(len(b.backends))
}
