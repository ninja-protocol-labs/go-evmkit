package morpho

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type VaultV2Suite struct {
	suite.Suite

	RPCURL              string
	Write               bool
	PrivateKeyHex       string
	FactoryHex          string
	VaultHex            string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	DepositAmount       *big.Int
	LimitBuffer         uint64

	ctx    context.Context
	cancel context.CancelFunc

	client  rpc.Client
	v       *VaultV2
	erc     *erc20.ERC20
	key     *types.PrivateKey
	actor   *types.Address
	factory *types.Address
	vault   *types.Address
	asset   *types.Address
	head    string
}

func TestVaultV2Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	m := c.Addresses.Protocol.Morpho
	if m.VaultV2Factory == "" || m.VaultV2 == "" {
		t.Skip("testenv: no Morpho Vault V2 configured for this network")
	}

	suite.Run(t, &VaultV2Suite{
		RPCURL:              c.RPCURL,
		Write:               c.ActorPrivateKeyHex != "",
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		FactoryHex:          m.VaultV2Factory,
		VaultHex:            m.VaultV2,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		DepositAmount:       big.NewInt(10_000),
		LimitBuffer:         130,
	})
}

func (s *VaultV2Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.v = NewVaultV2(s.client)
	s.erc = erc20.New(s.client)

	var err error
	s.factory, err = types.NewAddressFromHex(s.FactoryHex)
	s.Require().NoError(err)
	s.vault, err = types.NewAddressFromHex(s.VaultHex)
	s.Require().NoError(err)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &s.head)))
	s.asset, err = s.v.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.vault))
	s.Require().NoError(err)
	if s.Write {
		s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
		s.Require().NoError(err)
		s.actor = core.PubkeyToAddress(s.key.PublicKey())
	}
}

func (s *VaultV2Suite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *VaultV2Suite) Test01FactoryAndRoles() {
	opts := bind.NewCallOptions().WithBlock(s.head)
	req := NewVaultV2Request(s.vault)

	isVault, err := s.v.IsVaultV2(s.ctx, opts, NewIsVaultV2Request(s.factory, s.vault))
	s.Require().NoError(err)
	s.Require().True(isVault)
	notVault, err := s.v.IsVaultV2(s.ctx, opts, NewIsVaultV2Request(s.factory, s.factory))
	s.Require().NoError(err)
	s.Require().False(notVault)

	owner, err := s.v.GetOwner(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().False(owner.IsZero())
	curator, err := s.v.GetCurator(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().False(curator.IsZero())

	virtualShares, err := s.v.GetVirtualShares(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Positive(virtualShares.Sign())
	assetDecimals, err := s.erc.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.asset))
	s.Require().NoError(err)
	decimals, err := s.v.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.vault))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)
	s.Require().Zero(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(18-assetDecimals)), nil).Cmp(virtualShares))

	abdicated, err := s.v.IsAbdicated(s.ctx, opts, NewVaultV2SelectorRequest(s.vault, abi.Selector(EncodeVaultV2AccrueInterest())))
	s.Require().NoError(err)
	s.Require().False(abdicated)
}

func (s *VaultV2Suite) Test02AssetsAndAdapters() {
	opts := bind.NewCallOptions().WithBlock(s.head)
	req := NewVaultV2Request(s.vault)

	total, err := s.v.TotalAssets(s.ctx, opts, erc4626.NewTotalAssetsRequest(s.vault))
	s.Require().NoError(err)
	s.Require().Positive(total.Sign())
	view, err := s.v.GetAccrueInterestView(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Zero(total.Cmp(view.NewTotalAssets))
	stored, err := s.v.GetStoredTotalAssets(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().LessOrEqual(stored.Cmp(total), 0)
	lastUpdate, err := s.v.GetLastUpdate(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Positive(lastUpdate)

	maxDeposit, err := s.v.MaxDeposit(s.ctx, opts, erc4626.NewMaxDepositRequest(s.vault, s.factory))
	s.Require().NoError(err)
	s.Require().Zero(maxDeposit.Sign())

	length, err := s.v.GetAdaptersLength(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Positive(length.Sign())
	adapter, err := s.v.GetAdapter(s.ctx, opts, NewVaultV2IndexRequest(s.vault, big.NewInt(0)))
	s.Require().NoError(err)
	isAdapter, err := s.v.IsAdapter(s.ctx, opts, NewVaultV2AccountRequest(s.vault, adapter))
	s.Require().NoError(err)
	s.Require().True(isAdapter)
	_, err = s.v.GetAdapterRealAssets(s.ctx, opts, NewVaultV2Request(adapter))
	s.Require().NoError(err)
	_, err = s.v.GetForceDeallocatePenalty(s.ctx, opts, NewVaultV2AdapterRequest(s.vault, adapter))
	s.Require().NoError(err)

	liquidity, err := s.v.GetLiquidityAdapter(s.ctx, opts, req)
	s.Require().NoError(err)
	if !liquidity.IsZero() {
		registered, err := s.v.IsAdapter(s.ctx, opts, NewVaultV2AccountRequest(s.vault, liquidity))
		s.Require().NoError(err)
		s.Require().True(registered)
	}
	_, err = s.v.GetLiquidityData(s.ctx, opts, req)
	s.Require().NoError(err)

	_, err = s.v.GetAdapter(s.ctx, opts, NewVaultV2IndexRequest(s.vault, length))
	s.Require().Error(err)
}

func (s *VaultV2Suite) Test03RevertsMapToSentinels() {
	opts := bind.NewCallOptions().WithFrom(s.factory).WithBlock(s.head)

	out, err := s.v.CallForceDeallocate(s.ctx, opts, NewForceDeallocateRequest(s.vault, s.factory, nil, big.NewInt(1), s.factory))
	s.Require().Nil(out)
	s.Require().ErrorIs(err, ErrNotAdapter)
}

func (s *VaultV2Suite) Test04Deposit() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	balance, err := s.erc.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.asset, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(s.DepositAmount) < 0 {
		s.T().Skipf("actor %s holds %s of asset %s, deposit needs %s", s.actor, balance, s.asset, s.DepositAmount)
	}
	gate, err := s.v.CanReceiveShares(s.ctx, nil, NewVaultV2AccountRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().True(gate)

	allowance, err := s.erc.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.asset, s.actor, s.vault))
	s.Require().NoError(err)
	if allowance.Cmp(s.DepositAmount) < 0 {
		approve, err := s.erc.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc20.NewApproveRequest(s.asset, s.vault, s.DepositAmount))
		s.Require().NoError(err)
		approveHash, err := approve.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve transaction reverted")
		s.T().Logf("\tApprove tx: %s (block %d, gas used %d)", approveHash, receipt.BlockNumber, receipt.GasUsed)
	}

	from := bind.NewCallOptions().WithFrom(s.actor)
	simulated, err := s.v.CallDeposit(s.ctx, from, erc4626.NewDepositRequest(s.vault, s.DepositAmount, s.actor))
	s.Require().NoError(err)
	s.Require().Positive(simulated.Sign())
	before, err := s.v.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)

	signed, err := s.v.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc4626.NewDepositRequest(s.vault, s.DepositAmount, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit transaction reverted")
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(deposits[0].Assets.Cmp(s.DepositAmount))
	after, err := s.v.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(after, before).Cmp(deposits[0].Shares))

	s.T().Logf("VaultV2 %s Test04Deposit Result", s.vault)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tDeposited %s assets for %s shares (simulated %s), shares %s -> %s", s.DepositAmount, deposits[0].Shares, simulated, before, after)
}

func (s *VaultV2Suite) Test05Withdraw() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	shares, err := s.v.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	if shares.Sign() == 0 {
		s.T().Skipf("actor %s holds no shares of %s", s.actor, s.vault)
	}
	assets := new(big.Int).Div(s.DepositAmount, big.NewInt(4))
	simulated, err := s.v.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.actor), erc4626.NewWithdrawRequest(s.vault, assets, s.actor, s.actor))
	s.Require().NoError(err)
	s.Require().LessOrEqual(simulated.Cmp(shares), 0)

	signed, err := s.v.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), erc4626.NewWithdrawRequest(s.vault, assets, s.actor, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw transaction reverted")
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Assets.Cmp(assets))
	s.Require().LessOrEqual(withdrawals[0].Shares.Cmp(simulated), 0)

	s.T().Logf("VaultV2 %s Test05Withdraw Result", s.vault)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tWithdrew %s assets for %s shares (simulated %s) out of %s", assets, withdrawals[0].Shares, simulated, shares)
}

func (s *VaultV2Suite) Test06MulticallRedeemsTheRest() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}
	shares, err := s.v.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	if shares.Sign() == 0 {
		s.T().Skipf("actor %s holds no shares of %s", s.actor, s.vault)
	}
	half := new(big.Int).Div(shares, big.NewInt(2))
	rest := new(big.Int).Sub(shares, half)
	simulated, err := s.v.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), erc4626.NewRedeemRequest(s.vault, shares, s.actor, s.actor))
	s.Require().NoError(err)
	first, err := erc4626.EncodeRedeem(half, s.actor, s.actor)
	s.Require().NoError(err)
	second, err := erc4626.EncodeRedeem(rest, s.actor, s.actor)
	s.Require().NoError(err)

	signed, err := s.v.Multicall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewVaultV2MulticallRequest(s.vault, [][]byte{first, second}))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "multicall transaction reverted")
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 2)
	s.Require().Zero(withdrawals[0].Shares.Cmp(half))
	s.Require().Zero(withdrawals[1].Shares.Cmp(rest))
	redeemed := new(big.Int).Add(withdrawals[0].Assets, withdrawals[1].Assets)
	s.Require().GreaterOrEqual(new(big.Int).Add(redeemed, big.NewInt(1)).Cmp(simulated), 0)
	left, err := s.v.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.vault, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())

	s.T().Logf("VaultV2 %s Test06MulticallRedeemsTheRest Result", s.vault)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tRedeemed %s + %s shares for %s assets in one multicall (simulated %s)", half, rest, redeemed, simulated)
}
