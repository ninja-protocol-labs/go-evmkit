package erc5192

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC5192Suite struct {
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

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	from     *types.Address
	holder   *types.Address
	token    *types.Address
	erc5192  *ERC5192
	totalFee *big.Int
}

func TestERC5192Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC5192Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc5192",
		ByteCode:            testenv.ERC5192TokenMockByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String), nil),
	})
}

func (s *ERC5192Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc5192 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	holderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.holder = core.PubkeyToAddress(holderKey.PublicKey())

	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.Constructor.Inputs(), []any{"evmkit 5192", "SBT5192"}), salt)
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "ERC5192TokenMock deploy reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.token, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", s.token)

	s.T().Logf("SetupSuite: deployed ERC5192TokenMock %s (tx %s, block %d, gas %d); holder %s is a fresh, never-funded key", s.token, hash, receipt.BlockNumber, receipt.GasUsed, s.holder)
}

func (s *ERC5192Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil)
	for _, tokenID := range []*big.Int{big.NewInt(1), big.NewInt(2)} {
		if s.token == nil {
			break
		}
		if _, err := s.erc5192.OwnerOf(ctx, nil, erc721.NewOwnerOfRequest(s.token, tokenID)); err != nil {
			continue
		}
		burnData, err := burnFn.EncodeCall(tokenID)
		if !s.Assert().NoError(err) {
			continue
		}
		burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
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
		if !s.Assert().True(burnReceipt.Status, "burn of token %s reverted (tx %s)", tokenID, burnHash) {
			continue
		}
		s.T().Logf("TearDownSuite: burned token %s (tx %s)", tokenID, burnHash)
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
		s.T().Logf("ERC5192Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC5192Suite) Test01ReportsERC5192ThroughERC165() {
	soulbound, err := s.erc5192.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(soulbound)
	nft, err := s.erc5192.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.InterfaceID{0x80, 0xac, 0x58, 0xcd}))
	s.Require().NoError(err)
	s.Require().True(nft, "ERC-5192 requires ERC-721")
	invalid, err := s.erc5192.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("ERC5192 Test01ReportsERC5192ThroughERC165 Result")
	s.T().Logf("\ttoken %s: 0xb45a3c0e %t, erc721 %t, 0xffffffff %t", s.token, soulbound, nft, invalid)
}

func (s *ERC5192Suite) Test02LockedMintEmitsLocked() {
	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256, abi.Bool), nil).EncodeCall(s.from, big.NewInt(1), true)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "locked mint reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	locks, err := ExtractLocks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(locks, 1, "a token minted locked should emit Locked")
	s.Require().True(locks[0].Contract.Equal(s.token))
	s.Require().Equal(int64(1), locks[0].TokenID.Int64())
	unlocks, err := ExtractUnlocks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(unlocks)

	locked, err := s.erc5192.Locked(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewLockedRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(locked)

	s.T().Logf("ERC5192 Test02LockedMintEmitsLocked Result")
	s.T().Logf("\tLocked(%s) from %s; locked %t", locks[0].TokenID, locks[0].Contract, locked)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5192Suite) Test03UnlockedMintEmitsUnlockedAndTransfers() {
	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256, abi.Bool), nil).EncodeCall(s.from, big.NewInt(2), false)
	s.Require().NoError(err)
	mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	mintHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "unlocked mint reverted")
	s.Require().NotNil(mintReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintReceipt.EffectiveGasPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))

	unlocks, err := ExtractUnlocks(mintReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(unlocks, 1, "a token minted unlocked should emit Unlocked")
	s.Require().Equal(int64(2), unlocks[0].TokenID.Int64())
	locks, err := ExtractLocks(mintReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(locks)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc5192.TransferFrom(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc721.NewTransferFromRequest(s.token, s.from, s.holder, big.NewInt(2)))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transfer of an unlocked token reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	owner, err := s.erc5192.OwnerOf(s.ctx, atReceipt, erc721.NewOwnerOfRequest(s.token, big.NewInt(2)))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.holder))
	locked, err := s.erc5192.Locked(s.ctx, atReceipt, NewLockedRequest(s.token, big.NewInt(2)))
	s.Require().NoError(err)
	s.Require().False(locked)

	s.T().Logf("ERC5192 Test03UnlockedMintEmitsUnlockedAndTransfers Result")
	s.T().Logf("\tUnlocked(%s) at mint (tx %s); transferred to %s (tx %s); locked %t", unlocks[0].TokenID, mintHash, owner, hash, locked)
}

func (s *ERC5192Suite) Test04EveryTransferOfALockedTokenReverts() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	opts := bind.NewTransactOptions(s.key, tmpl)

	signed, err := s.erc5192.TransferFrom(s.ctx, opts, erc721.NewTransferFromRequest(s.token, s.from, s.holder, big.NewInt(1)))
	s.Require().ErrorIs(err, erc721.ErrUnknown, "the lock error is the implementation's own")
	s.Require().ErrorIs(MapRevertError(err), ErrUnknown)
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().Contains(string(rpcErr.Data), "1d8fc136")
	s.Require().Nil(signed)
	transferErr := err

	signed, err = s.erc5192.SafeTransferFrom(s.ctx, opts, erc721.NewSafeTransferFromRequest(s.token, s.from, s.holder, big.NewInt(1)))
	s.Require().ErrorIs(err, erc721.ErrUnknown)
	s.Require().Nil(signed)

	signed, err = s.erc5192.SafeTransferFromWithData(s.ctx, opts, erc721.NewSafeTransferFromWithDataRequest(s.token, s.from, s.holder, big.NewInt(1), []byte("soulbound")))
	s.Require().ErrorIs(err, erc721.ErrUnknown)
	s.Require().Nil(signed)

	owner, err := s.erc5192.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))

	s.T().Logf("ERC5192 Test04EveryTransferOfALockedTokenReverts Result")
	s.T().Logf("\ttransferFrom: %v", transferErr)
	s.T().Logf("\towner still %s", owner)
}

func (s *ERC5192Suite) Test05ApprovalDoesNotBypassTheLock() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc5192.Approve(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc721.NewApproveRequest(s.token, s.holder, big.NewInt(1)))
	s.Require().NoError(err, "approving a locked token is not a transfer")
	hash, err := signed.Hash()
	s.Require().NoError(err, "approving a locked token is not a transfer")
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	approved, err := s.erc5192.GetApproved(s.ctx, atReceipt, erc721.NewGetApprovedRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(approved.Equal(s.holder))

	transferData, err := abi.NewFunction("transferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.holder, big.NewInt(1))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.holder).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.token, transferData)
	s.Require().ErrorIs(MapRevertError(err), ErrUnknown)
	s.Require().NotErrorIs(MapRevertError(err), erc721.ErrInsufficientApproval, "the approval is valid; only the lock stops it")
	var rpcErr *rpc.ResponseError
	s.Require().ErrorAs(err, &rpcErr)
	s.Require().Contains(string(rpcErr.Data), "1d8fc136")

	s.T().Logf("ERC5192 Test05ApprovalDoesNotBypassTheLock Result")
	s.T().Logf("\tapproved %s (tx %s); its transferFrom: %v", approved, hash, MapRevertError(err))
}

func (s *ERC5192Suite) Test06UnlockEmitsUnlockedAndFreesTransfers() {
	unlockData, err := abi.NewFunction("unlock", abi.NewTypes(abi.Uint256), nil).EncodeCall(big.NewInt(1))
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), unlockData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unlock reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	unlocks, err := ExtractUnlocks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(unlocks, 1)
	s.Require().Equal(int64(1), unlocks[0].TokenID.Int64())

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.erc5192.Locked(s.ctx, atReceipt, NewLockedRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().False(after)
	before, err := s.erc5192.Locked(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewLockedRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(before)

	transferData, err := abi.NewFunction("transferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.holder, big.NewInt(1))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.holder).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.token, transferData)
	s.Require().NoError(err, "the approved holder may now move it")

	s.T().Logf("ERC5192 Test06UnlockEmitsUnlockedAndFreesTransfers Result")
	s.T().Logf("\tUnlocked(%s); locked %t at block %d, %t at block %d; approved transfer simulates", unlocks[0].TokenID, after, receipt.BlockNumber, before, receipt.BlockNumber-1)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *ERC5192Suite) Test07LockBindsATokenHeldElsewhere() {
	lockFn := abi.NewFunction("lock", abi.NewTypes(abi.Uint256), nil)
	var receipts []*core.Receipt
	for _, tokenID := range []*big.Int{big.NewInt(1), big.NewInt(2)} {
		lockData, err := lockFn.EncodeCall(tokenID)
		s.Require().NoError(err)
		cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), lockData).WithGasLimitBuffer(s.LimitBuffer)
		hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "lock of %s reverted", tokenID)
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		receipts = append(receipts, receipt)
	}

	locks, err := ExtractLocks(receipts[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(locks, 1)
	s.Require().Equal(int64(2), locks[0].TokenID.Int64())

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipts[1].BlockNumber))
	relocked, err := s.erc5192.Locked(s.ctx, atReceipt, NewLockedRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(relocked)
	held, err := s.erc5192.Locked(s.ctx, atReceipt, NewLockedRequest(s.token, big.NewInt(2)))
	s.Require().NoError(err)
	s.Require().True(held)

	transferData, err := abi.NewFunction("transferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), nil).EncodeCall(s.holder, s.from, big.NewInt(2))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.holder).WithBlock(encoding.Hex.EncodeUint64(receipts[1].BlockNumber)), s.token, transferData)
	s.Require().ErrorIs(MapRevertError(err), ErrUnknown, "even the owner cannot move a locked token")

	s.T().Logf("ERC5192 Test07LockBindsATokenHeldElsewhere Result")
	s.T().Logf("\ttoken 1 relocked %t; token 2 held by %s locked %t; owner's transfer: %v", relocked, s.holder, held, MapRevertError(err))
}

func (s *ERC5192Suite) Test08LockedOnAnUnmintedTokenReverts() {
	locked, err := s.erc5192.Locked(s.ctx, nil, NewLockedRequest(s.token, big.NewInt(99)))
	s.Require().ErrorIs(err, erc721.ErrNonexistentToken, "queries about tokens owned by the zero address throw")
	s.Require().False(locked)

	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	locked, err = s.erc5192.Locked(s.ctx, nil, NewLockedRequest(s.token, maxUint))
	s.Require().ErrorIs(err, erc721.ErrNonexistentToken)
	s.Require().False(locked)

	s.T().Logf("ERC5192 Test08LockedOnAnUnmintedTokenReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC5192Suite) Test09LockedTokenCanStillBeBurned() {
	burnData, err := abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil).EncodeCall(big.NewInt(1))
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "burn of a locked token reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
	unlocks, err := ExtractUnlocks(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(unlocks)

	gone, err := s.erc5192.Locked(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewLockedRequest(s.token, big.NewInt(1)))
	s.Require().ErrorIs(err, erc721.ErrNonexistentToken)
	s.Require().False(gone)
	burnErr := err
	before, err := s.erc5192.Locked(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewLockedRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().True(before)

	s.T().Logf("ERC5192 Test09LockedTokenCanStillBeBurned Result")
	s.T().Logf("\tlocked %t before the burn, after: %v", before, burnErr)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5192Suite) Test10LockedReadsTheLockFlagFromStorage() {
	idWord := make([]byte, 32)
	idWord[31] = 2
	lockSlot := make([]byte, 32)
	lockSlot[31] = 6
	slot := [32]byte(core.Keccak256(append(append([]byte{}, idWord...), lockSlot...)).Bytes())
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.token, slot, [32]byte{}))

	overridden, err := s.erc5192.Locked(s.ctx, opts, NewLockedRequest(s.token, big.NewInt(2)))
	s.Require().NoError(err)
	s.Require().False(overridden, "the override lands on the mock's _locked mapping")
	live, err := s.erc5192.Locked(s.ctx, nil, NewLockedRequest(s.token, big.NewInt(2)))
	s.Require().NoError(err)
	s.Require().True(live)

	transferData, err := abi.NewFunction("transferFrom", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), nil).EncodeCall(s.holder, s.from, big.NewInt(2))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.holder).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.token, slot, [32]byte{})), s.token, transferData)
	s.Require().NoError(err, "with the flag cleared the same transfer goes through")

	s.T().Logf("ERC5192 Test10LockedReadsTheLockFlagFromStorage Result")
	s.T().Logf("\ttoken 2 live locked %t, overridden locked %t", live, overridden)
}
