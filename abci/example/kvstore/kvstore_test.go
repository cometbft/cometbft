package kvstore

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/libs/service"

	abcicli "github.com/cometbft/cometbft/abci/client"
	abciserver "github.com/cometbft/cometbft/abci/server"
	"github.com/cometbft/cometbft/abci/types"
	cryptoencoding "github.com/cometbft/cometbft/crypto/encoding"
)

const (
	testKey   = "abc"
	testValue = "def"
)

func TestKVStoreKV(t *testing.T) {
	ctx := t.Context()

	kvstore := NewInMemoryApplication()
	tx := []byte(testKey + ":" + testValue)
	testKVStore(ctx, t, kvstore, tx, testKey, testValue)
	tx = []byte(testKey + "=" + testValue)
	testKVStore(ctx, t, kvstore, tx, testKey, testValue)
}

func testKVStore(ctx context.Context, t *testing.T, app types.Application, tx []byte, key, value string) {
	checkTxResp, err := app.CheckTx(ctx, &types.RequestCheckTx{Tx: tx})
	require.NoError(t, err)
	require.Equal(t, uint32(0), checkTxResp.Code)

	ppResp, err := app.PrepareProposal(ctx, &types.RequestPrepareProposal{Txs: [][]byte{tx}})
	require.NoError(t, err)
	require.Len(t, ppResp.Txs, 1)
	req := &types.RequestFinalizeBlock{Height: 1, Txs: ppResp.Txs}
	ar, err := app.FinalizeBlock(ctx, req)
	require.NoError(t, err)
	require.Equal(t, 1, len(ar.TxResults))
	require.False(t, ar.TxResults[0].IsErr())
	// commit
	_, err = app.Commit(ctx, &types.RequestCommit{})
	require.NoError(t, err)

	info, err := app.Info(ctx, &types.RequestInfo{})
	require.NoError(t, err)
	require.NotZero(t, info.LastBlockHeight)

	// make sure query is fine
	resQuery, err := app.Query(ctx, &types.RequestQuery{
		Path: "/store",
		Data: []byte(key),
	})
	require.NoError(t, err)
	require.Equal(t, CodeTypeOK, resQuery.Code)
	require.Equal(t, key, string(resQuery.Key))
	require.Equal(t, value, string(resQuery.Value))
	require.EqualValues(t, info.LastBlockHeight, resQuery.Height)

	// make sure proof is fine
	resQuery, err = app.Query(ctx, &types.RequestQuery{
		Path:  "/store",
		Data:  []byte(key),
		Prove: true,
	})
	require.NoError(t, err)
	require.EqualValues(t, CodeTypeOK, resQuery.Code)
	require.Equal(t, key, string(resQuery.Key))
	require.Equal(t, value, string(resQuery.Value))
	require.EqualValues(t, info.LastBlockHeight, resQuery.Height)
}

func TestPersistentKVStoreEmptyTX(t *testing.T) {
	ctx := t.Context()

	kvstore := NewPersistentApplication(t.TempDir())
	tx := []byte("")
	reqCheck := types.RequestCheckTx{Tx: tx}
	resCheck, err := kvstore.CheckTx(ctx, &reqCheck)
	require.NoError(t, err)
	require.Equal(t, resCheck.Code, CodeTypeInvalidTxFormat)

	txs := make([][]byte, 0, 4)
	txs = append(txs, []byte("key=value"), []byte("key:val"), []byte(""), []byte("kee=value"))
	reqPrepare := types.RequestPrepareProposal{Txs: txs, MaxTxBytes: 10 * 1024}
	resPrepare, err := kvstore.PrepareProposal(ctx, &reqPrepare)
	require.NoError(t, err)
	require.Equal(t, len(reqPrepare.Txs)-1, len(resPrepare.Txs), "Empty transaction not properly removed")
}

func TestPersistentKVStoreKV(t *testing.T) {
	ctx := t.Context()

	kvstore := NewPersistentApplication(t.TempDir())
	key := testKey
	value := testValue
	testKVStore(ctx, t, kvstore, NewTx(key, value), key, value)
}

func TestPersistentKVStoreInfo(t *testing.T) {
	ctx := t.Context()

	kvstore := NewPersistentApplication(t.TempDir())
	require.NoError(t, InitKVStore(ctx, kvstore))
	height := int64(0)

	resInfo, err := kvstore.Info(ctx, &types.RequestInfo{})
	require.NoError(t, err)
	if resInfo.LastBlockHeight != height {
		t.Fatalf("expected height of %d, got %d", height, resInfo.LastBlockHeight)
	}

	// make and apply block
	height = int64(1)
	hash := []byte("foo")
	if _, err := kvstore.FinalizeBlock(ctx, &types.RequestFinalizeBlock{Hash: hash, Height: height}); err != nil {
		t.Fatal(err)
	}

	_, err = kvstore.Commit(ctx, &types.RequestCommit{})
	require.NoError(t, err)

	resInfo, err = kvstore.Info(ctx, &types.RequestInfo{})
	require.NoError(t, err)
	require.Equal(t, height, resInfo.LastBlockHeight)
}

// add a validator, remove a validator, update a validator
func TestValUpdates(t *testing.T) {
	ctx := t.Context()

	kvstore := NewInMemoryApplication()

	// init with some validators
	total := 10
	nInit := 5
	vals := RandVals(total)
	// initialize with the first nInit
	_, err := kvstore.InitChain(ctx, &types.RequestInitChain{
		Validators: vals[:nInit],
	})
	require.NoError(t, err)

	vals1, vals2 := vals[:nInit], kvstore.getValidators()
	valsEqual(t, vals1, vals2)

	var v1, v2, v3 types.ValidatorUpdate

	// add some validators
	v1, v2 = vals[nInit], vals[nInit+1]
	diff := []types.ValidatorUpdate{v1, v2}
	tx1 := MakeValSetChangeTx(v1.PubKey, v1.Power)
	tx2 := MakeValSetChangeTx(v2.PubKey, v2.Power)

	makeApplyBlock(ctx, t, kvstore, 1, diff, tx1, tx2)

	vals1, vals2 = vals[:nInit+2], kvstore.getValidators()
	valsEqual(t, vals1, vals2)

	// remove some validators
	v1, v2, v3 = vals[nInit-2], vals[nInit-1], vals[nInit]
	v1.Power = 0
	v2.Power = 0
	v3.Power = 0
	diff = []types.ValidatorUpdate{v1, v2, v3}
	tx1 = MakeValSetChangeTx(v1.PubKey, v1.Power)
	tx2 = MakeValSetChangeTx(v2.PubKey, v2.Power)
	tx3 := MakeValSetChangeTx(v3.PubKey, v3.Power)

	makeApplyBlock(ctx, t, kvstore, 2, diff, tx1, tx2, tx3)

	vals1 = append(vals[:nInit-2], vals[nInit+1]) //nolint: gocritic
	vals2 = kvstore.getValidators()
	valsEqual(t, vals1, vals2)

	// update some validators
	v1 = vals[0]
	if v1.Power == 5 {
		v1.Power = 6
	} else {
		v1.Power = 5
	}
	diff = []types.ValidatorUpdate{v1}
	tx1 = MakeValSetChangeTx(v1.PubKey, v1.Power)

	makeApplyBlock(ctx, t, kvstore, 3, diff, tx1)

	vals1 = append([]types.ValidatorUpdate{v1}, vals1[1:]...)
	vals2 = kvstore.getValidators()
	valsEqual(t, vals1, vals2)
}

func TestCheckTx(t *testing.T) {
	ctx := t.Context()
	kvstore := NewInMemoryApplication()

	val := RandVal()

	testCases := []struct {
		expCode uint32
		tx      []byte
	}{
		{CodeTypeOK, NewTx("hello", "world")},
		{CodeTypeInvalidTxFormat, []byte("hello")},
		{CodeTypeOK, []byte("space:jam")},
		{CodeTypeInvalidTxFormat, []byte("=hello")},
		{CodeTypeInvalidTxFormat, []byte("hello=")},
		{CodeTypeOK, []byte("a=b")},
		{CodeTypeInvalidTxFormat, []byte("val=hello")},
		{CodeTypeInvalidTxFormat, []byte("val=hi!5")},
		{CodeTypeOK, MakeValSetChangeTx(val.PubKey, 10)},
	}

	for idx, tc := range testCases {
		resp, err := kvstore.CheckTx(ctx, &types.RequestCheckTx{Tx: tc.tx})
		require.NoError(t, err, idx)
		fmt.Println(string(tc.tx))
		require.Equal(t, tc.expCode, resp.Code, idx)
	}
}

func TestClientServer(t *testing.T) {
	ctx := t.Context()
	// set up socket app
	kvstore := NewInMemoryApplication()
	client, _, err := makeClientServer(t, kvstore, "kvstore-socket", "socket")
	require.NoError(t, err)
	runClientTests(ctx, t, client)

	// set up grpc app
	kvstore = NewInMemoryApplication()
	gclient, _, err := makeClientServer(t, kvstore, t.TempDir(), "grpc")
	require.NoError(t, err)
	runClientTests(ctx, t, gclient)
}

func TestValUpdatesDuplicateMisbehavior(t *testing.T) {
	testCases := []struct {
		name  string
		power int64
	}{
		{name: "decreased power", power: 10},
		{name: "removed validator", power: 1},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			kvstore := NewInMemoryApplication()
			val, misbehavior := initValidatorWithMisbehavior(t, kvstore, tc.power)

			res, err := kvstore.FinalizeBlock(ctx, &types.RequestFinalizeBlock{
				Height:      1,
				Misbehavior: []types.Misbehavior{misbehavior, misbehavior},
			})
			require.NoError(t, err)
			require.Len(t, res.ValidatorUpdates, 1)
			require.True(t, val.PubKey.Equal(res.ValidatorUpdates[0].PubKey))
			require.Equal(t, val.Power-1, res.ValidatorUpdates[0].Power)

			_, err = kvstore.Commit(ctx, &types.RequestCommit{})
			require.NoError(t, err)

			var expected []types.ValidatorUpdate
			if val.Power > 1 {
				expected = []types.ValidatorUpdate{{PubKey: val.PubKey, Power: val.Power - 1}}
			}
			valsEqual(t, expected, kvstore.getValidators())
		})
	}
}

func TestValUpdatesDuplicateValidatorTx(t *testing.T) {
	ctx := t.Context()
	kvstore := NewInMemoryApplication()

	pubKey := make([]byte, 32)
	pubKey[0] = 1
	val := types.UpdateValidator(pubKey, 10, "")
	_, err := kvstore.InitChain(ctx, &types.RequestInitChain{
		Validators: []types.ValidatorUpdate{val},
	})
	require.NoError(t, err)

	tx1 := MakeValSetChangeTx(val.PubKey, 20)
	tx2 := MakeValSetChangeTx(val.PubKey, 30)
	res, err := kvstore.FinalizeBlock(ctx, &types.RequestFinalizeBlock{
		Height: 1,
		Txs:    [][]byte{tx1, tx2},
	})
	require.NoError(t, err)
	require.Len(t, res.ValidatorUpdates, 1)
	require.True(t, val.PubKey.Equal(res.ValidatorUpdates[0].PubKey))
	require.Equal(t, int64(30), res.ValidatorUpdates[0].Power)

	_, err = kvstore.Commit(ctx, &types.RequestCommit{})
	require.NoError(t, err)
	valsEqual(t, []types.ValidatorUpdate{{PubKey: val.PubKey, Power: 30}}, kvstore.getValidators())
}

func TestValUpdatesDuplicateMisbehaviorDifferentPowers(t *testing.T) {
	ctx := t.Context()
	kvstore := NewInMemoryApplication()
	_, misbehavior := initValidatorWithMisbehavior(t, kvstore, 10)

	// A validator may have committed duplicate votes at heights where its
	// recorded power differed. The last misbehavior in the block wins.
	earlier := misbehavior
	earlier.Validator.Power = 10
	later := misbehavior
	later.Validator.Power = 8

	res, err := kvstore.FinalizeBlock(ctx, &types.RequestFinalizeBlock{
		Height:      1,
		Misbehavior: []types.Misbehavior{earlier, later},
	})
	require.NoError(t, err)
	require.Len(t, res.ValidatorUpdates, 1)
	require.Equal(t, int64(7), res.ValidatorUpdates[0].Power)
}

func TestValUpdatesMisbehaviorAndValidatorTx(t *testing.T) {
	ctx := t.Context()
	kvstore := NewInMemoryApplication()
	val, misbehavior := initValidatorWithMisbehavior(t, kvstore, 10)

	tx := MakeValSetChangeTx(val.PubKey, 20)
	res, err := kvstore.FinalizeBlock(ctx, &types.RequestFinalizeBlock{
		Height:      1,
		Txs:         [][]byte{tx},
		Misbehavior: []types.Misbehavior{misbehavior},
	})
	require.NoError(t, err)
	require.Len(t, res.ValidatorUpdates, 1)
	require.True(t, val.PubKey.Equal(res.ValidatorUpdates[0].PubKey))
	require.Equal(t, int64(20), res.ValidatorUpdates[0].Power)

	_, err = kvstore.Commit(ctx, &types.RequestCommit{})
	require.NoError(t, err)
	valsEqual(t, []types.ValidatorUpdate{{PubKey: val.PubKey, Power: 20}}, kvstore.getValidators())
}

func initValidatorWithMisbehavior(t *testing.T, app *Application, power int64) (types.ValidatorUpdate, types.Misbehavior) {
	t.Helper()
	pubKey := make([]byte, 32)
	pubKey[0] = 1
	val := types.UpdateValidator(pubKey, power, "")
	_, err := app.InitChain(t.Context(), &types.RequestInitChain{
		Validators: []types.ValidatorUpdate{val},
	})
	require.NoError(t, err)

	pk, err := cryptoencoding.PubKeyFromProto(val.PubKey)
	require.NoError(t, err)
	return val, types.Misbehavior{
		Type: types.MisbehaviorType_DUPLICATE_VOTE,
		Validator: types.Validator{
			Address: pk.Address(),
			Power:   val.Power,
		},
	}
}

func makeApplyBlock(
	ctx context.Context,
	t *testing.T,
	kvstore types.Application,
	heightInt int,
	diff []types.ValidatorUpdate,
	txs ...[]byte,
) {
	// make and apply block
	height := int64(heightInt)
	hash := []byte("foo")
	resFinalizeBlock, err := kvstore.FinalizeBlock(ctx, &types.RequestFinalizeBlock{
		Hash:   hash,
		Height: height,
		Txs:    txs,
	})
	require.NoError(t, err)

	_, err = kvstore.Commit(ctx, &types.RequestCommit{})
	require.NoError(t, err)

	valsEqual(t, diff, resFinalizeBlock.ValidatorUpdates)
}

// order doesn't matter
func valsEqual(t *testing.T, vals1, vals2 []types.ValidatorUpdate) {
	t.Helper()
	if len(vals1) != len(vals2) {
		t.Fatalf("vals dont match in len. got %d, expected %d", len(vals2), len(vals1))
	}
	sort.Sort(types.ValidatorUpdates(vals1))
	sort.Sort(types.ValidatorUpdates(vals2))
	for i, v1 := range vals1 {
		v2 := vals2[i]
		if !v1.PubKey.Equal(v2.PubKey) ||
			v1.Power != v2.Power {
			t.Fatalf("vals dont match at index %d. got %X/%d , expected %X/%d", i, v2.PubKey, v2.Power, v1.PubKey, v1.Power)
		}
	}
}

func makeClientServer(t *testing.T, app types.Application, name, transport string) (abcicli.Client, service.Service, error) {
	// Start the listener
	addr := fmt.Sprintf("unix://%s.sock", name)
	logger := log.TestingLogger()

	server, err := abciserver.NewServer(addr, transport, app)
	require.NoError(t, err)
	server.SetLogger(logger.With("module", "abci-server"))
	if err := server.Start(); err != nil {
		return nil, nil, err
	}

	t.Cleanup(func() {
		if err := server.Stop(); err != nil {
			t.Error(err)
		}
	})

	// Connect to the client
	client, err := abcicli.NewClient(addr, transport, false)
	require.NoError(t, err)
	client.SetLogger(logger.With("module", "abci-client"))
	if err := client.Start(); err != nil {
		return nil, nil, err
	}

	t.Cleanup(func() {
		if err := client.Stop(); err != nil {
			t.Error(err)
		}
	})

	return client, server, nil
}

func runClientTests(ctx context.Context, t *testing.T, client abcicli.Client) {
	// run some tests....
	tx := []byte(testKey + ":" + testValue)
	testKVStore(ctx, t, client, tx, testKey, testValue)
	tx = []byte(testKey + "=" + testValue)
	testKVStore(ctx, t, client, tx, testKey, testValue)
}

func TestTxGeneration(t *testing.T) {
	require.Len(t, NewRandomTx(20), 20)
	require.Len(t, NewRandomTxs(10), 10)
}
