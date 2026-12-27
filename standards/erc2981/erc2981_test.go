package erc2981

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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC2981Suite struct {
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
	ByteCode            string
	Constructor         *abi.Function
	DefaultFee          *big.Int
	SalePrice           *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client          rpc.Client
	key             *types.PrivateKey
	from            *types.Address
	defaultReceiver *types.Address
	tokenReceiver   *types.Address
	eoa             *types.Address
	registry        *types.Address
	erc2981         *ERC2981
	totalFee        *big.Int
}

func TestERC2981Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC2981Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc2981",
		ByteCode:            testenv.ERC2981RoyaltyMockByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.Address, abi.Uint96), nil),
		DefaultFee:          big.NewInt(500),
		SalePrice:           new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
	})
}

func (s *ERC2981Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc2981 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	defaultKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.defaultReceiver = core.PubkeyToAddress(defaultKey.PublicKey())
	tokenKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.tokenReceiver = core.PubkeyToAddress(tokenKey.PublicKey())
	eoaKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.eoa = core.PubkeyToAddress(eoaKey.PublicKey())

	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.Constructor.Inputs(), []any{s.defaultReceiver, s.DefaultFee}), salt)
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "ERC2981RoyaltyMock deploy reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.registry, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.registry.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed registry %s", s.registry)

	s.T().Logf("SetupSuite: deployed ERC2981RoyaltyMock %s (tx %s, block %d, gas %d)", s.registry, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("SetupSuite: default receiver %s at %s/10000, token receiver %s, EOA %s (fresh keys, never funded)", s.defaultReceiver, s.DefaultFee, s.tokenReceiver, s.eoa)
}

func (s *ERC2981Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC2981Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC2981Suite) Test01ReportsERC2981ThroughERC165() {
	royalty, err := s.erc2981.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.registry, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(royalty)
	base, err := s.erc2981.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.registry, erc165.IERC165ID))
	s.Require().NoError(err)
	s.Require().True(base)
	nft, err := s.erc2981.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.registry, erc165.InterfaceID{0x80, 0xac, 0x58, 0xcd}))
	s.Require().NoError(err)
	s.Require().False(nft, "the registry is not itself an ERC-721")
	invalid, err := s.erc2981.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.registry, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("ERC2981 Test01ReportsERC2981ThroughERC165 Result")
	s.T().Logf("\tregistry %s: 0x2a55205a %t, erc165 %t, erc721 %t, 0xffffffff %t", s.registry, royalty, base, nft, invalid)
}

func (s *ERC2981Suite) Test02DefaultRoyaltyAppliesToEveryTokenID() {
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	want := new(big.Int).Div(new(big.Int).Mul(s.SalePrice, s.DefaultFee), big.NewInt(10000))

	first, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.registry, big.NewInt(0), s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(first.Receiver.Equal(s.defaultReceiver))
	s.Require().Zero(want.Cmp(first.Amount))

	middle, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.registry, big.NewInt(1234567), s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(middle.Receiver.Equal(s.defaultReceiver))
	s.Require().Zero(want.Cmp(middle.Amount))

	last, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.registry, maxUint, s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(last.Receiver.Equal(s.defaultReceiver))
	s.Require().Zero(want.Cmp(last.Amount))

	s.T().Logf("ERC2981 Test02DefaultRoyaltyAppliesToEveryTokenID Result")
	s.T().Logf("\tids 0, 1234567, 2^256-1 at price %s: %s to %s", s.SalePrice, want, first.Receiver)
}

func (s *ERC2981Suite) Test03AmountRoundsDownAndNeverOverflows() {
	zero, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.registry, big.NewInt(1), big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(zero.Amount.Sign())
	s.Require().True(zero.Receiver.Equal(s.defaultReceiver), "the receiver is reported even when nothing is owed")

	below, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.registry, big.NewInt(1), big.NewInt(199)))
	s.Require().NoError(err)
	s.Require().Equal(int64(9), below.Amount.Int64(), "199 * 500 / 10000 = 9.95 rounds down")

	exact, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.registry, big.NewInt(1), big.NewInt(200)))
	s.Require().NoError(err)
	s.Require().Equal(int64(10), exact.Amount.Int64())

	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	huge, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.registry, big.NewInt(1), maxUint))
	s.Require().NoError(err)
	want := new(big.Int).Div(new(big.Int).Mul(maxUint, s.DefaultFee), big.NewInt(10000))
	s.Require().Zero(want.Cmp(huge.Amount), "OpenZeppelin v5.7.0 uses a full-precision mulDiv")

	s.T().Logf("ERC2981 Test03AmountRoundsDownAndNeverOverflows Result")
	s.T().Logf("\tprice 0 -> %s, 199 -> %s, 200 -> %s, 2^256-1 -> %s", zero.Amount, below.Amount, exact.Amount, huge.Amount)
}

func (s *ERC2981Suite) Test04TokenRoyaltyOverridesTheDefault() {
	tokenID := big.NewInt(7)
	setData, err := abi.NewFunction("setTokenRoyalty", abi.NewTypes(abi.Uint256, abi.Address, abi.Uint96), nil).EncodeCall(tokenID, s.tokenReceiver, big.NewInt(10000))
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.registry, big.NewInt(0), setData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setTokenRoyalty reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	full, err := s.erc2981.RoyaltyInfo(s.ctx, atReceipt, NewRoyaltyInfoRequest(s.registry, tokenID, s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(full.Receiver.Equal(s.tokenReceiver))
	s.Require().Zero(s.SalePrice.Cmp(full.Amount), "a 100% royalty takes the whole sale price, which ERC-2981 allows")

	neighbour, err := s.erc2981.RoyaltyInfo(s.ctx, atReceipt, NewRoyaltyInfoRequest(s.registry, big.NewInt(8), s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(neighbour.Receiver.Equal(s.defaultReceiver), "other ids keep the default")

	before, err := s.erc2981.RoyaltyInfo(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewRoyaltyInfoRequest(s.registry, tokenID, s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(before.Receiver.Equal(s.defaultReceiver), "the block before the override still reports the default")

	s.T().Logf("ERC2981 Test04TokenRoyaltyOverridesTheDefault Result")
	s.T().Logf("\tid 7: %s to %s (block %d), was %s to %s (block %d); id 8: %s", full.Amount, full.Receiver, receipt.BlockNumber, before.Amount, before.Receiver, receipt.BlockNumber-1, neighbour.Receiver)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *ERC2981Suite) Test05ResetTokenRoyaltyFallsBackToTheDefault() {
	tokenID := big.NewInt(7)
	resetData, err := abi.NewFunction("resetTokenRoyalty", abi.NewTypes(abi.Uint256), nil).EncodeCall(tokenID)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.registry, big.NewInt(0), resetData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "resetTokenRoyalty reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	after, err := s.erc2981.RoyaltyInfo(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewRoyaltyInfoRequest(s.registry, tokenID, s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(after.Receiver.Equal(s.defaultReceiver))
	s.Require().Zero(new(big.Int).Div(new(big.Int).Mul(s.SalePrice, s.DefaultFee), big.NewInt(10000)).Cmp(after.Amount))

	before, err := s.erc2981.RoyaltyInfo(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewRoyaltyInfoRequest(s.registry, tokenID, s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(before.Receiver.Equal(s.tokenReceiver))

	s.T().Logf("ERC2981 Test05ResetTokenRoyaltyFallsBackToTheDefault Result")
	s.T().Logf("\tid 7: %s to %s, was %s to %s", after.Amount, after.Receiver, before.Amount, before.Receiver)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC2981Suite) Test06BasisPointRoyaltyOnTheLastTokenID() {
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	setData, err := abi.NewFunction("setTokenRoyalty", abi.NewTypes(abi.Uint256, abi.Address, abi.Uint96), nil).EncodeCall(maxUint, s.tokenReceiver, big.NewInt(1))
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.registry, big.NewInt(0), setData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setTokenRoyalty reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	under, err := s.erc2981.RoyaltyInfo(s.ctx, atReceipt, NewRoyaltyInfoRequest(s.registry, maxUint, big.NewInt(9999)))
	s.Require().NoError(err)
	s.Require().True(under.Receiver.Equal(s.tokenReceiver))
	s.Require().Zero(under.Amount.Sign(), "1 bp of 9999 rounds down to nothing")

	one, err := s.erc2981.RoyaltyInfo(s.ctx, atReceipt, NewRoyaltyInfoRequest(s.registry, maxUint, big.NewInt(10000)))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), one.Amount.Int64())

	s.T().Logf("ERC2981 Test06BasisPointRoyaltyOnTheLastTokenID Result")
	s.T().Logf("\tid 2^256-1 at 1 bp: 9999 -> %s, 10000 -> %s to %s", under.Amount, one.Amount, one.Receiver)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC2981Suite) Test07DeletedDefaultReportsNoRoyalty() {
	deleteData, err := abi.NewFunction("deleteDefaultRoyalty", nil, nil).EncodeCall()
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.registry, big.NewInt(0), deleteData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deleteDefaultRoyalty reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	none, err := s.erc2981.RoyaltyInfo(s.ctx, atReceipt, NewRoyaltyInfoRequest(s.registry, big.NewInt(0), s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(none.Receiver.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")), "no royalty is the zero receiver")
	s.Require().Zero(none.Amount.Sign())

	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	kept, err := s.erc2981.RoyaltyInfo(s.ctx, atReceipt, NewRoyaltyInfoRequest(s.registry, maxUint, big.NewInt(10000)))
	s.Require().NoError(err)
	s.Require().True(kept.Receiver.Equal(s.tokenReceiver), "a token royalty survives deleting the default")
	s.Require().Equal(int64(1), kept.Amount.Int64())

	restoreData, err := abi.NewFunction("setDefaultRoyalty", abi.NewTypes(abi.Address, abi.Uint96), nil).EncodeCall(s.defaultReceiver, s.DefaultFee)
	s.Require().NoError(err)
	restoreCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.registry, big.NewInt(0), restoreData).WithGasLimitBuffer(s.LimitBuffer)
	restoreHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), restoreCfg, s.key)
	s.Require().NoError(err)
	restoreReceipt, err := tx.WaitForReceipt(s.ctx, s.client, restoreHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(restoreReceipt.Status, "setDefaultRoyalty reverted")
	s.Require().NotNil(restoreReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(restoreReceipt.EffectiveGasPrice, new(big.Int).SetUint64(restoreReceipt.GasUsed)))
	restored, err := s.erc2981.RoyaltyInfo(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(restoreReceipt.BlockNumber)), NewRoyaltyInfoRequest(s.registry, big.NewInt(0), s.SalePrice))
	s.Require().NoError(err)
	s.Require().True(restored.Receiver.Equal(s.defaultReceiver))

	s.T().Logf("ERC2981 Test07DeletedDefaultReportsNoRoyalty Result")
	s.T().Logf("\tdeleted (tx %s, block %d): id 0 -> %s to %s; id 2^256-1 -> %s to %s", hash, receipt.BlockNumber, none.Amount, none.Receiver, kept.Amount, kept.Receiver)
	s.T().Logf("\trestored (tx %s, block %d): id 0 -> %s to %s", restoreHash, restoreReceipt.BlockNumber, restored.Amount, restored.Receiver)
}

func (s *ERC2981Suite) Test08RoyaltyInfoReadsStorageAsIs() {
	var slot0 [32]byte
	copy(slot0[12:], s.eoa.Bytes())
	slot0[10], slot0[11] = 0x57, 0xe4
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.registry, [32]byte{}, slot0))

	info, err := s.erc2981.RoyaltyInfo(s.ctx, opts, NewRoyaltyInfoRequest(s.registry, big.NewInt(0), big.NewInt(1000)))
	s.Require().NoError(err)
	s.Require().True(info.Receiver.Equal(s.eoa), "the override lands on _defaultRoyaltyInfo.receiver")
	s.Require().Equal(int64(2250), info.Amount.Int64(), "a 225% fraction no setter would accept is returned unclamped")

	s.T().Logf("ERC2981 Test08RoyaltyInfoReadsStorageAsIs Result")
	s.T().Logf("\toverridden default 22500/10000: 1000 -> %s to %s", info.Amount, info.Receiver)
}

func (s *ERC2981Suite) Test09OverflowingRoyaltyRevertsAsUnknown() {
	var slot0 [32]byte
	copy(slot0[12:], s.eoa.Bytes())
	slot0[10], slot0[11] = 0x4e, 0x20
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.registry, [32]byte{}, slot0))
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	info, err := s.erc2981.RoyaltyInfo(s.ctx, opts, NewRoyaltyInfoRequest(s.registry, big.NewInt(0), maxUint))
	s.Require().ErrorIs(err, ErrUnknown)
	s.Require().Nil(info)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().Contains(string(rpcErr.Data), "4e487b71", "mulDiv panics when 200% of 2^256-1 does not fit")

	s.T().Logf("ERC2981 Test09OverflowingRoyaltyRevertsAsUnknown Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC2981Suite) Test10SetterRevertsMapToSentinels() {
	setDefault := abi.NewFunction("setDefaultRoyalty", abi.NewTypes(abi.Address, abi.Uint96), nil)
	setToken := abi.NewFunction("setTokenRoyalty", abi.NewTypes(abi.Uint256, abi.Address, abi.Uint96), nil)
	zeroAddress := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	asActor := bind.NewCallOptions().WithFrom(s.from)

	tooHigh, err := setDefault.EncodeCall(s.defaultReceiver, big.NewInt(10001))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, asActor, s.registry, tooHigh)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidDefaultRoyalty)
	tooHighErr := MapRevertError(err)

	noReceiver, err := setDefault.EncodeCall(zeroAddress, big.NewInt(1))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, asActor, s.registry, noReceiver)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidDefaultRoyaltyReceiver)

	tokenTooHigh, err := setToken.EncodeCall(big.NewInt(9), s.tokenReceiver, big.NewInt(10001))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, asActor, s.registry, tokenTooHigh)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidTokenRoyalty)

	tokenNoReceiver, err := setToken.EncodeCall(big.NewInt(9), zeroAddress, big.NewInt(1))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, asActor, s.registry, tokenNoReceiver)
	s.Require().ErrorIs(MapRevertError(err), ErrInvalidTokenRoyaltyReceiver)

	full, err := setToken.EncodeCall(big.NewInt(9), s.tokenReceiver, big.NewInt(10000))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, asActor, s.registry, full)
	s.Require().NoError(err, "exactly the denominator is accepted")

	s.T().Logf("ERC2981 Test10SetterRevertsMapToSentinels Result")
	s.T().Logf("\t10001/10000: %v", tooHighErr)
}

func (s *ERC2981Suite) Test11AccountWithoutCodeIsNotARoyaltyRegistry() {
	info, err := s.erc2981.RoyaltyInfo(s.ctx, nil, NewRoyaltyInfoRequest(s.eoa, big.NewInt(0), s.SalePrice))
	s.Require().ErrorContains(err, "erc2981: royaltyInfo: ", "an empty return is a decode error, never a zero royalty")
	s.Require().NotErrorIs(err, ErrUnknown)
	s.Require().Nil(info)

	s.T().Logf("ERC2981 Test11AccountWithoutCodeIsNotARoyaltyRegistry Result")
	s.T().Logf("\tEOA %s: %v", s.eoa, err)
}
