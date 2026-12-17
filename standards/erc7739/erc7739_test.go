package erc7739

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip191"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7739Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	Salt                string
	AccountByteCode     string
	AppByteCode         string
	WalletRuntime       string

	ctx    context.Context
	cancel context.CancelFunc

	client     rpc.Client
	key        *types.PrivateKey
	signer     *types.PrivateKey
	signerAddr *types.Address
	accountA   *types.Address
	accountB   *types.Address
	app        *types.Address
	erc7739    *ERC7739
	totalFee   *big.Int
}

func TestERC7739Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC7739Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		Salt:                "go-evmkit-erc7739",
		AccountByteCode:     testenv.ERC7739AccountMockByteCodeHex,
		AppByteCode:         testenv.ERC7739AppMockByteCodeHex,
		WalletRuntime:       testenv.ERC1271WalletRuntimeHex,
	})
}

func (s *ERC7739Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc7739 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.signerAddr = core.PubkeyToAddress(s.signer.PublicKey())

	accountCode, err := encoding.Hex.Decode(s.AccountByteCode)
	s.Require().NoError(err)
	appCode, err := encoding.Hex.Decode(s.AppByteCode)
	s.Require().NoError(err)
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	accountInputs := abi.NewTypes(abi.String, abi.String, abi.Address)
	appInputs := abi.NewTypes(abi.String, abi.String)

	deployments := []struct {
		label      string
		deployment *deploy.DeterministicContractDeployment
		out        **types.Address
	}{
		{"ERC7739AccountMock A", deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(accountCode, accountInputs, []any{"evmkit 7739 account", "1", s.signerAddr}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-a-%d", s.Salt, time.Now().UnixNano())).Bytes())), &s.accountA},
		{"ERC7739AccountMock B", deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(accountCode, accountInputs, []any{"evmkit 7739 account", "1", s.signerAddr}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-b-%d", s.Salt, time.Now().UnixNano())).Bytes())), &s.accountB},
		{"ERC7739AppMock", deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(appCode, appInputs, []any{"evmkit 7739 app", "1"}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-app-%d", s.Salt, time.Now().UnixNano())).Bytes())), &s.app},
	}
	for _, d := range deployments {
		signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, d.deployment))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "%s deploy reverted", d.label)
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		addr, err := deployer.DeployAddress(deploy.NewCreate2Request(factory, d.deployment))
		s.Require().NoError(err)
		*d.out = addr
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", addr.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed %s %s", d.label, addr)
		s.T().Logf("SetupSuite: deployed %s %s (tx %s, block %d, gas %d)", d.label, addr, hash, receipt.BlockNumber, receipt.GasUsed)
	}

	s.T().Logf("SetupSuite: accounts A %s and B %s share the fresh, never-funded signer %s", s.accountA, s.accountB, s.signerAddr)
}

func (s *ERC7739Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC7739Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC7739Suite) Test01DetectsERC7739Accounts() {
	supportsA, err := s.erc7739.SupportsERC7739(s.ctx, nil, NewSupportsERC7739Request(s.accountA))
	s.Require().NoError(err)
	s.Require().True(supportsA)
	supportsB, err := s.erc7739.SupportsERC7739(s.ctx, nil, NewSupportsERC7739Request(s.accountB))
	s.Require().NoError(err)
	s.Require().True(supportsB)

	walletKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	wallet := core.PubkeyToAddress(walletKey.PublicKey())
	runtime, err := encoding.Hex.Decode(s.WalletRuntime)
	s.Require().NoError(err)
	var owner [32]byte
	copy(owner[12:], s.signerAddr.Bytes())
	naive, err := s.erc7739.SupportsERC7739(s.ctx, bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(wallet, runtime).WithState(wallet, [32]byte{}, owner)), NewSupportsERC7739Request(wallet))
	s.Require().NoError(err, "a plain ERC-1271 wallet reverts on the empty signature, which reads as unsupported")
	s.Require().False(naive)

	eoa, eoaErr := s.erc7739.SupportsERC7739(s.ctx, nil, NewSupportsERC7739Request(s.signerAddr))
	s.Require().ErrorIs(eoaErr, erc1271.ErrNotImplementedERC1271)
	s.Require().False(eoa)

	s.T().Logf("ERC7739 Test01DetectsERC7739Accounts Result")
	s.T().Logf("\taccount A %s: %t, account B %s: %t", s.accountA, supportsA, s.accountB, supportsB)
	s.T().Logf("\tplain ERC-1271 wallet %s (state override): %t", wallet, naive)
	s.T().Logf("\tEOA %s: %v", s.signerAddr, eoaErr)
}

func (s *ERC7739Suite) Test02AccountDomainIsReadThroughERC5267() {
	domainA, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.accountA))
	s.Require().NoError(err)
	s.Require().Equal(byte(0x0f), domainA.Fields)
	s.Require().Equal("evmkit 7739 account", domainA.Name)
	s.Require().Equal("1", domainA.Version)
	s.Require().True(domainA.VerifyingContract.Equal(s.accountA))
	s.Require().Positive(domainA.ChainID.Sign())

	domainB, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.accountB))
	s.Require().NoError(err)
	s.Require().True(domainB.VerifyingContract.Equal(s.accountB))
	s.Require().Equal(domainA.ChainID.String(), domainB.ChainID.String())

	s.T().Logf("ERC7739 Test02AccountDomainIsReadThroughERC5267 Result")
	s.T().Logf("\tA: fields 0x%02x, %q v%s, chain %s, %s", domainA.Fields, domainA.Name, domainA.Version, domainA.ChainID, domainA.VerifyingContract)
	s.T().Logf("\tB: fields 0x%02x, %q v%s, chain %s, %s", domainB.Fields, domainB.Name, domainB.Version, domainB.ChainID, domainB.VerifyingContract)
}

func (s *ERC7739Suite) Test03ImplicitMailSignatureIsAcceptedByTheApp() {
	accountDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.accountA))
	s.Require().NoError(err)
	appDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.app))
	s.Require().NoError(err)
	domain, err := appDomain.Domain()
	s.Require().NoError(err)
	appSeparator, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)

	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	schema := eip712.NewTypes("Mail", eip712.NewField("to", "address"), eip712.NewField("contents", "string"))
	contents, err := schema.HashStruct("Mail", eip712.Message{"to": to, "contents": "hello 7739 live"})
	s.Require().NoError(err)
	desc, err := NewContentsDescription(schema, "Mail")
	s.Require().NoError(err)
	s.Require().True(desc.Implicit())
	descr, err := desc.Encode()
	s.Require().NoError(err)

	digest, err := TypedDataSignHash([32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), desc, accountDomain)
	s.Require().NoError(err)
	ecdsa, err := s.signer.Sign(digest)
	s.Require().NoError(err)
	sig := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), descr)
	encoded, err := sig.Encode()
	s.Require().NoError(err)

	mailHashData, err := abi.NewFunction("mailHash", abi.NewTypes(abi.Address, abi.String), abi.NewTypes(abi.Bytes32)).EncodeCall(to, "hello 7739 live")
	s.Require().NoError(err)
	mailHashOut, err := bind.Call(s.ctx, s.client, nil, s.app, mailHashData)
	s.Require().NoError(err)
	s.Require().Equal(sig.AppHash().Bytes(), mailHashOut, "the app hashes Mail exactly as eip712.TypedDataHash(appSeparator, contents)")

	isValidMail := abi.NewFunction("isValidMail", abi.NewTypes(abi.Address, abi.Address, abi.String, abi.Bytes), abi.NewTypes(abi.Bool))
	appData, err := isValidMail.EncodeCall(s.accountA, to, "hello 7739 live", encoded)
	s.Require().NoError(err)
	appOut, err := bind.Call(s.ctx, s.client, nil, s.app, appData)
	s.Require().NoError(err)
	appResult, err := isValidMail.DecodeReturn(appOut)
	s.Require().NoError(err)
	s.Require().Equal(true, appResult[0])

	direct, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountA, sig))
	s.Require().NoError(err)
	s.Require().True(direct)

	otherData, err := isValidMail.EncodeCall(s.accountA, to, "hello 7739 lives", encoded)
	s.Require().NoError(err)
	otherOut, err := bind.Call(s.ctx, s.client, nil, s.app, otherData)
	s.Require().NoError(err)
	otherResult, err := isValidMail.DecodeReturn(otherOut)
	s.Require().NoError(err)
	s.Require().Equal(false, otherResult[0], "the signature is bound to the mail it was made for")

	s.T().Logf("ERC7739 Test03ImplicitMailSignatureIsAcceptedByTheApp Result")
	s.T().Logf("\tapp separator %s, contents %s, descr %q", appSeparator, contents, descr)
	s.T().Logf("\tsigned digest %s, nested signature %d bytes", digest, len(encoded))
	s.T().Logf("\tapp.isValidMail(A) %v, IsValidTypedDataSignature(A) %t, other mail %v", appResult[0], direct, otherResult[0])
}

func (s *ERC7739Suite) Test04NestedSignatureCannotBeReplayedOnASiblingAccount() {
	accountDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.accountA))
	s.Require().NoError(err)
	appDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.app))
	s.Require().NoError(err)
	domain, err := appDomain.Domain()
	s.Require().NoError(err)
	appSeparator, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)

	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	schema := eip712.NewTypes("Mail", eip712.NewField("to", "address"), eip712.NewField("contents", "string"))
	message := eip712.Message{"to": to, "contents": "pay 1 ether"}
	contents, err := schema.HashStruct("Mail", message)
	s.Require().NoError(err)
	desc, err := NewContentsDescription(schema, "Mail")
	s.Require().NoError(err)
	descr, err := desc.Encode()
	s.Require().NoError(err)
	digest, err := TypedDataSignHash([32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), desc, accountDomain)
	s.Require().NoError(err)
	ecdsa, err := s.signer.Sign(digest)
	s.Require().NoError(err)
	sig := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), descr)

	onA, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountA, sig))
	s.Require().NoError(err)
	s.Require().True(onA)
	onB, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountB, sig))
	s.Require().NoError(err)
	s.Require().False(onB, "TypedDataSign names account A, so B rejects it although both share the signer")

	appHash, err := eip712.Hash(domain, "Mail", schema, message)
	s.Require().NoError(err)
	raw, err := s.signer.Sign(appHash)
	s.Require().NoError(err)
	rawOnA, err := s.erc7739.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.accountA, [32]byte(appHash.Bytes()), raw.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(rawOnA, "an ERC-7739 account refuses a bare signature over the app hash")

	runtime, err := encoding.Hex.Decode(s.WalletRuntime)
	s.Require().NoError(err)
	var owner [32]byte
	copy(owner[12:], s.signerAddr.Bytes())
	walletOneKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	walletOne := core.PubkeyToAddress(walletOneKey.PublicKey())
	walletTwoKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	walletTwo := core.PubkeyToAddress(walletTwoKey.PublicKey())
	override := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().
		WithCode(walletOne, runtime).WithState(walletOne, [32]byte{}, owner).
		WithCode(walletTwo, runtime).WithState(walletTwo, [32]byte{}, owner))
	naiveOne, err := s.erc7739.IsValidSignature(s.ctx, override, erc1271.NewIsValidSignatureRequest(walletOne, [32]byte(appHash.Bytes()), raw.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(naiveOne)
	naiveTwo, err := s.erc7739.IsValidSignature(s.ctx, override, erc1271.NewIsValidSignatureRequest(walletTwo, [32]byte(appHash.Bytes()), raw.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(naiveTwo, "plain ERC-1271 wallets with one owner accept each other's signatures, the replay ERC-7739 closes")

	s.T().Logf("ERC7739 Test04NestedSignatureCannotBeReplayedOnASiblingAccount Result")
	s.T().Logf("\tnested signature: A %t, B %t", onA, onB)
	s.T().Logf("\tbare signature over app hash %s: A %t", appHash, rawOnA)
	s.T().Logf("\tplain wallets %s %t, %s %t (state override, same owner)", walletOne, naiveOne, walletTwo, naiveTwo)
}

func (s *ERC7739Suite) Test05ExplicitOrderSignatureNeedsTheContentsName() {
	accountDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.accountA))
	s.Require().NoError(err)
	appDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.app))
	s.Require().NoError(err)
	domain, err := appDomain.Domain()
	s.Require().NoError(err)
	appSeparator, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)

	token := types.MustNewAddressFromHex("0x000000000000000000000000000000000000c0De")
	schema := eip712.NewTypes("Order", eip712.NewField("asset", "Asset"), eip712.NewField("amount", "uint256"))
	schema.Append("Asset", eip712.NewField("token", "address"), eip712.NewField("id", "uint256"))
	contents, err := schema.HashStruct("Order", eip712.Message{
		"asset":  eip712.Message{"token": token, "id": big.NewInt(7)},
		"amount": big.NewInt(1000),
	})
	s.Require().NoError(err)
	desc, err := NewContentsDescription(schema, "Order")
	s.Require().NoError(err)
	s.Require().False(desc.Implicit())
	descr, err := desc.Encode()
	s.Require().NoError(err)
	s.Require().Equal("Asset(address token,uint256 id)Order(Asset asset,uint256 amount)Order", descr)
	digest, err := TypedDataSignHash([32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), desc, accountDomain)
	s.Require().NoError(err)
	ecdsa, err := s.signer.Sign(digest)
	s.Require().NoError(err)
	encoded, err := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), descr).Encode()
	s.Require().NoError(err)

	isValidOrder := abi.NewFunction("isValidOrder", abi.NewTypes(abi.Address, abi.Tuple(abi.Tuple(abi.Address, abi.Uint256), abi.Uint256), abi.Bytes), abi.NewTypes(abi.Bool))
	order := []any{[]any{token, big.NewInt(7)}, big.NewInt(1000)}
	validData, err := isValidOrder.EncodeCall(s.accountA, order, encoded)
	s.Require().NoError(err)
	validOut, err := bind.Call(s.ctx, s.client, nil, s.app, validData)
	s.Require().NoError(err)
	valid, err := isValidOrder.DecodeReturn(validOut)
	s.Require().NoError(err)
	s.Require().Equal(true, valid[0])

	appOrder := schema.EncodeType("Order")
	wrong, err := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), appOrder).Encode()
	s.Require().NoError(err)
	wrongData, err := isValidOrder.EncodeCall(s.accountA, order, wrong)
	s.Require().NoError(err)
	wrongOut, err := bind.Call(s.ctx, s.client, nil, s.app, wrongData)
	s.Require().NoError(err)
	wrongResult, err := isValidOrder.DecodeReturn(wrongOut)
	s.Require().NoError(err)
	s.Require().Equal(false, wrongResult[0], "the app's own Order-first encoding is not the TypedDataSign contents type")

	onBData, err := isValidOrder.EncodeCall(s.accountB, order, encoded)
	s.Require().NoError(err)
	onBOut, err := bind.Call(s.ctx, s.client, nil, s.app, onBData)
	s.Require().NoError(err)
	onB, err := isValidOrder.DecodeReturn(onBOut)
	s.Require().NoError(err)
	s.Require().Equal(false, onB[0])

	s.T().Logf("ERC7739 Test05ExplicitOrderSignatureNeedsTheContentsName Result")
	s.T().Logf("\texplicit descr %q: A %v, B %v", descr, valid[0], onB[0])
	s.T().Logf("\tapp encoding %q as descr: A %v", appOrder, wrongResult[0])
}

func (s *ERC7739Suite) Test06PersonalSignIsBoundToTheAccount() {
	domainA, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.accountA))
	s.Require().NoError(err)
	hash := eip191.Hash([]byte("log in to evmkit 7739"))
	digest, err := PersonalSignHash(domainA, [32]byte(hash.Bytes()))
	s.Require().NoError(err)
	ecdsa, err := s.signer.Sign(digest)
	s.Require().NoError(err)

	onA, err := s.erc7739.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.accountA, [32]byte(hash.Bytes()), ecdsa.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().True(onA)
	onB, err := s.erc7739.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.accountB, [32]byte(hash.Bytes()), ecdsa.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(onB)

	raw, err := s.signer.Sign(hash)
	s.Require().NoError(err)
	rawOnA, err := s.erc7739.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.accountA, [32]byte(hash.Bytes()), raw.LegacyBytes()))
	s.Require().NoError(err)
	s.Require().False(rawOnA, "a bare personal_sign signature is refused")

	s.T().Logf("ERC7739 Test06PersonalSignIsBoundToTheAccount Result")
	s.T().Logf("\teip191 hash %s, PersonalSign digest on A %s", hash, digest)
	s.T().Logf("\tPersonalSign signature: A %t, B %t; bare signature on A %t", onA, onB, rawOnA)
}

func (s *ERC7739Suite) Test07TamperedNestedSignaturesAreRejected() {
	accountDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.accountA))
	s.Require().NoError(err)
	appDomain, err := s.erc7739.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.app))
	s.Require().NoError(err)
	domain, err := appDomain.Domain()
	s.Require().NoError(err)
	appSeparator, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)
	schema := eip712.NewTypes("Mail", eip712.NewField("to", "address"), eip712.NewField("contents", "string"))
	contents, err := schema.HashStruct("Mail", eip712.Message{"to": types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF"), "contents": "tamper"})
	s.Require().NoError(err)
	desc, err := NewContentsDescription(schema, "Mail")
	s.Require().NoError(err)
	descr, err := desc.Encode()
	s.Require().NoError(err)
	digest, err := TypedDataSignHash([32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), desc, accountDomain)
	s.Require().NoError(err)
	ecdsa, err := s.signer.Sign(digest)
	s.Require().NoError(err)

	good := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), descr)
	valid, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountA, good))
	s.Require().NoError(err)
	s.Require().True(valid)

	contentsFlipped := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), descr)
	contentsFlipped.Contents[31] ^= 0x01
	flippedContents, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountA, contentsFlipped))
	s.Require().NoError(err)
	s.Require().False(flippedContents)

	separatorFlipped := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), descr)
	separatorFlipped.AppDomainSeparator[0] ^= 0x01
	flippedSeparator, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountA, separatorFlipped))
	s.Require().NoError(err)
	s.Require().False(flippedSeparator)

	renamed := NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), "Note(address to,string contents)")
	renamedValid, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountA, renamed))
	s.Require().NoError(err)
	s.Require().False(renamedValid)

	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger, err := strangerKey.Sign(digest)
	s.Require().NoError(err)
	strangerValid, err := s.erc7739.IsValidTypedDataSignature(s.ctx, nil, NewIsValidTypedDataSignatureRequest(s.accountA, NewTypedDataSignature(stranger.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), descr)))
	s.Require().NoError(err)
	s.Require().False(strangerValid)

	encoded, err := good.Encode()
	s.Require().NoError(err)
	truncated, err := s.erc7739.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.accountA, [32]byte(good.AppHash().Bytes()), encoded[:len(encoded)-1]))
	s.Require().NoError(err)
	s.Require().False(truncated)

	forbidden := append(append(append(append([]byte{}, ecdsa.LegacyBytes()...), appSeparator.Bytes()...), contents.Bytes()...), "Ma il(address to,string contents)"...)
	forbidden = append(forbidden, 0x00, byte(len("Ma il(address to,string contents)")))
	forbiddenValid, err := s.erc7739.IsValidSignature(s.ctx, nil, erc1271.NewIsValidSignatureRequest(s.accountA, [32]byte(good.AppHash().Bytes()), forbidden))
	s.Require().NoError(err)
	s.Require().False(forbiddenValid)
	_, err = NewTypedDataSignature(ecdsa.LegacyBytes(), [32]byte(appSeparator.Bytes()), [32]byte(contents.Bytes()), "Ma il(address to,string contents)").Encode()
	s.Require().ErrorIs(err, ErrInvalidContentsDescription)

	s.T().Logf("ERC7739 Test07TamperedNestedSignaturesAreRejected Result")
	s.T().Logf("\tuntouched %t; flipped contents %t, flipped app separator %t, renamed type %t", valid, flippedContents, flippedSeparator, renamedValid)
	s.T().Logf("\tstranger's signature %t, truncated encoding %t, forbidden name %t", strangerValid, truncated, forbiddenValid)
}
