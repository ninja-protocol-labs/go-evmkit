package erc4337

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/arbitrum/nodeinterface"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC4337Suite struct {
	suite.Suite

	PrivateKeyHex         string
	RPCURL                string
	ChainID               *big.Int
	EntryPointHex         string
	Simple7702Hex         string
	CaliburHex            string
	FactoryHex            string
	MulticallHex          string
	NodeInterfaceHex      string
	NativeSymbol          string
	NativeDecimals        int
	Timeout               time.Duration
	ReceiptPollInterval   time.Duration
	ReceiptTimeout        time.Duration
	LimitBuffer           uint64
	VerificationGas       *big.Int
	DeployVerificationGas *big.Int
	CallGas               *big.Int
	PreVerificationGas    *big.Int
	DepositValue          *big.Int
	StakeValue            *big.Int

	client        rpc.Client
	key           *types.PrivateKey
	from          *types.Address
	entryPoint    *types.Address
	delegate      *types.Address
	calibur       *types.Address
	factory       *types.Address
	multicall     *types.Address
	nodeInterface *types.Address
	recipient     *types.Address
	accountKey    *types.PrivateKey
	account       *types.Address
	simpleAccount *types.Address
	ownerKey      *types.PrivateKey
	salt          *big.Int

	mu          *sync.Mutex
	totalFee    *big.Int
	authorities []*types.PrivateKey
}

func TestERC4337Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.EntryPointV08 == "" {
		t.Skip("testenv: no EntryPoint v0.8 configured for this network")
	}

	suite.Run(t, &ERC4337Suite{
		PrivateKeyHex:         c.ActorPrivateKeyHex,
		RPCURL:                c.RPCURL,
		ChainID:               big.NewInt(int64(c.Constant.ChainID)),
		EntryPointHex:         c.Addresses.Standard.EntryPointV08,
		Simple7702Hex:         c.Addresses.Standard.Simple7702Account,
		CaliburHex:            c.Addresses.Protocol.Uniswap.Calibur,
		FactoryHex:            c.Addresses.Standard.SimpleAccountFactoryV08,
		MulticallHex:          c.Addresses.Standard.Multicall,
		NodeInterfaceHex:      c.Addresses.Protocol.Arbitrum.NodeInterface,
		NativeSymbol:          c.Constant.NativeSymbol,
		NativeDecimals:        c.Constant.NativeDecimals,
		Timeout:               10 * time.Minute,
		ReceiptPollInterval:   c.Constant.ReceiptPollInterval,
		ReceiptTimeout:        c.Constant.ReceiptTimeout,
		LimitBuffer:           150,
		VerificationGas:       big.NewInt(150_000),
		DeployVerificationGas: big.NewInt(500_000),
		CallGas:               big.NewInt(300_000),
		PreVerificationGas:    big.NewInt(60_000),
		DepositValue:          big.NewInt(1_000_000_000_000),
		StakeValue:            big.NewInt(1_000_000_000_000),
	})
}

func (s *ERC4337Suite) SetupSuite() {
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.entryPoint, err = types.NewAddressFromHex(s.EntryPointHex)
	s.Require().NoError(err)
	if s.Simple7702Hex != "" {
		s.delegate, err = types.NewAddressFromHex(s.Simple7702Hex)
		s.Require().NoError(err)
	}
	if s.CaliburHex != "" {
		s.calibur, err = types.NewAddressFromHex(s.CaliburHex)
		s.Require().NoError(err)
	}
	if s.FactoryHex != "" {
		s.factory, err = types.NewAddressFromHex(s.FactoryHex)
		s.Require().NoError(err)
	}
	if s.MulticallHex != "" {
		s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
		s.Require().NoError(err)
	}
	if s.NodeInterfaceHex != "" {
		s.nodeInterface, err = types.NewAddressFromHex(s.NodeInterfaceHex)
		s.Require().NoError(err)
	}

	runtime := fmt.Appendf(nil, "go-evmkit-erc4337-%d", time.Now().UnixNano())
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", runtime)).Bytes()[12:])
	s.salt = new(big.Int).SetBytes(core.Keccak256(fmt.Appendf(nil, "%s-salt", runtime)).Bytes())

	var nativeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &nativeHex)))
	info, err := New(s.client).GetDepositInfo(s.T().Context(), nil, NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: chain %s, actor/bundler %s holds %s wei", s.ChainID, s.from, nativeHex)
	s.T().Logf("SetupSuite: EntryPoint %s, Simple7702Account %s, Calibur %s, SimpleAccountFactory %s, Multicall3 %s, NodeInterface %s", s.entryPoint, s.delegate, s.calibur, s.factory, s.multicall, s.nodeInterface)
	s.T().Logf("SetupSuite: actor deposit %s, staked %t, stake %s, unstakeDelaySec %d, withdrawTime %d", info.Deposit, info.Staked, info.Stake, info.UnstakeDelaySec, info.WithdrawTime)
	s.T().Logf("SetupSuite: recipient %s, factory salt %s", s.recipient, s.salt)
	s.T().Logf("SetupSuite: gas per op: verification %s (deploy %s), call %s, preVerification %s; LimitBuffer %d%%", s.VerificationGas, s.DeployVerificationGas, s.CallGas, s.PreVerificationGas, s.LimitBuffer)
}

func (s *ERC4337Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, len(s.authorities))
		for i, authorityKey := range s.authorities {
			authority := core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), rpc.BlockTagLatest, &nonceHex)))
			nonce, err := encoding.Hex.DecodeBig(nonceHex)
			s.Require().NoError(err)
			revocation, err := eip7702.NewRevocation(s.ChainID, nonce.Uint64())
			s.Require().NoError(err)
			s.Require().NoError(revocation.Sign(authorityKey))
			revocations[i] = *revocation
		}

		revokeCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).WithGasLimitBuffer(s.LimitBuffer)
		var revokeBuilder tx.Builder = tx.NewSetCodeTxBuilder()
		if s.nodeInterface != nil {
			revokeBuilder = nodeinterface.NewSetCodeTxBuilder(s.nodeInterface)
		}
		revokeHash, err := tx.Submit(ctx, s.client, revokeBuilder, revokeCfg, s.key)
		s.Require().NoError(err)
		revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
		revokePrice := revokeReceipt.EffectiveGasPrice
		s.Require().NotNil(revokePrice)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokePrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))
		s.mu.Unlock()
		s.T().Logf("TearDownSuite: revoked %d delegations (tx %s)", len(s.authorities), revokeHash)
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
		s.T().Logf("ERC4337Suite total fee spent (incl. account funding): %s %s", decimal, s.NativeSymbol)
	}
}

func (s *ERC4337Suite) Test01EntryPointSurface() {
	client := New(s.client)

	typehash, err := client.GetPackedUserOpTypeHash(s.T().Context(), nil, NewEntryPointRequest(s.entryPoint))
	s.Require().NoError(err)
	s.Require().True(typehash.Equal(PackedUserOperationTypehash))

	separator, err := client.GetDomainSeparatorV4(s.T().Context(), nil, NewEntryPointRequest(s.entryPoint))
	s.Require().NoError(err)
	want, err := eip712.DomainSeparator(eip712.NewDomain("ERC4337", "1", s.ChainID, s.entryPoint, nil))
	s.Require().NoError(err)
	s.Require().True(separator.Equal(want))

	creator, err := client.SenderCreator(s.T().Context(), nil, NewEntryPointRequest(s.entryPoint))
	s.Require().NoError(err)
	s.Require().Equal("0x449ED7C3e6Fee6a97311d4b55475DF59C44AdD33", creator.String())

	for _, id := range [][4]byte{InterfaceIDIEntryPoint, InterfaceIDIStakeManager, InterfaceIDINonceManager, InterfaceIDEntryPoint, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := erc165.New(s.client).SupportsInterface(s.T().Context(), nil, erc165.NewSupportsInterfaceRequest(s.entryPoint, id))
		s.Require().NoError(err)
		s.Require().True(ok, "interface %x", id)
	}
	ok, err := erc165.New(s.client).SupportsInterface(s.T().Context(), nil, erc165.NewSupportsInterfaceRequest(s.entryPoint, [4]byte{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	if s.multicall == nil {
		s.T().Logf("ERC4337 Test01EntryPointSurface Result")
		s.T().Logf("\ttypehash %s, domain separator %s, senderCreator %s; no Multicall3 for delegateAndRevert", typehash, separator, creator)
		return
	}
	blockNumberData, err := abi.NewFunction("getBlockNumber", nil, abi.NewTypes(abi.Uint256)).EncodeCall()
	s.Require().NoError(err)
	result, err := client.DelegateAndRevert(s.T().Context(), nil, NewDelegateAndRevertRequest(s.entryPoint, s.multicall, blockNumberData))
	s.Require().NoError(err)
	s.Require().True(result.Success)
	s.Require().Len(result.Ret, 32)
	blockNumber := new(big.Int).SetBytes(result.Ret)
	s.Require().Positive(blockNumber.Sign())
	failed, err := client.DelegateAndRevert(s.T().Context(), nil, NewDelegateAndRevertRequest(s.entryPoint, s.multicall, []byte{0xde, 0xad, 0xbe, 0xef}))
	s.Require().NoError(err)
	s.Require().False(failed.Success)

	s.T().Logf("ERC4337 Test01EntryPointSurface Result")
	s.T().Logf("\tEntryPoint: %s (chain %s)", s.entryPoint, s.ChainID)
	s.T().Logf("\tgetPackedUserOpTypeHash: %s (== PackedUserOperationTypehash)", typehash)
	s.T().Logf("\tgetDomainSeparatorV4: %s (== eip712 ERC4337/1/%s/%s)", separator, s.ChainID, s.entryPoint)
	s.T().Logf("\tsenderCreator: %s", creator)
	s.T().Logf("\tsupportsInterface: IEntryPoint %x, IStakeManager %x, INonceManager %x, full %x, IERC165 01ffc9a7 -> true; ffffffff -> false", InterfaceIDIEntryPoint, InterfaceIDIStakeManager, InterfaceIDINonceManager, InterfaceIDEntryPoint)
	s.T().Logf("\tdelegateAndRevert(%s, getBlockNumber): success %t, ret %s -> block %s", s.multicall, result.Success, encoding.Hex.EncodePrefixed(result.Ret), blockNumber)
	s.T().Logf("\tdelegateAndRevert(%s, 0xdeadbeef): success %t, ret %s", s.multicall, failed.Success, encoding.Hex.EncodePrefixed(failed.Ret))
}

func (s *ERC4337Suite) Test02UserOpHashMatchesLocal() {
	client := New(s.client)
	senderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	sender := core.PubkeyToAddress(senderKey.PublicKey())
	op := UserOperation{
		Sender:                        sender,
		Nonce:                         big.NewInt(42),
		CallData:                      []byte{0xb6, 0x1d, 0x27, 0xf6},
		CallGasLimit:                  s.CallGas,
		VerificationGasLimit:          s.VerificationGas,
		PreVerificationGas:            s.PreVerificationGas,
		MaxFeePerGas:                  big.NewInt(3_000_000_000),
		MaxPriorityFeePerGas:          big.NewInt(1_000_000_000),
		Paymaster:                     types.MustNewAddressFromHex("0x888888888888Ec68A58AB8094Cc1AD20Ba3D2402"),
		PaymasterVerificationGasLimit: big.NewInt(70_000),
		PaymasterPostOpGasLimit:       big.NewInt(30_000),
		PaymasterData:                 []byte{0x01, 0x02},
		Signature:                     []byte{0xff},
	}

	onchain, err := client.GetUserOpHash(s.T().Context(), nil, NewGetUserOpHashRequest(s.entryPoint, &op))
	s.Require().NoError(err)
	local, err := op.HashV08(s.entryPoint, s.ChainID, nil)
	s.Require().NoError(err)
	s.Require().True(onchain.Equal(local))

	if s.delegate == nil {
		s.T().Logf("ERC4337 Test02UserOpHashMatchesLocal Result")
		s.T().Logf("\tplain op hash %s matches; no Simple7702Account on this network", onchain)
		return
	}
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	override := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(sender, designator))
	eip7702Op := op
	eip7702Op.Factory = EIP7702Marker.Copy()
	onchain7702, err := client.GetUserOpHash(s.T().Context(), override, NewGetUserOpHashRequest(s.entryPoint, &eip7702Op))
	s.Require().NoError(err)
	local7702, err := eip7702Op.HashV08(s.entryPoint, s.ChainID, s.delegate)
	s.Require().NoError(err)
	s.Require().True(onchain7702.Equal(local7702))
	s.Require().False(onchain7702.Equal(onchain))

	eip7702Op.FactoryData = []byte{0xc4, 0xd6, 0x6d, 0xe8}
	onchainInit, err := client.GetUserOpHash(s.T().Context(), override, NewGetUserOpHashRequest(s.entryPoint, &eip7702Op))
	s.Require().NoError(err)
	localInit, err := eip7702Op.HashV08(s.entryPoint, s.ChainID, s.delegate)
	s.Require().NoError(err)
	s.Require().True(onchainInit.Equal(localInit))
	s.Require().False(onchainInit.Equal(onchain7702))

	_, err = client.GetUserOpHash(s.T().Context(), nil, NewGetUserOpHashRequest(s.entryPoint, &eip7702Op))
	s.Require().Error(err, "a 7702 op hash needs the sender's delegation")

	s.T().Logf("ERC4337 Test02UserOpHashMatchesLocal Result")
	s.T().Logf("\tsender %s (fresh key, nonce %s, paymaster %s)", sender, op.Nonce, op.Paymaster)
	s.T().Logf("\tplain:            onchain %s == local %s", onchain, local)
	s.T().Logf("\t7702 (override):  onchain %s == local %s (delegate %s)", onchain7702, local7702, s.delegate)
	s.T().Logf("\t7702+initData:    onchain %s == local %s (initData %s)", onchainInit, localInit, encoding.Hex.EncodePrefixed(eip7702Op.FactoryData))
	s.T().Logf("\tundelegated 7702 sender: %v", err)
}

func (s *ERC4337Suite) Test03Nonces() {
	client := New(s.client)
	senderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	sender := core.PubkeyToAddress(senderKey.PublicKey())
	maxKey := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), MaxNonceKeyBits), big.NewInt(1))

	for _, key := range []*big.Int{big.NewInt(0), big.NewInt(5), maxKey} {
		nonce, err := client.GetNonce(s.T().Context(), nil, NewGetNonceRequest(s.entryPoint, sender, key))
		s.Require().NoError(err)
		want, err := PackNonce(key, 0)
		s.Require().NoError(err)
		s.Require().Zero(want.Cmp(nonce), "key %s", key)
		gotKey, sequence, err := UnpackNonce(nonce)
		s.Require().NoError(err)
		s.Require().Zero(key.Cmp(gotKey))
		s.Require().Zero(sequence)
		seq, err := client.NonceSequenceNumber(s.T().Context(), nil, NewNonceSequenceNumberRequest(s.entryPoint, sender, key))
		s.Require().NoError(err)
		s.Require().Zero(seq.Sign())
	}

	_, err = client.GetNonce(s.T().Context(), nil, NewGetNonceRequest(s.entryPoint, sender, new(big.Int).Add(maxKey, big.NewInt(1))))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)

	s.T().Logf("ERC4337 Test03Nonces Result")
	s.T().Logf("\tfresh sender %s", sender)
	for _, key := range []*big.Int{big.NewInt(0), big.NewInt(5), maxKey} {
		packed, err := PackNonce(key, 0)
		s.Require().NoError(err)
		s.T().Logf("\tkey %s -> getNonce 0x%s, sequence 0", key, packed.Text(16))
	}
	s.T().Logf("\tkey 2^192 rejected before RPC: %v", err)
}

func (s *ERC4337Suite) Test04GetSenderAddress() {
	if s.factory == nil {
		s.T().Skip("testenv: no SimpleAccountFactory v0.8 configured for this network")
	}
	client := New(s.client)
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	createData, err := abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address)).EncodeCall(owner, s.salt)
	s.Require().NoError(err)
	initCode := append(s.factory.Bytes(), createData...)

	sender, err := client.GetSenderAddress(s.T().Context(), nil, NewGetSenderAddressRequest(s.entryPoint, initCode))
	s.Require().NoError(err)
	getAddress := abi.NewFunction("getAddress", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address))
	getAddressData, err := getAddress.EncodeCall(owner, s.salt)
	s.Require().NoError(err)
	out, err := bind.Call(s.T().Context(), s.client, nil, s.factory, getAddressData)
	s.Require().NoError(err)
	predicted, err := getAddress.DecodeSingleReturn[*types.Address](out)
	s.Require().NoError(err)
	s.Require().True(sender.Equal(predicted))
	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(sender))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.EmptyCode, code.Kind, "getSenderAddress must not deploy")

	eoaFactory := types.NewAddressFromBytes(core.Keccak256(initCode).Bytes()[12:])
	zero, err := client.GetSenderAddress(s.T().Context(), nil, NewGetSenderAddressRequest(s.entryPoint, append(eoaFactory.Bytes(), createData...)))
	s.Require().NoError(err)
	s.Require().True(zero.IsZero())

	_, err = client.GetSenderAddress(s.T().Context(), nil, NewGetSenderAddressRequest(s.entryPoint, initCode[:19]))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)

	s.T().Logf("ERC4337 Test04GetSenderAddress Result")
	s.T().Logf("\tfactory %s, owner %s, salt %s", s.factory, owner, s.salt)
	s.T().Logf("\tinitCode %d bytes: %s", len(initCode), encoding.Hex.EncodePrefixed(initCode))
	s.T().Logf("\tgetSenderAddress -> %s, factory.getAddress -> %s, code %s", sender, predicted, code.Kind)
	s.T().Logf("\tEOA factory %s -> %s", eoaFactory, zero)
	s.T().Logf("\t19-byte initCode rejected before RPC: %v", err)
}

func (s *ERC4337Suite) Test05DepositAndWithdraw() {
	client := New(s.client)
	before, err := client.BalanceOf(s.T().Context(), nil, NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, depositHash, err := client.DepositTo(s.T().Context(), bind.NewTransactOptions(s.key, tmpl).WithValue(s.DepositValue), NewDepositToRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "depositTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed)))
	s.mu.Unlock()

	deposits, err := ExtractDeposits(depositReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.entryPoint))
	s.Require().True(deposits[0].Account.Equal(s.from))
	total := new(big.Int).Add(before, s.DepositValue)
	s.Require().Zero(total.Cmp(deposits[0].TotalDeposit))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(depositReceipt.BlockNumber))
	balance, err := client.BalanceOf(s.T().Context(), at, NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	s.Require().Zero(total.Cmp(balance))
	info, err := client.GetDepositInfo(s.T().Context(), at, NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	s.Require().Zero(total.Cmp(info.Deposit))

	signed, hash, err := client.WithdrawTo(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewWithdrawToRequest(s.entryPoint, s.from, new(big.Int).Add(total, big.NewInt(1))))
	s.Require().ErrorIs(err, ErrWithdrawAmountTooLarge)
	s.Require().Nil(signed)
	s.Require().Nil(hash)
	tooLarge := err

	_, withdrawHash, err := client.WithdrawTo(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewWithdrawToRequest(s.entryPoint, s.from, total))
	s.Require().NoError(err)
	withdrawReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "withdrawTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(withdrawReceipt.EffectiveGasPrice, new(big.Int).SetUint64(withdrawReceipt.GasUsed)))
	s.mu.Unlock()

	withdrawals, err := ExtractWithdrawals(withdrawReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Account.Equal(s.from))
	s.Require().True(withdrawals[0].WithdrawAddress.Equal(s.from))
	s.Require().Zero(total.Cmp(withdrawals[0].Amount))
	after, err := client.BalanceOf(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(withdrawReceipt.BlockNumber)), NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	s.Require().Zero(after.Sign())

	s.T().Logf("ERC4337 Test05DepositAndWithdraw Result")
	s.T().Logf("\tdeposit before: %s", before)
	s.T().Logf("\tdepositTo(%s) value %s: Deposited{account %s, totalDeposit %s}", s.from, s.DepositValue, deposits[0].Account, deposits[0].TotalDeposit)
	s.T().Logf("\t\ttx %s (block %d, gas %d, price %s)", depositHash, depositReceipt.BlockNumber, depositReceipt.GasUsed, depositReceipt.EffectiveGasPrice)
	s.T().Logf("\tbalanceOf %s, getDepositInfo.deposit %s at block %d", balance, info.Deposit, depositReceipt.BlockNumber)
	s.T().Logf("\twithdrawTo(%s) rejected on estimate: %v", new(big.Int).Add(total, big.NewInt(1)), tooLarge)
	s.T().Logf("\twithdrawTo(%s, %s): Withdrawn{account %s, withdrawAddress %s, amount %s}", s.from, total, withdrawals[0].Account, withdrawals[0].WithdrawAddress, withdrawals[0].Amount)
	s.T().Logf("\t\ttx %s (block %d, gas %d, price %s)", withdrawHash, withdrawReceipt.BlockNumber, withdrawReceipt.GasUsed, withdrawReceipt.EffectiveGasPrice)
	s.T().Logf("\tdeposit after: %s", after)
}

func (s *ERC4337Suite) Test06StakeLifecycle() {
	client := New(s.client)
	start, err := client.GetDepositInfo(s.T().Context(), nil, NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	if start.Staked || start.Stake.Sign() != 0 || start.UnstakeDelaySec != 0 {
		s.T().Skipf("actor %s still holds stake from an earlier run: %+v", s.from, start)
	}

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	opts := bind.NewTransactOptions(s.key, tmpl)

	_, _, notStaked := client.UnlockStake(s.T().Context(), opts, NewEntryPointRequest(s.entryPoint))
	s.Require().ErrorIs(notStaked, ErrNotStaked)
	_, _, noStake := client.WithdrawStake(s.T().Context(), opts, NewWithdrawStakeRequest(s.entryPoint, s.from))
	s.Require().ErrorIs(noStake, ErrNoStakeToWithdraw)
	_, _, noDelay := client.AddStake(s.T().Context(), opts.WithValue(s.StakeValue), NewAddStakeRequest(s.entryPoint, 0))
	s.Require().ErrorIs(noDelay, ErrUnstakeDelayRequired)
	_, _, noValue := client.AddStake(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewAddStakeRequest(s.entryPoint, 2))
	s.Require().ErrorIs(noValue, ErrNoStakeSpecified)

	_, lockHash, err := client.AddStake(s.T().Context(), bind.NewTransactOptions(s.key, tmpl).WithValue(s.StakeValue), NewAddStakeRequest(s.entryPoint, 2))
	s.Require().NoError(err)
	lockReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, lockHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(lockReceipt.Status, "addStake reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(lockReceipt.EffectiveGasPrice, new(big.Int).SetUint64(lockReceipt.GasUsed)))
	s.mu.Unlock()
	locks, err := ExtractStakeLocks(lockReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(locks, 1)
	s.Require().True(locks[0].Account.Equal(s.from))
	s.Require().Zero(s.StakeValue.Cmp(locks[0].TotalStaked))
	s.Require().Equal(int64(2), locks[0].UnstakeDelaySec.Int64())
	staked, err := client.GetDepositInfo(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(lockReceipt.BlockNumber)), NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	s.Require().True(staked.Staked)
	s.Require().Zero(s.StakeValue.Cmp(staked.Stake))
	s.Require().Equal(uint32(2), staked.UnstakeDelaySec)
	s.Require().Zero(staked.WithdrawTime)

	_, _, decrease := client.AddStake(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewAddStakeRequest(s.entryPoint, 1))
	s.Require().ErrorIs(decrease, ErrCannotDecreaseUnstakeTime)
	_, _, locked := client.WithdrawStake(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewWithdrawStakeRequest(s.entryPoint, s.from))
	s.Require().ErrorIs(locked, ErrStakeNotUnlocked)

	_, unlockHash, err := client.UnlockStake(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewEntryPointRequest(s.entryPoint))
	s.Require().NoError(err)
	unlockReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, unlockHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(unlockReceipt.Status, "unlockStake reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(unlockReceipt.EffectiveGasPrice, new(big.Int).SetUint64(unlockReceipt.GasUsed)))
	s.mu.Unlock()
	unlocks, err := ExtractStakeUnlocks(unlockReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(unlocks, 1)
	s.Require().True(unlocks[0].Account.Equal(s.from))
	unlocked, err := client.GetDepositInfo(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(unlockReceipt.BlockNumber)), NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	s.Require().False(unlocked.Staked)
	s.Require().Equal(unlocks[0].WithdrawTime.Uint64(), unlocked.WithdrawTime)

	_, _, twice := client.UnlockStake(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewEntryPointRequest(s.entryPoint))
	s.Require().ErrorIs(twice, ErrAlreadyUnstaking)

	var withdrawHash *types.Hash
	var notDue error
	attempts := 0
	deadline := time.Now().Add(60 * time.Second)
	for {
		attempts++
		_, withdrawHash, err = client.WithdrawStake(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewWithdrawStakeRequest(s.entryPoint, s.from))
		if errors.Is(err, ErrStakeWithdrawalNotDue) {
			notDue = err
		}
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "stake not withdrawable after its delay")
	withdrawReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, withdrawHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(withdrawReceipt.Status, "withdrawStake reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(withdrawReceipt.EffectiveGasPrice, new(big.Int).SetUint64(withdrawReceipt.GasUsed)))
	s.mu.Unlock()
	stakeWithdrawals, err := ExtractStakeWithdrawals(withdrawReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(stakeWithdrawals, 1)
	s.Require().True(stakeWithdrawals[0].Account.Equal(s.from))
	s.Require().True(stakeWithdrawals[0].WithdrawAddress.Equal(s.from))
	s.Require().Zero(s.StakeValue.Cmp(stakeWithdrawals[0].Amount))
	end, err := client.GetDepositInfo(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(withdrawReceipt.BlockNumber)), NewAccountRequest(s.entryPoint, s.from))
	s.Require().NoError(err)
	s.Require().False(end.Staked)
	s.Require().Zero(end.Stake.Sign())
	s.Require().Zero(end.UnstakeDelaySec)
	s.Require().Zero(end.WithdrawTime)

	s.T().Logf("ERC4337 Test06StakeLifecycle Result")
	s.T().Logf("\tstart: staked %t, stake %s, unstakeDelaySec %d, withdrawTime %d", start.Staked, start.Stake, start.UnstakeDelaySec, start.WithdrawTime)
	s.T().Logf("\tunlockStake before staking: %v", notStaked)
	s.T().Logf("\twithdrawStake before staking: %v", noStake)
	s.T().Logf("\taddStake(0): %v", noDelay)
	s.T().Logf("\taddStake(2) without value: %v", noValue)
	s.T().Logf("\taddStake(2) value %s: StakeLocked{account %s, totalStaked %s, unstakeDelaySec %s}", s.StakeValue, locks[0].Account, locks[0].TotalStaked, locks[0].UnstakeDelaySec)
	s.T().Logf("\t\ttx %s (block %d, gas %d); info: staked %t, stake %s, delay %d", lockHash, lockReceipt.BlockNumber, lockReceipt.GasUsed, staked.Staked, staked.Stake, staked.UnstakeDelaySec)
	s.T().Logf("\taddStake(1): %v", decrease)
	s.T().Logf("\twithdrawStake while locked: %v", locked)
	s.T().Logf("\tunlockStake: StakeUnlocked{account %s, withdrawTime %s}", unlocks[0].Account, unlocks[0].WithdrawTime)
	s.T().Logf("\t\ttx %s (block %d, gas %d); info: staked %t, withdrawTime %d", unlockHash, unlockReceipt.BlockNumber, unlockReceipt.GasUsed, unlocked.Staked, unlocked.WithdrawTime)
	s.T().Logf("\tunlockStake again: %v", twice)
	s.T().Logf("\twithdrawStake before due (last seen, %d attempts): %v", attempts, notDue)
	s.T().Logf("\twithdrawStake(%s): StakeWithdrawn{account %s, withdrawAddress %s, amount %s}", s.from, stakeWithdrawals[0].Account, stakeWithdrawals[0].WithdrawAddress, stakeWithdrawals[0].Amount)
	s.T().Logf("\t\ttx %s (block %d, gas %d)", withdrawHash, withdrawReceipt.BlockNumber, withdrawReceipt.GasUsed)
	s.T().Logf("\tend: staked %t, stake %s, unstakeDelaySec %d, withdrawTime %d", end.Staked, end.Stake, end.UnstakeDelaySec, end.WithdrawTime)
}

func (s *ERC4337Suite) Test07FirstDelegationBundle() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	client := New(s.client)
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())

	var gasPriceHex, priorityHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	if s.client.Call(s.T().Context(), rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)) == nil {
		priority, err = encoding.Hex.DecodeBig(priorityHex)
		s.Require().NoError(err)
	}
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(1), []byte{})
	s.Require().NoError(err)
	nonce, err := client.GetNonce(s.T().Context(), nil, NewGetNonceRequest(s.entryPoint, account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Sign())
	op := UserOperation{
		Sender:               account,
		Nonce:                nonce,
		Factory:              EIP7702Marker.Copy(),
		CallData:             executeData,
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
	}
	signature, err := op.SignV08(s.entryPoint, s.ChainID, s.delegate, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, s.delegate)
	s.Require().NoError(err)

	prefund := new(big.Int).Mul(new(big.Int).Add(new(big.Int).Add(s.VerificationGas, s.CallGas), s.PreVerificationGas), op.MaxFeePerGas)
	funding := new(big.Int).Add(new(big.Int).Mul(prefund, big.NewInt(6)), big.NewInt(10))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, account, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundReceipt.EffectiveGasPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	auth, err := eip7702.NewAuthorization(s.ChainID, s.delegate, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(accountKey))
	cfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{*auth}).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	var tmpl tx.Template = cfg
	if s.nodeInterface != nil {
		tmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, cfg)
	}

	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "first-delegation bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, accountKey)
	s.mu.Unlock()
	s.accountKey, s.account = accountKey, account

	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.entryPoint))
	s.Require().True(events[0].UserOpHash.Equal(userOpHash))
	s.Require().True(events[0].Sender.Equal(account))
	s.Require().True(events[0].Paymaster.IsZero())
	s.Require().Zero(events[0].Nonce.Sign())
	s.Require().True(events[0].Success)
	s.Require().Positive(events[0].ActualGasCost.Sign())
	befores, err := ExtractBeforeExecutions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(befores, 1)
	deployments, err := ExtractAccountDeployments(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(deployments)

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), at, eip7702.NewGetDelegationRequest(account))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.DelegatedCode, code.Kind)
	s.Require().True(s.delegate.Equal(code.Delegate))
	next, err := client.GetNonce(s.T().Context(), at, NewGetNonceRequest(s.entryPoint, account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), next.Int64())
	onchainHash, err := client.GetUserOpHash(s.T().Context(), at, NewGetUserOpHashRequest(s.entryPoint, &op))
	s.Require().NoError(err)
	s.Require().True(onchainHash.Equal(userOpHash))
	var balanceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &balanceHex)))
	s.Require().Equal("0x1", balanceHex)

	s.T().Logf("ERC4337 Test07FirstDelegationBundle Result")
	s.T().Logf("\taccount %s (fresh key), funded %s wei = 6 x prefund %s + 10 (tx %s)", account, funding, prefund, fundHash)
	s.T().Logf("\top: nonce %s, initCode %s, callData execute(%s, 1, 0x)", op.Nonce, EIP7702Marker, s.recipient)
	s.T().Logf("\t\tgas: verification %s, call %s, preVerification %s; maxFee %s, priority %s (gasPrice %s)", op.VerificationGasLimit, op.CallGasLimit, op.PreVerificationGas, op.MaxFeePerGas, op.MaxPriorityFeePerGas, gasPrice)
	s.T().Logf("\t\tuserOpHash %s (HashV08 with delegate %s, == getUserOpHash after delegation)", userOpHash, s.delegate)
	s.T().Logf("\tauthorization: chain %s, delegate %s, nonce 0, signed by %s", s.ChainID, s.delegate, account)
	s.T().Logf("\tUserOperationEvent{sender %s, paymaster %s, nonce %s, success %t, actualGasCost %s, actualGasUsed %s}", events[0].Sender, events[0].Paymaster, events[0].Nonce, events[0].Success, events[0].ActualGasCost, events[0].ActualGasUsed)
	s.T().Logf("\tBeforeExecution x%d, AccountDeployed x%d", len(befores), len(deployments))
	s.T().Logf("\tafter: code %s -> %s, getNonce %s, recipient balance %s", code.Kind, code.Delegate, next, balanceHex)
	s.T().Logf("\ttype-4 bundle tx %s (block %d, gas %d, price %s, beneficiary %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice, s.from)
}

func (s *ERC4337Suite) Test08ReuseBundleWithInnerRevert() {
	if s.accountKey == nil {
		s.T().Skip("Test07 did not delegate an account")
	}
	client := New(s.client)

	var gasPriceHex, priorityHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	if s.client.Call(s.T().Context(), rpc.ETHMaxPriorityFeePerGas("priority", &priorityHex)) == nil {
		priority, err = encoding.Hex.DecodeBig(priorityHex)
		s.Require().NoError(err)
	}
	execute := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil)
	transferData, err := execute.EncodeCall(s.recipient, big.NewInt(1), []byte{})
	s.Require().NoError(err)
	createSenderData, err := abi.NewFunction("createSender", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Address)).EncodeCall([]byte{})
	s.Require().NoError(err)
	creator, err := client.SenderCreator(s.T().Context(), nil, NewEntryPointRequest(s.entryPoint))
	s.Require().NoError(err)
	revertData, err := execute.EncodeCall(creator, big.NewInt(0), createSenderData)
	s.Require().NoError(err)

	nonce, err := client.GetNonce(s.T().Context(), nil, NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	ops := make([]UserOperation, 2)
	hashes := make([]*types.Hash, 2)
	for i, callData := range [][]byte{transferData, revertData} {
		ops[i] = UserOperation{
			Sender:               s.account,
			Nonce:                new(big.Int).Add(nonce, big.NewInt(int64(i))),
			CallData:             callData,
			CallGasLimit:         s.CallGas,
			VerificationGasLimit: s.VerificationGas,
			PreVerificationGas:   s.PreVerificationGas,
			MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
			MaxPriorityFeePerGas: priority,
		}
		s.Require().False(ops[i].IsEIP7702())
		signature, err := ops[i].SignV08(s.entryPoint, s.ChainID, nil, s.accountKey)
		s.Require().NoError(err)
		ops[i].Signature = signature.LegacyBytes()
		hashes[i], err = ops[i].HashV08(s.entryPoint, s.ChainID, nil)
		s.Require().NoError(err)
	}

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	signed, hash, err := client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, ops, s.from))
	s.Require().NoError(err)
	s.Require().Equal(core.DynamicFeeTxType, signed.Type())
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 2)
	s.Require().True(events[0].UserOpHash.Equal(hashes[0]))
	s.Require().True(events[0].Success)
	s.Require().Zero(events[0].Nonce.Cmp(ops[0].Nonce))
	s.Require().True(events[1].UserOpHash.Equal(hashes[1]))
	s.Require().False(events[1].Success)
	s.Require().Zero(events[1].Nonce.Cmp(ops[1].Nonce))
	reverts, err := ExtractUserOperationRevertReasons(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(reverts, 1)
	s.Require().True(reverts[0].UserOpHash.Equal(hashes[1]))
	s.Require().True(reverts[0].Sender.Equal(s.account))
	inner := DecodeError(reverts[0].RevertReason)
	s.Require().ErrorIs(inner, ErrShouldCallFromEntryPoint)
	befores, err := ExtractBeforeExecutions(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(befores, 1)

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	next, err := client.GetNonce(s.T().Context(), at, NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(2)).Cmp(next))
	var balanceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &balanceHex)))
	s.Require().Equal("0x2", balanceHex)

	s.T().Logf("ERC4337 Test08ReuseBundleWithInnerRevert Result")
	s.T().Logf("\tdelegated account %s, empty initCode, starting nonce %s", s.account, nonce)
	s.T().Logf("\top[0] %s: execute(%s, 1, 0x)", hashes[0], s.recipient)
	s.T().Logf("\top[1] %s: execute(senderCreator %s, 0, createSender(0x))", hashes[1], creator)
	for i, event := range events {
		s.T().Logf("\tUserOperationEvent[%d]{nonce %s, success %t, actualGasCost %s, actualGasUsed %s}", i, event.Nonce, event.Success, event.ActualGasCost, event.ActualGasUsed)
	}
	s.T().Logf("\tUserOperationRevertReason{nonce %s, revertReason %s}", reverts[0].Nonce, encoding.Hex.EncodePrefixed(reverts[0].RevertReason))
	s.T().Logf("\t\tDecodeError -> %v", inner)
	s.T().Logf("\tafter: getNonce %s, recipient balance %s", next, balanceHex)
	s.T().Logf("\ttype-%d bundle tx %s (block %d, gas %d, price %s)", signed.Type(), hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}

func (s *ERC4337Suite) Test09CounterfactualAccount() {
	if s.factory == nil {
		s.T().Skip("testenv: no SimpleAccountFactory v0.8 configured for this network")
	}
	client := New(s.client)
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	createData, err := abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address)).EncodeCall(owner, s.salt)
	s.Require().NoError(err)
	sender, err := client.GetSenderAddress(s.T().Context(), nil, NewGetSenderAddressRequest(s.entryPoint, append(s.factory.Bytes(), createData...)))
	s.Require().NoError(err)

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(1), []byte{})
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(0),
		Factory:              s.factory.Copy(),
		FactoryData:          createData,
		CallData:             executeData,
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.DeployVerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
	}
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, ownerKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, nil)
	s.Require().NoError(err)
	onchainHash, err := client.GetUserOpHash(s.T().Context(), nil, NewGetUserOpHashRequest(s.entryPoint, &op))
	s.Require().NoError(err)
	s.Require().True(onchainHash.Equal(userOpHash))

	prefund := new(big.Int).Mul(new(big.Int).Add(new(big.Int).Add(s.DeployVerificationGas, s.CallGas), s.PreVerificationGas), op.MaxFeePerGas)
	funding := new(big.Int).Add(prefund, big.NewInt(10))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, sender, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundReceipt.EffectiveGasPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "counterfactual bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()
	s.simpleAccount, s.ownerKey = sender, ownerKey

	deployments, err := ExtractAccountDeployments(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deployments, 1)
	s.Require().True(deployments[0].UserOpHash.Equal(userOpHash))
	s.Require().True(deployments[0].Sender.Equal(sender))
	s.Require().True(deployments[0].Factory.Equal(s.factory))
	s.Require().True(deployments[0].Paymaster.IsZero())
	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Success)
	s.Require().True(events[0].Sender.Equal(sender))
	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), eip7702.NewGetDelegationRequest(sender))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.ContractCode, code.Kind)

	s.T().Logf("ERC4337 Test09CounterfactualAccount Result")
	s.T().Logf("\towner %s (fresh key), salt %s -> counterfactual sender %s", owner, s.salt, sender)
	s.T().Logf("\tfunded %s wei = prefund %s + 10 (tx %s)", funding, prefund, fundHash)
	s.T().Logf("\top: factory %s, factoryData %s", s.factory, encoding.Hex.EncodePrefixed(createData))
	s.T().Logf("\t\tgas: verification %s, call %s, preVerification %s; maxFee %s", op.VerificationGasLimit, op.CallGasLimit, op.PreVerificationGas, op.MaxFeePerGas)
	s.T().Logf("\t\tuserOpHash %s (== getUserOpHash before deployment)", userOpHash)
	s.T().Logf("\tAccountDeployed{sender %s, factory %s, paymaster %s}", deployments[0].Sender, deployments[0].Factory, deployments[0].Paymaster)
	s.T().Logf("\tUserOperationEvent{success %t, actualGasCost %s, actualGasUsed %s}", events[0].Success, events[0].ActualGasCost, events[0].ActualGasUsed)
	s.T().Logf("\tafter: sender code %s", code.Kind)
	s.T().Logf("\tbundle tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}

func (s *ERC4337Suite) Test10ValidationFailuresOnEstimate() {
	client := New(s.client)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())
	op := UserOperation{
		Sender:               stranger,
		Nonce:                big.NewInt(0),
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.DeployVerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
		Signature:            make([]byte, 65),
	}

	signed, hash, err := client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
	s.Require().ErrorIs(err, ErrFailedOp)
	s.Require().ErrorIs(err, ErrAccountNotDeployed)
	s.Require().Nil(signed)
	s.Require().Nil(hash)
	s.T().Logf("Test10ValidationFailuresOnEstimate: AA20 account not deployed (no code, no initCode): %v", err)

	aa13 := op
	aa13.Factory, aa13.FactoryData = s.entryPoint.Copy(), []byte{0xde, 0xad, 0xbe, 0xef}
	_, _, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{aa13}, s.from))
	s.Require().ErrorIs(err, ErrInitCodeFailed)
	s.T().Logf("Test10ValidationFailuresOnEstimate: AA13 factory = EntryPoint, factoryData 0xdeadbeef: %v", err)

	if s.multicall != nil {
		aa14 := op
		blockNumberData, err := abi.NewFunction("getBlockNumber", nil, abi.NewTypes(abi.Uint256)).EncodeCall()
		s.Require().NoError(err)
		aa14.Factory, aa14.FactoryData = s.multicall.Copy(), blockNumberData
		_, _, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{aa14}, s.from))
		s.Require().ErrorIs(err, ErrInitCodeMustReturnSender)
		s.T().Logf("Test10ValidationFailuresOnEstimate: AA14 factory = Multicall3.getBlockNumber: %v", err)
	}

	if s.factory != nil {
		ownerKey, err := types.GeneratePrivateKey()
		s.Require().NoError(err)
		createData, err := abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address)).EncodeCall(core.PubkeyToAddress(ownerKey.PublicKey()), s.salt)
		s.Require().NoError(err)
		unfunded := op
		unfunded.Factory, unfunded.FactoryData = s.factory.Copy(), createData
		unfunded.Sender, err = client.GetSenderAddress(s.T().Context(), nil, NewGetSenderAddressRequest(s.entryPoint, append(s.factory.Bytes(), createData...)))
		s.Require().NoError(err)
		signature, err := unfunded.SignV08(s.entryPoint, s.ChainID, nil, ownerKey)
		s.Require().NoError(err)
		unfunded.Signature = signature.LegacyBytes()
		_, _, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{unfunded}, s.from))
		s.Require().ErrorIs(err, ErrPrefundNotPaid)
		s.T().Logf("Test10ValidationFailuresOnEstimate: AA21 unfunded counterfactual SimpleAccount: %v", err)
	}

	if s.simpleAccount != nil {
		createData, err := abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address)).EncodeCall(core.PubkeyToAddress(s.ownerKey.PublicKey()), s.salt)
		s.Require().NoError(err)
		redeploy := op
		redeploy.Sender, redeploy.Factory, redeploy.FactoryData = s.simpleAccount, s.factory.Copy(), createData
		_, _, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{redeploy}, s.from))
		s.Require().ErrorIs(err, ErrSenderAlreadyConstructed)
		s.T().Logf("Test10ValidationFailuresOnEstimate: AA10 initCode on the deployed SimpleAccount: %v", err)
	}

	s.T().Logf("ERC4337 Test10ValidationFailuresOnEstimate Result")
	s.T().Logf("\tstranger sender %s; every failure above surfaced from eth_estimateGas with no transaction signed", stranger)
}

func (s *ERC4337Suite) Test11ValidationFailuresOnCall() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, designator).WithBalance(account, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))
	base := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
	}

	good := base
	signature, err := good.SignV08(s.entryPoint, s.ChainID, nil, accountKey)
	s.Require().NoError(err)
	good.Signature = signature.LegacyBytes()
	calldata, err := EncodeHandleOps([]UserOperation{good}, s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.T().Context(), s.client, opts, s.entryPoint, calldata)
	s.Require().NoError(err, "a correctly signed op must pass under the override")

	wrongSigner := base
	wrongSigner.Nonce = big.NewInt(1)
	signature, err = wrongSigner.SignV08(s.entryPoint, s.ChainID, nil, otherKey)
	s.Require().NoError(err)
	wrongSigner.Signature = signature.LegacyBytes()
	calldata, err = EncodeHandleOps([]UserOperation{good, wrongSigner}, s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.T().Context(), s.client, opts, s.entryPoint, calldata)
	aa24 := MapRevertError(err)
	s.Require().ErrorIs(aa24, ErrSignatureError)
	failed, ok := RevertData(aa24)
	s.Require().True(ok)
	decoded, err := DecodeFailedOp(failed)
	s.Require().NoError(err)
	s.Require().Equal(int64(1), decoded.OpIndex.Int64(), "AA24 must point at the second op")

	wrongNonce := base
	wrongNonce.Nonce = big.NewInt(99)
	signature, err = wrongNonce.SignV08(s.entryPoint, s.ChainID, nil, accountKey)
	s.Require().NoError(err)
	wrongNonce.Signature = signature.LegacyBytes()
	calldata, err = EncodeHandleOps([]UserOperation{wrongNonce}, s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.T().Context(), s.client, opts, s.entryPoint, calldata)
	aa25 := MapRevertError(err)
	s.Require().ErrorIs(aa25, ErrInvalidAccountNonce)

	calldata, err = EncodeHandleOps([]UserOperation{good}, types.ZeroAddress())
	s.Require().NoError(err)
	_, err = bind.Call(s.T().Context(), s.client, opts, s.entryPoint, calldata)
	aa90 := MapRevertError(err)
	s.Require().ErrorIs(aa90, ErrInvalidBeneficiary)
	s.Require().NotErrorIs(aa90, ErrFailedOp)
	_, isRPC := errors.AsType[*rpc.ResponseError](aa90)
	s.Require().True(isRPC)

	s.T().Logf("ERC4337 Test11ValidationFailuresOnCall Result")
	s.T().Logf("\taccount %s overridden with delegation to %s and 1 ether, called from %s", account, s.delegate, s.from)
	s.T().Logf("\tcorrectly signed op passes eth_call handleOps")
	s.T().Logf("\tAA24 (op[1] nonce 1 signed by %s, after a valid op[0] nonce 0): opIndex %s, reason %q", core.PubkeyToAddress(otherKey.PublicKey()), decoded.OpIndex, decoded.Reason)
	s.T().Logf("\t\t%v", aa24)
	s.T().Logf("\tAA25 (nonce 99): %v", aa25)
	s.T().Logf("\tAA90 (zero beneficiary): %v", aa90)
}

func (s *ERC4337Suite) Test12IncrementNonce() {
	client := New(s.client)
	key := new(big.Int).SetBytes(core.Keccak256(fmt.Appendf(nil, "go-evmkit-erc4337-key-%d", time.Now().UnixNano())).Bytes()[:24])

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, hash, err := client.IncrementNonce(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewIncrementNonceRequest(s.entryPoint, key))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "incrementNonce reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	sequence, err := client.NonceSequenceNumber(s.T().Context(), at, NewNonceSequenceNumberRequest(s.entryPoint, s.from, key))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), sequence.Int64())
	nonce, err := client.GetNonce(s.T().Context(), at, NewGetNonceRequest(s.entryPoint, s.from, key))
	s.Require().NoError(err)
	want, err := PackNonce(key, 1)
	s.Require().NoError(err)
	s.Require().Zero(want.Cmp(nonce))
	untouched, err := client.NonceSequenceNumber(s.T().Context(), at, NewNonceSequenceNumberRequest(s.entryPoint, s.from, new(big.Int).Add(key, big.NewInt(1))))
	s.Require().NoError(err)
	s.Require().Zero(untouched.Sign())

	s.T().Logf("ERC4337 Test12IncrementNonce Result")
	s.T().Logf("\tsender %s, key %s (0x%s)", s.from, key, key.Text(16))
	s.T().Logf("\tincrementNonce tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
	s.T().Logf("\tnonceSequenceNumber %s, getNonce 0x%s, key+1 sequence %s", sequence, nonce.Text(16), untouched)
}

func (s *ERC4337Suite) Test13NodeErrorNotMapped() {
	_, err := New(s.client).GetNonce(s.T().Context(), bind.NewCallOptions().WithBlock("0xffffffffff"), NewGetNonceRequest(s.entryPoint, s.from, big.NewInt(0)))
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrUnknown)
	s.Require().NotErrorIs(err, ErrFailedOp)
	s.Require().ErrorContains(err, "erc4337: getNonce: ")

	_, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.T().Logf("ERC4337 Test13NodeErrorNotMapped Result")
	s.T().Logf("\tgetNonce at block 0xffffffffff: rpc.ResponseError %t", isRPC)
	s.T().Logf("\t%v", err)
}

func (s *ERC4337Suite) Test14DepositPaysPrefund() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	client := New(s.client)
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		Factory:              EIP7702Marker.Copy(),
		CallData:             executeData,
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
	}
	signature, err := op.SignV08(s.entryPoint, s.ChainID, s.delegate, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, s.delegate)
	s.Require().NoError(err)
	prefund := new(big.Int).Mul(new(big.Int).Add(new(big.Int).Add(s.VerificationGas, s.CallGas), s.PreVerificationGas), op.MaxFeePerGas)
	deposit := new(big.Int).Mul(prefund, big.NewInt(2))

	depositTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, depositHash, err := client.DepositTo(s.T().Context(), bind.NewTransactOptions(s.key, depositTmpl).WithValue(deposit), NewDepositToRequest(s.entryPoint, account))
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "depositTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, deposit)
	s.mu.Unlock()
	deposits, err := ExtractDeposits(depositReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Account.Equal(account))
	s.Require().Zero(deposit.Cmp(deposits[0].TotalDeposit))

	auth, err := eip7702.NewAuthorization(s.ChainID, s.delegate, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(accountKey))
	cfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{*auth}).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	var tmpl tx.Template = cfg
	if s.nodeInterface != nil {
		tmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, cfg)
	}

	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "deposit-funded bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, accountKey)
	s.mu.Unlock()

	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].UserOpHash.Equal(userOpHash))
	s.Require().True(events[0].Success)
	s.Require().True(events[0].Paymaster.IsZero())
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	remaining, err := client.BalanceOf(s.T().Context(), at, NewAccountRequest(s.entryPoint, account))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(deposit, events[0].ActualGasCost).Cmp(remaining))
	var nativeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("balance", account.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeHex)))
	s.Require().Equal("0x0", nativeHex)

	s.T().Logf("ERC4337 Test14DepositPaysPrefund Result")
	s.T().Logf("\taccount %s (fresh key, never holds ETH), prefund %s", account, prefund)
	s.T().Logf("\tdepositTo(%s) value %s by %s: Deposited{totalDeposit %s} (tx %s, gas %d)", account, deposit, s.from, deposits[0].TotalDeposit, depositHash, depositReceipt.GasUsed)
	s.T().Logf("\top %s: first delegation, execute(%s, 0, 0x), maxFee %s", userOpHash, s.recipient, op.MaxFeePerGas)
	s.T().Logf("\tUserOperationEvent{success %t, paymaster %s, actualGasCost %s, actualGasUsed %s}", events[0].Success, events[0].Paymaster, events[0].ActualGasCost, events[0].ActualGasUsed)
	s.T().Logf("\tafter: deposit %s = %s - %s, account ETH %s", remaining, deposit, events[0].ActualGasCost, nativeHex)
	s.T().Logf("\ttype-4 bundle tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}

func (s *ERC4337Suite) Test15ParallelNonceKey() {
	if s.accountKey == nil {
		s.T().Skip("Test07 did not delegate an account")
	}
	client := New(s.client)
	key := new(big.Int).SetBytes(core.Keccak256(fmt.Appendf(nil, "go-evmkit-erc4337-op-key-%d", time.Now().UnixNano())).Bytes()[:24])
	nonce, err := PackNonce(key, 0)
	s.Require().NoError(err)
	sequentialBefore, err := client.GetNonce(s.T().Context(), nil, NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	keyedBefore, err := client.GetNonce(s.T().Context(), nil, NewGetNonceRequest(s.entryPoint, s.account, key))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(keyedBefore))

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               s.account,
		Nonce:                nonce,
		CallData:             executeData,
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
	}
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, s.accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, nil)
	s.Require().NoError(err)
	prefund := new(big.Int).Mul(new(big.Int).Add(new(big.Int).Add(s.VerificationGas, s.CallGas), s.PreVerificationGas), op.MaxFeePerGas)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, topUpHash, err := client.DepositTo(s.T().Context(), bind.NewTransactOptions(s.key, tmpl).WithValue(prefund), NewDepositToRequest(s.entryPoint, s.account))
	s.Require().NoError(err)
	topUpReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, topUpHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(topUpReceipt.Status, "depositTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(topUpReceipt.EffectiveGasPrice, new(big.Int).SetUint64(topUpReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, prefund)
	s.mu.Unlock()

	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "keyed-nonce bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].UserOpHash.Equal(userOpHash))
	s.Require().True(events[0].Success)
	s.Require().Zero(nonce.Cmp(events[0].Nonce))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	keyedAfter, err := client.GetNonce(s.T().Context(), at, NewGetNonceRequest(s.entryPoint, s.account, key))
	s.Require().NoError(err)
	want, err := PackNonce(key, 1)
	s.Require().NoError(err)
	s.Require().Zero(want.Cmp(keyedAfter))
	sequence, err := client.NonceSequenceNumber(s.T().Context(), at, NewNonceSequenceNumberRequest(s.entryPoint, s.account, key))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), sequence.Int64())
	sequentialAfter, err := client.GetNonce(s.T().Context(), at, NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Zero(sequentialBefore.Cmp(sequentialAfter), "key 0 must not move")

	s.T().Logf("ERC4337 Test15ParallelNonceKey Result")
	s.T().Logf("\taccount %s, key %s (0x%s)", s.account, key, key.Text(16))
	s.T().Logf("\ttop-up depositTo %s (tx %s)", prefund, topUpHash)
	s.T().Logf("\top %s with nonce 0x%s", userOpHash, nonce.Text(16))
	s.T().Logf("\tUserOperationEvent{nonce 0x%s, success %t, actualGasCost %s, actualGasUsed %s}", events[0].Nonce.Text(16), events[0].Success, events[0].ActualGasCost, events[0].ActualGasUsed)
	s.T().Logf("\tkeyed nonce 0x%s -> 0x%s (sequence %s); key 0 stays %s", keyedBefore.Text(16), keyedAfter.Text(16), sequence, sequentialAfter)
	s.T().Logf("\tbundle tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}

func (s *ERC4337Suite) Test16ExecuteBatchInsideOps() {
	if s.accountKey == nil {
		s.T().Skip("Test07 did not delegate an account")
	}
	client := New(s.client)
	executeBatch := abi.NewFunction("executeBatch", abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Uint256, abi.Bytes))), nil)
	createSenderData, err := abi.NewFunction("createSender", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Address)).EncodeCall([]byte{})
	s.Require().NoError(err)
	creator, err := client.SenderCreator(s.T().Context(), nil, NewEntryPointRequest(s.entryPoint))
	s.Require().NoError(err)
	okBatch, err := executeBatch.EncodeCall([]any{[]any{s.recipient, big.NewInt(0), []byte{}}, []any{s.recipient, big.NewInt(0), []byte{}}})
	s.Require().NoError(err)
	failingBatch, err := executeBatch.EncodeCall([]any{[]any{s.recipient, big.NewInt(0), []byte{}}, []any{creator, big.NewInt(0), createSenderData}})
	s.Require().NoError(err)

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	nonce, err := client.GetNonce(s.T().Context(), nil, NewGetNonceRequest(s.entryPoint, s.account, big.NewInt(0)))
	s.Require().NoError(err)
	ops := make([]UserOperation, 2)
	hashes := make([]*types.Hash, 2)
	for i, callData := range [][]byte{okBatch, failingBatch} {
		ops[i] = UserOperation{
			Sender:               s.account,
			Nonce:                new(big.Int).Add(nonce, big.NewInt(int64(i))),
			CallData:             callData,
			CallGasLimit:         s.CallGas,
			VerificationGasLimit: s.VerificationGas,
			PreVerificationGas:   s.PreVerificationGas,
			MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
			MaxPriorityFeePerGas: priority,
		}
		signature, err := ops[i].SignV08(s.entryPoint, s.ChainID, nil, s.accountKey)
		s.Require().NoError(err)
		ops[i].Signature = signature.LegacyBytes()
		hashes[i], err = ops[i].HashV08(s.entryPoint, s.ChainID, nil)
		s.Require().NoError(err)
	}
	topUp := new(big.Int).Mul(new(big.Int).Mul(new(big.Int).Add(new(big.Int).Add(s.VerificationGas, s.CallGas), s.PreVerificationGas), ops[0].MaxFeePerGas), big.NewInt(2))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, topUpHash, err := client.DepositTo(s.T().Context(), bind.NewTransactOptions(s.key, tmpl).WithValue(topUp), NewDepositToRequest(s.entryPoint, s.account))
	s.Require().NoError(err)
	topUpReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, topUpHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(topUpReceipt.Status, "depositTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(topUpReceipt.EffectiveGasPrice, new(big.Int).SetUint64(topUpReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, topUp)
	s.mu.Unlock()

	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, ops, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "executeBatch bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 2)
	s.Require().True(events[0].UserOpHash.Equal(hashes[0]))
	s.Require().True(events[0].Success)
	s.Require().True(events[1].UserOpHash.Equal(hashes[1]))
	s.Require().False(events[1].Success)
	reverts, err := ExtractUserOperationRevertReasons(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(reverts, 1)
	s.Require().True(reverts[0].UserOpHash.Equal(hashes[1]))
	executeError := abi.NewError("ExecuteError", abi.NewTypes(abi.Uint256, abi.Bytes))
	executeSelector := executeError.Selector()
	s.Require().GreaterOrEqual(len(reverts[0].RevertReason), 4)
	s.Require().Equal(executeSelector[:], reverts[0].RevertReason[:4])
	vals, err := executeError.Decode(reverts[0].RevertReason)
	s.Require().NoError(err)
	index, ok := vals[0].(*big.Int)
	s.Require().True(ok)
	s.Require().Equal(int64(1), index.Int64())
	innerData, ok := vals[1].([]byte)
	s.Require().True(ok)
	inner := DecodeError(innerData)
	s.Require().ErrorIs(inner, ErrShouldCallFromEntryPoint)
	s.Require().ErrorIs(DecodeError(reverts[0].RevertReason), ErrUnknown)

	s.T().Logf("ERC4337 Test16ExecuteBatchInsideOps Result")
	s.T().Logf("\taccount %s, nonces %s and %s, top-up %s (tx %s)", s.account, ops[0].Nonce, ops[1].Nonce, topUp, topUpHash)
	s.T().Logf("\top[0] %s: executeBatch[(%s,0,0x), (%s,0,0x)] -> success %t, gasCost %s", hashes[0], s.recipient, s.recipient, events[0].Success, events[0].ActualGasCost)
	s.T().Logf("\top[1] %s: executeBatch[(%s,0,0x), (senderCreator %s,0,createSender(0x))] -> success %t, gasCost %s", hashes[1], s.recipient, creator, events[1].Success, events[1].ActualGasCost)
	s.T().Logf("\tUserOperationRevertReason %s", encoding.Hex.EncodePrefixed(reverts[0].RevertReason))
	s.T().Logf("\t\tExecuteError(index %s, error %s) -> inner %v", index, encoding.Hex.EncodePrefixed(innerData), inner)
	s.T().Logf("\t\tDecodeError on the wrapper itself -> %v", DecodeError(reverts[0].RevertReason))
	s.T().Logf("\tbundle tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}

func (s *ERC4337Suite) Test17AccountValidationReverts() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, designator).WithBalance(account, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))
	base := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
	}

	shortSig := base
	signature, err := shortSig.SignV08(s.entryPoint, s.ChainID, nil, accountKey)
	s.Require().NoError(err)
	shortSig.Signature = signature.LegacyBytes()[:64]
	calldata, err := EncodeHandleOps([]UserOperation{shortSig}, s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.T().Context(), s.client, opts, s.entryPoint, calldata)
	aa23 := MapRevertError(err)
	s.Require().ErrorIs(aa23, ErrFailedOp)
	s.Require().ErrorIs(aa23, ErrAccountReverted)
	data, ok := RevertData(aa23)
	s.Require().True(ok)
	failed, err := DecodeFailedOp(data)
	s.Require().NoError(err)
	s.Require().Equal("AA23 reverted", failed.Reason)
	invalidLength := abi.NewError("ECDSAInvalidSignatureLength", abi.NewTypes(abi.Uint256))
	invalidSelector := invalidLength.Selector()
	s.Require().GreaterOrEqual(len(failed.Inner), 4, "AA23 must carry the account's revert: %v", aa23)
	s.Require().Equal(invalidSelector[:], failed.Inner[:4])
	vals, err := invalidLength.Decode(failed.Inner)
	s.Require().NoError(err)
	length, ok := vals[0].(*big.Int)
	s.Require().True(ok)
	s.Require().Equal(int64(64), length.Int64())

	starved := base
	starved.VerificationGasLimit = big.NewInt(5_000)
	signature, err = starved.SignV08(s.entryPoint, s.ChainID, nil, accountKey)
	s.Require().NoError(err)
	starved.Signature = signature.LegacyBytes()
	calldata, err = EncodeHandleOps([]UserOperation{starved}, s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.T().Context(), s.client, opts, s.entryPoint, calldata)
	outOfGas := MapRevertError(err)
	s.Require().ErrorIs(outOfGas, ErrFailedOp)
	s.Require().True(errors.Is(outOfGas, ErrOverVerificationGasLimit) || errors.Is(outOfGas, ErrAccountReverted), "want AA26 or AA23 (OOG): %v", outOfGas)

	s.T().Logf("ERC4337 Test17AccountValidationReverts Result")
	s.T().Logf("\taccount %s overridden with delegation to %s and 1 ether", account, s.delegate)
	s.T().Logf("\t64-byte signature: opIndex %s, reason %q, inner %s", failed.OpIndex, failed.Reason, encoding.Hex.EncodePrefixed(failed.Inner))
	s.T().Logf("\t\tinner = ECDSAInvalidSignatureLength(%s)", length)
	s.T().Logf("\t\t%v", aa23)
	s.T().Logf("\tverificationGasLimit %s: AA26 %t, AA23 %t", starved.VerificationGasLimit, errors.Is(outOfGas, ErrOverVerificationGasLimit), errors.Is(outOfGas, ErrAccountReverted))
	s.T().Logf("\t\t%v", outOfGas)
}

func (s *ERC4337Suite) Test18EIP7702InitDataFails() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, designator).WithBalance(account, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))
	initData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		Factory:              EIP7702Marker.Copy(),
		FactoryData:          initData,
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
	}
	signature, err := op.SignV08(s.entryPoint, s.ChainID, s.delegate, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	calldata, err := EncodeHandleOps([]UserOperation{op}, s.from)
	s.Require().NoError(err)

	_, err = bind.Call(s.T().Context(), s.client, opts, s.entryPoint, calldata)
	aa13 := MapRevertError(err)
	s.Require().ErrorIs(aa13, ErrFailedOp)
	s.Require().ErrorIs(aa13, ErrInitCodeFailed)
	data, ok := RevertData(aa13)
	s.Require().True(ok)
	failed, err := DecodeFailedOp(data)
	s.Require().NoError(err)
	s.Require().Equal("AA13 EIP7702 sender init failed", failed.Reason)
	inner := DecodeError(failed.Inner)
	s.Require().ErrorIs(inner, ErrUnknown)
	s.Require().ErrorContains(inner, "not from self or EntryPoint")

	s.T().Logf("ERC4337 Test18EIP7702InitDataFails Result")
	s.T().Logf("\taccount %s overridden with delegation to %s", account, s.delegate)
	s.T().Logf("\tinitCode %s ++ execute(%s, 0, 0x): SenderCreator calls the account, which only accepts self or EntryPoint", EIP7702Marker, s.recipient)
	s.T().Logf("\topIndex %s, reason %q, inner %s", failed.OpIndex, failed.Reason, encoding.Hex.EncodePrefixed(failed.Inner))
	s.T().Logf("\t\tinner -> %v", inner)
	s.T().Logf("\t\t%v", aa13)
}

func (s *ERC4337Suite) Test19SimulateValidation() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	client := New(s.client)
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	override := rpc.NewStateOverride().WithCode(account, designator).WithBalance(account, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(override)
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallData:             executeData,
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
	}
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()

	valid, err := client.SimulateValidation(s.T().Context(), opts, NewSimulateValidationRequest(s.entryPoint, &op))
	s.Require().NoError(err)
	validData, err := ParseValidationData(valid.ReturnInfo.AccountValidationData)
	s.Require().NoError(err)
	s.Require().False(validData.SigFailed())
	s.Require().True(validData.Aggregator.IsZero())
	s.Require().Zero(validData.ValidAfter)
	s.Require().Equal(uint64(MaxValidUntil), validData.ValidUntil)
	s.Require().Zero(valid.ReturnInfo.PaymasterValidationData.Sign())
	s.Require().Empty(valid.ReturnInfo.PaymasterContext)
	prefund := new(big.Int).Mul(new(big.Int).Add(new(big.Int).Add(s.VerificationGas, s.CallGas), s.PreVerificationGas), op.MaxFeePerGas)
	s.Require().Zero(prefund.Cmp(valid.ReturnInfo.Prefund))
	validationGas := new(big.Int).Sub(valid.ReturnInfo.PreOpGas, s.PreVerificationGas)
	s.Require().Positive(validationGas.Sign())
	s.Require().LessOrEqual(validationGas.Cmp(s.VerificationGas), 0)
	s.Require().Zero(valid.SenderInfo.Stake.Sign())
	s.Require().Zero(valid.FactoryInfo.Stake.Sign())
	s.Require().Zero(valid.PaymasterInfo.Stake.Sign())
	s.Require().True(valid.AggregatorInfo.Aggregator.IsZero())

	wrong := op
	signature, err = wrong.SignV08(s.entryPoint, s.ChainID, nil, otherKey)
	s.Require().NoError(err)
	wrong.Signature = signature.LegacyBytes()
	failed, err := client.SimulateValidation(s.T().Context(), opts, NewSimulateValidationRequest(s.entryPoint, &wrong))
	s.Require().NoError(err)
	failedData, err := ParseValidationData(failed.ReturnInfo.AccountValidationData)
	s.Require().NoError(err)
	s.Require().True(failedData.SigFailed())

	stale := op
	stale.Nonce = big.NewInt(99)
	signature, err = stale.SignV08(s.entryPoint, s.ChainID, nil, accountKey)
	s.Require().NoError(err)
	stale.Signature = signature.LegacyBytes()
	_, aa25 := client.SimulateValidation(s.T().Context(), opts, NewSimulateValidationRequest(s.entryPoint, &stale))
	s.Require().ErrorIs(aa25, ErrFailedOp)
	s.Require().ErrorIs(aa25, ErrInvalidAccountNonce)

	afterOverride, err := json.Marshal(override)
	s.Require().NoError(err)
	s.Require().NotContains(string(afterOverride), strings.ToLower(s.entryPoint.String()[2:]))

	s.T().Logf("ERC4337 Test19SimulateValidation Result")
	s.T().Logf("\taccount %s overridden with delegation to %s and 1 ether; EntryPointSimulations code (%d bytes) at %s", account, s.delegate, len(EntryPointSimulationsCode), s.entryPoint)
	s.T().Logf("\tvalid op: preOpGas %s (validation %s + preVerification %s), prefund %s", valid.ReturnInfo.PreOpGas, validationGas, s.PreVerificationGas, valid.ReturnInfo.Prefund)
	s.T().Logf("\t\taccountValidationData %s -> aggregator %s, validAfter %d, validUntil %d, sigFailed %t", valid.ReturnInfo.AccountValidationData, validData.Aggregator, validData.ValidAfter, validData.ValidUntil, validData.SigFailed())
	s.T().Logf("\t\tsender stake %s/%ss, factory stake %s, paymaster stake %s, aggregator %s", valid.SenderInfo.Stake, valid.SenderInfo.UnstakeDelaySec, valid.FactoryInfo.Stake, valid.PaymasterInfo.Stake, valid.AggregatorInfo.Aggregator)
	s.T().Logf("\twrong signer: accountValidationData %s -> sigFailed %t (returned, not reverted)", failed.ReturnInfo.AccountValidationData, failedData.SigFailed())
	s.T().Logf("\tnonce 99: %v", aa25)
}

func (s *ERC4337Suite) Test20SimulateHandleOp() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	client := New(s.client)
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, designator).WithBalance(account, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)))
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallData:             executeData,
		CallGasLimit:         s.CallGas,
		VerificationGasLimit: s.VerificationGas,
		PreVerificationGas:   s.PreVerificationGas,
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
	}
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	senderCreatorData := EncodeSenderCreator()

	executed, err := client.SimulateHandleOp(s.T().Context(), opts, NewSimulateHandleOpRequest(s.entryPoint, &op, s.entryPoint, senderCreatorData))
	s.Require().NoError(err)
	s.Require().True(executed.TargetSuccess)
	creator, err := DecodeSenderCreator(executed.TargetResult)
	s.Require().NoError(err)
	s.Require().Equal("0x449ED7C3e6Fee6a97311d4b55475DF59C44AdD33", creator.String())
	s.Require().Positive(executed.Paid.Sign())
	s.Require().Positive(executed.PreOpGas.Cmp(s.PreVerificationGas))
	validData, err := ParseValidationData(executed.AccountValidationData)
	s.Require().NoError(err)
	s.Require().False(validData.SigFailed())
	paidGas := new(big.Int).Div(executed.Paid, op.MaxFeePerGas)

	failedTarget, err := client.SimulateHandleOp(s.T().Context(), opts, NewSimulateHandleOpRequest(s.entryPoint, &op, s.entryPoint, []byte{0xde, 0xad, 0xbe, 0xef}))
	s.Require().NoError(err)
	s.Require().False(failedTarget.TargetSuccess)

	noTarget, err := client.SimulateHandleOp(s.T().Context(), opts, NewSimulateHandleOpRequest(s.entryPoint, &op, nil, nil))
	s.Require().NoError(err)
	s.Require().False(noTarget.TargetSuccess)
	s.Require().Empty(noTarget.TargetResult)
	s.Require().Zero(noTarget.PreOpGas.Cmp(executed.PreOpGas))

	unfunded := op
	unfunded.Nonce = big.NewInt(0)
	_, aa21 := client.SimulateHandleOp(s.T().Context(), bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(account, designator)), NewSimulateHandleOpRequest(s.entryPoint, &unfunded, nil, nil))
	s.Require().ErrorIs(aa21, ErrFailedOp)
	s.Require().ErrorIs(aa21, ErrPrefundNotPaid)

	s.T().Logf("ERC4337 Test20SimulateHandleOp Result")
	s.T().Logf("\taccount %s overridden with delegation to %s and 1 ether", account, s.delegate)
	s.T().Logf("\ttarget senderCreator(): success %t -> %s", executed.TargetSuccess, creator)
	s.T().Logf("\t\tpreOpGas %s, paid %s (= %s gas at maxFee %s), accountValidationData %s", executed.PreOpGas, executed.Paid, paidGas, op.MaxFeePerGas, executed.AccountValidationData)
	s.T().Logf("\ttarget 0xdeadbeef: success %t, result %s", failedTarget.TargetSuccess, encoding.Hex.EncodePrefixed(failedTarget.TargetResult))
	s.T().Logf("\tno target: success %t, preOpGas %s, paid %s", noTarget.TargetSuccess, noTarget.PreOpGas, noTarget.Paid)
	s.T().Logf("\tno balance: %v", aa21)
}

func (s *ERC4337Suite) Test21EstimateFirstDelegationBundle() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	client := New(s.client)
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	stub, err := accountKey.Sign(PackedUserOperationTypehash)
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		Factory:              EIP7702Marker.Copy(),
		CallData:             executeData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	estimate, err := client.EstimateUserOperationGas(s.T().Context(), bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator)), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, true))
	s.Require().NoError(err)
	s.Require().Positive(estimate.VerificationGasLimit.Sign())
	s.Require().Positive(estimate.CallGasLimit.Sign())
	s.Require().Less(estimate.CallGasLimit.Int64(), int64(EstimationGasLimit))
	s.Require().GreaterOrEqual(estimate.PreVerificationGas.Int64(), int64(DefaultPreVerificationGasConfig.TransactionGasStipend+DefaultPreVerificationGasConfig.EIP7702AuthGas))

	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit
	op.PreVerificationGas = estimate.PreVerificationGas
	signature, err := op.SignV08(s.entryPoint, s.ChainID, s.delegate, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, s.delegate)
	s.Require().NoError(err)
	limit := new(big.Int).Add(new(big.Int).Add(estimate.VerificationGasLimit, estimate.CallGasLimit), estimate.PreVerificationGas)
	deposit := new(big.Int).Mul(new(big.Int).Mul(limit, op.MaxFeePerGas), big.NewInt(2))

	depositTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, depositHash, err := client.DepositTo(s.T().Context(), bind.NewTransactOptions(s.key, depositTmpl).WithValue(deposit), NewDepositToRequest(s.entryPoint, account))
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "depositTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, deposit)
	s.mu.Unlock()

	auth, err := eip7702.NewAuthorization(s.ChainID, s.delegate, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(accountKey))
	cfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{*auth}).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	var tmpl tx.Template = cfg
	if s.nodeInterface != nil {
		tmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, cfg)
	}
	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "estimated first-delegation bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, accountKey)
	s.mu.Unlock()

	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].UserOpHash.Equal(userOpHash))
	s.Require().True(events[0].Success, "op failed at estimated limits")
	reasons, err := ExtractUserOperationRevertReasons(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(reasons)
	s.Require().LessOrEqual(events[0].ActualGasUsed.Cmp(limit), 0)

	s.T().Logf("ERC4337 Test21EstimateFirstDelegationBundle Result")
	s.T().Logf("\taccount %s (fresh key), first delegation to %s, execute(%s, 0, 0x)", account, s.delegate, s.recipient)
	s.T().Logf("\testimate (designator override, authorization): preVerification %s, verification %s, call %s", estimate.PreVerificationGas, estimate.VerificationGasLimit, estimate.CallGasLimit)
	s.T().Logf("\tdepositTo %s = 2 x %s gas x maxFee %s (tx %s)", deposit, limit, op.MaxFeePerGas, depositHash)
	s.T().Logf("\top %s: UserOperationEvent{success %t, actualGasCost %s, actualGasUsed %s of %s}", userOpHash, events[0].Success, events[0].ActualGasCost, events[0].ActualGasUsed, limit)
	s.T().Logf("\ttype-4 bundle tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}

func (s *ERC4337Suite) Test22EstimateCounterfactualBundle() {
	if s.factory == nil {
		s.T().Skip("testenv: no SimpleAccountFactory v0.8 configured for this network")
	}
	client := New(s.client)
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	owner := core.PubkeyToAddress(ownerKey.PublicKey())
	createData, err := abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address)).EncodeCall(owner, s.salt)
	s.Require().NoError(err)
	sender, err := client.GetSenderAddress(s.T().Context(), nil, NewGetSenderAddressRequest(s.entryPoint, append(s.factory.Bytes(), createData...)))
	s.Require().NoError(err)

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	executeData, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.recipient, big.NewInt(0), []byte{})
	s.Require().NoError(err)
	stub, err := ownerKey.Sign(PackedUserOperationTypehash)
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               sender,
		Nonce:                big.NewInt(0),
		Factory:              s.factory.Copy(),
		FactoryData:          createData,
		CallData:             executeData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	estimate, err := client.EstimateUserOperationGas(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, false))
	s.Require().NoError(err)
	s.Require().Positive(estimate.CallGasLimit.Sign())
	s.Require().Less(estimate.CallGasLimit.Int64(), int64(EstimationGasLimit))

	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit
	op.PreVerificationGas = estimate.PreVerificationGas
	signature, err := op.SignV08(s.entryPoint, s.ChainID, nil, ownerKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, nil)
	s.Require().NoError(err)
	limit := new(big.Int).Add(new(big.Int).Add(estimate.VerificationGasLimit, estimate.CallGasLimit), estimate.PreVerificationGas)
	deposit := new(big.Int).Mul(new(big.Int).Mul(limit, op.MaxFeePerGas), big.NewInt(2))

	depositTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, depositHash, err := client.DepositTo(s.T().Context(), bind.NewTransactOptions(s.key, depositTmpl).WithValue(deposit), NewDepositToRequest(s.entryPoint, sender))
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "depositTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, deposit)
	s.mu.Unlock()

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "estimated counterfactual bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	deployments, err := ExtractAccountDeployments(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deployments, 1)
	s.Require().True(deployments[0].Sender.Equal(sender))
	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].UserOpHash.Equal(userOpHash))
	s.Require().True(events[0].Success, "op failed at estimated limits")
	s.Require().LessOrEqual(events[0].ActualGasUsed.Cmp(limit), 0)

	s.T().Logf("ERC4337 Test22EstimateCounterfactualBundle Result")
	s.T().Logf("\towner %s (fresh key), salt %s -> sender %s via factory %s", owner, s.salt, sender, s.factory)
	s.T().Logf("\testimate (eth_simulateV1 search): preVerification %s, verification %s, call %s", estimate.PreVerificationGas, estimate.VerificationGasLimit, estimate.CallGasLimit)
	s.T().Logf("\tdepositTo %s before deployment (tx %s)", deposit, depositHash)
	s.T().Logf("\tAccountDeployed{sender %s, factory %s}", deployments[0].Sender, deployments[0].Factory)
	s.T().Logf("\top %s: UserOperationEvent{success %t, actualGasCost %s, actualGasUsed %s of %s}", userOpHash, events[0].Success, events[0].ActualGasCost, events[0].ActualGasUsed, limit)
	s.T().Logf("\tbundle tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}

func (s *ERC4337Suite) Test23EstimateRejectsFailingOps() {
	if s.delegate == nil {
		s.T().Skip("testenv: no Simple7702Account configured for this network")
	}
	client := New(s.client)
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.delegate)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(account, designator))
	revertingCall, err := abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil).EncodeCall(s.entryPoint, big.NewInt(0), []byte{0xde, 0xad, 0xbe, 0xef})
	s.Require().NoError(err)
	stub, err := accountKey.Sign(PackedUserOperationTypehash)
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		CallData:             revertingCall,
		MaxFeePerGas:         big.NewInt(2_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(1_000_000),
		Signature:            stub.LegacyBytes(),
	}
	_, reverted := client.EstimateUserOperationGas(s.T().Context(), opts, NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, false))
	s.Require().ErrorIs(reverted, ErrUserOperationReverted)

	stale := op
	stale.CallData = nil
	stale.Nonce = big.NewInt(99)
	_, aa25 := client.EstimateUserOperationGas(s.T().Context(), opts, NewEstimateUserOperationGasRequest(s.entryPoint, &stale, nil, false))
	s.Require().ErrorIs(aa25, ErrFailedOp)
	s.Require().ErrorIs(aa25, ErrInvalidAccountNonce)

	undeployed := op
	_, aa20 := client.EstimateUserOperationGas(s.T().Context(), nil, NewEstimateUserOperationGasRequest(s.entryPoint, &undeployed, nil, false))
	s.Require().ErrorIs(aa20, ErrFailedOp)
	s.Require().ErrorIs(aa20, ErrAccountNotDeployed)

	s.T().Logf("ERC4337 Test23EstimateRejectsFailingOps Result")
	s.T().Logf("\taccount %s overridden with delegation to %s", account, s.delegate)
	s.T().Logf("\texecute(%s, 0, 0xdeadbeef): %v", s.entryPoint, reverted)
	s.T().Logf("\tnonce 99: %v", aa25)
	s.T().Logf("\tno code override: %v", aa20)

	if s.factory == nil {
		return
	}
	ownerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	createData, err := abi.NewFunction("createAccount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Address)).EncodeCall(core.PubkeyToAddress(ownerKey.PublicKey()), s.salt)
	s.Require().NoError(err)
	sender, err := client.GetSenderAddress(s.T().Context(), nil, NewGetSenderAddressRequest(s.entryPoint, append(s.factory.Bytes(), createData...)))
	s.Require().NoError(err)
	counterfactual := op
	counterfactual.Sender = sender
	counterfactual.Factory = s.factory.Copy()
	counterfactual.FactoryData = createData
	_, searched := client.EstimateUserOperationGas(s.T().Context(), bind.NewCallOptions().WithFrom(s.from), NewEstimateUserOperationGasRequest(s.entryPoint, &counterfactual, nil, false))
	s.Require().ErrorIs(searched, ErrUserOperationReverted)
	s.T().Logf("\tcounterfactual %s with reverting call (eth_simulateV1): %v", sender, searched)
}

func (s *ERC4337Suite) Test24EstimateCaliburExecuteUserOp() {
	if s.calibur == nil {
		s.T().Skip("testenv: no Calibur configured for this network")
	}
	client := New(s.client)
	accountKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	account := core.PubkeyToAddress(accountKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	override := rpc.NewStateOverride().WithCode(account, designator)

	var gasPriceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	priority := big.NewInt(1_000_000)
	batch, err := abi.Pack(abi.NewTypes(abi.Tuple(abi.Slice(abi.Tuple(abi.Address, abi.Uint256, abi.Bytes)), abi.Bool)), []any{[][]any{{s.recipient, big.NewInt(0), []byte{}}, {s.recipient, big.NewInt(0), []byte{0x01}}}, true})
	s.Require().NoError(err)
	callData := append([]byte{0x8d, 0xd7, 0x71, 0x2f}, batch...)

	var directHex string
	direct := s.client.Call(s.T().Context(), rpc.ETHEstimateGas("direct", rpc.NewCallArgs(s.entryPoint.String(), "", encoding.Hex.EncodePrefixed(callData)).WithTo(account.String()), rpc.BlockTagLatest, override, &directHex))
	s.Require().Error(direct, "raw executeUserOp calldata should not decode as executeUserOp(op, hash)")

	stub, err := accountKey.Sign(PackedUserOperationTypehash)
	s.Require().NoError(err)
	op := UserOperation{
		Sender:               account,
		Nonce:                big.NewInt(0),
		Factory:              EIP7702Marker.Copy(),
		CallData:             callData,
		MaxFeePerGas:         new(big.Int).Add(new(big.Int).Mul(gasPrice, big.NewInt(2)), priority),
		MaxPriorityFeePerGas: priority,
		Signature:            stub.LegacyBytes(),
	}
	estimate, err := client.EstimateUserOperationGas(s.T().Context(), bind.NewCallOptions().WithStateOverride(override), NewEstimateUserOperationGasRequest(s.entryPoint, &op, nil, true))
	s.Require().NoError(err)
	s.Require().Positive(estimate.CallGasLimit.Sign())
	s.Require().Less(estimate.CallGasLimit.Int64(), int64(EstimationGasLimit))

	op.VerificationGasLimit = estimate.VerificationGasLimit
	op.CallGasLimit = estimate.CallGasLimit
	op.PreVerificationGas = estimate.PreVerificationGas
	signature, err := op.SignV08(s.entryPoint, s.ChainID, s.calibur, accountKey)
	s.Require().NoError(err)
	op.Signature = signature.LegacyBytes()
	userOpHash, err := op.HashV08(s.entryPoint, s.ChainID, s.calibur)
	s.Require().NoError(err)
	limit := new(big.Int).Add(new(big.Int).Add(estimate.VerificationGasLimit, estimate.CallGasLimit), estimate.PreVerificationGas)
	deposit := new(big.Int).Mul(new(big.Int).Mul(limit, op.MaxFeePerGas), big.NewInt(2))

	depositTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	_, depositHash, err := client.DepositTo(s.T().Context(), bind.NewTransactOptions(s.key, depositTmpl).WithValue(deposit), NewDepositToRequest(s.entryPoint, account))
	s.Require().NoError(err)
	depositReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, depositHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(depositReceipt.Status, "depositTo reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(depositReceipt.EffectiveGasPrice, new(big.Int).SetUint64(depositReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, deposit)
	s.mu.Unlock()

	auth, err := eip7702.NewAuthorization(s.ChainID, s.calibur, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(accountKey))
	cfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{*auth}).
		WithChainID(s.ChainID).
		WithGasLimitBuffer(s.LimitBuffer)
	var tmpl tx.Template = cfg
	if s.nodeInterface != nil {
		tmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, cfg)
	}
	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		_, hash, err = client.HandleOps(s.T().Context(), bind.NewTransactOptions(s.key, tmpl), NewHandleOpsRequest(s.entryPoint, []UserOperation{op}, s.from))
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "estimated Calibur bundle not accepted")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "handleOps reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, accountKey)
	s.mu.Unlock()

	events, err := ExtractUserOperationEvents(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].UserOpHash.Equal(userOpHash))
	s.Require().True(events[0].Success, "Calibur op failed at estimated limits")
	reasons, err := ExtractUserOperationRevertReasons(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(reasons)
	s.Require().LessOrEqual(events[0].ActualGasUsed.Cmp(limit), 0)

	s.T().Logf("ERC4337 Test24EstimateCaliburExecuteUserOp Result")
	s.T().Logf("\taccount %s (fresh key), first delegation to Calibur %s, executeUserOp batch of 2 calls to %s", account, s.calibur, s.recipient)
	s.T().Logf("\tdirect eth_estimateGas of the raw callData from EntryPoint: %v", direct)
	s.T().Logf("\testimate (designator override, authorization): preVerification %s, verification %s, call %s", estimate.PreVerificationGas, estimate.VerificationGasLimit, estimate.CallGasLimit)
	s.T().Logf("\tdepositTo %s = 2 x %s gas x maxFee %s (tx %s)", deposit, limit, op.MaxFeePerGas, depositHash)
	s.T().Logf("\top %s: UserOperationEvent{success %t, actualGasCost %s, actualGasUsed %s of %s}", userOpHash, events[0].Success, events[0].ActualGasCost, events[0].ActualGasUsed, limit)
	s.T().Logf("\ttype-4 bundle tx %s (block %d, gas %d, price %s)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
}
