package diagnostics

import (
	"context"
	"errors"
	"testing"
	"time"

	ctypes "github.com/cometbft/cometbft/rpc/core/types"
)

type fakeReader struct { catchingUp, failHealth, block bool; calls int }
func (f *fakeReader) Status(ctx context.Context) (*ctypes.ResultStatus,error) {
	f.calls++
	if f.block { <-ctx.Done(); return nil,ctx.Err() }
	return &ctypes.ResultStatus{SyncInfo:ctypes.SyncInfo{LatestBlockHeight:42,CatchingUp:f.catchingUp}},nil
}
func (f *fakeReader) Health(context.Context) (*ctypes.ResultHealth,error) {
	f.calls++
	if f.failHealth { return nil,errors.New("private remote error") }
	return &ctypes.ResultHealth{},nil
}
func (f *fakeReader) NumUnconfirmedTxs(context.Context) (*ctypes.ResultUnconfirmedTxs,error) {
	f.calls++
	return &ctypes.ResultUnconfirmedTxs{Total:0},nil
}
func TestCollect(t *testing.T) {
	for _, catching := range []bool{false,true} {
		f := &fakeReader{catchingUp:catching,failHealth:catching}
		ctx,cancel := context.WithTimeout(context.Background(),time.Second)
		r := Collect(ctx,f); cancel()
		if r.Status.Value==nil || r.Status.Value.CatchingUp!=catching || r.Status.Value.LatestHeight!=42 {t.Fatalf("status: %+v",r.Status)}
		if r.Mempool.Value==nil || *r.Mempool.Value!=0 || f.calls!=3 {t.Fatalf("mempool: %+v",r.Mempool)}
		if catching && (r.Health.Value!=nil || r.Health.Error!="rpc failed") {t.Fatalf("health: %+v",r.Health)}
		if !catching && (r.Health.Value==nil || !*r.Health.Value) {t.Fatalf("health: %+v",r.Health)}
	}
}
func TestDeadlineSkipsRemainingQueries(t *testing.T) {
	f:=&fakeReader{block:true}
	ctx,cancel:=context.WithTimeout(context.Background(),time.Millisecond);defer cancel()
	r:=Collect(ctx,f)
	if f.calls>1 || r.Status.Value!=nil || r.Health.Value!=nil || r.Mempool.Value!=nil || r.Mempool.Error=="" {t.Fatalf("unexpected report: %+v calls=%d",r,f.calls)}
}
