package v3

import (
	"math/big"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type LiquidationSuite struct {
	suite.Suite

	RPCURL      string
	ProviderHex string

	client   rpc.Client
	p        *Pool
	pool     *types.Address
	head     uint64
	windows  int
	assets   map[string]bool
	logs     []core.Log
	events   []LiquidationCallEvent
	receipts map[string]*core.Receipt
}

func TestLiquidationSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Aave.V3.PoolAddressesProvider == "" {
		t.Skip("testenv: no Aave V3 PoolAddressesProvider configured for this network")
	}
	suite.Run(t, &LiquidationSuite{
		RPCURL:      c.RPCURL,
		ProviderHex: c.Addresses.Protocol.Aave.V3.PoolAddressesProvider,
	})
}

func (s *LiquidationSuite) SetupSuite() {
	ctx := s.T().Context()
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.p = NewPool(s.client)

	var head string
	s.Require().NoError(s.client.Call(ctx, rpc.ETHBlockNumber("1", &head)))
	n, err := strconv.ParseUint(head, 0, 64)
	s.Require().NoError(err)
	s.head = n
	opts := bind.NewCallOptions().WithBlock(head)

	s.pool, err = NewPoolAddressesProvider(s.client).GetPool(ctx, opts, NewAddressesProviderRequest(types.MustNewAddressFromHex(s.ProviderHex)))
	s.Require().NoError(err)
	assets, err := s.p.GetReservesList(ctx, opts, NewGetReservesListRequest(s.pool))
	s.Require().NoError(err)
	s.assets = make(map[string]bool, len(assets))
	for _, asset := range assets {
		s.assets[asset.String()] = true
	}

	topic0, ok := liquidationCallEvent.Topic0()
	s.Require().True(ok)
	for offset := uint64(0); s.windows < 3000 && offset+10 <= s.head && len(s.logs) < 6; offset += 10 {
		s.windows++
		if s.windows%500 == 0 {
			s.T().Logf("scanned %d windows, %d liquidations so far", s.windows, len(s.logs))
		}
		to := s.head - offset
		var logs []core.Log
		filter := rpc.NewLogFilter().WithFromBlock(encoding.Hex.EncodeUint64(to-9)).WithToBlock(encoding.Hex.EncodeUint64(to)).WithAddresses(s.pool).WithTopic(0, types.NewHashFromBytes(topic0[:]))
		if err := s.client.Call(ctx, rpc.ETHGetLogs("1", filter, &logs)); err != nil {
			s.T().Logf("no older logs below block %d: %v", to, err)
			break
		}
		s.logs = append(s.logs, logs...)
	}
	s.events, err = ExtractLiquidationCalls(s.logs)
	s.Require().NoError(err)
	s.Require().Len(s.events, len(s.logs))

	s.receipts = make(map[string]*core.Receipt, len(s.logs))
	for i := range s.logs {
		key := s.logs[i].TxHash.String()
		if s.receipts[key] != nil {
			continue
		}
		var receipt core.Receipt
		s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionReceipt("1", key, &receipt)))
		s.receipts[key] = &receipt
	}
	s.T().Logf("pool %s, %d reserves, %d liquidations in %d ten-block windows below block %d", s.pool, len(assets), len(s.events), s.windows, s.head)
}

func (s *LiquidationSuite) Test01EventsComeFromPoolAndListedReserves() {
	if len(s.events) == 0 {
		s.T().Skipf("no LiquidationCall in %d ten-block windows", s.windows)
	}
	for i := range s.events {
		e := &s.events[i]
		l := &s.logs[i]
		s.Require().False(l.Removed)
		s.Require().True(e.Contract.Equal(s.pool), "log %s", l.TxHash)
		s.Require().True(s.assets[e.CollateralAsset.String()], "collateral %s not listed", e.CollateralAsset)
		s.Require().True(s.assets[e.DebtAsset.String()], "debt %s not listed", e.DebtAsset)
		s.Require().False(e.User.IsZero())
		s.Require().False(e.Liquidator.IsZero())
		s.Require().Positive(e.DebtToCover.Sign(), "tx %s debtToCover", l.TxHash)
		s.T().Logf("block %d tx %s: user %s collateral %s debt %s debtToCover %s collateralAmount %s liquidator %s receiveAToken %t",
			l.BlockNumber, l.TxHash, e.User, e.CollateralAsset, e.DebtAsset, e.DebtToCover, e.LiquidatedCollateralAmount, e.Liquidator, e.ReceiveAToken)
	}
}

func (s *LiquidationSuite) Test02ReceiptsCarryTheSameEvents() {
	if len(s.events) == 0 {
		s.T().Skipf("no LiquidationCall in %d ten-block windows", s.windows)
	}
	for i := range s.events {
		e := &s.events[i]
		l := &s.logs[i]
		receipt := s.receipts[l.TxHash.String()]
		s.Require().True(receipt.Status, "tx %s failed", l.TxHash)
		var fromPool []core.Log
		for j := range receipt.Logs {
			if receipt.Logs[j].Address.Equal(s.pool) && receipt.Logs[j].LogIndex == l.LogIndex {
				fromPool = append(fromPool, receipt.Logs[j])
			}
		}
		s.Require().Len(fromPool, 1, "tx %s log %d", l.TxHash, l.LogIndex)
		got, err := ExtractLiquidationCalls(fromPool)
		s.Require().NoError(err)
		s.Require().Len(got, 1)
		s.Require().True(got[0].User.Equal(e.User))
		s.Require().True(got[0].CollateralAsset.Equal(e.CollateralAsset))
		s.Require().True(got[0].DebtAsset.Equal(e.DebtAsset))
		s.Require().Zero(got[0].DebtToCover.Cmp(e.DebtToCover))
		s.Require().Zero(got[0].LiquidatedCollateralAmount.Cmp(e.LiquidatedCollateralAmount))
		s.Require().True(got[0].Liquidator.Equal(e.Liquidator))
		s.Require().Equal(e.ReceiveAToken, got[0].ReceiveAToken)
		s.T().Logf("tx %s log %d: receipt has %d logs, event matches eth_getLogs", l.TxHash, l.LogIndex, len(receipt.Logs))
	}
}

func (s *LiquidationSuite) Test03DebtTransferMatchesDebtToCover() {
	if len(s.events) == 0 {
		s.T().Skipf("no LiquidationCall in %d ten-block windows", s.windows)
	}
	ctx := s.T().Context()
	for i := range s.events {
		e := &s.events[i]
		l := &s.logs[i]
		opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(l.BlockNumber))
		reserve, err := s.p.GetReserveData(ctx, opts, NewGetReserveDataRequest(s.pool, e.DebtAsset))
		s.Require().NoError(err)
		receipt := s.receipts[l.TxHash.String()]
		var debtLogs []core.Log
		for j := range receipt.Logs {
			if receipt.Logs[j].Address.Equal(e.DebtAsset) {
				debtLogs = append(debtLogs, receipt.Logs[j])
			}
		}
		transfers, err := erc20.ExtractTransfers(debtLogs)
		s.Require().NoError(err)
		found := false
		for j := range transfers {
			if transfers[j].From.Equal(e.Liquidator) && transfers[j].To.Equal(reserve.ATokenAddress) && transfers[j].Value.Cmp(e.DebtToCover) == 0 {
				found = true
			}
		}
		s.Require().True(found, "tx %s: no %s transfer of %s from liquidator %s to aToken %s among %d transfers", l.TxHash, e.DebtAsset, e.DebtToCover, e.Liquidator, reserve.ATokenAddress, len(transfers))
		s.T().Logf("tx %s: liquidator paid %s of %s into aToken %s", l.TxHash, e.DebtToCover, e.DebtAsset, reserve.ATokenAddress)
	}
}

func (s *LiquidationSuite) Test04CollateralTransferMatchesLiquidatedAmount() {
	if len(s.events) == 0 {
		s.T().Skipf("no LiquidationCall in %d ten-block windows", s.windows)
	}
	ctx := s.T().Context()
	for i := range s.events {
		e := &s.events[i]
		l := &s.logs[i]
		if e.LiquidatedCollateralAmount.Sign() == 0 {
			s.T().Logf("tx %s seized no collateral", l.TxHash)
			continue
		}
		opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(l.BlockNumber))
		reserve, err := s.p.GetReserveData(ctx, opts, NewGetReserveDataRequest(s.pool, e.CollateralAsset))
		s.Require().NoError(err)
		token, from := e.CollateralAsset, reserve.ATokenAddress
		if e.ReceiveAToken {
			token, from = reserve.ATokenAddress, e.User
		}
		receipt := s.receipts[l.TxHash.String()]
		var tokenLogs []core.Log
		for j := range receipt.Logs {
			if receipt.Logs[j].Address.Equal(token) {
				tokenLogs = append(tokenLogs, receipt.Logs[j])
			}
		}
		transfers, err := erc20.ExtractTransfers(tokenLogs)
		s.Require().NoError(err)
		var best *big.Int
		for j := range transfers {
			if !transfers[j].From.Equal(from) || !transfers[j].To.Equal(e.Liquidator) {
				continue
			}
			diff := new(big.Int).Sub(transfers[j].Value, e.LiquidatedCollateralAmount)
			if best == nil || diff.CmpAbs(best) < 0 {
				best = diff.Abs(diff)
			}
		}
		s.Require().NotNil(best, "tx %s: no %s transfer from %s to liquidator %s among %d transfers", l.TxHash, token, from, e.Liquidator, len(transfers))
		if e.ReceiveAToken {
			s.Require().LessOrEqual(best.Cmp(big.NewInt(1)), 0, "tx %s: aToken transfer off by %s", l.TxHash, best)
		} else {
			s.Require().Zero(best.Sign(), "tx %s: collateral transfer off by %s", l.TxHash, best)
		}
		s.T().Logf("tx %s: liquidator got %s of %s from %s (receiveAToken %t, off by %s)", l.TxHash, e.LiquidatedCollateralAmount, token, from, e.ReceiveAToken, best)
	}
}

func (s *LiquidationSuite) Test05UserDebtShrinks() {
	if len(s.events) == 0 {
		s.T().Skipf("no LiquidationCall in %d ten-block windows", s.windows)
	}
	ctx := s.T().Context()
	debtToken := NewVariableDebtToken(s.client)
	for i := range s.events {
		e := &s.events[i]
		l := &s.logs[i]
		after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(l.BlockNumber))
		before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(l.BlockNumber - 1))
		reserve, err := s.p.GetReserveData(ctx, after, NewGetReserveDataRequest(s.pool, e.DebtAsset))
		s.Require().NoError(err)
		req := NewDebtTokenUserRequest(reserve.VariableDebtTokenAddress, e.User)
		was, err := debtToken.ScaledBalanceOf(ctx, before, req)
		s.Require().NoError(err)
		now, err := debtToken.ScaledBalanceOf(ctx, after, req)
		s.Require().NoError(err)
		s.Require().Positive(was.Sign(), "tx %s: user had no %s debt before", l.TxHash, e.DebtAsset)
		s.Require().Negative(now.Cmp(was), "tx %s: scaled debt %s -> %s", l.TxHash, was, now)
		account, err := s.p.GetUserAccountData(ctx, before, NewGetUserAccountDataRequest(s.pool, e.User))
		s.Require().NoError(err)
		s.T().Logf("tx %s: user %s scaled %s debt %s -> %s, health factor at block %d: %s", l.TxHash, e.User, e.DebtAsset, was, now, l.BlockNumber-1, account.HealthFactor)
	}
}
