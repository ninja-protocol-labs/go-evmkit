package erc4494

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC4494Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	TokenByteCode       string
	WalletByteCode      string
	TokenName           string
	TokenSymbol         string
	Salt                *types.Hash
	OwnerTokens         []int64
	WalletToken         int64

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	erc4494        *ERC4494
	relayerKey     *types.PrivateKey
	relayer        *types.Address
	ownerKey       *types.PrivateKey
	owner          *types.Address
	walletOwnerKey *types.PrivateKey
	wallet         *types.Address
	token          *types.Address
	chainID        *big.Int
	domain         *eip712.Domain

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestERC4494Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC4494Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		TokenByteCode:       testenv.ERC4494MockByteCodeHex,
		WalletByteCode:      testenv.ERC1271WalletByteCodeHex,
		TokenName:           "evmkit test ERC4494",
		TokenSymbol:         "EVK4494",
		Salt:                core.Keccak256([]byte("go-evmkit-erc4494")),
		OwnerTokens:         []int64{1, 2, 3, 4, 5, 6, 7},
		WalletToken:         100,
	})
}

func (s *ERC4494Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc4494 = New(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	relayerKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.relayerKey = relayerKey
	s.relayer = core.PubkeyToAddress(relayerKey.PublicKey())
	s.ownerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.owner = core.PubkeyToAddress(s.ownerKey.PublicKey())
	s.walletOwnerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	walletOwner := core.PubkeyToAddress(s.walletOwnerKey.PublicKey())

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	s.chainID, err = encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	var relayerNativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.relayer.String(), rpc.BlockTagLatest, &relayerNativeHex)))
	s.T().Logf("SetupSuite: chainId %s, relayer %s holds %s wei", s.chainID, s.relayer, relayerNativeHex)
	s.T().Logf("SetupSuite: owner %s, wallet owner %s (fresh keys, never funded)", s.owner, walletOwner)

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	tokenCode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	tokenRequest := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(tokenCode, abi.NewTypes(abi.String, abi.String), []any{s.TokenName, s.TokenSymbol}), salt))
	s.token, err = deployer.DeployAddress(tokenRequest)
	s.Require().NoError(err)
	walletCode, err := encoding.Hex.Decode(s.WalletByteCode)
	s.Require().NoError(err)
	walletRequest := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(walletCode, abi.NewTypes(abi.Address), []any{walletOwner}), salt))
	s.wallet, err = deployer.DeployAddress(walletRequest)
	s.Require().NoError(err)

	for _, item := range []struct {
		name    string
		request *deploy.Create2Request
		address *types.Address
	}{
		{"ERC4494Mock", tokenRequest, s.token},
		{"ERC1271WalletMock", walletRequest, s.wallet},
	} {
		signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), item.request)
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "%s deploy reverted", item.name)
		s.Require().NotNil(receipt.EffectiveGasPrice)
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
		s.totalFee.Add(s.totalFee, fee)
		s.T().Logf("SetupSuite: deployed %s %s via Nick's factory %s (tx %s, block %d, gas %d, fee %s wei)", item.name, item.address, factory, hash, receipt.BlockNumber, receipt.GasUsed, fee)
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", item.address.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			code, err := encoding.Hex.Decode(codeHex)
			return err == nil && len(code) > 0
		}, 10*time.Second, s.ReceiptPollInterval, "no code visible at %s", item.address)
	}
	s.T().Logf("SetupSuite: salt %s", encoding.Hex.EncodePrefixed(salt[:]))

	mintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
	mints := make(map[int64]*types.Address, len(s.OwnerTokens)+1)
	for _, id := range s.OwnerTokens {
		mints[id] = s.owner
	}
	mints[s.WalletToken] = s.wallet
	for id, to := range mints {
		mintData, err := mintFn.EncodeCall(to, big.NewInt(id))
		s.Require().NoError(err)
		cfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), mintData)
		hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.relayerKey)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "mint %d reverted", id)
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		s.T().Logf("SetupSuite: minted token %d to %s (tx %s, block %d, gas %d)", id, to, hash, receipt.BlockNumber, receipt.GasUsed)
	}

	s.domain = eip712.NewDomain(s.TokenName, DefaultVersion, s.chainID, s.token, nil)
	separator, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: expected domain separator %s", separator)
}

func (s *ERC4494Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC4494Suite total fee spent by the relayer: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC4494Suite) Test01SurfaceAndDomain() {
	var client IERC4494 = s.erc4494

	supports4494, err := client.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(supports4494)
	supports721, err := client.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, [4]byte{0x80, 0xac, 0x58, 0xcd}))
	s.Require().NoError(err)
	s.Require().True(supports721)
	name, err := client.Name(s.ctx, nil, erc721.NewNameRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal(s.TokenName, name)
	symbol, err := client.Symbol(s.ctx, nil, erc721.NewSymbolRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal(s.TokenSymbol, symbol)

	separator, err := client.DomainSeparator(s.ctx, nil, NewDomainSeparatorRequest(s.token))
	s.Require().NoError(err)
	want, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	s.Require().True(want.Equal(separator))
	nonce, err := client.Nonces(s.ctx, nil, NewNoncesRequest(s.token, big.NewInt(s.OwnerTokens[0])))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Sign())
	missing, missingErr := client.Nonces(s.ctx, nil, NewNoncesRequest(s.token, big.NewInt(999_999)))
	s.Require().ErrorIs(missingErr, erc721.ErrNonexistentToken)
	s.Require().Nil(missing)

	s.T().Logf("ERC4494 Test01SurfaceAndDomain Result")
	s.T().Logf("\tToken %s: name %q, symbol %q, supports 0x5604e225 %t, ERC-721 %t", s.token, name, symbol, supports4494, supports721)
	s.T().Logf("\tDOMAIN_SEPARATOR %s matches eip712(name, %q, %s, token); nonce(%d) %s", separator, DefaultVersion, s.chainID, s.OwnerTokens[0], nonce)
	s.T().Logf("\tnonces(999999): %v", missingErr)
}

func (s *ERC4494Suite) Test02PermitThenSpenderTransfers() {
	tokenID := big.NewInt(s.OwnerTokens[1])
	recipientKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	recipient := core.PubkeyToAddress(recipientKey.PublicKey())
	nonce, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	permit := NewPermit(s.relayer, tokenID, nonce, deadline)
	sig, err := permit.Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)
	digest, err := permit.Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test02: permit spender %s token %s nonce %s deadline %s, digest %s", permit.Spender, permit.TokenID, permit.Nonce, permit.Deadline, digest)

	signed, err := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, s.relayer, tokenID, deadline, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "permit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	permitFee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, permitFee)
	s.mu.Unlock()

	approvals, err := erc721.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Contract.Equal(s.token))
	s.Require().True(approvals[0].Owner.Equal(s.owner))
	s.Require().True(approvals[0].Approved.Equal(s.relayer))
	s.Require().Zero(tokenID.Cmp(approvals[0].TokenId))
	atPermit := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	approved, err := s.erc4494.GetApproved(s.ctx, atPermit, erc721.NewGetApprovedRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(approved.Equal(s.relayer))
	nonceAfterPermit, err := s.erc4494.Nonces(s.ctx, atPermit, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(nonceAfterPermit), "permit must not move the nonce")
	var ownerNativeHex, ownerTxCountHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &ownerNativeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.owner.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &ownerTxCountHex)))
	s.Require().Equal("0x0", ownerNativeHex)
	s.Require().Equal("0x0", ownerTxCountHex)

	transferTx, err := s.erc4494.TransferFrom(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc721.NewTransferFromRequest(s.token, s.owner, recipient, tokenID))
	s.Require().NoError(err)
	transferHash, err := transferTx.Hash()
	s.Require().NoError(err)
	transferReceipt, err := tx.WaitForReceipt(s.ctx, s.client, transferHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(transferReceipt.Status, "transferFrom reverted")
	s.Require().NotNil(transferReceipt.EffectiveGasPrice)
	transferFee := new(big.Int).Mul(transferReceipt.EffectiveGasPrice, new(big.Int).SetUint64(transferReceipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, transferFee)
	s.mu.Unlock()
	transfers, err := erc721.ExtractTransfers(transferReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.owner))
	s.Require().True(transfers[0].To.Equal(recipient))
	atTransfer := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(transferReceipt.BlockNumber))
	newOwner, err := s.erc4494.OwnerOf(s.ctx, atTransfer, erc721.NewOwnerOfRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(newOwner.Equal(recipient))
	nonceAfterTransfer, err := s.erc4494.Nonces(s.ctx, atTransfer, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfterTransfer))
	cleared, err := s.erc4494.GetApproved(s.ctx, atTransfer, erc721.NewGetApprovedRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(cleared.IsZero())

	s.T().Logf("ERC4494 Test02PermitThenSpenderTransfers Result")
	s.T().Logf("\tOwner %s (0 native, 0 txs) signed; relayer %s relayed permit tx %s (block %d, gas %d, fee %s wei) and became approved", s.owner, s.relayer, hash, receipt.BlockNumber, receipt.GasUsed, permitFee)
	s.T().Logf("\tNonce %s after permit, %s after transferFrom tx %s (gas %d, fee %s wei) to %s; approval cleared to %s", nonceAfterPermit, nonceAfterTransfer, transferHash, transferReceipt.GasUsed, transferFee, newOwner, cleared)
}

func (s *ERC4494Suite) Test03CompactSignature() {
	tokenID := big.NewInt(s.OwnerTokens[2])
	spenderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	spender := core.PubkeyToAddress(spenderKey.PublicKey())
	nonce, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewPermit(spender, tokenID, nonce, deadline).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)
	compact, err := sig.CompactBytes()
	s.Require().NoError(err)
	s.Require().Len(compact, 64)

	signed, err := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, spender, tokenID, deadline, compact))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "permit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()
	approved, err := s.erc4494.GetApproved(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc721.NewGetApprovedRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(approved.Equal(spender))

	s.T().Logf("ERC4494 Test03CompactSignature Result")
	s.T().Logf("\tEIP-2098 64-byte signature %s approved %s on token %s (tx %s, block %d, gas %d, fee %s wei)", encoding.Hex.EncodePrefixed(compact), approved, tokenID, hash, receipt.BlockNumber, receipt.GasUsed, fee)
}

func (s *ERC4494Suite) Test04ExpiredPermitIsRejected() {
	tokenID := big.NewInt(s.OwnerTokens[3])
	nonce, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(-time.Hour).Unix())
	sig, err := NewPermit(s.relayer, tokenID, nonce, deadline).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)

	signed, permitErr := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, s.relayer, tokenID, deadline, sig.LegacyBytes()))
	s.Require().ErrorIs(permitErr, ErrExpiredPermit)
	s.Require().Nil(signed)
	approved, err := s.erc4494.GetApproved(s.ctx, nil, erc721.NewGetApprovedRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(approved.IsZero())

	s.T().Logf("ERC4494 Test04ExpiredPermitIsRejected Result")
	s.T().Logf("\tDeadline %s (an hour ago): %v; approval stays %s", deadline, permitErr, approved)
}

func (s *ERC4494Suite) Test05BadSignaturesAreRejected() {
	tokenID := big.NewInt(s.OwnerTokens[3])
	nonce, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerSig, err := NewPermit(s.relayer, tokenID, nonce, deadline).Sign(s.domain, strangerKey)
	s.Require().NoError(err)
	wrongNonceSig, err := NewPermit(s.relayer, tokenID, new(big.Int).Add(nonce, big.NewInt(1)), deadline).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)
	otherChainSig, err := NewPermit(s.relayer, tokenID, nonce, deadline).Sign(eip712.NewDomain(s.TokenName, DefaultVersion, new(big.Int).Add(s.chainID, big.NewInt(1)), s.token, nil), s.ownerKey)
	s.Require().NoError(err)
	ownerSig, err := NewPermit(s.relayer, tokenID, nonce, deadline).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)

	for _, tc := range []struct {
		name    string
		spender *types.Address
		sig     []byte
	}{
		{"stranger key", s.relayer, strangerSig.LegacyBytes()},
		{"wrong nonce", s.relayer, wrongNonceSig.LegacyBytes()},
		{"other chain", s.relayer, otherChainSig.LegacyBytes()},
		{"different spender", s.owner, ownerSig.LegacyBytes()},
		{"junk bytes", s.relayer, []byte{0x12, 0x34}},
	} {
		signed, permitErr := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, tc.spender, tokenID, deadline, tc.sig))
		s.Require().ErrorIs(permitErr, ErrInvalidPermitSignature, tc.name)
		s.Require().Nil(signed, tc.name)
		s.T().Logf("Test05: %s: %v", tc.name, permitErr)
	}

	missingSig, err := NewPermit(s.relayer, big.NewInt(999_999), big.NewInt(0), deadline).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)
	_, missingErr := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, s.relayer, big.NewInt(999_999), deadline, missingSig.LegacyBytes()))
	s.Require().ErrorIs(missingErr, erc721.ErrNonexistentToken)

	s.T().Logf("ERC4494 Test05BadSignaturesAreRejected Result")
	s.T().Logf("\tStranger key, wrong nonce, other chain, swapped spender and junk bytes all map to %v", ErrInvalidPermitSignature)
	s.T().Logf("\tNonexistent token 999999: %v", missingErr)
}

func (s *ERC4494Suite) Test06PermitIsReusableUntilTransfer() {
	tokenID := big.NewInt(s.OwnerTokens[4])
	recipientKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	recipient := core.PubkeyToAddress(recipientKey.PublicKey())
	nonce, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewPermit(s.relayer, tokenID, nonce, deadline).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)
	request := NewPermitRequest(s.token, s.relayer, tokenID, deadline, sig.LegacyBytes())

	var hashes []*types.Hash
	var lastBlock uint64
	for range 2 {
		signed, err := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), request)
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "permit reverted")
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		s.mu.Unlock()
		hashes = append(hashes, hash)
		lastBlock = receipt.BlockNumber
	}
	nonceAfterPermits, err := s.erc4494.Nonces(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(lastBlock)), NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Cmp(nonceAfterPermits))

	transferTx, err := s.erc4494.TransferFrom(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc721.NewTransferFromRequest(s.token, s.owner, recipient, tokenID))
	s.Require().NoError(err)
	transferHash, err := transferTx.Hash()
	s.Require().NoError(err)
	transferReceipt, err := tx.WaitForReceipt(s.ctx, s.client, transferHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(transferReceipt.Status, "transferFrom reverted")
	s.Require().NotNil(transferReceipt.EffectiveGasPrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(transferReceipt.EffectiveGasPrice, new(big.Int).SetUint64(transferReceipt.GasUsed)))
	s.mu.Unlock()

	_, replayErr := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), request)
	s.Require().ErrorIs(replayErr, ErrInvalidPermitSignature)
	nonceAfterTransfer, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	freshSig, err := NewPermit(s.relayer, tokenID, nonceAfterTransfer, deadline).Sign(s.domain, s.ownerKey)
	s.Require().NoError(err)
	_, formerOwnerErr := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, s.relayer, tokenID, deadline, freshSig.LegacyBytes()))
	s.Require().ErrorIs(formerOwnerErr, ErrInvalidPermitSignature)

	s.T().Logf("ERC4494 Test06PermitIsReusableUntilTransfer Result")
	s.T().Logf("\tSame signature relayed twice (%s, %s); nonce stays %s", hashes[0], hashes[1], nonceAfterPermits)
	s.T().Logf("\tAfter transfer to %s (tx %s) nonce is %s: replay %v", recipient, transferHash, nonceAfterTransfer, replayErr)
	s.T().Logf("\tFormer owner re-signing at the new nonce: %v", formerOwnerErr)
}

func (s *ERC4494Suite) Test07ContractOwnerSignsVia1271() {
	tokenID := big.NewInt(s.WalletToken)
	spenderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	spender := core.PubkeyToAddress(spenderKey.PublicKey())
	owner, err := s.erc4494.OwnerOf(s.ctx, nil, erc721.NewOwnerOfRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.wallet))
	nonce, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewPermit(spender, tokenID, nonce, deadline).Sign(s.domain, s.walletOwnerKey)
	s.Require().NoError(err)
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerSig, err := NewPermit(spender, tokenID, nonce, deadline).Sign(s.domain, strangerKey)
	s.Require().NoError(err)

	_, strangerErr := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, spender, tokenID, deadline, strangerSig.LegacyBytes()))
	s.Require().ErrorIs(strangerErr, ErrInvalidPermitSignature)
	signed, err := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, spender, tokenID, deadline, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "permit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	fee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee)
	s.mu.Unlock()
	approvals, err := erc721.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Owner.Equal(s.wallet))
	s.Require().True(approvals[0].Approved.Equal(spender))

	s.T().Logf("ERC4494 Test07ContractOwnerSignsVia1271 Result")
	s.T().Logf("\tToken %s owned by ERC-1271 wallet %s; stranger signature: %v", tokenID, s.wallet, strangerErr)
	s.T().Logf("\tWallet owner's signature accepted through isValidSignature: tx %s (block %d, gas %d, fee %s wei), approved %s", hash, receipt.BlockNumber, receipt.GasUsed, fee, approvals[0].Approved)
}

func (s *ERC4494Suite) Test08ApprovedAccountCanSignPermit() {
	tokenID := big.NewInt(s.OwnerTokens[5])
	operatorKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	operator := core.PubkeyToAddress(operatorKey.PublicKey())
	spenderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	spender := core.PubkeyToAddress(spenderKey.PublicKey())
	nonce, err := s.erc4494.Nonces(s.ctx, nil, NewNoncesRequest(s.token, tokenID))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())

	early, err := NewPermit(spender, tokenID, nonce, deadline).Sign(s.domain, operatorKey)
	s.Require().NoError(err)
	_, earlyErr := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, spender, tokenID, deadline, early.LegacyBytes()))
	s.Require().ErrorIs(earlyErr, ErrInvalidPermitSignature)

	var blocks []uint64
	for _, step := range []struct {
		spender *types.Address
		key     *types.PrivateKey
	}{
		{operator, s.ownerKey},
		{spender, operatorKey},
	} {
		sig, err := NewPermit(step.spender, tokenID, nonce, deadline).Sign(s.domain, step.key)
		s.Require().NoError(err)
		signed, err := s.erc4494.Permit(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewPermitRequest(s.token, step.spender, tokenID, deadline, sig.LegacyBytes()))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "permit reverted")
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		s.mu.Unlock()
		blocks = append(blocks, receipt.BlockNumber)
		s.Require().Eventually(func() bool {
			var countHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.relayer.String(), rpc.BlockTagPending, &countHex)); err != nil {
				return false
			}
			count, err := encoding.Hex.DecodeUint64(countHex)
			return err == nil && count > signed.AddressNonce()
		}, 10*time.Second, s.ReceiptPollInterval, "relayer pending nonce did not pass %d", signed.AddressNonce())
	}
	approved, err := s.erc4494.GetApproved(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(blocks[1])), erc721.NewGetApprovedRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().True(approved.Equal(spender))

	s.T().Logf("ERC4494 Test08ApprovedAccountCanSignPermit Result")
	s.T().Logf("\tOperator %s signing before approval: %v", operator, earlyErr)
	s.T().Logf("\tOwner permitted operator (block %d), then the operator's own permit approved %s (block %d); the reference implementation accepts approved signers, the spec only requires the owner", blocks[0], approved, blocks[1])
}
