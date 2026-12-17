package verifiablefactory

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
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type VerifiableFactorySuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	FactoryHex          string
	ImplementationHex   string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	factory        *VerifiableFactory
	key            *types.PrivateKey
	from           *types.Address
	contract       *types.Address
	proxyLogic     *types.Address
	implementation *types.Address
	stranger       *types.Address
	zero           *types.Address
	salt           *big.Int
	initData       []byte
	proxy          *types.Address
	totalFee       *big.Int
}

func TestVerifiableFactorySuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.VerifiableFactory == "" || c.Addresses.Protocol.ENS.PermissionedResolver == "" {
		t.Skip("testenv: no ENS VerifiableFactory with a PermissionedResolver implementation configured for this network")
	}

	suite.Run(t, &VerifiableFactorySuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		FactoryHex:          c.Addresses.Protocol.ENS.VerifiableFactory,
		ImplementationHex:   c.Addresses.Protocol.ENS.PermissionedResolver,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *VerifiableFactorySuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.factory = New(s.client)
	s.totalFee = big.NewInt(0)
	s.contract = types.MustNewAddressFromHex(s.FactoryHex)
	s.implementation = types.MustNewAddressFromHex(s.ImplementationHex)
	s.zero = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())

	random := make([]byte, 32)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.salt = new(big.Int).SetBytes(random)

	s.proxyLogic, err = s.factory.ProxyLogic(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.initData, err = permissionedresolver.EncodeInitialize([]permissionedresolver.Grant{*permissionedresolver.NewGrant(s.from, enhancedaccesscontrol.MustRoleBitmap(permissionedresolver.RoleUpgrade))}, nil)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: factory %s, proxy logic %s, implementation %s, actor %s, salt 0x%064x", s.contract, s.proxyLogic, s.implementation, s.from, s.salt)
}

func (s *VerifiableFactorySuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("VerifiableFactorySuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *VerifiableFactorySuite) Test01FactoryPredictsWhatItWillDeploy() {
	owner, err := s.factory.VerifiableProxyFactory(s.ctx, nil, NewContractRequest(s.proxyLogic))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.contract), "the proxy logic was created by the factory")

	predicted, err := s.factory.PredictProxyAddress(s.ctx, nil, NewPredictProxyAddressRequest(s.contract, s.from, s.salt))
	s.Require().NoError(err)
	computed, err := ComputeProxyAddress(s.contract, s.proxyLogic, s.from, s.salt)
	s.Require().NoError(err)
	s.Require().True(predicted.Equal(computed))
	other, err := s.factory.PredictProxyAddress(s.ctx, nil, NewPredictProxyAddressRequest(s.contract, s.stranger, s.salt))
	s.Require().NoError(err)
	s.Require().False(other.Equal(predicted), "the deployer is mixed into the salt")

	simulated, err := s.factory.CallDeployProxy(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDeployProxyRequest(s.contract, s.implementation, s.salt, s.initData))
	s.Require().NoError(err)
	s.Require().True(simulated.Equal(predicted))

	s.T().Logf("VerifiableFactory Test01FactoryPredictsWhatItWillDeploy Result")
	s.T().Logf("\tproxy logic %s reports factory %s", s.proxyLogic, owner)
	s.T().Logf("\tpredicted %s for actor, %s for a stranger with the same salt; deployProxy eth_call returns %s", predicted, other, simulated)
}

func (s *VerifiableFactorySuite) Test02DeployProxyRejectsUnusableImplementations() {
	opts := bind.NewCallOptions().WithFrom(s.from)

	_, zero := s.factory.CallDeployProxy(s.ctx, opts, NewDeployProxyRequest(s.contract, s.zero, s.salt, nil))
	s.Require().ErrorIs(zero, ErrImplementationCannotBeZeroAddress)
	_, codeless := s.factory.CallDeployProxy(s.ctx, opts, NewDeployProxyRequest(s.contract, s.stranger, s.salt, nil))
	s.Require().ErrorIs(codeless, erc1967.ErrInvalidImplementation)
	_, initializer := s.factory.CallDeployProxy(s.ctx, opts, NewDeployProxyRequest(s.contract, s.implementation, s.salt, []byte{0xde, 0xad, 0xbe, 0xef}))
	s.Require().ErrorIs(initializer, ErrUnknown)

	signed, sent := s.factory.DeployProxy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDeployProxyRequest(s.contract, s.zero, s.salt, nil))
	s.Require().ErrorIs(sent, ErrImplementationCannotBeZeroAddress)
	s.Require().Nil(signed)

	s.T().Logf("VerifiableFactory Test02DeployProxyRejectsUnusableImplementations Result")
	s.T().Logf("\tzero implementation -> %v", zero)
	s.T().Logf("\tcodeless implementation %s -> %v", s.stranger, codeless)
	s.T().Logf("\treverting initializer -> %v", initializer)
}

func (s *VerifiableFactorySuite) Test03DeployProxyCreatesAVerifiableClone() {
	signed, err := s.factory.DeployProxy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDeployProxyRequest(s.contract, s.implementation, s.salt, s.initData))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deployProxy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	deployed, err := ExtractProxyDeployed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deployed, 1)
	s.Require().True(deployed[0].Contract.Equal(s.contract))
	s.Require().True(deployed[0].Sender.Equal(s.from))
	s.Require().Zero(deployed[0].Salt.Cmp(s.salt))
	s.Require().True(deployed[0].Implementation.Equal(s.implementation))
	s.proxy = deployed[0].Proxy
	computed, err := ComputeProxyAddress(s.contract, s.proxyLogic, s.from, s.salt)
	s.Require().NoError(err)
	s.Require().True(s.proxy.Equal(computed))
	upgraded, err := erc1967.ExtractUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Contract.Equal(s.proxy))
	s.Require().True(upgraded[0].Implementation.Equal(s.implementation))

	data, err := s.factory.GetVerifiableProxyData(s.ctx, nil, NewContractRequest(s.proxy))
	s.Require().NoError(err)
	outer, err := OuterSalt(s.from, s.salt)
	s.Require().NoError(err)
	s.Require().True(data.Salt.Equal(outer))
	s.Require().True(data.Implementation.Equal(s.implementation))
	verified, err := s.factory.VerifyContract(s.ctx, nil, NewVerifyContractRequest(s.contract, s.proxy))
	s.Require().NoError(err)
	s.Require().True(verified.Equal(s.implementation))
	factory, err := s.factory.VerifiableProxyFactory(s.ctx, nil, NewContractRequest(s.proxy))
	s.Require().NoError(err)
	s.Require().True(factory.Equal(s.contract))
	slot, err := erc1967.New(s.client).GetImplementation(s.ctx, nil, erc1967.NewGetImplementationRequest(s.proxy))
	s.Require().NoError(err)
	s.Require().True(slot.Equal(s.implementation))

	var codeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", s.proxy.String(), rpc.BlockTagLatest, &codeHex)))
	code, err := encoding.Hex.Decode(codeHex)
	s.Require().NoError(err)
	s.Require().Len(code, 77)
	s.Require().Equal(s.proxyLogic.Bytes(), code[10:30])
	s.Require().Equal(outer.Bytes(), code[45:])

	s.T().Logf("VerifiableFactory Test03DeployProxyCreatesAVerifiableClone Result")
	s.T().Logf("\tproxy %s (tx %s, gas %d), %d-byte clone of %s", s.proxy, hash, receipt.GasUsed, len(code), s.proxyLogic)
	s.T().Logf("\tsalt %s, implementation %s, verifyContract %s", data.Salt, data.Implementation, verified)
}

func (s *VerifiableFactorySuite) Test04DeployedProxiesCannotBeReplayed() {
	if s.proxy == nil {
		s.T().Skip("Test03 did not deploy a proxy")
	}
	opts := bind.NewCallOptions().WithFrom(s.from)

	_, replay := s.factory.CallDeployProxy(s.ctx, opts, NewDeployProxyRequest(s.contract, s.implementation, s.salt, s.initData))
	s.Require().ErrorIs(replay, ErrUnknown)
	initialize, err := EncodeInitialize(s.implementation, nil)
	s.Require().NoError(err)
	_, reinit := bind.Call(s.ctx, s.client, opts, s.proxy, initialize)
	reinit = MapRevertError(reinit)
	s.Require().ErrorIs(reinit, ErrAlreadyInitialized)
	fresh, err := s.factory.CallDeployProxy(s.ctx, bind.NewCallOptions().WithFrom(s.stranger), NewDeployProxyRequest(s.contract, s.implementation, s.salt, nil))
	s.Require().NoError(err)
	s.Require().False(fresh.Equal(s.proxy))

	s.T().Logf("VerifiableFactory Test04DeployedProxiesCannotBeReplayed Result")
	s.T().Logf("\tsame deployer and salt -> %v", replay)
	s.T().Logf("\tinitialize on %s -> %v", s.proxy, reinit)
	s.T().Logf("\tsame salt from a stranger still deploys to %s", fresh)
}

func (s *VerifiableFactorySuite) Test05VerifyContractRejectsForeignCode() {
	for _, foreign := range []*types.Address{s.stranger, s.implementation, s.proxyLogic, s.contract} {
		_, err := s.factory.VerifyContract(s.ctx, nil, NewVerifyContractRequest(s.contract, foreign))
		s.Require().ErrorIs(err, ErrVerificationFailed)
		typed, ok := errors.AsType[*VerificationFailedError](err)
		s.Require().True(ok)
		s.Require().True(typed.Proxy.Equal(foreign))
	}

	s.T().Logf("VerifiableFactory Test05VerifyContractRejectsForeignCode Result")
	s.T().Logf("\tEOA %s, implementation %s, proxy logic %s and the factory itself all fail verification", s.stranger, s.implementation, s.proxyLogic)
}

func (s *VerifiableFactorySuite) Test06UpgradeGateChecksTargetAndCaller() {
	if s.proxy == nil {
		s.T().Skip("Test03 did not deploy a proxy")
	}
	opts := bind.NewCallOptions().WithFrom(s.from)

	accepts, err := s.factory.CanUpgradeFrom(s.ctx, nil, NewCanUpgradeFromRequest(s.implementation, s.implementation))
	s.Require().NoError(err)
	s.Require().True(accepts)

	zero := s.factory.CallUpgradeToAndCall(s.ctx, opts, NewUpgradeToAndCallRequest(s.proxy, s.zero, nil))
	s.Require().ErrorIs(zero, ErrImplementationCannotBeZeroAddress)
	unaware := s.factory.CallUpgradeToAndCall(s.ctx, opts, NewUpgradeToAndCallRequest(s.proxy, s.contract, nil))
	s.Require().ErrorIs(unaware, ErrUnknown)
	stranger := s.factory.CallUpgradeToAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.stranger), NewUpgradeToAndCallRequest(s.proxy, s.implementation, nil))
	s.Require().ErrorIs(stranger, ErrUnknown)
	s.Require().NoError(s.factory.CallUpgradeToAndCall(s.ctx, opts, NewUpgradeToAndCallRequest(s.proxy, s.implementation, nil)))

	s.T().Logf("VerifiableFactory Test06UpgradeGateChecksTargetAndCaller Result")
	s.T().Logf("\tcanUpgradeFrom(%s) on %s: %t", s.implementation, s.implementation, accepts)
	s.T().Logf("\tzero target -> %v", zero)
	s.T().Logf("\ttarget without canUpgradeFrom (%s) -> %v", s.contract, unaware)
	s.T().Logf("\tstranger without ROLE_UPGRADE -> %v", stranger)
}

func (s *VerifiableFactorySuite) Test07RoleHolderUpgradesTheProxy() {
	if s.proxy == nil {
		s.T().Skip("Test03 did not deploy a proxy")
	}

	signed, err := s.factory.UpgradeToAndCall(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUpgradeToAndCallRequest(s.proxy, s.implementation, nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "upgradeToAndCall reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	upgraded, err := erc1967.ExtractUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Contract.Equal(s.proxy))
	s.Require().True(upgraded[0].Implementation.Equal(s.implementation))
	verified, err := s.factory.VerifyContract(s.ctx, nil, NewVerifyContractRequest(s.contract, s.proxy))
	s.Require().NoError(err)
	s.Require().True(verified.Equal(s.implementation))

	s.T().Logf("VerifiableFactory Test07RoleHolderUpgradesTheProxy Result")
	s.T().Logf("\tactor re-pointed %s at %s (tx %s, gas %d); verifyContract still %s", s.proxy, s.implementation, hash, receipt.GasUsed, verified)
}
