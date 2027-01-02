// Package testenv holds per-network settings for the live test suites.
package testenv

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type NetworkType int

const (
	UnknownNetworkType NetworkType = iota
	Mainnet
	Testnet
)

// String returns the lower-case network type name.
func (nt NetworkType) String() string {
	switch nt {
	case Mainnet:
		return "mainnet"
	case Testnet:
		return "testnet"
	default:
		return "unknown"
	}
}

type Network int

const (
	UnknownNetwork Network = iota
	Arbitrum
	Arc
	Avalanche
	Base
	BSC
	Celo
	Ethereum
	HyperEVM
	Monad
	Optimism
	Polygon
	Robinhood
	Unichain
)

// String returns the lower-case network name.
func (n Network) String() string {
	switch n {
	case Arbitrum:
		return "arbitrum"
	case Arc:
		return "arc"
	case Avalanche:
		return "avalanche"
	case Base:
		return "base"
	case BSC:
		return "bsc"
	case Celo:
		return "celo"
	case Ethereum:
		return "ethereum"
	case HyperEVM:
		return "hyperevm"
	case Monad:
		return "monad"
	case Optimism:
		return "optimism"
	case Polygon:
		return "polygon"
	case Robinhood:
		return "robinhood"
	case Unichain:
		return "unichain"
	default:
		return "unknown"
	}
}

type Config struct {
	RPCURL             string
	ActorPrivateKeyHex string

	Constant  ChainConstants
	Addresses AddressBook
}

type ChainConstants struct {
	ChainID             int
	NativeSymbol        string
	NativeDecimals      int
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
}

type AddressBook struct {
	Standard StandardAddressBook
	Protocol ProtocolAddressBook
}

type StandardAddressBook struct {
	Multicall               string
	NicksFactory            string
	WETH                    string
	Permit2                 string
	EntryPointV08           string
	EntryPointV09           string
	Simple7702Account       string
	Simple7702AccountV09    string
	SimpleAccountFactoryV08 string
	ERC5564Announcer        string
	ERC6538Registry         string
	ERC6551Registry         string
}

type ProtocolAddressBook struct {
	Uniswap    UniswapAddressBook
	Chainlink  ChainlinkAddressBook
	Aave       AaveAddressBook
	Lido       LidoAddressBook
	Morpho     MorphoAddressBook
	Merkl      MerklAddressBook
	Ethena     EthenaAddressBook
	RocketPool RocketPoolAddressBook
	EtherFi    EtherFiAddressBook
	BSC        BSCAddressBook
	Polygon    PolygonAddressBook
	Benqi      BenqiAddressBook
	Monad      MonadAddressBook
	Kinetiq    KinetiqAddressBook
	Kelp       KelpAddressBook
	Arbitrum   ArbitrumAddressBook
	Optimism   OptimismAddressBook
	ENS        ENSAddressBook
}

type AaveAddressBook struct {
	SafetyModule AaveSafetyModuleAddressBook
	Umbrella     AaveUmbrellaAddressBook
	SGho         AaveSGhoAddressBook
	GSM          AaveGSMAddressBook
	V3           AaveV3AddressBook
	V3Markets    []AaveV3AddressBook
	V4           []AaveV4AddressBook
}

// AaveSafetyModuleAddressBook holds the AAVE token and its Safety Module staking proxy (stkAAVE).
type AaveSafetyModuleAddressBook struct {
	AAVE       string
	StakedAave string
}

// AaveUmbrellaAddressBook holds the Umbrella core, its rewards controller and batch helper, and two stake tokens: StkWETH over WETH or its StataToken, StkUSDC over the USDC StataToken.
type AaveUmbrellaAddressBook struct {
	Umbrella          string
	RewardsController string
	BatchHelper       string
	StkWETH           string
	StkUSDC           string
}

// AaveSGhoAddressBook holds the GHO token and its sGHO savings vault.
type AaveSGhoAddressBook struct {
	GHO  string
	SGho string
}

// AaveGSMAddressBook holds the GHO Stability Module registry and the GSMs over the USDC and USDT stata tokens.
type AaveGSMAddressBook struct {
	Registry string
	USDC     string
	USDT     string
}

type AaveV3AddressBook struct {
	Market                string
	PoolAddressesProvider string
	Pool                  string
	WrappedTokenGateway   string
	UiPoolDataProvider    string
	Faucet                string
	WrappedNative         string
	DebtAsset             string
}

type AaveV4AddressBook struct {
	Deployment            string
	Hubs                  []AaveV4Hub
	Spokes                []AaveV4Spoke
	TokenizationSpokes    []AaveV4TokenizationSpoke
	LiquidationLogic      string
	NativeTokenGateway    string
	SignatureGateway      string
	GiverPositionManager  string
	TakerPositionManager  string
	ConfigPositionManager string
}

type AaveV4Hub struct {
	Name string
	Hub  string
}

type AaveV4Spoke struct {
	Name   string
	Spoke  string
	Oracle string
}

type AaveV4TokenizationSpoke struct {
	Name              string
	TokenizationSpoke string
}

type LidoAddressBook struct {
	Locator         string
	StETH           string
	WstETH          string
	WithdrawalQueue string
}

type MorphoAddressBook struct {
	Blue                     string
	AdaptiveCurveIRM         string
	ChainlinkOracleV2Factory string
	VaultV2Factory           string
	PublicAllocator          string
	Midnight                 string
	VaultBundlesV1           string
	VaultExitBundlesV1       string
	BlueBundlesV1            string
	MidnightBundlesV2        string
	VaultV2                  string
	BlueMarket               string
	MidnightMarket           string
	MidnightMaturedMarket    string
}

type MerklAddressBook struct {
	Distributor string
}

type EthenaAddressBook struct {
	USDe       string
	StakedUSDe string
	Silo       string
	SwapToken  string
}

type RocketPoolAddressBook struct {
	Storage string
	RETH    string
}

type EtherFiAddressBook struct {
	LiquidityPool      string
	EETH               string
	WeETH              string
	WithdrawRequestNFT string
}

type ArbitrumAddressBook struct {
	NodeInterface string
}

// BSCAddressBook holds the StakeHub system contract, which lists each validator's StakeCredit.
type BSCAddressBook struct {
	StakeHub string
}

// PolygonAddressBook holds the Polygon PoS StakeManager, which lives on Ethereum and lists each validator's ValidatorShare.
type PolygonAddressBook struct {
	StakeManager string
}

// BenqiAddressBook holds the Benqi liquid staking token, whose sAVAX shares redeem for AVAX after a cooldown.
type BenqiAddressBook struct {
	SAVAX string
}

// MonadAddressBook holds the Monad staking precompile, where delegators stake MON with validators by ID.
type MonadAddressBook struct {
	Staking string
}

// KinetiqAddressBook holds the Kinetiq StakingManager, which points to kHYPE, its StakingAccountant and the InstantUnstakePool.
type KinetiqAddressBook struct {
	StakingManager string
}

// KelpAddressBook holds the Kelp rsETH proxies: the deposit pool, withdrawal manager, oracle, config and the token.
type KelpAddressBook struct {
	DepositPool       string
	WithdrawalManager string
	Oracle            string
	Config            string
	RSETH             string
}

type OptimismAddressBook struct {
	GasPriceOracle string
}

type ENSAddressBook struct {
	Registry                       string
	ReverseRegistrar               string
	UniversalResolver              string
	ETHRegistrar                   string
	PermissionedResolver           string
	DefaultReverseRegistrar        string
	ReverseRegistrarAdapter        string
	DefaultReverseRegistrarAdapter string
	L2ReverseRegistrar             string
	ETHRenewerV1                   string
	UnlockedMigrationController    string
	LockedMigrationController      string
	MigrationHelper                string
	VerifiableFactory              string
	UserRegistry                   string
	UserRegistryFactory            string
	PaymentToken                   string
}

type UniswapAddressBook struct {
	V2              UniswapV2AddressBook
	V3              UniswapV3AddressBook
	V4              UniswapV4AddressBook
	UniversalRouter string
	Calibur         string
}

type UniswapV2AddressBook struct {
	Factory string
	Router  string
}

type UniswapV3AddressBook struct {
	Factory string
	Router  string
	Quoter  string
	NFPM    string
}

type UniswapV4AddressBook struct {
	PoolManager             string
	PositionManager         string
	StateView               string
	Quoter                  string
	PoolSwapTest            string
	PoolModifyLiquidityTest string
}

type ChainlinkAddressBook struct {
	LINK  string
	Feeds ChainlinkFeedsAddressBook
	VRF   ChainlinkVRFAddressBook
	CCIP  ChainlinkCCIPAddressBook
}

type ChainlinkFeedsAddressBook struct {
	ETHUSD  string
	BTCUSD  string
	USDCUSD string
	LINKUSD string
	LINKETH string
	// SequencerUptime is the L2 Sequencer Uptime Feed proxy; Chainlink lists mainnets only.
	SequencerUptime string
}

// ChainlinkVRFAddressBook holds the VRF v2.5 coordinator, its direct funding wrapper and the cheapest gas lane key hash.
type ChainlinkVRFAddressBook struct {
	Coordinator string
	Wrapper     string
	KeyHash     string
}

// ChainlinkCCIPAddressBook holds the CCIP 2.0 Router and OnRamp, the chain selector, the token registry, the Router's wrapped native, CCIP-BnM and Circle USDC.
type ChainlinkCCIPAddressBook struct {
	Router             string
	OnRamp             string
	ChainSelector      uint64
	TokenAdminRegistry string
	WrappedNative      string
	BnM                string
	USDC               string
	Sends              []ChainlinkCCIPSend
}

// ChainlinkCCIPSend is one planned live CCIP message from this network; an empty Token sends data only.
type ChainlinkCCIPSend struct {
	Dest       Network
	Token      string
	Acquire    string
	Amount     string
	FeeToken   string
	Data       string
	ToReceiver bool
	ExtraArgs  uint8
	GasLimit   uint32
}

// MustLoad returns n's config on nt with the API key and actor key filled in.
func MustLoad(t *testing.T, nt NetworkType, n Network) *Config {
	t.Helper()

	if nt == UnknownNetworkType || n == UnknownNetwork {
		t.Skip("testenv: no network selected")
	}

	ntm, ok := configs[nt]
	if !ok {
		t.Fatalf("testenv: network type %s not supported", nt)
	}

	cfg, ok := ntm[n]
	if !ok {
		t.Fatalf("testenv: network %s %s not supported", n, nt)
	}

	if strings.Contains(cfg.RPCURL, "%s") {
		cfg.RPCURL = fmt.Sprintf(cfg.RPCURL, apiKey)
	}

	cfg.ActorPrivateKeyHex = actorPrivateKeyHex

	return &cfg
}
