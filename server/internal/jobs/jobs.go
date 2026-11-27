// Package jobs menjalankan pekerjaan latar: polling status bayar, kedaluwarsa tagihan,
// pengingat & siklus masa aktif. Setara antrian asynq (lihat README); pada multi-instance,
// setiap tick mengambil lock Redis (SET NX) agar hanya satu instance yang menjalankan.
package jobs

import (
	"context"
	"log/slog"
	"time"

	"undangan-niskala/server/internal/payment"
)

type Locker interface {
	TryLock(name string, ttl time.Duration) bool
}

type NoLock struct{}

func (NoLock) TryLock(string, time.Duration) bool { return true }

type Runner struct {
	Pay  *payment.Service
	Log  *slog.Logger
	Lock Locker
}

func (r *Runner) every(ctx context.Context, name string, d time.Duration, fn func(context.Context)) {
	go func() {
		t := time.NewTicker(d)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if r.Lock.TryLock("job:"+name, d) {
					func() {
						defer func() {
							if v := recover(); v != nil {
								r.Log.Error("job panic", "job", name, "err", v)
							}
						}()
						fn(ctx)
					}()
				}
			}
		}
	}()
}

func (r *Runner) Start(ctx context.Context) {
	r.every(ctx, "poll-payments", 30*time.Second, r.Pay.PollPending)
	r.every(ctx, "expire-bills", 5*time.Minute, func(c context.Context) {
		if n := r.Pay.ExpireBills(c); n > 0 {
			r.Log.Info("tagihan kedaluwarsa", "jumlah", n)
		}
	})
	r.every(ctx, "lifecycle", time.Hour, func(c context.Context) {
		rem, exp, pur := r.Pay.Lifecycle(c)
		r.Log.Info("siklus undangan", "pengingat", rem, "expired", exp, "dihapus", pur)
	})
}
