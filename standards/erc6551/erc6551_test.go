package erc6551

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC6551Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
	RegistryHex         string
	NicksFactoryHex     string
	AccountByteCode     string
	TokenByteCode       string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	erc6551  *ERC6551
	key      *types.PrivateKey
	from     *types.Address
	registry *types.Address
	impl     *types.Address
	token    *types.Address
	tokenID  *big.Int
	binding  *Binding
	account  *types.Address
	totalFee *big.Int
}

func TestERC6551Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.ERC6551Registry == "" || c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no ERC6551Registry or Nick's factory on this network")
	}

	suite.Run(t, &ERC6551Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		RegistryHex:         c.Addresses.Standard.ERC6551Registry,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		AccountByteCode:     testenv.ERC6551AccountByteCodeHex,
		TokenByteCode:       testenv.ERC721ByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ERC6551Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc6551 = New(s.client)
	s.totalFee = big.NewInt(0)
	s.registry = types.MustNewAddressFromHex(s.RegistryHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "evmkit-6551-%d", time.Now().UnixNano())).Bytes())
	deployer := deploy.NewNicksDeployer(s.client)

	accountCode, err := encoding.Hex.Decode(s.AccountByteCode)
	s.Require().NoError(err)
	implReq := deploy.NewCreate2Request(types.MustNewAddressFromHex(s.NicksFactoryHex), deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(accountCode, nil, nil), salt))
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), implReq)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "account implementation deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.impl, err = deployer.DeployAddress(implReq)
	s.Require().NoError(err)

	tokenCode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	tokenReq := deploy.NewCreate2Request(types.MustNewAddressFromHex(s.NicksFactoryHex), deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(tokenCode, abi.NewTypes(abi.String, abi.String), []any{"Bound", "BND"}), salt))
	signed, err = deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), tokenReq)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "ERC721 deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.token, err = deployer.DeployAddress(tokenReq)
	s.Require().NoError(err)

	s.tokenID = big.NewInt(6551)
	mint, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.tokenID)
	s.Require().NoError(err)
	signed, err = bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.token, mint)
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.binding = NewBinding(s.impl, salt, s.ChainID, s.token, s.tokenID)
	s.account, err = s.binding.Address(s.registry)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: registry %s, implementation %s, ERC721 %s #%s owned by %s, account %s", s.registry, s.impl, s.token, s.tokenID, s.from, s.account)
}

func (s *ERC6551Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC6551Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC6551Suite) Test01RegistryComputesTheLocalAddress() {
	a, err := s.erc6551.Account(s.ctx, nil, NewAccountRequest(s.registry, s.binding))
	s.Require().NoError(err)
	s.Require().True(a.Equal(s.account))
	simulated, err := s.erc6551.CallCreateAccount(s.ctx, nil, NewAccountRequest(s.registry, s.binding))
	s.Require().NoError(err)
	s.Require().True(simulated.Equal(s.account))

	var code string
	s.Require().NoError(s.client.Call(s.ctx, rpc.NewElement("getCode", rpc.MethodETHGetCode, []any{s.account.String(), "latest"}, &code)))
	s.Require().Equal("0x", code)

	s.T().Logf("ERC6551 Test01RegistryComputesTheLocalAddress Result")
	s.T().Logf("\taccount() and a createAccount simulation both return %s, as Binding.Address computes, before anything is deployed", a)
}

func (s *ERC6551Suite) Test02CreateAccountDeploysTheSpecLayout() {
	signed, err := s.erc6551.CreateAccount(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewAccountRequest(s.registry, s.binding))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "createAccount reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractAccountsCreated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.registry))
	s.Require().True(events[0].Account.Equal(s.account))
	s.Require().True(events[0].Binding.Implementation.Equal(s.impl))
	s.Require().Equal(s.binding.Salt, events[0].Binding.Salt)
	s.Require().Zero(events[0].Binding.ChainID.Cmp(s.ChainID))
	s.Require().True(events[0].Binding.TokenContract.Equal(s.token))
	s.Require().Zero(events[0].Binding.TokenID.Cmp(s.tokenID))

	var hexCode string
	s.Require().NoError(s.client.Call(s.ctx, rpc.NewElement("getCode", rpc.MethodETHGetCode, []any{s.account.String(), "latest"}, &hexCode)))
	code, err := encoding.Hex.Decode(hexCode)
	s.Require().NoError(err)
	runtime, err := s.binding.Runtime()
	s.Require().NoError(err)
	s.Require().Equal(runtime, code)
	parsed, ok := ParseBinding(code)
	s.Require().True(ok)
	s.Require().True(parsed.Implementation.Equal(s.impl))
	s.Require().Zero(parsed.TokenID.Cmp(s.tokenID))

	token, err := s.erc6551.Token(s.ctx, nil, NewContractRequest(s.account))
	s.Require().NoError(err)
	s.Require().Zero(token.ChainID.Cmp(s.ChainID))
	s.Require().True(token.TokenContract.Equal(s.token))
	s.Require().Zero(token.TokenID.Cmp(s.tokenID))
	for _, id := range []erc165.InterfaceID{{0x01, 0xff, 0xc9, 0xa7}, AccountInterfaceID, ExecutableInterfaceID} {
		ok, err := s.erc6551.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.account, id))
		s.Require().NoError(err)
		s.Require().True(ok)
	}

	againTx, err := s.erc6551.CreateAccount(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewAccountRequest(s.registry, s.binding))
	s.Require().NoError(err)
	again, err := againTx.Hash()
	s.Require().NoError(err)
	receipt2, err := tx.WaitForReceipt(s.ctx, s.client, again, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt2.Status, "second createAccount reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt2.EffectiveGasPrice, new(big.Int).SetUint64(receipt2.GasUsed)))
	events, err = ExtractAccountsCreated(receipt2.Logs)
	s.Require().NoError(err)
	s.Require().Empty(events)

	s.T().Logf("ERC6551 Test02CreateAccountDeploysTheSpecLayout Result")
	s.T().Logf("\tdeployed %s with the 173-byte spec layout; token() is (%s, %s, %s); ERC-165, IERC6551Account and IERC6551Executable supported; a second createAccount emits nothing", s.account, token.ChainID, token.TokenContract, token.TokenID)
	s.T().Logf("\tTx: %s (block %d, gas %d), repeat %s (gas %d)", hash, receipt.BlockNumber, receipt.GasUsed, again, receipt2.GasUsed)
}

func (s *ERC6551Suite) Test03HolderSignsForTheAccount() {
	ok, err := s.erc6551.IsValidSigner(s.ctx, nil, NewIsValidSignerRequest(s.account, s.from, nil))
	s.Require().NoError(err)
	s.Require().True(ok)
	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	ok, err = s.erc6551.IsValidSigner(s.ctx, nil, NewIsValidSignerRequest(s.account, core.PubkeyToAddress(stranger.PublicKey()), nil))
	s.Require().NoError(err)
	s.Require().False(ok)

	digest := core.Keccak256([]byte("go-evmkit-erc6551"))
	sig, err := s.key.Sign(digest)
	s.Require().NoError(err)
	valid, err := s.erc6551.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.account, [32]byte(digest.Bytes()), sig.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(valid)
	forged, err := stranger.Sign(digest)
	s.Require().NoError(err)
	valid, err = s.erc6551.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.account, [32]byte(digest.Bytes()), forged.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(valid)

	s.T().Logf("ERC6551 Test03HolderSignsForTheAccount Result")
	s.T().Logf("\tthe token holder %s is a valid signer and its ERC-1271 signature passes; a stranger is neither", s.from)
}

func (s *ERC6551Suite) Test04ExecuteCallsAndBumpsState() {
	before, err := s.erc6551.State(s.ctx, nil, NewContractRequest(s.account))
	s.Require().NoError(err)
	payee, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	to := core.PubkeyToAddress(payee.PublicKey())
	req := NewExecuteRequest(s.account, to, big.NewInt(1000), nil, OperationCall)

	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	_, err = s.erc6551.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(core.PubkeyToAddress(stranger.PublicKey())), req)
	s.Require().ErrorContains(err, "Invalid signer")
	_, err = s.erc6551.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.account, to, big.NewInt(0), nil, OperationDelegateCall))
	s.Require().ErrorContains(err, "Only call operations are supported")
	out, err := s.erc6551.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithValue(big.NewInt(1000)), req)
	s.Require().NoError(err)
	s.Require().Empty(out)

	signed, err := s.erc6551.Execute(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1000)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "execute reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	after, err := s.erc6551.State(s.ctx, nil, NewContractRequest(s.account))
	s.Require().NoError(err)
	s.Require().Zero(after.Cmp(new(big.Int).Add(before, big.NewInt(1))))
	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.NewElement("getBalance", rpc.MethodETHGetBalance, []any{to.String(), "latest"}, &balance)))
	s.Require().Equal("0x3e8", balance)

	s.T().Logf("ERC6551 Test04ExecuteCallsAndBumpsState Result")
	s.T().Logf("\tthe holder forwarded 1000 wei through %s to %s; state %s -> %s; a stranger gets \"Invalid signer\", DELEGATECALL gets the example's refusal", s.account, to, before, after)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC6551Suite) Test05ControlFollowsTheToken() {
	next, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	holder := core.PubkeyToAddress(next.PublicKey())

	signed, err := erc721.New(s.client).TransferFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc721.NewTransferFromRequest(s.token, s.from, holder, s.tokenID))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferFrom reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	ok, err := s.erc6551.IsValidSigner(s.ctx, nil, NewIsValidSignerRequest(s.account, s.from, nil))
	s.Require().NoError(err)
	s.Require().False(ok)
	ok, err = s.erc6551.IsValidSigner(s.ctx, nil, NewIsValidSignerRequest(s.account, holder, nil))
	s.Require().NoError(err)
	s.Require().True(ok)
	_, err = s.erc6551.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewExecuteRequest(s.account, s.from, big.NewInt(0), nil, OperationCall))
	s.Require().ErrorContains(err, "Invalid signer")
	_, err = s.erc6551.CallExecute(s.ctx, bind.NewCallOptions().WithFrom(holder), NewExecuteRequest(s.account, s.from, big.NewInt(0), nil, OperationCall))
	s.Require().NoError(err)

	s.T().Logf("ERC6551 Test05ControlFollowsTheToken Result")
	s.T().Logf("\tafter #%s moved to %s, only the new holder signs and executes for %s", s.tokenID, holder, s.account)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
