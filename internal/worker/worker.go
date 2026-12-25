package worker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
	"hookrelay/internal/feature/hookrelay/repository"
	"hookrelay/internal/feature/hookrelay/service"
)

type Store interface {
	Claim(context.Context) (*repository.Job, error)
	Complete(context.Context, repository.Job, int, string, string, bool) error
	RecoverStuck(context.Context) error
}
type Pool struct {
	store  Store
	client *http.Client
	count  int
	poll   time.Duration
	log    *zap.Logger
}

func New(s Store, count int, poll, timeout time.Duration, l *zap.Logger) *Pool {
	return &Pool{store: s, count: count, poll: poll, client: &http.Client{Timeout: timeout}, log: l}
}
func (p *Pool) Run(ctx context.Context) {
	if e := p.store.RecoverStuck(ctx); e != nil {
		p.log.Error("recover stuck deliveries", zap.Error(e))
	}
	var wg sync.WaitGroup
	for i := 0; i < p.count; i++ {
		wg.Add(1)
		go func(id int) { defer wg.Done(); p.loop(ctx, id) }(i + 1)
	}
	<-ctx.Done()
	wg.Wait()
}
func (p *Pool) loop(ctx context.Context, id int) {
	ticker := time.NewTicker(p.poll)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		j, e := p.store.Claim(ctx)
		if e != nil {
			if ctx.Err() != nil {
				return
			}
			p.log.Error("claim delivery", zap.Error(e))
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			continue
		}
		if j == nil {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			continue
		}
		p.deliver(ctx, *j, id)
	}
}
func (p *Pool) deliver(ctx context.Context, j repository.Job, wid int) {
	body := []byte(fmt.Sprintf("{\"event_type\":%q,\"payload\":%s}", j.EventType, j.Payload))
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, j.URL, bytes.NewReader(body))
	if e == nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-HookRelay-Signature", service.Signature(body, j.Secret))
		req.Header.Set("User-Agent", "HookRelay/1.0")
	}
	status := 0
	response := ""
	errText := ""
	if e == nil {
		var resp *http.Response
		resp, e = p.client.Do(req)
		if e == nil {
			status = resp.StatusCode
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			response = string(b)
			if status < 200 || status >= 300 {
				errText = fmt.Sprintf("receiver returned HTTP %d", status)
			}
		}
	}
	if e != nil {
		errText = e.Error()
	}
	success := e == nil && status >= 200 && status < 300
	completionCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if ce := p.store.Complete(completionCtx, j, status, response, errText, success); ce != nil {
		p.log.Error("complete delivery", zap.Int64("delivery_id", j.ID), zap.Error(ce))
	}
	p.log.Info("delivery processed", zap.Int("worker_id", wid), zap.Int64("delivery_id", j.ID), zap.Int("http_status", status), zap.Bool("success", success))
}
