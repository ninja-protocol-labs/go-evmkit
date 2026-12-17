package erc1967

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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC1967Suite struct {
	suite.Suite

	RPCURL                    string
	PrivateKeyHex             string
	NativeSymbol              string
	NativeDecimals            int
	Timeout                   time.Duration
	ReceiptPollInterval       time.Duration
	ReceiptTimeout            time.Duration
	LimitBuffer               uint64
	ImplementationByteCode    string
	ERC1967ProxyByteCode      string
	UpgradeableBeaconByteCode string
	BeaconProxyByteCode       string
	TransparentProxyByteCode  string

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	signer   core.Signer
	from     *types.Address
	erc1967  *ERC1967
	deployer *deploy.CreateDeployer

	implementationA  *types.Address
	implementationB  *types.Address
	uupsProxy        *types.Address
	beacon           *types.Address
	beaconProxy      *types.Address
	transparentProxy *types.Address
	receipts         map[string]*core.Receipt

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestERC1967Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)

	suite.Run(t, &ERC1967Suite{
		RPCURL:                    c.RPCURL,
		PrivateKeyHex:             c.ActorPrivateKeyHex,
		NativeSymbol:              c.Constant.NativeSymbol,
		NativeDecimals:            c.Constant.NativeDecimals,
		Timeout:                   10 * time.Minute,
		ReceiptPollInterval:       c.Constant.ReceiptPollInterval,
		ReceiptTimeout:            c.Constant.ReceiptTimeout,
		LimitBuffer:               130,
		ImplementationByteCode:    testenv.UUPSUpgradeableMockByteCodeHex,
		ERC1967ProxyByteCode:      testenv.ERC1967ProxyByteCodeHex,
		UpgradeableBeaconByteCode: testenv.UpgradeableBeaconByteCodeHex,
		BeaconProxyByteCode:       testenv.BeaconProxyByteCodeHex,
		TransparentProxyByteCode:  testenv.TransparentUpgradeableProxyByteCodeHex,
	})
}

func (s *ERC1967Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc1967 = New(s.client)
	s.deployer = deploy.NewCreateDeployer(s.client)
	s.receipts = make(map[string]*core.Receipt)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	key, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer = key
	s.from = core.PubkeyToAddress(key.PublicKey())

	for _, version := range []int64{1, 2} {
		code, err := encoding.Hex.Decode(s.ImplementationByteCode)
		s.Require().NoError(err)
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
		deployTx, err := s.deployer.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreateRequest(deploy.NewContractDeployment(code, abi.NewTypes(abi.Uint256), []any{big.NewInt(version)})))
		s.Require().NoError(err)
		hash, err := deployTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, deployTx.MaxFee())
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "implementation v%d deploy reverted", version)
		s.Require().NotNil(receipt.ContractAddress)
		if version == 1 {
			s.implementationA = receipt.ContractAddress
		} else {
			s.implementationB = receipt.ContractAddress
		}
		s.T().Logf("SetupSuite: UUPS implementation v%d %s (tx %s)", version, receipt.ContractAddress, hash)
	}

	for _, name := range []string{"uupsProxy", "beacon", "beaconProxy", "transparentProxy"} {
		var hexCode string
		var constructor abi.Types
		var args []any
		switch name {
		case "uupsProxy":
			hexCode, constructor, args = s.ERC1967ProxyByteCode, abi.NewTypes(abi.Address, abi.Bytes), []any{s.implementationA, []byte{}}
		case "beacon":
			hexCode, constructor, args = s.UpgradeableBeaconByteCode, abi.NewTypes(abi.Address, abi.Address), []any{s.implementationA, s.from}
		case "beaconProxy":
			hexCode, constructor, args = s.BeaconProxyByteCode, abi.NewTypes(abi.Address, abi.Bytes), []any{s.beacon, []byte{}}
		case "transparentProxy":
			hexCode, constructor, args = s.TransparentProxyByteCode, abi.NewTypes(abi.Address, abi.Address, abi.Bytes), []any{s.implementationA, s.from, []byte{}}
		}
		code, err := encoding.Hex.Decode(hexCode)
		s.Require().NoError(err)
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
		tmpl.WithGasLimitBuffer(s.LimitBuffer)
		deployTx, err := s.deployer.Deploy(s.ctx, bind.NewTransactOptions(s.signer, tmpl), deploy.NewCreateRequest(deploy.NewContractDeployment(code, constructor, args)))
		s.Require().NoError(err)
		hash, err := deployTx.Hash()
		s.Require().NoError(err)
		s.totalFee.Add(s.totalFee, deployTx.MaxFee())
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "%s deploy reverted", name)
		s.Require().NotNil(receipt.ContractAddress)
		s.receipts[name] = receipt
		switch name {
		case "uupsProxy":
			s.uupsProxy = receipt.ContractAddress
		case "beacon":
			s.beacon = receipt.ContractAddress
		case "beaconProxy":
			s.beaconProxy = receipt.ContractAddress
		case "transparentProxy":
			s.transparentProxy = receipt.ContractAddress
		}
		s.T().Logf("SetupSuite: %s %s (tx %s, block %d)", name, receipt.ContractAddress, hash, receipt.BlockNumber)
	}

	last := s.receipts["transparentProxy"].BlockNumber
	deadline := time.Now().Add(30 * time.Second)
	for {
		var headHex string
		err := s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &headHex))
		if err == nil {
			head, decodeErr := encoding.Hex.DecodeUint64(headHex)
			if decodeErr == nil && head >= last {
				break
			}
		}
		s.Require().False(time.Now().After(deadline), "RPC head did not reach block %d", last)
		time.Sleep(s.ReceiptPollInterval)
	}
}

func (s *ERC1967Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC1967Suite total fee spent (upper bound): %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC1967Suite) Test01ImplementationReportsImplementationSlot() {
	uuid, err := s.erc1967.ProxiableUUID(s.ctx, nil, NewProxiableUUIDRequest(s.implementationA))
	s.Require().NoError(err)
	s.Require().Equal(ImplementationSlot[:], uuid.Bytes())

	s.T().Logf("ERC1967 Test01ImplementationReportsImplementationSlot Result")
	s.T().Logf("\timplementation %s proxiableUUID() = %s", s.implementationA, uuid)
}

func (s *ERC1967Suite) Test02UUPSProxySlotsAtDeploy() {
	receipt := s.receipts["uupsProxy"]
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	implementation, err := s.erc1967.GetImplementation(s.ctx, atDeploy, NewGetImplementationRequest(s.uupsProxy))
	s.Require().NoError(err)
	s.Require().True(implementation.Equal(s.implementationA))
	admin, err := s.erc1967.GetAdmin(s.ctx, atDeploy, NewGetAdminRequest(s.uupsProxy))
	s.Require().NoError(err)
	s.Require().Nil(admin)
	beacon, err := s.erc1967.GetBeacon(s.ctx, atDeploy, NewGetBeaconRequest(s.uupsProxy))
	s.Require().NoError(err)
	s.Require().Nil(beacon)

	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	data, err := bind.Call(s.ctx, s.client, atDeploy, s.uupsProxy, versionFn.SelectorBytes())
	s.Require().NoError(err)
	version, err := versionFn.DecodeSingleReturn[*big.Int](data)
	s.Require().NoError(err)
	s.Require().Equal(int64(1), version.Int64())

	upgraded, err := ExtractUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Contract.Equal(s.uupsProxy))
	s.Require().True(upgraded[0].Implementation.Equal(s.implementationA))

	s.T().Logf("ERC1967 Test02UUPSProxySlotsAtDeploy Result")
	s.T().Logf("\tproxy %s at block %d: implementation %s, admin %v, beacon %v, version() %s", s.uupsProxy, receipt.BlockNumber, implementation, admin, beacon, version)
}

func (s *ERC1967Suite) Test03UUPSProxyRefusesProxiableUUID() {
	uuid, err := s.erc1967.ProxiableUUID(s.ctx, nil, NewProxiableUUIDRequest(s.uupsProxy))
	s.Require().ErrorIs(err, ErrNotImplementedERC1822)
	s.Require().ErrorIs(err, ErrUUPSUnauthorizedCallContext)
	s.Require().Nil(uuid)

	s.T().Logf("ERC1967 Test03UUPSProxyRefusesProxiableUUID Result")
	s.T().Logf("\tproxy %s: %v", s.uupsProxy, err)
}

func (s *ERC1967Suite) Test04BeaconProxySlotsAtDeploy() {
	receipt := s.receipts["beaconProxy"]
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	beacon, err := s.erc1967.GetBeacon(s.ctx, atDeploy, NewGetBeaconRequest(s.beaconProxy))
	s.Require().NoError(err)
	s.Require().True(beacon.Equal(s.beacon))
	implementation, err := s.erc1967.GetImplementation(s.ctx, atDeploy, NewGetImplementationRequest(s.beaconProxy))
	s.Require().NoError(err)
	s.Require().Nil(implementation)
	resolved, err := s.erc1967.BeaconImplementation(s.ctx, atDeploy, NewBeaconImplementationRequest(beacon))
	s.Require().NoError(err)
	s.Require().True(resolved.Equal(s.implementationA))

	beaconUpgraded, err := ExtractBeaconUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(beaconUpgraded, 1)
	s.Require().True(beaconUpgraded[0].Contract.Equal(s.beaconProxy))
	s.Require().True(beaconUpgraded[0].Beacon.Equal(s.beacon))

	beaconDeployed, err := ExtractUpgraded(s.receipts["beacon"].Logs)
	s.Require().NoError(err)
	s.Require().Len(beaconDeployed, 1)
	s.Require().True(beaconDeployed[0].Contract.Equal(s.beacon))
	s.Require().True(beaconDeployed[0].Implementation.Equal(s.implementationA))

	s.T().Logf("ERC1967 Test04BeaconProxySlotsAtDeploy Result")
	s.T().Logf("\tbeacon proxy %s at block %d: beacon %s -> implementation %s, own implementation slot %v", s.beaconProxy, receipt.BlockNumber, beacon, resolved, implementation)
}

func (s *ERC1967Suite) Test05TransparentProxyAdmin() {
	receipt := s.receipts["transparentProxy"]
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	admin, err := s.erc1967.GetAdmin(s.ctx, atDeploy, NewGetAdminRequest(s.transparentProxy))
	s.Require().NoError(err)
	s.Require().NotNil(admin)
	s.Require().False(admin.Equal(s.from), "the admin slot holds the ProxyAdmin contract, not its owner")
	implementation, err := s.erc1967.GetImplementation(s.ctx, atDeploy, NewGetImplementationRequest(s.transparentProxy))
	s.Require().NoError(err)
	s.Require().True(implementation.Equal(s.implementationA))

	ownerFn := abi.NewFunction("owner", nil, abi.NewTypes(abi.Address))
	data, err := bind.Call(s.ctx, s.client, atDeploy, admin, ownerFn.SelectorBytes())
	s.Require().NoError(err)
	owner, err := ownerFn.DecodeSingleReturn[*types.Address](data)
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))

	changed, err := ExtractAdminChanged(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changed, 1)
	s.Require().True(changed[0].Contract.Equal(s.transparentProxy))
	s.Require().True(changed[0].PreviousAdmin.IsZero())
	s.Require().True(changed[0].NewAdmin.Equal(admin))

	s.T().Logf("ERC1967 Test05TransparentProxyAdmin Result")
	s.T().Logf("\ttransparent proxy %s: admin slot %s (ProxyAdmin owned by %s), implementation %s", s.transparentProxy, admin, owner, implementation)
}

func (s *ERC1967Suite) Test06UpgradeUUPSProxy() {
	req := NewUpgradeToAndCallRequest(s.uupsProxy, s.implementationB, nil)
	s.Require().NoError(s.erc1967.CallUpgradeToAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), req))
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.erc1967.UpgradeToAndCall(s.ctx, bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "upgradeToAndCall reverted")

	upgraded, err := ExtractUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Contract.Equal(s.uupsProxy))
	s.Require().True(upgraded[0].Implementation.Equal(s.implementationB))

	before, err := s.erc1967.GetImplementation(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewGetImplementationRequest(s.uupsProxy))
	s.Require().NoError(err)
	after, err := s.erc1967.GetImplementation(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetImplementationRequest(s.uupsProxy))
	s.Require().NoError(err)
	s.Require().True(before.Equal(s.implementationA))
	s.Require().True(after.Equal(s.implementationB))

	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	beforeData, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), s.uupsProxy, versionFn.SelectorBytes())
	s.Require().NoError(err)
	versionBefore, err := versionFn.DecodeSingleReturn[*big.Int](beforeData)
	s.Require().NoError(err)
	afterData, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.uupsProxy, versionFn.SelectorBytes())
	s.Require().NoError(err)
	versionAfter, err := versionFn.DecodeSingleReturn[*big.Int](afterData)
	s.Require().NoError(err)
	s.Require().Equal(int64(1), versionBefore.Int64())
	s.Require().Equal(int64(2), versionAfter.Int64(), "calls through the proxy must reach the new implementation")

	s.T().Logf("ERC1967 Test06UpgradeUUPSProxy Result")
	s.T().Logf("\tproxy %s upgraded in tx %s (block %d): %s -> %s, version() %s -> %s", s.uupsProxy, hash, receipt.BlockNumber, before, after, versionBefore, versionAfter)
}

func (s *ERC1967Suite) Test07UpgradeBeacon() {
	req := NewUpgradeBeaconRequest(s.beacon, s.implementationB)
	s.Require().NoError(s.erc1967.CallUpgradeBeacon(s.ctx, bind.NewCallOptions().WithFrom(s.from), req))
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.erc1967.UpgradeBeacon(s.ctx, bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "beacon upgradeTo reverted")

	upgraded, err := ExtractUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Contract.Equal(s.beacon))
	s.Require().True(upgraded[0].Implementation.Equal(s.implementationB))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	resolved, err := s.erc1967.BeaconImplementation(s.ctx, atBlock, NewBeaconImplementationRequest(s.beacon))
	s.Require().NoError(err)
	s.Require().True(resolved.Equal(s.implementationB))
	beacon, err := s.erc1967.GetBeacon(s.ctx, atBlock, NewGetBeaconRequest(s.beaconProxy))
	s.Require().NoError(err)
	s.Require().True(beacon.Equal(s.beacon), "upgrading the beacon leaves the proxy's beacon slot alone")

	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	beforeData, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), s.beaconProxy, versionFn.SelectorBytes())
	s.Require().NoError(err)
	versionBefore, err := versionFn.DecodeSingleReturn[*big.Int](beforeData)
	s.Require().NoError(err)
	afterData, err := bind.Call(s.ctx, s.client, atBlock, s.beaconProxy, versionFn.SelectorBytes())
	s.Require().NoError(err)
	versionAfter, err := versionFn.DecodeSingleReturn[*big.Int](afterData)
	s.Require().NoError(err)
	s.Require().Equal(int64(1), versionBefore.Int64())
	s.Require().Equal(int64(2), versionAfter.Int64(), "every beacon proxy follows the beacon's new implementation")

	s.T().Logf("ERC1967 Test07UpgradeBeacon Result")
	s.T().Logf("\tbeacon %s upgraded in tx %s: implementation now %s, beacon proxy %s still points at %s, version() %s -> %s", s.beacon, hash, resolved, s.beaconProxy, beacon, versionBefore, versionAfter)
}

func (s *ERC1967Suite) Test08NonOwnerBeaconUpgradeIsMapped() {
	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerAddr := core.PubkeyToAddress(stranger.PublicKey())
	mapped := s.erc1967.CallUpgradeBeacon(s.ctx, bind.NewCallOptions().WithFrom(strangerAddr), NewUpgradeBeaconRequest(s.beacon, s.implementationB))
	s.Require().ErrorIs(mapped, ErrOwnableUnauthorizedAccount)

	s.T().Logf("ERC1967 Test08NonOwnerBeaconUpgradeIsMapped Result")
	s.T().Logf("\t%s calling upgradeTo on beacon %s: %v", strangerAddr, s.beacon, mapped)
}

func (s *ERC1967Suite) Test09UUPSUpgradeToNonUUPSIsMapped() {
	mapped := s.erc1967.CallUpgradeToAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewUpgradeToAndCallRequest(s.uupsProxy, s.beacon, nil))
	s.Require().ErrorIs(mapped, ErrInvalidImplementation)

	s.T().Logf("ERC1967 Test09UUPSUpgradeToNonUUPSIsMapped Result")
	s.T().Logf("\tupgradeToAndCall(beacon %s) on proxy %s: %v", s.beacon, s.uupsProxy, mapped)
}

func (s *ERC1967Suite) Test10NonProxyAddresses() {
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	eoa := core.PubkeyToAddress(key.PublicKey())

	implementation, err := s.erc1967.GetImplementation(s.ctx, nil, NewGetImplementationRequest(eoa))
	s.Require().NoError(err)
	s.Require().Nil(implementation)
	admin, err := s.erc1967.GetAdmin(s.ctx, nil, NewGetAdminRequest(s.implementationA))
	s.Require().NoError(err)
	s.Require().Nil(admin)

	_, beaconErr := s.erc1967.BeaconImplementation(s.ctx, nil, NewBeaconImplementationRequest(eoa))
	s.Require().ErrorIs(beaconErr, ErrNotBeacon)
	_, uuidErr := s.erc1967.ProxiableUUID(s.ctx, nil, NewProxiableUUIDRequest(s.beacon))
	s.Require().ErrorIs(uuidErr, ErrNotImplementedERC1822)

	s.T().Logf("ERC1967 Test10NonProxyAddresses Result")
	s.T().Logf("\tEOA %s: implementation %v; implementation contract admin slot %v", eoa, implementation, admin)
	s.T().Logf("\tbeacon on EOA: %v", beaconErr)
	s.T().Logf("\tproxiableUUID on beacon: %v", uuidErr)
}

func (s *ERC1967Suite) Test11UpgradeTransparentProxyThroughProxyAdmin() {
	admin, err := s.erc1967.GetAdmin(s.ctx, nil, NewGetAdminRequest(s.transparentProxy))
	s.Require().NoError(err)
	s.Require().NotNil(admin)
	req := NewProxyAdminUpgradeAndCallRequest(admin, s.transparentProxy, s.implementationB, nil)

	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	strangerErr := s.erc1967.CallProxyAdminUpgradeAndCall(s.ctx, bind.NewCallOptions().WithFrom(core.PubkeyToAddress(stranger.PublicKey())), req)
	s.Require().ErrorIs(strangerErr, ErrOwnableUnauthorizedAccount)
	s.Require().NoError(s.erc1967.CallProxyAdminUpgradeAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), req))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	sentTx, err := s.erc1967.ProxyAdminUpgradeAndCall(s.ctx, bind.NewTransactOptions(s.signer, tmpl), req)
	s.Require().NoError(err)
	hash, err := sentTx.Hash()
	s.Require().NoError(err)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, sentTx.MaxFee())
	s.mu.Unlock()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "ProxyAdmin upgradeAndCall reverted")

	upgraded, err := ExtractUpgraded(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(upgraded, 1)
	s.Require().True(upgraded[0].Contract.Equal(s.transparentProxy))
	s.Require().True(upgraded[0].Implementation.Equal(s.implementationB))
	after, err := s.erc1967.GetImplementation(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewGetImplementationRequest(s.transparentProxy))
	s.Require().NoError(err)
	s.Require().True(after.Equal(s.implementationB))

	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	versionData, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), s.transparentProxy, versionFn.SelectorBytes())
	s.Require().NoError(err)
	version, err := versionFn.DecodeSingleReturn[*big.Int](versionData)
	s.Require().NoError(err)
	s.Require().Equal(int64(2), version.Int64())

	s.T().Logf("ERC1967 Test11UpgradeTransparentProxyThroughProxyAdmin Result")
	s.T().Logf("\tstranger through ProxyAdmin %s: %v", admin, strangerErr)
	s.T().Logf("\towner %s upgraded transparent proxy %s via ProxyAdmin %s in tx %s: implementation now %s", s.from, s.transparentProxy, admin, hash, after)
}

func (s *ERC1967Suite) Test12UpgradeInterfaceVersion() {
	admin, err := s.erc1967.GetAdmin(s.ctx, nil, NewGetAdminRequest(s.transparentProxy))
	s.Require().NoError(err)

	implementationVersion, err := s.erc1967.UpgradeInterfaceVersion(s.ctx, nil, NewUpgradeInterfaceVersionRequest(s.implementationA))
	s.Require().NoError(err)
	s.Require().Equal("5.0.0", implementationVersion)
	adminVersion, err := s.erc1967.UpgradeInterfaceVersion(s.ctx, nil, NewUpgradeInterfaceVersionRequest(admin))
	s.Require().NoError(err)
	s.Require().Equal("5.0.0", adminVersion)
	_, beaconErr := s.erc1967.UpgradeInterfaceVersion(s.ctx, nil, NewUpgradeInterfaceVersionRequest(s.beacon))
	s.Require().ErrorIs(beaconErr, ErrUnknown)

	s.T().Logf("ERC1967 Test12UpgradeInterfaceVersion Result")
	s.T().Logf("\tUUPS implementation %s: %q, ProxyAdmin %s: %q, beacon %s: %v", s.implementationA, implementationVersion, admin, adminVersion, s.beacon, beaconErr)
}

func (s *ERC1967Suite) Test13UpgradeDataRunsOnNewImplementation() {
	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	s.Require().NoError(s.erc1967.CallUpgradeToAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewUpgradeToAndCallRequest(s.uupsProxy, s.implementationA, versionFn.SelectorBytes())))

	err := s.erc1967.CallUpgradeToAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewUpgradeToAndCallRequest(s.uupsProxy, s.implementationA, EncodeProxiableUUID()))
	s.Require().ErrorIs(err, ErrUUPSUnauthorizedCallContext, "the data is delegatecalled on the new implementation, where proxiableUUID refuses to run")

	s.T().Logf("ERC1967 Test13UpgradeDataRunsOnNewImplementation Result")
	s.T().Logf("\tupgradeToAndCall(%s, version()) on %s: ok", s.implementationA, s.uupsProxy)
	s.T().Logf("\tupgradeToAndCall(%s, proxiableUUID()) on %s: %v", s.implementationA, s.uupsProxy, err)
}

func (s *ERC1967Suite) Test14ValueWithoutDataIsNonPayable() {
	err := s.erc1967.CallUpgradeToAndCall(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithValue(big.NewInt(1)), NewUpgradeToAndCallRequest(s.uupsProxy, s.implementationA, nil))
	s.Require().ErrorIs(err, ErrNonPayable)

	s.T().Logf("ERC1967 Test14ValueWithoutDataIsNonPayable Result")
	s.T().Logf("\tupgradeToAndCall with 1 wei and no data on %s: %v", s.uupsProxy, err)
}

func (s *ERC1967Suite) Test15ProxyAdminCannotReachImplementation() {
	admin, err := s.erc1967.GetAdmin(s.ctx, nil, NewGetAdminRequest(s.transparentProxy))
	s.Require().NoError(err)
	versionFn := abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))

	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(admin), s.transparentProxy, versionFn.SelectorBytes())
	s.Require().Error(err)
	mapped := MapRevertError(err)
	s.Require().ErrorIs(mapped, ErrProxyDeniedAdminAccess)

	s.T().Logf("ERC1967 Test15ProxyAdminCannotReachImplementation Result")
	s.T().Logf("\tversion() from ProxyAdmin %s on transparent proxy %s: %v", admin, s.transparentProxy, mapped)
}
