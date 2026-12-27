package erc7540

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7575"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7540Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	Salt                string
	AssetByteCode       string
	AssetConstructor    *abi.Function
	VaultByteCode       string
	VaultConstructor    *abi.Function
	MintValue           *big.Int
	DepositAssets       *big.Int
	FulfilledShares     *big.Int
	RedeemAssets        *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	from     *types.Address
	operator *types.Address
	asset    *types.Address
	vault    *types.Address
	erc7540  *ERC7540
	totalFee *big.Int
}

func TestERC7540Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC7540Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc7540",
		AssetByteCode:       testenv.ERC20ByteCodeHex,
		AssetConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		VaultByteCode:       testenv.ERC7540VaultByteCodeHex,
		VaultConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.Address), nil),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		DepositAssets:       new(big.Int).Exp(big.NewInt(10), big.NewInt(19), nil),
		FulfilledShares:     new(big.Int).Mul(big.NewInt(2), new(big.Int).Exp(big.NewInt(10), big.NewInt(19), nil)),
		RedeemAssets:        new(big.Int).Exp(big.NewInt(10), big.NewInt(19), nil),
	})
}

func (s *ERC7540Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc7540 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	operatorKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.operator = core.PubkeyToAddress(operatorKey.PublicKey())
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())

	assetCode, err := encoding.Hex.Decode(s.AssetByteCode)
	s.Require().NoError(err)
	assetDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(assetCode, s.AssetConstructor.Inputs(), []any{"evmkit 7540 asset", "EV754A", uint8(18)}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-asset", runtime)).Bytes()))
	assetTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, assetDeployment))
	s.Require().NoError(err)
	assetHash, err := assetTx.Hash()
	s.Require().NoError(err)
	assetReceipt, err := tx.WaitForReceipt(s.ctx, s.client, assetHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(assetReceipt.Status, "asset deploy reverted")
	s.Require().NotNil(assetReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(assetReceipt.EffectiveGasPrice, new(big.Int).SetUint64(assetReceipt.GasUsed)))
	s.asset, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, assetDeployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.asset.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed asset %s", s.asset)
	s.T().Logf("SetupSuite: deployed asset %s (tx %s, block %d, gas %d)", s.asset, assetHash, assetReceipt.BlockNumber, assetReceipt.GasUsed)

	vaultCode, err := encoding.Hex.Decode(s.VaultByteCode)
	s.Require().NoError(err)
	vaultDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(vaultCode, s.VaultConstructor.Inputs(), []any{s.asset}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-vault", runtime)).Bytes()))
	vaultTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, vaultDeployment))
	s.Require().NoError(err)
	vaultHash, err := vaultTx.Hash()
	s.Require().NoError(err)
	vaultReceipt, err := tx.WaitForReceipt(s.ctx, s.client, vaultHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(vaultReceipt.Status, "vault deploy reverted")
	s.Require().NotNil(vaultReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(vaultReceipt.EffectiveGasPrice, new(big.Int).SetUint64(vaultReceipt.GasUsed)))
	s.vault, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, vaultDeployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.vault.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed vault %s", s.vault)
	s.T().Logf("SetupSuite: deployed ERC7540AdminVaultMock %s over %s (tx %s, block %d, gas %d)", s.vault, s.asset, vaultHash, vaultReceipt.BlockNumber, vaultReceipt.GasUsed)

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.MintValue)
	s.Require().NoError(err)
	mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.asset, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	mintHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "asset mint reverted")
	s.Require().NotNil(mintReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintReceipt.EffectiveGasPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	s.T().Logf("SetupSuite: minted %s asset to actor %s (tx %s); operator %s is a fresh key used only as an eth_call sender", s.MintValue, s.from, mintHash, s.operator)
}

func (s *ERC7540Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
	for _, holder := range []*types.Address{s.from, s.vault} {
		if s.asset == nil || holder == nil {
			continue
		}
		balance, err := s.erc7540.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.asset, holder))
		if !s.Assert().NoError(err) || balance.Sign() == 0 {
			continue
		}
		burnData, err := burnFn.EncodeCall(holder, balance)
		if !s.Assert().NoError(err) {
			continue
		}
		burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.asset, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
		burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.key)
		if !s.Assert().NoError(err) {
			continue
		}
		burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		if !s.Assert().NoError(err) {
			continue
		}
		if burnReceipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnReceipt.EffectiveGasPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
		}
		if !s.Assert().True(burnReceipt.Status, "burn of asset held by %s reverted (tx %s)", holder, burnHash) {
			continue
		}
		s.T().Logf("TearDownSuite: burned %s asset held by %s (tx %s)", balance, holder, burnHash)
	}

	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC7540Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC7540Suite) Test01ReportsAsyncInterfacesAndOwnShare() {
	operator, err := s.erc7540.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, OperatorInterfaceID))
	s.Require().NoError(err)
	s.Require().True(operator, "every ERC-7540 vault reports the operator interface")
	deposit, err := s.erc7540.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, DepositInterfaceID))
	s.Require().NoError(err)
	s.Require().True(deposit, "an async deposit vault reports 0xce3bbe50")
	redeem, err := s.erc7540.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, RedeemInterfaceID))
	s.Require().NoError(err)
	s.Require().True(redeem, "an async redeem vault reports 0x620ee8e4")
	vault, err := s.erc7540.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, erc7575.InterfaceID))
	s.Require().NoError(err)
	s.Require().True(vault, "ERC-7540 requires ERC-7575")
	shareID, err := s.erc7540.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, erc7575.ShareInterfaceID))
	s.Require().NoError(err)
	s.Require().True(shareID, "a vault that is its own share reports the share interface")

	share, err := s.erc7540.Share(s.ctx, nil, erc7575.NewShareRequest(s.vault))
	s.Require().NoError(err)
	s.Require().True(share.Equal(s.vault))

	s.T().Logf("ERC7540 Test01ReportsAsyncInterfacesAndOwnShare Result")
	s.T().Logf("\tvault %s: operator %t, async deposit %t, async redeem %t, 7575 %t, share %t", s.vault, operator, deposit, redeem, vault, shareID)
	s.T().Logf("\tshare() -> %s", share)
}

func (s *ERC7540Suite) Test02PreviewsRevertForAsyncFlows() {
	deposit, depositErr := s.erc7540.PreviewDeposit(s.ctx, nil, erc4626.NewPreviewDepositRequest(s.vault, s.DepositAssets))
	s.Require().ErrorIs(depositErr, ErrAsyncDeposit, "previewDeposit MUST revert for an async deposit vault")
	s.Require().NotErrorIs(depositErr, erc4626.ErrUnknown)
	s.Require().Nil(deposit)

	mint, mintErr := s.erc7540.PreviewMint(s.ctx, nil, erc4626.NewPreviewMintRequest(s.vault, s.DepositAssets))
	s.Require().ErrorIs(mintErr, ErrAsyncDeposit, "previewMint MUST revert for an async deposit vault")
	s.Require().NotErrorIs(mintErr, erc4626.ErrUnknown)
	s.Require().Nil(mint)

	redeem, redeemErr := s.erc7540.PreviewRedeem(s.ctx, nil, erc4626.NewPreviewRedeemRequest(s.vault, s.DepositAssets))
	s.Require().ErrorIs(redeemErr, ErrAsyncRedeem, "previewRedeem MUST revert for an async redeem vault")
	s.Require().NotErrorIs(redeemErr, erc4626.ErrUnknown)
	s.Require().Nil(redeem)

	withdraw, withdrawErr := s.erc7540.PreviewWithdraw(s.ctx, nil, erc4626.NewPreviewWithdrawRequest(s.vault, s.DepositAssets))
	s.Require().ErrorIs(withdrawErr, ErrAsyncRedeem, "previewWithdraw MUST revert for an async redeem vault")
	s.Require().NotErrorIs(withdrawErr, erc4626.ErrUnknown)
	s.Require().Nil(withdraw)

	s.T().Logf("ERC7540 Test02PreviewsRevertForAsyncFlows Result")
	s.T().Logf("\tpreviewDeposit: %v", depositErr)
	s.T().Logf("\tpreviewMint: %v", mintErr)
	s.T().Logf("\tpreviewRedeem: %v", redeemErr)
	s.T().Logf("\tpreviewWithdraw: %v", withdrawErr)
}

func (s *ERC7540Suite) Test03RequestDepositWithoutApprovalReverts() {
	id, err := s.erc7540.CallRequestDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRequestDepositRequest(s.vault, s.DepositAssets, s.from, s.from))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	s.Require().Nil(id)

	s.T().Logf("ERC7540 Test03RequestDepositWithoutApprovalReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC7540Suite) Test04RequestDepositMovesAssetsIntoPending() {
	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc7540.Approve(s.ctx, bind.NewTransactOptions(s.key, approveTmpl), erc20.NewApproveRequest(s.asset, s.vault, s.DepositAssets))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.Require().NotNil(approveReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	atApprove := bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber))
	simulated, err := s.erc7540.CallRequestDeposit(s.ctx, atApprove, NewRequestDepositRequest(s.vault, s.DepositAssets, s.from, s.from))
	s.Require().NoError(err)
	s.Require().Zero(simulated.Sign(), "this vault aggregates requests per controller under requestId 0")
	assetBefore, err := s.erc7540.BalanceOf(s.ctx, atApprove, erc20.NewBalanceOfRequest(s.asset, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7540.RequestDeposit(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewRequestDepositRequest(s.vault, s.DepositAssets, s.from, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestDeposit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	requests, err := ExtractDepositRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requests, 1)
	s.Require().True(requests[0].Contract.Equal(s.vault))
	s.Require().True(requests[0].Controller.Equal(s.from))
	s.Require().True(requests[0].Owner.Equal(s.from))
	s.Require().True(requests[0].Sender.Equal(s.from))
	s.Require().Zero(requests[0].RequestID.Sign())
	s.Require().Zero(s.DepositAssets.Cmp(requests[0].Assets))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pending, err := s.erc7540.PendingDepositRequest(s.ctx, atReceipt, NewPendingDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	claimable, err := s.erc7540.ClaimableDepositRequest(s.ctx, atReceipt, NewClaimableDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxDeposit, err := s.erc7540.MaxDeposit(s.ctx, atReceipt, erc4626.NewMaxDepositRequest(s.vault, s.from))
	s.Require().NoError(err)
	assetAfter, err := s.erc7540.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.asset, s.from))
	s.Require().NoError(err)
	held, err := s.erc7540.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.asset, s.vault))
	s.Require().NoError(err)
	s.Require().Zero(s.DepositAssets.Cmp(pending))
	s.Require().Zero(claimable.Sign(), "pending assets are not claimable yet")
	s.Require().Zero(maxDeposit.Sign(), "maxDeposit moves with claimableDepositRequest")
	s.Require().Zero(s.DepositAssets.Cmp(new(big.Int).Sub(assetBefore, assetAfter)))
	s.Require().Zero(s.DepositAssets.Cmp(held))

	s.T().Logf("ERC7540 Test04RequestDepositMovesAssetsIntoPending Result")
	s.T().Logf("\trequestId %s, pending %s, claimable %s, maxDeposit %s, vault holds %s", requests[0].RequestID, pending, claimable, maxDeposit, held)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test05ClaimBeforeFulfillmentReverts() {
	shares, err := s.erc7540.CallDepositWithController(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDepositWithControllerRequest(s.vault, s.DepositAssets, s.from, s.from))
	s.Require().ErrorIs(err, erc4626.ErrExceededMaxDeposit, "a Pending request cannot be claimed")
	s.Require().Nil(shares)

	s.T().Logf("ERC7540 Test05ClaimBeforeFulfillmentReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC7540Suite) Test06FulfillDepositMakesItClaimable() {
	fulfillData, err := abi.NewFunction("fulfillDeposit", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), nil).EncodeCall(s.DepositAssets, s.FulfilledShares, s.from)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.vault, big.NewInt(0), fulfillData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fulfillDeposit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pending, err := s.erc7540.PendingDepositRequest(s.ctx, atReceipt, NewPendingDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	claimable, err := s.erc7540.ClaimableDepositRequest(s.ctx, atReceipt, NewClaimableDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxDeposit, err := s.erc7540.MaxDeposit(s.ctx, atReceipt, erc4626.NewMaxDepositRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().Zero(pending.Sign())
	s.Require().Zero(s.DepositAssets.Cmp(claimable))
	s.Require().Zero(s.DepositAssets.Cmp(maxDeposit))

	s.T().Logf("ERC7540 Test06FulfillDepositMakesItClaimable Result")
	s.T().Logf("\tfulfilled %s assets for %s shares: pending %s, claimable %s, maxDeposit %s", s.DepositAssets, s.FulfilledShares, pending, claimable, maxDeposit)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test07OperatorCannotClaimBeforeApproval() {
	approved, err := s.erc7540.IsOperator(s.ctx, nil, NewIsOperatorRequest(s.vault, s.from, s.operator))
	s.Require().NoError(err)
	s.Require().False(approved)

	shares, err := s.erc7540.CallDepositWithController(s.ctx, bind.NewCallOptions().WithFrom(s.operator), NewDepositWithControllerRequest(s.vault, s.DepositAssets, s.operator, s.from))
	s.Require().ErrorIs(err, ErrInvalidOperator)
	s.Require().Nil(shares)

	s.T().Logf("ERC7540 Test07OperatorCannotClaimBeforeApproval Result")
	s.T().Logf("\tisOperator(%s, %s) %t; claim attempt: %v", s.from, s.operator, approved, err)
}

func (s *ERC7540Suite) Test08SetOperatorLetsTheOperatorClaim() {
	ok, err := s.erc7540.CallSetOperator(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSetOperatorRequest(s.vault, s.operator, true))
	s.Require().NoError(err)
	s.Require().True(ok, "setOperator MUST return true")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7540.SetOperator(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetOperatorRequest(s.vault, s.operator, true))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setOperator reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	sets, err := ExtractOperatorSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(sets, 1)
	s.Require().True(sets[0].Controller.Equal(s.from))
	s.Require().True(sets[0].Operator.Equal(s.operator))
	s.Require().True(sets[0].Approved)

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	approved, err := s.erc7540.IsOperator(s.ctx, atReceipt, NewIsOperatorRequest(s.vault, s.from, s.operator))
	s.Require().NoError(err)
	s.Require().True(approved)
	shares, err := s.erc7540.CallDepositWithController(s.ctx, bind.NewCallOptions().WithFrom(s.operator).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewDepositWithControllerRequest(s.vault, s.DepositAssets, s.operator, s.from))
	s.Require().NoError(err, "an approved operator may claim for the controller")
	s.Require().Zero(s.FulfilledShares.Cmp(shares))

	s.T().Logf("ERC7540 Test08SetOperatorLetsTheOperatorClaim Result")
	s.T().Logf("\tOperatorSet(%s, %s, %t); operator claim would mint %s shares", sets[0].Controller, sets[0].Operator, sets[0].Approved, shares)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test09ClaimDepositMintsTheFulfilledShares() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7540.DepositWithController(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewDepositWithControllerRequest(s.vault, s.DepositAssets, s.from, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit claim reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Sender.Equal(s.from), "the Deposit event's first field MUST be the controller")
	s.Require().True(deposits[0].Owner.Equal(s.from), "the second field MUST be the receiver")
	s.Require().Zero(s.DepositAssets.Cmp(deposits[0].Assets))
	s.Require().Zero(s.FulfilledShares.Cmp(deposits[0].Shares), "shares come from the fulfillment rate, not convertToShares at request time")

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	balance, err := s.erc7540.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.vault, s.from))
	s.Require().NoError(err)
	claimable, err := s.erc7540.ClaimableDepositRequest(s.ctx, atReceipt, NewClaimableDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.FulfilledShares.Cmp(balance))
	s.Require().Zero(claimable.Sign())

	s.T().Logf("ERC7540 Test09ClaimDepositMintsTheFulfilledShares Result")
	s.T().Logf("\tclaimed %s assets -> %s shares, share balance %s, claimable left %s", s.DepositAssets, s.FulfilledShares, balance, claimable)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test10RequestRedeemTakesTheShares() {
	opts := bind.NewCallOptions().WithFrom(s.from)
	simulated, err := s.erc7540.CallRequestRedeem(s.ctx, opts, NewRequestRedeemRequest(s.vault, s.FulfilledShares, s.from, s.from))
	s.Require().NoError(err)
	s.Require().Zero(simulated.Sign())

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7540.RequestRedeem(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewRequestRedeemRequest(s.vault, s.FulfilledShares, s.from, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestRedeem reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	requests, err := ExtractRedeemRequests(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requests, 1)
	s.Require().True(requests[0].Controller.Equal(s.from))
	s.Require().True(requests[0].Owner.Equal(s.from))
	s.Require().Zero(s.FulfilledShares.Cmp(requests[0].Shares))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pending, err := s.erc7540.PendingRedeemRequest(s.ctx, atReceipt, NewPendingRedeemRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	balance, err := s.erc7540.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.vault, s.from))
	s.Require().NoError(err)
	maxRedeem, err := s.erc7540.MaxRedeem(s.ctx, atReceipt, erc4626.NewMaxRedeemRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.FulfilledShares.Cmp(pending))
	s.Require().Zero(balance.Sign(), "shares MUST leave the owner's custody on requestRedeem")
	s.Require().Zero(maxRedeem.Sign())

	s.T().Logf("ERC7540 Test10RequestRedeemTakesTheShares Result")
	s.T().Logf("\tpending redeem %s, owner share balance %s, maxRedeem %s", pending, balance, maxRedeem)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test11FulfillRedeemMakesItClaimable() {
	fulfillData, err := abi.NewFunction("fulfillRedeem", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), nil).EncodeCall(s.FulfilledShares, s.RedeemAssets, s.from)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.vault, big.NewInt(0), fulfillData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fulfillRedeem reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pending, err := s.erc7540.PendingRedeemRequest(s.ctx, atReceipt, NewPendingRedeemRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	claimable, err := s.erc7540.ClaimableRedeemRequest(s.ctx, atReceipt, NewClaimableRedeemRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxRedeem, err := s.erc7540.MaxRedeem(s.ctx, atReceipt, erc4626.NewMaxRedeemRequest(s.vault, s.from))
	s.Require().NoError(err)
	maxWithdraw, err := s.erc7540.MaxWithdraw(s.ctx, atReceipt, erc4626.NewMaxWithdrawRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().Zero(pending.Sign())
	s.Require().Zero(s.FulfilledShares.Cmp(claimable))
	s.Require().Zero(s.FulfilledShares.Cmp(maxRedeem))
	s.Require().Zero(s.RedeemAssets.Cmp(maxWithdraw))

	s.T().Logf("ERC7540 Test11FulfillRedeemMakesItClaimable Result")
	s.T().Logf("\tfulfilled %s shares for %s assets: pending %s, claimable %s, maxRedeem %s, maxWithdraw %s", s.FulfilledShares, s.RedeemAssets, pending, claimable, maxRedeem, maxWithdraw)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test12RedeemClaimsTheFulfilledAssets() {
	opts := bind.NewCallOptions().WithFrom(s.from)
	simulated, err := s.erc7540.CallRedeem(s.ctx, opts, erc4626.NewRedeemRequest(s.vault, s.FulfilledShares, s.from, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.RedeemAssets.Cmp(simulated))
	assetBefore, err := s.erc7540.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.asset, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7540.Redeem(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc4626.NewRedeemRequest(s.vault, s.FulfilledShares, s.from, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem claim reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(s.RedeemAssets.Cmp(withdrawals[0].Assets))
	s.Require().Zero(s.FulfilledShares.Cmp(withdrawals[0].Shares))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	assetAfter, err := s.erc7540.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.asset, s.from))
	s.Require().NoError(err)
	claimable, err := s.erc7540.ClaimableRedeemRequest(s.ctx, atReceipt, NewClaimableRedeemRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	supply, err := s.erc7540.TotalSupply(s.ctx, atReceipt, erc20.NewTotalSupplyRequest(s.vault))
	s.Require().NoError(err)
	s.Require().Zero(s.RedeemAssets.Cmp(new(big.Int).Sub(assetAfter, assetBefore)))
	s.Require().Zero(claimable.Sign())
	s.Require().Zero(supply.Sign(), "the redeemed shares are burned by the time the request is claimed")

	s.T().Logf("ERC7540 Test12RedeemClaimsTheFulfilledAssets Result")
	s.T().Logf("\tredeemed %s shares -> %s assets, claimable left %s, share supply %s", s.FulfilledShares, s.RedeemAssets, claimable, supply)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test13ControllerCannotBeItsOwnOperator() {
	ok, err := s.erc7540.CallSetOperator(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSetOperatorRequest(s.vault, s.from, true))
	s.Require().ErrorIs(err, ErrInvalidSelfOperator)
	s.Require().False(ok)

	s.T().Logf("ERC7540 Test13ControllerCannotBeItsOwnOperator Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC7540Suite) Test14RevokeOperator() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7540.SetOperator(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetOperatorRequest(s.vault, s.operator, false))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setOperator(false) reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	sets, err := ExtractOperatorSets(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(sets, 1)
	s.Require().False(sets[0].Approved)

	approved, err := s.erc7540.IsOperator(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewIsOperatorRequest(s.vault, s.from, s.operator))
	s.Require().NoError(err)
	s.Require().False(approved)

	s.T().Logf("ERC7540 Test14RevokeOperator Result")
	s.T().Logf("\tOperatorSet(%s, %s, %t), isOperator now %t", sets[0].Controller, sets[0].Operator, sets[0].Approved, approved)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test15RevokedOperatorCannotWithdrawOrRedeem() {
	opts := bind.NewCallOptions().WithFrom(s.operator)
	assets, withdrawErr := s.erc7540.CallWithdraw(s.ctx, opts, erc4626.NewWithdrawRequest(s.vault, big.NewInt(1), s.operator, s.from))
	s.Require().ErrorIs(withdrawErr, ErrInvalidOperator)
	s.Require().NotErrorIs(withdrawErr, erc4626.ErrUnknown)
	s.Require().Nil(assets)

	shares, redeemErr := s.erc7540.CallRedeem(s.ctx, opts, erc4626.NewRedeemRequest(s.vault, big.NewInt(1), s.operator, s.from))
	s.Require().ErrorIs(redeemErr, ErrInvalidOperator)
	s.Require().NotErrorIs(redeemErr, erc4626.ErrUnknown)
	s.Require().Nil(shares)

	s.T().Logf("ERC7540 Test15RevokedOperatorCannotWithdrawOrRedeem Result")
	s.T().Logf("\twithdraw as %s for controller %s: %v", s.operator, s.from, withdrawErr)
	s.T().Logf("\tredeem as %s for controller %s: %v", s.operator, s.from, redeemErr)
}

func (s *ERC7540Suite) Test16PartialFulfillSplitsPendingAndClaimable() {
	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc7540.Approve(s.ctx, bind.NewTransactOptions(s.key, approveTmpl), erc20.NewApproveRequest(s.asset, s.vault, s.DepositAssets))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	requestTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	requestTx, err := s.erc7540.RequestDeposit(s.ctx, bind.NewTransactOptions(s.key, requestTmpl), NewRequestDepositRequest(s.vault, s.DepositAssets, s.from, s.from))
	s.Require().NoError(err)
	requestHash, err := requestTx.Hash()
	s.Require().NoError(err)
	requestReceipt, err := tx.WaitForReceipt(s.ctx, s.client, requestHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(requestReceipt.Status, "requestDeposit reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(requestReceipt.EffectiveGasPrice, new(big.Int).SetUint64(requestReceipt.GasUsed)))

	assets, shares := big.NewInt(6e18), new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18))
	fulfillData, err := abi.NewFunction("fulfillDeposit", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), nil).EncodeCall(assets, shares, s.from)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.vault, big.NewInt(0), fulfillData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fulfillDeposit reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	pending, err := s.erc7540.PendingDepositRequest(s.ctx, at, NewPendingDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	claimable, err := s.erc7540.ClaimableDepositRequest(s.ctx, at, NewClaimableDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxDeposit, err := s.erc7540.MaxDeposit(s.ctx, at, erc4626.NewMaxDepositRequest(s.vault, s.from))
	s.Require().NoError(err)
	maxMint, err := s.erc7540.MaxMint(s.ctx, at, erc4626.NewMaxMintRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().Equal("4000000000000000000", pending.String(), "the unfulfilled part stays Pending")
	s.Require().Equal("6000000000000000000", claimable.String())
	s.Require().Equal("6000000000000000000", maxDeposit.String())
	s.Require().Equal("10000000000000000000", maxMint.String())

	tooMuch, err := s.erc7540.CallDepositWithController(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewDepositWithControllerRequest(s.vault, s.DepositAssets, s.from, s.from))
	s.Require().ErrorIs(err, erc4626.ErrExceededMaxDeposit, "only the Claimable part can be claimed")
	s.Require().Nil(tooMuch)

	s.T().Logf("ERC7540 Test16PartialFulfillSplitsPendingAndClaimable Result")
	s.T().Logf("\tfulfilled %s of %s assets for %s shares: pending %s, claimable %s, maxMint %s", assets, s.DepositAssets, shares, pending, claimable, maxMint)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7540Suite) Test17PartialDepositClaimsRoundAgainstTheClaimer() {
	depositTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	depositTx, err := s.erc7540.DepositWithController(s.ctx, bind.NewTransactOptions(s.key, depositTmpl), NewDepositWithControllerRequest(s.vault, big.NewInt(1e18), s.from, s.from))
	s.Require().NoError(err)
	depositHash, err := depositTx.Hash()
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.ctx, s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "partial deposit claim reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed)))
	deposits, err := erc4626.ExtractDeposits(depositReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().Equal("1000000000000000000", deposits[0].Assets.String())
	s.Require().Equal("1666666666666666666", deposits[0].Shares.String(), "deposit claims round shares down")

	mintTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	mintTx, err := s.erc7540.MintWithController(s.ctx, bind.NewTransactOptions(s.key, mintTmpl), NewMintWithControllerRequest(s.vault, big.NewInt(1e18), s.from, s.from))
	s.Require().NoError(err)
	mintHash, err := mintTx.Hash()
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "partial mint claim reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintReceipt.EffectiveGasPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	mints, err := erc4626.ExtractDeposits(mintReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(mints, 1)
	s.Require().Equal("600000000000000000", mints[0].Assets.String(), "mint claims round assets up")
	s.Require().Equal("1000000000000000000", mints[0].Shares.String())

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(mintReceipt.BlockNumber))
	claimable, err := s.erc7540.ClaimableDepositRequest(s.ctx, at, NewClaimableDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxMint, err := s.erc7540.MaxMint(s.ctx, at, erc4626.NewMaxMintRequest(s.vault, s.from))
	s.Require().NoError(err)
	pending, err := s.erc7540.PendingDepositRequest(s.ctx, at, NewPendingDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	s.Require().Equal("4400000000000000000", claimable.String())
	s.Require().Equal("7333333333333333334", maxMint.String())
	s.Require().Equal("4000000000000000000", pending.String(), "claiming does not touch the Pending part")

	restTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	restTx, err := s.erc7540.DepositWithController(s.ctx, bind.NewTransactOptions(s.key, restTmpl), NewDepositWithControllerRequest(s.vault, claimable, s.from, s.from))
	s.Require().NoError(err)
	restHash, err := restTx.Hash()
	s.Require().NoError(err)
	restReceipt, err := tx.WaitForReceipt(s.ctx, s.client, restHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(restReceipt.Status, "final deposit claim reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(restReceipt.EffectiveGasPrice, new(big.Int).SetUint64(restReceipt.GasUsed)))
	rest, err := erc4626.ExtractDeposits(restReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(rest, 1)
	s.Require().Equal("7333333333333333334", rest[0].Shares.String(), "claiming the full Claimable balance drains the rounding residue")

	at = bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(restReceipt.BlockNumber))
	claimable, err = s.erc7540.ClaimableDepositRequest(s.ctx, at, NewClaimableDepositRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxMint, err = s.erc7540.MaxMint(s.ctx, at, erc4626.NewMaxMintRequest(s.vault, s.from))
	s.Require().NoError(err)
	balance, err := s.erc7540.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().Zero(claimable.Sign())
	s.Require().Zero(maxMint.Sign())
	s.Require().Equal("10000000000000000000", balance.String(), "three partial claims add up to the fulfilled shares")

	s.T().Logf("ERC7540 Test17PartialDepositClaimsRoundAgainstTheClaimer Result")
	s.T().Logf("\tdeposit 1e18 -> %s shares, mint 1e18 shares <- %s assets, rest %s -> %s shares, balance %s", deposits[0].Shares, mints[0].Assets, rest[0].Assets, rest[0].Shares, balance)
	s.T().Logf("\tTx: %s, %s, %s", depositHash, mintHash, restHash)
}

func (s *ERC7540Suite) Test18PartialRedeemFulfillAndClaims() {
	shares := new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18))
	requestTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	requestTx, err := s.erc7540.RequestRedeem(s.ctx, bind.NewTransactOptions(s.key, requestTmpl), NewRequestRedeemRequest(s.vault, shares, s.from, s.from))
	s.Require().NoError(err)
	requestHash, err := requestTx.Hash()
	s.Require().NoError(err)
	requestReceipt, err := tx.WaitForReceipt(s.ctx, s.client, requestHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(requestReceipt.Status, "requestRedeem reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(requestReceipt.EffectiveGasPrice, new(big.Int).SetUint64(requestReceipt.GasUsed)))

	fulfillData, err := abi.NewFunction("fulfillRedeem", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), nil).EncodeCall(big.NewInt(4e18), big.NewInt(3e18), s.from)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.vault, big.NewInt(0), fulfillData).WithGasLimitBuffer(s.LimitBuffer)
	fulfillHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	fulfillReceipt, err := tx.WaitForReceipt(s.ctx, s.client, fulfillHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fulfillReceipt.Status, "fulfillRedeem reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fulfillReceipt.EffectiveGasPrice, new(big.Int).SetUint64(fulfillReceipt.GasUsed)))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(fulfillReceipt.BlockNumber))
	pending, err := s.erc7540.PendingRedeemRequest(s.ctx, at, NewPendingRedeemRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	claimable, err := s.erc7540.ClaimableRedeemRequest(s.ctx, at, NewClaimableRedeemRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxRedeem, err := s.erc7540.MaxRedeem(s.ctx, at, erc4626.NewMaxRedeemRequest(s.vault, s.from))
	s.Require().NoError(err)
	maxWithdraw, err := s.erc7540.MaxWithdraw(s.ctx, at, erc4626.NewMaxWithdrawRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().Equal("6000000000000000000", pending.String())
	s.Require().Equal("4000000000000000000", claimable.String())
	s.Require().Equal("4000000000000000000", maxRedeem.String())
	s.Require().Equal("3000000000000000000", maxWithdraw.String())

	withdrawTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	withdrawTx, err := s.erc7540.Withdraw(s.ctx, bind.NewTransactOptions(s.key, withdrawTmpl), erc4626.NewWithdrawRequest(s.vault, big.NewInt(1e18), s.from, s.from))
	s.Require().NoError(err)
	withdrawHash, err := withdrawTx.Hash()
	s.Require().NoError(err)
	withdrawReceipt, err := tx.WaitForReceipt(s.ctx, s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "partial withdraw claim reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(withdrawReceipt.EffectiveGasPrice, new(big.Int).SetUint64(withdrawReceipt.GasUsed)))
	withdrawals, err := erc4626.ExtractWithdrawals(withdrawReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Equal("1000000000000000000", withdrawals[0].Assets.String())
	s.Require().Equal("1333333333333333334", withdrawals[0].Shares.String(), "withdraw claims round shares up")

	redeemTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	redeemTx, err := s.erc7540.Redeem(s.ctx, bind.NewTransactOptions(s.key, redeemTmpl), erc4626.NewRedeemRequest(s.vault, big.NewInt(1e18), s.from, s.from))
	s.Require().NoError(err)
	redeemHash, err := redeemTx.Hash()
	s.Require().NoError(err)
	redeemReceipt, err := tx.WaitForReceipt(s.ctx, s.client, redeemHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(redeemReceipt.Status, "partial redeem claim reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(redeemReceipt.EffectiveGasPrice, new(big.Int).SetUint64(redeemReceipt.GasUsed)))
	redeems, err := erc4626.ExtractWithdrawals(redeemReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(redeems, 1)
	s.Require().Equal("750000000000000000", redeems[0].Assets.String(), "redeem claims round assets down")
	s.Require().Equal("1000000000000000000", redeems[0].Shares.String())

	at = bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(redeemReceipt.BlockNumber))
	pending, err = s.erc7540.PendingRedeemRequest(s.ctx, at, NewPendingRedeemRequestRequest(s.vault, big.NewInt(0), s.from))
	s.Require().NoError(err)
	maxRedeem, err = s.erc7540.MaxRedeem(s.ctx, at, erc4626.NewMaxRedeemRequest(s.vault, s.from))
	s.Require().NoError(err)
	maxWithdraw, err = s.erc7540.MaxWithdraw(s.ctx, at, erc4626.NewMaxWithdrawRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().Equal("6000000000000000000", pending.String(), "claiming does not touch the Pending part")
	s.Require().Equal("1666666666666666666", maxRedeem.String())
	s.Require().Equal("1250000000000000000", maxWithdraw.String())

	s.T().Logf("ERC7540 Test18PartialRedeemFulfillAndClaims Result")
	s.T().Logf("\twithdraw 1e18 assets <- %s shares, redeem 1e18 shares -> %s assets; pending %s, claimable %s shares / %s assets", withdrawals[0].Shares, redeems[0].Assets, pending, maxRedeem, maxWithdraw)
	s.T().Logf("\tTx: %s, %s, %s", fulfillHash, withdrawHash, redeemHash)
}
