package ethrenewerv1

import (
	"context"
	"crypto/rand"
	"errors"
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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ETHRenewerV1Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	RenewerHex          string
	PaymentTokenHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	renewer       *ETHRenewerV1
	token         *erc20.ERC20
	key           *types.PrivateKey
	from          *types.Address
	contract      *types.Address
	paymentToken  *types.Address
	baseRegistrar *types.Address
	beneficiary   *types.Address
	nameExpiresFn *abi.Function
	unregistered  string
	totalFee      *big.Int
}

func TestETHRenewerV1Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.ETHRenewerV1 == "" || c.Addresses.Protocol.ENS.PaymentToken == "" {
		t.Skip("testenv: no ETHRenewerV1 with a mintable payment token configured for this network")
	}

	suite.Run(t, &ETHRenewerV1Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RenewerHex:          c.Addresses.Protocol.ENS.ETHRenewerV1,
		PaymentTokenHex:     c.Addresses.Protocol.ENS.PaymentToken,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ETHRenewerV1Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.renewer = New(s.client)
	s.token = erc20.New(s.client)
	s.totalFee = big.NewInt(0)
	s.contract = types.MustNewAddressFromHex(s.RenewerHex)
	s.paymentToken = types.MustNewAddressFromHex(s.PaymentTokenHex)
	s.nameExpiresFn = abi.NewFunction("nameExpires", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.baseRegistrar, err = s.renewer.BaseRegistrar(s.ctx, nil, ethregistrar.NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.beneficiary, err = s.renewer.Beneficiary(s.ctx, nil, ethregistrar.NewContractRequest(s.contract))
	s.Require().NoError(err)
	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.unregistered = fmt.Sprintf("evmkit-%x", random)

	mintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
	mintData, err := mintFn.EncodeCall(s.from, big.NewInt(1_000_000_000))
	s.Require().NoError(err)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.paymentToken, mintData)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.T().Logf("SetupSuite: renewer %s over v1 BaseRegistrar %s, beneficiary %s, payment token %s minted to %s (tx %s)", s.contract, s.baseRegistrar, s.beneficiary, s.paymentToken, s.from, hash)
}

func (s *ETHRenewerV1Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ETHRenewerV1Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ETHRenewerV1Suite) Test01RenewerReportsItsSurface() {
	for _, id := range []erc165.InterfaceID{ethregistrar.IETHRenewerID, ethregistrar.IRentPriceOracleProviderID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.renewer.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	for _, id := range []erc165.InterfaceID{ethregistrar.IETHRegistrarID, {0x7f, 0x58, 0x28, 0xd0}, {0xff, 0xff, 0xff, 0xff}} {
		ok, err := s.renewer.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().False(ok, "0x%x", id)
	}

	req := ethregistrar.NewContractRequest(s.contract)
	minDuration, err := s.renewer.MinRenewDuration(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Equal(uint64(1), minDuration)
	grace, err := s.renewer.GracePeriod(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().Positive(grace)
	registry, err := s.renewer.ETHRegistry(s.ctx, nil, req)
	s.Require().NoError(err)
	oracle, err := s.renewer.RentPriceOracle(s.ctx, nil, req)
	s.Require().NoError(err)
	wrapper, err := s.renewer.NameWrapper(s.ctx, nil, req)
	s.Require().NoError(err)
	controller, err := s.renewer.WrappedController(s.ctx, nil, req)
	s.Require().NoError(err)
	for _, addr := range []*types.Address{registry, oracle, wrapper, controller, s.baseRegistrar} {
		var code string
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", addr.String(), rpc.BlockTagLatest, &code)))
		s.Require().NotEqual("0x", code, "%s must be a contract", addr)
	}

	owner, err := s.renewer.Owner(s.ctx, nil, erc5313.NewOwnerRequest(s.contract))
	s.Require().NoError(err)
	registrarOwner, err := s.renewer.Owner(s.ctx, nil, erc5313.NewOwnerRequest(s.baseRegistrar))
	s.Require().NoError(err)
	s.Require().True(registrarOwner.Equal(s.contract), "the renewer must own the v1 BaseRegistrar")

	s.T().Logf("ETHRenewerV1 Test01RenewerReportsItsSurface Result")
	s.T().Logf("\towner %s, GRACE_PERIOD %d, MIN_RENEW_DURATION %d", owner, grace, minDuration)
	s.T().Logf("\tETH_REGISTRY %s, rentPriceOracle %s, BENEFICIARY %s", registry, oracle, s.beneficiary)
	s.T().Logf("\tNAME_WRAPPER %s, WRAPPED_CONTROLLER %s, BASE_REGISTRAR %s owned by %s", wrapper, controller, s.baseRegistrar, registrarOwner)
}

func (s *ETHRenewerV1Suite) Test02PremigratedNamesAreRenewable() {
	renewable, err := s.renewer.IsRenewable(s.ctx, nil, ethregistrar.NewLabelRequest(s.contract, "test"))
	s.Require().NoError(err)
	s.Require().True(renewable)
	grace, err := s.renewer.GetRemainingGracePeriod(s.ctx, nil, ethregistrar.NewLabelRequest(s.contract, "test"))
	s.Require().NoError(err)
	s.Require().Zero(grace)
	second, err := s.renewer.GetRenewPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.contract, "test", 1, s.paymentToken))
	s.Require().NoError(err)
	day, err := s.renewer.GetRenewPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.contract, "test", 86400, s.paymentToken))
	s.Require().NoError(err)
	s.Require().Positive(second.Sign())
	s.Require().Positive(day.Cmp(second))

	s.T().Logf("ETHRenewerV1 Test02PremigratedNamesAreRenewable Result")
	s.T().Logf("\ttest: renewable %t, remaining grace %d, price 1 s %s, 1 day %s", renewable, grace, second, day)
}

func (s *ETHRenewerV1Suite) Test03QuotesRejectBadInput() {
	renewable, err := s.renewer.IsRenewable(s.ctx, nil, ethregistrar.NewLabelRequest(s.contract, s.unregistered))
	s.Require().NoError(err)
	s.Require().False(renewable)
	_, notRenewable := s.renewer.GetRenewPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.contract, s.unregistered, 1, s.paymentToken))
	s.Require().ErrorIs(notRenewable, ethregistrar.ErrNameNotRenewable)

	_, tooShort := s.renewer.GetRenewPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.contract, "test", 0, s.paymentToken))
	s.Require().ErrorIs(tooShort, ethregistrar.ErrDurationTooShort)
	typed, ok := errors.AsType[*ethregistrar.DurationTooShortError](tooShort)
	s.Require().True(ok)
	s.Require().Equal(uint64(0), typed.Duration)
	s.Require().Equal(uint64(1), typed.MinDuration)

	_, unsupported := s.renewer.GetRenewPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.contract, "test", 1, types.MustNewAddressFromHex("0x0000000000000000000000000000000000000001")))
	s.Require().ErrorIs(unsupported, ethregistrar.ErrPaymentTokenNotSupported)

	s.T().Logf("ETHRenewerV1 Test03QuotesRejectBadInput Result")
	s.T().Logf("\t%s: renewable %t, price -> %v", s.unregistered, renewable, notRenewable)
	s.T().Logf("\tzero duration -> %v", tooShort)
	s.T().Logf("\tunsupported token -> %v", unsupported)
}

func (s *ETHRenewerV1Suite) Test04RenewWithoutAllowanceFailsOnPayment() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())

	called := s.renewer.CallRenew(s.ctx, bind.NewCallOptions().WithFrom(stranger), ethregistrar.NewRenewRequest(s.contract, ethregistrar.NewRenewData("test", 1, [32]byte{}), s.paymentToken))
	s.Require().ErrorIs(called, erc20.ErrInsufficientAllowance)

	s.T().Logf("ETHRenewerV1 Test04RenewWithoutAllowanceFailsOnPayment Result")
	s.T().Logf("\trenew(test, 1 s) from %s -> %v", stranger, called)
}

func (s *ETHRenewerV1Suite) Test05RenewExtendsV2AndV1() {
	rd := ethregistrar.NewRenewData("test", 1, [32]byte(core.Keccak256([]byte("go-evmkit")).Bytes()))
	price, err := s.renewer.GetRenewPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.contract, rd.Label, rd.Duration, s.paymentToken))
	s.Require().NoError(err)
	signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.paymentToken, s.contract, price))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.Require().NoError(s.renewer.CallRenew(s.ctx, bind.NewCallOptions().WithFrom(s.from), ethregistrar.NewRenewRequest(s.contract, rd, s.paymentToken)))
	signed, err = s.renewer.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), ethregistrar.NewRenewRequest(s.contract, rd, s.paymentToken))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renew reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ethregistrar.ExtractNamesRenewed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.contract))
	s.Require().Positive(events[0].TokenID.Sign())
	s.Require().Equal(rd.Label, events[0].Label)
	s.Require().Equal(rd.Duration, events[0].Duration)
	s.Require().True(events[0].PaymentToken.Equal(s.paymentToken))
	s.Require().Equal(rd.Referrer[:], events[0].Referrer.Bytes())
	s.Require().Zero(events[0].Amount.Cmp(price))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.from))
	s.Require().True(transfers[0].To.Equal(s.beneficiary))
	s.Require().Zero(transfers[0].Value.Cmp(price))

	expiresData, err := s.nameExpiresFn.EncodeCall(new(big.Int).SetBytes(core.Keccak256([]byte("test")).Bytes()))
	s.Require().NoError(err)
	before, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), s.baseRegistrar, expiresData)
	s.Require().NoError(err)
	after, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.baseRegistrar, expiresData)
	s.Require().NoError(err)
	v1Before, v1After := new(big.Int).SetBytes(before), new(big.Int).SetBytes(after)
	s.Require().Zero(new(big.Int).Sub(v1After, v1Before).Cmp(big.NewInt(int64(rd.Duration))), "the v1 BaseRegistrar expiry moves with the v2 one")

	s.T().Logf("ETHRenewerV1 Test05RenewExtendsV2AndV1 Result")
	s.T().Logf("\trenew(test, %d s) for %s paid to %s; v2 expiry now %d", rd.Duration, price, s.beneficiary, events[0].NewExpiry)
	s.T().Logf("\tv1 nameExpires %s -> %s", v1Before, v1After)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ETHRenewerV1Suite) Test06RenewBatchPaysOnceForEveryEntry() {
	rds := []ethregistrar.RenewData{*ethregistrar.NewRenewData("test", 1, [32]byte{}), *ethregistrar.NewRenewData("alice", 1, [32]byte{31: 1})}
	total := big.NewInt(0)
	for _, rd := range rds {
		price, err := s.renewer.GetRenewPrice(s.ctx, nil, ethregistrar.NewPriceRequest(s.contract, rd.Label, rd.Duration, s.paymentToken))
		s.Require().NoError(err)
		total.Add(total, price)
	}
	signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.paymentToken, s.contract, total))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	signed, err = s.renewer.RenewBatch(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), ethregistrar.NewRenewBatchRequest(s.contract, rds, s.paymentToken))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renewBatch reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ethregistrar.ExtractNamesRenewed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 2)
	sum := big.NewInt(0)
	for i, event := range events {
		s.Require().Equal(rds[i].Label, event.Label)
		s.Require().Equal(rds[i].Referrer[:], event.Referrer.Bytes())
		sum.Add(sum, event.Amount)
	}
	s.Require().Zero(sum.Cmp(total))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().Zero(transfers[0].Value.Cmp(total))

	s.T().Logf("ETHRenewerV1 Test06RenewBatchPaysOnceForEveryEntry Result")
	s.T().Logf("\trenewBatch(test, alice; 1 s each) -> one transfer of %s; expiries %d, %d", total, events[0].NewExpiry, events[1].NewExpiry)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ETHRenewerV1Suite) Test07SyncWrapperIsOpenToAnyone() {
	s.Require().NoError(s.renewer.CallSyncWrapper(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSyncWrapperRequest(s.contract, nil)))
	unregistered := s.renewer.CallSyncWrapper(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewSyncWrapperRequest(s.contract, []string{s.unregistered}))
	s.Require().Error(unregistered)
	s.Require().NotErrorIs(unregistered, ethregistrar.ErrUnknown, "the v1 controller reverts with empty data")

	signed, err := s.renewer.SyncWrapper(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSyncWrapperRequest(s.contract, []string{"test"}))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "syncWrapper reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	wrapper, err := s.renewer.NameWrapper(s.ctx, nil, ethregistrar.NewContractRequest(s.contract))
	s.Require().NoError(err)
	controllersFn := abi.NewFunction("controllers", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	controllersData, err := controllersFn.EncodeCall(wrapper)
	s.Require().NoError(err)
	raw, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.baseRegistrar, controllersData)
	s.Require().NoError(err)
	controller, err := controllersFn.DecodeSingleReturn[bool](raw)
	s.Require().NoError(err)
	s.Require().False(controller, "syncWrapper removes the NameWrapper controller again")

	s.T().Logf("ETHRenewerV1 Test07SyncWrapperIsOpenToAnyone Result")
	s.T().Logf("\tsyncWrapper([]) ok; syncWrapper([%s]) -> %v", s.unregistered, unregistered)
	s.T().Logf("\tsyncWrapper([test]) by %s, NameWrapper still a controller: %t", s.from, controller)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ETHRenewerV1Suite) Test08AdminWritesNeedTheOwner() {
	opts := bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil))
	_, oracle := s.renewer.SetRentPriceOracle(s.ctx, opts, NewSetRentPriceOracleRequest(s.contract, s.from))
	s.Require().ErrorIs(oracle, erc173.ErrUnauthorizedAccount)
	_, resolver := s.renewer.SetRegistrarResolver(s.ctx, opts, NewSetRegistrarResolverRequest(s.contract, s.from))
	s.Require().ErrorIs(resolver, erc173.ErrUnauthorizedAccount)
	_, registrar := s.renewer.TransferRegistrarOwnership(s.ctx, opts, NewTransferRegistrarOwnershipRequest(s.contract, s.from))
	s.Require().ErrorIs(registrar, erc173.ErrUnauthorizedAccount)
	_, transfer := s.renewer.TransferOwnership(s.ctx, opts, erc173.NewTransferOwnershipRequest(s.contract, s.from))
	s.Require().ErrorIs(transfer, erc173.ErrUnauthorizedAccount)
	signed, renounce := s.renewer.RenounceOwnership(s.ctx, opts, ethregistrar.NewContractRequest(s.contract))
	s.Require().ErrorIs(renounce, erc173.ErrUnauthorizedAccount)
	s.Require().Nil(signed)

	s.T().Logf("ETHRenewerV1 Test08AdminWritesNeedTheOwner Result")
	s.T().Logf("\tsetRentPriceOracle -> %v", oracle)
	s.T().Logf("\tsetRegistrarResolver -> %v; transferRegistrarOwnership -> %v", resolver, registrar)
	s.T().Logf("\ttransferOwnership -> %v; renounceOwnership -> %v", transfer, renounce)
}

func (s *ETHRenewerV1Suite) Test09OwnerOverrideReachesTheV1Registrar() {
	var ownerSlot, ownerValue [32]byte
	copy(ownerValue[12:], s.from.Bytes())
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.contract, ownerSlot, ownerValue))
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	resolverData, err := EncodeSetRegistrarResolver(s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, resolverData)
	s.Require().NoError(err)
	handOver, err := EncodeTransferRegistrarOwnership(s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, handOver)
	s.Require().NoError(err)

	zeroRegistrar, err := EncodeTransferRegistrarOwnership(zero)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, zeroRegistrar)
	registrarErr := MapRevertError(err)
	s.Require().ErrorIs(registrarErr, erc173.ErrInvalidOwner, "the v1 BaseRegistrar's v4 Ownable reason")
	zeroOwner, err := erc173.EncodeTransferOwnership(zero)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, zeroOwner)
	ownerErr := MapRevertError(err)
	s.Require().ErrorIs(ownerErr, erc173.ErrInvalidOwner)

	s.T().Logf("ETHRenewerV1 Test09OwnerOverrideReachesTheV1Registrar Result")
	s.T().Logf("\towner slot 0 overridden to %s: setRegistrarResolver and transferRegistrarOwnership simulate without revert", s.from)
	s.T().Logf("\ttransferRegistrarOwnership(0) -> %v", registrarErr)
	s.T().Logf("\ttransferOwnership(0) -> %v", ownerErr)
}
