package testenv

import "time"

const (
	apiKey             string = ""
	actorPrivateKeyHex string = ""
)

// configs holds public per-network values; a %s in RPCURL is replaced with apiKey.
var configs = map[NetworkType]map[Network]Config{
	Mainnet: {
		Arbitrum: {
			RPCURL: "https://arb-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             42161,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x82aF49447D8a07e3bd95BD0d56f35241523fBab1",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0xf1D7CC64Fb4452F05c498126312eBE29f30Fbcf9",
							Router:  "0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x1F98431c8aD98523631AE4a59f267346ea31F984",
							Router:  "0x68b3465833fb72A70ecDF485E0e4C7bD8665Fc45",
							Quoter:  "0x61fFE014bA17989E743c5F6cB21bF9697530B21e",
							NFPM:    "0xC36442b4a4522E871399CD717aBDD847Ab11FE88",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x360E68faCcca8cA495c1B759Fd9EEe466db9FB32",
							PositionManager:         "0xd88F38F930b7952f2DB2432Cb002E7abbF3dD869",
							StateView:               "0x76Fd297e2D437cd7f76d50F01AfE6160f86e9990",
							Quoter:                  "0x8928074CA1b241D8Ec02815881c1Af11E8bC5219",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0x2d01411773c8C24805306E89A41F7855C3c4Fe65",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xf97f4df75117a78c1A5a0DBb814Af92458539FB4",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x639Fe6ab55C921f74e7fac1ee960C0B6293ba612",
							BTCUSD:          "0x6ce185860a4963106506C203335A2910413708e9",
							USDCUSD:         "0x50834F3163758fcC1Df9973b6e91f0F0F0434aD3",
							LINKUSD:         "0x86E53CF1B870786351Da77A57575e79CB55812CB",
							LINKETH:         "0xb7c8Fb1dB45007F98A68Da0588e1AA524C317f27",
							SequencerUptime: "0xFdB631F5EE196F0ed6FAa767959853A9F217697D",
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x3C0Ca683b403E37668AE3DC4FB62F4B29B6f7a3e",
							Wrapper:     "0x14632CD5c12eC5875D41350B55e825c54406BaaB",
							KeyHash:     "0x9e9e46732b32662b9adc6f3abdf6c5e926a666d174a4d6b8e39c4cca76a38897",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x141fa059441E0ca23ce184B6A78bafD2A517DdE8",
							OnRamp:             "0x7B73923E101950eFe098C2Eca74C8320b2813f48",
							ChainSelector:      4949039107694359620,
							TokenAdminRegistry: "0x39AE1032cF4B334a1Ed41cdD0833bdD7c7E7751E",
							WrappedNative:      "0x82aF49447D8a07e3bd95BD0d56f35241523fBab1",
							BnM:                "", // Not supported
							USDC:               "0xaf88d065e77c8cC2239327C5EDb3A432268e5831",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0xaf88d065e77c8cC2239327C5EDb3A432268e5831", Amount: "1000000", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "0x2Be58aD215AA8552CB5BD038a88d0dE39d2427BB",
							USDC:     "0x1aEe7A618B0CC687cCED9aB796e464062f1508CA",
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Arbitrum",
							PoolAddressesProvider: "0xa97684ead0e402dC232d5A977953DF7ECBaB3CDb",
							Pool:                  "0x794a61358D6845594F94dc1DB02A252b5b4814aD",
							WrappedTokenGateway:   "0x5283BEcEd7ADF6D003225C13896E536f2D4264FF",
							UiPoolDataProvider:    "0x91E04cf78e53aEBe609e8a7f2003e7EECD743F2B",
							Faucet:                "", // Not supported
							WrappedNative:         "0x82aF49447D8a07e3bd95BD0d56f35241523fBab1",
							DebtAsset:             "0xaf88d065e77c8cC2239327C5EDb3A432268e5831",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "0x0000000000D8e504002cC26E3Ec46D81971C1664",
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Arc: {
			RPCURL: "https://arc-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             5042,
				NativeSymbol:        "USDC",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "", // Not supported
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x89e5DB8B5aA49aA85AC63f691524311AEB649eba",
							Router:  "0x1f7d7550B1b028f7571E69A784071F0205FD2EfA",
						},
						V3: UniswapV3AddressBook{
							Factory: "0xf0db7b58379503491d857dB50AC9ece64c653918",
							Router:  "0x53BF6B0684Ec7eF91e1387Da3D1a1769bC5A6F77",
							Quoter:  "0x7DfD4F31be6814D2906BDE155c3e1B146EAc1468",
							NFPM:    "0x39654A85A4C05127f5Fd6ED22CAeC077A0fB1377",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x8366a39CC670B4001A1121B8F6A443A643e40951",
							PositionManager:         "0x6049c9a0e26405C0985f9E3685C87d0aE917f82B",
							StateView:               "0xF3334192D15450CdD385c8B70e03f9A6bD9E673b",
							Quoter:                  "0x8Dc178eFB8111BB0973Dd9d722ebeFF267c98F94",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0x8702463e73f74d0b6765aBceb314Ef07aCb92650",
						Calibur:         "", // Not verified
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x76a443768a5e3b8d1aed0105fc250877841deb40",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x50FCDD99D6762D1C170DC6A9111db944AEE6D364",
							BTCUSD:          "0xa109B535C70C8Be9995be64Bb6751AcDB27e03De",
							USDCUSD:         "0x84EA90AC252Dc437031461836DB5164219147905",
							LINKUSD:         "0xD37600AB06758356F0f5eE607299204785bF8c3a",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0xB79791184973589c38e114D43Eb8E4588C283A18",
							OnRamp:             "0x7690d0F529E32A1be9FA46095221B9EF99D2224D",
							ChainSelector:      6370580034781731079,
							TokenAdminRegistry: "0x51e2A24742Db77604B881d6781Ee16B5b8fcBE29",
							WrappedNative:      "0x8DFa585699CB46ca2a5fA649700f09839B4b8743",
							BnM:                "", // Not supported
							USDC:               "", // Not supported
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Data: "go-evmkit ccip", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4: []AaveV4AddressBook{
							{
								Deployment: "AaveV4Arc",
								Hubs: []AaveV4Hub{
									{Name: "CORE_HUB", Hub: "0x17288dfc86205301064577b98B02b81017e6F79C"},
								},
								Spokes: []AaveV4Spoke{
									{Name: "MAIN_SPOKE", Spoke: "0xB843bdC3a87A05E77E07Df9FE48928b3A34b134d", Oracle: "0x6ffE98F3422041236c19923EDB949F18A69e8A09"},
									{Name: "FOREX_SPOKE", Spoke: "0x4164EBCAF74670aa74C8D4F59de6157c0780F1bB", Oracle: "0x2abd2B5C30D649273B3b762b0E1758BaC8F87cFE"},
									{Name: "USDC_MAPLE_ESPOKE", Spoke: "0x18Dde098d25722C14e09842a6Fa7db6aAFC395a2", Oracle: "0x1Dd77518EC8A68E91C0656660d7972e301Fc00A4"},
								},
								TokenizationSpokes: []AaveV4TokenizationSpoke{
									{Name: "CORE_USDC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x42EAB64310E1D1c66b4d8aF7C9C4ce253885eB83"},
									{Name: "CORE_EURC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x5A10b1533C0f1f181DC8a428BF5Eb58B08fc8d2c"},
									{Name: "CORE_cirBTC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x83D364DbAf4e7018E0b87dB3FaB3d1d8535a6F13"},
									{Name: "CORE_WETH_TOKENIZATION_SPOKE", TokenizationSpoke: "0xe8B890fea6e1E3915A337eD3136487F2f4f7e59D"},
								},
								LiquidationLogic:      "0x818E84198224535FAeaEc1b583d3Ff6b812A5AF3",
								NativeTokenGateway:    "", // Not supported
								SignatureGateway:      "0x0d36A4a21119BBBDe559d59002254171D976289f",
								GiverPositionManager:  "0x01Da80Eef3004ebbF90b7637B1De7fF30fBc7cf1",
								TakerPositionManager:  "0xe9fae1C386c6f45B1fb3C3Ef01aDE424DAd4bCcF",
								ConfigPositionManager: "0xa5Aa65Ae1c830d2ae10853CeEa42AE653adB3312",
							},
						},
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Avalanche: {
			RPCURL: "https://avax-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             43114,
				NativeSymbol:        "AVAX",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x9e5A52f57b3038F1B8EeE45F28b3C1967e22799C",
							Router:  "0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x740b1c1de25031C31FF4fC9A62f554A55cdC1baD",
							Router:  "0xbb00FF08d01D300023C629E8fFfFcb65A5a578cE",
							Quoter:  "0xbe0F5544EC67e9B3b2D979aaA43f18Fd87E6257F",
							NFPM:    "0x655C406EBFa14EE2006250925e54ec43AD184f8B",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x06380C0e0912312B5150364B9DC4542BA0DbBc85",
							PositionManager:         "0xB74b1F14d2754AcfcbBe1a221023a5cf50Ab8ACD",
							StateView:               "0xc3c9e198C735a4b97e3e683f391cCBDD60B69286",
							Quoter:                  "0xf27e532878B622d6b916F524E8711880107D4eF0",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0x661E93cca42AfacB172121EF892830cA3b70F08d",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x5947BB275c521040051D82396192181b413227A3",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x976B3D034E162d8bD72D6b9C989d545b839003b0",
							BTCUSD:          "0x2779D32d5166BAaa2B2b658333bA7e6Ec0C65743",
							USDCUSD:         "0xF096872672F44d6EBA71458D74fe67F9a77a23B9",
							LINKUSD:         "0x49ccd9ca821EfEab2b98c60dC60F518E765EDe9a",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0xE40895D055bccd2053dD0638C9695E326152b1A4",
							Wrapper:     "0x62Fb87c10A917580cA99AB9a86E213Eb98aa820C",
							KeyHash:     "0xea7f56be19583eeb8255aa79f16d8bd8a64cedf68e42fefee1c9ac5372b1a102",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0xF4c7E640EdA248ef95972845a62bdC74237805dB",
							OnRamp:             "0xa556c22b7F73A15963813a9a0fDBA50f44fe5cf9",
							ChainSelector:      6433500567565415381,
							TokenAdminRegistry: "0xc8df5D618c6a59Cc6A311E96a39450381001464F",
							WrappedNative:      "0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7",
							BnM:                "", // Not supported
							USDC:               "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E", Amount: "1000000", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Avalanche",
							PoolAddressesProvider: "0xa97684ead0e402dC232d5A977953DF7ECBaB3CDb",
							Pool:                  "0x794a61358D6845594F94dc1DB02A252b5b4814aD",
							WrappedTokenGateway:   "0x2825cE5921538d17cc15Ae00a8B24fF759C6CDaE",
							UiPoolDataProvider:    "0xFBa4Df643205c5400BC3e05a1E67E0dFaEeeb41F",
							Faucet:                "", // Not supported
							WrappedNative:         "0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7",
							DebtAsset:             "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E",
						},
						V3Markets: nil, // Not supported
						V4: []AaveV4AddressBook{
							{
								Deployment: "AaveV4Avalanche",
								Hubs: []AaveV4Hub{
									{Name: "CORE_HUB", Hub: "0xd07369fAE4A5BB13c9Ce446B052c7867B1AbDf6e"},
								},
								Spokes: []AaveV4Spoke{
									{Name: "MAIN_SPOKE", Spoke: "0x435272CefF93a1E657E8ABfdf0A13e95900A3a56", Oracle: "0x84B50B131a82dA689C0205C00d603c1c92A5f8a4"},
									{Name: "FOREX_SPOKE", Spoke: "0x6a37776B5E026dBdF043b4F933c323C84DD1B514", Oracle: "0xECA623E8c923A103Eef75cd127Cc8Bf8fF886cf5"},
									{Name: "AVAX_CORRELATED_SPOKE", Spoke: "0x3b517594277c67307CF2d7CBE6FE1D4399B68c41", Oracle: "0xB2216B2B2DC77e027AfEaaAf965E323012757fA0"},
									{Name: "ETHENA_ECOSYSTEM_SPOKE", Spoke: "0xaf22446124e566e54845f65b722E4dCbf12b650A", Oracle: "0xc918CC59E268000e93F63c5AFff3E3ceF98C6E97"},
								},
								TokenizationSpokes: []AaveV4TokenizationSpoke{
									{Name: "CORE_WAVAX_TOKENIZATION_SPOKE", TokenizationSpoke: "0x1604D602f8A05CBA2d8Ff5d14DE4C3498f15B6B4"},
									{Name: "CORE_BTCb_TOKENIZATION_SPOKE", TokenizationSpoke: "0x7cd3Ccc737f442050a861EC6b00768AE96B2F58E"},
									{Name: "CORE_USDC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x01D7f7B7CE2123192fECC20bd1caF3e4d9e4C10D"},
									{Name: "CORE_USDt_TOKENIZATION_SPOKE", TokenizationSpoke: "0x2E4BA06fF97E10D09FA4F5a270e97301eae729A9"},
									{Name: "CORE_WETHe_TOKENIZATION_SPOKE", TokenizationSpoke: "0xF5c849468318c8D5670020fdb96ae135FED37070"},
									{Name: "CORE_EURC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x7b538a1840EAf2Ed92EEB67eE744AE627335e201"},
									{Name: "CORE_sAVAX_TOKENIZATION_SPOKE", TokenizationSpoke: "0x6c27A7435040B7cC512319d5690BeEF234dfE76e"},
									{Name: "CORE_USAT_TOKENIZATION_SPOKE", TokenizationSpoke: "0x653F2541E7d51a846e92fA6F7866bA92e465a379"},
								},
								LiquidationLogic:      "0x88dF535473C5adf1f57789734A05E555F7Deb8DB",
								NativeTokenGateway:    "0xE4C7183A5f22c365140F41d733d8A8baD5A1a6bA",
								SignatureGateway:      "0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F",
								GiverPositionManager:  "0x50c4C40aB6BaE46B372a251BEacE388439aa96b4",
								TakerPositionManager:  "0x5A5A711560eb9293Ef6F4bc33CD8589b4A603D10",
								ConfigPositionManager: "0x50BE00C5EbF6CC230B8970f4205Cd0B5A70EaEB1",
							},
						},
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE",
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Base: {
			RPCURL: "https://base-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             8453,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x4200000000000000000000000000000000000006",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x8909Dc15e40173Ff4699343b6eB8132c65e18eC6",
							Router:  "0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x33128a8fC17869897dcE68Ed026d694621f6FDfD",
							Router:  "0x2626664c2603336E57B271c5C0b26F421741e481",
							Quoter:  "0x3d4e44Eb1374240CE5F1B871ab261CD16335B76a",
							NFPM:    "0x03a520b32C04BF3bEEf7BEb72E919cf822Ed34f1",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x498581fF718922c3f8e6A244956aF099B2652b2b",
							PositionManager:         "0x7C5f5A4bBd8fD63184577525326123B519429bDc",
							StateView:               "0xA3c0c9b65baD0b08107Aa264b0f3dB444b867A71",
							Quoter:                  "0xE1A6C5803e3c44368b171BD680c7D32dfc92CA47",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xd6145b2D3F379919E8CdEda7B97e37c4b2Ca9c40",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x88Fb150BDc53A65fe94Dea0c9BA0a6dAf8C6e196",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0xa4250cE1aA15Ff4cb5E5a8655293b65694e436Ed",
							BTCUSD:          "0x32F587986D3fb47601157c19615d568BeD0BCabc",
							USDCUSD:         "0x7e860098F58bBFC8648a4311b374B1D669a2bc6B",
							LINKUSD:         "0x17CAb8FE31E32f08326e5E27412894e49B0f9D65",
							LINKETH:         "0xc5E65227fe3385B88468F9A01600017cDC9F3A12",
							SequencerUptime: "0xBCF85224fc0756B9Fa45aA7892530B47e10b6433",
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0xd5D517aBE5cF79B7e95eC98dB0f0277788aFF634",
							Wrapper:     "0xb0407dbe851f8318bd31404A49e658143C982F23",
							KeyHash:     "0x00b81b5a830cb0a4009fbd8904de511e28631e62ce5ad231373d3cdad373ccab",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x881e3A65B4d4a04dD529061dd0071cf975F58bCD",
							OnRamp:             "0xF75bf16b03aaE98677926F0987F195A2153996B9",
							ChainSelector:      15971525489660198786,
							TokenAdminRegistry: "0x6f6C373d09C07425BaAE72317863d7F6bb731e37",
							WrappedNative:      "0x4200000000000000000000000000000000000006",
							BnM:                "", // Not supported
							USDC:               "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
							Sends: []ChainlinkCCIPSend{
								{Dest: Optimism, Token: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Amount: "1000000", ExtraArgs: 3},
								{Dest: Arbitrum, Token: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Amount: "1000000", ExtraArgs: 3},
								{Dest: Unichain, Token: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Amount: "1000000", ExtraArgs: 3},
								{Dest: Polygon, Token: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Amount: "1000000", FeeToken: "0x4200000000000000000000000000000000000006", ExtraArgs: 3},
								{Dest: HyperEVM, Token: "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913", Amount: "1000000", ExtraArgs: 3},
								{Dest: Optimism, Data: "go-evmkit ccip", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Base",
							PoolAddressesProvider: "0xe20fCBdBfFC4Dd138cE8b2E6FBb6CB49777ad64D",
							Pool:                  "0xA238Dd80C259a72e81d7e4664a9801593F98d1c5",
							WrappedTokenGateway:   "0xa0d9C1E9E48Ca30c8d8C3B5D69FF5dc1f6DFfC24",
							UiPoolDataProvider:    "0x0C6BC4a12039788be08F87e87Cff87FEDbd1D386",
							Faucet:                "", // Not supported
							WrappedNative:         "0x4200000000000000000000000000000000000006",
							DebtAsset:             "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
						},
						V3Markets: nil, // Not supported
						V4: []AaveV4AddressBook{
							{
								Deployment: "AaveV4Base",
								Hubs: []AaveV4Hub{
									{Name: "EQUITIES_HUB", Hub: "0xa4d5947Eb727A052bae69C593FfC84247EC9864E"},
								},
								Spokes: []AaveV4Spoke{
									{Name: "MAG7_SPOKE", Spoke: "0x17905Db0e4A3514467539956c084180616AE7B8D", Oracle: "0xaBaf048fD7675Ea34a84332371ffd5D55E322A47"},
								},
								TokenizationSpokes: []AaveV4TokenizationSpoke{
									{Name: "EQUITIES_USDC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x7081CE7EB1282c53CF38EA9B622f6269cb8FeFDc"},
								},
								LiquidationLogic:      "0x88dF535473C5adf1f57789734A05E555F7Deb8DB",
								NativeTokenGateway:    "0xdFC11f7037Ba11D9cC29A822844f5dC19C42B70d",
								SignatureGateway:      "0x5d488d3EAAa86DDb6D4f834FC34938054eC505A7",
								GiverPositionManager:  "0x9E81c2fDE4E34CAB3AB1667ca3c932dBAED95F08",
								TakerPositionManager:  "0x8481204E528735aF2F3391AD98f36E757A56D695",
								ConfigPositionManager: "0xe90F830bEe4b190B4910e146908437075b0BDaaF",
							},
						},
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb",
						AdaptiveCurveIRM:         "0x46415998764C29aB2a25CbeA6254146D50D22687",
						ChainlinkOracleV2Factory: "0x2DC205F24BCb6B311E5cdf0745B0741648Aebd3d",
						VaultV2Factory:           "0x4501125508079A99ebBebCE205DeC9593C2b5857",
						PublicAllocator:          "0xAED282B8aD9257BB1272e93aE63A32A53621e412",
						Midnight:                 "0xAdedD8ab6dE832766Fedf0FaC4992E5C4D3EA18A",
						VaultBundlesV1:           "0x2B08A911f48dE25A7e305D910Afb5597aBE8ea7B",
						VaultExitBundlesV1:       "0xE52E169C342C096C4949ABb944DC9f30E3F5Ea84",
						BlueBundlesV1:            "0x4D28D900e381eCE4B351302f1Abe588496793A2b",
						MidnightBundlesV2:        "0x0bF30B530f816a619C3F28a3b9f44C441122555D",
						VaultV2:                  "0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9",                         // Steakhouse Prime USDC
						BlueMarket:               "0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda", // WETH/USDC 86%
						MidnightMarket:           "0xccd1c630af2a9d0fb3d9893da7cfe0b8b7f5c1865889cd4232295b4d548e94b9", // USDC loan, USDC 98% + cbBTC 86%, matures 2027-01-29
						MidnightMaturedMarket:    "0x9593c3a6dba45b6106af8dc8b45ba8c505d90d3d68a3d33f7c278dd921b637da", // USDC loan, cbBTC 86%, matured 2026-12-25
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "0x0000000000D8e504002cC26E3Ec46D81971C1664",
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		BSC: {
			RPCURL: "https://bnb-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             56,
				NativeSymbol:        "BNB",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x8909Dc15e40173Ff4699343b6eB8132c65e18eC6",
							Router:  "0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24",
						},
						V3: UniswapV3AddressBook{
							Factory: "0xdB1d10011AD0Ff90774D0C6Bb92e5C5c8b4461F7",
							Router:  "0xB971eF87ede563556b2ED4b1C0b0019111Dd85d2",
							Quoter:  "0x78D78E420Da98ad378D7799bE8f4AF69033EB077",
							NFPM:    "0x7b8A01B39D58278b5DE7e48c8449c9f4F5170613",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x28e2Ea090877bF75740558f6BFB36A5ffeE9e9dF",
							PositionManager:         "0x7A4a5c919aE2541AeD11041A1AEeE68f1287f95b",
							StateView:               "0xd13Dd3D6E93f276FAfc9Db9E6BB47C1180aeE0c4",
							Quoter:                  "0x95C086d7fE28AdD842ee220fef225a777474d781",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xDc264714F68d84CF29BC605589405E78bDBE7C9f",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x404460C6A5EdE2D891e8297795264fDe62ADBB75",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x9ef1B8c0E4F7dc8bF5719Ea496883DC6401d5b2e",
							BTCUSD:          "0x264990fbd0A4796A3E3d8E37C4d5F87a3aCa5Ebf",
							USDCUSD:         "0x51597f405303C4377E36123cBc172b13269EA163",
							LINKUSD:         "0xca236E327F629f9Fc2c30A4E95775EbF0B89fac8",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0xd691f04bc0C9a24Edb78af9E005Cf85768F694C9",
							Wrapper:     "0x471506e6ADED0b9811D05B8cAc8Db25eE839Ac94",
							KeyHash:     "0x130dba50ad435d4ecc214aad0d5820474137bd68e7e77724144f27c3c377d3d4",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x34B03Cb9086d7D758AC55af71584F81A598759FE",
							OnRamp:             "0x84a0797B31Ac0d3E1D06157663dd4b18cFFdA188",
							ChainSelector:      11344663589394136015,
							TokenAdminRegistry: "0x736Fd8660c443547a85e4Eaf70A49C1b7Bb008fc",
							WrappedNative:      "0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c",
							BnM:                "", // Not supported
							USDC:               "", // Not supported
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Data: "go-evmkit ccip", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3BNB",
							PoolAddressesProvider: "0xff75B6da14FfbbfD355Daf7a2731456b3562Ba6D",
							Pool:                  "0x6807dc923806fE8Fd134338EABCA509979a7e0cB",
							WrappedTokenGateway:   "0x0c2C95b24529664fE55D4437D7A31175CFE6c4f7",
							UiPoolDataProvider:    "0x68100bD5345eA474D93577127C11F39FF8463e93",
							Faucet:                "", // Not supported
							WrappedNative:         "0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c",
							DebtAsset:             "0x8AC76a51cc950d9822D68b83fE1Ad97B32Cd580d",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "0x0000000000000000000000000000000000002002",
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Celo: {
			RPCURL: "https://celo-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             42220,
				NativeSymbol:        "CELO",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "", // Not supported
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x79a530c8e2fA8748B7B40dd3629C0520c2cCf03f",
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "0xAfE208a311B21f13EF87E33A90049fC17A7acDEc",
							Router:  "0x5615CDAb10dc425a742d643d949a7F474C01abc4",
							Quoter:  "0x82825d0554fA07f7FC52Ab63c961F330fdEFa8E8",
							NFPM:    "0x3d79EdAaBC0EaB6F08ED885C05Fc0B014290D95A",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x288dc841A52FCA2707c6947B3A777c5E56cd87BC",
							PositionManager:         "0xf7965f3981e4D5BC383BfBCb61501763e9068CA9",
							StateView:               "0xbc21f8720BABf4b20d195eE5C6e99c52b76F2bfb",
							Quoter:                  "0x28566da1093609182dFf2cB2A91CFD72e61d66cd",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xe2023F3FA515cF070e07fD9d51c1d236e07843f4",
						Calibur:         "", // Not supported
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xd07294e6E917e07dfDcee882dd1e2565085C2ae0",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x1FcD30A73D67639c1cD89ff5746E7585731c083B",
							BTCUSD:          "0x128fE88eaa22bFFb868Bb3A584A54C96eE24014b",
							USDCUSD:         "0xc7A353BaE210aed958a1A2928b654938EC59DaB2",
							LINKUSD:         "0x6b6a4c71ec3858A024f3f0Ee44bb0AdcBEd3DcC2",
							LINKETH:         "", // Not supported
							SequencerUptime: "0x4CD491Dc27C8B0BbD10D516A502856B786939d18",
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0xfB48f15480926A4ADf9116Dca468bDd2EE6C5F62",
							OnRamp:             "0x5060De90b723a7Eb705742Ff1a22a908b1D8b626",
							ChainSelector:      1346049177634351622,
							TokenAdminRegistry: "0xf19e0555fAA9051e277eeD5A0DcdB13CDaca39a9",
							WrappedNative:      "0x2021B12D8138e2D63cF0895eccABC0DFc92416c6",
							BnM:                "", // Not supported
							USDC:               "", // Not supported
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Data: "go-evmkit ccip", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Celo",
							PoolAddressesProvider: "0x9F7Cf9417D5251C59fE94fB9147feEe1aAd9Cea5",
							Pool:                  "0x3E59A31363E2ad014dcbc521c4a0d5757d9f3402",
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "0xc851e6147dcE6A469CC33BE3121b6B2D4CaD2763",
							Faucet:                "", // Not supported
							WrappedNative:         "0x471EcE3750Da237f93B8E339c536989b8978a438",
							DebtAsset:             "0xcebA9300f2b948710d2653dD7B07f33A8B32118C",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Ethereum: {
			RPCURL: "https://eth-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             1,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: time.Second,
				ReceiptTimeout:      30 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x5C69bEe701ef814a2B6a3EDD4B1652CB9cc5aA6f",
							Router:  "0x7a250d5630B4cF539739dF2C5dAcb4c659F2488D",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x1F98431c8aD98523631AE4a59f267346ea31F984",
							Router:  "0x68b3465833fb72A70ecDF485E0e4C7bD8665Fc45",
							Quoter:  "0x61fFE014bA17989E743c5F6cB21bF9697530B21e",
							NFPM:    "0xC36442b4a4522E871399CD717aBDD847Ab11FE88",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x000000000004444c5dc75cB358380D2e3dE08A90",
							PositionManager:         "0xbD216513d74C8cf14cf4747E6AaA6420FF64ee9e",
							StateView:               "0x7fFE42C4a5DEeA5b0feC41C94C136Cf115597227",
							Quoter:                  "0x99bd42B2B22e531f283b7F8a86dFf631EB16A9D1",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0x23617e59A5925b2A4Bf75d73ff6711cD0b29De85",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x514910771AF9Ca656af840dff83E8264EcF986CA",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419",
							BTCUSD:          "0xF4030086522a5bEEa4988F8cA5B36dbC97BeE88c",
							USDCUSD:         "0x8fFfFfd4AfB6115b954Bd326cbe7B4BA576818f6",
							LINKUSD:         "0x2c1d072e956AFFC0D435Cb7AC38EF18d24d9127c",
							LINKETH:         "0xDC530D9457755926550b59e8ECcdaE7624181557",
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0xD7f86b4b8Cae7D942340FF628F82735b7a20893a",
							Wrapper:     "0x02aae1A04f9828517b3007f83f6181900CaD910c",
							KeyHash:     "0x8077df514608a09f83e4e8d300645594e5d7234665448ba83f51a50f842bd3d9",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x80226fc0Ee2b096224EeAc085Bb9a8cba1146f7D",
							OnRamp:             "0xc3423F3FB30857D9C14717b119884b1B63d250b7",
							ChainSelector:      5009297550715157269,
							TokenAdminRegistry: "0xb22764f98dD05c789929716D677382Df22C05Cb6",
							WrappedNative:      "0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2",
							BnM:                "", // Not supported
							USDC:               "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0x514910771AF9Ca656af840dff83E8264EcF986CA", Amount: "2000000000000000000", FeeToken: "0x514910771AF9Ca656af840dff83E8264EcF986CA", ExtraArgs: 2},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "0x7Fc66500c84A76Ad7e9c93437bFc5Ac33E2DDaE9",
							StakedAave: "0x4da27a545c0c5B758a6BA100e3a049001de870f5",
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "0xD400fc38ED4732893174325693a63C30ee3881a8",
							RewardsController: "0x4655Ce3D625a63d30bA704087E52B4C31E38188B",
							BatchHelper:       "0xCe6Ced23118EDEb23054E06118a702797b13fc2F",
							StkWETH:           "0xaAFD07D53A7365D3e9fb6F3a3B09EC19676B73Ce",
							StkUSDC:           "0x6bf183243FdD1e306ad2C4450BC7dcf6f0bf8Aa6",
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "0x40D16FC0246aD3160Ccc09B8D0D3A2cD28aE6C2f",
							SGho: "0xE1753F2e00940cC31213dd92013cF019DFE4ca1d",
						},
						GSM: AaveGSMAddressBook{
							Registry: "0x167527DB01325408696326e3580cd8e55D99Dc1A",
							USDC:     "0x3A3868898305f04beC7FEa77BecFf04C13444112",
							USDT:     "0x882285E62656b9623AF136Ce3078c6BdCc33F5E3",
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Ethereum",
							PoolAddressesProvider: "0x2f39d218133AFaB8F2B819B1066c7E434Ad94E9e",
							Pool:                  "0x87870Bca3F3fD6335C3F4ce8392D69350B4fA4E2",
							WrappedTokenGateway:   "0xd01607c3C5eCABa394D8be377a08590149325722",
							UiPoolDataProvider:    "0x2dAd8162A989cd99D673dE4425Bb2298Db1E1aA2",
							Faucet:                "", // Not supported
							WrappedNative:         "0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2",
							DebtAsset:             "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
						},
						V3Markets: []AaveV3AddressBook{
							{
								Market:                "AaveV3EthereumLido",
								PoolAddressesProvider: "0xcfBf336fe147D643B9Cb705648500e101504B16d",
								Pool:                  "0x4e033931ad43597d96D6bcc25c280717730B58B1",
								WrappedTokenGateway:   "0x3167C452fA3fa1e5C16bB83Bc0fde4519C464299",
								UiPoolDataProvider:    "0x2dAd8162A989cd99D673dE4425Bb2298Db1E1aA2",
								Faucet:                "", // Not supported
								WrappedNative:         "", // Not supported
								DebtAsset:             "", // Not supported
							},
							{
								Market:                "AaveV3EthereumEtherFi",
								PoolAddressesProvider: "0xeBa440B438Ad808101d1c451C1C5322c90BEFCdA",
								Pool:                  "0x0AA97c284e98396202b6A04024F5E2c65026F3c0",
								WrappedTokenGateway:   "0xf956B38F035dC9067fb827A512D3CF35202AB0Bc",
								UiPoolDataProvider:    "0x2dAd8162A989cd99D673dE4425Bb2298Db1E1aA2",
								Faucet:                "", // Not supported
								WrappedNative:         "", // Not supported
								DebtAsset:             "", // Not supported
							},
							{
								Market:                "AaveV3EthereumHorizon",
								PoolAddressesProvider: "0x5D39E06b825C1F2B80bf2756a73e28eFAA128ba0",
								Pool:                  "0xAe05Cd22df81871bc7cC2a04BeCfb516bFe332C8",
								WrappedTokenGateway:   "0x973195fB8F67F5B0afe7beDB2A02cec829d89991",
								UiPoolDataProvider:    "0x2dAd8162A989cd99D673dE4425Bb2298Db1E1aA2",
								Faucet:                "", // Not supported
								WrappedNative:         "", // Not supported
								DebtAsset:             "", // Not supported
							},
						},
						V4: []AaveV4AddressBook{
							{
								Deployment: "AaveV4Ethereum",
								Hubs: []AaveV4Hub{
									{Name: "CORE_HUB", Hub: "0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9"},
									{Name: "PLUS_HUB", Hub: "0x06002e9c4412CB7814a791eA3666D905871E536A"},
									{Name: "PRIME_HUB", Hub: "0x943827DCA022D0F354a8a8c332dA1e5Eb9f9F931"},
									{Name: "GLOBAL_DOLLAR_HUB", Hub: "0x62d63197660c080236193CA60b70E49A08E90368"},
								},
								Spokes: []AaveV4Spoke{
									{Name: "BLUECHIP_SPOKE", Spoke: "0x973a023A77420ba610f06b3858aD991Df6d85A08", Oracle: "0xdA1266a7b8620819dAE3F8bd6B546Da36e505bB8"},
									{Name: "ETHENA_CORRELATED_SPOKE", Spoke: "0x58131E79531caB1d52301228d1f7b842F26B9649", Oracle: "0x9b91a0943CADf554742E8Fb358B1cC4ae4F85F01"},
									{Name: "ETHENA_ECOSYSTEM_SPOKE", Spoke: "0xba1B3D55D249692b669A164024A838309B7508AF", Oracle: "0xc390dbe9fc00D6db73C52d375642b47008C33c90"},
									{Name: "FOREX_SPOKE", Spoke: "0xD8B93635b8C6d0fF98CbE90b5988E3F2d1Cd9da1", Oracle: "0xB3CE6E7b6d389a66eA4a3777bA07219d00FB3a9D"},
									{Name: "GOLD_SPOKE", Spoke: "0x65407b940966954b23dfA3caA5C0702bB42984DC", Oracle: "0x0083421fd178749af2201ddA5A7C3feB5790B80c"},
									{Name: "LOMBARD_BTC_SPOKE", Spoke: "0x7EC68b5695e803e98a21a9A05d744F28b0a7753D", Oracle: "0x198Cac7f54FFc7d709Ac0FEc4B6454CE73e21D3D"},
									{Name: "MAIN_SPOKE", Spoke: "0x94e7A5dCbE816e498b89aB752661904E2F56c485", Oracle: "0x99B2B6CEa9C3D2fd8F4d90f86741C44B212a6127"},
									{Name: "PAXG_GOLD_SPOKE", Spoke: "0xAD75cE6354f87F3135cE10621d385d8D1e2562C2", Oracle: "0x8CEcC12b23ED45EC2A9b9EB57EA6974c0cae850B"},
									{Name: "USDG_PENDLE_SPOKE", Spoke: "0x956d8e0A89cfa3744428C4641b5a53B56167a7f9", Oracle: "0x692cD2F7653680aFf316Ac309ce825FCF573B7Ee"},
									{Name: "ETHERFI_ESPOKE", Spoke: "0xbF10BDfE177dE0336aFD7fcCF80A904E15386219", Oracle: "0xd8B153FaAA8f2b1bC774916FEd333A4F3dE48792"},
									{Name: "KELP_ESPOKE", Spoke: "0x3131FE68C4722e726fe6B2819ED68e514395B9a4", Oracle: "0x37C316996C714Bf906743071e04E62220b3271ac"},
									{Name: "LIDO_ESPOKE", Spoke: "0xe1900480ac69f0B296841Cd01cC37546d92F35Cd", Oracle: "0x664D73b6C3591333Fd79510f7ce9ef81228824F5"},
									{Name: "PAXG_PAXOS_ESPOKE", Spoke: "0x115aF1C2db26cD8ECa3f29055E4E424AF4edF616", Oracle: "0x6b3800e96Bb4AA38a879b2c143B6E2f5f2687b77"},
									{Name: "USDG_MAPLE_ESPOKE", Spoke: "0x774b9655413c34809c1f1b16b654465A89EBE989", Oracle: "0x47a7cC7Fd47aCed15087a8b6e0ACFddCD63C811A"},
								},
								TokenizationSpokes: []AaveV4TokenizationSpoke{
									{Name: "CORE_WETH_TOKENIZATION_SPOKE", TokenizationSpoke: "0x7320CF22Ac095bA2a2e0a652F77efB836c2E751b"},
									{Name: "CORE_wstETH_TOKENIZATION_SPOKE", TokenizationSpoke: "0xcb0E7dA9c635628f6d4827355AeCa75aB8d3560f"},
									{Name: "CORE_weETH_TOKENIZATION_SPOKE", TokenizationSpoke: "0x559cEc2C840D9DBB18936Afc5E5341D78bfC7Cbe"},
									{Name: "CORE_rsETH_TOKENIZATION_SPOKE", TokenizationSpoke: "0x45a04Ca1A5cbEeA4B44356c75EDd29b33eB2527a"},
									{Name: "CORE_USDT_TOKENIZATION_SPOKE", TokenizationSpoke: "0x5eC44a70F309854fe04d495cFE1B5dA63DD1cc73"},
									{Name: "CORE_USDC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x531E90a2376902DE8915789Fcc1075e3B0c153E7"},
									{Name: "CORE_GHO_TOKENIZATION_SPOKE", TokenizationSpoke: "0x58C14a5E061c9bC6926c5b853445290F296C2F7B"},
									{Name: "CORE_RLUSD_TOKENIZATION_SPOKE", TokenizationSpoke: "0xC8a125AE4275a78AADc53B46Ca10566Bc9B249E0"},
									{Name: "CORE_USDG_TOKENIZATION_SPOKE", TokenizationSpoke: "0xAC2435E3C25e8246870D33ce0a26988A46d5DB68"},
									{Name: "CORE_frxUSD_TOKENIZATION_SPOKE", TokenizationSpoke: "0x2226749630775ee20230Ad65214fB339087eF30D"},
									{Name: "CORE_EURC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x6D9e2Cdd61CaF69af99b275704B6e272C41c6718"},
									{Name: "CORE_WBTC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x82A9CC4656784E55Ef2E78F704028B5E1Bfc1732"},
									{Name: "CORE_cbBTC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x33B41B74366F55327d959FfF6D6b6fBc2853dbB1"},
									{Name: "CORE_LBTC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x7961F140B570490849DB878AE222570ea838799d"},
									{Name: "CORE_XAUt_TOKENIZATION_SPOKE", TokenizationSpoke: "0x4E712562fcb5337011398B6C630f55b60641cd5e"},
									{Name: "CORE_AAVE_TOKENIZATION_SPOKE", TokenizationSpoke: "0x0A65197b16C5969F92672051c9C9C0C75B369135"},
									{Name: "CORE_LINK_TOKENIZATION_SPOKE", TokenizationSpoke: "0xE69C2045095C8Ab3E2a7d77de2328faE5baF797c"},
									{Name: "CORE_cirBTC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x092508a2Eb395cb3861a3fdB65405744d706476f"},
									{Name: "CORE_USAT_TOKENIZATION_SPOKE", TokenizationSpoke: "0x099dE2AE0b5122112549Dc4bB868edb66631e937"},
									{Name: "PLUS_PT_sUSDE_7MAY2026_TOKENIZATION_SPOKE", TokenizationSpoke: "0x90774889c22D2F2Adf44da1f04C7c95542590df4"},
									{Name: "PLUS_PT_USDe_7MAY2026_TOKENIZATION_SPOKE", TokenizationSpoke: "0xdd2Eb78BF9e6aC5068B95aD2d451e8c9Af10ac81"},
									{Name: "PLUS_sUSDe_TOKENIZATION_SPOKE", TokenizationSpoke: "0x24f8c062e1E0451736C1D6E023510DA262a41df4"},
									{Name: "PLUS_USDe_TOKENIZATION_SPOKE", TokenizationSpoke: "0x502Cd81da6a8F1785eb2eEE72713B7388E16A854"},
									{Name: "PLUS_USDC_TOKENIZATION_SPOKE", TokenizationSpoke: "0xc94bdd83D2c7655C280655D60954e79E88D4F949"},
									{Name: "PLUS_GHO_TOKENIZATION_SPOKE", TokenizationSpoke: "0xA54382db40EC602c0a173A08f9E86Ed40F9D4D10"},
									{Name: "PLUS_USDT_TOKENIZATION_SPOKE", TokenizationSpoke: "0x80835EB50694EE0e519743f67e5401e6FD300006"},
									{Name: "PRIME_WETH_TOKENIZATION_SPOKE", TokenizationSpoke: "0x2087513383330B961A3753B47627Bbf149F31c70"},
									{Name: "PRIME_WBTC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x5AE3d87De89CA6Ce501e8317887F71EABED69E18"},
									{Name: "PRIME_cbBTC_TOKENIZATION_SPOKE", TokenizationSpoke: "0xD38098faf52D8E915EdED84fBF30F81C17906938"},
									{Name: "PRIME_wstETH_TOKENIZATION_SPOKE", TokenizationSpoke: "0xFCD3D3C69cd032DE0cc78fE529B7447D2fe7F666"},
									{Name: "PRIME_USDC_TOKENIZATION_SPOKE", TokenizationSpoke: "0x486415fb1F8b062c89ED548f871cf64304AACb31"},
									{Name: "PRIME_USDT_TOKENIZATION_SPOKE", TokenizationSpoke: "0x46c588DD8453aC259c1f6a54b4C9A93C2aC3762D"},
									{Name: "PRIME_GHO_TOKENIZATION_SPOKE", TokenizationSpoke: "0x900fD46d565d1ac8995928c0179052ec02a6D0E1"},
									{Name: "GLOBAL_DOLLAR_PT_USDG_24SEP2026_TOKENIZATION_SPOKE", TokenizationSpoke: "0x7Df10B4A01350D2A1d95cFbE7c9207d7210A2663"},
									{Name: "GLOBAL_DOLLAR_USDC_TOKENIZATION_SPOKE", TokenizationSpoke: "0xaed7c529bD2878170B61C758DfAa215AC7a4FD07"},
									{Name: "GLOBAL_DOLLAR_USDT_TOKENIZATION_SPOKE", TokenizationSpoke: "0xa0e97e45C2f89003730E467Bd484fA3eEcE5B4Cf"},
									{Name: "GLOBAL_DOLLAR_USDG_TOKENIZATION_SPOKE", TokenizationSpoke: "0x378B4a7c394E22bd562F66eB612165893533c124"},
									{Name: "GLOBAL_DOLLAR_PAXG_TOKENIZATION_SPOKE", TokenizationSpoke: "0x6493a23874b506D5Bb6038ea44aE9CC74cD00849"},
								},
								LiquidationLogic:      "0x88dF535473C5adf1f57789734A05E555F7Deb8DB",
								NativeTokenGateway:    "0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be",
								SignatureGateway:      "0xfbC184337Dc6595D8bf62968Bda46e7De7AF9c3d",
								GiverPositionManager:  "0x17A54b8d6D9C68e7fa1C7112AC998EA1BA51d11e",
								TakerPositionManager:  "0x6c044c0D3801499bCAbfAd458B70880bc518e9F7",
								ConfigPositionManager: "0x51305839CE822a7b4b12AA7D86eA7005052d575c",
							},
							{
								Deployment: "AaveV4EthereumSentoraCurated",
								Hubs: []AaveV4Hub{
									{Name: "SENTORA_HUB", Hub: "0xD138FcB0E8C52fDbB2Ac4573FA4d8925cf11e9c2"},
								},
								Spokes: []AaveV4Spoke{
									{Name: "RLUSD_YIELD_SPOKE", Spoke: "0x9EbF0C19BF7dFE859820Cc09E846114b53814e52", Oracle: "0xB5A140D5209E3bc069cD9BBEA39D0051ee041360"},
									{Name: "OUSD_YIELD_SPOKE", Spoke: "0xbb97b61Ad6747D337E5805F2d159d275BB1f0828", Oracle: "0xC03078e957bD139C68984015268dA0F16a571F78"},
									{Name: "BLUECHIP_SPOKE", Spoke: "0xA37e7cdC557f3C7f745FB3F337b6439979662c46", Oracle: "0x5Aa69D0DA40636786Fd72D01E656c81818D0A350"},
								},
								TokenizationSpokes:    nil, // Not supported
								LiquidationLogic:      "0x88dF535473C5adf1f57789734A05E555F7Deb8DB",
								NativeTokenGateway:    "0x5e4331d626A0eCbAfe9AffE68DE2376CfF1b5ff4",
								SignatureGateway:      "0xE48500D7c81135d0207df7bC6d03A082Eb6B7d2F",
								GiverPositionManager:  "0x4CF59b43ADC4A183d3f7ED5Ec9c0Aca1ce3f25A4",
								TakerPositionManager:  "0xa25963b913D69574290aFaC4A8202d43060b826f",
								ConfigPositionManager: "0xcf423Ce5A423baCBF3dd4CcC9a8Db30aD3b8775b",
							},
						},
					},
					Lido: LidoAddressBook{
						Locator:         "0xC1d0b3DE6792Bf6b4b37EccdcC24e45978Cfd2Eb",
						StETH:           "0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84",
						WstETH:          "0x7f39C581F595B53c5cb19bD0b3f8dA6c935E2Ca0",
						WithdrawalQueue: "0x889edC2eDab5f40e902b864aD4d7AdE8E412F9B1",
					},
					Morpho: MorphoAddressBook{
						Blue:                     "0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb",
						AdaptiveCurveIRM:         "0x870aC11D48B15DB9a138Cf899d20F13F79Ba00BC",
						ChainlinkOracleV2Factory: "0x3A7bB36Ee3f3eE32A60e9f2b33c1e5f2E83ad766",
						VaultV2Factory:           "0xA1D94F746dEfa1928926b84fB2596c06926C0405",
						PublicAllocator:          "0x00b8e1509398ED692C3F326CbAf1694F9A881e27",
						Midnight:                 "0x471686c42792F93528B000beF54bC10E3aa2045f",
						VaultBundlesV1:           "0x02912516d49dE997db75B9D7858faAE59209650B",
						VaultExitBundlesV1:       "0xaf85aF286637A033BE7d59ED8cC566afa3309B02",
						BlueBundlesV1:            "0x38B0C12AB81976e9417D4ebfe2A34DB6DF22e6AD",
						MidnightBundlesV2:        "0x78edB268D228529715744211E11A5d50fd2BDbA4",
						VaultV2:                  "0xbeef088055857739C12CD3765F20b7679Def0f51",                         // Steakhouse Prime USDC
						BlueMarket:               "0x94b823e6bd8ea533b4e33fbc307faea0b307301bc48763acc4d4aa4def7636cd", // WETH/USDC 86%
						MidnightMarket:           "",                                                                   // Not supported
						MidnightMaturedMarket:    "",                                                                   // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "0x4c9EDD5852cd905f086C759E8383e09bff1E68B3",
						StakedUSDe: "0x9D39A5DE30e57443BfF2A8307A4256c8797A3497",
						Silo:       "0x7FC7c91D556B400AFa565013E3F32055a0713425",
						SwapToken:  "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48",
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "0x1d8f8f00cfa6758d7bE78336684788Fb0ee0Fa46",
						RETH:    "0xae78736Cd615f374D3085123A210448E74Fc6393",
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "0x308861A430be4cce5502d0A12724771Fc6DaF216",
						EETH:               "0x35fA164735182de50811E8e2E824cFb9B6118ac2",
						WeETH:              "0xCd5fE23C85820F7B72D0926FC9b05b43E359b7ee",
						WithdrawRequestNFT: "0x7d5706f6ef3F89B3951E23e557CDFBC3239D4E2c",
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "0x5e3Ef299fDDf15eAa0432E6e66473ace8c13D908",
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "0x036676389e48133B63a802f8635AD39E752D375D",
						WithdrawalManager: "0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16",
						Oracle:            "0x349A73444b1a310BAe67ef67973022020d70020d",
						Config:            "0x947Cb49334e6571ccBFEF1f1f1178d8469D65ec7",
						RSETH:             "0xA1290d69c65A6Fe4DF752f95823fae25cB99e5A7",
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "0x00000000000C2E074eC69A0dFb2997BA6C7d2e1e",
						ReverseRegistrar:               "0xa58E81fe9b61B5c3fE2AFD33CF304c454AbFc7Cb",
						UniversalResolver:              "0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe",
						ETHRegistrar:                   "0xD6D8369e55c94Ae8AFA714E6cF7AB5bE54D5CC81",
						PermissionedResolver:           "0x565b0f456a04ac9b48758190e90030623cff57c5",
						DefaultReverseRegistrar:        "0x283F227c4Bd38ecE252C4Ae7ECE650B0e913f1f9",
						ReverseRegistrarAdapter:        "0x349151735790269a9C14668B58D7C83b5ecb9607",
						DefaultReverseRegistrarAdapter: "0xd86E32499eCAFe9c181dd7410f93A1a9bB61ef0d",
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "0x56c447F308F463A01121C41E72b0E7e7557fCb68",
						UnlockedMigrationController:    "0xaB821Ca676CF2e0790Fa273526a165CFa86aEB64",
						LockedMigrationController:      "0x3ceA18620883a69ED349B23328A3B6302598e51A",
						MigrationHelper:                "0x6c8452AFc6043b5aF32eb345A8135108906F07ee",
						VerifiableFactory:              "0x77510ba162dfeA3d8989E3f0928a691B345730D2",
						UserRegistry:                   "0x3269b830b61b3186Dc6d2f57Cab118E2FBC3E2df",
						UserRegistryFactory:            "0x6B9BCAAd92b05ED24D3e01950048B73E8633053F",
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		HyperEVM: {
			RPCURL: "https://hyperliquid-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             999,
				NativeSymbol:        "HYPE",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x5555555555555555555555555555555555555555",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x89e5DB8B5aA49aA85AC63f691524311AEB649eba",
							Router:  "0x1f7d7550B1b028f7571E69A784071F0205FD2EfA",
						},
						V3: UniswapV3AddressBook{
							Factory: "0xf0db7b58379503491d857dB50AC9ece64c653918",
							Router:  "0x7AdF4701AbCDBc5Dcf5Cb58B526f897e048F0D11",
							Quoter:  "0x7DfD4F31be6814D2906BDE155c3e1B146EAc1468",
							NFPM:    "0x39654A85A4C05127f5Fd6ED22CAeC077A0fB1377",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x12D4Fd9C5DeDd00ab8a0bCe2CF0167bbf94b6B1F",
							PositionManager:         "0x0d7Ab5B3db668128Aff6F70C4eBC71D7d4DA9bf9",
							StateView:               "0x1656326235cb9E34Cb58CaDe53AE30789AB32A1A",
							Quoter:                  "0x108Bfe38532C98f8Cd8D7Ab49c9dDAa3675a1c5e",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xeD270A1Bcdc63cf1356D695e7f40961d4819d6bF",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x1AC2EE68b8d038C982C1E1f73F596927dd70De59",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x017151e74fB3a393673B5B5149F53578c0Fa55B0",
							BTCUSD:          "0x71A2017296De30F4597B36FBD90b7e8Ec6E97A82",
							USDCUSD:         "0xA0Adc43ce7AfE3EE7d7eac3C994E178D0620223B",
							LINKUSD:         "", // Not supported
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x13b3332b66389B1467CA6eBd6fa79775CCeF65ec",
							OnRamp:             "0x87ed1CDc9de0063e4714398F8F1951D7339c5997",
							ChainSelector:      2442541497099098535,
							TokenAdminRegistry: "0xcE44363496ABc3a9e53B3F404a740F992D977bDF",
							WrappedNative:      "0x5555555555555555555555555555555555555555",
							BnM:                "", // Not supported
							USDC:               "0xb88339CB7199b77E23DB6E890353E22632Ba630f",
							Sends: []ChainlinkCCIPSend{
								{Dest: Arbitrum, Token: "0xb88339CB7199b77E23DB6E890353E22632Ba630f", Amount: "1000000", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "0x393D0B87Ed38fc779FD9611144aE649BA6082109",
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Monad: {
			RPCURL: "https://monad-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             143,
				NativeSymbol:        "MON",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x3bd359C1119dA7Da1D913D1C4D2B7c461115433A",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "", // Not deployed
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x182a927119D56008d921126764bF884221b10f59",
							Router:  "0x4B2ab38DBF28D31D467aA8993f6c2585981D6804",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x204FAca1764B154221e35c0d20aBb3c525710498",
							Router:  "0xfE31F71C1b106EAc32F1A19239c9a9A72ddfb900",
							Quoter:  "0x661E93cca42AfacB172121EF892830cA3b70F08d",
							NFPM:    "0x7197E214c0b767cFB76Fb734ab638E2c192F4E53",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x188d586Ddcf52439676Ca21A244753fA19F9Ea8e",
							PositionManager:         "0x5b7eC4a94fF9beDb700fb82aB09d5846972F4016",
							StateView:               "0x77395F3b2E73aE90843717371294fa97cC419D64",
							Quoter:                  "0xa222Dd357A9076d1091Ed6Aa2e16C9742dD26891",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xa6CE4F10d83dBdDAc17E68e1837ca9cE6a1b596e",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x76f257B1DDA5cC71bee4eF637Fbdde4C801310A9",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x1B1414782B859871781bA3E4B0979b9ca57A0A04",
							BTCUSD:          "0xc1d4C3331635184fA4C3c22fb92211B2Ac9E0546",
							USDCUSD:         "0xf5F15f188AbCB0d165D1Edb7f37F7d6fA2fCebec",
							LINKUSD:         "0x5c266b5c655664d6c99a13fF0d7F1F7eaF4Ac9ba",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x33566fE5976AAa420F3d5C64996641Fc3858CaDB",
							OnRamp:             "0x26f997167d936ACD054F2132F03E1cEA18044397",
							ChainSelector:      8481857512324358265,
							TokenAdminRegistry: "0x11ACd984DD680363117B310f6ebdf78fD6c0195f",
							WrappedNative:      "0x3bd359C1119dA7Da1D913D1C4D2B7c461115433A",
							BnM:                "", // Not supported
							USDC:               "0x754704Bc059F8C67012fEd69BC8A327a5aafb603",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Data: "go-evmkit ccip", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "0x3Cf3779EEf770931543ACd2C7f6ECd1b37E35caB",
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Monad",
							PoolAddressesProvider: "0x34793Fb9935F7bB5E5aE920fb963F39063E7A615",
							Pool:                  "0x69a5F9AD4f96ebf0a0C792dD42a01cC5C0102fef",
							WrappedTokenGateway:   "0x5bB847f1E529df8819038BA6d34a95c9C2FB6813",
							UiPoolDataProvider:    "0xa7D38785be3422c25677A8aa4a44D3a0853A3a17",
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "0x0000000000000000000000000000000000001000",
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Optimism: {
			RPCURL: "https://opt-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             10,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x4200000000000000000000000000000000000006",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x0c3c1c532F1e39EdF36BE9Fe0bE1410313E074Bf",
							Router:  "0x4A7b5Da61326A6379179b40d00F57E5bbDC962c2",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x1F98431c8aD98523631AE4a59f267346ea31F984",
							Router:  "0x68b3465833fb72A70ecDF485E0e4C7bD8665Fc45",
							Quoter:  "0x61fFE014bA17989E743c5F6cB21bF9697530B21e",
							NFPM:    "0xC36442b4a4522E871399CD717aBDD847Ab11FE88",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x9a13F98Cb987694C9F086b1F5eB990EeA8264Ec3",
							PositionManager:         "0x3C3Ea4B57a46241e54610e5f022E5c45859A1017",
							StateView:               "0xc18a3169788F4F75A170290584ECA6395C75Ecdb",
							Quoter:                  "0xd673F731EDFe5AaF1bDa7FD43D13Bbb5150B87Ca",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xC09255D86DB563cBc11C2fCf4a0C512e160111B4",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x350a791Bfc2C21F9Ed5d10980Dad2e2638ffa7f6",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x13e3Ee699D1909E989722E753853AE30b17e08c5",
							BTCUSD:          "0xD702DD976Fb76Fffc2D3963D037dfDae5b04E593",
							USDCUSD:         "0x16a9FA2FDa030272Ce99B29CF780dFA30361E0f3",
							LINKUSD:         "0xCc232dcFAAE6354cE191Bd574108c1aD03f86450",
							LINKETH:         "0x464A1515ADc20de946f8d0DEB99cead8CEAE310d",
							SequencerUptime: "0x371EAD81c9102C9BF4874A9075FFFf170F2Ee389",
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x5FE58960F730153eb5A84a47C51BD4E58302E1c8",
							Wrapper:     "0x6A39cE9604FAD060B32bc35BE2e0D3825B2b8D4B",
							KeyHash:     "0xa16a2316f92fa0abfd0029eea74e947d0613728e934d9794cd78bc02e2f69de4",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x3206695CaE29952f4b0c22a169725a865bc8Ce0f",
							OnRamp:             "0xcBfaAbCb95358817d2FE859f1ca223Cf83FaE199",
							ChainSelector:      3734403246176062136,
							TokenAdminRegistry: "0x657c42abE4CD8aa731Aec322f871B5b90cf6274F",
							WrappedNative:      "0x4200000000000000000000000000000000000006",
							BnM:                "", // Not supported
							USDC:               "0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85", Amount: "1000000", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Optimism",
							PoolAddressesProvider: "0xa97684ead0e402dC232d5A977953DF7ECBaB3CDb",
							Pool:                  "0x794a61358D6845594F94dc1DB02A252b5b4814aD",
							WrappedTokenGateway:   "0x5f2508cAE9923b02316254026CD43d7902866725",
							UiPoolDataProvider:    "0x68100bD5345eA474D93577127C11F39FF8463e93",
							Faucet:                "", // Not supported
							WrappedNative:         "0x4200000000000000000000000000000000000006",
							DebtAsset:             "0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85",
						},
						V3Markets: nil, // Not supported
						V4: []AaveV4AddressBook{
							{
								Deployment: "AaveV4EtherFiOptimismWhitelabel",
								Hubs: []AaveV4Hub{
									{Name: "CASH_HUB", Hub: "0x66753c4e3fC84f1eD0e3C267C927284E9d90C572"},
								},
								Spokes: []AaveV4Spoke{
									{Name: "CASH_SPOKE", Spoke: "0xdffcC3536D932eb51Df51a7F5FA407c4270d5308", Oracle: "0xe8cbd37210bF1E29436dAe183d7b9fe45E886fA8"},
								},
								TokenizationSpokes:    nil, // Not supported
								LiquidationLogic:      "0x88dF535473C5adf1f57789734A05E555F7Deb8DB",
								NativeTokenGateway:    "", // Not supported
								SignatureGateway:      "", // Not supported
								GiverPositionManager:  "", // Not supported
								TakerPositionManager:  "", // Not supported
								ConfigPositionManager: "", // Not supported
							},
						},
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "0x0000000000D8e504002cC26E3Ec46D81971C1664",
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Polygon: {
			RPCURL: "https://polygon-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             137,
				NativeSymbol:        "POL",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x0d500B1d8E8eF31E21C99d1Db9A6444d3ADf1270",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x9e5A52f57b3038F1B8EeE45F28b3C1967e22799C",
							Router:  "0xedf6066a2b290C185783862C7F4776A2C8077AD1",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x1F98431c8aD98523631AE4a59f267346ea31F984",
							Router:  "0x68b3465833fb72A70ecDF485E0e4C7bD8665Fc45",
							Quoter:  "0x61fFE014bA17989E743c5F6cB21bF9697530B21e",
							NFPM:    "0xC36442b4a4522E871399CD717aBDD847Ab11FE88",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x67366782805870060151383F4BbFF9daB53e5cD6",
							PositionManager:         "0x1Ec2eBf4F37E7363FDfe3551602425af0B3ceef9",
							StateView:               "0x5eA1bD7974c8A611cBAB0bDCAFcB1D9CC9b3BA5a",
							Quoter:                  "0x31AB0Dea31FC0ad5A54F03cD59C896eCD067447B",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xDc264714F68d84CF29BC605589405E78bDBE7C9f",
						Calibur:         "", // Not verified
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xb0897686c545045aFc77CF20eC7A532E3120E0F1",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0xF9680D99D6C9589e2a93a78A04A279e509205945",
							BTCUSD:          "0xc907E116054Ad103354f2D350FD2514433D57F6f",
							USDCUSD:         "0xfE4A8cc5b5B2366C1B58Bea3858e81843581b2F7",
							LINKUSD:         "0xd9FFdb71EbE7496cC440152d43986Aae0AB76665",
							LINKETH:         "0xb77fa460604b9C6435A235D057F7D319AC83cb53",
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0xec0Ed46f36576541C75739E915ADbCb3DE24bD77",
							Wrapper:     "0xc8F13422c49909F4Ec24BF65EDFBEbe410BB9D7c",
							KeyHash:     "0x0ffbbd0c1c18c0263dd778dadd1d64240d7bc338d95fec1cf0473928ca7eaf9e",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x849c5ED5a80F5B408Dd4969b78c2C8fdf0565Bfe",
							OnRamp:             "0x7b8C563e2b29c2D194Bc8D18092684420aa47bBE",
							ChainSelector:      4051577828743386545,
							TokenAdminRegistry: "0x00F027eA6D0fb03256A15E9182B2B9227A4931d8",
							WrappedNative:      "0x0d500B1d8E8eF31E21C99d1Db9A6444d3ADf1270",
							BnM:                "", // Not supported
							USDC:               "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359", Amount: "1000000", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Polygon",
							PoolAddressesProvider: "0xa97684ead0e402dC232d5A977953DF7ECBaB3CDb",
							Pool:                  "0x794a61358D6845594F94dc1DB02A252b5b4814aD",
							WrappedTokenGateway:   "0xBC302053db3aA514A3c86B9221082f162B91ad63",
							UiPoolDataProvider:    "0x66E1aBdb06e7363a618D65a910c540dfED23754f",
							Faucet:                "", // Not supported
							WrappedNative:         "0x0d500B1d8E8eF31E21C99d1Db9A6444d3ADf1270",
							DebtAsset:             "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Robinhood: {
			RPCURL: "https://robinhood-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             4663,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x0Bd7D308f8E1639FAb988df18A8011f41EAcAD73",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x8bcEaA40B9AcdfAedF85AdF4FF01F5Ad6517937f",
							Router:  "0x89e5DB8B5aA49aA85AC63f691524311AEB649eba",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x1f7d7550B1b028f7571E69A784071F0205FD2EfA",
							Router:  "0xCaf681a66D020601342297493863E78C959E5cb2",
							Quoter:  "0x33e885eD0Ec9bF04EcfB19341582aADCb4c8A9E7",
							NFPM:    "0x73991a25C818Bf1f1128dEAaB1492D45638DE0D3",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x8366a39CC670B4001A1121B8F6A443A643e40951",
							PositionManager:         "0x58daec3116aae6D93017bAAea7749052E8a04fA7",
							StateView:               "0xF3334192D15450CdD385c8B70e03f9A6bD9E673b",
							Quoter:                  "0x8Dc178eFB8111BB0973Dd9d722ebeFF267c98F94",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0x204FAca1764B154221e35c0d20aBb3c525710498",
						Calibur:         "", // Not verified
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x492641f648a4986844848e0befe66d14817bce34",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x78F3556b67E17Df817D51Ef5a990cDaF09E8d3A9",
							BTCUSD:          "0xa2c5184bF03d373Dc9dE4876eb4Bce595B460251",
							USDCUSD:         "0x9e6f4605992a899eE2999999F3Ec80C41F452546",
							LINKUSD:         "0xe86e3422Aa9B5e8ee9f3E41a63975bC387A8bce9",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x06fC836cf9839B1cd891C440A0a45242DA6Ae1c9",
							OnRamp:             "0xE86CeddDAEfa1999AaE234C056B51877BFfBD73f",
							ChainSelector:      6180753054346818345,
							TokenAdminRegistry: "0x1912C3cFafE8A76A32a92861d815aC2837F237Ca",
							WrappedNative:      "0x0Bd7D308f8E1639FAb988df18A8011f41EAcAD73",
							BnM:                "", // Not supported
							USDC:               "", // Not supported
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Data: "go-evmkit ccip", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Unichain: {
			RPCURL: "https://unichain-mainnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             130,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x4200000000000000000000000000000000000006",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x1F98400000000000000000000000000000000002",
							Router:  "0x284F11109359a7e1306C3e447ef14D38400063FF",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x1F98400000000000000000000000000000000003",
							Router:  "0x73855d06DE49d0fe4A9c42636Ba96c62da12FF9C",
							Quoter:  "0x385A5cf5F83e99f7BB2852b6A19C3538b9FA7658",
							NFPM:    "0x943e6e07a7E8E791dAFC44083e54041D743C46E9",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x1F98400000000000000000000000000000000004",
							PositionManager:         "0x4529A01c7A0410167c5740C487A8DE60232617bf",
							StateView:               "0x86e8631A016F9068C3f085fAF484Ee3F5fDee8f2",
							Quoter:                  "0xF885781cB68A0BE66AA2AC7eDa5Fe72Bde7dA907",
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "0xD1b797D92d87B688193A2B976eFc8D577D204343",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xEF66491eab4bbB582c57b14778afd8dFb70D8A1A",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0xBcE70e194940a157f3A80566505a7E96f5238CCa",
							BTCUSD:          "0xC13f3E310Dd7436FA24338174acB64254b9A8039",
							USDCUSD:         "0xbd1cD1518eFB92a92100da62D4C488c810dFd75b",
							LINKUSD:         "0x04343180ABa8543a850A87d594644D84fE38a919",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x68891f5F96695ECd7dEdBE2289D1b73426ae7864",
							OnRamp:             "0xd77F77B792d4e4bDb93D7a48ac04e3a37a28d734",
							ChainSelector:      1923510103922296319,
							TokenAdminRegistry: "0xAB3Ee2e897cf23c10e76d26aB4674fEFA376bc0d",
							WrappedNative:      "0x4200000000000000000000000000000000000006",
							BnM:                "", // Not supported
							USDC:               "0x078D782b760474a361dDA0AF3839290b0EF57AD6",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0x078D782b760474a361dDA0AF3839290b0EF57AD6", Amount: "1000000", ExtraArgs: 3},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "0x3Ef3D8bA38EBe18DB133cEc108f4D14CE00Dd9Ae",
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
	},
	Testnet: {
		Arbitrum: {
			RPCURL: "https://arb-sepolia.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             421614,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x980B62Da83eFf3D4576C647993b0c1D7faf17c73",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "0x248AB79Bbb9bC29bB72f7Cd42F17e054Fc40188e",
							Router:  "0x101F443B4d1b059569D643917553c771E1b9663E",
							Quoter:  "0x2779a0CC1c3e0E44D2542EC3e79e3864Ae93Ef0B",
							NFPM:    "0x6b2937Bde17889EDCf8fbD8dE31C3C2a70Bc4d65",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0xFB3e0C6F74eB1a21CC1Da29aeC80D2Dfe6C9a317",
							PositionManager:         "0xAc631556d3d4019C95769033B5E719dD77124BAc",
							StateView:               "0x9D467FA9062b6e9B1a46E26007aD82db116c67cB",
							Quoter:                  "0x421A00F1d80D41a8904Ba6079A92A848696f331E",
							PoolSwapTest:            "0xf3A39C86dbd13C45365E57FB90fe413371F65AF8",
							PoolModifyLiquidityTest: "0x9A8ca723F5dcCb7926D00B71deC55c2fEa1F50f7",
						},
						UniversalRouter: "", // Not supported
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xb1D4538B4571d411F07960EF2838Ce337FE1E80E",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0xd30e2101a97dcbAeBCBC04F14C3f624E67A35165",
							BTCUSD:          "0x56a43EB56Da12C0dc1D972ACb089c06a5dEF8e69",
							USDCUSD:         "0x0153002d20B96532C639313c2d54c3dA09109309",
							LINKUSD:         "0x0FB99723Aee6f420beAD13e6bBB79b7E6F034298",
							LINKETH:         "0x3ec8593F930EA45ea58c968260e6e9FF53FC934f",
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x5CE8D5A2BC84beb22a398CCA51996F7930313D61",
							Wrapper:     "0x29576aB8152A09b9DC634804e4aDE73dA1f3a3CC",
							KeyHash:     "0x1770bdc7eec7771f7ba4ffd640f34260d7f095b79c92d34a5b2551d6f6cfd2be",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x2a9C5afB0d0e4BAb2BCdaE109EC4b0c4Be15a165",
							OnRamp:             "0x6B9a7cF69F90Ae2659bfe3069fba5Aa308A48cC4",
							ChainSelector:      3478487238524512106,
							TokenAdminRegistry: "0x8126bE56454B628a88C17849B9ED99dd5a11Bd2f",
							WrappedNative:      "0xE591bf0A0CF924A0674d7792db046B23CEbF5f34",
							BnM:                "0xA8C0c11bf64AF62CDCA6f93D3769B88BdD7cb93D",
							USDC:               "0x75faf114eafb1BDbe2F0316DF893fd58CE46AA4d",
							Sends: []ChainlinkCCIPSend{
								{Dest: Optimism, Token: "0xA8C0c11bf64AF62CDCA6f93D3769B88BdD7cb93D", Acquire: "drip", Amount: "1000000000000000", FeeToken: "0xb1D4538B4571d411F07960EF2838Ce337FE1E80E", ExtraArgs: 3},
								{Dest: Ethereum, Token: "0x75faf114eafb1BDbe2F0316DF893fd58CE46AA4d", Amount: "1000000", ExtraArgs: 3},
								{Dest: Optimism, Token: "0x980B62Da83eFf3D4576C647993b0c1D7faf17c73", Acquire: "deposit", Amount: "1000000000000000", FeeToken: "0xE591bf0A0CF924A0674d7792db046B23CEbF5f34", ExtraArgs: 3},
								{Dest: Base, Data: "go-evmkit ccip data", ToReceiver: true, ExtraArgs: 3, GasLimit: 200000},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3ArbitrumSepolia",
							PoolAddressesProvider: "0xB25a5D144626a0D488e52AE717A051a2E9997076",
							Pool:                  "0xBfC91D59fdAA134A4ED45f7B584cAf96D7792Eff",
							WrappedTokenGateway:   "0x20040a64612555042335926d72B4E5F667a67fA1",
							UiPoolDataProvider:    "0x97Cf44bF6a9A3D2B4F32b05C480dBEdC018F72A9",
							Faucet:                "", // Not supported
							WrappedNative:         "0x1dF462e2712496373A347f8ad10802a5E95f053D",
							DebtAsset:             "0x1dF462e2712496373A347f8ad10802a5E95f053D",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "0x00000BeEF055f7934784D6d81b6BC86665630dbA",
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Arc: {
			RPCURL: "https://arc-testnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             5042002,
				NativeSymbol:        "USDC",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "", // Not supported
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "", // Not verified
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x3F1f176e347235858DD6Db905DDBA09Eaf25478a",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "", // Not supported
							BTCUSD:          "", // Not supported
							USDCUSD:         "", // Not supported
							LINKUSD:         "", // Not supported
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Avalanche: {
			RPCURL: "https://avax-fuji.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             43113,
				NativeSymbol:        "AVAX",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0xd00ae08403B9bbb9124bB305C09058E32C39A48c",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "", // Not supported
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "", // Not supported
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x0b9d5D9136855f6FEc3c0993feE6E9CE8a297846",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x86d67c3D38D2bCeE722E601025C25a575021c6EA",
							BTCUSD:          "0x31CF013A08c6Ac228C94551d535d5BAfE19c602a",
							USDCUSD:         "0x97FE42a7E96640D932bbc0e1580c73E705A8EB73",
							LINKUSD:         "0x34C4c526902d88a3Aa98DB8a9b802603EB1E3470",
							LINKETH:         "0xf4060f80f295b34e0C2471461ba43745Aeb186d6",
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE",
							Wrapper:     "0x327B83F409E1D5f13985c6d0584420FA648f1F56",
							KeyHash:     "0xc799bd1e3bd4d1a41cd4968997a4e03dfd2a3c7c04b695881138580163f42887",
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Fuji",
							PoolAddressesProvider: "0x07D04EfAAA0Ac69D19d107795aF247C42Eb50F1C",
							Pool:                  "0x8B9b2AF4afB389b4a70A474dfD4AdCD4a302bb40",
							WrappedTokenGateway:   "0x3d2ee1AB8C3a597cDf80273C684dE0036481bE3a",
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "0xd00ae08403B9bbb9124bB305C09058E32C39A48c",
							DebtAsset:             "0x5425890298aed601595a70AB815c96711a31Bc65",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Base: {
			RPCURL: "https://base-sepolia.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             84532,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x4200000000000000000000000000000000000006",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x7Ae58f10f7849cA6F5fB71b7f45CB416c9204b1e",
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24",
							Router:  "0x94cC0AaC535CCDB3C01d6787D6413C739ae12bc4",
							Quoter:  "0xC5290058841028F1614F3A6F0F5816cAd0df5E27",
							NFPM:    "0x27F971cb582BF9E50F397e4d29a5C7A34f11faA2",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x05E73354cFDd6745C338b50BcFDfA3Aa6fA03408",
							PositionManager:         "0x4B2C77d209D3405F41a037Ec6c77F7F5b8e2ca80",
							StateView:               "0x571291b572ed32ce6751a2Cb2486EbEe8DEfB9B4",
							Quoter:                  "0x5e6B8B8AFA7e5CEF6C09dd2A67aBA9FB12C75623",
							PoolSwapTest:            "0x8B5bcC363ddE2614281aD875bad385E0A785D3B9",
							PoolModifyLiquidityTest: "0x37429cD17Cb1454C34E7F50b09725202Fd533039",
						},
						UniversalRouter: "0x8702463e73f74d0b6765aBceb314Ef07aCb92650",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xE4aB69C077896252FAFBD49EFD26B5D171A32410",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x4aDC67696bA383F43DD60A9e78F2C97Fbbfc7cb1",
							BTCUSD:          "0x0FB99723Aee6f420beAD13e6bBB79b7E6F034298",
							USDCUSD:         "0xd30e2101a97dcbAeBCBC04F14C3f624E67A35165",
							LINKUSD:         "0xb113F5A928BCfF189C998ab20d753a47F9dE5A61",
							LINKETH:         "0x56a43EB56Da12C0dc1D972ACb089c06a5dEF8e69",
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE",
							Wrapper:     "0x7a1BaC17Ccc5b313516C5E16fb24f7659aA5ebed",
							KeyHash:     "0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0xD3b06cEbF099CE7DA4AcCf578aaebFDBd6e88a93",
							OnRamp:             "0xA33b221A8427739c76f631a995ca60544bEdD632",
							ChainSelector:      10344971235874465080,
							TokenAdminRegistry: "0x736D0bBb318c1B27Ff686cd19804094E66250e17",
							WrappedNative:      "0x4200000000000000000000000000000000000006",
							BnM:                "0x88A2d74F47a237a62e7A51cdDa67270CE381555e",
							USDC:               "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
							Sends: []ChainlinkCCIPSend{
								{Dest: Ethereum, Token: "0x88A2d74F47a237a62e7A51cdDa67270CE381555e", Acquire: "drip", Amount: "1000000000000000", FeeToken: "0x4200000000000000000000000000000000000006", ExtraArgs: 2},
								{Dest: Arbitrum, Token: "0x036CbD53842c5426634e7929541eC2318f3dCF7e", Amount: "1000000", FeeToken: "0xE4aB69C077896252FAFBD49EFD26B5D171A32410", ExtraArgs: 3},
								{Dest: Optimism, Token: "0x4200000000000000000000000000000000000006", Acquire: "deposit", Amount: "1000000000000000", ExtraArgs: 3},
								{Dest: Optimism, Token: "0xE4aB69C077896252FAFBD49EFD26B5D171A32410", Amount: "100000000000000000", FeeToken: "0xE4aB69C077896252FAFBD49EFD26B5D171A32410", ExtraArgs: 3},
								{Dest: Ethereum, Token: "0x6495b51ed7a526cd3de6c957376556e7b88f2d79", Acquire: "drip", Amount: "1000000000000000", ExtraArgs: 2},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "0x5AC6C5C70934939d7Ad4aAB253aFD760Ad5E5313",
							RewardsController: "0x412f8957f9A42FFe47B634AB73f89Ff4E0a29026",
							BatchHelper:       "0xcDfb3f2d924b02A78a51F43BC34610dC62ADCEC3",
							StkWETH:           "0xfD055B11563b80648091d0F69704dD647714e134",
							StkUSDC:           "0xD15e98f7AD53954fc96A7904738Eb1Ed1f6F0422",
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3BaseSepolia",
							PoolAddressesProvider: "0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00",
							Pool:                  "0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27",
							WrappedTokenGateway:   "0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6",
							UiPoolDataProvider:    "0x3cB7B00B6C09B71998124196691e8bF2694De863",
							Faucet:                "0xD9145b5F45Ad4519c7ACcD6E0A4A82e83bB8A6Dc",
							WrappedNative:         "0x4200000000000000000000000000000000000006",
							DebtAsset:             "0xba50Cd2A20f6DA35D788639E581bca8d0B5d4D5f",
						},
						V3Markets: []AaveV3AddressBook{
							{
								Market:                "AaveV3BaseSepoliaLido",
								PoolAddressesProvider: "0x6f7E694fe5250Ce638fFE95524760422E6e41997",
								Pool:                  "0x423b16E67D9b7ea095Bc443F1Cb9621c54A3db1D",
								WrappedTokenGateway:   "", // Not supported
								UiPoolDataProvider:    "", // Not supported
								Faucet:                "", // Not supported
								WrappedNative:         "0x4200000000000000000000000000000000000006",
								DebtAsset:             "", // Not supported
							},
						},
						V4: nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "0x00000BeEF055f7934784D6d81b6BC86665630dbA",
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		BSC: {
			RPCURL: "https://bnb-testnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             97,
				NativeSymbol:        "BNB",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      30 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0xae13d989daC2f0dEbFf460aC112a837C89BAa7cd",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "", // Not deployed
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "", // Not supported
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "", // Not supported
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x84b9B910527Ad5C03A9Ca831909E21e236EA7b06",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x143db3CEEfbdfe5631aDD3E50f7614B6ba708BA7",
							BTCUSD:          "0x5741306c21795FdCBb9b265Ea0255F499DFe515C",
							USDCUSD:         "0x90c069C4538adAc136E051052E14c1cD799C41B7",
							LINKUSD:         "0x1B329402Cb1825C6F30A0d92aB9E2862BE47333f",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0xDA3b641D438362C440Ac5458c57e00a712b66700",
							Wrapper:     "0x471506e6ADED0b9811D05B8cAc8Db25eE839Ac94",
							KeyHash:     "0x8596b430971ac45bdf6088665b9ad8e8630c9d5049ab54b14dff711bee7c0e26",
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "0x0000000000000000000000000000000000002002",
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Celo: {
			RPCURL: "https://celo-sepolia.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             11142220,
				NativeSymbol:        "CELO",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "", // Not supported
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "", // Not supported
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "", // Not supported
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "", // Not supported
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "", // Not supported
							BTCUSD:          "", // Not supported
							USDCUSD:         "", // Not supported
							LINKUSD:         "", // Not supported
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Ethereum: {
			RPCURL: "https://eth-sepolia.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             11155111,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: time.Second,
				ReceiptTimeout:      2 * time.Minute,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0xfff9976782d46cc05630d1f6ebab18b2324d6b14",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0xF62c03E08ada871A0bEb309762E260a7a6a880E6",
							Router:  "0xeE567Fe1712Faf6149d80dA1E6934E354124CfE3",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x0227628f3F023bb0B980b67D528571c95c6DaC1c",
							Router:  "0x3bFA4769FB09eefC5a80d6E87c3B9C650f7Ae48E",
							Quoter:  "0xEd1f6473345F45b75F8179591dd5bA1888cf2FB3",
							NFPM:    "0x1238536071E1c677A632429e3655c799b22cDA52",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0xE03A1074c86CFeDd5C142C4F04F1a1536e203543",
							PositionManager:         "0x429ba70129df741B2Ca2a85BC3A2a3328e5c09b4",
							StateView:               "0xE1Dd9c3fA50EDB962E442f60DfBc432e24537E4C",
							Quoter:                  "0x68aFa8b853cAa7a2D40B0F6AEE5C4DbC147C8244",
							PoolSwapTest:            "0x9B6b46e2c869aa39918Db7f52f5557FE577B6eEe",
							PoolModifyLiquidityTest: "0x0C478023803a644c94c4CE1C1e7b9A087e411B0A",
						},
						UniversalRouter: "0x7E4f6c5e954Da5c61B3423D81E2277431Ac043f3",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x779877A7B0D9E8603169DdbD7836e478b4624789",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x694AA1769357215DE4FAC081bf1f309aDC325306",
							BTCUSD:          "0x1b44F3514812d835EB1BDB0acB33d3fA3351Ee43",
							USDCUSD:         "0xA2F78ab2355fe2f984D808B5CeE7FD0A93D5270E",
							LINKUSD:         "0xc59E3633BAAC79493d908e63626716e204A45EdF",
							LINKETH:         "0x42585eD362B3f1BCa95c640FdFf35Ef899212734",
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x9DdfaCa8183c41ad55329BdeeD9F6A8d53168B1B",
							Wrapper:     "0x195f15F2d49d693cE265b4fB0fdDbE15b1850Cc1",
							KeyHash:     "0x787d74caea10b2b357790d5b5247c2f63d1d91572a9846f780606e4d953677ae",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x0BF3dE8c5D3e8A2B34D2BEeB17ABfCeBaf363A59",
							OnRamp:             "0x8dcf17f298c881A547D91ca4aA3C2AD7568C6777",
							ChainSelector:      16015286601757825753,
							TokenAdminRegistry: "0x95F29FEE11c5C55d26cCcf1DB6772DE953B37B82",
							WrappedNative:      "0x097D90c9d3E0B50Ca60e1ae45F6A81010f9FB534",
							BnM:                "0xFd57b4ddBf88a4e07fF4e34C487b99af2Fe82a05",
							USDC:               "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0xFd57b4ddBf88a4e07fF4e34C487b99af2Fe82a05", Acquire: "drip", Amount: "1000000000000000", ExtraArgs: 2},
								{Dest: Arbitrum, Token: "0x466d489b6d36e7e3b824ef491c225f5830e81cc1", Acquire: "drip", Amount: "1000000000000000", FeeToken: "0x779877A7B0D9E8603169DdbD7836e478b4624789", ExtraArgs: 3},
								{Dest: Base, Token: "0x318ef9d99a00d03f5e6c3f75d93e28b6d12ccc51", Acquire: "drip", Amount: "1000000000000000", ExtraArgs: 3},
								{Dest: Optimism, Token: "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238", Amount: "1000000", FeeToken: "0x779877A7B0D9E8603169DdbD7836e478b4624789", ExtraArgs: 3},
								{Dest: Optimism, FeeToken: "0x097D90c9d3E0B50Ca60e1ae45F6A81010f9FB534", Data: "go-evmkit ccip data", ToReceiver: true, ExtraArgs: 3, GasLimit: 200000},
								{Dest: Arbitrum, Token: "0xFd57b4ddBf88a4e07fF4e34C487b99af2Fe82a05", Acquire: "drip", Amount: "1000000000000000", Data: "go-evmkit ccip token and data", ToReceiver: true, ExtraArgs: 1, GasLimit: 300000},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3Sepolia",
							PoolAddressesProvider: "0x012bAC54348C0E635dCAc9D5FB99f06F24136C9A",
							Pool:                  "0x6Ae43d3271ff6888e7Fc43Fd7321a503ff738951",
							WrappedTokenGateway:   "0x387d311e47e80b498169e6fb51d3193167d89F7D",
							UiPoolDataProvider:    "0x69529987FA4A075D0C00B0128fa848dc9ebbE9CE",
							Faucet:                "0xC959483DBa39aa9E78757139af0e9a2EDEb3f42D",
							WrappedNative:         "0xC558DBdd856501FCd9aaF1E62eae57A9F0629a3c",
							DebtAsset:             "0xFF34B3d4Aee8ddCd6F9AFFFB6Fe49bD371b8a357",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "0x4AE8f648B1Ec892B6cc68C89cc088583964d08bE",
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "0x00000000000C2E074eC69A0dFb2997BA6C7d2e1e",
						ReverseRegistrar:               "0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6",
						UniversalResolver:              "0xeEeEEEeE14D718C2B47D9923Deab1335E144EeEe",
						ETHRegistrar:                   "0xcb652d346b20cddeccae9083bcf4b3a0a7999e4c",
						PermissionedResolver:           "0x2d686e0a740e7bae291e2ebb342f0222a1ccfe9c",
						DefaultReverseRegistrar:        "0x4F382928805ba0e23B30cFB75fC9E848e82DFD47",
						ReverseRegistrarAdapter:        "0xd882ee8e4fae38eb6ba86dfb7c858c57a7548550",
						DefaultReverseRegistrarAdapter: "0x5acba9ec61155bb73399fd10db66dd480419b9fa",
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "0x1deb5c9fbaeeaf507a812c955c62f456f439561c",
						UnlockedMigrationController:    "0x2ef97622168416501795149d14ca7c7ae9f5bd47",
						LockedMigrationController:      "0x9d922711a70a824c56aeebf23cee08b016779d7f",
						MigrationHelper:                "0x20abfac81b953bf291422e167bd30de978c9a0af",
						VerifiableFactory:              "0x85dd30ad2f0ab38a1e30512ca086f2b64c37ec2e",
						UserRegistry:                   "0xfbf40d9eb1938c88609144c0307343a0ff42d1f1",
						UserRegistryFactory:            "0x85dd30ad2f0ab38a1e30512ca086f2b64c37ec2e",
						PaymentToken:                   "0xf1ec463d35890e30a0cc58250db3d10da59966d6",
					},
				},
			},
		},
		HyperEVM: {
			RPCURL: "https://hyperliquid-testnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             998,
				NativeSymbol:        "HYPE",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x5555555555555555555555555555555555555555",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "", // Not supported
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "", // Not supported
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xDD311DBec8A24EdFabf5F985845a75F42e8f9544",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "", // Not supported
							BTCUSD:          "", // Not supported
							USDCUSD:         "", // Not supported
							LINKUSD:         "", // Not supported
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Monad: {
			RPCURL: "https://monad-testnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             10143,
				NativeSymbol:        "MON",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0xFb8bf4c1CC7a94c73D209a149eA2AbEa852BC541",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "", // Not supported: the docs address has no code
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "", // Not supported
							BTCUSD:          "", // Not supported
							USDCUSD:         "", // Not supported
							LINKUSD:         "", // Not supported
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "0x0000000000000000000000000000000000001000",
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Optimism: {
			RPCURL: "https://opt-sepolia.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             11155420,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x4200000000000000000000000000000000000006",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "0x8CE191193D15ea94e11d327b4c7ad8bbE520f6aF",
							Router:  "", // Not supported
							Quoter:  "0x0FBEa6cf957d95ee9313490050F6A0DA68039404",
							NFPM:    "0xdA75cEf1C93078e8b736FCA5D5a30adb97C8957d",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xE4aB69C077896252FAFBD49EFD26B5D171A32410",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0x61Ec26aA57019C486B10502285c5A3D4A4750AD7",
							BTCUSD:          "0x3015aa11f5c2D4Bd0f891E708C8927961b38cE7D",
							USDCUSD:         "0x6e44e50E3cc14DD16e01C590DC1d7020cb36eD4C",
							LINKUSD:         "0x53f91dA33120F44893CB896b12a83551DEDb31c6",
							LINKETH:         "0x98EeB02BC20c5e7079983e8F0D0D839dFc8F74fA",
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x02667f44a6a44E4BDddCF80e724512Ad3426B17d",
							Wrapper:     "0xA8A278BF534BCa72eFd6e6C9ac573E98c21A6171",
							KeyHash:     "0xc3d5bc4d5600fa71f7a50b9ad841f14f24f9ca4236fd00bdb5fda56b052b28a4",
						},
						CCIP: ChainlinkCCIPAddressBook{
							Router:             "0x114A20A10b43D4115e5aeef7345a1A71d2a60C57",
							OnRamp:             "0x34D8928CdB7701cBCb828FAA76Ab9CEF33E0443a",
							ChainSelector:      5224473277236331295,
							TokenAdminRegistry: "0x1d702b1FA12F347f0921C722f9D9166F00DEB67A",
							WrappedNative:      "0x4200000000000000000000000000000000000006",
							BnM:                "0x8aF4204e30565DF93352fE8E1De78925F6664dA7",
							USDC:               "0x5fd84259d66Cd46123540766Be93DFE6D43130D7",
							Sends: []ChainlinkCCIPSend{
								{Dest: Base, Token: "0x8aF4204e30565DF93352fE8E1De78925F6664dA7", Acquire: "drip", Amount: "1000000000000000", FeeToken: "0xE4aB69C077896252FAFBD49EFD26B5D171A32410", ExtraArgs: 2},
								{Dest: Arbitrum, Token: "0x5fd84259d66Cd46123540766Be93DFE6D43130D7", Amount: "1000000", FeeToken: "0x4200000000000000000000000000000000000006", ExtraArgs: 3},
								{Dest: Arbitrum, Token: "0x4200000000000000000000000000000000000006", Acquire: "deposit", Amount: "1000000000000000", ExtraArgs: 3},
								{Dest: Ethereum, Token: "0x8aF4204e30565DF93352fE8E1De78925F6664dA7", Acquire: "drip", Amount: "1000000000000000", Data: "go-evmkit ccip token and data", ToReceiver: true, ExtraArgs: 3, GasLimit: 300000},
							},
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "AaveV3OptimismSepolia",
							PoolAddressesProvider: "0x36616cf17557639614c1cdDb356b1B83fc0B2132",
							Pool:                  "0xb50201558B00496A145fE76f7424749556E326D8",
							WrappedTokenGateway:   "0x589750BA8aF186cE5B55391B0b7148cAD43a1619",
							UiPoolDataProvider:    "0x86E2938daE289763D4e09a7e42c5cCcA62Cf9809",
							Faucet:                "", // Not supported
							WrappedNative:         "0x4200000000000000000000000000000000000006",
							DebtAsset:             "0x4200000000000000000000000000000000000006",
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "0x00000BeEF055f7934784D6d81b6BC86665630dbA",
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Polygon: {
			RPCURL: "https://polygon-amoy.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             80002,
				NativeSymbol:        "POL",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x360ad4f9a9A8EFe9A8DCB5f461c4Cc1047E1Dcf9",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "", // Not supported
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "", // Not verified
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0x0Fd9e8d3aF1aaee056EB9e802c3A762a667b1904",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0xF0d50568e3A7e8259E16663972b11910F89BD8e7",
							BTCUSD:          "0xe7656e23fE8077D438aEfbec2fAbDf2D8e070C4f",
							USDCUSD:         "0x1b8739bB4CdF0089d07097A9Ae5Bd274b29C6F16",
							LINKUSD:         "0xc2e2848e28B9fE430Ab44F55a8437a33802a219C",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "0x343300b5d84D444B2ADc9116FEF1bED02BE49Cf2",
							Wrapper:     "0x6e6c366a1cd1F92ba87Fd6f96F743B0e6c967Bf0",
							KeyHash:     "0x816bedba8a50b294e5cbd47842baf240c2385f2eaf719edbd4f250a137a8c899",
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Robinhood: {
			RPCURL: "https://robinhood-testnet.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             46630,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x7943e237c7F95DA44E0301572D358911207852Fa",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "0x4Cd241E8d1510e30b2076397afc7508Ae59C66c9",
					Simple7702AccountV09:    "0xa46cc63eBF4Bd77888AA327837d20b23A63a56B5",
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "0x55649E01B5Df198D18D95b5cc5051630cfD45564",
					ERC6538Registry:         "0x6538E6bf4B0eBd30A8Ea093027Ac2422ce5d6538",
					ERC6551Registry:         "0x000000006551c19487814612e58FE06813775758",
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
						},
						V3: UniswapV3AddressBook{
							Factory: "", // Not supported
							Router:  "", // Not supported
							Quoter:  "", // Not supported
							NFPM:    "", // Not supported
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "", // Not supported
							PositionManager:         "", // Not supported
							StateView:               "", // Not supported
							Quoter:                  "", // Not supported
							PoolSwapTest:            "", // Not supported
							PoolModifyLiquidityTest: "", // Not supported
						},
						UniversalRouter: "", // Not supported
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xD610B8f58689de7755947C05342A2DFaC30ebD57",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "", // Not supported
							BTCUSD:          "", // Not supported
							USDCUSD:         "", // Not supported
							LINKUSD:         "", // Not supported
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
		Unichain: {
			RPCURL: "https://unichain-sepolia.g.alchemy.com/v2/%s",
			Constant: ChainConstants{
				ChainID:             1301,
				NativeSymbol:        "ETH",
				NativeDecimals:      18,
				ReceiptPollInterval: 500 * time.Millisecond,
				ReceiptTimeout:      10 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:               "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory:            "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:                    "0x4200000000000000000000000000000000000006",
					Permit2:                 "0x000000000022D473030F116dDEE9F6B43aC78BA3",
					EntryPointV08:           "0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108",
					EntryPointV09:           "0x433709009B8330FDa32311DF1C2AFA402eD8D009",
					Simple7702Account:       "", // Not supported
					Simple7702AccountV09:    "", // Not supported
					SimpleAccountFactoryV08: "0x13E9ed32155810FDbd067D4522C492D6f68E5944",
					ERC5564Announcer:        "", // Not supported
					ERC6538Registry:         "", // Not supported
					ERC6551Registry:         "", // Not supported
				},
				Protocol: ProtocolAddressBook{
					Uniswap: UniswapAddressBook{
						V2: UniswapV2AddressBook{
							Factory: "0x5C69bEe701ef814a2B6a3EDD4B1652CB9cc5aA6f",
							Router:  "0x6e8C9D62A16419357eA998229126D2fD6B1CCfbF",
						},
						V3: UniswapV3AddressBook{
							Factory: "0x1F98431c8aD98523631AE4a59f267346ea31F984",
							Router:  "0xd1AAE39293221B77B0C71fBD6dCb7Ea29Bb5B166",
							Quoter:  "0x6Dd37329A1A225a6Fca658265D460423DCafBF89",
							NFPM:    "0xB7F724d6dDDFd008eFf5cc2834edDE5F9eF0d075",
						},
						V4: UniswapV4AddressBook{
							PoolManager:             "0x00B036B58a818B1BC34d502D3fE730Db729e62AC",
							PositionManager:         "0xf969Aee60879C54bAAed9F3eD26147Db216Fd664",
							StateView:               "0xc199F1072a74D4e905ABa1A84d9a45E2546B6222",
							Quoter:                  "0x572B9cDBcd8c2b8F3Fe849B9d250F35284455d7f",
							PoolSwapTest:            "0x9140a78c1A137c7fF1c151EC8231272aF78a99A4",
							PoolModifyLiquidityTest: "0x5fa728C0A5cfd51BEe4B060773f50554c0C8A7AB",
						},
						UniversalRouter: "0xDf38F24fE153761634Be942F9d859f3DBA857E95",
						Calibur:         "0x000000005c84F8Fd50b21CAC312528A64437030e",
					},
					Chainlink: ChainlinkAddressBook{
						LINK: "0xda40816f278Cd049c137F6612822D181065EBfB4",
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:          "0xd9c93081210dFc33326B2af4C2c11848095E6a9a",
							BTCUSD:          "0x2AF69319fACBbc1ad77d56538B35c1f9FFe86dEF",
							USDCUSD:         "0x25DdD2fEd0d51fe79d292Da47dd9f10AbdB4b3EC",
							LINKUSD:         "0x331b7521a8985dbDdA5CF4FCDB57EC25465C55cB",
							LINKETH:         "", // Not supported
							SequencerUptime: "", // Not supported
						},
						VRF: ChainlinkVRFAddressBook{
							Coordinator: "", // Not supported
							Wrapper:     "", // Not supported
							KeyHash:     "", // Not supported
						},
					},
					Aave: AaveAddressBook{
						SafetyModule: AaveSafetyModuleAddressBook{
							AAVE:       "", // Not supported
							StakedAave: "", // Not supported
						},
						Umbrella: AaveUmbrellaAddressBook{
							Umbrella:          "", // Not supported
							RewardsController: "", // Not supported
							BatchHelper:       "", // Not supported
							StkWETH:           "", // Not supported
							StkUSDC:           "", // Not supported
						},
						SGho: AaveSGhoAddressBook{
							GHO:  "", // Not supported
							SGho: "", // Not supported
						},
						GSM: AaveGSMAddressBook{
							Registry: "", // Not supported
							USDC:     "", // Not supported
							USDT:     "", // Not supported
						},
						V3: AaveV3AddressBook{
							Market:                "", // Not supported
							PoolAddressesProvider: "", // Not supported
							Pool:                  "", // Not supported
							WrappedTokenGateway:   "", // Not supported
							UiPoolDataProvider:    "", // Not supported
							Faucet:                "", // Not supported
							WrappedNative:         "", // Not supported
							DebtAsset:             "", // Not supported
						},
						V3Markets: nil, // Not supported
						V4:        nil, // Not supported
					},
					Lido: LidoAddressBook{
						Locator:         "", // Not supported
						StETH:           "", // Not supported
						WstETH:          "", // Not supported
						WithdrawalQueue: "", // Not supported
					},
					Morpho: MorphoAddressBook{
						Blue:                     "", // Not supported
						AdaptiveCurveIRM:         "", // Not supported
						ChainlinkOracleV2Factory: "", // Not supported
						VaultV2Factory:           "", // Not supported
						PublicAllocator:          "", // Not supported
						Midnight:                 "", // Not supported
						VaultBundlesV1:           "", // Not supported
						VaultExitBundlesV1:       "", // Not supported
						BlueBundlesV1:            "", // Not supported
						MidnightBundlesV2:        "", // Not supported
						VaultV2:                  "", // Not supported
						BlueMarket:               "", // Not supported
						MidnightMarket:           "", // Not supported
						MidnightMaturedMarket:    "", // Not supported
					},
					Merkl: MerklAddressBook{
						Distributor: "", // Not supported
					},
					Ethena: EthenaAddressBook{
						USDe:       "", // Not supported
						StakedUSDe: "", // Not supported
						Silo:       "", // Not supported
						SwapToken:  "", // Not supported
					},
					RocketPool: RocketPoolAddressBook{
						Storage: "", // Not supported
						RETH:    "", // Not supported
					},
					EtherFi: EtherFiAddressBook{
						LiquidityPool:      "", // Not supported
						EETH:               "", // Not supported
						WeETH:              "", // Not supported
						WithdrawRequestNFT: "", // Not supported
					},
					BSC: BSCAddressBook{
						StakeHub: "", // Not supported
					},
					Polygon: PolygonAddressBook{
						StakeManager: "", // Not supported
					},
					Benqi: BenqiAddressBook{
						SAVAX: "", // Not supported
					},
					Monad: MonadAddressBook{
						Staking: "", // Not supported
					},
					Kinetiq: KinetiqAddressBook{
						StakingManager: "", // Not supported
					},
					Kelp: KelpAddressBook{
						DepositPool:       "", // Not supported
						WithdrawalManager: "", // Not supported
						Oracle:            "", // Not supported
						Config:            "", // Not supported
						RSETH:             "", // Not supported
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
					},
					ENS: ENSAddressBook{
						Registry:                       "", // Not supported
						ReverseRegistrar:               "", // Not supported
						UniversalResolver:              "", // Not supported
						ETHRegistrar:                   "", // Not supported
						PermissionedResolver:           "", // Not supported
						DefaultReverseRegistrar:        "", // Not supported
						ReverseRegistrarAdapter:        "", // Not supported
						DefaultReverseRegistrarAdapter: "", // Not supported
						L2ReverseRegistrar:             "", // Not supported
						ETHRenewerV1:                   "", // Not supported
						UnlockedMigrationController:    "", // Not supported
						LockedMigrationController:      "", // Not supported
						MigrationHelper:                "", // Not supported
						VerifiableFactory:              "", // Not supported
						UserRegistry:                   "", // Not supported
						UserRegistryFactory:            "", // Not supported
						PaymentToken:                   "", // Not supported
					},
				},
			},
		},
	},
}

const (
	// ERC20ByteCodeHex is OpenZeppelin's ERC20 plus mint/burn, constructor(name, symbol, decimals).
	ERC20ByteCodeHex = "0x60a060405234801561000f575f5ffd5b506040516114e73803806114e7833981810160405281019061003191906101ee565b828281600390816100429190610497565b5080600490816100529190610497565b5050508060ff1660808160ff1681525050505050610566565b5f604051905090565b5f5ffd5b5f5ffd5b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6100ca82610084565b810181811067ffffffffffffffff821117156100e9576100e8610094565b5b80604052505050565b5f6100fb61006b565b905061010782826100c1565b919050565b5f67ffffffffffffffff82111561012657610125610094565b5b61012f82610084565b9050602081019050919050565b8281835e5f83830152505050565b5f61015c6101578461010c565b6100f2565b90508281526020810184848401111561017857610177610080565b5b61018384828561013c565b509392505050565b5f82601f83011261019f5761019e61007c565b5b81516101af84826020860161014a565b91505092915050565b5f60ff82169050919050565b6101cd816101b8565b81146101d7575f5ffd5b50565b5f815190506101e8816101c4565b92915050565b5f5f5f6060848603121561020557610204610074565b5b5f84015167ffffffffffffffff81111561022257610221610078565b5b61022e8682870161018b565b935050602084015167ffffffffffffffff81111561024f5761024e610078565b5b61025b8682870161018b565b925050604061026c868287016101da565b9150509250925092565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f60028204905060018216806102c457607f821691505b6020821081036102d7576102d6610280565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026103397fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff826102fe565b61034386836102fe565b95508019841693508086168417925050509392505050565b5f819050919050565b5f819050919050565b5f61038761038261037d8461035b565b610364565b61035b565b9050919050565b5f819050919050565b6103a08361036d565b6103b46103ac8261038e565b84845461030a565b825550505050565b5f5f905090565b6103cb6103bc565b6103d6818484610397565b505050565b5f5b828110156103fc576103f15f8284016103c3565b6001810190506103dd565b505050565b601f82111561044f578282111561044e5761041b816102dd565b610424836102ef565b61042d856102ef565b602086101561043a575f90505b808301610449828403826103db565b505050505b5b505050565b5f82821c905092915050565b5f61046f5f1984600802610454565b1980831691505092915050565b5f6104878383610460565b9150826002028217905092915050565b6104a082610276565b67ffffffffffffffff8111156104b9576104b8610094565b5b6104c382546102ad565b6104ce828285610401565b5f60209050601f8311600181146104ff575f84156104ed578287015190505b6104f7858261047c565b86555061055e565b601f19841661050d866102dd565b5f5b828110156105345784890151825560018201915060208501945060208101905061050f565b86831015610551578489015161054d601f891682610460565b8355505b6001600288020188555050505b505050505050565b608051610f6961057e5f395f6103370152610f695ff3fe608060405234801561000f575f5ffd5b50600436106100a7575f3560e01c806340c10f191161006f57806340c10f191461016557806370a082311461018157806395d89b41146101b15780639dc29fac146101cf578063a9059cbb146101eb578063dd62ed3e1461021b576100a7565b806306fdde03146100ab578063095ea7b3146100c957806318160ddd146100f957806323b872dd14610117578063313ce56714610147575b5f5ffd5b6100b361024b565b6040516100c09190610be2565b60405180910390f35b6100e360048036038101906100de9190610c93565b6102db565b6040516100f09190610ceb565b60405180910390f35b6101016102fd565b60405161010e9190610d13565b60405180910390f35b610131600480360381019061012c9190610d2c565b610306565b60405161013e9190610ceb565b60405180910390f35b61014f610334565b60405161015c9190610d97565b60405180910390f35b61017f600480360381019061017a9190610c93565b61035b565b005b61019b60048036038101906101969190610db0565b610369565b6040516101a89190610d13565b60405180910390f35b6101b96103ae565b6040516101c69190610be2565b60405180910390f35b6101e960048036038101906101e49190610c93565b61043e565b005b61020560048036038101906102009190610c93565b61044c565b6040516102129190610ceb565b60405180910390f35b61023560048036038101906102309190610ddb565b61046e565b6040516102429190610d13565b60405180910390f35b60606003805461025a90610e46565b80601f016020809104026020016040519081016040528092919081815260200182805461028690610e46565b80156102d15780601f106102a8576101008083540402835291602001916102d1565b820191905f5260205f20905b8154815290600101906020018083116102b457829003601f168201915b5050505050905090565b5f5f6102e56104f0565b90506102f28185856104f7565b600191505092915050565b5f600254905090565b5f5f6103106104f0565b905061031d858285610509565b61032885858561059c565b60019150509392505050565b5f7f0000000000000000000000000000000000000000000000000000000000000000905090565b610365828261068c565b5050565b5f5f5f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050919050565b6060600480546103bd90610e46565b80601f01602080910402602001604051908101604052809291908181526020018280546103e990610e46565b80156104345780601f1061040b57610100808354040283529160200191610434565b820191905f5260205f20905b81548152906001019060200180831161041757829003601f168201915b5050505050905090565b610448828261070b565b5050565b5f5f6104566104f0565b905061046381858561059c565b600191505092915050565b5f60015f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905092915050565b5f33905090565b610504838383600161078a565b505050565b5f610514848461046e565b90507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8110156105965781811015610587578281836040517ffb8f41b200000000000000000000000000000000000000000000000000000000815260040161057e93929190610e85565b60405180910390fd5b61059584848484035f61078a565b5b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff160361060c575f6040517f96c6fd1e0000000000000000000000000000000000000000000000000000000081526004016106039190610eba565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff160361067c575f6040517fec442f050000000000000000000000000000000000000000000000000000000081526004016106739190610eba565b60405180910390fd5b610687838383610959565b505050565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff16036106fc575f6040517fec442f050000000000000000000000000000000000000000000000000000000081526004016106f39190610eba565b60405180910390fd5b6107075f8383610959565b5050565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff160361077b575f6040517f96c6fd1e0000000000000000000000000000000000000000000000000000000081526004016107729190610eba565b60405180910390fd5b610786825f83610959565b5050565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff16036107fa575f6040517fe602df050000000000000000000000000000000000000000000000000000000081526004016107f19190610eba565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff160361086a575f6040517f94280d620000000000000000000000000000000000000000000000000000000081526004016108619190610eba565b60405180910390fd5b8160015f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20819055508015610953578273ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b9258460405161094a9190610d13565b60405180910390a35b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff16036109a9578060025f82825461099d9190610f00565b92505081905550610a77565b5f5f5f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905081811015610a32578381836040517fe450d38c000000000000000000000000000000000000000000000000000000008152600401610a2993929190610e85565b60405180910390fd5b8181035f5f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2081905550505b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610abe578060025f8282540392505081905550610b08565b805f5f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f82825401925050819055505b8173ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051610b659190610d13565b60405180910390a3505050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f610bb482610b72565b610bbe8185610b7c565b9350610bce818560208601610b8c565b610bd781610b9a565b840191505092915050565b5f6020820190508181035f830152610bfa8184610baa565b905092915050565b5f5ffd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f610c2f82610c06565b9050919050565b610c3f81610c25565b8114610c49575f5ffd5b50565b5f81359050610c5a81610c36565b92915050565b5f819050919050565b610c7281610c60565b8114610c7c575f5ffd5b50565b5f81359050610c8d81610c69565b92915050565b5f5f60408385031215610ca957610ca8610c02565b5b5f610cb685828601610c4c565b9250506020610cc785828601610c7f565b9150509250929050565b5f8115159050919050565b610ce581610cd1565b82525050565b5f602082019050610cfe5f830184610cdc565b92915050565b610d0d81610c60565b82525050565b5f602082019050610d265f830184610d04565b92915050565b5f5f5f60608486031215610d4357610d42610c02565b5b5f610d5086828701610c4c565b9350506020610d6186828701610c4c565b9250506040610d7286828701610c7f565b9150509250925092565b5f60ff82169050919050565b610d9181610d7c565b82525050565b5f602082019050610daa5f830184610d88565b92915050565b5f60208284031215610dc557610dc4610c02565b5b5f610dd284828501610c4c565b91505092915050565b5f5f60408385031215610df157610df0610c02565b5b5f610dfe85828601610c4c565b9250506020610e0f85828601610c4c565b9150509250929050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680610e5d57607f821691505b602082108103610e7057610e6f610e19565b5b50919050565b610e7f81610c25565b82525050565b5f606082019050610e985f830186610e76565b610ea56020830185610d04565b610eb26040830184610d04565b949350505050565b5f602082019050610ecd5f830184610e76565b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f610f0a82610c60565b9150610f1583610c60565b9250828201905080821115610f2d57610f2c610ed3565b5b9291505056fea264697066735822122049c38efc930a01957bf084f9c67bdda53452b282675854f0c07be3a52f60fb5e64736f6c63430008230033"

	// ERC721ByteCodeHex is OpenZeppelin's ERC721 plus mint/burn, constructor(name, symbol).
	ERC721ByteCodeHex = "0x608060405234801561000f575f5ffd5b50604051612452380380612452833981810160405281019061003191906101a8565b8181815f9081610041919061043f565b508060019081610051919061043f565b505050505061050e565b5f604051905090565b5f5ffd5b5f5ffd5b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6100ba82610074565b810181811067ffffffffffffffff821117156100d9576100d8610084565b5b80604052505050565b5f6100eb61005b565b90506100f782826100b1565b919050565b5f67ffffffffffffffff82111561011657610115610084565b5b61011f82610074565b9050602081019050919050565b8281835e5f83830152505050565b5f61014c610147846100fc565b6100e2565b90508281526020810184848401111561016857610167610070565b5b61017384828561012c565b509392505050565b5f82601f83011261018f5761018e61006c565b5b815161019f84826020860161013a565b91505092915050565b5f5f604083850312156101be576101bd610064565b5b5f83015167ffffffffffffffff8111156101db576101da610068565b5b6101e78582860161017b565b925050602083015167ffffffffffffffff81111561020857610207610068565b5b6102148582860161017b565b9150509250929050565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061026c57607f821691505b60208210810361027f5761027e610228565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026102e17fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff826102a6565b6102eb86836102a6565b95508019841693508086168417925050509392505050565b5f819050919050565b5f819050919050565b5f61032f61032a61032584610303565b61030c565b610303565b9050919050565b5f819050919050565b61034883610315565b61035c61035482610336565b8484546102b2565b825550505050565b5f5f905090565b610373610364565b61037e81848461033f565b505050565b5f5b828110156103a4576103995f82840161036b565b600181019050610385565b505050565b601f8211156103f757828211156103f6576103c381610285565b6103cc83610297565b6103d585610297565b60208610156103e2575f90505b8083016103f182840382610383565b505050505b5b505050565b5f82821c905092915050565b5f6104175f19846008026103fc565b1980831691505092915050565b5f61042f8383610408565b9150826002028217905092915050565b6104488261021e565b67ffffffffffffffff81111561046157610460610084565b5b61046b8254610255565b6104768282856103a9565b5f60209050601f8311600181146104a7575f8415610495578287015190505b61049f8582610424565b865550610506565b601f1984166104b586610285565b5f5b828110156104dc578489015182556001820191506020850194506020810190506104b7565b868310156104f957848901516104f5601f891682610408565b8355505b6001600288020188555050505b505050505050565b611f378061051b5f395ff3fe608060405234801561000f575f5ffd5b5060043610610109575f3560e01c80636352211e116100a057806395d89b411161006f57806395d89b41146102c5578063a22cb465146102e3578063b88d4fde146102ff578063c87b56dd1461031b578063e985e9c51461034b57610109565b80636352211e146102175780636a6278421461024757806370a082311461027757806375794a3c146102a757610109565b806323b872dd116100dc57806323b872dd146101a757806340c10f19146101c357806342842e0e146101df57806342966c68146101fb57610109565b806301ffc9a71461010d57806306fdde031461013d578063081812fc1461015b578063095ea7b31461018b575b5f5ffd5b61012760048036038101906101229190611717565b61037b565b604051610134919061175c565b60405180910390f35b61014561045c565b60405161015291906117e5565b60405180910390f35b61017560048036038101906101709190611838565b6104eb565b60405161018291906118a2565b60405180910390f35b6101a560048036038101906101a091906118e5565b610506565b005b6101c160048036038101906101bc9190611923565b61051c565b005b6101dd60048036038101906101d891906118e5565b61061b565b005b6101f960048036038101906101f49190611923565b610646565b005b61021560048036038101906102109190611838565b610665565b005b610231600480360381019061022c9190611838565b610671565b60405161023e91906118a2565b60405180910390f35b610261600480360381019061025c9190611973565b610682565b60405161026e91906119ad565b60405180910390f35b610291600480360381019061028c9190611973565b6106aa565b60405161029e91906119ad565b60405180910390f35b6102af610760565b6040516102bc91906119ad565b60405180910390f35b6102cd610766565b6040516102da91906117e5565b60405180910390f35b6102fd60048036038101906102f891906119f0565b6107f6565b005b61031960048036038101906103149190611b5a565b61080c565b005b61033560048036038101906103309190611838565b610831565b60405161034291906117e5565b60405180910390f35b61036560048036038101906103609190611bda565b610897565b604051610372919061175c565b60405180910390f35b5f7f80ac58cd000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916148061044557507f5b5e139f000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916145b80610455575061045482610925565b5b9050919050565b60605f805461046a90611c45565b80601f016020809104026020016040519081016040528092919081815260200182805461049690611c45565b80156104e15780601f106104b8576101008083540402835291602001916104e1565b820191905f5260205f20905b8154815290600101906020018083116104c457829003601f168201915b5050505050905090565b5f6104f58261098e565b506104ff82610a14565b9050919050565b6105188282610513610a4d565b610a54565b5050565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff160361058c575f6040517f64a0ae9200000000000000000000000000000000000000000000000000000000815260040161058391906118a2565b60405180910390fd5b5f61059f838361059a610a4d565b610a66565b90508373ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1614610615578382826040517f64283d7b00000000000000000000000000000000000000000000000000000000815260040161060c93929190611c75565b60405180910390fd5b50505050565b6106258282610c71565b60065481106106425760018161063b9190611cd7565b6006819055505b5050565b61066083838360405180602001604052805f81525061080c565b505050565b61066e81610d64565b50565b5f61067b8261098e565b9050919050565b5f60065f81548092919061069590611d0a565b9190505590506106a58282610c71565b919050565b5f5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff160361071b575f6040517f89c62b6400000000000000000000000000000000000000000000000000000000815260040161071291906118a2565b60405180910390fd5b60035f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050919050565b60065481565b60606001805461077590611c45565b80601f01602080910402602001604051908101604052809291908181526020018280546107a190611c45565b80156107ec5780601f106107c3576101008083540402835291602001916107ec565b820191905f5260205f20905b8154815290600101906020018083116107cf57829003601f168201915b5050505050905090565b610808610801610a4d565b8383610de6565b5050565b61081784848461051c565b61082b610822610a4d565b85858585610f4f565b50505050565b606061083c8261098e565b505f6108466110fb565b90505f8151116108645760405180602001604052805f81525061088f565b8061086e8461111b565b60405160200161087f929190611d8b565b6040516020818303038152906040525b915050919050565b5f60055f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16905092915050565b5f7f01ffc9a7000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916149050919050565b5f5f610999836111e5565b90505f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610a0b57826040517f7e273289000000000000000000000000000000000000000000000000000000008152600401610a0291906119ad565b60405180910390fd5b80915050919050565b5f60045f8381526020019081526020015f205f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050919050565b5f33905090565b610a61838383600161121e565b505050565b5f5f610a71846111e5565b90505f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1614610ab257610ab18184866113dd565b5b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1614610b3d57610af15f855f5f61121e565b600160035f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f82825403925050819055505b5f73ffffffffffffffffffffffffffffffffffffffff168573ffffffffffffffffffffffffffffffffffffffff1614610bbc57600160035f8773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f82825401925050819055505b8460025f8681526020019081526020015f205f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550838573ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef60405160405180910390a4809150509392505050565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610ce1575f6040517f64a0ae92000000000000000000000000000000000000000000000000000000008152600401610cd891906118a2565b60405180910390fd5b5f610ced83835f610a66565b90505f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1614610d5f575f6040517f73c6ac6e000000000000000000000000000000000000000000000000000000008152600401610d5691906118a2565b60405180910390fd5b505050565b5f610d705f835f610a66565b90505f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610de257816040517f7e273289000000000000000000000000000000000000000000000000000000008152600401610dd991906119ad565b60405180910390fd5b5050565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610e5657816040517f5b08ba18000000000000000000000000000000000000000000000000000000008152600401610e4d91906118a2565b60405180910390fd5b8060055f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055508173ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff167f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c3183604051610f42919061175c565b60405180910390a3505050565b5f8373ffffffffffffffffffffffffffffffffffffffff163b11156110f4578273ffffffffffffffffffffffffffffffffffffffff1663150b7a02868685856040518563ffffffff1660e01b8152600401610fad9493929190611e00565b6020604051808303815f875af1925050508015610fe857506040513d601f19601f82011682018060405250810190610fe59190611e5e565b60015b611069573d805f8114611016576040519150601f19603f3d011682016040523d82523d5f602084013e61101b565b606091505b505f81510361106157836040517f64a0ae9200000000000000000000000000000000000000000000000000000000815260040161105891906118a2565b60405180910390fd5b805160208201fd5b63150b7a0260e01b7bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916817bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916146110f257836040517f64a0ae920000000000000000000000000000000000000000000000000000000081526004016110e991906118a2565b60405180910390fd5b505b5050505050565b6060604051806060016040528060248152602001611ede60249139905090565b60605f6001611129846114a0565b0190505f8167ffffffffffffffff81111561114757611146611a36565b5b6040519080825280601f01601f1916602001820160405280156111795781602001600182028036833780820191505090505b5090505f82602083010190505b6001156111da578080600190039150507f3031323334353637383961626364656600000000000000000000000000000000600a86061a8153600a85816111cf576111ce611e89565b5b0494505f8503611186575b819350505050919050565b5f60025f8381526020019081526020015f205f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050919050565b808061125657505f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1614155b15611388575f6112658461098e565b90505f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff16141580156112cf57508273ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1614155b80156112e257506112e08184610897565b155b1561132457826040517fa9fbf51f00000000000000000000000000000000000000000000000000000000815260040161131b91906118a2565b60405180910390fd5b811561138657838573ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92560405160405180910390a45b505b8360045f8581526020019081526020015f205f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050505050565b6113e88383836115f1565b61149b575f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff160361145c57806040517f7e27328900000000000000000000000000000000000000000000000000000000815260040161145391906119ad565b60405180910390fd5b81816040517f177e802f000000000000000000000000000000000000000000000000000000008152600401611492929190611eb6565b60405180910390fd5b505050565b5f5f5f90507a184f03e93ff9f4daa797ed6e38ed64bf6a1f01000000000000000083106114fc577a184f03e93ff9f4daa797ed6e38ed64bf6a1f01000000000000000083816114f2576114f1611e89565b5b0492506040810190505b6d04ee2d6d415b85acef81000000008310611539576d04ee2d6d415b85acef8100000000838161152f5761152e611e89565b5b0492506020810190505b662386f26fc10000831061156857662386f26fc10000838161155e5761155d611e89565b5b0492506010810190505b6305f5e1008310611591576305f5e100838161158757611586611e89565b5b0492506008810190505b61271083106115b65761271083816115ac576115ab611e89565b5b0492506004810190505b606483106115d957606483816115cf576115ce611e89565b5b0492506002810190505b600a83106115e8576001810190505b80915050919050565b5f5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff16141580156116a857508273ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff16148061166957506116688484610897565b5b806116a757508273ffffffffffffffffffffffffffffffffffffffff1661168f83610a14565b73ffffffffffffffffffffffffffffffffffffffff16145b5b90509392505050565b5f604051905090565b5f5ffd5b5f5ffd5b5f7fffffffff0000000000000000000000000000000000000000000000000000000082169050919050565b6116f6816116c2565b8114611700575f5ffd5b50565b5f81359050611711816116ed565b92915050565b5f6020828403121561172c5761172b6116ba565b5b5f61173984828501611703565b91505092915050565b5f8115159050919050565b61175681611742565b82525050565b5f60208201905061176f5f83018461174d565b92915050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f6117b782611775565b6117c1818561177f565b93506117d181856020860161178f565b6117da8161179d565b840191505092915050565b5f6020820190508181035f8301526117fd81846117ad565b905092915050565b5f819050919050565b61181781611805565b8114611821575f5ffd5b50565b5f813590506118328161180e565b92915050565b5f6020828403121561184d5761184c6116ba565b5b5f61185a84828501611824565b91505092915050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61188c82611863565b9050919050565b61189c81611882565b82525050565b5f6020820190506118b55f830184611893565b92915050565b6118c481611882565b81146118ce575f5ffd5b50565b5f813590506118df816118bb565b92915050565b5f5f604083850312156118fb576118fa6116ba565b5b5f611908858286016118d1565b925050602061191985828601611824565b9150509250929050565b5f5f5f6060848603121561193a576119396116ba565b5b5f611947868287016118d1565b9350506020611958868287016118d1565b925050604061196986828701611824565b9150509250925092565b5f60208284031215611988576119876116ba565b5b5f611995848285016118d1565b91505092915050565b6119a781611805565b82525050565b5f6020820190506119c05f83018461199e565b92915050565b6119cf81611742565b81146119d9575f5ffd5b50565b5f813590506119ea816119c6565b92915050565b5f5f60408385031215611a0657611a056116ba565b5b5f611a13858286016118d1565b9250506020611a24858286016119dc565b9150509250929050565b5f5ffd5b5f5ffd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b611a6c8261179d565b810181811067ffffffffffffffff82111715611a8b57611a8a611a36565b5b80604052505050565b5f611a9d6116b1565b9050611aa98282611a63565b919050565b5f67ffffffffffffffff821115611ac857611ac7611a36565b5b611ad18261179d565b9050602081019050919050565b828183375f83830152505050565b5f611afe611af984611aae565b611a94565b905082815260208101848484011115611b1a57611b19611a32565b5b611b25848285611ade565b509392505050565b5f82601f830112611b4157611b40611a2e565b5b8135611b51848260208601611aec565b91505092915050565b5f5f5f5f60808587031215611b7257611b716116ba565b5b5f611b7f878288016118d1565b9450506020611b90878288016118d1565b9350506040611ba187828801611824565b925050606085013567ffffffffffffffff811115611bc257611bc16116be565b5b611bce87828801611b2d565b91505092959194509250565b5f5f60408385031215611bf057611bef6116ba565b5b5f611bfd858286016118d1565b9250506020611c0e858286016118d1565b9150509250929050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680611c5c57607f821691505b602082108103611c6f57611c6e611c18565b5b50919050565b5f606082019050611c885f830186611893565b611c95602083018561199e565b611ca26040830184611893565b949350505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f611ce182611805565b9150611cec83611805565b9250828201905080821115611d0457611d03611caa565b5b92915050565b5f611d1482611805565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203611d4657611d45611caa565b5b600182019050919050565b5f81905092915050565b5f611d6582611775565b611d6f8185611d51565b9350611d7f81856020860161178f565b80840191505092915050565b5f611d968285611d5b565b9150611da28284611d5b565b91508190509392505050565b5f81519050919050565b5f82825260208201905092915050565b5f611dd282611dae565b611ddc8185611db8565b9350611dec81856020860161178f565b611df58161179d565b840191505092915050565b5f608082019050611e135f830187611893565b611e206020830186611893565b611e2d604083018561199e565b8181036060830152611e3f8184611dc8565b905095945050505050565b5f81519050611e58816116ed565b92915050565b5f60208284031215611e7357611e726116ba565b5b5f611e8084828501611e4a565b91505092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601260045260245ffd5b5f604082019050611ec95f830185611893565b611ed6602083018461199e565b939250505056fe68747470733a2f2f65766d6b69742d66697874757265732e746573742f6572633732312fa2646970667358221220e20a1ef0e04f61cf6dffab4e6246cc65315b37433e63f53cecb31a0e6209b8ee64736f6c63430008230033"

	// ERC1155ByteCodeHex is OpenZeppelin's ERC1155 plus mint/mintBatch/burn/burnBatch, constructor(uri).
	ERC1155ByteCodeHex = "0x608060405234801561000f575f5ffd5b5060405161272f38038061272f833981810160405281019061003191906101a8565b806100418161004860201b60201c565b50506104df565b80600290816100579190610410565b5050565b5f604051905090565b5f5ffd5b5f5ffd5b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6100ba82610074565b810181811067ffffffffffffffff821117156100d9576100d8610084565b5b80604052505050565b5f6100eb61005b565b90506100f782826100b1565b919050565b5f67ffffffffffffffff82111561011657610115610084565b5b61011f82610074565b9050602081019050919050565b8281835e5f83830152505050565b5f61014c610147846100fc565b6100e2565b90508281526020810184848401111561016857610167610070565b5b61017384828561012c565b509392505050565b5f82601f83011261018f5761018e61006c565b5b815161019f84826020860161013a565b91505092915050565b5f602082840312156101bd576101bc610064565b5b5f82015167ffffffffffffffff8111156101da576101d9610068565b5b6101e68482850161017b565b91505092915050565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061023d57607f821691505b6020821081036102505761024f6101f9565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026102b27fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82610277565b6102bc8683610277565b95508019841693508086168417925050509392505050565b5f819050919050565b5f819050919050565b5f6103006102fb6102f6846102d4565b6102dd565b6102d4565b9050919050565b5f819050919050565b610319836102e6565b61032d61032582610307565b848454610283565b825550505050565b5f5f905090565b610344610335565b61034f818484610310565b505050565b5f5b828110156103755761036a5f82840161033c565b600181019050610356565b505050565b601f8211156103c857828211156103c75761039481610256565b61039d83610268565b6103a685610268565b60208610156103b3575f90505b8083016103c282840382610354565b505050505b5b505050565b5f82821c905092915050565b5f6103e85f19846008026103cd565b1980831691505092915050565b5f61040083836103d9565b9150826002028217905092915050565b610419826101ef565b67ffffffffffffffff81111561043257610431610084565b5b61043c8254610226565b61044782828561037a565b5f60209050601f831160018114610478575f8415610466578287015190505b61047085826103f5565b8655506104d7565b601f19841661048686610256565b5f5b828110156104ad57848901518255600182019150602085019450602081019050610488565b868310156104ca57848901516104c6601f8916826103d9565b8355505b6001600288020188555050505b505050505050565b612243806104ec5f395ff3fe608060405234801561000f575f5ffd5b50600436106100b1575f3560e01c80636b20c4541161006f5780636b20c454146101ad578063a22cb465146101c9578063d81d0a15146101e5578063e985e9c514610201578063f242432a14610231578063f5298aca1461024d576100b1565b8062fdd58e146100b557806301ffc9a7146100e55780630e89341c14610115578063156e29f6146101455780632eb2c2d6146101615780634e1273f41461017d575b5f5ffd5b6100cf60048036038101906100ca9190611639565b610269565b6040516100dc9190611686565b60405180910390f35b6100ff60048036038101906100fa91906116f4565b6102be565b60405161010c9190611739565b60405180910390f35b61012f600480360381019061012a9190611752565b61039f565b60405161013c91906117ed565b60405180910390f35b61015f600480360381019061015a919061180d565b610431565b005b61017b60048036038101906101769190611a4d565b610450565b005b61019760048036038101906101929190611bd8565b6104f7565b6040516101a49190611d05565b60405180910390f35b6101c760048036038101906101c29190611d25565b610601565b005b6101e360048036038101906101de9190611dd7565b610611565b005b6101ff60048036038101906101fa9190611d25565b610627565b005b61021b60048036038101906102169190611e15565b610646565b6040516102289190611739565b60405180910390f35b61024b60048036038101906102469190611e53565b6106d4565b005b6102676004803603810190610262919061180d565b61077b565b005b5f5f5f8381526020019081526020015f205f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905092915050565b5f7fd9b67a26000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916148061038857507f0e89341c000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916145b8061039857506103978261078b565b5b9050919050565b6060600280546103ae90611f13565b80601f01602080910402602001604051908101604052809291908181526020018280546103da90611f13565b80156104255780601f106103fc57610100808354040283529160200191610425565b820191905f5260205f20905b81548152906001019060200180831161040857829003601f168201915b50505050509050919050565b61044b83838360405180602001604052805f8152506107f4565b505050565b5f610459610889565b90508073ffffffffffffffffffffffffffffffffffffffff168673ffffffffffffffffffffffffffffffffffffffff161415801561049e575061049c8682610646565b155b156104e25780866040517fe237d9220000000000000000000000000000000000000000000000000000000081526004016104d9929190611f52565b60405180910390fd5b6104ef8686868686610890565b505050505050565b6060815183511461054357815183516040517f5b05999100000000000000000000000000000000000000000000000000000000815260040161053a929190611f79565b60405180910390fd5b5f835167ffffffffffffffff81111561055f5761055e611861565b5b60405190808252806020026020018201604052801561058d5781602001602082028036833780820191505090505b5090505f5f90505b84518110156105f6576105cc6105b4828761098490919063ffffffff16565b6105c7838761099790919063ffffffff16565b610269565b8282815181106105df576105de611fa0565b5b602002602001018181525050806001019050610595565b508091505092915050565b61060c8383836109aa565b505050565b61062361061c610889565b8383610a3a565b5050565b61064183838360405180602001604052805f815250610ba3565b505050565b5f60015f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16905092915050565b5f6106dd610889565b90508073ffffffffffffffffffffffffffffffffffffffff168673ffffffffffffffffffffffffffffffffffffffff161415801561072257506107208682610646565b155b156107665780866040517fe237d92200000000000000000000000000000000000000000000000000000000815260040161075d929190611f52565b60405180910390fd5b6107738686868686610c26565b505050505050565b610786838383610d2c565b505050565b5f7f01ffc9a7000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916149050919050565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610864575f6040517f57f447ce00000000000000000000000000000000000000000000000000000000815260040161085b9190611fcd565b60405180910390fd5b5f5f6108708585610dce565b915091506108815f87848487610dfe565b505050505050565b5f33905090565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610900575f6040517f57f447ce0000000000000000000000000000000000000000000000000000000081526004016108f79190611fcd565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168573ffffffffffffffffffffffffffffffffffffffff1603610970575f6040517f01a835140000000000000000000000000000000000000000000000000000000081526004016109679190611fcd565b60405180910390fd5b61097d8585858585610dfe565b5050505050565b5f60208202602084010151905092915050565b5f60208202602084010151905092915050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610a1a575f6040517f01a83514000000000000000000000000000000000000000000000000000000008152600401610a119190611fcd565b60405180910390fd5b610a35835f848460405180602001604052805f815250610dfe565b505050565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610aaa575f6040517fced3e100000000000000000000000000000000000000000000000000000000008152600401610aa19190611fcd565b60405180910390fd5b8060015f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055508173ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff167f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c3183604051610b969190611739565b60405180910390a3505050565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610c13575f6040517f57f447ce000000000000000000000000000000000000000000000000000000008152600401610c0a9190611fcd565b60405180910390fd5b610c205f85858585610dfe565b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610c96575f6040517f57f447ce000000000000000000000000000000000000000000000000000000008152600401610c8d9190611fcd565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168573ffffffffffffffffffffffffffffffffffffffff1603610d06575f6040517f01a83514000000000000000000000000000000000000000000000000000000008152600401610cfd9190611fcd565b60405180910390fd5b5f5f610d128585610dce565b91509150610d238787848487610dfe565b50505050505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610d9c575f6040517f01a83514000000000000000000000000000000000000000000000000000000008152600401610d939190611fcd565b60405180910390fd5b5f5f610da88484610dce565b91509150610dc7855f848460405180602001604052805f815250610dfe565b5050505050565b60608060405191506001825283602083015260408201905060018152826020820152604081016040529250929050565b610e0a85858585610eaa565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1614610ea3575f610e46610889565b90506001845103610e92575f610e655f8661099790919063ffffffff16565b90505f610e7b5f8661099790919063ffffffff16565b9050610e8b83898985858961123d565b5050610ea1565b610ea08187878787876113ec565b5b505b5050505050565b8051825114610ef457815181516040517f5b059991000000000000000000000000000000000000000000000000000000008152600401610eeb929190611f79565b60405180910390fd5b5f610efd610889565b90505f5f90505b83518110156110fc575f610f21828661099790919063ffffffff16565b90505f610f37838661099790919063ffffffff16565b90505f73ffffffffffffffffffffffffffffffffffffffff168873ffffffffffffffffffffffffffffffffffffffff161461105a575f5f5f8481526020019081526020015f205f8a73ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205490508181101561100657888183856040517f03dee4c5000000000000000000000000000000000000000000000000000000008152600401610ffd9493929190611fe6565b60405180910390fd5b8181035f5f8581526020019081526020015f205f8b73ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2081905550505b5f73ffffffffffffffffffffffffffffffffffffffff168773ffffffffffffffffffffffffffffffffffffffff16146110ef57805f5f8481526020019081526020015f205f8973ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8282546110e79190612056565b925050819055505b5050806001019050610f04565b5060018351036111b7575f61111a5f8561099790919063ffffffff16565b90505f6111305f8561099790919063ffffffff16565b90508573ffffffffffffffffffffffffffffffffffffffff168773ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff167fc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f6285856040516111a8929190611f79565b60405180910390a45050611236565b8373ffffffffffffffffffffffffffffffffffffffff168573ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff167f4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb868660405161122d929190612089565b60405180910390a45b5050505050565b5f8473ffffffffffffffffffffffffffffffffffffffff163b11156113e4578373ffffffffffffffffffffffffffffffffffffffff1663f23a6e6187878686866040518663ffffffff1660e01b815260040161129d959493929190612110565b6020604051808303815f875af19250505080156112d857506040513d601f19601f820116820180604052508101906112d5919061217c565b60015b611359573d805f8114611306576040519150601f19603f3d011682016040523d82523d5f602084013e61130b565b606091505b505f81510361135157846040517f57f447ce0000000000000000000000000000000000000000000000000000000081526004016113489190611fcd565b60405180910390fd5b805160208201fd5b63f23a6e6160e01b7bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916817bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916146113e257846040517f57f447ce0000000000000000000000000000000000000000000000000000000081526004016113d99190611fcd565b60405180910390fd5b505b505050505050565b5f8473ffffffffffffffffffffffffffffffffffffffff163b1115611593578373ffffffffffffffffffffffffffffffffffffffff1663bc197c8187878686866040518663ffffffff1660e01b815260040161144c9594939291906121a7565b6020604051808303815f875af192505050801561148757506040513d601f19601f82011682018060405250810190611484919061217c565b60015b611508573d805f81146114b5576040519150601f19603f3d011682016040523d82523d5f602084013e6114ba565b606091505b505f81510361150057846040517f57f447ce0000000000000000000000000000000000000000000000000000000081526004016114f79190611fcd565b60405180910390fd5b805160208201fd5b63bc197c8160e01b7bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916817bffffffffffffffffffffffffffffffffffffffffffffffffffffffff19161461159157846040517f57f447ce0000000000000000000000000000000000000000000000000000000081526004016115889190611fcd565b60405180910390fd5b505b505050505050565b5f604051905090565b5f5ffd5b5f5ffd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6115d5826115ac565b9050919050565b6115e5816115cb565b81146115ef575f5ffd5b50565b5f81359050611600816115dc565b92915050565b5f819050919050565b61161881611606565b8114611622575f5ffd5b50565b5f813590506116338161160f565b92915050565b5f5f6040838503121561164f5761164e6115a4565b5b5f61165c858286016115f2565b925050602061166d85828601611625565b9150509250929050565b61168081611606565b82525050565b5f6020820190506116995f830184611677565b92915050565b5f7fffffffff0000000000000000000000000000000000000000000000000000000082169050919050565b6116d38161169f565b81146116dd575f5ffd5b50565b5f813590506116ee816116ca565b92915050565b5f60208284031215611709576117086115a4565b5b5f611716848285016116e0565b91505092915050565b5f8115159050919050565b6117338161171f565b82525050565b5f60208201905061174c5f83018461172a565b92915050565b5f60208284031215611767576117666115a4565b5b5f61177484828501611625565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f6117bf8261177d565b6117c98185611787565b93506117d9818560208601611797565b6117e2816117a5565b840191505092915050565b5f6020820190508181035f83015261180581846117b5565b905092915050565b5f5f5f60608486031215611824576118236115a4565b5b5f611831868287016115f2565b935050602061184286828701611625565b925050604061185386828701611625565b9150509250925092565b5f5ffd5b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b611897826117a5565b810181811067ffffffffffffffff821117156118b6576118b5611861565b5b80604052505050565b5f6118c861159b565b90506118d4828261188e565b919050565b5f67ffffffffffffffff8211156118f3576118f2611861565b5b602082029050602081019050919050565b5f5ffd5b5f61191a611915846118d9565b6118bf565b9050808382526020820190506020840283018581111561193d5761193c611904565b5b835b8181101561196657806119528882611625565b84526020840193505060208101905061193f565b5050509392505050565b5f82601f8301126119845761198361185d565b5b8135611994848260208601611908565b91505092915050565b5f5ffd5b5f67ffffffffffffffff8211156119bb576119ba611861565b5b6119c4826117a5565b9050602081019050919050565b828183375f83830152505050565b5f6119f16119ec846119a1565b6118bf565b905082815260208101848484011115611a0d57611a0c61199d565b5b611a188482856119d1565b509392505050565b5f82601f830112611a3457611a3361185d565b5b8135611a448482602086016119df565b91505092915050565b5f5f5f5f5f60a08688031215611a6657611a656115a4565b5b5f611a73888289016115f2565b9550506020611a84888289016115f2565b945050604086013567ffffffffffffffff811115611aa557611aa46115a8565b5b611ab188828901611970565b935050606086013567ffffffffffffffff811115611ad257611ad16115a8565b5b611ade88828901611970565b925050608086013567ffffffffffffffff811115611aff57611afe6115a8565b5b611b0b88828901611a20565b9150509295509295909350565b5f67ffffffffffffffff821115611b3257611b31611861565b5b602082029050602081019050919050565b5f611b55611b5084611b18565b6118bf565b90508083825260208201905060208402830185811115611b7857611b77611904565b5b835b81811015611ba15780611b8d88826115f2565b845260208401935050602081019050611b7a565b5050509392505050565b5f82601f830112611bbf57611bbe61185d565b5b8135611bcf848260208601611b43565b91505092915050565b5f5f60408385031215611bee57611bed6115a4565b5b5f83013567ffffffffffffffff811115611c0b57611c0a6115a8565b5b611c1785828601611bab565b925050602083013567ffffffffffffffff811115611c3857611c376115a8565b5b611c4485828601611970565b9150509250929050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b611c8081611606565b82525050565b5f611c918383611c77565b60208301905092915050565b5f602082019050919050565b5f611cb382611c4e565b611cbd8185611c58565b9350611cc883611c68565b805f5b83811015611cf8578151611cdf8882611c86565b9750611cea83611c9d565b925050600181019050611ccb565b5085935050505092915050565b5f6020820190508181035f830152611d1d8184611ca9565b905092915050565b5f5f5f60608486031215611d3c57611d3b6115a4565b5b5f611d49868287016115f2565b935050602084013567ffffffffffffffff811115611d6a57611d696115a8565b5b611d7686828701611970565b925050604084013567ffffffffffffffff811115611d9757611d966115a8565b5b611da386828701611970565b9150509250925092565b611db68161171f565b8114611dc0575f5ffd5b50565b5f81359050611dd181611dad565b92915050565b5f5f60408385031215611ded57611dec6115a4565b5b5f611dfa858286016115f2565b9250506020611e0b85828601611dc3565b9150509250929050565b5f5f60408385031215611e2b57611e2a6115a4565b5b5f611e38858286016115f2565b9250506020611e49858286016115f2565b9150509250929050565b5f5f5f5f5f60a08688031215611e6c57611e6b6115a4565b5b5f611e79888289016115f2565b9550506020611e8a888289016115f2565b9450506040611e9b88828901611625565b9350506060611eac88828901611625565b925050608086013567ffffffffffffffff811115611ecd57611ecc6115a8565b5b611ed988828901611a20565b9150509295509295909350565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680611f2a57607f821691505b602082108103611f3d57611f3c611ee6565b5b50919050565b611f4c816115cb565b82525050565b5f604082019050611f655f830185611f43565b611f726020830184611f43565b9392505050565b5f604082019050611f8c5f830185611677565b611f996020830184611677565b9392505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52603260045260245ffd5b5f602082019050611fe05f830184611f43565b92915050565b5f608082019050611ff95f830187611f43565b6120066020830186611677565b6120136040830185611677565b6120206060830184611677565b95945050505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f61206082611606565b915061206b83611606565b925082820190508082111561208357612082612029565b5b92915050565b5f6040820190508181035f8301526120a18185611ca9565b905081810360208301526120b58184611ca9565b90509392505050565b5f81519050919050565b5f82825260208201905092915050565b5f6120e2826120be565b6120ec81856120c8565b93506120fc818560208601611797565b612105816117a5565b840191505092915050565b5f60a0820190506121235f830188611f43565b6121306020830187611f43565b61213d6040830186611677565b61214a6060830185611677565b818103608083015261215c81846120d8565b90509695505050505050565b5f81519050612176816116ca565b92915050565b5f60208284031215612191576121906115a4565b5b5f61219e84828501612168565b91505092915050565b5f60a0820190506121ba5f830188611f43565b6121c76020830187611f43565b81810360408301526121d98186611ca9565b905081810360608301526121ed8185611ca9565b9050818103608083015261220181846120d8565b9050969550505050505056fea264697066735822122092d466ed5172d8b5e4e6079fa99f5289a55ec7abb2f9d6d7287bc60161a41d4564736f6c63430008230033"

	// ERC2612ByteCodeHex is OpenZeppelin's ERC20Permit plus mint/burn, constructor(name, symbol).
	ERC2612ByteCodeHex = "0x610160604052348015610010575f5ffd5b506040516125d83803806125d8833981810160405281019061003291906103a2565b81806040518060400160405280600181526020017f31000000000000000000000000000000000000000000000000000000000000008152508484816003908161007b9190610639565b50806004908161008b9190610639565b5050506100a260058361014060201b90919060201c565b61012081815250506100be60068261014060201b90919060201c565b6101408181525050818051906020012060e08181525050808051906020012061010081815250504660a081815250506100fb61018d60201b60201c565b608081815250503073ffffffffffffffffffffffffffffffffffffffff1660c08173ffffffffffffffffffffffffffffffffffffffff168152505050505050506108ba565b5f6020835110156101615761015a836101e760201b60201c565b9050610187565b826101718361024c60201b60201c565b5f01908161017f9190610639565b5060ff5f1b90505b92915050565b5f7f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60e0516101005146306040516020016101cc95949392919061076e565b60405160208183030381529060405280519060200120905090565b5f5f829050601f8151111561023357826040517f305a27a900000000000000000000000000000000000000000000000000000000815260040161022a9190610807565b60405180910390fd5b80518161023f90610854565b5f1c175f1b915050919050565b5f819050919050565b5f604051905090565b5f5ffd5b5f5ffd5b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6102b48261026e565b810181811067ffffffffffffffff821117156102d3576102d261027e565b5b80604052505050565b5f6102e5610255565b90506102f182826102ab565b919050565b5f67ffffffffffffffff8211156103105761030f61027e565b5b6103198261026e565b9050602081019050919050565b8281835e5f83830152505050565b5f610346610341846102f6565b6102dc565b9050828152602081018484840111156103625761036161026a565b5b61036d848285610326565b509392505050565b5f82601f83011261038957610388610266565b5b8151610399848260208601610334565b91505092915050565b5f5f604083850312156103b8576103b761025e565b5b5f83015167ffffffffffffffff8111156103d5576103d4610262565b5b6103e185828601610375565b925050602083015167ffffffffffffffff81111561040257610401610262565b5b61040e85828601610375565b9150509250929050565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061046657607f821691505b60208210810361047957610478610422565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026104db7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff826104a0565b6104e586836104a0565b95508019841693508086168417925050509392505050565b5f819050919050565b5f819050919050565b5f61052961052461051f846104fd565b610506565b6104fd565b9050919050565b5f819050919050565b6105428361050f565b61055661054e82610530565b8484546104ac565b825550505050565b5f5f905090565b61056d61055e565b610578818484610539565b505050565b5f5b8281101561059e576105935f828401610565565b60018101905061057f565b505050565b601f8211156105f157828211156105f0576105bd8161047f565b6105c683610491565b6105cf85610491565b60208610156105dc575f90505b8083016105eb8284038261057d565b505050505b5b505050565b5f82821c905092915050565b5f6106115f19846008026105f6565b1980831691505092915050565b5f6106298383610602565b9150826002028217905092915050565b61064282610418565b67ffffffffffffffff81111561065b5761065a61027e565b5b610665825461044f565b6106708282856105a3565b5f60209050601f8311600181146106a1575f841561068f578287015190505b610699858261061e565b865550610700565b601f1984166106af8661047f565b5f5b828110156106d6578489015182556001820191506020850194506020810190506106b1565b868310156106f357848901516106ef601f891682610602565b8355505b6001600288020188555050505b505050505050565b5f819050919050565b61071a81610708565b82525050565b610729816104fd565b82525050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6107588261072f565b9050919050565b6107688161074e565b82525050565b5f60a0820190506107815f830188610711565b61078e6020830187610711565b61079b6040830186610711565b6107a86060830185610720565b6107b5608083018461075f565b9695505050505050565b5f82825260208201905092915050565b5f6107d982610418565b6107e381856107bf565b93506107f3818560208601610326565b6107fc8161026e565b840191505092915050565b5f6020820190508181035f83015261081f81846107cf565b905092915050565b5f81519050919050565b5f819050602082019050919050565b5f61084b8251610708565b80915050919050565b5f61085e82610827565b8261086884610831565b905061087381610840565b925060208210156108b3576108ae7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff836020036008026104a0565b831692505b5050919050565b60805160a05160c05160e051610100516101205161014051611ccd61090b5f395f610b0f01525f610ad401525f61108701525f61106601525f61095301525f6109a901525f6109d20152611ccd5ff3fe608060405234801561000f575f5ffd5b50600436106100f3575f3560e01c806370a08231116100955780639dc29fac116100645780639dc29fac1461028d578063a9059cbb146102a9578063d505accf146102d9578063dd62ed3e146102f5576100f3565b806370a08231146101eb5780637ecebe001461021b57806384b0196e1461024b57806395d89b411461026f576100f3565b806323b872dd116100d157806323b872dd14610163578063313ce567146101935780633644e515146101b157806340c10f19146101cf576100f3565b806306fdde03146100f7578063095ea7b31461011557806318160ddd14610145575b5f5ffd5b6100ff610325565b60405161010c919061153d565b60405180910390f35b61012f600480360381019061012a91906115ee565b6103b5565b60405161013c9190611646565b60405180910390f35b61014d6103d7565b60405161015a919061166e565b60405180910390f35b61017d60048036038101906101789190611687565b6103e0565b60405161018a9190611646565b60405180910390f35b61019b61040e565b6040516101a891906116f2565b60405180910390f35b6101b9610416565b6040516101c69190611723565b60405180910390f35b6101e960048036038101906101e491906115ee565b610424565b005b6102056004803603810190610200919061173c565b610432565b604051610212919061166e565b60405180910390f35b6102356004803603810190610230919061173c565b610477565b604051610242919061166e565b60405180910390f35b610253610488565b6040516102669796959493929190611867565b60405180910390f35b61027761052d565b604051610284919061153d565b60405180910390f35b6102a760048036038101906102a291906115ee565b6105bd565b005b6102c360048036038101906102be91906115ee565b6105cb565b6040516102d09190611646565b60405180910390f35b6102f360048036038101906102ee919061193d565b6105ed565b005b61030f600480360381019061030a91906119da565b610732565b60405161031c919061166e565b60405180910390f35b60606003805461033490611a45565b80601f016020809104026020016040519081016040528092919081815260200182805461036090611a45565b80156103ab5780601f10610382576101008083540402835291602001916103ab565b820191905f5260205f20905b81548152906001019060200180831161038e57829003601f168201915b5050505050905090565b5f5f6103bf6107b4565b90506103cc8185856107bb565b600191505092915050565b5f600254905090565b5f5f6103ea6107b4565b90506103f78582856107cd565b610402858585610860565b60019150509392505050565b5f6012905090565b5f61041f610950565b905090565b61042e8282610a06565b5050565b5f5f5f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050919050565b5f61048182610a85565b9050919050565b5f6060805f5f5f6060610499610acb565b6104a1610b06565b46305f5f1b5f67ffffffffffffffff8111156104c0576104bf611a75565b5b6040519080825280602002602001820160405280156104ee5781602001602082028036833780820191505090505b507f0f00000000000000000000000000000000000000000000000000000000000000959493929190965096509650965096509650965090919293949596565b60606004805461053c90611a45565b80601f016020809104026020016040519081016040528092919081815260200182805461056890611a45565b80156105b35780601f1061058a576101008083540402835291602001916105b3565b820191905f5260205f20905b81548152906001019060200180831161059657829003601f168201915b5050505050905090565b6105c78282610b41565b5050565b5f5f6105d56107b4565b90506105e2818585610860565b600191505092915050565b8342111561063257836040517f62791302000000000000000000000000000000000000000000000000000000008152600401610629919061166e565b60405180910390fd5b5f7f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c98888886106608c610bc0565b8960405160200161067696959493929190611aa2565b6040516020818303038152906040528051906020012090505f61069882610c13565b90505f6106a782878787610c2c565b90508973ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff161461071b57808a6040517f4b800e46000000000000000000000000000000000000000000000000000000008152600401610712929190611b01565b60405180910390fd5b6107268a8a8a6107bb565b50505050505050505050565b5f60015f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905092915050565b5f33905090565b6107c88383836001610c5a565b505050565b5f6107d88484610732565b90507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff81101561085a578181101561084b578281836040517ffb8f41b200000000000000000000000000000000000000000000000000000000815260040161084293929190611b28565b60405180910390fd5b61085984848484035f610c5a565b5b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff16036108d0575f6040517f96c6fd1e0000000000000000000000000000000000000000000000000000000081526004016108c79190611b5d565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610940575f6040517fec442f050000000000000000000000000000000000000000000000000000000081526004016109379190611b5d565b60405180910390fd5b61094b838383610e29565b505050565b5f7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff163073ffffffffffffffffffffffffffffffffffffffff161480156109cb57507f000000000000000000000000000000000000000000000000000000000000000046145b156109f8577f00000000000000000000000000000000000000000000000000000000000000009050610a03565b610a00611042565b90505b90565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610a76575f6040517fec442f05000000000000000000000000000000000000000000000000000000008152600401610a6d9190611b5d565b60405180910390fd5b610a815f8383610e29565b5050565b5f60075f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050919050565b6060610b0160057f00000000000000000000000000000000000000000000000000000000000000006110d790919063ffffffff16565b905090565b6060610b3c60067f00000000000000000000000000000000000000000000000000000000000000006110d790919063ffffffff16565b905090565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610bb1575f6040517f96c6fd1e000000000000000000000000000000000000000000000000000000008152600401610ba89190611b5d565b60405180910390fd5b610bbc825f83610e29565b5050565b5f60075f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f815480929190600101919050559050919050565b5f610c25610c1f610950565b83611184565b9050919050565b5f5f5f5f610c3c888888886111c4565b925092509250610c4c82826112ab565b829350505050949350505050565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610cca575f6040517fe602df05000000000000000000000000000000000000000000000000000000008152600401610cc19190611b5d565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610d3a575f6040517f94280d62000000000000000000000000000000000000000000000000000000008152600401610d319190611b5d565b60405180910390fd5b8160015f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20819055508015610e23578273ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92584604051610e1a919061166e565b60405180910390a35b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610e79578060025f828254610e6d9190611ba3565b92505081905550610f47565b5f5f5f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905081811015610f02578381836040517fe450d38c000000000000000000000000000000000000000000000000000000008152600401610ef993929190611b28565b60405180910390fd5b8181035f5f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2081905550505b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610f8e578060025f8282540392505081905550610fd8565b805f5f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f82825401925050819055505b8173ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051611035919061166e565b60405180910390a3505050565b5f7f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f7f00000000000000000000000000000000000000000000000000000000000000007f000000000000000000000000000000000000000000000000000000000000000046306040516020016110bc959493929190611bd6565b60405160208183030381529060405280519060200120905090565b606060ff5f1b83146110f3576110ec8361140d565b905061117e565b8180546110ff90611a45565b80601f016020809104026020016040519081016040528092919081815260200182805461112b90611a45565b80156111765780601f1061114d57610100808354040283529160200191611176565b820191905f5260205f20905b81548152906001019060200180831161115957829003601f168201915b505050505090505b92915050565b5f6040517f190100000000000000000000000000000000000000000000000000000000000081528360028201528260228201526042812091505092915050565b5f5f5f7f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0845f1c1115611200575f6003859250925092506112a1565b5f6001888888886040515f81526020016040526040516112239493929190611c27565b6020604051602081039080840390855afa158015611243573d5f5f3e3d5ffd5b5050506020604051035190505f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603611294575f60015f5f1b935093509350506112a1565b805f5f5f1b935093509350505b9450945094915050565b5f60038111156112be576112bd611c6a565b5b8260038111156112d1576112d0611c6a565b5b031561140957600160038111156112eb576112ea611c6a565b5b8260038111156112fe576112fd611c6a565b5b03611335576040517ff645eedf00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6002600381111561134957611348611c6a565b5b82600381111561135c5761135b611c6a565b5b036113a057805f1c6040517ffce698f7000000000000000000000000000000000000000000000000000000008152600401611397919061166e565b60405180910390fd5b6003808111156113b3576113b2611c6a565b5b8260038111156113c6576113c5611c6a565b5b0361140857806040517fd78bce0c0000000000000000000000000000000000000000000000000000000081526004016113ff9190611723565b60405180910390fd5b5b5050565b60605f6114198361147f565b90505f602067ffffffffffffffff81111561143757611436611a75565b5b6040519080825280601f01601f1916602001820160405280156114695781602001600182028036833780820191505090505b5090508181528360208201528092505050919050565b5f5f60ff835f1c169050601f8111156114c4576040517fb3512b0c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80915050919050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f61150f826114cd565b61151981856114d7565b93506115298185602086016114e7565b611532816114f5565b840191505092915050565b5f6020820190508181035f8301526115558184611505565b905092915050565b5f5ffd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61158a82611561565b9050919050565b61159a81611580565b81146115a4575f5ffd5b50565b5f813590506115b581611591565b92915050565b5f819050919050565b6115cd816115bb565b81146115d7575f5ffd5b50565b5f813590506115e8816115c4565b92915050565b5f5f604083850312156116045761160361155d565b5b5f611611858286016115a7565b9250506020611622858286016115da565b9150509250929050565b5f8115159050919050565b6116408161162c565b82525050565b5f6020820190506116595f830184611637565b92915050565b611668816115bb565b82525050565b5f6020820190506116815f83018461165f565b92915050565b5f5f5f6060848603121561169e5761169d61155d565b5b5f6116ab868287016115a7565b93505060206116bc868287016115a7565b92505060406116cd868287016115da565b9150509250925092565b5f60ff82169050919050565b6116ec816116d7565b82525050565b5f6020820190506117055f8301846116e3565b92915050565b5f819050919050565b61171d8161170b565b82525050565b5f6020820190506117365f830184611714565b92915050565b5f602082840312156117515761175061155d565b5b5f61175e848285016115a7565b91505092915050565b5f7fff0000000000000000000000000000000000000000000000000000000000000082169050919050565b61179b81611767565b82525050565b6117aa81611580565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b6117e2816115bb565b82525050565b5f6117f383836117d9565b60208301905092915050565b5f602082019050919050565b5f611815826117b0565b61181f81856117ba565b935061182a836117ca565b805f5b8381101561185a57815161184188826117e8565b975061184c836117ff565b92505060018101905061182d565b5085935050505092915050565b5f60e08201905061187a5f83018a611792565b818103602083015261188c8189611505565b905081810360408301526118a08188611505565b90506118af606083018761165f565b6118bc60808301866117a1565b6118c960a0830185611714565b81810360c08301526118db818461180b565b905098975050505050505050565b6118f2816116d7565b81146118fc575f5ffd5b50565b5f8135905061190d816118e9565b92915050565b61191c8161170b565b8114611926575f5ffd5b50565b5f8135905061193781611913565b92915050565b5f5f5f5f5f5f5f60e0888a0312156119585761195761155d565b5b5f6119658a828b016115a7565b97505060206119768a828b016115a7565b96505060406119878a828b016115da565b95505060606119988a828b016115da565b94505060806119a98a828b016118ff565b93505060a06119ba8a828b01611929565b92505060c06119cb8a828b01611929565b91505092959891949750929550565b5f5f604083850312156119f0576119ef61155d565b5b5f6119fd858286016115a7565b9250506020611a0e858286016115a7565b9150509250929050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680611a5c57607f821691505b602082108103611a6f57611a6e611a18565b5b50919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b5f60c082019050611ab55f830189611714565b611ac260208301886117a1565b611acf60408301876117a1565b611adc606083018661165f565b611ae9608083018561165f565b611af660a083018461165f565b979650505050505050565b5f604082019050611b145f8301856117a1565b611b2160208301846117a1565b9392505050565b5f606082019050611b3b5f8301866117a1565b611b48602083018561165f565b611b55604083018461165f565b949350505050565b5f602082019050611b705f8301846117a1565b92915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f611bad826115bb565b9150611bb8836115bb565b9250828201905080821115611bd057611bcf611b76565b5b92915050565b5f60a082019050611be95f830188611714565b611bf66020830187611714565b611c036040830186611714565b611c10606083018561165f565b611c1d60808301846117a1565b9695505050505050565b5f608082019050611c3a5f830187611714565b611c4760208301866116e3565b611c546040830185611714565b611c616060830184611714565b95945050505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602160045260245ffdfea264697066735822122044347b76c25dd816dbe46eb154b880013571f2602582d57a3ff7e772d124eb4e64736f6c63430008230033"

	// ERC6909ByteCodeHex is OpenZeppelin's ERC6909 with metadata plus mint/burn, constructor(id, name, symbol, decimals).
	ERC6909ByteCodeHex = "0x608060405234801561000f575f5ffd5b50604051611df1380380611df183398181016040528101906100319190610343565b610041848461006a60201b60201c565b61005184836100c760201b60201c565b610061848261012560201b60201c565b50505050610756565b8060035f8481526020019081526020015f205f01908161008a91906105f7565b50817f6846707b16f55a3623d38bf118700af63d0784698270a53ce28b116dbaa8b794826040516100bb919061070e565b60405180910390a25050565b8060035f8481526020019081526020015f2060010190816100e891906105f7565b50817f8fabcb7b4fbdde605303a7339bc80fb6956cd01a42e9cdf2d15d0f2fdd3b06fa82604051610119919061070e565b60405180910390a25050565b8060035f8481526020019081526020015f206002015f6101000a81548160ff021916908360ff160217905550817fc7435874568017e6134c851002a405d733521c0f4c63f9f25f3a32a4d595b72982604051610181919061073d565b60405180910390a25050565b5f604051905090565b5f5ffd5b5f5ffd5b5f819050919050565b6101b08161019e565b81146101ba575f5ffd5b50565b5f815190506101cb816101a7565b92915050565b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b61021f826101d9565b810181811067ffffffffffffffff8211171561023e5761023d6101e9565b5b80604052505050565b5f61025061018d565b905061025c8282610216565b919050565b5f67ffffffffffffffff82111561027b5761027a6101e9565b5b610284826101d9565b9050602081019050919050565b8281835e5f83830152505050565b5f6102b16102ac84610261565b610247565b9050828152602081018484840111156102cd576102cc6101d5565b5b6102d8848285610291565b509392505050565b5f82601f8301126102f4576102f36101d1565b5b815161030484826020860161029f565b91505092915050565b5f60ff82169050919050565b6103228161030d565b811461032c575f5ffd5b50565b5f8151905061033d81610319565b92915050565b5f5f5f5f6080858703121561035b5761035a610196565b5b5f610368878288016101bd565b945050602085015167ffffffffffffffff8111156103895761038861019a565b5b610395878288016102e0565b935050604085015167ffffffffffffffff8111156103b6576103b561019a565b5b6103c2878288016102e0565b92505060606103d38782880161032f565b91505092959194509250565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061042d57607f821691505b6020821081036104405761043f6103e9565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026104a27fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82610467565b6104ac8683610467565b95508019841693508086168417925050509392505050565b5f819050919050565b5f6104e76104e26104dd8461019e565b6104c4565b61019e565b9050919050565b5f819050919050565b610500836104cd565b61051461050c826104ee565b848454610473565b825550505050565b5f5f905090565b61052b61051c565b6105368184846104f7565b505050565b5f5b8281101561055c576105515f828401610523565b60018101905061053d565b505050565b601f8211156105af57828211156105ae5761057b81610446565b61058483610458565b61058d85610458565b602086101561059a575f90505b8083016105a98284038261053b565b505050505b5b505050565b5f82821c905092915050565b5f6105cf5f19846008026105b4565b1980831691505092915050565b5f6105e783836105c0565b9150826002028217905092915050565b610600826103df565b67ffffffffffffffff811115610619576106186101e9565b5b6106238254610416565b61062e828285610561565b5f60209050601f83116001811461065f575f841561064d578287015190505b61065785826105dc565b8655506106be565b601f19841661066d86610446565b5f5b828110156106945784890151825560018201915060208501945060208101905061066f565b868310156106b157848901516106ad601f8916826105c0565b8355505b6001600288020188555050505b505050505050565b5f82825260208201905092915050565b5f6106e0826103df565b6106ea81856106c6565b93506106fa818560208601610291565b610703816101d9565b840191505092915050565b5f6020820190508181035f83015261072681846106d6565b905092915050565b6107378161030d565b82525050565b5f6020820190506107505f83018461072e565b92915050565b61168e806107635f395ff3fe608060405234801561000f575f5ffd5b50600436106100cb575f3560e01c8063426a84931161008a578063598af9e711610064578063598af9e71461026b578063b6363cf21461029b578063f5298aca146102cb578063fe99049a146102e7576100cb565b8063426a8493146101db5780634e41a1fb1461020b578063558a72971461023b576100cb565b8062ad800c146100cf578062fdd58e146100ff57806301ffc9a71461012f578063095bcdb61461015f578063156e29f61461018f5780633f47e662146101ab575b5f5ffd5b6100e960048036038101906100e491906110fd565b610317565b6040516100f69190611198565b60405180910390f35b61011960048036038101906101149190611212565b6103ba565b604051610126919061125f565b60405180910390f35b610149600480360381019061014491906112cd565b61040f565b6040516101569190611312565b60405180910390f35b6101796004803603810190610174919061132b565b610488565b6040516101869190611312565b60405180910390f35b6101a960048036038101906101a4919061132b565b6104a7565b005b6101c560048036038101906101c091906110fd565b6104b7565b6040516101d29190611396565b60405180910390f35b6101f560048036038101906101f0919061132b565b6104e0565b6040516102029190611312565b60405180910390f35b610225600480360381019061022091906110fd565b6104ff565b6040516102329190611198565b60405180910390f35b610255600480360381019061025091906113d9565b6105a3565b6040516102629190611312565b60405180910390f35b61028560048036038101906102809190611417565b6105c0565b604051610292919061125f565b60405180910390f35b6102b560048036038101906102b09190611467565b610652565b6040516102c29190611312565b60405180910390f35b6102e560048036038101906102e0919061132b565b6106e0565b005b61030160048036038101906102fc91906114a5565b6106f0565b60405161030e9190611312565b60405180910390f35b606060035f8381526020019081526020015f205f01805461033790611536565b80601f016020809104026020016040519081016040528092919081815260200182805461036390611536565b80156103ae5780601f10610385576101008083540402835291602001916103ae565b820191905f5260205f20905b81548152906001019060200180831161039157829003601f168201915b50505050509050919050565b5f5f5f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8381526020019081526020015f2054905092915050565b5f7f0f632fb3000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916148061048157506104808261076a565b5b9050919050565b5f61049c6104946107d3565b8585856107da565b600190509392505050565b6104b28383836108cc565b505050565b5f60035f8381526020019081526020015f206002015f9054906101000a900460ff169050919050565b5f6104f46104ec6107d3565b85858561094d565b600190509392505050565b606060035f8381526020019081526020015f20600101805461052090611536565b80601f016020809104026020016040519081016040528092919081815260200182805461054c90611536565b80156105975780601f1061056e57610100808354040283529160200191610597565b820191905f5260205f20905b81548152906001019060200180831161057a57829003601f168201915b50505050509050919050565b5f6105b66105af6107d3565b8484610b25565b6001905092915050565b5f60025f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8381526020019081526020015f205490509392505050565b5f60015f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16905092915050565b6106eb838383610cfe565b505050565b5f5f6106fa6107d3565b90508073ffffffffffffffffffffffffffffffffffffffff168673ffffffffffffffffffffffffffffffffffffffff161415801561073f575061073d8682610652565b155b156107515761075086828686610d7f565b5b61075d868686866107da565b6001915050949350505050565b5f7f01ffc9a7000000000000000000000000000000000000000000000000000000007bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916827bffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916149050919050565b5f33905090565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff160361084a575f6040517fa43520800000000000000000000000000000000000000000000000000000000081526004016108419190611575565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff16036108ba575f6040517fb8bbd6100000000000000000000000000000000000000000000000000000000081526004016108b19190611575565b60405180910390fd5b6108c684848484610e96565b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff160361093c575f6040517fb8bbd6100000000000000000000000000000000000000000000000000000000081526004016109339190611575565b60405180910390fd5b6109485f848484610e96565b505050565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff16036109bd575f6040517fcc766a980000000000000000000000000000000000000000000000000000000081526004016109b49190611575565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610a2d575f6040517f6f65f465000000000000000000000000000000000000000000000000000000008152600401610a249190611575565b60405180910390fd5b8060025f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8481526020019081526020015f2081905550818373ffffffffffffffffffffffffffffffffffffffff168573ffffffffffffffffffffffffffffffffffffffff167fb3fd5071835887567a0671151121894ddccc2842f1d10bedad13e0d17cace9a784604051610b17919061125f565b60405180910390a450505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610b95575f6040517fcc766a98000000000000000000000000000000000000000000000000000000008152600401610b8c9190611575565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610c05575f6040517f6f65f465000000000000000000000000000000000000000000000000000000008152600401610bfc9190611575565b60405180910390fd5b8060015f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055508173ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff167fceb576d9f15e4e200fdb5096d64d5dfd667e16def20c1eefd14256d8e3faa26783604051610cf19190611312565b60405180910390a3505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610d6e575f6040517fa4352080000000000000000000000000000000000000000000000000000000008152600401610d659190611575565b60405180910390fd5b610d7a835f8484610e96565b505050565b5f610d8b8585856105c0565b90507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff811015610e8f5781811015610e0057838183856040517f58a3fd5a000000000000000000000000000000000000000000000000000000008152600401610df7949392919061158e565b60405180910390fd5b81810360025f8773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8581526020019081526020015f20819055505b5050505050565b5f610e9f6107d3565b90505f73ffffffffffffffffffffffffffffffffffffffff168573ffffffffffffffffffffffffffffffffffffffff1614610fc2575f5f5f8773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8581526020019081526020015f2054905082811015610f6e57858184866040517fb1b4fec0000000000000000000000000000000000000000000000000000000008152600401610f65949392919061158e565b60405180910390fd5b8281035f5f8873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8681526020019081526020015f2081905550505b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff161461105757815f5f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8581526020019081526020015f205f82825461104f91906115fe565b925050819055505b828473ffffffffffffffffffffffffffffffffffffffff168673ffffffffffffffffffffffffffffffffffffffff167f1b3d7edb2e9c0b0e7c525b20aaaef0f5940d2ed71663c7d39266ecafac72885984866040516110b7929190611631565b60405180910390a45050505050565b5f5ffd5b5f819050919050565b6110dc816110ca565b81146110e6575f5ffd5b50565b5f813590506110f7816110d3565b92915050565b5f60208284031215611112576111116110c6565b5b5f61111f848285016110e9565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f61116a82611128565b6111748185611132565b9350611184818560208601611142565b61118d81611150565b840191505092915050565b5f6020820190508181035f8301526111b08184611160565b905092915050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6111e1826111b8565b9050919050565b6111f1816111d7565b81146111fb575f5ffd5b50565b5f8135905061120c816111e8565b92915050565b5f5f60408385031215611228576112276110c6565b5b5f611235858286016111fe565b9250506020611246858286016110e9565b9150509250929050565b611259816110ca565b82525050565b5f6020820190506112725f830184611250565b92915050565b5f7fffffffff0000000000000000000000000000000000000000000000000000000082169050919050565b6112ac81611278565b81146112b6575f5ffd5b50565b5f813590506112c7816112a3565b92915050565b5f602082840312156112e2576112e16110c6565b5b5f6112ef848285016112b9565b91505092915050565b5f8115159050919050565b61130c816112f8565b82525050565b5f6020820190506113255f830184611303565b92915050565b5f5f5f60608486031215611342576113416110c6565b5b5f61134f868287016111fe565b9350506020611360868287016110e9565b9250506040611371868287016110e9565b9150509250925092565b5f60ff82169050919050565b6113908161137b565b82525050565b5f6020820190506113a95f830184611387565b92915050565b6113b8816112f8565b81146113c2575f5ffd5b50565b5f813590506113d3816113af565b92915050565b5f5f604083850312156113ef576113ee6110c6565b5b5f6113fc858286016111fe565b925050602061140d858286016113c5565b9150509250929050565b5f5f5f6060848603121561142e5761142d6110c6565b5b5f61143b868287016111fe565b935050602061144c868287016111fe565b925050604061145d868287016110e9565b9150509250925092565b5f5f6040838503121561147d5761147c6110c6565b5b5f61148a858286016111fe565b925050602061149b858286016111fe565b9150509250929050565b5f5f5f5f608085870312156114bd576114bc6110c6565b5b5f6114ca878288016111fe565b94505060206114db878288016111fe565b93505060406114ec878288016110e9565b92505060606114fd878288016110e9565b91505092959194509250565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061154d57607f821691505b6020821081036115605761155f611509565b5b50919050565b61156f816111d7565b82525050565b5f6020820190506115885f830184611566565b92915050565b5f6080820190506115a15f830187611566565b6115ae6020830186611250565b6115bb6040830185611250565b6115c86060830184611250565b95945050505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f611608826110ca565b9150611613836110ca565b925082820190508082111561162b5761162a6115d1565b5b92915050565b5f6040820190506116445f830185611566565b6116516020830184611250565b939250505056fea26469706673582212209537e0a5290687f730731a9834842827affca3bf1cd80ae1bb37f2189f03e8ee64736f6c63430008230033"

	// ERC20PermitFullByteCodeHex is OpenZeppelin's ERC20 with both EIP-2612 permit and DAI-style permit(holder, spender, nonce, expiry, allowed, v, r, s), plus mint/burn, constructor(name, symbol).
	ERC20PermitFullByteCodeHex = "0x610160604052348015610010575f5ffd5b50604051612937380380612937833981810160405281019061003291906103a2565b81806040518060400160405280600181526020017f31000000000000000000000000000000000000000000000000000000000000008152508484816003908161007b9190610639565b50806004908161008b9190610639565b5050506100a260058361014060201b90919060201c565b61012081815250506100be60068261014060201b90919060201c565b6101408181525050818051906020012060e08181525050808051906020012061010081815250504660a081815250506100fb61018d60201b60201c565b608081815250503073ffffffffffffffffffffffffffffffffffffffff1660c08173ffffffffffffffffffffffffffffffffffffffff168152505050505050506108ba565b5f6020835110156101615761015a836101e760201b60201c565b9050610187565b826101718361024c60201b60201c565b5f01908161017f9190610639565b5060ff5f1b90505b92915050565b5f7f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60e0516101005146306040516020016101cc95949392919061076e565b60405160208183030381529060405280519060200120905090565b5f5f829050601f8151111561023357826040517f305a27a900000000000000000000000000000000000000000000000000000000815260040161022a9190610807565b60405180910390fd5b80518161023f90610854565b5f1c175f1b915050919050565b5f819050919050565b5f604051905090565b5f5ffd5b5f5ffd5b5f5ffd5b5f5ffd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6102b48261026e565b810181811067ffffffffffffffff821117156102d3576102d261027e565b5b80604052505050565b5f6102e5610255565b90506102f182826102ab565b919050565b5f67ffffffffffffffff8211156103105761030f61027e565b5b6103198261026e565b9050602081019050919050565b8281835e5f83830152505050565b5f610346610341846102f6565b6102dc565b9050828152602081018484840111156103625761036161026a565b5b61036d848285610326565b509392505050565b5f82601f83011261038957610388610266565b5b8151610399848260208601610334565b91505092915050565b5f5f604083850312156103b8576103b761025e565b5b5f83015167ffffffffffffffff8111156103d5576103d4610262565b5b6103e185828601610375565b925050602083015167ffffffffffffffff81111561040257610401610262565b5b61040e85828601610375565b9150509250929050565b5f81519050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061046657607f821691505b60208210810361047957610478610422565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026104db7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff826104a0565b6104e586836104a0565b95508019841693508086168417925050509392505050565b5f819050919050565b5f819050919050565b5f61052961052461051f846104fd565b610506565b6104fd565b9050919050565b5f819050919050565b6105428361050f565b61055661054e82610530565b8484546104ac565b825550505050565b5f5f905090565b61056d61055e565b610578818484610539565b505050565b5f5b8281101561059e576105935f828401610565565b60018101905061057f565b505050565b601f8211156105f157828211156105f0576105bd8161047f565b6105c683610491565b6105cf85610491565b60208610156105dc575f90505b8083016105eb8284038261057d565b505050505b5b505050565b5f82821c905092915050565b5f6106115f19846008026105f6565b1980831691505092915050565b5f6106298383610602565b9150826002028217905092915050565b61064282610418565b67ffffffffffffffff81111561065b5761065a61027e565b5b610665825461044f565b6106708282856105a3565b5f60209050601f8311600181146106a1575f841561068f578287015190505b610699858261061e565b865550610700565b601f1984166106af8661047f565b5f5b828110156106d6578489015182556001820191506020850194506020810190506106b1565b868310156106f357848901516106ef601f891682610602565b8355505b6001600288020188555050505b505050505050565b5f819050919050565b61071a81610708565b82525050565b610729816104fd565b82525050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6107588261072f565b9050919050565b6107688161074e565b82525050565b5f60a0820190506107815f830188610711565b61078e6020830187610711565b61079b6040830186610711565b6107a86060830185610720565b6107b5608083018461075f565b9695505050505050565b5f82825260208201905092915050565b5f6107d982610418565b6107e381856107bf565b93506107f3818560208601610326565b6107fc8161026e565b840191505092915050565b5f6020820190508181035f83015261081f81846107cf565b905092915050565b5f81519050919050565b5f819050602082019050919050565b5f61084b8251610708565b80915050919050565b5f61085e82610827565b8261086884610831565b905061087381610840565b925060208210156108b3576108ae7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff836020036008026104a0565b831692505b5050919050565b60805160a05160c05160e05161010051610120516101405161202c61090b5f395f610cb601525f610c7b01525f61128501525f61126401525f610afa01525f610b5001525f610b79015261202c5ff3fe608060405234801561000f575f5ffd5b50600436106100fe575f3560e01c80637ecebe00116100955780639dc29fac116100645780639dc29fac146102b4578063a9059cbb146102d0578063d505accf14610300578063dd62ed3e1461031c576100fe565b80637ecebe001461022657806384b0196e146102565780638fcbaf0c1461027a57806395d89b4114610296576100fe565b8063313ce567116100d1578063313ce5671461019e5780633644e515146101bc57806340c10f19146101da57806370a08231146101f6576100fe565b806306fdde0314610102578063095ea7b31461012057806318160ddd1461015057806323b872dd1461016e575b5f5ffd5b61010a61034c565b604051610117919061173b565b60405180910390f35b61013a600480360381019061013591906117ec565b6103dc565b6040516101479190611844565b60405180910390f35b6101586103fe565b604051610165919061186c565b60405180910390f35b61018860048036038101906101839190611885565b610407565b6040516101959190611844565b60405180910390f35b6101a6610435565b6040516101b391906118f0565b60405180910390f35b6101c461043d565b6040516101d19190611921565b60405180910390f35b6101f460048036038101906101ef91906117ec565b61044b565b005b610210600480360381019061020b919061193a565b610459565b60405161021d919061186c565b60405180910390f35b610240600480360381019061023b919061193a565b61049e565b60405161024d919061186c565b60405180910390f35b61025e6104af565b6040516102719796959493929190611a65565b60405180910390f35b610294600480360381019061028f9190611b65565b610554565b005b61029e6106d4565b6040516102ab919061173b565b60405180910390f35b6102ce60048036038101906102c991906117ec565b610764565b005b6102ea60048036038101906102e591906117ec565b610772565b6040516102f79190611844565b60405180910390f35b61031a60048036038101906103159190611c16565b610794565b005b61033660048036038101906103319190611cb3565b6108d9565b604051610343919061186c565b60405180910390f35b60606003805461035b90611d1e565b80601f016020809104026020016040519081016040528092919081815260200182805461038790611d1e565b80156103d25780601f106103a9576101008083540402835291602001916103d2565b820191905f5260205f20905b8154815290600101906020018083116103b557829003601f168201915b5050505050905090565b5f5f6103e661095b565b90506103f3818585610962565b600191505092915050565b5f600254905090565b5f5f61041161095b565b905061041e858285610974565b610429858585610a07565b60019150509392505050565b5f6012905090565b5f610446610af7565b905090565b6104558282610bad565b5050565b5f5f5f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050919050565b5f6104a882610c2c565b9050919050565b5f6060805f5f5f60606104c0610c72565b6104c8610cad565b46305f5f1b5f67ffffffffffffffff8111156104e7576104e6611d4e565b5b6040519080825280602002602001820160405280156105155781602001602082028036833780820191505090505b507f0f00000000000000000000000000000000000000000000000000000000000000959493929190965096509650965096509650965090919293949596565b5f851415801561056357508442115b156105a557846040517f9e96b26f00000000000000000000000000000000000000000000000000000000815260040161059c919061186c565b60405180910390fd5b5f7fea2aa0a1be11a07ed86d755c93467f4f82362b452371d1ba94d1715123511acb89898989896040516020016105e196959493929190611d7b565b6040516020818303038152906040528051906020012090505f61060382610ce8565b90505f61061282878787610d01565b90508a73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff161461068657808b6040517f7ba5ffb500000000000000000000000000000000000000000000000000000000815260040161067d929190611dda565b60405180910390fd5b6106908b8a610d2f565b6106c78b8b896106a0575f6106c2565b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff5b610962565b5050505050505050505050565b6060600480546106e390611d1e565b80601f016020809104026020016040519081016040528092919081815260200182805461070f90611d1e565b801561075a5780601f106107315761010080835404028352916020019161075a565b820191905f5260205f20905b81548152906001019060200180831161073d57829003601f168201915b5050505050905090565b61076e8282610d86565b5050565b5f5f61077c61095b565b9050610789818585610a07565b600191505092915050565b834211156107d957836040517f627913020000000000000000000000000000000000000000000000000000000081526004016107d0919061186c565b60405180910390fd5b5f7f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c98888886108078c610e05565b8960405160200161081d96959493929190611e01565b6040516020818303038152906040528051906020012090505f61083f82610ce8565b90505f61084e82878787610d01565b90508973ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16146108c257808a6040517f4b800e460000000000000000000000000000000000000000000000000000000081526004016108b9929190611dda565b60405180910390fd5b6108cd8a8a8a610962565b50505050505050505050565b5f60015f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905092915050565b5f33905090565b61096f8383836001610e58565b505050565b5f61097f84846108d9565b90507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff811015610a0157818110156109f2578281836040517ffb8f41b20000000000000000000000000000000000000000000000000000000081526004016109e993929190611e60565b60405180910390fd5b610a0084848484035f610e58565b5b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610a77575f6040517f96c6fd1e000000000000000000000000000000000000000000000000000000008152600401610a6e9190611e95565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610ae7575f6040517fec442f05000000000000000000000000000000000000000000000000000000008152600401610ade9190611e95565b60405180910390fd5b610af2838383611027565b505050565b5f7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff163073ffffffffffffffffffffffffffffffffffffffff16148015610b7257507f000000000000000000000000000000000000000000000000000000000000000046145b15610b9f577f00000000000000000000000000000000000000000000000000000000000000009050610baa565b610ba7611240565b90505b90565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610c1d575f6040517fec442f05000000000000000000000000000000000000000000000000000000008152600401610c149190611e95565b60405180910390fd5b610c285f8383611027565b5050565b5f60075f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20549050919050565b6060610ca860057f00000000000000000000000000000000000000000000000000000000000000006112d590919063ffffffff16565b905090565b6060610ce360067f00000000000000000000000000000000000000000000000000000000000000006112d590919063ffffffff16565b905090565b5f610cfa610cf4610af7565b83611382565b9050919050565b5f5f5f5f610d11888888886113c2565b925092509250610d2182826114a9565b829350505050949350505050565b5f610d3983610e05565b9050808214610d815782816040517f752d88c0000000000000000000000000000000000000000000000000000000008152600401610d78929190611eae565b60405180910390fd5b505050565b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610df6575f6040517f96c6fd1e000000000000000000000000000000000000000000000000000000008152600401610ded9190611e95565b60405180910390fd5b610e01825f83611027565b5050565b5f60075f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f815480929190600101919050559050919050565b5f73ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603610ec8575f6040517fe602df05000000000000000000000000000000000000000000000000000000008152600401610ebf9190611e95565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603610f38575f6040517f94280d62000000000000000000000000000000000000000000000000000000008152600401610f2f9190611e95565b60405180910390fd5b8160015f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f20819055508015611021578273ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92584604051611018919061186c565b60405180910390a35b50505050565b5f73ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603611077578060025f82825461106b9190611f02565b92505081905550611145565b5f5f5f8573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2054905081811015611100578381836040517fe450d38c0000000000000000000000000000000000000000000000000000000081526004016110f793929190611e60565b60405180910390fd5b8181035f5f8673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f2081905550505b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff160361118c578060025f82825403925050819055506111d6565b805f5f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f82825401925050819055505b8173ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051611233919061186c565b60405180910390a3505050565b5f7f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f7f00000000000000000000000000000000000000000000000000000000000000007f000000000000000000000000000000000000000000000000000000000000000046306040516020016112ba959493929190611f35565b60405160208183030381529060405280519060200120905090565b606060ff5f1b83146112f1576112ea8361160b565b905061137c565b8180546112fd90611d1e565b80601f016020809104026020016040519081016040528092919081815260200182805461132990611d1e565b80156113745780601f1061134b57610100808354040283529160200191611374565b820191905f5260205f20905b81548152906001019060200180831161135757829003601f168201915b505050505090505b92915050565b5f6040517f190100000000000000000000000000000000000000000000000000000000000081528360028201528260228201526042812091505092915050565b5f5f5f7f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0845f1c11156113fe575f60038592509250925061149f565b5f6001888888886040515f81526020016040526040516114219493929190611f86565b6020604051602081039080840390855afa158015611441573d5f5f3e3d5ffd5b5050506020604051035190505f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603611492575f60015f5f1b9350935093505061149f565b805f5f5f1b935093509350505b9450945094915050565b5f60038111156114bc576114bb611fc9565b5b8260038111156114cf576114ce611fc9565b5b031561160757600160038111156114e9576114e8611fc9565b5b8260038111156114fc576114fb611fc9565b5b03611533576040517ff645eedf00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6002600381111561154757611546611fc9565b5b82600381111561155a57611559611fc9565b5b0361159e57805f1c6040517ffce698f7000000000000000000000000000000000000000000000000000000008152600401611595919061186c565b60405180910390fd5b6003808111156115b1576115b0611fc9565b5b8260038111156115c4576115c3611fc9565b5b0361160657806040517fd78bce0c0000000000000000000000000000000000000000000000000000000081526004016115fd9190611921565b60405180910390fd5b5b5050565b60605f6116178361167d565b90505f602067ffffffffffffffff81111561163557611634611d4e565b5b6040519080825280601f01601f1916602001820160405280156116675781602001600182028036833780820191505090505b5090508181528360208201528092505050919050565b5f5f60ff835f1c169050601f8111156116c2576040517fb3512b0c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80915050919050565b5f81519050919050565b5f82825260208201905092915050565b8281835e5f83830152505050565b5f601f19601f8301169050919050565b5f61170d826116cb565b61171781856116d5565b93506117278185602086016116e5565b611730816116f3565b840191505092915050565b5f6020820190508181035f8301526117538184611703565b905092915050565b5f5ffd5b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6117888261175f565b9050919050565b6117988161177e565b81146117a2575f5ffd5b50565b5f813590506117b38161178f565b92915050565b5f819050919050565b6117cb816117b9565b81146117d5575f5ffd5b50565b5f813590506117e6816117c2565b92915050565b5f5f604083850312156118025761180161175b565b5b5f61180f858286016117a5565b9250506020611820858286016117d8565b9150509250929050565b5f8115159050919050565b61183e8161182a565b82525050565b5f6020820190506118575f830184611835565b92915050565b611866816117b9565b82525050565b5f60208201905061187f5f83018461185d565b92915050565b5f5f5f6060848603121561189c5761189b61175b565b5b5f6118a9868287016117a5565b93505060206118ba868287016117a5565b92505060406118cb868287016117d8565b9150509250925092565b5f60ff82169050919050565b6118ea816118d5565b82525050565b5f6020820190506119035f8301846118e1565b92915050565b5f819050919050565b61191b81611909565b82525050565b5f6020820190506119345f830184611912565b92915050565b5f6020828403121561194f5761194e61175b565b5b5f61195c848285016117a5565b91505092915050565b5f7fff0000000000000000000000000000000000000000000000000000000000000082169050919050565b61199981611965565b82525050565b6119a88161177e565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b6119e0816117b9565b82525050565b5f6119f183836119d7565b60208301905092915050565b5f602082019050919050565b5f611a13826119ae565b611a1d81856119b8565b9350611a28836119c8565b805f5b83811015611a58578151611a3f88826119e6565b9750611a4a836119fd565b925050600181019050611a2b565b5085935050505092915050565b5f60e082019050611a785f83018a611990565b8181036020830152611a8a8189611703565b90508181036040830152611a9e8188611703565b9050611aad606083018761185d565b611aba608083018661199f565b611ac760a0830185611912565b81810360c0830152611ad98184611a09565b905098975050505050505050565b611af08161182a565b8114611afa575f5ffd5b50565b5f81359050611b0b81611ae7565b92915050565b611b1a816118d5565b8114611b24575f5ffd5b50565b5f81359050611b3581611b11565b92915050565b611b4481611909565b8114611b4e575f5ffd5b50565b5f81359050611b5f81611b3b565b92915050565b5f5f5f5f5f5f5f5f610100898b031215611b8257611b8161175b565b5b5f611b8f8b828c016117a5565b9850506020611ba08b828c016117a5565b9750506040611bb18b828c016117d8565b9650506060611bc28b828c016117d8565b9550506080611bd38b828c01611afd565b94505060a0611be48b828c01611b27565b93505060c0611bf58b828c01611b51565b92505060e0611c068b828c01611b51565b9150509295985092959890939650565b5f5f5f5f5f5f5f60e0888a031215611c3157611c3061175b565b5b5f611c3e8a828b016117a5565b9750506020611c4f8a828b016117a5565b9650506040611c608a828b016117d8565b9550506060611c718a828b016117d8565b9450506080611c828a828b01611b27565b93505060a0611c938a828b01611b51565b92505060c0611ca48a828b01611b51565b91505092959891949750929550565b5f5f60408385031215611cc957611cc861175b565b5b5f611cd6858286016117a5565b9250506020611ce7858286016117a5565b9150509250929050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680611d3557607f821691505b602082108103611d4857611d47611cf1565b5b50919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b5f60c082019050611d8e5f830189611912565b611d9b602083018861199f565b611da8604083018761199f565b611db5606083018661185d565b611dc2608083018561185d565b611dcf60a0830184611835565b979650505050505050565b5f604082019050611ded5f83018561199f565b611dfa602083018461199f565b9392505050565b5f60c082019050611e145f830189611912565b611e21602083018861199f565b611e2e604083018761199f565b611e3b606083018661185d565b611e48608083018561185d565b611e5560a083018461185d565b979650505050505050565b5f606082019050611e735f83018661199f565b611e80602083018561185d565b611e8d604083018461185d565b949350505050565b5f602082019050611ea85f83018461199f565b92915050565b5f604082019050611ec15f83018561199f565b611ece602083018461185d565b9392505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f611f0c826117b9565b9150611f17836117b9565b9250828201905080821115611f2f57611f2e611ed5565b5b92915050565b5f60a082019050611f485f830188611912565b611f556020830187611912565b611f626040830186611912565b611f6f606083018561185d565b611f7c608083018461199f565b9695505050505050565b5f608082019050611f995f830187611912565b611fa660208301866118e1565b611fb36040830185611912565b611fc06060830184611912565b95945050505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602160045260245ffdfea2646970667358221220faca0f7cea2c9328299ad2f0bf911d29a083c468837794bcb5cfcdd6dd2bdc1e64736f6c63430008230033"

	// ERC7821ByteCodeHex is Solady v0.1.26 ERC7821 (self-call batch executor), solc 0.8.35, 200 runs, no metadata; no constructor.
	ERC7821ByteCodeHex = "0x6080604052348015600e575f5ffd5b506103678061001c5f395ff3fe60806040526004361061002c575f3560e01c8063d03c79141461006c578063e9ae5c531461009f57610033565b3661003357005b5f3560e01c63bc197c81811463f23a6e6182141763150b7a028214171561005e57806020526020603cf35b50633c10b94e5f526004601cfd5b348015610077575f5ffd5b5061008b6100863660046102d9565b6100b4565b604051901515815260200160405180910390f35b6100b26100ad3660046102f0565b6100c6565b005b5f6100be82610148565b151592915050565b5f6100d084610148565b9050806003036100eb576100e5848484610191565b50505050565b365f365f8461010157637f1812755f526004601cfd5b5085358087016020810194503592505f9060401160028614111561012f575050602080860135860190810190355b61013e88888887878787610232565b5050505050505050565b6003690100000000007821000260b09290921c69ffff00000000ffffffff16918214026901000000000078210001821460011b6901000000000000000000909214919091171790565b600360b01b929092189181358083018035916020808301928686019291600586901b9091018101831090861017604082901c17156101d657633995943b5f526004601cfd5b505f5b83811461022957365f8260051b850135808601602081019350803592505084828401118160401c171561021357633995943b5f526004601cfd5b5061021f8983836100c6565b50506001016101d9565b50505050505050565b8061025257333014610242575f5ffd5b61024d84845f610256565b610229565b5f5ffd5b5f826102625750505050565b600581901b840135840180356001600160a01b031680153002179060208082013591604081013501908101903561029c848484848a6102b6565b505050508383905081600101915081036102625750505050565b604051828482375f388483888a5af16102d1573d5f823e3d81fd5b505050505050565b5f602082840312156102e9575f5ffd5b5035919050565b5f5f5f60408486031215610302575f5ffd5b83359250602084013567ffffffffffffffff81111561031f575f5ffd5b8401601f8101861361032f575f5ffd5b803567ffffffffffffffff811115610345575f5ffd5b866020828401011115610356575f5ffd5b93966020919091019550929350505056"

	// ERC1967ProxyByteCodeHex is OpenZeppelin v5.4.0 ERC1967Proxy, constructor(implementation, data); solc 0.8.35, 200 runs, no metadata.
	ERC1967ProxyByteCodeHex = "0x60806040526040516103993803806103998339810160408190526100229161023b565b61002c8282610033565b5050610320565b61003c82610091565b6040516001600160a01b038316907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b905f90a280511561008557610080828261010c565b505050565b61008d61017f565b5050565b806001600160a01b03163b5f036100cb57604051634c9c8ce360e01b81526001600160a01b03821660048201526024015b60405180910390fd5b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc80546001600160a01b0319166001600160a01b0392909216919091179055565b60605f5f846001600160a01b031684604051610128919061030a565b5f60405180830381855af49150503d805f8114610160576040519150601f19603f3d011682016040523d82523d5f602084013e610165565b606091505b5090925090506101768583836101a0565b95945050505050565b341561019e5760405163b398979f60e01b815260040160405180910390fd5b565b6060826101b5576101b0826101ff565b6101f8565b81511580156101cc57506001600160a01b0384163b155b156101f557604051639996b31560e01b81526001600160a01b03851660048201526024016100c2565b50805b9392505050565b80511561020e57805160208201fd5b60405163d6bda27560e01b815260040160405180910390fd5b634e487b7160e01b5f52604160045260245ffd5b5f5f6040838503121561024c575f5ffd5b82516001600160a01b0381168114610262575f5ffd5b60208401519092506001600160401b0381111561027d575f5ffd5b8301601f8101851361028d575f5ffd5b80516001600160401b038111156102a6576102a6610227565b604051601f8201601f19908116603f011681016001600160401b03811182821017156102d4576102d4610227565b6040528181528282016020018710156102eb575f5ffd5b8160208401602083015e5f602083830101528093505050509250929050565b5f82518060208501845e5f920191825250919050565b606d8061032c5f395ff3fe6080604052600a600c565b005b60186014601a565b6050565b565b5f604b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc546001600160a01b031690565b905090565b365f5f375f5f365f845af43d5f5f3e8080156069573d5ff35b3d5ffd"

	// BeaconProxyByteCodeHex is OpenZeppelin v5.4.0 BeaconProxy, constructor(beacon, data); solc 0.8.35, 200 runs, no metadata.
	BeaconProxyByteCodeHex = "0x60a060405260405161053e38038061053e83398101604081905261002291610353565b61002c828261003e565b506001600160a01b0316608052610444565b610047826100fb565b6040516001600160a01b038316907f1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e905f90a28051156100ef576100ea826001600160a01b0316635c60da1b6040518163ffffffff1660e01b8152600401602060405180830381865afa1580156100c0573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906100e49190610415565b82610209565b505050565b6100f761027c565b5050565b806001600160a01b03163b5f0361013557604051631933b43b60e21b81526001600160a01b03821660048201526024015b60405180910390fd5b807fa3f0ad74e5423aebfd80d3ef4346578335a9a72aeaee59ff6cb3582b35133d5080546001600160a01b0319166001600160a01b0392831617905560408051635c60da1b60e01b815290515f92841691635c60da1b9160048083019260209291908290030181865afa1580156101ae573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101d29190610415565b9050806001600160a01b03163b5f036100f757604051634c9c8ce360e01b81526001600160a01b038216600482015260240161012c565b60605f5f846001600160a01b031684604051610225919061042e565b5f60405180830381855af49150503d805f811461025d576040519150601f19603f3d011682016040523d82523d5f602084013e610262565b606091505b50909250905061027385838361029d565b95945050505050565b341561029b5760405163b398979f60e01b815260040160405180910390fd5b565b6060826102b2576102ad826102fc565b6102f5565b81511580156102c957506001600160a01b0384163b155b156102f257604051639996b31560e01b81526001600160a01b038516600482015260240161012c565b50805b9392505050565b80511561030b57805160208201fd5b60405163d6bda27560e01b815260040160405180910390fd5b80516001600160a01b038116811461033a575f5ffd5b919050565b634e487b7160e01b5f52604160045260245ffd5b5f5f60408385031215610364575f5ffd5b61036d83610324565b60208401519092506001600160401b03811115610388575f5ffd5b8301601f81018513610398575f5ffd5b80516001600160401b038111156103b1576103b161033f565b604051601f8201601f19908116603f011681016001600160401b03811182821017156103df576103df61033f565b6040528181528282016020018710156103f6575f5ffd5b8160208401602083015e5f602083830101528093505050509250929050565b5f60208284031215610425575f5ffd5b6102f582610324565b5f82518060208501845e5f920191825250919050565b60805160e56104595f395f601d015260e55ff3fe6080604052600a600c565b005b60186014601a565b609d565b565b5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316635c60da1b6040518163ffffffff1660e01b8152600401602060405180830381865afa1580156076573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906098919060ba565b905090565b365f5f375f5f365f845af43d5f5f3e80801560b6573d5ff35b3d5ffd5b5f6020828403121560c9575f5ffd5b81516001600160a01b038116811460de575f5ffd5b939250505056"

	// UpgradeableBeaconByteCodeHex is OpenZeppelin v5.4.0 UpgradeableBeacon, constructor(implementation, initialOwner); solc 0.8.35, 200 runs, no metadata.
	UpgradeableBeaconByteCodeHex = "0x608060405234801561000f575f5ffd5b506040516103eb3803806103eb83398101604081905261002e9161015f565b806001600160a01b03811661005d57604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b61006681610077565b50610070826100c6565b5050610190565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b806001600160a01b03163b5f036100fb5760405163211eb15960e21b81526001600160a01b0382166004820152602401610054565b600180546001600160a01b0319166001600160a01b0383169081179091556040517fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b905f90a250565b80516001600160a01b038116811461015a575f5ffd5b919050565b5f5f60408385031215610170575f5ffd5b61017983610144565b915061018760208401610144565b90509250929050565b61024e8061019d5f395ff3fe608060405234801561000f575f5ffd5b5060043610610055575f3560e01c80633659cfe6146100595780635c60da1b1461006e578063715018a6146100975780638da5cb5b1461009f578063f2fde38b146100af575b5f5ffd5b61006c610067366004610221565b6100c2565b005b6001546001600160a01b03165b6040516001600160a01b03909116815260200160405180910390f35b61006c6100d6565b5f546001600160a01b031661007b565b61006c6100bd366004610221565b6100e9565b6100ca610128565b6100d381610154565b50565b6100de610128565b6100e75f6101d2565b565b6100f1610128565b6001600160a01b03811661011f57604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b6100d3816101d2565b5f546001600160a01b031633146100e75760405163118cdaa760e01b8152336004820152602401610116565b806001600160a01b03163b5f036101895760405163211eb15960e21b81526001600160a01b0382166004820152602401610116565b600180546001600160a01b0319166001600160a01b0383169081179091556040517fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b905f90a250565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f60208284031215610231575f5ffd5b81356001600160a01b0381168114610247575f5ffd5b939250505056"

	// TransparentUpgradeableProxyByteCodeHex is OpenZeppelin v5.4.0 TransparentUpgradeableProxy (deploys its ProxyAdmin), constructor(logic, initialOwner, data); solc 0.8.35, 200 runs, no metadata.
	TransparentUpgradeableProxyByteCodeHex = "0x60a0604052604051610d5b380380610d5b83398101604081905261002291610369565b828161002e828261008c565b50508160405161003d9061032d565b6001600160a01b039091168152602001604051809103905ff080158015610066573d5f5f3e3d5ffd5b506001600160a01b031660805261008461007f60805190565b6100ea565b505050610450565b61009582610157565b6040516001600160a01b038316907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b905f90a28051156100de576100d982826101d5565b505050565b6100e6610248565b5050565b7f7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f6101295f516020610d3b5f395f51905f52546001600160a01b031690565b604080516001600160a01b03928316815291841660208301520160405180910390a161015481610269565b50565b806001600160a01b03163b5f0361019157604051634c9c8ce360e01b81526001600160a01b03821660048201526024015b60405180910390fd5b807f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc5b80546001600160a01b0319166001600160a01b039290921691909117905550565b60605f5f846001600160a01b0316846040516101f1919061043a565b5f60405180830381855af49150503d805f8114610229576040519150601f19603f3d011682016040523d82523d5f602084013e61022e565b606091505b50909250905061023f8583836102a6565b95945050505050565b34156102675760405163b398979f60e01b815260040160405180910390fd5b565b6001600160a01b03811661029257604051633173bdd160e11b81525f6004820152602401610188565b805f516020610d3b5f395f51905f526101b4565b6060826102bb576102b682610305565b6102fe565b81511580156102d257506001600160a01b0384163b155b156102fb57604051639996b31560e01b81526001600160a01b0385166004820152602401610188565b50805b9392505050565b80511561031457805160208201fd5b60405163d6bda27560e01b815260040160405180910390fd5b6104b08061088b83390190565b80516001600160a01b0381168114610350575f5ffd5b919050565b634e487b7160e01b5f52604160045260245ffd5b5f5f5f6060848603121561037b575f5ffd5b6103848461033a565b92506103926020850161033a565b60408501519092506001600160401b038111156103ad575f5ffd5b8401601f810186136103bd575f5ffd5b80516001600160401b038111156103d6576103d6610355565b604051601f8201601f19908116603f011681016001600160401b038111828210171561040457610404610355565b60405281815282820160200188101561041b575f5ffd5b8160208401602083015e5f602083830101528093505050509250925092565b5f82518060208501845e5f920191825250919050565b6080516104246104675f395f601001526104245ff3fe608060405261000c61000e565b005b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316330361007a575f356001600160e01b03191663278f794360e11b14610070576040516334ad5dbb60e21b815260040160405180910390fd5b610078610082565b565b6100786100b0565b5f806100913660048184610302565b81019061009e919061033d565b915091506100ac82826100c0565b5050565b6100786100bb61011a565b610151565b6100c98261016f565b6040516001600160a01b038316907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b905f90a28051156101125761010d82826101ea565b505050565b6100ac61025c565b5f61014c7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc546001600160a01b031690565b905090565b365f5f375f5f365f845af43d5f5f3e80801561016b573d5ff35b3d5ffd5b806001600160a01b03163b5f036101a957604051634c9c8ce360e01b81526001600160a01b03821660048201526024015b60405180910390fd5b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc80546001600160a01b0319166001600160a01b0392909216919091179055565b60605f5f846001600160a01b031684604051610206919061040e565b5f60405180830381855af49150503d805f811461023e576040519150601f19603f3d011682016040523d82523d5f602084013e610243565b606091505b509150915061025385838361027b565b95945050505050565b34156100785760405163b398979f60e01b815260040160405180910390fd5b6060826102905761028b826102da565b6102d3565b81511580156102a757506001600160a01b0384163b155b156102d057604051639996b31560e01b81526001600160a01b03851660048201526024016101a0565b50805b9392505050565b8051156102e957805160208201fd5b60405163d6bda27560e01b815260040160405180910390fd5b5f5f85851115610310575f5ffd5b8386111561031c575f5ffd5b5050820193919092039150565b634e487b7160e01b5f52604160045260245ffd5b5f5f6040838503121561034e575f5ffd5b82356001600160a01b0381168114610364575f5ffd5b9150602083013567ffffffffffffffff81111561037f575f5ffd5b8301601f8101851361038f575f5ffd5b803567ffffffffffffffff8111156103a9576103a9610329565b604051601f8201601f19908116603f0116810167ffffffffffffffff811182821017156103d8576103d8610329565b6040528181528282016020018710156103ef575f5ffd5b816020840160208301375f602083830101528093505050509250929050565b5f82518060208501845e5f920191825250919050566080604052348015600e575f5ffd5b506040516104b03803806104b0833981016040819052602b9160b4565b806001600160a01b038116605857604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b605f816065565b505060df565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f6020828403121560c3575f5ffd5b81516001600160a01b038116811460d8575f5ffd5b9392505050565b6103c4806100ec5f395ff3fe608060405260043610610049575f3560e01c8063715018a61461004d5780638da5cb5b146100635780639623609d1461008e578063ad3cb1cc146100a1578063f2fde38b146100de575b5f5ffd5b348015610058575f5ffd5b506100616100fd565b005b34801561006e575f5ffd5b505f546040516001600160a01b0390911681526020015b60405180910390f35b61006161009c366004610260565b610110565b3480156100ac575f5ffd5b506100d1604051806040016040528060058152602001640352e302e360dc1b81525081565b6040516100859190610365565b3480156100e9575f5ffd5b506100616100f836600461037e565b61017b565b6101056101bd565b61010e5f6101e9565b565b6101186101bd565b60405163278f794360e11b81526001600160a01b03841690634f1ef2869034906101489086908690600401610399565b5f604051808303818588803b15801561015f575f5ffd5b505af1158015610171573d5f5f3e3d5ffd5b5050505050505050565b6101836101bd565b6001600160a01b0381166101b157604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b6101ba816101e9565b50565b5f546001600160a01b0316331461010e5760405163118cdaa760e01b81523360048201526024016101a8565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b03811681146101ba575f5ffd5b634e487b7160e01b5f52604160045260245ffd5b5f5f5f60608486031215610272575f5ffd5b833561027d81610238565b9250602084013561028d81610238565b9150604084013567ffffffffffffffff8111156102a8575f5ffd5b8401601f810186136102b8575f5ffd5b803567ffffffffffffffff8111156102d2576102d261024c565b604051601f8201601f19908116603f0116810167ffffffffffffffff811182821017156103015761030161024c565b604052818152828201602001881015610318575f5ffd5b816020840160208301375f602083830101528093505050509250925092565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f6103776020830184610337565b9392505050565b5f6020828403121561038e575f5ffd5b813561037781610238565b6001600160a01b03831681526040602082018190525f906103bc90830184610337565b94935050505056b53127684a568b3173ae13b9f8a6016e243e63b6e8ee1178d6a717850b5d6103"

	// UUPSUpgradeableMockByteCodeHex is standards/erc1967/solidity/mocks/UUPSUpgradeableMock.sol (UUPS, anyone may upgrade), constructor(version); solc 0.8.35, 200 runs, no metadata.
	UUPSUpgradeableMockByteCodeHex = "0x60c060405230608052348015610013575f5ffd5b5060405161068b38038061068b8339810160408190526100329161003a565b60a052610051565b5f6020828403121561004a575f5ffd5b5051919050565b60805160a05161060c61007f5f395f608f01525f818161012a015281816101530152610296015261060c5ff3fe60806040526004361061003e575f3560e01c80634f1ef2861461004257806352d1902d1461005757806354fd4d501461007e578063ad3cb1cc146100b1575b5f5ffd5b6100556100503660046104b8565b6100ee565b005b348015610062575f5ffd5b5061006b610104565b6040519081526020015b60405180910390f35b348015610089575f5ffd5b5061006b7f000000000000000000000000000000000000000000000000000000000000000081565b3480156100bc575f5ffd5b506100e1604051806040016040528060058152602001640352e302e360dc1b81525081565b6040516100759190610589565b6100f661011f565b61010082826101c5565b5050565b5f61010d61028b565b505f5160206105ec5f395f51905f5290565b306001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001614806101a557507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166101995f5160206105ec5f395f51905f52546001600160a01b031690565b6001600160a01b031614155b156101c35760405163703e46dd60e11b815260040160405180910390fd5b565b816001600160a01b03166352d1902d6040518163ffffffff1660e01b8152600401602060405180830381865afa92505050801561021f575060408051601f3d908101601f1916820190925261021c918101906105be565b60015b61024c57604051634c9c8ce360e01b81526001600160a01b03831660048201526024015b60405180910390fd5b5f5160206105ec5f395f51905f52811461027c57604051632a87526960e21b815260048101829052602401610243565b61028683836102d4565b505050565b306001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146101c35760405163703e46dd60e11b815260040160405180910390fd5b6102dd82610329565b6040516001600160a01b038316907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b905f90a280511561032157610286828261038c565b6101006103fe565b806001600160a01b03163b5f0361035e57604051634c9c8ce360e01b81526001600160a01b0382166004820152602401610243565b5f5160206105ec5f395f51905f5280546001600160a01b0319166001600160a01b0392909216919091179055565b60605f5f846001600160a01b0316846040516103a891906105d5565b5f60405180830381855af49150503d805f81146103e0576040519150601f19603f3d011682016040523d82523d5f602084013e6103e5565b606091505b50915091506103f585838361041d565b95945050505050565b34156101c35760405163b398979f60e01b815260040160405180910390fd5b6060826104325761042d8261047c565b610475565b815115801561044957506001600160a01b0384163b155b1561047257604051639996b31560e01b81526001600160a01b0385166004820152602401610243565b50805b9392505050565b80511561048b57805160208201fd5b60405163d6bda27560e01b815260040160405180910390fd5b634e487b7160e01b5f52604160045260245ffd5b5f5f604083850312156104c9575f5ffd5b82356001600160a01b03811681146104df575f5ffd5b9150602083013567ffffffffffffffff8111156104fa575f5ffd5b8301601f8101851361050a575f5ffd5b803567ffffffffffffffff811115610524576105246104a4565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610553576105536104a4565b60405281815282820160200187101561056a575f5ffd5b816020840160208301375f602083830101528093505050509250929050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f602082840312156105ce575f5ffd5b5051919050565b5f82518060208501845e5f92019182525091905056fe360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc"

	// Clone0FactoryByteCodeHex is the ERC-7511 reference Clone0Factory (standards/erc7511/solidity); solc 0.8.35, 200 runs, no metadata; no constructor.
	Clone0FactoryByteCodeHex = "0x6080604052348015600e575f5ffd5b506101848061001c5f395ff3fe608060405260043610610020575f3560e01c806368cebaa11461002b575f5ffd5b3661002757005b5f5ffd5b61003e610039366004610109565b61005a565b6040516001600160a01b03909116815260200160405180910390f35b6040805180820182526012815271602c8060095f395ff3365f5f375f5f365f7360701b60208083019190915282518084018452600f81526e5af43d5f5f3e5f3d91602a57fd5bf360881b8183015292515f939184916100bf918591889186910161014d565b604051602081830303815290604052905080516020820134f093506001600160a01b0384166101015760405163173392a560e21b815260040160405180910390fd5b505050919050565b5f60208284031215610119575f5ffd5b81356001600160a01b038116811461012f575f5ffd5b9392505050565b5f81518060208401855e5f93019283525090919050565b5f6101588286610136565b6bffffffffffffffffffffffff198560601b16815261017a6014820185610136565b969550505050505056"

	// ERC4494MockByteCodeHex is standards/erc4494/solidity/mocks/ERC4494Mock.sol (reference ERC721WithPermit @a2afe09 on OpenZeppelin v4.3.3), constructor(name, symbol); solc 0.8.35, 200 runs, no metadata.
	ERC4494MockByteCodeHex = "0x60c060405234801561000f575f5ffd5b50604051611fbc380380611fbc83398101604081905261002e9161023d565b81815f61003b8382610331565b5060016100488282610331565b50504660a0819052905061005b81610067565b608052506103ef915050565b5f7f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f610091610111565b805160209182012060408051808201825260018152603160f81b90840152805192830193909352918101919091527fc89efdaa54c0f20c7adf612882df0950f5a951637e0307cdcb4c672f298b8bc660608201524660808201523060a082015260c001604051602081830303815290604052805190602001209050919050565b60605f805461011f906102a2565b80601f016020809104026020016040519081016040528092919081815260200182805461014b906102a2565b80156101965780601f1061016d57610100808354040283529160200191610196565b820191905f5260205f20905b81548152906001019060200180831161017957829003601f168201915b5050505050905090565b634e487b7160e01b5f52604160045260245ffd5b5f82601f8301126101c3575f5ffd5b81516001600160401b038111156101dc576101dc6101a0565b604051601f8201601f19908116603f011681016001600160401b038111828210171561020a5761020a6101a0565b604052818152838201602001851015610221575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f6040838503121561024e575f5ffd5b82516001600160401b03811115610263575f5ffd5b61026f858286016101b4565b602085015190935090506001600160401b0381111561028c575f5ffd5b610298858286016101b4565b9150509250929050565b600181811c908216806102b657607f821691505b6020821081036102d457634e487b7160e01b5f52602260045260245ffd5b50919050565b601f82111561032c578282111561032c57805f5260205f20601f840160051c602085101561030557505f5b90810190601f840160051c035f5b81811015610328575f83820155600101610313565b5050505b505050565b81516001600160401b0381111561034a5761034a6101a0565b61035e8161035884546102a2565b846102da565b6020601f821160018114610390575f83156103795750848201515b5f19600385901b1c1916600184901b1784556103e8565b5f84815260208120601f198516915b828110156103bf578785015182556020948501946001909201910161039f565b50848210156103dc57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b60805160a051611bac6104105f395f6105cb01525f6106000152611bac5ff3fe608060405234801561000f575f5ffd5b5060043610610127575f3560e01c806342966c68116100a9578063969e44741161006e578063969e447414610285578063a22cb46514610298578063b88d4fde146102ab578063c87b56dd146102be578063e985e9c5146102d1575f5ffd5b806342966c68146102315780636352211e1461024457806370a0823114610257578063745a41bc1461026a57806395d89b411461027d575f5ffd5b806323b872dd116100ef57806323b872dd146101c957806330adf81f146101dc5780633644e5151461020357806340c10f191461020b57806342842e0e1461021e575f5ffd5b806301ffc9a71461012b57806306fdde0314610153578063081812fc14610168578063095ea7b314610193578063141a468c146101a8575b5f5ffd5b61013e610139366004611688565b6102e4565b60405190151581526020015b60405180910390f35b61015b6102f4565b60405161014a91906116d1565b61017b6101763660046116e3565b610383565b6040516001600160a01b03909116815260200161014a565b6101a66101a1366004611715565b61041b565b005b6101bb6101b63660046116e3565b61052f565b60405190815260200161014a565b6101a66101d736600461173d565b610596565b6101bb7f49ecf333e5b8c95c40fdafc95c1ad136e8914a8fb55e9dc8bb01eaa83a2df9ad81565b6101bb6105c7565b6101a6610219366004611715565b610626565b6101a661022c36600461173d565b610634565b6101a661023f3660046116e3565b61064e565b61017b6102523660046116e3565b6106a1565b6101bb610265366004611777565b610717565b6101a661027836600461182f565b61079c565b61015b6108ac565b6101bb61029336600461188c565b6108bb565b6101a66102a63660046118c2565b610972565b6101a66102b93660046118fb565b610a35565b61015b6102cc3660046116e3565b610a6d565b61013e6102df366004611947565b610b50565b5f6102ee82610b7d565b92915050565b60605f805461030290611978565b80601f016020809104026020016040519081016040528092919081815260200182805461032e90611978565b80156103795780601f1061035057610100808354040283529160200191610379565b820191905f5260205f20905b81548152906001019060200180831161035c57829003601f168201915b5050505050905090565b5f818152600260205260408120546001600160a01b03166104005760405162461bcd60e51b815260206004820152602c60248201527f4552433732313a20617070726f76656420717565727920666f72206e6f6e657860448201526b34b9ba32b73a103a37b5b2b760a11b60648201526084015b60405180910390fd5b505f908152600460205260409020546001600160a01b031690565b5f610425826106a1565b9050806001600160a01b0316836001600160a01b0316036104925760405162461bcd60e51b815260206004820152602160248201527f4552433732313a20617070726f76616c20746f2063757272656e74206f776e656044820152603960f91b60648201526084016103f7565b336001600160a01b03821614806104ae57506104ae8133610b50565b6105205760405162461bcd60e51b815260206004820152603860248201527f4552433732313a20617070726f76652063616c6c6572206973206e6f74206f7760448201527f6e6572206e6f7220617070726f76656420666f7220616c6c000000000000000060648201526084016103f7565b61052a8383610ba1565b505050565b5f818152600260205260408120546001600160a01b03166105845760405162461bcd60e51b815260206004820152600f60248201526e21554e4b4e4f574e5f544f4b454e2160881b60448201526064016103f7565b505f9081526006602052604090205490565b6105a03382610c0e565b6105bc5760405162461bcd60e51b81526004016103f7906119b0565b61052a838383610cdb565b5f467f000000000000000000000000000000000000000000000000000000000000000081146105fe576105f981610ce6565b610620565b7f00000000000000000000000000000000000000000000000000000000000000005b91505090565b6106308282610d90565b5050565b61052a83838360405180602001604052805f815250610a35565b6106583382610c0e565b6106955760405162461bcd60e51b815260206004820152600e60248201526d214e4f545f415050524f5645442160901b60448201526064016103f7565b61069e81610ecf565b50565b5f818152600260205260408120546001600160a01b0316806102ee5760405162461bcd60e51b815260206004820152602960248201527f4552433732313a206f776e657220717565727920666f72206e6f6e657869737460448201526832b73a103a37b5b2b760b91b60648201526084016103f7565b5f6001600160a01b0382166107815760405162461bcd60e51b815260206004820152602a60248201527f4552433732313a2062616c616e636520717565727920666f7220746865207a65604482015269726f206164647265737360b01b60648201526084016103f7565b506001600160a01b03165f9081526003602052604090205490565b428210156107ec5760405162461bcd60e51b815260206004820152601960248201527f215045524d49545f444541444c494e455f45585049524544210000000000000060448201526064016103f7565b5f838152600660205260408120546108089086908690866108bb565b90505f6108158284610f66565b5090506001600160a01b0381161580159061083557506108358186610c0e565b8061084e575061084e610847866106a1565b8385610fd1565b61089a5760405162461bcd60e51b815260206004820152601a60248201527f21494e56414c49445f5045524d49545f5349474e41545552452100000000000060448201526064016103f7565b6108a48686610ba1565b505050505050565b60606001805461030290611978565b5f6109676108c76105c7565b604080517f49ecf333e5b8c95c40fdafc95c1ad136e8914a8fb55e9dc8bb01eaa83a2df9ad6020808301919091526001600160a01b038a1682840152606082018990526080820188905260a08083018890528351808403909101815260c08301845280519082012061190160f01b60e084015260e28301949094526101028083019490945282518083039094018452610122909101909152815191012090565b90505b949350505050565b336001600160a01b038316036109ca5760405162461bcd60e51b815260206004820152601960248201527f4552433732313a20617070726f766520746f2063616c6c65720000000000000060448201526064016103f7565b335f8181526005602090815260408083206001600160a01b03871680855290835292819020805460ff191686151590811790915590519081529192917f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31910160405180910390a35050565b610a3f3383610c0e565b610a5b5760405162461bcd60e51b81526004016103f7906119b0565b610a6784848484611116565b50505050565b5f818152600260205260409020546060906001600160a01b0316610aeb5760405162461bcd60e51b815260206004820152602f60248201527f4552433732314d657461646174613a2055524920717565727920666f72206e6f60448201526e3732bc34b9ba32b73a103a37b5b2b760891b60648201526084016103f7565b5f610b0060408051602081019091525f815290565b90505f815111610b1e5760405180602001604052805f815250610b49565b80610b2884611149565b604051602001610b39929190611a18565b6040516020818303038152906040525b9392505050565b6001600160a01b039182165f90815260056020908152604080832093909416825291909152205460ff1690565b5f6001600160e01b03198216635604e22560e01b14806102ee57506102ee82611246565b5f81815260046020526040902080546001600160a01b0319166001600160a01b0384169081179091558190610bd5826106a1565b6001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92560405160405180910390a45050565b5f818152600260205260408120546001600160a01b0316610c865760405162461bcd60e51b815260206004820152602c60248201527f4552433732313a206f70657261746f7220717565727920666f72206e6f6e657860448201526b34b9ba32b73a103a37b5b2b760a11b60648201526084016103f7565b5f610c90836106a1565b9050806001600160a01b0316846001600160a01b03161480610ccb5750836001600160a01b0316610cc084610383565b6001600160a01b0316145b8061096a575061096a8185610b50565b61052a838383611295565b5f7f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f610d106102f4565b805160209182012060408051808201825260018152603160f81b90840152805192830193909352918101919091527fc89efdaa54c0f20c7adf612882df0950f5a951637e0307cdcb4c672f298b8bc660608201524660808201523060a082015260c001604051602081830303815290604052805190602001209050919050565b6001600160a01b038216610de65760405162461bcd60e51b815260206004820181905260248201527f4552433732313a206d696e7420746f20746865207a65726f206164647265737360448201526064016103f7565b5f818152600260205260409020546001600160a01b031615610e4a5760405162461bcd60e51b815260206004820152601c60248201527f4552433732313a20746f6b656e20616c7265616479206d696e7465640000000060448201526064016103f7565b6001600160a01b0382165f908152600360205260408120805460019290610e72908490611a40565b90915550505f8181526002602052604080822080546001600160a01b0319166001600160a01b03861690811790915590518392907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef908290a45050565b5f610ed9826106a1565b9050610ee55f83610ba1565b6001600160a01b0381165f908152600360205260408120805460019290610f0d908490611a53565b90915550505f8281526002602052604080822080546001600160a01b0319169055518391906001600160a01b038416907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef908390a45050565b5f5f8251604103610f9a576020830151604084015160608501515f1a610f8e878285856112a9565b94509450505050610fca565b8251604003610fc35760208301516040840151610fb886838361138e565b935093505050610fca565b505f905060025b9250929050565b5f5f5f610fde8585610f66565b90925090505f816004811115610ff657610ff6611a66565b1480156110145750856001600160a01b0316826001600160a01b0316145b1561102457600192505050610b49565b5f5f876001600160a01b0316631626ba7e60e01b888860405160240161104b929190611a7a565b60408051601f198184030181529181526020820180516001600160e01b03166001600160e01b03199094169390931790925290516110899190611a92565b5f60405180830381855afa9150503d805f81146110c1576040519150601f19603f3d011682016040523d82523d5f602084013e6110c6565b606091505b50915091508180156110d9575080516020145b801561110a57508051630b135d3f60e11b906110fe9083016020908101908401611a9d565b6001600160e01b031916145b98975050505050505050565b611121848484610cdb565b61112d848484846113bc565b610a675760405162461bcd60e51b81526004016103f790611ab8565b6060815f0361116f5750506040805180820190915260018152600360fc1b602082015290565b815f5b8115611198578061118281611b0a565b91506111919050600a83611b36565b9150611172565b5f8167ffffffffffffffff8111156111b2576111b2611790565b6040519080825280601f01601f1916602001820160405280156111dc576020820181803683370190505b5090505b841561096a576111f1600183611a53565b91506111fe600a86611b49565b611209906030611a40565b60f81b81838151811061121e5761121e611b5c565b60200101906001600160f81b03191690815f1a90535061123f600a86611b36565b94506111e0565b5f6001600160e01b031982166380ac58cd60e01b148061127657506001600160e01b03198216635b5e139f60e01b145b806102ee57506301ffc9a760e01b6001600160e01b03198316146102ee565b61129e816114b6565b61052a8383836114d7565b5f807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a08311156112de57505f90506003611385565b8460ff16601b141580156112f657508460ff16601c14155b1561130657505f90506004611385565b604080515f8082526020820180845289905260ff881692820192909252606081018690526080810185905260019060a0016020604051602081039080840390855afa158015611357573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b03811661137f575f60019250925050611385565b91505f90505b94509492505050565b5f806001600160ff1b03831660ff84901c601b016113ae878288856112a9565b935093505050935093915050565b5f6001600160a01b0384163b156114ae57604051630a85bd0160e11b81526001600160a01b0385169063150b7a02906113ff903390899088908890600401611b70565b6020604051808303815f875af1925050508015611439575060408051601f3d908101601f1916820190925261143691810190611a9d565b60015b611494573d808015611466576040519150601f19603f3d011682016040523d82523d5f602084013e61146b565b606091505b5080515f0361148c5760405162461bcd60e51b81526004016103f790611ab8565b805181602001fd5b6001600160e01b031916630a85bd0160e11b14905061096a565b50600161096a565b5f8181526006602052604081208054916114cf83611b0a565b919050555050565b826001600160a01b03166114ea826106a1565b6001600160a01b0316146115525760405162461bcd60e51b815260206004820152602960248201527f4552433732313a207472616e73666572206f6620746f6b656e2074686174206960448201526839903737ba1037bbb760b91b60648201526084016103f7565b6001600160a01b0382166115b45760405162461bcd60e51b8152602060048201526024808201527f4552433732313a207472616e7366657220746f20746865207a65726f206164646044820152637265737360e01b60648201526084016103f7565b6115be5f82610ba1565b6001600160a01b0383165f9081526003602052604081208054600192906115e6908490611a53565b90915550506001600160a01b0382165f908152600360205260408120805460019290611613908490611a40565b90915550505f8181526002602052604080822080546001600160a01b0319166001600160a01b0386811691821790925591518493918716917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef91a4505050565b6001600160e01b03198116811461069e575f5ffd5b5f60208284031215611698575f5ffd5b8135610b4981611673565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f610b4960208301846116a3565b5f602082840312156116f3575f5ffd5b5035919050565b80356001600160a01b0381168114611710575f5ffd5b919050565b5f5f60408385031215611726575f5ffd5b61172f836116fa565b946020939093013593505050565b5f5f5f6060848603121561174f575f5ffd5b611758846116fa565b9250611766602085016116fa565b929592945050506040919091013590565b5f60208284031215611787575f5ffd5b610b49826116fa565b634e487b7160e01b5f52604160045260245ffd5b5f82601f8301126117b3575f5ffd5b813567ffffffffffffffff8111156117cd576117cd611790565b604051601f8201601f19908116603f0116810167ffffffffffffffff811182821017156117fc576117fc611790565b604052818152838201602001851015611813575f5ffd5b816020850160208301375f918101602001919091529392505050565b5f5f5f5f60808587031215611842575f5ffd5b61184b856116fa565b93506020850135925060408501359150606085013567ffffffffffffffff811115611874575f5ffd5b611880878288016117a4565b91505092959194509250565b5f5f5f5f6080858703121561189f575f5ffd5b6118a8856116fa565b966020860135965060408601359560600135945092505050565b5f5f604083850312156118d3575f5ffd5b6118dc836116fa565b9150602083013580151581146118f0575f5ffd5b809150509250929050565b5f5f5f5f6080858703121561190e575f5ffd5b611917856116fa565b9350611925602086016116fa565b925060408501359150606085013567ffffffffffffffff811115611874575f5ffd5b5f5f60408385031215611958575f5ffd5b611961836116fa565b915061196f602084016116fa565b90509250929050565b600181811c9082168061198c57607f821691505b6020821081036119aa57634e487b7160e01b5f52602260045260245ffd5b50919050565b60208082526031908201527f4552433732313a207472616e736665722063616c6c6572206973206e6f74206f6040820152701ddb995c881b9bdc88185c1c1c9bdd9959607a1b606082015260800190565b5f81518060208401855e5f93019283525090919050565b5f61096a611a268386611a01565b84611a01565b634e487b7160e01b5f52601160045260245ffd5b808201808211156102ee576102ee611a2c565b818103818111156102ee576102ee611a2c565b634e487b7160e01b5f52602160045260245ffd5b828152604060208201525f61096a60408301846116a3565b5f610b498284611a01565b5f60208284031215611aad575f5ffd5b8151610b4981611673565b60208082526032908201527f4552433732313a207472616e7366657220746f206e6f6e20455243373231526560408201527131b2b4bb32b91034b6b83632b6b2b73a32b960711b606082015260800190565b5f60018201611b1b57611b1b611a2c565b5060010190565b634e487b7160e01b5f52601260045260245ffd5b5f82611b4457611b44611b22565b500490565b5f82611b5757611b57611b22565b500690565b634e487b7160e01b5f52603260045260245ffd5b6001600160a01b03858116825284166020820152604081018390526080606082018190525f90611ba2908301846116a3565b969550505050505056"

	// ERC2771ForwarderByteCodeHex is OpenZeppelin's ERC2771Forwarder (v5.7.0, standards/erc2771/solidity), constructor(name); EIP-712 version "1"; solc 0.8.35, 200 runs, no metadata.
	ERC2771ForwarderByteCodeHex = "0x610160604052348015610010575f5ffd5b5060405161107e38038061107e83398101604081905261002f91610154565b6040805180820190915260018152603160f81b60208201528190610052826100fa565b6101205261005f816100fa565b61014052815160208084019190912060e052815190820120610100524660a0526100eb60e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c0525061025f565b5f5f829050601f8151111561012d578260405163305a27a960e01b81526004016101249190610204565b60405180910390fd5b805161013882610239565b179392505050565b634e487b7160e01b5f52604160045260245ffd5b5f60208284031215610164575f5ffd5b81516001600160401b03811115610179575f5ffd5b8201601f81018413610189575f5ffd5b80516001600160401b038111156101a2576101a2610140565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101d0576101d0610140565b6040528181528282016020018610156101e7575f5ffd5b8160208401602083015e5f91810160200191909152949350505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b80516020808301519190811015610259575f198160200360031b1b821691505b50919050565b60805160a05160c05160e051610100516101205161014051610dce6102b05f395f6103bc01525f61038c01525f6109db01525f6109b301525f61090e01525f61093801525f6109620152610dce5ff3fe608060405260043610610049575f3560e01c806319d8d38c1461004d5780637ecebe001461008157806384b0196e146100c3578063ccf96b4a146100ea578063df905caf146100ff575b5f5ffd5b348015610058575f5ffd5b5061006c610067366004610af3565b610112565b60405190151581526020015b60405180910390f35b34801561008c575f5ffd5b506100b561009b366004610b45565b6001600160a01b03165f9081526002602052604090205490565b604051908152602001610078565b3480156100ce575f5ffd5b506100d7610142565b6040516100789796959493929190610b8e565b6100fd6100f8366004610c24565b610184565b005b6100fd61010d366004610af3565b6102a8565b5f5f5f5f61011f85610303565b509250925092508280156101305750815b80156101395750805b95945050505050565b5f6060805f5f5f6060610153610385565b61015b6103b5565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b6001600160a01b038116155f80805b85811015610242578686828181106101ad576101ad610ca6565b90506020028101906101bf9190610cba565b6101cd906040013584610cd8565b92505f6101fd8888848181106101e5576101e5610ca6565b90506020028101906101f79190610cba565b866103e0565b9050806102395787878381811061021657610216610ca6565b90506020028101906102289190610cba565b610236906040013584610cd8565b92505b50600101610193565b50348214610271576040516370647f7960e01b8152600481018390523460248201526044015b60405180910390fd5b80156102a0578215610296576040516339c6e3b760e01b815260040160405180910390fd5b6102a084826105bb565b505050505050565b806040013534146102d857604080516370647f7960e01b8152908201356004820152346024820152604401610268565b6102e38160016103e0565b6103005760405163d6bda27560e01b815260040160405180910390fd5b50565b5f5f5f5f5f5f61031287610632565b909250905061032f61032a6040890160208a01610b45565b610774565b4261034060a08a0160808b01610cf7565b65ffffffffffff161015838015610374575061035f60208a018a610b45565b6001600160a01b0316836001600160a01b0316145b919750955093509150509193509193565b60606103b07f00000000000000000000000000000000000000000000000000000000000000006107ed565b905090565b60606103b07f00000000000000000000000000000000000000000000000000000000000000006107ed565b5f5f5f5f5f6103ee87610303565b935093509350935085156104b4578361043c576104116040880160208901610b45565b60405163d2650cd160e01b81526001600160a01b039091166004820152306024820152604401610268565b826104755761045160a0880160808901610cf7565b604051634a777ac560e11b815265ffffffffffff9091166004820152602401610268565b816104b457806104886020890189610b45565b604051636422d02b60e11b81526001600160a01b03928316600482015291166024820152604401610268565b8380156104be5750815b80156104c75750825b156105b1576001600160a01b0381165f908152600260205260408120805460018101909155905060608801355f61050460408b0160208c01610b45565b905060408a01355f61051960a08d018d610d1c565b61052660208f018f610b45565b60405160200161053893929190610d66565b60405160208183030381529060405290505f5f5f83516020850186888af19a505a9050610565818e61082a565b604080518781528c151560208201526001600160a01b038916917f842fb24a83793558587a3dab2be7674da4a51d09c5542d6dd354e5d0ea70813c910160405180910390a25050505050505b5050505092915050565b804710156105e55760405163cf47918160e01b815247600482015260248101829052604401610268565b6105fe828260405180602001604052805f815250610842565b15610607575050565b3d1561061957610615610857565b5050565b60405163d6bda27560e01b815260040160405180910390fd5b5f80808061074f61064660c0870187610d1c565b6107487f7f96328b83274ebc7c1cf4f7a3abda602b51a78b7fa1d86a2ce353d75e587cac61067760208b018b610b45565b61068760408c0160208d01610b45565b8b604001358c606001356106a68e5f01602081019061009b9190610b45565b8e60800160208101906106b99190610cf7565b8f8060a001906106c99190610d1c565b6040516106d7929190610d8c565b6040805191829003822060208301999099526001600160a01b0397881690820152959094166060860152608085019290925260a084015260c083015265ffffffffffff1660e08201526101008101919091526101200160405160208183030381529060405280519060200120610862565b9190610894565b5090925090505f81600381111561076857610768610d9b565b14959194509092505050565b6040513060248201525f90819060440160408051601f19818403018152919052602080820180516001600160e01b031663572b6c0560e01b17815282519293505f928392839290918391895afa92503d91505f5190508280156107d8575060208210155b80156107e357505f81115b9695505050505050565b60605f6107f9836108db565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b610839603f6060830135610daf565b82101561061557fe5b5f5f5f83516020850186885af1949350505050565b6040513d5f823e3d81fd5b5f61088e61086e610902565b8360405161190160f01b8152600281019290925260228201526042902090565b92915050565b5f808060418490036108c8578435602086013560408701355f1a6108ba89828585610a2b565b9550955095505050506108d2565b505f915060029050825b93509350939050565b5f60ff8216601f81111561088e57604051632cd44ac360e21b815260040160405180910390fd5b5f306001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001614801561095a57507f000000000000000000000000000000000000000000000000000000000000000046145b1561098457507f000000000000000000000000000000000000000000000000000000000000000090565b6103b0604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0841115610a6457505f91506003905082610ae9565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610ab5573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b038116610ae057505f925060019150829050610ae9565b92505f91508190505b9450945094915050565b5f60208284031215610b03575f5ffd5b813567ffffffffffffffff811115610b19575f5ffd5b820160e08185031215610b2a575f5ffd5b9392505050565b6001600160a01b0381168114610300575f5ffd5b5f60208284031215610b55575f5ffd5b8135610b2a81610b31565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b60ff60f81b8816815260e060208201525f610bac60e0830189610b60565b8281036040840152610bbe8189610b60565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b81811015610c13578351835260209384019390920191600101610bf5565b50909b9a5050505050505050505050565b5f5f5f60408486031215610c36575f5ffd5b833567ffffffffffffffff811115610c4c575f5ffd5b8401601f81018613610c5c575f5ffd5b803567ffffffffffffffff811115610c72575f5ffd5b8660208260051b8401011115610c86575f5ffd5b602091820194509250840135610c9b81610b31565b809150509250925092565b634e487b7160e01b5f52603260045260245ffd5b5f823560de19833603018112610cce575f5ffd5b9190910192915050565b8082018082111561088e57634e487b7160e01b5f52601160045260245ffd5b5f60208284031215610d07575f5ffd5b813565ffffffffffff81168114610b2a575f5ffd5b5f5f8335601e19843603018112610d31575f5ffd5b83018035915067ffffffffffffffff821115610d4b575f5ffd5b602001915036819003821315610d5f575f5ffd5b9250929050565b8284823760609190911b6bffffffffffffffffffffffff19169101908152601401919050565b818382375f9101908152919050565b634e487b7160e01b5f52602160045260245ffd5b5f82610dc957634e487b7160e01b5f52601260045260245ffd5b50049056"

	// ERC2771RecipientMockByteCodeHex is standards/erc2771/solidity/mocks/ERC2771RecipientMock.sol, constructor(trustedForwarder); solc 0.8.35, 200 runs, no metadata.
	ERC2771RecipientMockByteCodeHex = "0x60a0604052348015600e575f5ffd5b50604051610827380380610827833981016040819052602b91603b565b6001600160a01b03166080526066565b5f60208284031215604a575f5ffd5b81516001600160a01b0381168114605f575f5ffd5b9392505050565b6080516107a26100855f395f8181610188015261030601526107a25ff3fe608060405260043610610078575f3560e01c80634dc415de1161004c5780634dc415de14610135578063572b6c051461014b5780637da0a8771461017a578063e1112648146101ac575f5ffd5b80626e75ec1461007c5780630568e65e146100a6578063256fec88146100df57806342966c6814610116575b5f5ffd5b348015610087575f5ffd5b506100906101bf565b60405161009d9190610475565b60405180910390f35b3480156100b1575f5ffd5b506100d16100c03660046104aa565b5f6020819052908152604090205481565b60405190815260200161009d565b3480156100ea575f5ffd5b506001546100fe906001600160a01b031681565b6040516001600160a01b03909116815260200161009d565b348015610121575f5ffd5b506100d16101303660046104d7565b61024b565b348015610140575f5ffd5b506101496102d3565b005b348015610156575f5ffd5b5061016a6101653660046104aa565b610304565b604051901515815260200161009d565b348015610185575f5ffd5b507f00000000000000000000000000000000000000000000000000000000000000006100fe565b6100fe6101ba3660046104ee565b610336565b600280546101cc9061055c565b80601f01602080910402602001604051908101604052809291908181526020018280546101f89061055c565b80156102435780601f1061021a57610100808354040283529160200191610243565b820191905f5260205f20905b81548152906001019060200180831161022657829003601f168201915b505050505081565b5f5f5f5b8381101561028d57604080516020810184905290810182905260600160408051601f198184030181529190528051602090910120915060010161024f565b5060015f5f61029a6103f2565b6001600160a01b03166001600160a01b031681526020019081526020015f205f8282546102c791906105a8565b90915550909392505050565b6102db6103f2565b6040516357bbfc4b60e11b81526001600160a01b03909116600482015260240160405180910390fd5b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0390811691161490565b5f5f6103406103f2565b6001600160a01b0381165f908152602081905260408120805492935090610366836105bb565b9091555050600180546001600160a01b0319166001600160a01b03831617905561038e610438565b60029161039c91908361063e565b50336001600160a01b0382167f7aa428dc6f314adf31a85c92cec13988fc74509b27e589f92f69a7942375ce95346103d2610438565b6040516103e1939291906106f9565b60405180910390a390505b92915050565b5f36601480821080159061040a575061040a33610304565b156104305761041d36828403815f61072e565b61042691610755565b60601c9250505090565b339250505090565b365f816014808210801590610451575061045133610304565b1561046e576104648183035f368161072e565b9350935050509091565b5f36610464565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f602082840312156104ba575f5ffd5b81356001600160a01b03811681146104d0575f5ffd5b9392505050565b5f602082840312156104e7575f5ffd5b5035919050565b5f5f602083850312156104ff575f5ffd5b823567ffffffffffffffff811115610515575f5ffd5b8301601f81018513610525575f5ffd5b803567ffffffffffffffff81111561053b575f5ffd5b85602082840101111561054c575f5ffd5b6020919091019590945092505050565b600181811c9082168061057057607f821691505b60208210810361058e57634e487b7160e01b5f52602260045260245ffd5b50919050565b634e487b7160e01b5f52601160045260245ffd5b808201808211156103ec576103ec610594565b5f600182016105cc576105cc610594565b5060010190565b634e487b7160e01b5f52604160045260245ffd5b601f821115610639578282111561063957805f5260205f20601f840160051c602085101561061257505f5b90810190601f840160051c035f5b81811015610635575f83820155600101610620565b5050505b505050565b67ffffffffffffffff831115610656576106566105d3565b61066a83610664835461055c565b836105e7565b5f601f84116001811461069b575f85156106845750838201355b5f19600387901b1c1916600186901b1783556106f2565b5f83815260208120601f198716915b828110156106ca57868501358255602094850194600190920191016106aa565b50868210156106e6575f1960f88860031b161c19848701351681555b505060018560011b0183555b5050505050565b83815260406020820152816040820152818360608301375f818301606090810191909152601f909201601f1916010192915050565b5f5f8585111561073c575f5ffd5b83861115610748575f5ffd5b5050820193919092039150565b80356bffffffffffffffffffffffff19811690601484101561079b576bffffffffffffffffffffffff196bffffffffffffffffffffffff198560140360031b1b82161691505b509291505056"

	// ERC3009ByteCodeHex is OpenZeppelin's ERC3009 (v5.7.0) plus mint/burn, constructor(name, symbol); EIP-712 version "1".
	ERC3009ByteCodeHex = "0x610160604052348015610010575f5ffd5b5060405161166038038061166083398101604081905261002f91610203565b6040805180820190915260018152603160f81b602082015282908183600361005783826102f7565b50600461006482826102f7565b5050506100768261012060201b60201c565b6101205261008381610120565b61014052815160208084019190912060e052815190820120610100524660a05261010f60e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c0525061040d9050565b5f5f829050601f81511115610153578260405163305a27a960e01b815260040161014a91906103b5565b60405180910390fd5b805161015e826103ea565b179392505050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610189575f5ffd5b81516001600160401b038111156101a2576101a2610166565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101d0576101d0610166565b6040528181528382016020018510156101e7575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f60408385031215610214575f5ffd5b82516001600160401b03811115610229575f5ffd5b6102358582860161017a565b602085015190935090506001600160401b03811115610252575f5ffd5b61025e8582860161017a565b9150509250929050565b600181811c9082168061027c57607f821691505b60208210810361029a57634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156102f257828211156102f257805f5260205f20601f840160051c60208510156102cb57505f5b90810190601f840160051c035f5b818110156102ee575f838201556001016102d9565b5050505b505050565b81516001600160401b0381111561031057610310610166565b6103248161031e8454610268565b846102a0565b6020601f821160018114610356575f831561033f5750848201515b5f19600385901b1c1916600184901b1784556103ae565b5f84815260208120601f198516915b828110156103855787850151825560209485019460019092019101610365565b50848210156103a257868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b8051602080830151919081101561029a575f1960209190910360031b1b16919050565b60805160a05160c05160e05161010051610120516101405161120261045e5f395f6107f201525f6107c201525f610b6f01525f610b4701525f610aa201525f610acc01525f610af601526112025ff3fe608060405234801561000f575f5ffd5b50600436106100fb575f3560e01c806384b0196e11610093578063dd62ed3e11610063578063dd62ed3e1461020d578063e3ee160e14610245578063e94a010214610258578063ef55bec614610290575f5ffd5b806384b0196e146101c457806395d89b41146101df5780639dc29fac146101e7578063a9059cbb146101fa575f5ffd5b8063313ce567116100ce578063313ce5671461016557806340c10f19146101745780635a049a701461018957806370a082311461019c575f5ffd5b806306fdde03146100ff578063095ea7b31461011d57806318160ddd1461014057806323b872dd14610152575b5f5ffd5b6101076102a3565b6040516101149190610f10565b60405180910390f35b61013061012b366004610f44565b610333565b6040519015158152602001610114565b6002545b604051908152602001610114565b610130610160366004610f6c565b61034c565b60405160128152602001610114565b610187610182366004610f44565b61036f565b005b610187610197366004610fb6565b61037d565b6101446101aa366004611000565b6001600160a01b03165f9081526020819052604090205490565b6101cc610435565b6040516101149796959493929190611019565b610107610477565b6101876101f5366004610f44565b610486565b610130610208366004610f44565b610490565b61014461021b3660046110af565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b6101876102533660046110e0565b61049d565b610130610266366004610f44565b6001600160a01b03919091165f908152600760209081526040808320938352929052205460ff1690565b61018761029e3660046110e0565b610537565b6060600380546102b29061115b565b80601f01602080910402602001604051908101604052809291908181526020018280546102de9061115b565b80156103295780601f1061030057610100808354040283529160200191610329565b820191905f5260205f20905b81548152906001019060200180831161030c57829003601f168201915b5050505050905090565b5f33610340818585610601565b60019150505b92915050565b5f33610359858285610613565b61036485858561068f565b506001949350505050565b61037982826106ec565b5050565b604080517f158b0a9edf7a828aad02f63cd515c68ef2f50ba807396f6d12842833a159742960208201526001600160a01b03871691810191909152606081018590525f906103e4906080015b60405160208183030381529060405280519060200120610720565b90506103f28185858561074c565b6001600160a01b0316866001600160a01b03161461042357604051631df081fd60e21b815260040160405180910390fd5b61042d8686610778565b505050505050565b5f6060805f5f5f60606104466107bb565b61044e6107eb565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b6060600480546102b29061115b565b6103798282610816565b5f3361034081858561068f565b5f6104de7f7c7c6cdb67a18743f49ec6fa9b35f50d52ed05cbed4cc592e13b44501c1a22678b8b8b8b8b8b6040516020016103c99796959493929190611193565b90506104ec8185858561074c565b6001600160a01b03168a6001600160a01b03161461051d57604051631df081fd60e21b815260040160405180910390fd5b61052b8a8a8a8a8a8a61084a565b50505050505050505050565b5f6105787fd099cc98ef71107a616c4f0f941f04c322d8e254fe26b3c6668db87aae413de88b8b8b8b8b8b6040516020016103c99796959493929190611193565b90506105868185858561074c565b6001600160a01b03168a6001600160a01b0316146105b757604051631df081fd60e21b815260040160405180910390fd5b886001600160a01b03811633146105f25760405163ec442f0560e01b81526001600160a01b0390911660048201526024015b60405180910390fd5b5061052b8a8a8a8a8a8a61084a565b61060e838383600161089e565b505050565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f19811015610689578181101561067b57604051637dc7a0d960e11b81526001600160a01b038416600482015260248101829052604481018390526064016105e9565b61068984848484035f61089e565b50505050565b6001600160a01b0383166106b857604051634b637e8f60e11b81525f60048201526024016105e9565b6001600160a01b0382166106e15760405163ec442f0560e01b81525f60048201526024016105e9565b61060e838383610970565b6001600160a01b0382166107155760405163ec442f0560e01b81525f60048201526024016105e9565b6103795f8383610970565b5f61034661072c610a96565b8360405161190160f01b8152600281019290925260228201526042902090565b5f5f5f5f61075c88888888610bbf565b92509250925061076c8282610c87565b50909695505050505050565b6107828282610d3f565b60405181906001600160a01b038416907f1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d81905f90a35050565b60606107e67f0000000000000000000000000000000000000000000000000000000000000000610dc9565b905090565b60606107e67f0000000000000000000000000000000000000000000000000000000000000000610dc9565b6001600160a01b03821661083f57604051634b637e8f60e11b81525f60048201526024016105e9565b610379825f83610970565b6108548383610e06565b61085e8682610d3f565b60405181906001600160a01b038816907f98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5905f90a361042d86868661068f565b6001600160a01b0384166108c75760405163e602df0560e01b81525f60048201526024016105e9565b6001600160a01b0383166108f057604051634a1406b160e11b81525f60048201526024016105e9565b6001600160a01b038085165f908152600160209081526040808320938716835292905220829055801561068957826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b9258460405161096291815260200190565b60405180910390a350505050565b6001600160a01b03831661099a578060025f82825461098f91906111cf565b90915550610a0a9050565b6001600160a01b0383165f90815260208190526040902054818110156109ec5760405163391434e360e21b81526001600160a01b038516600482015260248101829052604481018390526064016105e9565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b038216610a2657600280548290039055610a44565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051610a8991815260200190565b60405180910390a3505050565b5f306001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016148015610aee57507f000000000000000000000000000000000000000000000000000000000000000046145b15610b1857507f000000000000000000000000000000000000000000000000000000000000000090565b6107e6604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0841115610bf857505f91506003905082610c7d565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610c49573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b038116610c7457505f925060019150829050610c7d565b92505f91508190505b9450945094915050565b5f826003811115610c9a57610c9a6111ee565b03610ca3575050565b6001826003811115610cb757610cb76111ee565b03610cd55760405163f645eedf60e01b815260040160405180910390fd5b6002826003811115610ce957610ce96111ee565b03610d0a5760405163fce698f760e01b8152600481018290526024016105e9565b6003826003811115610d1e57610d1e6111ee565b03610379576040516335e2f38360e21b8152600481018290526024016105e9565b6001600160a01b0382165f9081526007602090815260408083208484529091529020548290829060ff1615610d9857604051638f7808c160e01b81526001600160a01b03909216600483015260248201526044016105e9565b50506001600160a01b039091165f90815260076020908152604080832093835292905220805460ff19166001179055565b60605f610dd583610e75565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b81811665800000000000165f8115610e2557610e20610e9c565b610e2d565b610e2d610ea6565b65ffffffffffff1690508119841681118015610e4b57508119831681105b8484909161042d57604051634a931c1760e01b8152600481019290925260248201526044016105e9565b5f60ff8216601f81111561034657604051632cd44ac360e21b815260040160405180910390fd5b5f6107e643610eac565b5f6107e6425b5f65ffffffffffff821115610ede576040516306dfcc6560e41b815260306004820152602481018390526044016105e9565b5090565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f610f226020830184610ee2565b9392505050565b80356001600160a01b0381168114610f3f575f5ffd5b919050565b5f5f60408385031215610f55575f5ffd5b610f5e83610f29565b946020939093013593505050565b5f5f5f60608486031215610f7e575f5ffd5b610f8784610f29565b9250610f9560208501610f29565b929592945050506040919091013590565b803560ff81168114610f3f575f5ffd5b5f5f5f5f5f60a08688031215610fca575f5ffd5b610fd386610f29565b945060208601359350610fe860408701610fa6565b94979396509394606081013594506080013592915050565b5f60208284031215611010575f5ffd5b610f2282610f29565b60ff60f81b8816815260e060208201525f61103760e0830189610ee2565b82810360408401526110498189610ee2565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b8181101561109e578351835260209384019390920191600101611080565b50909b9a5050505050505050505050565b5f5f604083850312156110c0575f5ffd5b6110c983610f29565b91506110d760208401610f29565b90509250929050565b5f5f5f5f5f5f5f5f5f6101208a8c0312156110f9575f5ffd5b6111028a610f29565b985061111060208b01610f29565b975060408a0135965060608a0135955060808a0135945060a08a0135935061113a60c08b01610fa6565b989b979a50959894979396929550929360e081013593506101000135919050565b600181811c9082168061116f57607f821691505b60208210810361118d57634e487b7160e01b5f52602260045260245ffd5b50919050565b9687526001600160a01b0395861660208801529390941660408601526060850191909152608084015260a083019190915260c082015260e00190565b8082018082111561034657634e487b7160e01b5f52601160045260245ffd5b634e487b7160e01b5f52602160045260245ffd"

	// ERC4626ByteCodeHex is OpenZeppelin's mocks/token/ERC4626Mock.sol (v5.7.0) built on standards/erc4626/solidity: ERC4626 over constructor(underlying) plus share mint/burn, name "ERC4626Mock", symbol "E4626M"; solc 0.8.35, 200 runs, no metadata.
	ERC4626ByteCodeHex = "0x60c060405234801561000f575f5ffd5b5060405161146d38038061146d83398101604081905261002e91610101565b806040518060400160405280600b81526020016a455243343632364d6f636b60a81b8152506040518060400160405280600681526020016545343632364d60d01b815250816003908161008191906101d1565b50600461008e82826101d1565b5050505f5f6100a2836100ce60201b60201c565b91509150816100b25760126100b4565b805b60ff1660a05250506001600160a01b03166080525061028f565b63313ce56760e01b5f818152908190602082600481875afa5f51601f3d1190911661010082101695908602945092505050565b5f60208284031215610111575f5ffd5b81516001600160a01b0381168114610127575f5ffd5b9392505050565b634e487b7160e01b5f52604160045260245ffd5b600181811c9082168061015657607f821691505b60208210810361017457634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101cc57828211156101cc57805f5260205f20601f840160051c60208510156101a557505f5b90810190601f840160051c035f5b818110156101c8575f838201556001016101b3565b5050505b505050565b81516001600160401b038111156101ea576101ea61012e565b6101fe816101f88454610142565b8461017a565b6020601f821160018114610230575f83156102195750848201515b5f19600385901b1c1916600184901b178455610288565b5f84815260208120601f198516915b8281101561025f578785015182556020948501946001909201910161023f565b508482101561027c57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b60805160a0516111a86102c55f395f61055801525f8181610260015281816103dc01528181610bb00152610bdc01526111a85ff3fe608060405234801561000f575f5ffd5b50600436106101a1575f3560e01c806370a08231116100f3578063ba08765211610093578063ce96cb771161006e578063ce96cb771461037b578063d905777e1461038e578063dd62ed3e146103a1578063ef8b30f714610368575f5ffd5b8063ba08765214610355578063c63d75b61461028a578063c6e6f59214610368575f5ffd5b80639dc29fac116100ce5780639dc29fac14610309578063a9059cbb1461031c578063b3d7f6b91461032f578063b460af9414610342575f5ffd5b806370a08231146102c657806394bf804d146102ee57806395d89b4114610301575f5ffd5b806323b872dd1161015e578063402d267d11610139578063402d267d1461028a57806340c10f191461029e5780634cdad506146101d55780636e553f65146102b3575f5ffd5b806323b872dd14610226578063313ce5671461023957806338d52e0f14610253575f5ffd5b806301e1d114146101a557806306fdde03146101c057806307a2d13a146101d5578063095ea7b3146101e85780630a28a4771461020b57806318160ddd1461021e575b5f5ffd5b6101ad6103d9565b6040519081526020015b60405180910390f35b6101c8610468565b6040516101b79190610e45565b6101ad6101e3366004610e7a565b6104f8565b6101fb6101f6366004610eac565b610509565b60405190151581526020016101b7565b6101ad610219366004610e7a565b610520565b6002546101ad565b6101fb610234366004610ed4565b61052c565b610241610551565b60405160ff90911681526020016101b7565b6040516001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001681526020016101b7565b6101ad610298366004610f0e565b505f1990565b6102b16102ac366004610eac565b61057c565b005b6101ad6102c1366004610f27565b61058a565b6101ad6102d4366004610f0e565b6001600160a01b03165f9081526020819052604090205490565b6101ad6102fc366004610f27565b6105bb565b6101c86105d6565b6102b1610317366004610eac565b6105e5565b6101fb61032a366004610eac565b6105ef565b6101ad61033d366004610e7a565b6105fc565b6101ad610350366004610f51565b610608565b6101ad610363366004610f51565b61065e565b6101ad610376366004610e7a565b6106ab565b6101ad610389366004610f0e565b6106b6565b6101ad61039c366004610f0e565b6106bf565b6101ad6103af366004610f8a565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b5f7f00000000000000000000000000000000000000000000000000000000000000006040516370a0823160e01b81523060048201526001600160a01b0391909116906370a0823190602401602060405180830381865afa15801561043f573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906104639190610fb2565b905090565b60606003805461047790610fc9565b80601f01602080910402602001604051908101604052809291908181526020018280546104a390610fc9565b80156104ee5780601f106104c5576101008083540402835291602001916104ee565b820191905f5260205f20905b8154815290600101906020018083116104d157829003601f168201915b5050505050905090565b5f610503825f6106dc565b92915050565b5f33610516818585610714565b5060019392505050565b5f610503826001610726565b5f33610539858285610755565b6105448585856107be565b60019150505b9392505050565b5f610463817f0000000000000000000000000000000000000000000000000000000000000000611015565b610586828261081b565b5050565b5f5f1961059b565b60405180910390fd5b5f6105a5856106ab565b90506105b33385878461084f565b949350505050565b5f5f195f6105c8856105fc565b90506105b33385838861084f565b60606004805461047790610fc9565b61058682826108bf565b5f336105168185856107be565b5f6105038260016106dc565b5f5f610613836106b6565b90508085111561063c57828582604051633fa733bb60e21b81526004016105929392919061102e565b5f61064686610520565b905061065533868689856108f3565b95945050505050565b5f5f610669836106bf565b90508085111561069257828582604051632e52afbb60e21b81526004016105929392919061102e565b5f61069c866104f8565b9050610655338686848a6108f3565b5f610503825f610726565b5f6105036101e3835b6001600160a01b0381165f90815260208190526040812054610503565b5f61054a6106e86103d9565b6106f390600161104f565b6106fe5f600a611145565b60025461070b919061104f565b85919085610992565b61072183838360016109d4565b505050565b5f61054a61073582600a611145565b600254610742919061104f565b61074a6103d9565b61070b90600161104f565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f198110156107b857818110156107aa57828183604051637dc7a0d960e11b81526004016105929392919061102e565b6107b884848484035f6109d4565b50505050565b6001600160a01b0383166107e757604051634b637e8f60e11b81525f6004820152602401610592565b6001600160a01b0382166108105760405163ec442f0560e01b81525f6004820152602401610592565b610721838383610a98565b6001600160a01b0382166108445760405163ec442f0560e01b81525f6004820152602401610592565b6105865f8383610a98565b6108598483610bab565b610863838261081b565b826001600160a01b0316846001600160a01b03167fdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d784846040516108b1929190918252602082015260400190565b60405180910390a350505050565b6001600160a01b0382166108e857604051634b637e8f60e11b81525f6004820152602401610592565b610586825f83610a98565b826001600160a01b0316856001600160a01b03161461091757610917838683610755565b61092183826108bf565b61092b8483610bd7565b826001600160a01b0316846001600160a01b0316866001600160a01b03167ffbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db8585604051610983929190918252602082015260400190565b60405180910390a45050505050565b5f6109bf61099f83610c02565b80156109ba57505f84806109b5576109b5611153565b868809115b151590565b6109ca868686610c2e565b610655919061104f565b6001600160a01b0384166109fd5760405163e602df0560e01b81525f6004820152602401610592565b6001600160a01b038316610a2657604051634a1406b160e11b81525f6004820152602401610592565b6001600160a01b038085165f90815260016020908152604080832093871683529290522082905580156107b857826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925846040516108b191815260200190565b6001600160a01b038316610ac2578060025f828254610ab7919061104f565b90915550610b1f9050565b6001600160a01b0383165f9081526020819052604090205481811015610b015783818360405163391434e360e21b81526004016105929392919061102e565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b038216610b3b57600280548290039055610b59565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051610b9e91815260200190565b60405180910390a3505050565b6105867f0000000000000000000000000000000000000000000000000000000000000000833084610cde565b6105867f00000000000000000000000000000000000000000000000000000000000000008383610d14565b5f6002826003811115610c1757610c17611167565b610c21919061117b565b60ff166001149050919050565b5f5f5f610c3b8686610d49565b91509150815f03610c5f57838181610c5557610c55611153565b049250505061054a565b818411610c7657610c766003851502601118610d65565b5f848688095f868103871696879004966002600389028118808a02820302808a02820302808a02820302808a02820302808a02820302808a02909103029181900381900460010185841190960395909502919093039390930492909217029150509392505050565b610cec848484846001610d76565b6107b857604051635274afe760e01b81526001600160a01b0385166004820152602401610592565b610d218383836001610de3565b61072157604051635274afe760e01b81526001600160a01b0384166004820152602401610592565b5f805f1983850993909202808410938190039390930393915050565b634e487b715f52806020526024601cfd5b6040516323b872dd60e01b5f8181526001600160a01b038781166004528616602452604485905291602083606481808c5af1925060015f51148316610dd2578383151615610dc6573d5f823e3d81fd5b5f883b113d1516831692505b604052505f60605295945050505050565b60405163a9059cbb60e01b5f8181526001600160a01b038616600452602485905291602083604481808b5af1925060015f51148316610e39578383151615610e2d573d5f823e3d81fd5b5f873b113d1516831692505b60405250949350505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f60208284031215610e8a575f5ffd5b5035919050565b80356001600160a01b0381168114610ea7575f5ffd5b919050565b5f5f60408385031215610ebd575f5ffd5b610ec683610e91565b946020939093013593505050565b5f5f5f60608486031215610ee6575f5ffd5b610eef84610e91565b9250610efd60208501610e91565b929592945050506040919091013590565b5f60208284031215610f1e575f5ffd5b61054a82610e91565b5f5f60408385031215610f38575f5ffd5b82359150610f4860208401610e91565b90509250929050565b5f5f5f60608486031215610f63575f5ffd5b83359250610f7360208501610e91565b9150610f8160408501610e91565b90509250925092565b5f5f60408385031215610f9b575f5ffd5b610fa483610e91565b9150610f4860208401610e91565b5f60208284031215610fc2575f5ffd5b5051919050565b600181811c90821680610fdd57607f821691505b602082108103610ffb57634e487b7160e01b5f52602260045260245ffd5b50919050565b634e487b7160e01b5f52601160045260245ffd5b60ff818116838216019081111561050357610503611001565b6001600160a01b039390931683526020830191909152604082015260600190565b8082018082111561050357610503611001565b6001815b600184111561109d5780850481111561108157611081611001565b600184161561108f57908102905b60019390931c928002611066565b935093915050565b5f826110b357506001610503565b816110bf57505f610503565b81600181146110d557600281146110df576110fb565b6001915050610503565b60ff8411156110f0576110f0611001565b50506001821b610503565b5060208310610133831016604e8410600b841016171561111e575081810a610503565b61112a5f198484611062565b805f190482111561113d5761113d611001565b029392505050565b5f61054a60ff8416836110a5565b634e487b7160e01b5f52601260045260245ffd5b634e487b7160e01b5f52602160045260245ffd5b5f60ff83168061119957634e487b7160e01b5f52601260045260245ffd5b8060ff8416069150509291505056"

	// ERC1271WalletByteCodeHex is OpenZeppelin's mocks/ERC1271WalletMock.sol (v5.7.0): Ownable, isValidSignature accepts the owner's ECDSA signature; constructor(originalOwner); solc 0.8.35, 200 runs, no metadata.
	ERC1271WalletByteCodeHex = "0x6080604052348015600e575f5ffd5b506040516105ac3803806105ac833981016040819052602b9160b4565b806001600160a01b038116605857604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b605f816065565b505060df565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f6020828403121560c3575f5ffd5b81516001600160a01b038116811460d8575f5ffd5b9392505050565b6104c0806100ec5f395ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c80631626ba7e1461004e578063715018a61461007f5780638da5cb5b14610089578063f2fde38b146100a3575b5f5ffd5b61006161005c3660046103c9565b6100b6565b6040516001600160e01b031990911681526020015b60405180910390f35b6100876100f0565b005b5f546040516001600160a01b039091168152602001610076565b6100876100b1366004610486565b610103565b5f80546001600160a01b03166100cc8484610145565b6001600160a01b0316146100e0575f6100e9565b630b135d3f60e11b5b9392505050565b6100f861016d565b6101015f610199565b565b61010b61016d565b6001600160a01b03811661013957604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b61014281610199565b50565b5f5f5f5f61015386866101e8565b9250925092506101638282610231565b5090949350505050565b5f546001600160a01b031633146101015760405163118cdaa760e01b8152336004820152602401610130565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f5f5f835160410361021f576020840151604085015160608601515f1a610211888285856102ed565b95509550955050505061022a565b505081515f91506002905b9250925092565b5f826003811115610244576102446104ac565b0361024d575050565b6001826003811115610261576102616104ac565b0361027f5760405163f645eedf60e01b815260040160405180910390fd5b6002826003811115610293576102936104ac565b036102b45760405163fce698f760e01b815260048101829052602401610130565b60038260038111156102c8576102c86104ac565b036102e9576040516335e2f38360e21b815260048101829052602401610130565b5050565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a084111561032657505f915060039050826103ab565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610377573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b0381166103a257505f9250600191508290506103ab565b92505f91508190505b9450945094915050565b634e487b7160e01b5f52604160045260245ffd5b5f5f604083850312156103da575f5ffd5b82359150602083013567ffffffffffffffff8111156103f7575f5ffd5b8301601f81018513610407575f5ffd5b803567ffffffffffffffff811115610421576104216103b5565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610450576104506103b5565b604052818152828201602001871015610467575f5ffd5b816020840160208301375f602083830101528093505050509250929050565b5f60208284031215610496575f5ffd5b81356001600160a01b03811681146100e9575f5ffd5b634e487b7160e01b5f52602160045260245ffd"

	// ERC1271WalletRuntimeHex is ERC1271WalletByteCodeHex's runtime code, for a state override; the owner sits in storage slot 0.
	ERC1271WalletRuntimeHex = "0x608060405234801561000f575f5ffd5b506004361061004a575f3560e01c80631626ba7e1461004e578063715018a61461007f5780638da5cb5b14610089578063f2fde38b146100a3575b5f5ffd5b61006161005c3660046103c9565b6100b6565b6040516001600160e01b031990911681526020015b60405180910390f35b6100876100f0565b005b5f546040516001600160a01b039091168152602001610076565b6100876100b1366004610486565b610103565b5f80546001600160a01b03166100cc8484610145565b6001600160a01b0316146100e0575f6100e9565b630b135d3f60e11b5b9392505050565b6100f861016d565b6101015f610199565b565b61010b61016d565b6001600160a01b03811661013957604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b61014281610199565b50565b5f5f5f5f61015386866101e8565b9250925092506101638282610231565b5090949350505050565b5f546001600160a01b031633146101015760405163118cdaa760e01b8152336004820152602401610130565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f5f5f835160410361021f576020840151604085015160608601515f1a610211888285856102ed565b95509550955050505061022a565b505081515f91506002905b9250925092565b5f826003811115610244576102446104ac565b0361024d575050565b6001826003811115610261576102616104ac565b0361027f5760405163f645eedf60e01b815260040160405180910390fd5b6002826003811115610293576102936104ac565b036102b45760405163fce698f760e01b815260048101829052602401610130565b60038260038111156102c8576102c86104ac565b036102e9576040516335e2f38360e21b815260048101829052602401610130565b5050565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a084111561032657505f915060039050826103ab565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610377573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b0381166103a257505f9250600191508290506103ab565b92505f91508190505b9450945094915050565b634e487b7160e01b5f52604160045260245ffd5b5f5f604083850312156103da575f5ffd5b82359150602083013567ffffffffffffffff8111156103f7575f5ffd5b8301601f81018513610407575f5ffd5b803567ffffffffffffffff811115610421576104216103b5565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610450576104506103b5565b604052818152828201602001871015610467575f5ffd5b816020840160208301375f602083830101528093505050509250929050565b5f60208284031215610496575f5ffd5b81356001600160a01b03811681146100e9575f5ffd5b634e487b7160e01b5f52602160045260245ffd"

	// ERC7739AccountMockByteCodeHex is standards/erc7739/solidity/mocks/ERC7739AccountMock.sol (OpenZeppelin v5.7.0 ERC7739 + SignerECDSA), an ERC-1271 account
	// that only accepts its ECDSA signer through TypedDataSign or PersonalSign nested hashes, constructor(name, version, signer); solc 0.8.35, 200 runs, no metadata.
	ERC7739AccountMockByteCodeHex = "0x610160604052348015610010575f5ffd5b50604051610f9e380380610f9e83398101604081905261002f916101e4565b80838361003b82610101565b6101205261004881610101565b61014052815160208084019190912060e052815190820120610100524660a0526100d460e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c052600280546001600160a01b0319166001600160a01b038316179055505050506102c4565b5f5f829050601f81511115610134578260405163305a27a960e01b815260040161012b9190610269565b60405180910390fd5b805161013f8261029e565b179392505050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f83011261016a575f5ffd5b81516001600160401b0381111561018357610183610147565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101b1576101b1610147565b6040528181528382016020018510156101c8575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f5f606084860312156101f6575f5ffd5b83516001600160401b0381111561020b575f5ffd5b6102178682870161015b565b602086015190945090506001600160401b03811115610234575f5ffd5b6102408682870161015b565b604086015190935090506001600160a01b038116811461025e575f5ffd5b809150509250925092565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b805160208083015191908110156102be575f198160200360031b1b821691505b50919050565b60805160a05160c05160e051610100516101205161014051610c896103155f395f61025401525f61022401525f61072f01525f61070701525f61066201525f61068c01525f6106b60152610c895ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c80631626ba7e14610043578063238ac9331461007457806384b0196e1461008f575b5f5ffd5b61005661005136600461099c565b6100aa565b6040516001600160e01b031990911681526020015b60405180910390f35b6002546040516001600160a01b03909116815260200161006b565b610097610128565b60405161006b9796959493929190610a41565b5f6100b684848461016a565b806100c757506100c78484846101f8565b610117577f7739773977397739773977397739773977397739773977397739773977397739841480156100f8575081155b61010a576001600160e01b0319610120565b637739000160e01b610120565b630b135d3f60e11b5b949350505050565b5f6060805f5f5f606061013961021d565b61014161024d565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b5f365f5f5f365f61017b8989610278565b955095509550955095509550365f365f6101958686610371565b929650909450925090506101a988886104e8565b8e1480156101b657508215155b80156101e657506101e66101df6101d8868686868d6101d3610507565b610572565b8a906104e8565b8b8b6105c1565b9e9d5050505050505050505050505050565b5f61012061021661020886610621565b610210610656565b906104e8565b84846105c1565b60606102487f000000000000000000000000000000000000000000000000000000000000000061077f565b905090565b60606102487f000000000000000000000000000000000000000000000000000000000000000061077f565b365f808083818660428110156102a057505f9550859450849350839250829150819050610367565b60011981015f6102b28a83818e610ad7565b6102bb91610afe565b60f01c9050604281018310156102e657505f9750879650869550859450849350839250610367915050565b5f81830390505f6020820390505f6020820390508d8d5f90839261030c93929190610ad7565b9b509b508d8d8290849261032293929190610ad7565b61032b91610b36565b99508d8d8390859261033f93929190610ad7565b61034891610b36565b98508d8d8490879261035c93929190610ad7565b975097505050505050505b9295509295509295565b365f8181858580156104d057602960f81b828261038f600182610b67565b81811061039e5761039e610b7a565b9050013560f81c60f81b6001600160f81b0319160361043f575f5b81811015610439575f8383838181106103d4576103d4610b7a565b909101356001600160f81b031916915050601b60fb1b810161041c57815f036103fd5750610439565b610409825f8587610ad7565b8b8b9750975097509750505050506104df565b610425816107bc565b156104305750610439565b506001016103b9565b506104d0565b805b80156104ce575f8383610455600185610b67565b81811061046457610464610b7a565b909101356001600160f81b03191691505060d760f81b81016104a95761048c83838187610ad7565b610498845f8789610ad7565b9750975097509750505050506104df565b6104b2816107bc565b156104bd57506104ce565b506104c781610b8e565b9050610441565b505b5f805f80955095509550955050505b92959194509250565b60405161190160f01b8152600281019290925260228201526042902090565b60605f5f5f5f5f610516610128565b50845160209586012084519486019490942060408051968701959095528585015260608501929092526001600160a01b0316608084015260a0808401919091528151808403909101815260c09092019052979650505050505050565b5f85156105b4576105858787878761082e565b838360405160200161059993929190610ba3565b604051602081830303815290604052805190602001206105b6565b5f5b979650505050505050565b5f5f5f6105cf868686610866565b5090925090505f8160038111156105e8576105e8610bca565b1480156106175750816001600160a01b031661060c6002546001600160a01b031690565b6001600160a01b0316145b9695505050505050565b7f983e65e5148e570cd828ead231ee759a8d7958721a768f93bc4483ba005c32de5f9081526020829052604081205b92915050565b5f306001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161480156106ae57507f000000000000000000000000000000000000000000000000000000000000000046145b156106d857507f000000000000000000000000000000000000000000000000000000000000000090565b610248604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60605f61078b836108ad565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b5f6001600160f81b0319821615806107e157506001600160f81b03198216600160fd1b145b806107f957506001600160f81b03198216600b60fa1b145b8061081157506001600160f81b03198216600560fb1b145b8061065057506001600160f81b03198216602960f81b1492915050565b5f848484846040516020016108469493929190610bde565b604051602081830303815290604052805190602001209050949350505050565b5f8080604184900361089a578435602086013560408701355f1a61088c898285856108d4565b9550955095505050506108a4565b505f915060029050825b93509350939050565b5f60ff8216601f81111561065057604051632cd44ac360e21b815260040160405180910390fd5b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a084111561090d57505f91506003905082610992565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa15801561095e573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b03811661098957505f925060019150829050610992565b92505f91508190505b9450945094915050565b5f5f5f604084860312156109ae575f5ffd5b83359250602084013567ffffffffffffffff8111156109cb575f5ffd5b8401601f810186136109db575f5ffd5b803567ffffffffffffffff8111156109f1575f5ffd5b866020828401011115610a02575f5ffd5b939660209190910195509293505050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b60ff60f81b8816815260e060208201525f610a5f60e0830189610a13565b8281036040840152610a718189610a13565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b81811015610ac6578351835260209384019390920191600101610aa8565b50909b9a5050505050505050505050565b5f5f85851115610ae5575f5ffd5b83861115610af1575f5ffd5b5050820193919092039150565b80356001600160f01b03198116906002841015610b2f576001600160f01b0319600285900360031b81901b82161691505b5092915050565b80356020831015610650575f19602084900360031b1b1692915050565b634e487b7160e01b5f52601160045260245ffd5b8181038181111561065057610650610b53565b634e487b7160e01b5f52603260045260245ffd5b5f81610b9c57610b9c610b53565b505f190190565b8381528260208201525f82518060208501604085015e5f9201604001918252509392505050565b634e487b7160e01b5f52602160045260245ffd5b6d0a8f2e0cac888c2e8c2a6d2cedc560931b81528385600e8301375f8482017f20636f6e74656e74732c737472696e67206e616d652c737472696e6720766572600e8201527f73696f6e2c75696e7432353620636861696e49642c6164647265737320766572602e8201527f696679696e67436f6e74726163742c627974657333322073616c742900000000604e8201528385606a8301375f9301606a01928352509094935050505056"

	// ERC7739AppMockByteCodeHex is standards/erc7739/solidity/mocks/ERC7739AppMock.sol, an EIP-712 app checking ERC-1271 signatures over Mail(address to,string contents)
	// and Order(Asset asset,uint256 amount)Asset(address token,uint256 id), neither naming the account, constructor(name, version); solc 0.8.35, 200 runs, no metadata.
	ERC7739AppMockByteCodeHex = "0x610160604052348015610010575f5ffd5b50604051610b48380380610b4883398101604081905261002f916101c7565b818161003a826100e4565b61012052610047816100e4565b61014052815160208084019190912060e052815190820120610100524660a0526100d360e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c052506102879050565b5f5f829050601f81511115610117578260405163305a27a960e01b815260040161010e919061022c565b60405180910390fd5b805161012282610261565b179392505050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f83011261014d575f5ffd5b81516001600160401b038111156101665761016661012a565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101945761019461012a565b6040528181528382016020018510156101ab575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f604083850312156101d8575f5ffd5b82516001600160401b038111156101ed575f5ffd5b6101f98582860161013e565b602085015190935090506001600160401b03811115610216575f5ffd5b6102228582860161013e565b9150509250929050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b80516020808301519190811015610281575f198160200360031b1b821691505b50919050565b60805160a05160c05160e0516101005161012051610140516108706102d85f395f6103aa01525f61037a01525f6104a701525f61047f01525f6103da01525f61040401525f61042e01526108705ff3fe608060405234801561000f575f5ffd5b5060043610610055575f3560e01c806365c031c0146100595780637d2b90941461008157806384b0196e146100a25780639e2d07b5146100bd578063d6884188146100d0575b5f5ffd5b61006c6100673660046105d1565b6100e3565b60405190151581526020015b60405180910390f35b61009461008f36600461062f565b610103565b604051908152602001610078565b6100aa6101d6565b6040516100789796959493929190610677565b61006c6100cb36600461070d565b610218565b6100946100de36600461079d565b610233565b5f6100f8856100f186610103565b858561029a565b90505b949350505050565b5f807f6c86d7b746dab1eb0645fc67158b8b45b7c55c0594bda96e733e1fceb643519561013360208501856107ec565b604080516020808201949094526001600160a01b039092169082015290840135606082015260800160408051601f1981840301815282825280516020918201207febb959eedcdd9371876030b320480236e7a6ba69d472e3618e2e15d8f9db06539184019190915282820181905290850135606083015291506101cf906080015b60405160208183030381529060405280519060200120610341565b9392505050565b5f6060805f5f5f60606101e7610373565b6101ef6103a3565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b5f610228876100f1888888610233565b979650505050505050565b5f6100fb7f847fc9da8ec3c72cae85ca691245eaeb0a4a1e74f77c3a919c43afda231d39ba858585604051610269929190610805565b6040519081900381206101b49392916020019283526001600160a01b03919091166020830152604082015260600190565b5f846001600160a01b03163b5f036102b357505f6100fb565b604051630b135d3f60e11b81526001600160a01b03861690631626ba7e906102e390879087908790600401610814565b602060405180830381865afa92505050801561031c575060408051601f3d908101601f1916820190925261031991810190610849565b60015b61032757505f6100fb565b6001600160e01b031916630b135d3f60e11b1490506100fb565b5f61036d61034d6103ce565b8360405161190160f01b8152600281019290925260228201526042902090565b92915050565b606061039e7f00000000000000000000000000000000000000000000000000000000000000006104f7565b905090565b606061039e7f00000000000000000000000000000000000000000000000000000000000000006104f7565b5f306001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001614801561042657507f000000000000000000000000000000000000000000000000000000000000000046145b1561045057507f000000000000000000000000000000000000000000000000000000000000000090565b61039e604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60605f61050383610534565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b5f60ff8216601f81111561036d57604051632cd44ac360e21b815260040160405180910390fd5b80356001600160a01b0381168114610571575f5ffd5b919050565b5f60608284031215610586575f5ffd5b50919050565b5f5f83601f84011261059c575f5ffd5b50813567ffffffffffffffff8111156105b3575f5ffd5b6020830191508360208285010111156105ca575f5ffd5b9250929050565b5f5f5f5f60a085870312156105e4575f5ffd5b6105ed8561055b565b93506105fc8660208701610576565b9250608085013567ffffffffffffffff811115610617575f5ffd5b6106238782880161058c565b95989497509550505050565b5f6060828403121561063f575f5ffd5b6101cf8383610576565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b60ff60f81b8816815260e060208201525f61069560e0830189610649565b82810360408401526106a78189610649565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b818110156106fc5783518352602093840193909201916001016106de565b50909b9a5050505050505050505050565b5f5f5f5f5f5f60808789031215610722575f5ffd5b61072b8761055b565b95506107396020880161055b565b9450604087013567ffffffffffffffff811115610754575f5ffd5b61076089828a0161058c565b909550935050606087013567ffffffffffffffff81111561077f575f5ffd5b61078b89828a0161058c565b979a9699509497509295939492505050565b5f5f5f604084860312156107af575f5ffd5b6107b88461055b565b9250602084013567ffffffffffffffff8111156107d3575f5ffd5b6107df8682870161058c565b9497909650939450505050565b5f602082840312156107fc575f5ffd5b6101cf8261055b565b818382375f9101908152919050565b83815260406020820152816040820152818360608301375f818301606090810191909152601f909201601f1916010192915050565b5f60208284031215610859575f5ffd5b81516001600160e01b0319811681146101cf575f5ffd"

	// P256VerifyGasProbeRuntimeHex is standards/eip7951/solidity/mocks/P256VerifyGasProbe.sol's runtime code, for a state override: measure(bytes) staticcalls
	// P256VERIFY and returns (success, output, gasUsed); solc 0.8.35, 200 runs, evm cancun, no metadata.
	P256VerifyGasProbeRuntimeHex = "0x608060405234801561000f575f5ffd5b5060043610610029575f3560e01c80631b9e5a541461002d575b5f5ffd5b61004061003b3660046100d4565b610058565b60405161004f93929190610142565b60405180910390f35b5f60605f5f5a90506101006001600160a01b0316868660405161007c929190610187565b5f60405180830381855afa9150503d805f81146100b4576040519150601f19603f3d011682016040523d82523d5f602084013e6100b9565b606091505b5090945092505a6100ca9082610196565b9150509250925092565b5f5f602083850312156100e5575f5ffd5b823567ffffffffffffffff8111156100fb575f5ffd5b8301601f8101851361010b575f5ffd5b803567ffffffffffffffff811115610121575f5ffd5b856020828401011115610132575f5ffd5b6020919091019590945092505050565b8315158152606060208201525f83518060608401528060208601608085015e5f608082850101526080601f19601f830116840101915050826040830152949350505050565b818382375f9101908152919050565b818103818111156101b557634e487b7160e01b5f52601160045260245ffd5b9291505056"

	// ERC7540VaultByteCodeHex is standards/erc7540/solidity/mocks/ERC7540AdminVaultMock.sol (OpenZeppelin master 6407976 ERC7540AdminDeposit + ERC7540AdminRedeem, unreleased):
	// fully async, its own ERC-7575 share, anyone may fulfillDeposit(assets, shares, controller) or fulfillRedeem(shares, assets, controller); constructor(asset); solc 0.8.35, 200 runs, no metadata.
	ERC7540VaultByteCodeHex = "0x60c060405234801561000f575f5ffd5b506040516125c53803806125c583398101604081905261002e9161013b565b806040518060400160405280601381526020017f455243373534302041646d696e205661756c740000000000000000000000000081525060405180604001604052806005815260200164045373534360dc1b8152508160039081610092919061020b565b50600461009f828261020b565b506100ab915050600190565b806100b4575060015b6100d1576040516306c2385b60e11b815260040160405180910390fd5b5f806100dc83610108565b91509150816100ec5760126100ee565b805b60ff1660a05250506001600160a01b0316608052506102c9565b63313ce56760e01b5f818152908190602082600481875afa5f51601f3d1190911661010082101695908602945092505050565b5f6020828403121561014b575f5ffd5b81516001600160a01b0381168114610161575f5ffd5b9392505050565b634e487b7160e01b5f52604160045260245ffd5b600181811c9082168061019057607f821691505b6020821081036101ae57634e487b7160e01b5f52602260045260245ffd5b50919050565b601f821115610206578282111561020657805f5260205f20601f840160051c60208510156101df57505f5b90810190601f840160051c035f5b81811015610202575f838201556001016101ed565b5050505b505050565b81516001600160401b0381111561022457610224610168565b61023881610232845461017c565b846101b4565b6020601f82116001811461026a575f83156102535750848201515b5f19600385901b1c1916600184901b1784556102c2565b5f84815260208120601f198516915b828110156102995787850151825560209485019460019092019101610279565b50848210156102b657868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b60805160a0516122b861030d5f395f610a5701525f81816103c60152818161076a01528181610dad0152818161195d01528181611a6c0152611aae01526122b85ff3fe608060405260043610610249575f3560e01c806394bf804d11610134578063c55790e3116100b3578063da39b3e711610078578063da39b3e714610698578063dd62ed3e146106b7578063eaed1d07146106fb578063ef8b30f714610560578063f5a23d8d1461071a578063f815c03d14610739575f5ffd5b8063c55790e3146105fd578063c63d75b61461061c578063c6e6f5921461063b578063ce96cb771461065a578063d905777e14610679575f5ffd5b8063b3d7f6b9116100f9578063b3d7f6b914610560578063b460af941461057f578063b6363cf21461059e578063ba087652146105bd578063be9b55f9146105dc575f5ffd5b806394bf804d146104e957806395d89b41146104fc578063995ea21a14610510578063a8d5fd651461052f578063a9059cbb14610541575f5ffd5b8063313ce567116101cb578063558a729711610190578063558a7297146104315780636e553f651461045057806370a08231146104635780637d41c86e1461049757806385b77f45146104b65780638eff0106146104d5575f5ffd5b8063313ce5671461039257806338d52e0f146103b8578063402d267d146103fe5780634aa0bdc51461041d5780634cdad50614610302575f5ffd5b80630a28a477116102115780630a28a4771461030257806318160ddd1461032157806323b872dd1461033557806326c6f96c146103545780632e2d298414610373575f5ffd5b806301e1d1141461024d57806301ffc9a71461027457806306fdde03146102a357806307a2d13a146102c4578063095ea7b3146102e3575b5f5ffd5b348015610258575f5ffd5b50610261610758565b6040519081526020015b60405180910390f35b34801561027f575f5ffd5b5061029361028e366004611eb9565b610814565b604051901515815260200161026b565b3480156102ae575f5ffd5b506102b76108d1565b60405161026b9190611ee0565b3480156102cf575f5ffd5b506102616102de366004611f15565b610961565b3480156102ee575f5ffd5b506102936102fd366004611f47565b61096c565b34801561030d575f5ffd5b5061026161031c366004611f15565b610983565b34801561032c575f5ffd5b50600254610261565b348015610340575f5ffd5b5061029361034f366004611f6f565b61099d565b34801561035f575f5ffd5b5061026161036e366004611fa9565b6109c2565b34801561037e575f5ffd5b5061026161038d366004611fd3565b6109df565b34801561039d575f5ffd5b506103a6610a50565b60405160ff909116815260200161026b565b3480156103c3575f5ffd5b507f00000000000000000000000000000000000000000000000000000000000000005b6040516001600160a01b03909116815260200161026b565b348015610409575f5ffd5b5061026161041836600461200c565b610a7b565b348015610428575f5ffd5b50600654610261565b34801561043c575f5ffd5b5061029361044b366004612025565b610a9b565b61026161045e366004611fa9565b610ab0565b34801561046e575f5ffd5b5061026161047d36600461200c565b6001600160a01b03165f9081526020819052604090205490565b3480156104a2575f5ffd5b506102616104b1366004611fd3565b610ae0565b3480156104c1575f5ffd5b506102616104d0366004611fd3565b610af6565b3480156104e0575f5ffd5b50600754610261565b6102616104f7366004611fa9565b610b1e565b348015610507575f5ffd5b506102b7610b4e565b34801561051b575f5ffd5b5061026161052a366004611fa9565b610b5d565b34801561053a575f5ffd5b50306103e6565b34801561054c575f5ffd5b5061029361055b366004611f47565b610b7d565b34801561056b575f5ffd5b5061026161057a366004611f15565b610b8a565b34801561058a575f5ffd5b50610261610599366004611fd3565b610ba4565b3480156105a9575f5ffd5b506102936105b836600461205e565b610c01565b3480156105c8575f5ffd5b506102616105d7366004611fd3565b610c2e565b3480156105e7575f5ffd5b506105fb6105f6366004612086565b610c8b565b005b348015610608575f5ffd5b506105fb610617366004612086565b610c9b565b348015610627575f5ffd5b5061026161063636600461200c565b610ca6565b348015610646575f5ffd5b50610261610655366004611f15565b610cc6565b348015610665575f5ffd5b5061026161067436600461200c565b610cd1565b348015610684575f5ffd5b5061026161069336600461200c565b610cf1565b3480156106a3575f5ffd5b506102616106b2366004611fd3565b610d11565b3480156106c2575f5ffd5b506102616106d136600461205e565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b348015610706575f5ffd5b50610261610715366004611fa9565b610d6d565b348015610725575f5ffd5b50610261610734366004611fa9565b610d8d565b348015610744575f5ffd5b506103e661075336600461200c565b610daa565b5f61076260065490565b600c546009547f00000000000000000000000000000000000000000000000000000000000000006040516370a0823160e01b81523060048201526001600160a01b0391909116906370a0823190602401602060405180830381865afa1580156107cd573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906107f191906120af565b6107fb91906120da565b61080591906120ed565b61080f91906120ed565b905090565b5f6001600160e01b03198216632f0a18c560e01b148061084457506001600160e01b0319821663e3bc4e6560e01b145b8061086857506001600160e01b03198216630ce3bbe560e41b148015610868575060015b8061088c57506001600160e01b03198216631883ba3960e21b14801561088c575060015b806108b057506001600160e01b0319821663f815c03d60e01b1480156108b0575060015b806108cb57506301ffc9a760e01b6001600160e01b03198316145b92915050565b6060600380546108e090612100565b80601f016020809104026020016040519081016040528092919081815260200182805461090c90612100565b80156109575780601f1061092e57610100808354040283529160200191610957565b820191905f5260205f20905b81548152906001019060200180831161093a57829003601f168201915b5050505050905090565b5f6108cb825f610df1565b5f33610979818585610e2e565b5060019392505050565b5f604051635bf68e2560e11b815260040160405180910390fd5b5f336109aa858285610e6f565b6109b5858585610ed8565b60019150505b9392505050565b6001600160a01b0381165f908152600860205260408120546109bb565b5f600182336109ef838383610f35565b5f6109f986610a7b565b905080881115610a2b57858882604051633c8097d960e11b8152600401610a2293929190612138565b60405180910390fd5b5f610a368988610fa1565b9050610a4487898b84611070565b98975050505050505050565b5f61080f817f0000000000000000000000000000000000000000000000000000000000000000612159565b6001600160a01b0381165f908152600860205260408120600101546108cb565b5f610aa73384846110f7565b50600192915050565b5f348015610ad4576040516304c0886560e11b8152600401610a2291815260200190565b506109bb8383336109df565b5f80610aee858585846111a6565b949350505050565b5f60018233610b06838383610f35565b5f610b13888888846111b2565b979650505050505050565b5f348015610b42576040516304c0886560e11b8152600401610a2291815260200190565b506109bb838333610d11565b6060600480546108e090612100565b6001600160a01b0381165f908152600860205260408120600101546109bb565b5f33610979818585610ed8565b5f60405163a2ccf7db60e01b815260040160405180910390fd5b5f60018233610bb4838383610f35565b5f610bbe86610cd1565b905080881115610be757858882604051633fa733bb60e21b8152600401610a2293929190612138565b5f610bf289886111be565b9050610a443389898c85611281565b6001600160a01b039182165f90815260056020908152604080832093909416825291909152205460ff1690565b5f60018233610c3e838383610f35565b5f610c4886610cf1565b905080881115610c7157858882604051632e52afbb60e21b8152600401610a2293929190612138565b5f610c7c8988611308565b9050610a44338989848d611281565b610c968383836113ca565b505050565b610c96838383611506565b6001600160a01b0381165f908152600860205260408120600201546108cb565b5f6108cb825f610e3b565b6001600160a01b0381165f908152600b60205260408120600201546108cb565b6001600160a01b0381165f908152600b60205260408120600101546108cb565b5f60018233610d21838383610f35565b5f610d2b86610ca6565b905080881115610d545785888260405163284ff66760e01b8152600401610a2293929190612138565b5f610d5f8988611664565b9050610a448789838c611070565b6001600160a01b0381165f908152600b60205260408120600101546109bb565b6001600160a01b0381165f908152600b60205260408120546109bb565b5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316826001600160a01b031614610dea575f6108cb565b3092915050565b5f6109bb610dfd610758565b610e089060016120da565b610e135f600a612255565b610e1b611725565b610e2591906120da565b8591908561174c565b610c96838383600161178e565b5f6109bb610e4a82600a612255565b610e52611725565b610e5c91906120da565b610e64610758565b610e259060016120da565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f19811015610ed25781811015610ec457828183604051637dc7a0d960e11b8152600401610a2293929190612138565b610ed284848484035f61178e565b50505050565b6001600160a01b038316610f0157604051634b637e8f60e11b81525f6004820152602401610a22565b6001600160a01b038216610f2a5760405163ec442f0560e01b81525f6004820152602401610a22565b610c96838383611852565b821580610f535750806001600160a01b0316826001600160a01b0316145b80610f635750610f638282610c01565b82829091610f9a5760405160016212915d60e01b031981526001600160a01b03928316600482015291166024820152604401610a22565b5050505050565b5f5f610fac83610a7b565b90505f610fb884610ca6565b90505f828614610fd357610fce8683855f61174c565b610fd5565b815b6001600160a01b0386165f908152600860205260408120600101805492935088929091906110049084906120ed565b90915550506001600160a01b0385165f90815260086020526040812060020180548392906110339084906120ed565b90915550508560095f82825461104991906120ed565b9250508190555080600a5f82825461106191906120ed565b90915550505b95945050505050565b61107a565b61109b565b8160065f82825461108b91906120ed565b9091555061107590508382611988565b826001600160a01b0316846001600160a01b03167fdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d784846040516110e9929190918252602082015260400190565b60405180910390a350505050565b816001600160a01b0316836001600160a01b03161415839061113857604051633521c10760e21b81526001600160a01b039091166004820152602401610a22565b506001600160a01b038381165f81815260056020908152604080832094871680845294825291829020805460ff191686151590811790915591519182527fceb576d9f15e4e200fdb5096d64d5dfd667e16def20c1eefd14256d8e3faa26791015b60405180910390a3505050565b610ed2848484846119bc565b610ed2848484846119f5565b5f5f6111c983610cd1565b90505f6111d584610cf1565b90505f8286146111f1576111ec868385600161174c565b6111f3565b815b6001600160a01b0386165f908152600b60205260408120600201805492935088929091906112229084906120ed565b90915550506001600160a01b0385165f908152600b6020526040812060010180548392906112519084906120ed565b9250508190555085600c5f82825461126991906120ed565b9250508190555080600d5f82825461106191906120ed565b8060075f82825461129291906120ed565b90915550506112a18483611a67565b826001600160a01b0316846001600160a01b0316866001600160a01b03167ffbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db85856040516112f9929190918252602082015260400190565b60405180910390a45050505050565b5f5f61131383610cf1565b90505f61131f84610cd1565b90505f82861461133a576113358683855f61174c565b61133c565b815b6001600160a01b0386165f908152600b602052604081206002018054929350839290919061136b9084906120ed565b90915550506001600160a01b0385165f908152600b60205260408120600101805488929061139a9084906120ed565b9250508190555080600c5f8282546113b291906120ed565b9250508190555085600d5f82825461106191906120ed565b5f6113d55f836109c2565b905083818082111561140357604051630f509cfd60e31b815260048101929092526024820152604401610a22565b50506001600160a01b0382165f908152600860205260408120805486929061142c9084906120ed565b90915550506001600160a01b0382165f908152600860205260408120600101805486929061145b9084906120da565b90915550506001600160a01b0382165f908152600860205260408120600201805485929061148a9084906120da565b90915550508360095f8282546114a091906120da565b9250508190555082600a5f8282546114b891906120da565b909155506114c39050565b60408051858152602081018590525f916001600160a01b038516917fad23d6d908f14df9b90c8c580954f8a95c4a6e3261e49af08db21e6aaadcd12891016110e9565b5f6115115f83610d8d565b905083818082111561153f57604051632381947d60e21b815260048101929092526024820152604401610a22565b50506001600160a01b0382165f908152600b6020526040812080548692906115689084906120ed565b90915550506001600160a01b0382165f908152600b6020526040812060010180548692906115979084906120da565b90915550506001600160a01b0382165f908152600b6020526040812060020180548592906115c69084906120da565b9250508190555083600d5f8282546115de91906120da565b9250508190555082600c5f8282546115f691906120da565b909155506116049050611a92565b611621576040516342501e6b60e11b815260040160405180910390fd5b60408051848152602081018690525f916001600160a01b038516917f4dd5187225a2ae5f5ea35ca7b1732180f848cc4b6f7dce34b4c5e9f384d77dec91016110e9565b5f5f61166f83610a7b565b90505f61167b84610ca6565b90505f81861461169757611692868484600161174c565b611699565b825b6001600160a01b0386165f908152600860205260408120600101805492935083929091906116c89084906120ed565b90915550506001600160a01b0385165f90815260086020526040812060020180548892906116f79084906120ed565b90915550508060095f82825461170d91906120ed565b9250508190555085600a5f82825461106191906120ed565b5f61172f600d5490565b600a5460075460025461174291906120da565b61080591906120da565b5f61177961175983611b46565b801561177457505f848061176f5761176f612263565b868809115b151590565b611784868686611b72565b61106791906120da565b6001600160a01b0384166117b75760405163e602df0560e01b81525f6004820152602401610a22565b6001600160a01b0383166117e057604051634a1406b160e11b81525f6004820152602401610a22565b6001600160a01b038085165f9081526001602090815260408083209387168352929052208290558015610ed257826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925846040516110e991815260200190565b6001600160a01b03831661187c578060025f82825461187191906120da565b909155506118d99050565b6001600160a01b0383165f90815260208190526040902054818110156118bb5783818360405163391434e360e21b8152600401610a2293929190612138565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b0382166118f557600280548290039055611913565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef8360405161119991815260200190565b6119847f0000000000000000000000000000000000000000000000000000000000000000833084611c22565b5050565b6001600160a01b0382166119b15760405163ec442f0560e01b81525f6004820152602401610a22565b6119845f8383611852565b6001600160a01b0383165f908152600b6020526040812080548692906119e39084906120da565b90915550610ed2905084848484611c58565b611a0184848484611d05565b6001600160a01b0383165f9081526008602052604081208054869290611a289084906120da565b909155505050505050565b6001600160a01b038216611a5c57604051634b637e8f60e11b81525f6004820152602401610a22565b611984825f83611852565b6119847f00000000000000000000000000000000000000000000000000000000000000008383611d7e565b5f611a9c600c5490565b600654611aa991906120da565b6009547f00000000000000000000000000000000000000000000000000000000000000006040516370a0823160e01b81523060048201526001600160a01b0391909116906370a0823190602401602060405180830381865afa158015611b11573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611b3591906120af565b611b3f91906120da565b1015905090565b5f6002826003811115611b5b57611b5b612277565b611b65919061228b565b60ff166001149050919050565b5f5f5f611b7f8686611db3565b91509150815f03611ba357838181611b9957611b99612263565b04925050506109bb565b818411611bba57611bba6003851502601118611dcf565b5f848688095f868103871696879004966002600389028118808a02820302808a02820302808a02820302808a02820302808a02820302808a02909103029181900381900460010185841190960395909502919093039390930492909217029150509392505050565b611c30848484846001611de0565b610ed257604051635274afe760e01b81526001600160a01b0385166004820152602401610a22565b336001600160a01b0383168114801590611c795750611c778382610c01565b155b15611c8957611c89838287610e6f565b8460075f828254611c9a91906120da565b90915550611caa90508386611a33565b81836001600160a01b0316856001600160a01b03167f1fdc681a13d8c5da54e301c7ce6542dcde4581e4725043fdab2db12ddc574506611ce73390565b604080516001600160a01b039092168252602082018b9052016112f9565b611d0f8285611958565b8360065f828254611d2091906120da565b909155508190506001600160a01b038084169085167fbb58420bb8ce44e11b84e214cc0de10ce5e7c24d0355b2815c3d758b514cae7233604080516001600160a01b039092168252602082018a90520160405180910390a450505050565b611d8b8383836001611e52565b610c9657604051635274afe760e01b81526001600160a01b0384166004820152602401610a22565b5f805f1983850993909202808410938190039390930393915050565b634e487b715f52806020526024601cfd5b6040516323b872dd60e01b5f8181526001600160a01b038781166004528616602452604485905291602083606481808c5af1925060015f5114601f3d11168316611e41578383151615611e35573d5f823e3d81fd5b5f883b113d1516831692505b604052505f60605295945050505050565b60405163a9059cbb60e01b5f8181526001600160a01b038616600452602485905291602083604481808b5af1925060015f5114601f3d11168316611ead578383151615611ea1573d5f823e3d81fd5b5f873b113d1516831692505b60405250949350505050565b5f60208284031215611ec9575f5ffd5b81356001600160e01b0319811681146109bb575f5ffd5b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f60208284031215611f25575f5ffd5b5035919050565b80356001600160a01b0381168114611f42575f5ffd5b919050565b5f5f60408385031215611f58575f5ffd5b611f6183611f2c565b946020939093013593505050565b5f5f5f60608486031215611f81575f5ffd5b611f8a84611f2c565b9250611f9860208501611f2c565b929592945050506040919091013590565b5f5f60408385031215611fba575f5ffd5b82359150611fca60208401611f2c565b90509250929050565b5f5f5f60608486031215611fe5575f5ffd5b83359250611ff560208501611f2c565b915061200360408501611f2c565b90509250925092565b5f6020828403121561201c575f5ffd5b6109bb82611f2c565b5f5f60408385031215612036575f5ffd5b61203f83611f2c565b915060208301358015158114612053575f5ffd5b809150509250929050565b5f5f6040838503121561206f575f5ffd5b61207883611f2c565b9150611fca60208401611f2c565b5f5f5f60608486031215612098575f5ffd5b833592506020840135915061200360408501611f2c565b5f602082840312156120bf575f5ffd5b5051919050565b634e487b7160e01b5f52601160045260245ffd5b808201808211156108cb576108cb6120c6565b818103818111156108cb576108cb6120c6565b600181811c9082168061211457607f821691505b60208210810361213257634e487b7160e01b5f52602260045260245ffd5b50919050565b6001600160a01b039390931683526020830191909152604082015260600190565b60ff81811683821601908111156108cb576108cb6120c6565b6001815b60018411156121ad57808504811115612191576121916120c6565b600184161561219f57908102905b60019390931c928002612176565b935093915050565b5f826121c3575060016108cb565b816121cf57505f6108cb565b81600181146121e557600281146121ef5761220b565b60019150506108cb565b60ff841115612200576122006120c6565b50506001821b6108cb565b5060208310610133831016604e8410600b841016171561222e575081810a6108cb565b61223a5f198484612172565b805f190482111561224d5761224d6120c6565b029392505050565b5f6109bb60ff8416836121b5565b634e487b7160e01b5f52601260045260245ffd5b634e487b7160e01b5f52602160045260245ffd5b5f60ff8316806122a957634e487b7160e01b5f52601260045260245ffd5b8060ff8416069150509291505056"

	// ERC7575ShareMockByteCodeHex is standards/erc7575/solidity/mocks/ERC7575ShareMock.sol (18-decimal share; updateVault links an asset's entry point, which may mint and burn), constructor(name, symbol); solc 0.8.35, 200 runs, no metadata.
	ERC7575ShareMockByteCodeHex = "0x608060405234801561000f575f5ffd5b50604051610c4a380380610c4a83398101604081905261002e916100f0565b8181600361003c83826101e4565b50600461004982826101e4565b50505050506102a2565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610076575f5ffd5b81516001600160401b0381111561008f5761008f610053565b604051601f8201601f19908116603f011681016001600160401b03811182821017156100bd576100bd610053565b6040528181528382016020018510156100d4575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f60408385031215610101575f5ffd5b82516001600160401b03811115610116575f5ffd5b61012285828601610067565b602085015190935090506001600160401b0381111561013f575f5ffd5b61014b85828601610067565b9150509250929050565b600181811c9082168061016957607f821691505b60208210810361018757634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101df57828211156101df57805f5260205f20601f840160051c60208510156101b857505f5b90810190601f840160051c035f5b818110156101db575f838201556001016101c6565b5050505b505050565b81516001600160401b038111156101fd576101fd610053565b6102118161020b8454610155565b8461018d565b6020601f821160018114610243575f831561022c5750848201515b5f19600385901b1c1916600184901b17845561029b565b5f84815260208120601f198516915b828110156102725787850151825560209485019460019092019101610252565b508482101561028f57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b61099b806102af5f395ff3fe608060405234801561000f575f5ffd5b50600436106100f0575f3560e01c806340c10f19116100935780639dc29fac116100635780639dc29fac146101f2578063a9059cbb14610205578063dd62ed3e14610218578063f815c03d14610250575f5ffd5b806340c10f191461018d57806370a08231146101a05780637a738545146101c857806395d89b41146101ea575f5ffd5b806318160ddd116100ce57806318160ddd146101445780631b451d281461015657806323b872dd1461016b578063313ce5671461017e575f5ffd5b806301ffc9a7146100f457806306fdde031461011c578063095ea7b314610131575b5f5ffd5b61010761010236600461081a565b610290565b60405190151581526020015b60405180910390f35b6101246102c6565b6040516101139190610848565b61010761013f366004610898565b610356565b6002545b604051908152602001610113565b6101696101643660046108c0565b61036d565b005b6101076101793660046108f1565b6103fd565b60405160128152602001610113565b61016961019b366004610898565b610420565b6101486101ae36600461092b565b6001600160a01b03165f9081526020819052604090205490565b6101076101d636600461092b565b60066020525f908152604090205460ff1681565b61012461046e565b610169610200366004610898565b61047d565b610107610213366004610898565b6104c2565b6101486102263660046108c0565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b61027861025e36600461092b565b60056020525f90815260409020546001600160a01b031681565b6040516001600160a01b039091168152602001610113565b5f6001600160e01b0319821663f815c03d60e01b14806102c057506001600160e01b031982166301ffc9a760e01b145b92915050565b6060600380546102d590610944565b80601f016020809104026020016040519081016040528092919081815260200182805461030190610944565b801561034c5780601f106103235761010080835404028352916020019161034c565b820191905f5260205f20905b81548152906001019060200180831161032f57829003601f168201915b5050505050905090565b5f336103638185856104cf565b5060019392505050565b6001600160a01b038281165f81815260056020908152604080832080548616845260068352818420805460ff1990811690915581546001600160a01b031916968816968717909155858452928190208054909316600117909255905192835290917fd8c6b8f6ca4977137bd0c05f8e49099e0bbbefe5ed3010bf828a76dbab958313910160405180910390a25050565b5f3361040a8582856104e1565b61041585858561055d565b506001949350505050565b335f8181526006602052604090205460ff1661045f576040516204978360e61b81526001600160a01b0390911660048201526024015b60405180910390fd5b5061046a82826105ba565b5050565b6060600480546102d590610944565b335f8181526006602052604090205460ff166104b7576040516204978360e61b81526001600160a01b039091166004820152602401610456565b5061046a82826105ee565b5f3361036381858561055d565b6104dc8383836001610622565b505050565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f19811015610557578181101561054957604051637dc7a0d960e11b81526001600160a01b03841660048201526024810182905260448101839052606401610456565b61055784848484035f610622565b50505050565b6001600160a01b03831661058657604051634b637e8f60e11b81525f6004820152602401610456565b6001600160a01b0382166105af5760405163ec442f0560e01b81525f6004820152602401610456565b6104dc8383836106f4565b6001600160a01b0382166105e35760405163ec442f0560e01b81525f6004820152602401610456565b61046a5f83836106f4565b6001600160a01b03821661061757604051634b637e8f60e11b81525f6004820152602401610456565b61046a825f836106f4565b6001600160a01b03841661064b5760405163e602df0560e01b81525f6004820152602401610456565b6001600160a01b03831661067457604051634a1406b160e11b81525f6004820152602401610456565b6001600160a01b038085165f908152600160209081526040808320938716835292905220829055801561055757826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925846040516106e691815260200190565b60405180910390a350505050565b6001600160a01b03831661071e578060025f828254610713919061097c565b9091555061078e9050565b6001600160a01b0383165f90815260208190526040902054818110156107705760405163391434e360e21b81526001600160a01b03851660048201526024810182905260448101839052606401610456565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b0382166107aa576002805482900390556107c8565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef8360405161080d91815260200190565b60405180910390a3505050565b5f6020828403121561082a575f5ffd5b81356001600160e01b031981168114610841575f5ffd5b9392505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b80356001600160a01b0381168114610893575f5ffd5b919050565b5f5f604083850312156108a9575f5ffd5b6108b28361087d565b946020939093013593505050565b5f5f604083850312156108d1575f5ffd5b6108da8361087d565b91506108e86020840161087d565b90509250929050565b5f5f5f60608486031215610903575f5ffd5b61090c8461087d565b925061091a6020850161087d565b929592945050506040919091013590565b5f6020828403121561093b575f5ffd5b6108418261087d565b600181811c9082168061095857607f821691505b60208210810361097657634e487b7160e01b5f52602260045260245ffd5b50919050565b808201808211156102c057634e487b7160e01b5f52601160045260245ffd"

	// ERC7575VaultMockByteCodeHex is standards/erc7575/solidity/mocks/ERC7575VaultMock.sol (non-ERC-20 entry point over an external share at 10^(18 - asset decimals) shares per asset unit), constructor(asset, share); solc 0.8.35, 200 runs, no metadata.
	ERC7575VaultMockByteCodeHex = "0x60e060405234801561000f575f5ffd5b5060405161109238038061109283398101604081905261002e91610138565b6001600160a01b03808316608081905290821660a0526040805163313ce56760e01b8152905163313ce567916004808201926020929091908290030181865afa15801561007d573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906100a19190610170565b816001600160a01b031663313ce5676040518163ffffffff1660e01b8152600401602060405180830381865afa1580156100dd573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101019190610170565b61010b91906101ab565b61011690600a6102ad565b60c052506102bb9050565b6001600160a01b0381168114610135575f5ffd5b50565b5f5f60408385031215610149575f5ffd5b825161015481610121565b602084015190925061016581610121565b809150509250929050565b5f60208284031215610180575f5ffd5b815160ff81168114610190575f5ffd5b9392505050565b634e487b7160e01b5f52601160045260245ffd5b60ff82811682821603908111156101c4576101c4610197565b92915050565b6001815b6001841115610205578085048111156101e9576101e9610197565b60018416156101f757908102905b60019390931c9280026101ce565b935093915050565b5f8261021b575060016101c4565b8161022757505f6101c4565b816001811461023d576002811461024757610263565b60019150506101c4565b60ff84111561025857610258610197565b50506001821b6101c4565b5060208310610133831016604e8410600b8410161715610286575081810a6101c4565b6102925f1984846101ca565b805f19048211156102a5576102a5610197565b029392505050565b5f61019060ff84168361020d565b60805160a05160c051610d526103405f395f8181610361015281816105a9015261092b01525f8181610202015281816104010152818161050c015281816106ac0152818161084e015281816109770152610a2901525f818161017b015281816102af015281816103b3015281816104be0152818161071201526108b40152610d525ff3fe608060405234801561000f575f5ffd5b5060043610610111575f3560e01c8063a8d5fd651161009e578063c63d75b61161006e578063c63d75b6146101b3578063c6e6f5921461025f578063ce96cb7714610272578063d905777e14610285578063ef8b30f714610166575f5ffd5b8063a8d5fd6514610200578063b3d7f6b914610226578063b460af9414610239578063ba0876521461024c575f5ffd5b806338d52e0f116100e457806338d52e0f14610179578063402d267d146101b35780634cdad506146101c75780636e553f65146101da57806394bf804d146101ed575f5ffd5b806301e1d1141461011557806301ffc9a71461013057806307a2d13a146101535780630a28a47714610166575b5f5ffd5b61011d610298565b6040519081526020015b60405180910390f35b61014361013e366004610bef565b610325565b6040519015158152602001610127565b61011d610161366004610c1d565b61035b565b61011d610174366004610c1d565b610386565b7f00000000000000000000000000000000000000000000000000000000000000005b6040516001600160a01b039091168152602001610127565b61011d6101c1366004610c4f565b505f1990565b61011d6101d5366004610c1d565b610390565b61011d6101e8366004610c68565b61039a565b61011d6101fb366004610c68565b6104a5565b7f000000000000000000000000000000000000000000000000000000000000000061019b565b61011d610234366004610c1d565b6105a6565b61011d610247366004610c92565b6105e8565b61011d61025a366004610c92565b61078f565b61011d61026d366004610c1d565b610925565b61011d610280366004610c4f565b610950565b61011d610293366004610c4f565b610a06565b6040516370a0823160e01b81523060048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906370a0823190602401602060405180830381865afa1580156102fc573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906103209190610ccb565b905090565b5f6001600160e01b03198216632f0a18c560e01b148061035557506001600160e01b031982166301ffc9a760e01b145b92915050565b5f6103557f000000000000000000000000000000000000000000000000000000000000000083610cf6565b5f61035582610925565b5f6103558261035b565b5f6103a483610386565b90506103db6001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016333086610aa0565b6040516340c10f1960e01b81526001600160a01b038381166004830152602482018390527f000000000000000000000000000000000000000000000000000000000000000016906340c10f19906044015f604051808303815f87803b158015610442575f5ffd5b505af1158015610454573d5f5f3e3d5ffd5b505060408051868152602081018590526001600160a01b03861693503392507fdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d791015b60405180910390a392915050565b5f6104af836105a6565b90506104e66001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016333084610aa0565b6040516340c10f1960e01b81526001600160a01b038381166004830152602482018590527f000000000000000000000000000000000000000000000000000000000000000016906340c10f19906044015f604051808303815f87803b15801561054d575f5ffd5b505af115801561055f573d5f5f3e3d5ffd5b505060408051848152602081018790526001600160a01b03861693503392507fdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d79101610497565b5f7f000000000000000000000000000000000000000000000000000000000000000060016105d48285610d15565b6105de9190610d28565b6103559190610cf6565b5f33826001600160a01b038116821461062c57604051639b4cd6a160e01b81526001600160a01b039283166004820152911660248201526044015b60405180910390fd5b50505f61063883610950565b905082858280821115610677576040516345ced22960e11b81526001600160a01b03909316600484015260248301919091526044820152606401610623565b50505061068385610386565b604051632770a7eb60e21b81526001600160a01b038581166004830152602482018390529193507f000000000000000000000000000000000000000000000000000000000000000090911690639dc29fac906044015f604051808303815f87803b1580156106ef575f5ffd5b505af1158015610701573d5f5f3e3d5ffd5b5061073b9250506001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690508587610adc565b60408051868152602081018490526001600160a01b03808616929087169133917ffbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db91015b60405180910390a4509392505050565b5f33826001600160a01b03811682146107ce57604051639b4cd6a160e01b81526001600160a01b03928316600482015291166024820152604401610623565b50505f6107da83610a06565b90508285828082111561081957604051631e55820360e31b81526001600160a01b03909316600484015260248301919091526044820152606401610623565b50505061082585610390565b604051632770a7eb60e21b81526001600160a01b038581166004830152602482018890529193507f000000000000000000000000000000000000000000000000000000000000000090911690639dc29fac906044015f604051808303815f87803b158015610891575f5ffd5b505af11580156108a3573d5f5f3e3d5ffd5b506108dd9250506001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690508584610adc565b60408051838152602081018790526001600160a01b03808616929087169133917ffbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db910161077f565b5f6103557f000000000000000000000000000000000000000000000000000000000000000083610d3b565b6040516370a0823160e01b81526001600160a01b0382811660048301525f9182916109e2917f0000000000000000000000000000000000000000000000000000000000000000909116906370a0823190602401602060405180830381865afa1580156109be573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101619190610ccb565b90505f6109ed610298565b90508082106109fc57806109fe565b815b949350505050565b6040516370a0823160e01b81526001600160a01b0382811660048301525f9182917f000000000000000000000000000000000000000000000000000000000000000016906370a0823190602401602060405180830381865afa158015610a6e573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610a929190610ccb565b90505f6109ed61026d610298565b610aae848484846001610b16565b610ad657604051635274afe760e01b81526001600160a01b0385166004820152602401610623565b50505050565b610ae98383836001610b88565b610b1157604051635274afe760e01b81526001600160a01b0384166004820152602401610623565b505050565b6040516323b872dd60e01b5f8181526001600160a01b038781166004528616602452604485905291602083606481808c5af1925060015f5114601f3d11168316610b77578383151615610b6b573d5f823e3d81fd5b5f883b113d1516831692505b604052505f60605295945050505050565b60405163a9059cbb60e01b5f8181526001600160a01b038616600452602485905291602083604481808b5af1925060015f5114601f3d11168316610be3578383151615610bd7573d5f823e3d81fd5b5f873b113d1516831692505b60405250949350505050565b5f60208284031215610bff575f5ffd5b81356001600160e01b031981168114610c16575f5ffd5b9392505050565b5f60208284031215610c2d575f5ffd5b5035919050565b80356001600160a01b0381168114610c4a575f5ffd5b919050565b5f60208284031215610c5f575f5ffd5b610c1682610c34565b5f5f60408385031215610c79575f5ffd5b82359150610c8960208401610c34565b90509250929050565b5f5f5f60608486031215610ca4575f5ffd5b83359250610cb460208501610c34565b9150610cc260408501610c34565b90509250925092565b5f60208284031215610cdb575f5ffd5b5051919050565b634e487b7160e01b5f52601160045260245ffd5b5f82610d1057634e487b7160e01b5f52601260045260245ffd5b500490565b8082018082111561035557610355610ce2565b8181038181111561035557610355610ce2565b808202811582820484141761035557610355610ce256"

	// ERC6372ClockMockByteCodeHex is standards/erc6372/solidity/mocks/ERC6372ClockMock.sol: constructor(mode, from) with mode 0 block number, 1 timestamp, 2 blocknumber from `from`, 3 inconsistent; solc 0.8.35, 200 runs, no metadata.
	ERC6372ClockMockByteCodeHex = "0x60a060405234801561000f575f5ffd5b506040516106b73803806106b783398101604081905261002e9161007e565b81600381111561004057610040610145565b608081600381111561005457610054610145565b9052505f61006282826101e8565b5050506102a6565b634e487b7160e01b5f52604160045260245ffd5b5f5f6040838503121561008f575f5ffd5b82516004811061009d575f5ffd5b60208401519092506001600160401b038111156100b8575f5ffd5b8301601f810185136100c8575f5ffd5b80516001600160401b038111156100e1576100e161006a565b604051601f8201601f19908116603f011681016001600160401b038111828210171561010f5761010f61006a565b604052818152828201602001871015610126575f5ffd5b8160208401602083015e5f602083830101528093505050509250929050565b634e487b7160e01b5f52602160045260245ffd5b600181811c9082168061016d57607f821691505b60208210810361018b57634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101e357828211156101e357805f5260205f20601f840160051c60208510156101bc57505f5b90810190601f840160051c035f5b818110156101df575f838201556001016101ca565b5050505b505050565b81516001600160401b038111156102015761020161006a565b6102158161020f8454610159565b84610191565b6020601f821160018114610247575f83156102305750848201515b5f19600385901b1c1916600184901b17845561029f565b5f84815260208120601f198516915b828110156102765787850151825560209485019460019092019101610256565b508482101561029357868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b6080516103e66102d15f395f8181607b0152818160c901528181610138015261017301526103e65ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c80634bf5d7e91461003857806391ddadf414610056575b5f5ffd5b610040610075565b60405161004d91906102d9565b60405180910390f35b61005e610133565b60405165ffffffffffff909116815260200161004d565b606060017f000000000000000000000000000000000000000000000000000000000000000060038111156100ab576100ab61030e565b036100c5576100c06100bb610133565b6101ba565b905090565b60027f000000000000000000000000000000000000000000000000000000000000000060038111156100f9576100f961030e565b03610123575f60405160200161010f9190610322565b604051602081830303815290604052905090565b6100c061012e610133565b61021d565b5f60017f000000000000000000000000000000000000000000000000000000000000000060038111156101685761016861030e565b14806101a5575060037f000000000000000000000000000000000000000000000000000000000000000060038111156101a3576101a361030e565b145b156101b2576100c061028f565b6100c0610299565b60606101c461028f565b65ffffffffffff168265ffffffffffff16146101f3576040516301bfc1c560e61b815260040160405180910390fd5b505060408051808201909152600e81526d06d6f64653d74696d657374616d760941b602082015290565b6060610227610299565b65ffffffffffff168265ffffffffffff1614610256576040516301bfc1c560e61b815260040160405180910390fd5b505060408051808201909152601d81527f6d6f64653d626c6f636b6e756d6265722666726f6d3d64656661756c74000000602082015290565b5f6100c04261029f565b5f6100c0435b5f65ffffffffffff8211156102d5576040516306dfcc6560e41b8152603060048201526024810183905260440160405180910390fd5b5090565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b634e487b7160e01b5f52602160045260245ffd5b756d6f64653d626c6f636b6e756d6265722666726f6d3d60501b81525f5f83545f8160011c9050600182168061035957607f821691505b60208210810361037757634e487b7160e01b5f52602260045260245ffd5b80801561038b57600181146103a6576103da565b60ff19841660168801526016831515840288010194506103da565b5f888152602090205f5b848110156103cf578154898201601601526001909101906020016103b0565b505060168388010194505b5092969550505050505056"

	// ERC5805TokenMockByteCodeHex is standards/erc5805/solidity/mocks/ERC5805TokenMock.sol (OpenZeppelin v5.7.0 ERC20Votes, EIP-712 domain version "1", anyone may mint(to, amount) or burn(from, amount)),
	// constructor(name, symbol, timestampClock); solc 0.8.35, 200 runs, no metadata.
	ERC5805TokenMockByteCodeHex = "0x610180604052348015610010575f5ffd5b50604051611fce380380611fce83398101604081905261002f91610209565b6040805180820190915260018152603160f81b60208201528390818460036100578382610314565b5060046100648282610314565b5050506100768261012660201b60201c565b6101205261008381610126565b61014052815160208084019190912060e052815190820120610100524660a05261010f60e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c0521515610160525061042a9050565b5f5f829050601f81511115610159578260405163305a27a960e01b815260040161015091906103d2565b60405180910390fd5b805161016482610407565b179392505050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f83011261018f575f5ffd5b81516001600160401b038111156101a8576101a861016c565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101d6576101d661016c565b6040528181528382016020018510156101ed575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f5f6060848603121561021b575f5ffd5b83516001600160401b03811115610230575f5ffd5b61023c86828701610180565b602086015190945090506001600160401b03811115610259575f5ffd5b61026586828701610180565b9250506040840151801515811461027a575f5ffd5b809150509250925092565b600181811c9082168061029957607f821691505b6020821081036102b757634e487b7160e01b5f52602260045260245ffd5b50919050565b601f82111561030f578282111561030f57805f5260205f20601f840160051c60208510156102e857505f5b90810190601f840160051c035f5b8181101561030b575f838201556001016102f6565b5050505b505050565b81516001600160401b0381111561032d5761032d61016c565b6103418161033b8454610285565b846102bd565b6020601f821160018114610373575f831561035c5750848201515b5f19600385901b1c1916600184901b1784556103cb565b5f84815260208120601f198516915b828110156103a25787850151825560209485019460019092019101610382565b50848210156103bf57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b805160208083015191908110156102b7575f1960209190910360031b1b16919050565b60805160a05160c05160e05161010051610120516101405161016051611b4261048c5f395f81816104ef01526105b501525f610ac901525f610a9e01525f61123201525f61120a01525f61116501525f61118f01525f6111b90152611b425ff3fe608060405234801561000f575f5ffd5b5060043610610148575f3560e01c806370a08231116100bf5780639ab24eb0116100795780639ab24eb0146103145780639dc29fac14610327578063a9059cbb1461033a578063c3cda5201461034d578063dd62ed3e14610360578063f1127ed814610398575f5ffd5b806370a082311461026f5780637ecebe001461029757806384b0196e146102bf5780638e539e8c146102da57806391ddadf4146102ed57806395d89b411461030c575f5ffd5b80633a46b1a8116101105780633a46b1a8146101c157806340c10f19146101d45780634bf5d7e9146101e9578063587cde1e146101f15780635c19a95c146102345780636fcfff4514610247575f5ffd5b806306fdde031461014c578063095ea7b31461016a57806318160ddd1461018d57806323b872dd1461019f578063313ce567146101b2575b5f5ffd5b6101546103d7565b6040516101619190611838565b60405180910390f35b61017d610178366004611865565b610467565b6040519015158152602001610161565b6002545b604051908152602001610161565b61017d6101ad36600461188d565b610480565b60405160128152602001610161565b6101916101cf366004611865565b6104a3565b6101e76101e2366004611865565b6104dd565b005b6101546104eb565b61021c6101ff3660046118c7565b6001600160a01b039081165f908152600860205260409020541690565b6040516001600160a01b039091168152602001610161565b6101e76102423660046118c7565b610537565b61025a6102553660046118c7565b610542565b60405163ffffffff9091168152602001610161565b61019161027d3660046118c7565b6001600160a01b03165f9081526020819052604090205490565b6101916102a53660046118c7565b6001600160a01b03165f9081526007602052604090205490565b6102c761054c565b60405161016197969594939291906118e0565b6101916102e8366004611976565b61058e565b6102f56105b2565b60405165ffffffffffff9091168152602001610161565b6101546105e8565b6101916103223660046118c7565b6105f7565b6101e7610335366004611865565b610617565b61017d610348366004611865565b610621565b6101e761035b36600461198d565b61062e565b61019161036e3660046119e8565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b6103ab6103a6366004611a19565b6106ef565b60408051825165ffffffffffff1681526020928301516001600160d01b03169281019290925201610161565b6060600380546103e690611a56565b80601f016020809104026020016040519081016040528092919081815260200182805461041290611a56565b801561045d5780601f106104345761010080835404028352916020019161045d565b820191905f5260205f20905b81548152906001019060200180831161044057829003601f168201915b5050505050905090565b5f33610474818585610713565b60019150505b92915050565b5f3361048d858285610725565b6104988585856107a1565b506001949350505050565b5f6104cd6104b0836107fe565b6001600160a01b0385165f9081526009602052604090209061084c565b6001600160d01b03169392505050565b6104e782826108fc565b5050565b60607f00000000000000000000000000000000000000000000000000000000000000006105275761052261051d6105b2565b610930565b905090565b6105226105326105b2565b6109a2565b336104e78183610a05565b5f61047a82610a76565b5f6060805f5f5f606061055d610a97565b610565610ac2565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b5f6105a361059b836107fe565b600a9061084c565b6001600160d01b031692915050565b5f7f00000000000000000000000000000000000000000000000000000000000000006105e057610522610aed565b610522610af7565b6060600480546103e690611a56565b6001600160a01b0381165f9081526009602052604081206105a390610b01565b6104e78282610b38565b5f336104748185856107a1565b8342111561065757604051632341d78760e11b8152600481018590526024015b60405180910390fd5b604080517fe48329057bfd03d55e49b547132e39cffd9c1820ad7b9d4c5307691425d15adf60208201526001600160a01b0388169181019190915260608101869052608081018590525f906106d0906106c89060a00160405160208183030381529060405280519060200120610b6c565b858585610b98565b90506106dc8187610bc4565b6106e68188610a05565b50505050505050565b604080518082019091525f808252602082015261070c8383610c16565b9392505050565b6107208383836001610c4a565b505050565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f1981101561079b578181101561078d57604051637dc7a0d960e11b81526001600160a01b0384166004820152602481018290526044810183905260640161064e565b61079b84848484035f610c4a565b50505050565b6001600160a01b0383166107ca57604051634b637e8f60e11b81525f600482015260240161064e565b6001600160a01b0382166107f35760405163ec442f0560e01b81525f600482015260240161064e565b610720838383610d1c565b5f5f6108086105b2565b90508065ffffffffffff16831061084357604051637669fc0f60e11b81526004810184905265ffffffffffff8216602482015260440161064e565b61070c83610d82565b81545f90818160058111156108a8575f61086584610db8565b61086f9085611aa2565b5f8881526020902090915081015465ffffffffffff9081169087161015610898578091506108a6565b6108a3816001611ab5565b92505b505b5f6108b587878585610f10565b905080156108ef576108d9876108cc600184611aa2565b5f91825260209091200190565b54600160301b90046001600160d01b03166108f1565b5f5b979650505050505050565b6001600160a01b0382166109255760405163ec442f0560e01b81525f600482015260240161064e565b6104e75f8383610d1c565b606061093a610aed565b65ffffffffffff168265ffffffffffff1614610969576040516301bfc1c560e61b815260040160405180910390fd5b505060408051808201909152601d81527f6d6f64653d626c6f636b6e756d6265722666726f6d3d64656661756c74000000602082015290565b60606109ac610af7565b65ffffffffffff168265ffffffffffff16146109db576040516301bfc1c560e61b815260040160405180910390fd5b505060408051808201909152600e81526d06d6f64653d74696d657374616d760941b602082015290565b6001600160a01b038281165f8181526008602052604080822080548686166001600160a01b0319821681179092559151919094169392849290917f3134e8a2e6d97e929a7e54011ea5485d7d196dd5f0ba4d4ef95803e8e3fc257f9190a46107208183610a7186610f66565b610f83565b6001600160a01b0381165f9081526009602052604081205461047a906110ec565b60606105227f000000000000000000000000000000000000000000000000000000000000000061111c565b60606105227f000000000000000000000000000000000000000000000000000000000000000061111c565b5f61052243610d82565b5f61052242610d82565b80545f908015610b3057610b1a836108cc600184611aa2565b54600160301b90046001600160d01b031661070c565b5f9392505050565b6001600160a01b038216610b6157604051634b637e8f60e11b81525f600482015260240161064e565b6104e7825f83610d1c565b5f61047a610b78611159565b8360405161190160f01b8152600281019290925260228201526042902090565b5f5f5f5f610ba888888888611282565b925092509250610bb8828261134a565b50909695505050505050565b6001600160a01b0382165f908152600760205260409020805460018101909155818114610720576040516301d4b62360e61b81526001600160a01b03841660048201526024810182905260440161064e565b604080518082019091525f80825260208201526001600160a01b0383165f90815260096020526040902061070c9083611402565b6001600160a01b038416610c735760405163e602df0560e01b81525f600482015260240161064e565b6001600160a01b038316610c9c57604051634a1406b160e11b81525f600482015260240161064e565b6001600160a01b038085165f908152600160209081526040808320938716835292905220829055801561079b57826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92584604051610d0e91815260200190565b60405180910390a350505050565b610d2783838361146f565b6001600160a01b038316610d77575f610d3f60025490565b90506001600160d01b0380821115610d7457604051630e58ae9360e11b8152600481018390526024810182905260440161064e565b50505b610720838383611595565b5f65ffffffffffff821115610db4576040516306dfcc6560e41b8152603060048201526024810183905260440161064e565b5090565b5f60018211610dc5575090565b816001600160801b8210610dde5760809190911c9060401b5b680100000000000000008210610df95760409190911c9060201b5b6401000000008210610e105760209190911c9060101b5b620100008210610e255760109190911c9060081b5b6101008210610e395760089190911c9060041b5b60108210610e4c5760049190911c9060021b5b60048210610e585760011b5b600302600190811c90818581610e7057610e70611ac8565b048201901c90506001818581610e8857610e88611ac8565b048201901c90506001818581610ea057610ea0611ac8565b048201901c90506001818581610eb857610eb8611ac8565b048201901c90506001818581610ed057610ed0611ac8565b048201901c90506001818581610ee857610ee8611ac8565b048201901c9050610f07818581610f0157610f01611ac8565b04821190565b90039392505050565b5f5b81831015610f5e575f85815260209020838316600285851804019081015465ffffffffffff86811691161115610f4a57809250610f58565b610f55816001611ab5565b93505b50610f12565b509392505050565b6001600160a01b0381165f9081526020819052604081205461047a565b816001600160a01b0316836001600160a01b031614158015610fa457505f81115b15610720576001600160a01b0383161561104b576001600160a01b0383165f9081526009602052604081208190610fe69061160a610fe186611615565b611648565b6001600160d01b031691506001600160d01b03169150846001600160a01b03167fdec2bacdd2f05b59de34da9b523dff8be42e5e38e818c82fdb0bae774387a7248383604051611040929190918252602082015260400190565b60405180910390a250505b6001600160a01b03821615610720576001600160a01b0382165f908152600960205260408120819061108390611680610fe186611615565b6001600160d01b031691506001600160d01b03169150836001600160a01b03167fdec2bacdd2f05b59de34da9b523dff8be42e5e38e818c82fdb0bae774387a72483836040516110dd929190918252602082015260400190565b60405180910390a25050505050565b5f63ffffffff821115610db4576040516306dfcc6560e41b8152602060048201526024810183905260440161064e565b60605f6111288361168b565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b5f306001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161480156111b157507f000000000000000000000000000000000000000000000000000000000000000046145b156111db57507f000000000000000000000000000000000000000000000000000000000000000090565b610522604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a08411156112bb57505f91506003905082611340565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa15801561130c573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b03811661133757505f925060019150829050611340565b92505f91508190505b9450945094915050565b5f82600381111561135d5761135d611adc565b03611366575050565b600182600381111561137a5761137a611adc565b036113985760405163f645eedf60e01b815260040160405180910390fd5b60028260038111156113ac576113ac611adc565b036113cd5760405163fce698f760e01b81526004810182905260240161064e565b60038260038111156113e1576113e1611adc565b036104e7576040516335e2f38360e21b81526004810182905260240161064e565b604080518082019091525f8082526020820152825f018263ffffffff168154811061142f5761142f611af0565b5f9182526020918290206040805180820190915291015465ffffffffffff81168252600160301b90046001600160d01b0316918101919091529392505050565b6001600160a01b038316611499578060025f82825461148e9190611ab5565b909155506115099050565b6001600160a01b0383165f90815260208190526040902054818110156114eb5760405163391434e360e21b81526001600160a01b0385166004820152602481018290526044810183905260640161064e565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b03821661152557600280548290039055611543565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef8360405161158891815260200190565b60405180910390a3505050565b6001600160a01b0383166115b7576115b4600a611680610fe184611615565b50505b6001600160a01b0382166115d9576115d6600a61160a610fe184611615565b50505b6001600160a01b038381165f9081526008602052604080822054858416835291205461072092918216911683610f83565b5f61070c8284611b04565b5f6001600160d01b03821115610db4576040516306dfcc6560e41b815260d060048201526024810183905260440161064e565b5f5f6116736116556105b2565b61166b61166188610b01565b868863ffffffff16565b8791906116b2565b915091505b935093915050565b5f61070c8284611b23565b5f60ff8216601f81111561047a57604051632cd44ac360e21b815260040160405180910390fd5b5f8061167385858582545f90819080156117b0575f6116d6876108cc600185611aa2565b805490915065ffffffffffff80821691600160301b90046001600160d01b031690881682111561171957604051632520601d60e01b815260040160405180910390fd5b8765ffffffffffff168265ffffffffffff160361175257825465ffffffffffff16600160301b6001600160d01b038916021783556117a2565b6040805180820190915265ffffffffffff808a1682526001600160d01b03808a1660208085019182528d54600181018f555f8f81529190912094519151909216600160301b029216919091179101555b945085935061167892505050565b50506040805180820190915265ffffffffffff80851682526001600160d01b0380851660208085019182528854600181018a555f8a815291822095519251909316600160301b029190931617920191909155905081611678565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f61070c602083018461180a565b80356001600160a01b0381168114611860575f5ffd5b919050565b5f5f60408385031215611876575f5ffd5b61187f8361184a565b946020939093013593505050565b5f5f5f6060848603121561189f575f5ffd5b6118a88461184a565b92506118b66020850161184a565b929592945050506040919091013590565b5f602082840312156118d7575f5ffd5b61070c8261184a565b60ff60f81b8816815260e060208201525f6118fe60e083018961180a565b8281036040840152611910818961180a565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b81811015611965578351835260209384019390920191600101611947565b50909b9a5050505050505050505050565b5f60208284031215611986575f5ffd5b5035919050565b5f5f5f5f5f5f60c087890312156119a2575f5ffd5b6119ab8761184a565b95506020870135945060408701359350606087013560ff811681146119ce575f5ffd5b9598949750929560808101359460a0909101359350915050565b5f5f604083850312156119f9575f5ffd5b611a028361184a565b9150611a106020840161184a565b90509250929050565b5f5f60408385031215611a2a575f5ffd5b611a338361184a565b9150602083013563ffffffff81168114611a4b575f5ffd5b809150509250929050565b600181811c90821680611a6a57607f821691505b602082108103611a8857634e487b7160e01b5f52602260045260245ffd5b50919050565b634e487b7160e01b5f52601160045260245ffd5b8181038181111561047a5761047a611a8e565b8082018082111561047a5761047a611a8e565b634e487b7160e01b5f52601260045260245ffd5b634e487b7160e01b5f52602160045260245ffd5b634e487b7160e01b5f52603260045260245ffd5b6001600160d01b03828116828216039081111561047a5761047a611a8e565b6001600160d01b03818116838216019081111561047a5761047a611a8e56"

	// ERC1363TokenMockByteCodeHex is standards/erc1363/solidity/mocks/ERC1363TokenMock.sol (OpenZeppelin v5.7.0 ERC1363, 18 decimals, anyone may mint(to, amount) or burn(from, amount)),
	// constructor(name, symbol); solc 0.8.35, 200 runs, no metadata.
	ERC1363TokenMockByteCodeHex = "0x608060405234801561000f575f5ffd5b5060405161111038038061111083398101604081905261002e916100f0565b8181600361003c83826101e4565b50600461004982826101e4565b50505050506102a2565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610076575f5ffd5b81516001600160401b0381111561008f5761008f610053565b604051601f8201601f19908116603f011681016001600160401b03811182821017156100bd576100bd610053565b6040528181528382016020018510156100d4575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f60408385031215610101575f5ffd5b82516001600160401b03811115610116575f5ffd5b61012285828601610067565b602085015190935090506001600160401b0381111561013f575f5ffd5b61014b85828601610067565b9150509250929050565b600181811c9082168061016957607f821691505b60208210810361018757634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101df57828211156101df57805f5260205f20601f840160051c60208510156101b857505f5b90810190601f840160051c035f5b818110156101db575f838201556001016101c6565b5050505b505050565b81516001600160401b038111156101fd576101fd610053565b6102118161020b8454610155565b8461018d565b6020601f821160018114610243575f831561022c5750848201515b5f19600385901b1c1916600184901b17845561029b565b5f84815260208120601f198516915b828110156102725787850151825560209485019460019092019101610252565b508482101561028f57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b610e61806102af5f395ff3fe608060405234801561000f575f5ffd5b5060043610610111575f3560e01c806340c10f191161009e578063a9059cbb1161006e578063a9059cbb1461022a578063c1d34b891461023d578063cae9ca5114610250578063d8fbe99414610263578063dd62ed3e14610276575f5ffd5b806340c10f19146101d257806370a08231146101e757806395d89b411461020f5780639dc29fac14610217575f5ffd5b806318160ddd116100e457806318160ddd1461017857806323b872dd1461018a578063313ce5671461019d5780633177029f146101ac5780634000aea0146101bf575f5ffd5b806301ffc9a71461011557806306fdde031461013d578063095ea7b3146101525780631296ee6214610165575b5f5ffd5b610128610123366004610b0c565b6102ae565b60405190151581526020015b60405180910390f35b6101456102e4565b6040516101349190610b55565b610128610160366004610b82565b610374565b610128610173366004610b82565b61038b565b6002545b604051908152602001610134565b610128610198366004610baa565b6103ac565b60405160128152602001610134565b6101286101ba366004610b82565b6103cf565b6101286101cd366004610c83565b6103e9565b6101e56101e0366004610b82565b610435565b005b61017c6101f5366004610cd6565b6001600160a01b03165f9081526020819052604090205490565b610145610443565b6101e5610225366004610b82565b610452565b610128610238366004610b82565b61045c565b61012861024b366004610cef565b610469565b61012861025e366004610c83565b6104b9565b610128610271366004610baa565b6104ff565b61017c610284366004610d53565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b5f6001600160e01b0319821663b0202a1160e01b14806102de57506301ffc9a760e01b6001600160e01b03198316145b92915050565b6060600380546102f390610d84565b80601f016020809104026020016040519081016040528092919081815260200182805461031f90610d84565b801561036a5780601f106103415761010080835404028352916020019161036a565b820191905f5260205f20905b81548152906001019060200180831161034d57829003601f168201915b5050505050905090565b5f33610381818585610522565b5060019392505050565b5f6103a5838360405180602001604052805f8152506103e9565b9392505050565b5f336103b9858285610534565b6103c48585856105b0565b506001949350505050565b5f6103a5838360405180602001604052805f8152506104b9565b5f6103f4848461045c565b6104285760405163118d81d760e11b81526001600160a01b0385166004820152602481018490526044015b60405180910390fd5b610381333386868661060d565b61043f828261075a565b5050565b6060600480546102f390610d84565b61043f828261078e565b5f336103818185856105b0565b5f6104758585856103ac565b6104ac57604051635ab42af360e11b81526001600160a01b038087166004830152851660248201526044810184905260640161041f565b6103c4338686868661060d565b5f6104c48484610374565b6104f357604051631439557160e21b81526001600160a01b03851660048201526024810184905260440161041f565b610381338585856107c2565b5f61051a84848460405180602001604052805f815250610469565b949350505050565b61052f83838360016108fc565b505050565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f198110156105aa578181101561059c57604051637dc7a0d960e11b81526001600160a01b0384166004820152602481018290526044810183905260640161041f565b6105aa84848484035f6108fc565b50505050565b6001600160a01b0383166105d957604051634b637e8f60e11b81525f600482015260240161041f565b6001600160a01b0382166106025760405163ec442f0560e01b81525f600482015260240161041f565b61052f8383836109ce565b826001600160a01b03163b5f03610642576040516322a5b36760e21b81526001600160a01b038416600482015260240161041f565b604051632229f29760e21b81526001600160a01b038416906388a7ca5c90610674908890889087908790600401610dbc565b6020604051808303815f875af19250505080156106ae575060408051601f3d908101601f191682019092526106ab91810190610df8565b60015b610715573d8080156106db576040519150601f19603f3d011682016040523d82523d5f602084013e6106e0565b606091505b5080515f0361070d576040516322a5b36760e21b81526001600160a01b038516600482015260240161041f565b805160208201fd5b6001600160e01b03198116632229f29760e21b14610751576040516322a5b36760e21b81526001600160a01b038516600482015260240161041f565b505b5050505050565b6001600160a01b0382166107835760405163ec442f0560e01b81525f600482015260240161041f565b61043f5f83836109ce565b6001600160a01b0382166107b757604051634b637e8f60e11b81525f600482015260240161041f565b61043f825f836109ce565b826001600160a01b03163b5f036107f75760405163deb6d3ed60e01b81526001600160a01b038416600482015260240161041f565b6040516307b04a2d60e41b81526001600160a01b03841690637b04a2d09061082790879086908690600401610e13565b6020604051808303815f875af1925050508015610861575060408051601f3d908101601f1916820190925261085e91810190610df8565b60015b6108c0573d80801561088e576040519150601f19603f3d011682016040523d82523d5f602084013e610893565b606091505b5080515f0361070d5760405163deb6d3ed60e01b81526001600160a01b038516600482015260240161041f565b6001600160e01b031981166307b04a2d60e41b146107535760405163deb6d3ed60e01b81526001600160a01b038516600482015260240161041f565b6001600160a01b0384166109255760405163e602df0560e01b81525f600482015260240161041f565b6001600160a01b03831661094e57604051634a1406b160e11b81525f600482015260240161041f565b6001600160a01b038085165f90815260016020908152604080832093871683529290522082905580156105aa57826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925846040516109c091815260200190565b60405180910390a350505050565b6001600160a01b0383166109f8578060025f8282546109ed9190610e42565b90915550610a689050565b6001600160a01b0383165f9081526020819052604090205481811015610a4a5760405163391434e360e21b81526001600160a01b0385166004820152602481018290526044810183905260640161041f565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b038216610a8457600280548290039055610aa2565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051610ae791815260200190565b60405180910390a3505050565b6001600160e01b031981168114610b09575f5ffd5b50565b5f60208284031215610b1c575f5ffd5b81356103a581610af4565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f6103a56020830184610b27565b80356001600160a01b0381168114610b7d575f5ffd5b919050565b5f5f60408385031215610b93575f5ffd5b610b9c83610b67565b946020939093013593505050565b5f5f5f60608486031215610bbc575f5ffd5b610bc584610b67565b9250610bd360208501610b67565b929592945050506040919091013590565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610c07575f5ffd5b813567ffffffffffffffff811115610c2157610c21610be4565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610c5057610c50610be4565b604052818152838201602001851015610c67575f5ffd5b816020850160208301375f918101602001919091529392505050565b5f5f5f60608486031215610c95575f5ffd5b610c9e84610b67565b925060208401359150604084013567ffffffffffffffff811115610cc0575f5ffd5b610ccc86828701610bf8565b9150509250925092565b5f60208284031215610ce6575f5ffd5b6103a582610b67565b5f5f5f5f60808587031215610d02575f5ffd5b610d0b85610b67565b9350610d1960208601610b67565b925060408501359150606085013567ffffffffffffffff811115610d3b575f5ffd5b610d4787828801610bf8565b91505092959194509250565b5f5f60408385031215610d64575f5ffd5b610d6d83610b67565b9150610d7b60208401610b67565b90509250929050565b600181811c90821680610d9857607f821691505b602082108103610db657634e487b7160e01b5f52602260045260245ffd5b50919050565b6001600160a01b03858116825284166020820152604081018390526080606082018190525f90610dee90830184610b27565b9695505050505050565b5f60208284031215610e08575f5ffd5b81516103a581610af4565b60018060a01b0384168152826020820152606060408201525f610e396060830184610b27565b95945050505050565b808201808211156102de57634e487b7160e01b5f52601160045260245ffd"

	// ERC1363ReceiverMockByteCodeHex is OpenZeppelin v5.7.0 mocks/token/ERC1363ReceiverMock.sol (not vendored): onTransferReceived emits Received(operator, from, value, data)
	// and returns slot 0's low 4 bytes, or reverts per slot 0's 5th byte (1 empty, 2 Error(string), 3 CustomError(bytes4), 4 panic); setUp(retval, revertType); solc 0.8.35, 200 runs, no metadata.
	ERC1363ReceiverMockByteCodeHex = "0x6080604052348015600e575f5ffd5b505f805464ffffffffff19166388a7ca5c1790556103a78061002f5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c8063793179851461003857806388a7ca5c1461004d575b5f5ffd5b61004b61004636600461022e565b61007d565b005b61006061005b36600461028f565b6100be565b6040516001600160e01b0319909116815260200160405180910390f35b5f805460e084901c63ffffffff1982168117835583929164ffffffffff1916176401000000008360048111156100b5576100b5610324565b02179055505050565b5f60015f54640100000000900460ff1660048111156100df576100df610324565b036100e8575f5ffd5b60025f54640100000000900460ff16600481111561010857610108610324565b0361015a5760405162461bcd60e51b815260206004820152601e60248201527f4552433133363352656365697665724d6f636b3a20726576657274696e67000060448201526064015b60405180910390fd5b60035f54640100000000900460ff16600481111561017a5761017a610324565b036101ae575f546040516301990d6f60e61b81526101519160e01b906004016001600160e01b031991909116815260200190565b60045f54640100000000900460ff1660048111156101ce576101ce610324565b036101e1575f6101de8180610338565b50505b7ed9411ae77b2bacabe5cbe62a2abdbeb78992a0182c6f3c83e0029c7615d6b68686868686604051610217959493929190610357565b60405180910390a1505f5460e01b95945050505050565b5f5f6040838503121561023f575f5ffd5b82356001600160e01b031981168114610256575f5ffd5b9150602083013560058110610269575f5ffd5b809150509250929050565b80356001600160a01b038116811461028a575f5ffd5b919050565b5f5f5f5f5f608086880312156102a3575f5ffd5b6102ac86610274565b94506102ba60208701610274565b935060408601359250606086013567ffffffffffffffff8111156102dc575f5ffd5b8601601f810188136102ec575f5ffd5b803567ffffffffffffffff811115610302575f5ffd5b886020828401011115610313575f5ffd5b959894975092955050506020019190565b634e487b7160e01b5f52602160045260245ffd5b5f8261035257634e487b7160e01b5f52601260045260245ffd5b500490565b6001600160a01b03868116825285166020820152604081018490526080606082018190528101829052818360a08301375f81830160a090810191909152601f909201601f1916010194935050505056"

	// ERC1363SpenderMockByteCodeHex is OpenZeppelin v5.7.0 mocks/token/ERC1363SpenderMock.sol (not vendored): onApprovalReceived emits Approved(owner, value, data),
	// with the same slot 0 layout and setUp as ERC1363ReceiverMockByteCodeHex; solc 0.8.35, 200 runs, no metadata.
	ERC1363SpenderMockByteCodeHex = "0x6080604052348015600e575f5ffd5b505f805464ffffffffff1916637b04a2d017905561037c8061002f5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c806379317985146100385780637b04a2d01461004d575b5f5ffd5b61004b61004636600461022c565b61007d565b005b61006061005b366004610272565b6100be565b6040516001600160e01b0319909116815260200160405180910390f35b5f805460e084901c63ffffffff1982168117835583929164ffffffffff1916176401000000008360048111156100b5576100b5610302565b02179055505050565b5f60015f54640100000000900460ff1660048111156100df576100df610302565b036100e8575f5ffd5b60025f54640100000000900460ff16600481111561010857610108610302565b0361015a5760405162461bcd60e51b815260206004820152601d60248201527f455243313336335370656e6465724d6f636b3a20726576657274696e6700000060448201526064015b60405180910390fd5b60035f54640100000000900460ff16600481111561017a5761017a610302565b036101ae575f546040516301990d6f60e61b81526101519160e01b906004016001600160e01b031991909116815260200190565b60045f54640100000000900460ff1660048111156101ce576101ce610302565b036101e1575f6101de8180610316565b50505b7f1fa7af237aead0c77cd0a035a35b79014351b77f7edcf8d0d003cf14d90fc631858585856040516102169493929190610335565b60405180910390a1505f5460e01b949350505050565b5f5f6040838503121561023d575f5ffd5b82356001600160e01b031981168114610254575f5ffd5b9150602083013560058110610267575f5ffd5b809150509250929050565b5f5f5f5f60608587031215610285575f5ffd5b84356001600160a01b038116811461029b575f5ffd5b935060208501359250604085013567ffffffffffffffff8111156102bd575f5ffd5b8501601f810187136102cd575f5ffd5b803567ffffffffffffffff8111156102e3575f5ffd5b8760208284010111156102f4575f5ffd5b949793965060200194505050565b634e487b7160e01b5f52602160045260245ffd5b5f8261033057634e487b7160e01b5f52601260045260245ffd5b500490565b6001600160a01b0385168152602081018490526060604082018190528101829052818360808301375f818301608090810191909152601f909201601f19160101939250505056"

	// ERC4906TokenMockByteCodeHex is standards/erc4906/solidity/mocks/ERC4906TokenMock.sol (OpenZeppelin v5.7.0 ERC721URIStorage; anyone may mint(to, id), burn(id),
	// setTokenURI(id, uri), setBaseURI(uri) emitting BatchMetadataUpdate(0, max), or refreshRange(from, to)), constructor(name, symbol, baseURI); solc 0.8.35, 200 runs, no metadata.
	ERC4906TokenMockByteCodeHex = "0x608060405234801561000f575f5ffd5b5060405161179738038061179783398101604081905261002e916100ff565b82825f61003b838261021d565b506001610048828261021d565b50600791506100599050828261021d565b505050506102db565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610085575f5ffd5b81516001600160401b0381111561009e5761009e610062565b604051601f8201601f19908116603f011681016001600160401b03811182821017156100cc576100cc610062565b6040528181528382016020018510156100e3575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f5f60608486031215610111575f5ffd5b83516001600160401b03811115610126575f5ffd5b61013286828701610076565b602086015190945090506001600160401b0381111561014f575f5ffd5b61015b86828701610076565b604086015190935090506001600160401b03811115610178575f5ffd5b61018486828701610076565b9150509250925092565b600181811c908216806101a257607f821691505b6020821081036101c057634e487b7160e01b5f52602260045260245ffd5b50919050565b601f821115610218578282111561021857805f5260205f20601f840160051c60208510156101f157505f5b90810190601f840160051c035f5b81811015610214575f838201556001016101ff565b5050505b505050565b81516001600160401b0381111561023657610236610062565b61024a81610244845461018e565b846101c6565b6020601f82116001811461027c575f83156102655750848201515b5f19600385901b1c1916600184901b1784556102d4565b5f84815260208120601f198516915b828110156102ab578785015182556020948501946001909201910161028b565b50848210156102c857868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b6114af806102e85f395ff3fe608060405234801561000f575f5ffd5b5060043610610111575f3560e01c806355f804b31161009e57806395d89b411161006e57806395d89b411461024b578063a22cb46514610253578063b88d4fde14610266578063c87b56dd14610279578063e985e9c51461028c575f5ffd5b806355f804b3146101f15780636352211e1461020457806370a0823114610217578063889904a414610238575f5ffd5b8063162094c4116100e4578063162094c41461019257806323b872dd146101a557806340c10f19146101b857806342842e0e146101cb57806342966c68146101de575f5ffd5b806301ffc9a71461011557806306fdde031461013d578063081812fc14610152578063095ea7b31461017d575b5f5ffd5b610128610123366004610ee3565b61029f565b60405190151581526020015b60405180910390f35b6101456102c9565b6040516101349190610f2c565b610165610160366004610f3e565b610358565b6040516001600160a01b039091168152602001610134565b61019061018b366004610f70565b61037f565b005b6101906101a0366004610fdd565b61038e565b6101906101b3366004611025565b6103d2565b6101906101c6366004610f70565b610460565b6101906101d9366004611025565b61046a565b6101906101ec366004610f3e565b610484565b6101906101ff36600461105f565b610490565b610165610212366004610f3e565b6104dc565b61022a61022536600461109e565b6104e6565b604051908152602001610134565b6101906102463660046110b7565b61052b565b610145610561565b6101906102613660046110d7565b610570565b610190610274366004611124565b61057b565b610145610287366004610f3e565b610593565b61012861029a366004611201565b610608565b5f6001600160e01b03198216632483248360e11b14806102c357506102c382610635565b92915050565b60605f80546102d790611232565b80601f016020809104026020016040519081016040528092919081815260200182805461030390611232565b801561034e5780601f106103255761010080835404028352916020019161034e565b820191905f5260205f20905b81548152906001019060200180831161033157829003601f168201915b5050505050905090565b5f61036282610684565b505f828152600460205260409020546001600160a01b03166102c3565b61038a8282336106bc565b5050565b6103cd8383838080601f0160208091040260200160405190810160405280939291908181526020018383808284375f920191909152506106c992505050565b505050565b6001600160a01b03821661040057604051633250574960e11b81525f60048201526024015b60405180910390fd5b5f61040c838333610711565b9050836001600160a01b0316816001600160a01b03161461045a576040516364283d7b60e01b81526001600160a01b03808616600483015260248201849052821660448201526064016103f7565b50505050565b61038a8282610803565b6103cd83838360405180602001604052805f81525061057b565b61048d81610864565b50565b600761049d8284836112b8565b50604080515f81525f1960208201527f6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c91015b60405180910390a15050565b5f6102c382610684565b5f6001600160a01b038216610510576040516322718ad960e21b81525f60048201526024016103f7565b506001600160a01b03165f9081526003602052604090205490565b60408051838152602081018390527f6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c91016104d0565b6060600180546102d790611232565b61038a33838361089c565b6105868484846103d2565b61045a3385858585610963565b606061059e82610684565b505f6105a8610a8b565b90505f6105b484610a9a565b905081515f036105c5579392505050565b8051156105f75781816040516020016105df929190611389565b60405160208183030381529060405292505050919050565b61060084610b39565b949350505050565b6001600160a01b039182165f90815260056020908152604080832093909416825291909152205460ff1690565b5f6001600160e01b031982166380ac58cd60e01b148061066557506001600160e01b03198216635b5e139f60e01b145b806102c357506301ffc9a760e01b6001600160e01b03198316146102c3565b5f818152600260205260408120546001600160a01b0316806102c357604051637e27328960e01b8152600481018490526024016103f7565b6103cd8383836001610b9e565b5f8281526006602052604090206106e0828261139d565b506040518281527ff8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7906020016104d0565b5f828152600260205260408120546001600160a01b039081169083161561073d5761073d818486610ca2565b6001600160a01b03811615610777576107585f855f5f610b9e565b6001600160a01b0381165f90815260036020526040902080545f190190555b6001600160a01b038516156107a5576001600160a01b0385165f908152600360205260409020805460010190555b5f8481526002602052604080822080546001600160a01b0319166001600160a01b0389811691821790925591518793918516917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef91a4949350505050565b6001600160a01b03821661082c57604051633250574960e11b81525f60048201526024016103f7565b5f61083883835f610711565b90506001600160a01b038116156103cd576040516339e3563760e11b81525f60048201526024016103f7565b5f6108705f835f610711565b90506001600160a01b03811661038a57604051637e27328960e01b8152600481018390526024016103f7565b6001600160a01b0383166108c55760405163a9fbf51f60e01b81525f60048201526024016103f7565b6001600160a01b0382166108f757604051630b61174360e31b81526001600160a01b03831660048201526024016103f7565b6001600160a01b038381165f81815260056020908152604080832094871680845294825291829020805460ff191686151590811790915591519182527f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31910160405180910390a3505050565b6001600160a01b0383163b15610a8457604051630a85bd0160e11b81526001600160a01b0384169063150b7a02906109a5908890889087908790600401611458565b6020604051808303815f875af19250505080156109df575060408051601f3d908101601f191682019092526109dc91810190611494565b60015b610a46573d808015610a0c576040519150601f19603f3d011682016040523d82523d5f602084013e610a11565b606091505b5080515f03610a3e57604051633250574960e11b81526001600160a01b03851660048201526024016103f7565b805160208201fd5b6001600160e01b03198116630a85bd0160e11b14610a8257604051633250574960e11b81526001600160a01b03851660048201526024016103f7565b505b5050505050565b6060600780546102d790611232565b5f818152600660205260409020805460609190610ab690611232565b80601f0160208091040260200160405190810160405280929190818152602001828054610ae290611232565b8015610b2d5780601f10610b0457610100808354040283529160200191610b2d565b820191905f5260205f20905b815481529060010190602001808311610b1057829003601f168201915b50505050509050919050565b6060610b4482610684565b505f610b4e610a8b565b90505f815111610b6c5760405180602001604052805f815250610b97565b80610b7684610d06565b604051602001610b87929190611389565b6040516020818303038152906040525b9392505050565b8080610bb257506001600160a01b03821615155b15610c73575f610bc184610684565b90506001600160a01b03831615801590610bed5750826001600160a01b0316816001600160a01b031614155b8015610c005750610bfe8184610608565b155b15610c295760405163a9fbf51f60e01b81526001600160a01b03841660048201526024016103f7565b8115610c715783856001600160a01b0316826001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92560405160405180910390a45b505b50505f90815260046020526040902080546001600160a01b0319166001600160a01b0392909216919091179055565b610cad838383610d96565b6103cd576001600160a01b038316610cdb57604051637e27328960e01b8152600481018290526024016103f7565b60405163177e802f60e01b81526001600160a01b0383166004820152602481018290526044016103f7565b60605f610d1283610df7565b60010190505f8167ffffffffffffffff811115610d3157610d31611110565b6040519080825280601f01601f191660200182016040528015610d5b576020820181803683370190505b5090508181016020015b5f19016f181899199a1a9b1b9c1cb0b131b232b360811b600a86061a8153600a8504945084610d6557509392505050565b5f6001600160a01b038316158015906106005750826001600160a01b0316846001600160a01b03161480610dcf5750610dcf8484610608565b806106005750505f908152600460205260409020546001600160a01b03908116911614919050565b5f8072184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b8310610e355772184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b830492506040015b6d04ee2d6d415b85acef81000000008310610e61576d04ee2d6d415b85acef8100000000830492506020015b662386f26fc100008310610e7f57662386f26fc10000830492506010015b6305f5e1008310610e97576305f5e100830492506008015b6127108310610eab57612710830492506004015b60648310610ebd576064830492506002015b600a83106102c35760010192915050565b6001600160e01b03198116811461048d575f5ffd5b5f60208284031215610ef3575f5ffd5b8135610b9781610ece565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f610b976020830184610efe565b5f60208284031215610f4e575f5ffd5b5035919050565b80356001600160a01b0381168114610f6b575f5ffd5b919050565b5f5f60408385031215610f81575f5ffd5b610f8a83610f55565b946020939093013593505050565b5f5f83601f840112610fa8575f5ffd5b50813567ffffffffffffffff811115610fbf575f5ffd5b602083019150836020828501011115610fd6575f5ffd5b9250929050565b5f5f5f60408486031215610fef575f5ffd5b83359250602084013567ffffffffffffffff81111561100c575f5ffd5b61101886828701610f98565b9497909650939450505050565b5f5f5f60608486031215611037575f5ffd5b61104084610f55565b925061104e60208501610f55565b929592945050506040919091013590565b5f5f60208385031215611070575f5ffd5b823567ffffffffffffffff811115611086575f5ffd5b61109285828601610f98565b90969095509350505050565b5f602082840312156110ae575f5ffd5b610b9782610f55565b5f5f604083850312156110c8575f5ffd5b50508035926020909101359150565b5f5f604083850312156110e8575f5ffd5b6110f183610f55565b915060208301358015158114611105575f5ffd5b809150509250929050565b634e487b7160e01b5f52604160045260245ffd5b5f5f5f5f60808587031215611137575f5ffd5b61114085610f55565b935061114e60208601610f55565b925060408501359150606085013567ffffffffffffffff811115611170575f5ffd5b8501601f81018713611180575f5ffd5b803567ffffffffffffffff81111561119a5761119a611110565b604051601f8201601f19908116603f0116810167ffffffffffffffff811182821017156111c9576111c9611110565b6040528181528282016020018910156111e0575f5ffd5b816020840160208301375f6020838301015280935050505092959194509250565b5f5f60408385031215611212575f5ffd5b61121b83610f55565b915061122960208401610f55565b90509250929050565b600181811c9082168061124657607f821691505b60208210810361126457634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156103cd57828211156103cd57805f5260205f20601f840160051c602085101561129557505f5b90810190601f840160051c035f5b81811015610a82575f838201556001016112a3565b67ffffffffffffffff8311156112d0576112d0611110565b6112e4836112de8354611232565b8361126a565b5f601f841160018114611315575f85156112fe5750838201355b5f19600387901b1c1916600186901b178355610a84565b5f83815260208120601f198716915b828110156113445786850135825560209485019460019092019101611324565b5086821015611360575f1960f88860031b161c19848701351681555b505060018560011b0183555050505050565b5f81518060208401855e5f93019283525090919050565b5f6106006113978386611372565b84611372565b815167ffffffffffffffff8111156113b7576113b7611110565b6113cb816113c58454611232565b8461126a565b6020601f8211600181146113fd575f83156113e65750848201515b5f19600385901b1c1916600184901b178455610a84565b5f84815260208120601f198516915b8281101561142c578785015182556020948501946001909201910161140c565b508482101561144957868401515f19600387901b60f8161c191681555b50505050600190811b01905550565b6001600160a01b03858116825284166020820152604081018390526080606082018190525f9061148a90830184610efe565b9695505050505050565b5f602082840312156114a4575f5ffd5b8151610b9781610ece56"

	// ERC2981RoyaltyMockByteCodeHex is standards/erc2981/solidity/mocks/ERC2981RoyaltyMock.sol (OpenZeppelin v5.7.0 ERC2981, 10000 denominator; anyone may
	// setDefaultRoyalty, deleteDefaultRoyalty, setTokenRoyalty or resetTokenRoyalty), constructor(receiver, feeNumerator); solc 0.8.35, 200 runs, no metadata.
	ERC2981RoyaltyMockByteCodeHex = "0x608060405234801561000f575f5ffd5b5060405161067338038061067383398101604081905261002e916100e5565b610038828261003f565b5050610133565b6127106001600160601b03821681101561008357604051636f483d0960e01b81526001600160601b0383166004820152602481018290526044015b60405180910390fd5b6001600160a01b0383166100ac57604051635b6cc80560e11b81525f600482015260240161007a565b50604080518082019091526001600160a01b039092168083526001600160601b039091166020909201829052600160a01b909102175f55565b5f5f604083850312156100f6575f5ffd5b82516001600160a01b038116811461010c575f5ffd5b60208401519092506001600160601b0381168114610128575f5ffd5b809150509250929050565b610533806101405f395ff3fe608060405234801561000f575f5ffd5b5060043610610060575f3560e01c806301ffc9a71461006457806304634d8d1461008c5780632a55205a146100a15780635944c753146100d35780638a616bc0146100e6578063aa1b103f14610104575b5f5ffd5b610077610072366004610426565b61010c565b60405190151581526020015b60405180910390f35b61009f61009a36600461047e565b610142565b005b6100b46100af3660046104af565b610150565b604080516001600160a01b039093168352602083019190915201610083565b61009f6100e13660046104cf565b6101c8565b61009f6100f4366004610508565b5f90815260016020526040812055565b61009f6101d8565b5f6001600160e01b0319821663152a902d60e11b148061013c57506301ffc9a760e01b6001600160e01b03198316145b92915050565b61014c82826101e2565b5050565b5f82815260016020526040812080548291906001600160a01b03811690600160a01b90046001600160601b0316816101a25750505f546001600160a01b03811690600160a01b90046001600160601b03165b5f6101b9876001600160601b038416612710610288565b92989297509195505050505050565b6101d3838383610339565b505050565b6101e05f8055565b565b6127106001600160601b03821681101561022657604051636f483d0960e01b81526001600160601b0383166004820152602481018290526044015b60405180910390fd5b6001600160a01b03831661024f57604051635b6cc80560e11b81525f600482015260240161021d565b50604080518082019091526001600160a01b039092168083526001600160601b039091166020909201829052600160a01b909102175f55565b5f5f5f61029586866103f9565b91509150815f036102b9578381816102af576102af61051f565b0492505050610332565b8184116102d0576102d06003851502601118610415565b5f848688095f868103871696879004966002600389028118808a02820302808a02820302808a02820302808a02820302808a02820302808a02909103029181900381900460010185841190960395909502919093039390930492909217029150505b9392505050565b6127106001600160601b03821681101561037f5760405163dfd1fc1b60e01b8152600481018590526001600160601b03831660248201526044810182905260640161021d565b6001600160a01b0383166103af57604051634b4f842960e11b8152600481018590525f602482015260440161021d565b506040805180820182526001600160a01b0393841681526001600160601b0392831660208083019182525f968752600190529190942093519051909116600160a01b029116179055565b5f805f1983850993909202808410938190039390930393915050565b634e487b715f52806020526024601cfd5b5f60208284031215610436575f5ffd5b81356001600160e01b031981168114610332575f5ffd5b80356001600160a01b0381168114610463575f5ffd5b919050565b80356001600160601b0381168114610463575f5ffd5b5f5f6040838503121561048f575f5ffd5b6104988361044d565b91506104a660208401610468565b90509250929050565b5f5f604083850312156104c0575f5ffd5b50508035926020909101359150565b5f5f5f606084860312156104e1575f5ffd5b833592506104f16020850161044d565b91506104ff60408501610468565b90509250925092565b5f60208284031215610518575f5ffd5b5035919050565b634e487b7160e01b5f52601260045260245ffd"

	// ERC5192TokenMockByteCodeHex is standards/erc5192/solidity/mocks/ERC5192TokenMock.sol (OpenZeppelin v5.7.0 ERC721 plus the EIP-5192 reference IERC5192;
	// anyone may mint(to, id, locked), burn(id), lock(id) or unlock(id); a locked transfer reverts ERC5192Locked(uint256)), constructor(name, symbol);
	// solc 0.8.35, 200 runs, no metadata.
	ERC5192TokenMockByteCodeHex = "0x608060405234801561000f575f5ffd5b5060405161149c38038061149c83398101604081905261002e916100ef565b81815f61003b83826101e3565b50600161004882826101e3565b50505050506102a1565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610075575f5ffd5b81516001600160401b0381111561008e5761008e610052565b604051601f8201601f19908116603f011681016001600160401b03811182821017156100bc576100bc610052565b6040528181528382016020018510156100d3575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f60408385031215610100575f5ffd5b82516001600160401b03811115610115575f5ffd5b61012185828601610066565b602085015190935090506001600160401b0381111561013e575f5ffd5b61014a85828601610066565b9150509250929050565b600181811c9082168061016857607f821691505b60208210810361018657634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101de57828211156101de57805f5260205f20601f840160051c60208510156101b757505f5b90810190601f840160051c035f5b818110156101da575f838201556001016101c5565b5050505b505050565b81516001600160401b038111156101fc576101fc610052565b6102108161020a8454610154565b8461018c565b6020601f821160018114610242575f831561022b5750848201515b5f19600385901b1c1916600184901b17845561029a565b5f84815260208120601f198516915b828110156102715787850151825560209485019460019092019101610251565b508482101561028e57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b6111ee806102ae5f395ff3fe608060405234801561000f575f5ffd5b5060043610610111575f3560e01c806370a082311161009e578063b88d4fde1161006e578063b88d4fde14610240578063c87b56dd14610253578063d1a1beb414610266578063dd46706414610279578063e985e9c51461028c575f5ffd5b806370a08231146101f157806395d89b4114610212578063a22cb4651461021a578063b45a3c0e1461022d575f5ffd5b806323b872dd116100e457806323b872dd1461019257806342842e0e146101a557806342966c68146101b85780636198e339146101cb5780636352211e146101de575f5ffd5b806301ffc9a71461011557806306fdde031461013d578063081812fc14610152578063095ea7b31461017d575b5f5ffd5b610128610123366004610e9a565b61029f565b60405190151581526020015b60405180910390f35b6101456102c9565b6040516101349190610ee3565b610165610160366004610ef5565b610358565b6040516001600160a01b039091168152602001610134565b61019061018b366004610f27565b61037f565b005b6101906101a0366004610f4f565b61038e565b6101906101b3366004610f4f565b61041c565b6101906101c6366004610ef5565b61043b565b6101906101d9366004610ef5565b610447565b6101656101ec366004610ef5565b6104a3565b6102046101ff366004610f89565b6104ad565b604051908152602001610134565b6101456104f2565b610190610228366004610fb1565b610501565b61012861023b366004610ef5565b61050c565b61019061024e366004610ff6565b61052c565b610145610261366004610ef5565b610544565b6101906102743660046110d3565b6105b5565b610190610287366004610ef5565b610647565b61012861029a36600461110c565b61069b565b5f6001600160e01b03198216635a2d1e0760e11b14806102c357506102c3826106c8565b92915050565b60605f80546102d790611134565b80601f016020809104026020016040519081016040528092919081815260200182805461030390611134565b801561034e5780601f106103255761010080835404028352916020019161034e565b820191905f5260205f20905b81548152906001019060200180831161033157829003601f168201915b5050505050905090565b5f61036282610717565b505f828152600460205260409020546001600160a01b03166102c3565b61038a82823361074f565b5050565b6001600160a01b0382166103bc57604051633250574960e11b81525f60048201526024015b60405180910390fd5b5f6103c883833361075c565b9050836001600160a01b0316816001600160a01b031614610416576040516364283d7b60e01b81526001600160a01b03808616600483015260248201849052821660448201526064016103b3565b50505050565b61043683838360405180602001604052805f81525061052c565b505050565b610444816107d8565b50565b61045081610717565b505f8181526006602052604090819020805460ff19169055517ff27b6ce5b2f5e68ddb2fd95a8a909d4ecf1daaac270935fff052feacb24f1842906104989083815260200190565b60405180910390a150565b5f6102c382610717565b5f6001600160a01b0382166104d7576040516322718ad960e21b81525f60048201526024016103b3565b506001600160a01b03165f9081526003602052604090205490565b6060600180546102d790611134565b61038a338383610810565b5f61051682610717565b50505f9081526006602052604090205460ff1690565b61053784848461038e565b61041633858585856108d7565b606061054f82610717565b505f61056560408051602081019091525f815290565b90505f8151116105835760405180602001604052805f8152506105ae565b8061058d846109ff565b60405160200161059e929190611183565b6040516020818303038152906040525b9392505050565b5f828152600660205260409020805460ff19168215151790556105d88383610a8f565b8015610617576040518281527f032bc66be43dbccb7487781d168eb7bda224628a3b2c3388bdf69b532a3a1611906020015b60405180910390a1505050565b6040518281527ff27b6ce5b2f5e68ddb2fd95a8a909d4ecf1daaac270935fff052feacb24f18429060200161060a565b61065081610717565b505f8181526006602052604090819020805460ff19166001179055517f032bc66be43dbccb7487781d168eb7bda224628a3b2c3388bdf69b532a3a1611906104989083815260200190565b6001600160a01b039182165f90815260056020908152604080832093909416825291909152205460ff1690565b5f6001600160e01b031982166380ac58cd60e01b14806106f857506001600160e01b03198216635b5e139f60e01b145b806102c357506301ffc9a760e01b6001600160e01b03198316146102c3565b5f818152600260205260408120546001600160a01b0316806102c357604051637e27328960e01b8152600481018490526024016103b3565b6104368383836001610af0565b5f828152600260205260408120546001600160a01b0316801580159061078a57506001600160a01b03851615155b80156107a357505f8481526006602052604090205460ff165b156107c457604051630ec7e09b60e11b8152600481018590526024016103b3565b6107cf858585610bf4565b95945050505050565b5f6107e45f835f61075c565b90506001600160a01b03811661038a57604051637e27328960e01b8152600481018390526024016103b3565b6001600160a01b0383166108395760405163a9fbf51f60e01b81525f60048201526024016103b3565b6001600160a01b03821661086b57604051630b61174360e31b81526001600160a01b03831660048201526024016103b3565b6001600160a01b038381165f81815260056020908152604080832094871680845294825291829020805460ff191686151590811790915591519182527f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31910160405180910390a3505050565b6001600160a01b0383163b156109f857604051630a85bd0160e11b81526001600160a01b0384169063150b7a0290610919908890889087908790600401611197565b6020604051808303815f875af1925050508015610953575060408051601f3d908101601f19168201909252610950918101906111d3565b60015b6109ba573d808015610980576040519150601f19603f3d011682016040523d82523d5f602084013e610985565b606091505b5080515f036109b257604051633250574960e11b81526001600160a01b03851660048201526024016103b3565b805160208201fd5b6001600160e01b03198116630a85bd0160e11b146109f657604051633250574960e11b81526001600160a01b03851660048201526024016103b3565b505b5050505050565b60605f610a0b83610ce6565b60010190505f8167ffffffffffffffff811115610a2a57610a2a610fe2565b6040519080825280601f01601f191660200182016040528015610a54576020820181803683370190505b5090508181016020015b5f19016f181899199a1a9b1b9c1cb0b131b232b360811b600a86061a8153600a8504945084610a5e57509392505050565b6001600160a01b038216610ab857604051633250574960e11b81525f60048201526024016103b3565b5f610ac483835f61075c565b90506001600160a01b03811615610436576040516339e3563760e11b81525f60048201526024016103b3565b8080610b0457506001600160a01b03821615155b15610bc5575f610b1384610717565b90506001600160a01b03831615801590610b3f5750826001600160a01b0316816001600160a01b031614155b8015610b525750610b50818461069b565b155b15610b7b5760405163a9fbf51f60e01b81526001600160a01b03841660048201526024016103b3565b8115610bc35783856001600160a01b0316826001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92560405160405180910390a45b505b50505f90815260046020526040902080546001600160a01b0319166001600160a01b0392909216919091179055565b5f828152600260205260408120546001600160a01b0390811690831615610c2057610c20818486610dbd565b6001600160a01b03811615610c5a57610c3b5f855f5f610af0565b6001600160a01b0381165f90815260036020526040902080545f190190555b6001600160a01b03851615610c88576001600160a01b0385165f908152600360205260409020805460010190555b5f8481526002602052604080822080546001600160a01b0319166001600160a01b0389811691821790925591518793918516917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef91a4949350505050565b5f8072184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b8310610d245772184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b830492506040015b6d04ee2d6d415b85acef81000000008310610d50576d04ee2d6d415b85acef8100000000830492506020015b662386f26fc100008310610d6e57662386f26fc10000830492506010015b6305f5e1008310610d86576305f5e100830492506008015b6127108310610d9a57612710830492506004015b60648310610dac576064830492506002015b600a83106102c35760010192915050565b610dc8838383610e21565b610436576001600160a01b038316610df657604051637e27328960e01b8152600481018290526024016103b3565b60405163177e802f60e01b81526001600160a01b0383166004820152602481018290526044016103b3565b5f6001600160a01b03831615801590610e7d5750826001600160a01b0316846001600160a01b03161480610e5a5750610e5a848461069b565b80610e7d57505f828152600460205260409020546001600160a01b038481169116145b949350505050565b6001600160e01b031981168114610444575f5ffd5b5f60208284031215610eaa575f5ffd5b81356105ae81610e85565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f6105ae6020830184610eb5565b5f60208284031215610f05575f5ffd5b5035919050565b80356001600160a01b0381168114610f22575f5ffd5b919050565b5f5f60408385031215610f38575f5ffd5b610f4183610f0c565b946020939093013593505050565b5f5f5f60608486031215610f61575f5ffd5b610f6a84610f0c565b9250610f7860208501610f0c565b929592945050506040919091013590565b5f60208284031215610f99575f5ffd5b6105ae82610f0c565b80358015158114610f22575f5ffd5b5f5f60408385031215610fc2575f5ffd5b610fcb83610f0c565b9150610fd960208401610fa2565b90509250929050565b634e487b7160e01b5f52604160045260245ffd5b5f5f5f5f60808587031215611009575f5ffd5b61101285610f0c565b935061102060208601610f0c565b925060408501359150606085013567ffffffffffffffff811115611042575f5ffd5b8501601f81018713611052575f5ffd5b803567ffffffffffffffff81111561106c5761106c610fe2565b604051601f8201601f19908116603f0116810167ffffffffffffffff8111828210171561109b5761109b610fe2565b6040528181528282016020018910156110b2575f5ffd5b816020840160208301375f6020838301015280935050505092959194509250565b5f5f5f606084860312156110e5575f5ffd5b6110ee84610f0c565b92506020840135915061110360408501610fa2565b90509250925092565b5f5f6040838503121561111d575f5ffd5b61112683610f0c565b9150610fd960208401610f0c565b600181811c9082168061114857607f821691505b60208210810361116657634e487b7160e01b5f52602260045260245ffd5b50919050565b5f81518060208401855e5f93019283525090919050565b5f610e7d611191838661116c565b8461116c565b6001600160a01b03858116825284166020820152604081018390526080606082018190525f906111c990830184610eb5565b9695505050505050565b5f602082840312156111e3575f5ffd5b81516105ae81610e8556"

	// SignatureCheckerByteCodeHex is standards/erc7598/solidity/SignatureChecker.sol (Circle stablecoin-evm fc85788), the external library FiatTokenV2_2 links;
	// solc 0.6.12, 10000000 runs, bytecode_hash none; no constructor. Its runtime matches Sepolia USDC's linked library 0x36939d5a1ca73901058f3fa2ba0b7546e7144d7a.
	SignatureCheckerByteCodeHex = "0x6106a4610026600b82828239805160001a60731461001957fe5b30600052607381538281f3fe73000000000000000000000000000000000000000030146080604052600436106100355760003560e01c80636ccea6521461003a575b600080fd5b6101026004803603606081101561005057600080fd5b73ffffffffffffffffffffffffffffffffffffffff8235169160208101359181019060608101604082013564010000000081111561008d57600080fd5b82018360208201111561009f57600080fd5b803590602001918460018302840111640100000000831117156100c157600080fd5b91908080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250929550610116945050505050565b604080519115158252519081900360200190f35b600061012184610179565b610164578373ffffffffffffffffffffffffffffffffffffffff16610146848461017f565b73ffffffffffffffffffffffffffffffffffffffff16149050610172565b61016f848484610203565b90505b9392505050565b3b151590565b600081516041146101db576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260238152602001806106296023913960400191505060405180910390fd5b60208201516040830151606084015160001a6101f98682858561042d565b9695505050505050565b60008060608573ffffffffffffffffffffffffffffffffffffffff16631626ba7e60e01b86866040516024018083815260200180602001828103825283818151815260200191508051906020019080838360005b8381101561026f578181015183820152602001610257565b50505050905090810190601f16801561029c5780820380516001836020036101000a031916815260200191505b50604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff000000000000000000000000000000000000000000000000000000009098169790971787525181519196909550859450925090508083835b6020831061036957805182527fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0909201916020918201910161032c565b6001836020036101000a038019825116818451168082178552505050505050905001915050600060405180830381855afa9150503d80600081146103c9576040519150601f19603f3d011682016040523d82523d6000602084013e6103ce565b606091505b50915091508180156103e257506020815110155b80156101f9575080517f1626ba7e00000000000000000000000000000000000000000000000000000000906020808401919081101561042057600080fd5b5051149695505050505050565b60007f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a08211156104a8576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260268152602001806106726026913960400191505060405180910390fd5b8360ff16601b141580156104c057508360ff16601c14155b15610516576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602681526020018061064c6026913960400191505060405180910390fd5b600060018686868660405160008152602001604052604051808581526020018460ff1681526020018381526020018281526020019450505050506020604051602081039080840390855afa158015610572573d6000803e3d6000fd5b50506040517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0015191505073ffffffffffffffffffffffffffffffffffffffff811661061f57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601c60248201527f45435265636f7665723a20696e76616c6964207369676e617475726500000000604482015290519081900360640190fd5b9594505050505056fe45435265636f7665723a20696e76616c6964207369676e6174757265206c656e67746845435265636f7665723a20696e76616c6964207369676e6174757265202776272076616c756545435265636f7665723a20696e76616c6964207369676e6174757265202773272076616c7565a164736f6c634300060c000a"

	// FiatTokenV2_2ByteCodeHex is standards/erc7598/solidity/FiatTokenV2_2.sol (Circle stablecoin-evm fc85788, USDC v2.2) with SignatureChecker unlinked at
	// FiatTokenV2_2SignatureCheckerPlaceholder; solc 0.6.12, 10000000 runs, bytecode_hash none; no constructor, set up by initialize, initializeV2, initializeV2_1 and
	// initializeV2_2. Its runtime matches Sepolia USDC's implementation 0xda317c1d3e835dd5f1be459006471acaa1289068 apart from the metadata and the linked address.
	FiatTokenV2_2ByteCodeHex = "0x60806040526001805460ff60a01b191690556000600b553480156200002357600080fd5b506200002f3362000035565b62000057565b600080546001600160a01b0319166001600160a01b0392909216919091179055565b615b7f80620000676000396000f3fe608060405234801561001057600080fd5b506004361061036d5760003560e01c80638456cb59116101d3578063b7b7289911610104578063e3ee160e116100a2578063ef55bec61161007c578063ef55bec614611122578063f2fde38b1461118e578063f9f92be4146111c1578063fe575a87146111f45761036d565b8063e3ee160e14611075578063e5a6b10f146110e1578063e94a0102146110e95761036d565b8063d505accf116100de578063d505accf14610f64578063d608ea6414610fc2578063d916948714611032578063dd62ed3e1461103a5761036d565b8063b7b7289914610db0578063bd10243014610e78578063cf09299514610e805761036d565b8063a0cc6a6811610171578063aa20e1e41161014b578063aa20e1e414610cd4578063aa271e1a14610d07578063ad38bf2214610d3a578063b2118a8d14610d6d5761036d565b8063a0cc6a6814610c5a578063a457c2d714610c62578063a9059cbb14610c9b5761036d565b80638da5cb5b116101ad5780638da5cb5b14610b6a57806395d89b4114610b725780639fd0506d14610b7a5780639fd5a6cf14610b825761036d565b80638456cb5914610a4b57806388b7ab6314610a535780638a6db9c314610b375761036d565b806338a63183116102ad57806354fd4d501161024b5780635c975abb116102255780635c975abb146109d557806370a08231146109dd5780637ecebe0014610a105780637f2eecc314610a435761036d565b806354fd4d501461094c578063554bab3c146109545780635a049a70146109875761036d565b806340c10f191161028757806340c10f19146107fb57806342966c6814610834578063430239b4146108515780634e44d956146109135761036d565b806338a63183146107b257806339509351146107ba5780633f4ba83a146107f35761036d565b80632fc81e091161031a578063313ce567116102f4578063313ce5671461056f5780633357162b1461058d57806335d99f35146107795780633644e515146107aa5761036d565b80632fc81e09146105015780633092afd51461053457806330adf81f146105675761036d565b80631a8952661161034b5780631a8952661461045657806323b872dd1461048b5780632ab60045146104ce5761036d565b806306fdde0314610372578063095ea7b3146103ef57806318160ddd1461043c575b600080fd5b61037a611227565b6040805160208082528351818301528351919283929083019185019080838360005b838110156103b457818101518382015260200161039c565b50505050905090810190601f1680156103e15780820380516001836020036101000a031916815260200191505b509250505060405180910390f35b6104286004803603604081101561040557600080fd5b5073ffffffffffffffffffffffffffffffffffffffff81351690602001356112d3565b604080519115158252519081900360200190f35b610444611374565b60408051918252519081900360200190f35b6104896004803603602081101561046c57600080fd5b503573ffffffffffffffffffffffffffffffffffffffff1661137a565b005b610428600480360360608110156104a157600080fd5b5073ffffffffffffffffffffffffffffffffffffffff813581169160208101359091169060400135611437565b610489600480360360208110156104e457600080fd5b503573ffffffffffffffffffffffffffffffffffffffff166116f2565b6104896004803603602081101561051757600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16611853565b6104286004803603602081101561054a57600080fd5b503573ffffffffffffffffffffffffffffffffffffffff166118bb565b6104446119b4565b6105776119d8565b6040805160ff9092168252519081900360200190f35b61048960048036036101008110156105a457600080fd5b8101906020810181356401000000008111156105bf57600080fd5b8201836020820111156105d157600080fd5b803590602001918460018302840111640100000000831117156105f357600080fd5b91908080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250929594936020810193503591505064010000000081111561064657600080fd5b82018360208201111561065857600080fd5b8035906020019184600183028401116401000000008311171561067a57600080fd5b91908080601f01602080910402602001604051908101604052809392919081815260200183838082843760009201919091525092959493602081019350359150506401000000008111156106cd57600080fd5b8201836020820111156106df57600080fd5b8035906020019184600183028401116401000000008311171561070157600080fd5b91908080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152509295505050813560ff16925050602081013573ffffffffffffffffffffffffffffffffffffffff908116916040810135821691606082013581169160800135166119e1565b610781611d23565b6040805173ffffffffffffffffffffffffffffffffffffffff9092168252519081900360200190f35b610444611d3f565b610781611d4e565b610428600480360360408110156107d057600080fd5b5073ffffffffffffffffffffffffffffffffffffffff8135169060200135611d6a565b610489611e02565b6104286004803603604081101561081157600080fd5b5073ffffffffffffffffffffffffffffffffffffffff8135169060200135611ec5565b6104896004803603602081101561084a57600080fd5b5035612296565b6104896004803603604081101561086757600080fd5b81019060208101813564010000000081111561088257600080fd5b82018360208201111561089457600080fd5b803590602001918460208302840111640100000000831117156108b657600080fd5b9193909290916020810190356401000000008111156108d457600080fd5b8201836020820111156108e657600080fd5b8035906020019184600183028401116401000000008311171561090857600080fd5b509092509050612538565b6104286004803603604081101561092957600080fd5b5073ffffffffffffffffffffffffffffffffffffffff81351690602001356126ef565b61037a612882565b6104896004803603602081101561096a57600080fd5b503573ffffffffffffffffffffffffffffffffffffffff166128b9565b610489600480360360a081101561099d57600080fd5b5073ffffffffffffffffffffffffffffffffffffffff8135169060208101359060ff6040820135169060608101359060800135612a20565b610428612abe565b610444600480360360208110156109f357600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16612adf565b61044460048036036020811015610a2657600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16612af0565b610444612b18565b610489612b3c565b610489600480360360e0811015610a6957600080fd5b73ffffffffffffffffffffffffffffffffffffffff823581169260208101359091169160408201359160608101359160808201359160a08101359181019060e0810160c0820135640100000000811115610ac257600080fd5b820183602082011115610ad457600080fd5b80359060200191846001830284011164010000000083111715610af657600080fd5b91908080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250929550612c16945050505050565b61044460048036036020811015610b4d57600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16612d7a565b610781612da2565b61037a612dbe565b610781612e37565b610489600480360360a0811015610b9857600080fd5b73ffffffffffffffffffffffffffffffffffffffff823581169260208101359091169160408201359160608101359181019060a081016080820135640100000000811115610be557600080fd5b820183602082011115610bf757600080fd5b80359060200191846001830284011164010000000083111715610c1957600080fd5b91908080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250929550612e53945050505050565b610444612eea565b61042860048036036040811015610c7857600080fd5b5073ffffffffffffffffffffffffffffffffffffffff8135169060200135612f0e565b61042860048036036040811015610cb157600080fd5b5073ffffffffffffffffffffffffffffffffffffffff8135169060200135612fa6565b61048960048036036020811015610cea57600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16613109565b61042860048036036020811015610d1d57600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16613270565b61048960048036036020811015610d5057600080fd5b503573ffffffffffffffffffffffffffffffffffffffff1661329b565b61048960048036036060811015610d8357600080fd5b5073ffffffffffffffffffffffffffffffffffffffff813581169160208101359091169060400135613402565b61048960048036036060811015610dc657600080fd5b73ffffffffffffffffffffffffffffffffffffffff82351691602081013591810190606081016040820135640100000000811115610e0357600080fd5b820183602082011115610e1557600080fd5b80359060200191846001830284011164010000000083111715610e3757600080fd5b91908080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250929550613498945050505050565b61078161352d565b610489600480360360e0811015610e9657600080fd5b73ffffffffffffffffffffffffffffffffffffffff823581169260208101359091169160408201359160608101359160808201359160a08101359181019060e0810160c0820135640100000000811115610eef57600080fd5b820183602082011115610f0157600080fd5b80359060200191846001830284011164010000000083111715610f2357600080fd5b91908080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250929550613549945050505050565b610489600480360360e0811015610f7a57600080fd5b5073ffffffffffffffffffffffffffffffffffffffff813581169160208101359091169060408101359060608101359060ff6080820135169060a08101359060c001356136a2565b61048960048036036020811015610fd857600080fd5b810190602081018135640100000000811115610ff357600080fd5b82018360208201111561100557600080fd5b8035906020019184600183028401116401000000008311171561102757600080fd5b509092509050613744565b61044461382d565b6104446004803603604081101561105057600080fd5b5073ffffffffffffffffffffffffffffffffffffffff81358116916020013516613851565b610489600480360361012081101561108c57600080fd5b5073ffffffffffffffffffffffffffffffffffffffff813581169160208101359091169060408101359060608101359060808101359060a08101359060ff60c0820135169060e0810135906101000135613889565b61037a6139f1565b610428600480360360408110156110ff57600080fd5b5073ffffffffffffffffffffffffffffffffffffffff8135169060200135613a6a565b610489600480360361012081101561113957600080fd5b5073ffffffffffffffffffffffffffffffffffffffff813581169160208101359091169060408101359060608101359060808101359060a08101359060ff60c0820135169060e0810135906101000135613aa2565b610489600480360360208110156111a457600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16613bfd565b610489600480360360208110156111d757600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16613d50565b6104286004803603602081101561120a57600080fd5b503573ffffffffffffffffffffffffffffffffffffffff16613e0d565b6004805460408051602060026001851615610100027fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190941693909304601f810184900484028201840190925281815292918301828280156112cb5780601f106112a0576101008083540402835291602001916112cb565b820191906000526020600020905b8154815290600101906020018083116112ae57829003601f168201915b505050505081565b60015460009074010000000000000000000000000000000000000000900460ff161561136057604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b61136b338484613e18565b50600192915050565b600b5490565b60025473ffffffffffffffffffffffffffffffffffffffff1633146113ea576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602c815260200180615824602c913960400191505060405180910390fd5b6113f381613f5f565b60405173ffffffffffffffffffffffffffffffffffffffff8216907f117e3210bb9aa7d9baff172026820255c6f6c30ba8999d1c2fd88e2848137c4e90600090a250565b60015460009074010000000000000000000000000000000000000000900460ff16156114c457604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b336114ce81613f6a565b15611524576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b8461152e81613f6a565b15611584576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b8461158e81613f6a565b156115e4576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff87166000908152600a6020908152604080832033845290915290205485111561166d576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260288152602001806159146028913960400191505060405180910390fd5b611678878787613f98565b73ffffffffffffffffffffffffffffffffffffffff87166000908152600a602090815260408083203384529091529020546116b39086614163565b73ffffffffffffffffffffffffffffffffffffffff88166000908152600a60209081526040808320338452909152902055600193505050509392505050565b60005473ffffffffffffffffffffffffffffffffffffffff16331461177857604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572604482015290519081900360640190fd5b73ffffffffffffffffffffffffffffffffffffffff81166117e4576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602a81526020018061575d602a913960400191505060405180910390fd5b600e80547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff83169081179091556040517fe475e580d85111348e40d8ca33cfdd74c30fe1655c2d8537a13abc10065ffa5a90600090a250565b60125460ff1660011461186557600080fd5b6000611870306141da565b9050801561188357611883308383613f98565b61188c30614224565b5050601280547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166002179055565b60085460009073ffffffffffffffffffffffffffffffffffffffff16331461192e576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260298152602001806157fb6029913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff82166000818152600c6020908152604080832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055600d909152808220829055517fe94479a9f7e1952cc78f2d6baab678adc1b772d936c6583def489e524cb666929190a2506001919050565b7f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c981565b60065460ff1681565b60085474010000000000000000000000000000000000000000900460ff1615611a55576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602a81526020018061598f602a913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8416611ac1576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602f8152602001806158c1602f913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8316611b2d576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260298152602001806157346029913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8216611b99576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602e81526020018061593c602e913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8116611c05576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526028815260200180615a7c6028913960400191505060405180910390fd5b8751611c189060049060208b01906154cd565b508651611c2c9060059060208a01906154cd565b508551611c409060079060208901906154cd565b50600680547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660ff8716179055600880547fffffffffffffffffffffffff000000000000000000000000000000000000000090811673ffffffffffffffffffffffffffffffffffffffff8781169190911790925560018054821686841617905560028054909116918416919091179055611cda8161422f565b5050600880547fffffffffffffffffffffff00ffffffffffffffffffffffffffffffffffffffff1674010000000000000000000000000000000000000000179055505050505050565b60085473ffffffffffffffffffffffffffffffffffffffff1681565b6000611d49614276565b905090565b600e5473ffffffffffffffffffffffffffffffffffffffff1690565b60015460009074010000000000000000000000000000000000000000900460ff1615611df757604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b61136b33848461436b565b60015473ffffffffffffffffffffffffffffffffffffffff163314611e72576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526022815260200180615a306022913960400191505060405180910390fd5b600180547fffffffffffffffffffffff00ffffffffffffffffffffffffffffffffffffffff1690556040517f7805862f689e2f13df9f062ff482ad3ad112aca9e0847911ed832e158c525b3390600090a1565b60015460009074010000000000000000000000000000000000000000900460ff1615611f5257604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b336000908152600c602052604090205460ff16611fba576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260218152602001806158a06021913960400191505060405180910390fd5b33611fc481613f6a565b1561201a576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b8361202481613f6a565b1561207a576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff85166120e6576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260238152602001806156c96023913960400191505060405180910390fd5b6000841161213f576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260298152602001806157ac6029913960400191505060405180910390fd5b336000908152600d6020526040902054808511156121a8576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602e815260200180615a02602e913960400191505060405180910390fd5b600b546121b590866143b5565b600b556121d4866121cf876121c9836141da565b906143b5565b614430565b6121de8186614163565b336000818152600d6020908152604091829020939093558051888152905173ffffffffffffffffffffffffffffffffffffffff8a16937fab8530f87dc9b59234c4623bf917212bb2536d647574c8e7e5da92c2ede0c9f8928290030190a360408051868152905173ffffffffffffffffffffffffffffffffffffffff8816916000917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9181900360200190a350600195945050505050565b60015474010000000000000000000000000000000000000000900460ff161561232057604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b336000908152600c602052604090205460ff16612388576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260218152602001806158a06021913960400191505060405180910390fd5b3361239281613f6a565b156123e8576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b60006123f3336141da565b90506000831161244e576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260298152602001806156a06029913960400191505060405180910390fd5b828110156124a7576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602681526020018061587a6026913960400191505060405180910390fd5b600b546124b49084614163565b600b556124c5336121cf8386614163565b60408051848152905133917fcc16f5dbb4873280815c1ee09dbd06736cffcc184412cf7a71a0fdb75d397ca5919081900360200190a260408051848152905160009133917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9181900360200190a3505050565b60125460ff1660021461254a57600080fd5b6125566005838361554b565b5060005b83811015612698576003600086868481811061257257fe5b6020908102929092013573ffffffffffffffffffffffffffffffffffffffff168352508101919091526040016000205460ff166125fa576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252603d8152602001806155ed603d913960400191505060405180910390fd5b61262b85858381811061260957fe5b9050602002013573ffffffffffffffffffffffffffffffffffffffff16614224565b6003600086868481811061263b57fe5b6020908102929092013573ffffffffffffffffffffffffffffffffffffffff1683525081019190915260400160002080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905560010161255a565b506126a230614224565b505030600090815260036020819052604090912080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff009081169091556012805490911690911790555050565b60015460009074010000000000000000000000000000000000000000900460ff161561277c57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b60085473ffffffffffffffffffffffffffffffffffffffff1633146127ec576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260298152602001806157fb6029913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff83166000818152600c6020908152604080832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055600d825291829020859055815185815291517f46980fca912ef9bcdbd36877427b6b90e860769f604e89c0e67720cece530d209281900390910190a250600192915050565b60408051808201909152600181527f3200000000000000000000000000000000000000000000000000000000000000602082015290565b60005473ffffffffffffffffffffffffffffffffffffffff16331461293f57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572604482015290519081900360640190fd5b73ffffffffffffffffffffffffffffffffffffffff81166129ab576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602881526020018061564d6028913960400191505060405180910390fd5b600180547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff83811691909117918290556040519116907fb80482a293ca2e013eda8683c9bd7fc8347cfdaeea5ede58cba46df502c2a60490600090a250565b60015474010000000000000000000000000000000000000000900460ff1615612aaa57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b612ab78585858585614531565b5050505050565b60015474010000000000000000000000000000000000000000900460ff1681565b6000612aea826141da565b92915050565b73ffffffffffffffffffffffffffffffffffffffff1660009081526011602052604090205490565b7fd099cc98ef71107a616c4f0f941f04c322d8e254fe26b3c6668db87aae413de881565b60015473ffffffffffffffffffffffffffffffffffffffff163314612bac576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526022815260200180615a306022913960400191505060405180910390fd5b600180547fffffffffffffffffffffff00ffffffffffffffffffffffffffffffffffffffff16740100000000000000000000000000000000000000001790556040517f6985a02210a168e66602d3235cb6db0e70f92b3ba4d376a33c0f3d9434bff62590600090a1565b60015474010000000000000000000000000000000000000000900460ff1615612ca057604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b86612caa81613f6a565b15612d00576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b86612d0a81613f6a565b15612d60576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b612d6f89898989898989614571565b505050505050505050565b73ffffffffffffffffffffffffffffffffffffffff166000908152600d602052604090205490565b60005473ffffffffffffffffffffffffffffffffffffffff1690565b6005805460408051602060026001851615610100027fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190941693909304601f810184900484028201840190925281815292918301828280156112cb5780601f106112a0576101008083540402835291602001916112cb565b60015473ffffffffffffffffffffffffffffffffffffffff1681565b60015474010000000000000000000000000000000000000000900460ff1615612edd57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b612ab78585858585614692565b7f7c7c6cdb67a18743f49ec6fa9b35f50d52ed05cbed4cc592e13b44501c1a226781565b60015460009074010000000000000000000000000000000000000000900460ff1615612f9b57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b61136b338484614956565b60015460009074010000000000000000000000000000000000000000900460ff161561303357604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b3361303d81613f6a565b15613093576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b8361309d81613f6a565b156130f3576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b6130fe338686613f98565b506001949350505050565b60005473ffffffffffffffffffffffffffffffffffffffff16331461318f57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572604482015290519081900360640190fd5b73ffffffffffffffffffffffffffffffffffffffff81166131fb576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602f8152602001806158c1602f913960400191505060405180910390fd5b600880547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff83811691909117918290556040519116907fdb66dfa9c6b8f5226fe9aac7e51897ae8ee94ac31dc70bb6c9900b2574b707e690600090a250565b73ffffffffffffffffffffffffffffffffffffffff166000908152600c602052604090205460ff1690565b60005473ffffffffffffffffffffffffffffffffffffffff16331461332157604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572604482015290519081900360640190fd5b73ffffffffffffffffffffffffffffffffffffffff811661338d576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526032815260200180615ad26032913960400191505060405180910390fd5b600280547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff83811691909117918290556040519116907fc67398012c111ce95ecb7429b933096c977380ee6c421175a71a4a4c6c88c06e90600090a250565b600e5473ffffffffffffffffffffffffffffffffffffffff163314613472576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260248152602001806158f06024913960400191505060405180910390fd5b61349373ffffffffffffffffffffffffffffffffffffffff841683836149b2565b505050565b60015474010000000000000000000000000000000000000000900460ff161561352257604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b613493838383614a3f565b60025473ffffffffffffffffffffffffffffffffffffffff1681565b60015474010000000000000000000000000000000000000000900460ff16156135d357604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b866135dd81613f6a565b15613633576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b8661363d81613f6a565b15613693576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b612d6f89898989898989614b49565b60015474010000000000000000000000000000000000000000900460ff161561372c57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b61373b87878787878787614be7565b50505050505050565b60085474010000000000000000000000000000000000000000900460ff168015613771575060125460ff16155b61377a57600080fd5b6137866004838361554b565b506137fb82828080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152505060408051808201909152600181527f320000000000000000000000000000000000000000000000000000000000000060208201529150614c299050565b600f555050601280547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055565b7f158b0a9edf7a828aad02f63cd515c68ef2f50ba807396f6d12842833a159742981565b73ffffffffffffffffffffffffffffffffffffffff9182166000908152600a6020908152604080832093909416825291909152205490565b60015474010000000000000000000000000000000000000000900460ff161561391357604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b8861391d81613f6a565b15613973576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b8861397d81613f6a565b156139d3576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b6139e48b8b8b8b8b8b8b8b8b614c3f565b5050505050505050505050565b6007805460408051602060026001851615610100027fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190941693909304601f810184900484028201840190925281815292918301828280156112cb5780601f106112a0576101008083540402835291602001916112cb565b73ffffffffffffffffffffffffffffffffffffffff919091166000908152601060209081526040808320938352929052205460ff1690565b60015474010000000000000000000000000000000000000000900460ff1615613b2c57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015290519081900360640190fd5b88613b3681613f6a565b15613b8c576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b88613b9681613f6a565b15613bec576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b046025913960400191505060405180910390fd5b6139e48b8b8b8b8b8b8b8b8b614c83565b60005473ffffffffffffffffffffffffffffffffffffffff163314613c8357604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e6572604482015290519081900360640190fd5b73ffffffffffffffffffffffffffffffffffffffff8116613cef576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260268152602001806156ec6026913960400191505060405180910390fd5b6000546040805173ffffffffffffffffffffffffffffffffffffffff9283168152918316602083015280517f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09281900390910190a1613d4d8161422f565b50565b60025473ffffffffffffffffffffffffffffffffffffffff163314613dc0576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602c815260200180615824602c913960400191505060405180910390fd5b613dc981614224565b60405173ffffffffffffffffffffffffffffffffffffffff8216907fffa4e6181777692565cf28528fc88fd1516ea86b56da075235fa575af6a4b85590600090a250565b6000612aea82613f6a565b73ffffffffffffffffffffffffffffffffffffffff8316613e84576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260248152602001806159de6024913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8216613ef0576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260228152602001806157126022913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8084166000818152600a6020908152604080832094871680845294825291829020859055815185815291517f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b9259281900390910190a3505050565b613d4d816000614cc7565b73ffffffffffffffffffffffffffffffffffffffff1660009081526009602052604090205460ff1c60011490565b73ffffffffffffffffffffffffffffffffffffffff8316614004576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260258152602001806159b96025913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8216614070576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602381526020018061562a6023913960400191505060405180910390fd5b614079836141da565b8111156140d1576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260268152602001806157d56026913960400191505060405180910390fd5b6140e8836121cf836140e2876141da565b90614163565b6140f9826121cf836121c9866141da565b8173ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef836040518082815260200191505060405180910390a3505050565b6000828211156141d457604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601e60248201527f536166654d6174683a207375627472616374696f6e206f766572666c6f770000604482015290519081900360640190fd5b50900390565b73ffffffffffffffffffffffffffffffffffffffff166000908152600960205260409020547f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1690565b613d4d816001614cc7565b600080547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b6004805460408051602060026001851615610100027fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190941693909304601f8101849004840282018401909252818152600093611d4993919290918301828280156143235780601f106142f857610100808354040283529160200191614323565b820191906000526020600020905b81548152906001019060200180831161430657829003601f168201915b50505050506040518060400160405280600181526020017f3200000000000000000000000000000000000000000000000000000000000000815250614366614d50565b614d54565b73ffffffffffffffffffffffffffffffffffffffff8084166000908152600a602090815260408083209386168352929052205461349390849084906143b090856143b5565b613e18565b60008282018381101561442957604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601b60248201527f536166654d6174683a206164646974696f6e206f766572666c6f770000000000604482015290519081900360640190fd5b9392505050565b7f7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8111156144a9576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602a815260200180615850602a913960400191505060405180910390fd5b6144b282613f6a565b15614508576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825260258152602001806157876025913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff909116600090815260096020526040902055565b612ab78585848487604051602001808481526020018381526020018260ff1660f81b81526001019350505050604051602081830303815290604052614a3f565b73ffffffffffffffffffffffffffffffffffffffff861633146145df576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602581526020018061596a6025913960400191505060405180910390fd5b6145eb87838686614dc8565b604080517fd099cc98ef71107a616c4f0f941f04c322d8e254fe26b3c6668db87aae413de860208083019190915273ffffffffffffffffffffffffffffffffffffffff808b1683850152891660608301526080820188905260a0820187905260c0820186905260e080830186905283518084039091018152610100909201909252805191012061467d90889083614e88565b6146878783615006565b61373b878787613f98565b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8214806146c05750428210155b61472b57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601e60248201527f46696174546f6b656e56323a207065726d697420697320657870697265640000604482015290519081900360640190fd5b60006147d3614738614276565b73ffffffffffffffffffffffffffffffffffffffff80891660008181526011602090815260409182902080546001810190915582517f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c98184015280840194909452938b166060840152608083018a905260a083019390935260c08083018990528151808403909101815260e09092019052805191012061508b565b905073__$5d078a3191330d6010c1d1b31b3096733e$__636ccea6528783856040518463ffffffff1660e01b8152600401808473ffffffffffffffffffffffffffffffffffffffff16815260200183815260200180602001828103825283818151815260200191508051906020019080838360005b83811015614860578181015183820152602001614848565b50505050905090810190601f16801561488d5780820380516001836020036101000a031916815260200191505b5094505050505060206040518083038186803b1580156148ac57600080fd5b505af41580156148c0573d6000803e3d6000fd5b505050506040513d60208110156148d657600080fd5b505161494357604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601a60248201527f454950323631323a20696e76616c6964207369676e6174757265000000000000604482015290519081900360640190fd5b61494e868686613e18565b505050505050565b61349383836143b084604051806060016040528060258152602001615b4e6025913973ffffffffffffffffffffffffffffffffffffffff808a166000908152600a60209081526040808320938c168352929052205491906150c5565b6040805173ffffffffffffffffffffffffffffffffffffffff8416602482015260448082018490528251808303909101815260649091019091526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb00000000000000000000000000000000000000000000000000000000179052613493908490615176565b614a49838361524e565b614ac3837f158b0a9edf7a828aad02f63cd515c68ef2f50ba807396f6d12842833a159742960001b8585604051602001808481526020018373ffffffffffffffffffffffffffffffffffffffff16815260200182815260200193505050506040516020818303038152906040528051906020012083614e88565b73ffffffffffffffffffffffffffffffffffffffff8316600081815260106020908152604080832086845290915280822080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055518492917f1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d8191a3505050565b614b5587838686614dc8565b604080517f7c7c6cdb67a18743f49ec6fa9b35f50d52ed05cbed4cc592e13b44501c1a226760208083019190915273ffffffffffffffffffffffffffffffffffffffff808b1683850152891660608301526080820188905260a0820187905260c0820186905260e080830186905283518084039091018152610100909201909252805191012061467d90889083614e88565b61373b87878787868689604051602001808481526020018381526020018260ff1660f81b81526001019350505050604051602081830303815290604052614692565b600046614c37848483614d54565b949350505050565b612d6f89898989898988888b604051602001808481526020018381526020018260ff1660f81b81526001019350505050604051602081830303815290604052614b49565b612d6f89898989898988888b604051602001808481526020018381526020018260ff1660f81b81526001019350505050604051602081830303815290604052614571565b80614cda57614cd5826141da565b614d23565b73ffffffffffffffffffffffffffffffffffffffff82166000908152600960205260409020547f8000000000000000000000000000000000000000000000000000000000000000175b73ffffffffffffffffffffffffffffffffffffffff90921660009081526009602052604090209190915550565b4690565b8251602093840120825192840192909220604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f8187015280820194909452606084019190915260808301919091523060a0808401919091528151808403909101815260c09092019052805191012090565b814211614e20576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602b815260200180615675602b913960400191505060405180910390fd5b804210614e78576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401808060200182810382526025815260200180615b296025913960400191505060405180910390fd5b614e82848461524e565b50505050565b73__$5d078a3191330d6010c1d1b31b3096733e$__636ccea65284614eb4614eae614276565b8661508b565b846040518463ffffffff1660e01b8152600401808473ffffffffffffffffffffffffffffffffffffffff16815260200183815260200180602001828103825283818151815260200191508051906020019080838360005b83811015614f23578181015183820152602001614f0b565b50505050905090810190601f168015614f505780820380516001836020036101000a031916815260200191505b5094505050505060206040518083038186803b158015614f6f57600080fd5b505af4158015614f83573d6000803e3d6000fd5b505050506040513d6020811015614f9957600080fd5b505161349357604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601e60248201527f46696174546f6b656e56323a20696e76616c6964207369676e61747572650000604482015290519081900360640190fd5b73ffffffffffffffffffffffffffffffffffffffff8216600081815260106020908152604080832085845290915280822080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055518392917f98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a591a35050565b6040517f19010000000000000000000000000000000000000000000000000000000000008152600281019290925260228201526042902090565b6000818484111561516e576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004018080602001828103825283818151815260200191508051906020019080838360005b8381101561513357818101518382015260200161511b565b50505050905090810190601f1680156151605780820380516001836020036101000a031916815260200191505b509250505060405180910390fd5b505050900390565b60606151d8826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166152dc9092919063ffffffff16565b805190915015613493578080602001905160208110156151f757600080fd5b5051613493576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602a815260200180615a52602a913960400191505060405180910390fd5b73ffffffffffffffffffffffffffffffffffffffff8216600090815260106020908152604080832084845290915290205460ff16156152d8576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040180806020018281038252602e815260200180615aa4602e913960400191505060405180910390fd5b5050565b6060614c378484600085856152f085615447565b61535b57604080517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e7472616374000000604482015290519081900360640190fd5b600060608673ffffffffffffffffffffffffffffffffffffffff1685876040518082805190602001908083835b602083106153c557805182527fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe09092019160209182019101615388565b6001836020036101000a03801982511681845116808217855250505050505090500191505060006040518083038185875af1925050503d8060008114615427576040519150601f19603f3d011682016040523d82523d6000602084013e61542c565b606091505b509150915061543c82828661544d565b979650505050505050565b3b151590565b6060831561545c575081614429565b82511561546c5782518084602001fd5b6040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181815284516024840152845185939192839260440191908501908083836000831561513357818101518382015260200161511b565b828054600181600116156101000203166002900490600052602060002090601f016020900481019282601f1061550e57805160ff191683800117855561553b565b8280016001018555821561553b579182015b8281111561553b578251825591602001919060010190615520565b506155479291506155d7565b5090565b828054600181600116156101000203166002900490600052602060002090601f016020900481019282601f106155aa578280017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0082351617855561553b565b8280016001018555821561553b579182015b8281111561553b5782358255916020019190600101906155bc565b5b8082111561554757600081556001016155d856fe46696174546f6b656e56325f323a20426c61636b6c697374696e672070726576696f75736c7920756e626c61636b6c6973746564206163636f756e742145524332303a207472616e7366657220746f20746865207a65726f20616464726573735061757361626c653a206e65772070617573657220697320746865207a65726f206164647265737346696174546f6b656e56323a20617574686f72697a6174696f6e206973206e6f74207965742076616c696446696174546f6b656e3a206275726e20616d6f756e74206e6f742067726561746572207468616e203046696174546f6b656e3a206d696e7420746f20746865207a65726f20616464726573734f776e61626c653a206e6577206f776e657220697320746865207a65726f206164647265737345524332303a20617070726f766520746f20746865207a65726f206164647265737346696174546f6b656e3a206e65772070617573657220697320746865207a65726f2061646472657373526573637561626c653a206e6577207265736375657220697320746865207a65726f206164647265737346696174546f6b656e56325f323a204163636f756e7420697320626c61636b6c697374656446696174546f6b656e3a206d696e7420616d6f756e74206e6f742067726561746572207468616e203045524332303a207472616e7366657220616d6f756e7420657863656564732062616c616e636546696174546f6b656e3a2063616c6c6572206973206e6f7420746865206d61737465724d696e746572426c61636b6c69737461626c653a2063616c6c6572206973206e6f742074686520626c61636b6c697374657246696174546f6b656e56325f323a2042616c616e636520657863656564732028325e323535202d20312946696174546f6b656e3a206275726e20616d6f756e7420657863656564732062616c616e636546696174546f6b656e3a2063616c6c6572206973206e6f742061206d696e74657246696174546f6b656e3a206e6577206d61737465724d696e74657220697320746865207a65726f2061646472657373526573637561626c653a2063616c6c6572206973206e6f7420746865207265736375657245524332303a207472616e7366657220616d6f756e74206578636565647320616c6c6f77616e636546696174546f6b656e3a206e657720626c61636b6c697374657220697320746865207a65726f206164647265737346696174546f6b656e56323a2063616c6c6572206d7573742062652074686520706179656546696174546f6b656e3a20636f6e747261637420697320616c726561647920696e697469616c697a656445524332303a207472616e736665722066726f6d20746865207a65726f206164647265737345524332303a20617070726f76652066726f6d20746865207a65726f206164647265737346696174546f6b656e3a206d696e7420616d6f756e742065786365656473206d696e746572416c6c6f77616e63655061757361626c653a2063616c6c6572206973206e6f7420746865207061757365725361666545524332303a204552433230206f7065726174696f6e20646964206e6f74207375636365656446696174546f6b656e3a206e6577206f776e657220697320746865207a65726f206164647265737346696174546f6b656e56323a20617574686f72697a6174696f6e2069732075736564206f722063616e63656c6564426c61636b6c69737461626c653a206e657720626c61636b6c697374657220697320746865207a65726f2061646472657373426c61636b6c69737461626c653a206163636f756e7420697320626c61636b6c697374656446696174546f6b656e56323a20617574686f72697a6174696f6e206973206578706972656445524332303a2064656372656173656420616c6c6f77616e63652062656c6f77207a65726fa164736f6c634300060c000a"

	// FiatTokenV2_2SignatureCheckerPlaceholder is the link placeholder in FiatTokenV2_2ByteCodeHex to replace with a deployed SignatureCheckerByteCodeHex address (no 0x).
	FiatTokenV2_2SignatureCheckerPlaceholder = "__$5d078a3191330d6010c1d1b31b3096733e$__"

	// ERC2309TokenMockByteCodeHex is standards/erc2309/solidity/mocks/ERC2309TokenMock.sol (OpenZeppelin v5.7.0 ERC721Consecutive; the constructor batch-mints
	// receivers[i] amounts[i] tokens from offset, then anyone may mint(to, id) or burn(id)), constructor(name, symbol, offset, receivers, amounts); solc 0.8.35, 200 runs, no metadata.
	ERC2309TokenMockByteCodeHex = "0x60a060405234801561000f575f5ffd5b50604051611b1b380380611b1b83398101604081905261002e9161059f565b84845f61003b8382610763565b5060016100488282610763565b5050506001600160601b0383166080525f5b82518110156100ae576100a583828151811061007857610078610821565b602002602001015183838151811061009257610092610821565b60200260200101516100b960201b60201c565b5060010161005a565b50505050505061089a565b5f806100c3610207565b90506001600160601b038316156101fe57303b156100f4576040516329cfc83160e11b815260040160405180910390fd5b6001600160a01b03841661012257604051633250574960e11b81525f60048201526024015b60405180910390fd5b6113886001600160601b038416811015610161576040516308f58e5760e41b81526001600160601b038516600482015260248101829052604401610119565b5f600161016e8685610849565b6101789190610868565b905061018660068288610238565b50506001600160a01b0386165f90815260036020526040902080546001600160601b0387160190556040516001600160601b0382811682526001600160a01b038816915f918616907fdeaa91b6123d068f5821d0fb0678463d1a8a6079fe8af5de3ce5e896dcf9133d9060200160405180910390a450505b90505b92915050565b5f80806102146006610252565b50915091508161022657608051610231565b610231816001610849565b9250505090565b5f806102458585856102c8565b915091505b935093915050565b80545f9081908190808203610270575f5f5f935093509350506102c1565b5f61028d86610280600185610887565b5f91825260209091200190565b54600195506001600160601b03811694506c0100000000000000000000000090046001600160a01b031692506102c1915050565b9193909250565b82545f90819080156103de575f6102e487610280600185610887565b80549091506001600160601b03808216916c0100000000000000000000000090046001600160a01b031690881682111561033157604051632520601d60e01b815260040160405180910390fd5b876001600160601b0316826001600160601b0316036103765782546001600160601b03166c010000000000000000000000006001600160a01b038916021783556103d0565b604080518082019091526001600160601b03808a1682526001600160a01b03808a1660208085019182528d54600181018f555f8f815291909120945191519092166c01000000000000000000000000029216919091179101555b945085935061024a92505050565b5050604080518082019091526001600160601b0380851682526001600160a01b0380851660208085019182528854600181018a555f8a8152918220955192519093166c0100000000000000000000000002919093161792019190915590508161024a565b634e487b7160e01b5f52604160045260245ffd5b604051601f8201601f191681016001600160401b038111828210171561047e5761047e610442565b604052919050565b5f82601f830112610495575f5ffd5b81516001600160401b038111156104ae576104ae610442565b6104c1601f8201601f1916602001610456565b8181528460208386010111156104d5575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b80516001600160601b0381168114610507575f5ffd5b919050565b5f6001600160401b0382111561052457610524610442565b5060051b60200190565b5f82601f83011261053d575f5ffd5b815161055061054b8261050c565b610456565b8082825260208201915060208360051b860101925085831115610571575f5ffd5b602085015b8381101561059557610587816104f1565b835260209283019201610576565b5095945050505050565b5f5f5f5f5f60a086880312156105b3575f5ffd5b85516001600160401b038111156105c8575f5ffd5b6105d488828901610486565b602088015190965090506001600160401b038111156105f1575f5ffd5b6105fd88828901610486565b94505061060c604087016104f1565b60608701519093506001600160401b03811115610627575f5ffd5b8601601f81018813610637575f5ffd5b805161064561054b8261050c565b8082825260208201915060208360051b85010192508a831115610666575f5ffd5b6020840193505b8284101561069c5783516001600160a01b038116811461068b575f5ffd5b82526020938401939091019061066d565b60808a0151909550925050506001600160401b038111156106bb575f5ffd5b6106c78882890161052e565b9150509295509295909350565b600181811c908216806106e857607f821691505b60208210810361070657634e487b7160e01b5f52602260045260245ffd5b50919050565b601f82111561075e578282111561075e57805f5260205f20601f840160051c602085101561073757505f5b90810190601f840160051c035f5b8181101561075a575f83820155600101610745565b5050505b505050565b81516001600160401b0381111561077c5761077c610442565b6107908161078a84546106d4565b8461070c565b6020601f8211600181146107c2575f83156107ab5750848201515b5f19600385901b1c1916600184901b17845561081a565b5f84815260208120601f198516915b828110156107f157878501518255602094850194600190920191016107d1565b508482101561080e57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b6001600160601b03818116838216019081111561020157610201610835565b6001600160601b03828116828216039081111561020157610201610835565b8181038181111561020157610201610835565b6080516112626108b95f395f81816109850152610bfc01526112625ff3fe608060405234801561000f575f5ffd5b50600436106100f0575f3560e01c806342966c6811610093578063a22cb46511610063578063a22cb465146101f9578063b88d4fde1461020c578063c87b56dd1461021f578063e985e9c514610232575f5ffd5b806342966c68146101aa5780636352211e146101bd57806370a08231146101d057806395d89b41146101f1575f5ffd5b8063095ea7b3116100ce578063095ea7b31461015c57806323b872dd1461017157806340c10f191461018457806342842e0e14610197575f5ffd5b806301ffc9a7146100f457806306fdde031461011c578063081812fc14610131575b5f5ffd5b610107610102366004610eec565b610245565b60405190151581526020015b60405180910390f35b610124610296565b6040516101139190610f35565b61014461013f366004610f47565b610325565b6040516001600160a01b039091168152602001610113565b61016f61016a366004610f79565b61034c565b005b61016f61017f366004610fa1565b61035b565b61016f610192366004610f79565b6103e9565b61016f6101a5366004610fa1565b6103f3565b61016f6101b8366004610f47565b610412565b6101446101cb366004610f47565b61041e565b6101e36101de366004610fdb565b610428565b604051908152602001610113565b61012461046d565b61016f610207366004610ff4565b61047c565b61016f61021a366004611041565b610487565b61012461022d366004610f47565b61049f565b61010761024036600461111e565b610510565b5f6001600160e01b031982166380ac58cd60e01b148061027557506001600160e01b03198216635b5e139f60e01b145b8061029057506301ffc9a760e01b6001600160e01b03198316145b92915050565b60605f80546102a49061114f565b80601f01602080910402602001604051908101604052809291908181526020018280546102d09061114f565b801561031b5780601f106102f25761010080835404028352916020019161031b565b820191905f5260205f20905b8154815290600101906020018083116102fe57829003601f168201915b5050505050905090565b5f61032f8261053d565b505f828152600460205260409020546001600160a01b0316610290565b610357828233610574565b5050565b6001600160a01b03821661038957604051633250574960e11b81525f60048201526024015b60405180910390fd5b5f610395838333610581565b9050836001600160a01b0316816001600160a01b0316146103e3576040516364283d7b60e01b81526001600160a01b0380861660048301526024820184905282166044820152606401610380565b50505050565b610357828261063a565b61040d83838360405180602001604052805f815250610487565b505050565b61041b8161069b565b50565b5f6102908261053d565b5f6001600160a01b038216610452576040516322718ad960e21b81525f6004820152602401610380565b506001600160a01b03165f9081526003602052604090205490565b6060600180546102a49061114f565b6103573383836106d3565b61049284848461035b565b6103e3338585858561079a565b60606104aa8261053d565b505f6104c060408051602081019091525f815290565b90505f8151116104de5760405180602001604052805f815250610509565b806104e8846108c2565b6040516020016104f992919061119e565b6040516020818303038152906040525b9392505050565b6001600160a01b039182165f90815260056020908152604080832093909416825291909152205460ff1690565b5f5f61054883610952565b90506001600160a01b03811661029057604051637e27328960e01b815260048101849052602401610380565b61040d83838360016109f2565b5f5f61058e858585610af6565b90506001600160a01b0381161580156105a65750303b155b156105c4576040516356c4a82960e11b815260040160405180910390fd5b6001600160a01b0385161580156105ea57506105de610be3565b6001600160601b031684105b801561060e5750600884901c5f90815260076020526040902054600160ff86161b16155b1561063257600884901c5f9081526007602052604090208054600160ff87161b1790555b949350505050565b6001600160a01b03821661066357604051633250574960e11b81525f6004820152602401610380565b5f61066f83835f610581565b90506001600160a01b0381161561040d576040516339e3563760e11b81525f6004820152602401610380565b5f6106a75f835f610581565b90506001600160a01b03811661035757604051637e27328960e01b815260048101839052602401610380565b6001600160a01b0383166106fc5760405163a9fbf51f60e01b81525f6004820152602401610380565b6001600160a01b03821661072e57604051630b61174360e31b81526001600160a01b0383166004820152602401610380565b6001600160a01b038381165f81815260056020908152604080832094871680845294825291829020805460ff191686151590811790915591519182527f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31910160405180910390a3505050565b6001600160a01b0383163b156108bb57604051630a85bd0160e11b81526001600160a01b0384169063150b7a02906107dc9088908890879087906004016111b2565b6020604051808303815f875af1925050508015610816575060408051601f3d908101601f19168201909252610813918101906111ee565b60015b61087d573d808015610843576040519150601f19603f3d011682016040523d82523d5f602084013e610848565b606091505b5080515f0361087557604051633250574960e11b81526001600160a01b0385166004820152602401610380565b805160208201fd5b6001600160e01b03198116630a85bd0160e11b146108b957604051633250574960e11b81526001600160a01b0385166004820152602401610380565b505b5050505050565b60605f6108ce83610c32565b60010190505f8167ffffffffffffffff8111156108ed576108ed61102d565b6040519080825280601f01601f191660200182016040528015610917576020820181803683370190505b5090508181016020015b5f19016f181899199a1a9b1b9c1cb0b131b232b360811b600a86061a8153600a850494508461092157509392505050565b5f818152600260205260408120546001600160a01b03168015158061097d57506001600160601b0383115b806109b057507f00000000000000000000000000000000000000000000000000000000000000006001600160601b031683105b156109bb5792915050565b600883901c5f90815260076020526040902054600160ff85161b166109ea576109e5600684610d09565b610509565b5f9392505050565b8080610a0657506001600160a01b03821615155b15610ac7575f610a158461053d565b90506001600160a01b03831615801590610a415750826001600160a01b0316816001600160a01b031614155b8015610a545750610a528184610510565b155b15610a7d5760405163a9fbf51f60e01b81526001600160a01b0384166004820152602401610380565b8115610ac55783856001600160a01b0316826001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92560405160405180910390a45b505b50505f90815260046020526040902080546001600160a01b0319166001600160a01b0392909216919091179055565b5f5f610b0184610952565b90506001600160a01b03831615610b1d57610b1d818486610d4e565b6001600160a01b03811615610b5757610b385f855f5f6109f2565b6001600160a01b0381165f90815260036020526040902080545f190190555b6001600160a01b03851615610b85576001600160a01b0385165f908152600360205260409020805460010190555b5f8481526002602052604080822080546001600160a01b0319166001600160a01b0389811691821790925591518793918516917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef91a4949350505050565b5f5f5f610bf06006610db2565b509150915081610c20577f0000000000000000000000000000000000000000000000000000000000000000610c2b565b610c2b81600161121d565b9250505090565b5f8072184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b8310610c705772184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b830492506040015b6d04ee2d6d415b85acef81000000008310610c9c576d04ee2d6d415b85acef8100000000830492506020015b662386f26fc100008310610cba57662386f26fc10000830492506010015b6305f5e1008310610cd2576305f5e100830492506008015b6127108310610ce657612710830492506004015b60648310610cf8576064830492506002015b600a83106102905760010192915050565b81545f9081610d1a85858385610e1f565b9050818114610d43575f85815260209020810154600160601b90046001600160a01b0316610d45565b5f5b95945050505050565b610d59838383610e76565b61040d576001600160a01b038316610d8757604051637e27328960e01b815260048101829052602401610380565b60405163177e802f60e01b81526001600160a01b038316600482015260248101829052604401610380565b80545f9081908190808203610dd0575f5f5f93509350935050610e18565b5f610ded86610de060018561123c565b5f91825260209091200190565b54600195506001600160601b0381169450600160601b90046001600160a01b03169250610e18915050565b9193909250565b5f5b81831015610e6e575f8581526020902083831660028585180401908101546001600160601b0386811691161015610e6457610e5d81600161124f565b9350610e68565b8092505b50610e21565b509392505050565b5f6001600160a01b038316158015906106325750826001600160a01b0316846001600160a01b03161480610eaf5750610eaf8484610510565b806106325750505f908152600460205260409020546001600160a01b03908116911614919050565b6001600160e01b03198116811461041b575f5ffd5b5f60208284031215610efc575f5ffd5b813561050981610ed7565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f6105096020830184610f07565b5f60208284031215610f57575f5ffd5b5035919050565b80356001600160a01b0381168114610f74575f5ffd5b919050565b5f5f60408385031215610f8a575f5ffd5b610f9383610f5e565b946020939093013593505050565b5f5f5f60608486031215610fb3575f5ffd5b610fbc84610f5e565b9250610fca60208501610f5e565b929592945050506040919091013590565b5f60208284031215610feb575f5ffd5b61050982610f5e565b5f5f60408385031215611005575f5ffd5b61100e83610f5e565b915060208301358015158114611022575f5ffd5b809150509250929050565b634e487b7160e01b5f52604160045260245ffd5b5f5f5f5f60808587031215611054575f5ffd5b61105d85610f5e565b935061106b60208601610f5e565b925060408501359150606085013567ffffffffffffffff81111561108d575f5ffd5b8501601f8101871361109d575f5ffd5b803567ffffffffffffffff8111156110b7576110b761102d565b604051601f8201601f19908116603f0116810167ffffffffffffffff811182821017156110e6576110e661102d565b6040528181528282016020018910156110fd575f5ffd5b816020840160208301375f6020838301015280935050505092959194509250565b5f5f6040838503121561112f575f5ffd5b61113883610f5e565b915061114660208401610f5e565b90509250929050565b600181811c9082168061116357607f821691505b60208210810361118157634e487b7160e01b5f52602260045260245ffd5b50919050565b5f81518060208401855e5f93019283525090919050565b5f6106326111ac8386611187565b84611187565b6001600160a01b03858116825284166020820152604081018390526080606082018190525f906111e490830184610f07565b9695505050505050565b5f602082840312156111fe575f5ffd5b815161050981610ed7565b634e487b7160e01b5f52601160045260245ffd5b6001600160601b03818116838216019081111561029057610290611209565b8181038181111561029057610290611209565b808201808211156102905761029061120956"

	// ERC5313OwnableMockByteCodeHex is standards/erc5313/solidity/mocks/ERC5313OwnableMock.sol (OpenZeppelin v5.7.0 Ownable declared as IERC5313), constructor(initialOwner); solc 0.8.35, 200 runs, no metadata.
	ERC5313OwnableMockByteCodeHex = "0x6080604052348015600e575f5ffd5b50604051610267380380610267833981016040819052602b9160b4565b806001600160a01b038116605857604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b605f816065565b505060df565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f6020828403121560c3575f5ffd5b81516001600160a01b038116811460d8575f5ffd5b9392505050565b61017b806100ec5f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c8063715018a6146100435780638da5cb5b1461004d578063f2fde38b1461006b575b5f5ffd5b61004b61007e565b005b5f54604080516001600160a01b039092168252519081900360200190f35b61004b61007936600461014e565b610091565b6100866100d3565b61008f5f6100ff565b565b6100996100d3565b6001600160a01b0381166100c757604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b6100d0816100ff565b50565b5f546001600160a01b0316331461008f5760405163118cdaa760e01b81523360048201526024016100be565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f6020828403121561015e575f5ffd5b81356001600160a01b0381168114610174575f5ffd5b939250505056"

	// ERC173OwnableMockByteCodeHex is standards/erc173/solidity/mocks/ERC173OwnableMock.sol (OpenZeppelin v5.7.0 Ownable with an ERC-165 id and transferOwnership(address(0)) renouncing), constructor(initialOwner); solc 0.8.35, 200 runs, no metadata.
	ERC173OwnableMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506040516102ca3803806102ca833981016040819052602b9160b4565b806001600160a01b038116605857604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b605f816065565b505060df565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f6020828403121560c3575f5ffd5b81516001600160a01b038116811460d8575f5ffd5b9392505050565b6101de806100ec5f395ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c806301ffc9a71461004e578063715018a6146100765780638da5cb5b14610080578063f2fde38b1461009a575b5f5ffd5b61006161005c36600461018a565b6100ad565b60405190151581526020015b60405180910390f35b61007e6100e3565b005b5f546040516001600160a01b03909116815260200161006d565b61007e6100a83660046101b8565b6100f6565b5f6001600160e01b031982166307f5828d60e41b14806100dd57506301ffc9a760e01b6001600160e01b03198316145b92915050565b6100eb61010a565b6100f45f61013b565b565b6100fe61010a565b6101078161013b565b50565b5f546001600160a01b031633146100f4576040805163118cdaa760e01b815233600482015290519081900360240190fd5b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f6020828403121561019a575f5ffd5b81356001600160e01b0319811681146101b1575f5ffd5b9392505050565b5f602082840312156101c8575f5ffd5b81356001600160a01b03811681146101b1575f5ffd"

	// EIP137RegistryMockByteCodeHex is standards/eip137/solidity/mocks/EIP137RegistryMock.sol (the EIP-137 Appendix A registry in Solidity 0.8), constructor(rootOwner); solc 0.8.35, 200 runs, no metadata.
	EIP137RegistryMockByteCodeHex = "0x6080604052348015600e575f5ffd5b50604051610578380380610578833981016040819052602b916075565b5f8080526020527fad3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb580546001600160a01b0319166001600160a01b039290921691909117905560a0565b5f602082840312156084575f5ffd5b81516001600160a01b03811681146099575f5ffd5b9392505050565b6104cb806100ad5f395ff3fe608060405234801561000f575f5ffd5b506004361061007a575f3560e01c806314ab90381161005857806314ab90381461010357806316a25cbd146101165780631896f70a146101625780635b0fc9c314610175575f5ffd5b80630178b8bf1461007e57806302571be3146100c657806306ab5923146100ee575b5f5ffd5b6100a961008c366004610403565b5f908152602081905260409020600101546001600160a01b031690565b6040516001600160a01b0390911681526020015b60405180910390f35b6100a96100d4366004610403565b5f908152602081905260409020546001600160a01b031690565b6101016100fc366004610435565b610188565b005b610101610111366004610467565b610242565b610149610124366004610403565b5f90815260208190526040902060010154600160a01b900467ffffffffffffffff1690565b60405167ffffffffffffffff90911681526020016100bd565b6101016101703660046104a1565b6102e2565b6101016101833660046104a1565b610374565b5f8381526020819052604090205483906001600160a01b031633146101ab575f5ffd5b60408051602080820187905281830186905282518083038401815260608301808552815191909201206001600160a01b0386169091529151859187917fce0457fe73731f824cc272376169235128c118b49d344817417c6d108d155e829181900360800190a35f90815260208190526040902080546001600160a01b0319166001600160a01b039390931692909217909155505050565b5f8281526020819052604090205482906001600160a01b03163314610265575f5ffd5b60405167ffffffffffffffff8316815283907f1d4f9bbfc9cab89d66e1a1562f2233ccbf1308cb4f63de2ead5787adddb8fa689060200160405180910390a2505f91825260208290526040909120600101805467ffffffffffffffff909216600160a01b0267ffffffffffffffff60a01b19909216919091179055565b5f8281526020819052604090205482906001600160a01b03163314610305575f5ffd5b6040516001600160a01b038316815283907f335721b01866dc23fbee8b6b2c7b1e14d6f05c28cd35a2c934239f94095602a09060200160405180910390a2505f9182526020829052604090912060010180546001600160a01b0319166001600160a01b03909216919091179055565b5f8281526020819052604090205482906001600160a01b03163314610397575f5ffd5b6040516001600160a01b038316815283907fd4735d920b0f87494915f556dd9b54c8f309026070caea5c737245152564d2669060200160405180910390a2505f9182526020829052604090912080546001600160a01b0319166001600160a01b03909216919091179055565b5f60208284031215610413575f5ffd5b5035919050565b80356001600160a01b0381168114610430575f5ffd5b919050565b5f5f5f60608486031215610447575f5ffd5b833592506020840135915061045e6040850161041a565b90509250925092565b5f5f60408385031215610478575f5ffd5b82359150602083013567ffffffffffffffff81168114610496575f5ffd5b809150509250929050565b5f5f604083850312156104b2575f5ffd5b823591506104c26020840161041a565b9050925092905056"

	// EIP137ResolverMockByteCodeHex is standards/eip137/solidity/mocks/EIP137ResolverMock.sol (the EIP-137 Appendix B public resolver in Solidity 0.8), constructor(registry); solc 0.8.35, 200 runs, no metadata.
	EIP137ResolverMockByteCodeHex = "0x6080604052348015600e575f5ffd5b50604051610305380380610305833981016040819052602b91604e565b5f80546001600160a01b0319166001600160a01b03929092169190911790556079565b5f60208284031215605d575f5ffd5b81516001600160a01b03811681146072575f5ffd5b9392505050565b61027f806100865f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c806301ffc9a7146100435780633b3b57de1461006b578063d5fa2b00146100ab575b5f5ffd5b6100566100513660046101da565b6100c0565b60405190151581526020015b60405180910390f35b610093610079366004610208565b5f908152600160205260409020546001600160a01b031690565b6040516001600160a01b039091168152602001610062565b6100be6100b9366004610236565b6100f6565b005b5f631d9dabef60e11b6001600160e01b0319831614806100f057506301ffc9a760e01b6001600160e01b03198316145b92915050565b5f546040516302571be360e01b815260048101849052839133916001600160a01b03909116906302571be390602401602060405180830381865afa158015610140573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101649190610264565b6001600160a01b031614610176575f5ffd5b5f8381526001602090815260409182902080546001600160a01b0319166001600160a01b038616908117909155915191825284917f52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd2910160405180910390a2505050565b5f602082840312156101ea575f5ffd5b81356001600160e01b031981168114610201575f5ffd5b9392505050565b5f60208284031215610218575f5ffd5b5035919050565b6001600160a01b0381168114610233575f5ffd5b50565b5f5f60408385031215610247575f5ffd5b8235915060208301356102598161021f565b809150509250929050565b5f60208284031215610274575f5ffd5b81516102018161021f56"

	// EIP181ReverseRegistrarMockByteCodeHex is standards/eip181/solidity/mocks/EIP181ReverseRegistrarMock.sol (the EIP-181 Appendix 1 ReverseRegistrar in Solidity 0.8), constructor(registry, defaultResolver); solc 0.8.35, 200 runs, no metadata.
	EIP181ReverseRegistrarMockByteCodeHex = "0x6080604052348015600e575f5ffd5b50604051610789380380610789833981016040819052602b916074565b5f80546001600160a01b039384166001600160a01b0319918216179091556001805492909316911617905560a0565b80516001600160a01b0381168114606f575f5ffd5b919050565b5f5f604083850312156084575f5ffd5b608b83605a565b9150609760208401605a565b90509250929050565b6106dc806100ad5f395ff3fe608060405234801561000f575f5ffd5b5060043610610060575f3560e01c80630f5a5466146100645780631e83409a1461008a5780633f15457f1461009d578063828eab0e146100c7578063bffbe61c146100da578063c47f0027146100ed575b5f5ffd5b61007761007236600461056f565b610100565b6040519081526020015b60405180910390f35b6100776100983660046105a6565b6103c8565b5f546100af906001600160a01b031681565b6040516001600160a01b039091168152602001610081565b6001546100af906001600160a01b031681565b6100776100e83660046105a6565b6103d9565b6100776100fb3660046105c8565b610420565b5f5f61010b336104a1565b604080515f5160206106bc5f395f51905f52602082015290810182905290915060600160408051808303601f190181529082905280516020909101205f80546302571be360e01b845260048401839052919450916001600160a01b03909116906302571be390602401602060405180830381865afa15801561018f573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101b39190610636565b90506001600160a01b0384161580159061024857505f54604051630178b8bf60e01b8152600481018590526001600160a01b0390911690630178b8bf90602401602060405180830381865afa15801561020e573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102329190610636565b6001600160a01b0316846001600160a01b031614155b15610333576001600160a01b03811630146102d2575f546040516306ab592360e01b81525f5160206106bc5f395f51905f526004820152602481018490523060448201526001600160a01b03909116906306ab5923906064015f604051808303815f87803b1580156102b8575f5ffd5b505af11580156102ca573d5f5f3e3d5ffd5b505050503090505b5f54604051630c4b7b8560e11b8152600481018590526001600160a01b03868116602483015290911690631896f70a906044015f604051808303815f87803b15801561031c575f5ffd5b505af115801561032e573d5f5f3e3d5ffd5b505050505b846001600160a01b0316816001600160a01b0316146103c0575f546040516306ab592360e01b81525f5160206106bc5f395f51905f526004820152602481018490526001600160a01b038781166044830152909116906306ab5923906064015f604051808303815f87803b1580156103a9575f5ffd5b505af11580156103bb573d5f5f3e3d5ffd5b505050505b505092915050565b5f6103d3825f610100565b92915050565b5f5f5160206106bc5f395f51905f526103f1836104a1565b604080516020810193909352820152606001604051602081830303815290604052805190602001209050919050565b6001545f906104399030906001600160a01b0316610100565b600154604051637737221360e01b81529192506001600160a01b03169063773722139061046e90849087908790600401610651565b5f604051808303815f87803b158015610485575f5ffd5b505af1158015610497573d5f5f3e3d5ffd5b5050505092915050565b604080516028808252606082019092525f916f181899199a1a9b1b9c1cb0b131b232b360811b9183916020820181803683370190505090508360285b801561054757806104ed81610686565b9150849050600f831660108110610506576105066106a7565b1a60f81b83828151811061051c5761051c6106a7565b60200101906001600160f81b03191690815f1a9053506004826001600160a01b0316901c91506104dd565b505080516020909101209392505050565b6001600160a01b038116811461056c575f5ffd5b50565b5f5f60408385031215610580575f5ffd5b823561058b81610558565b9150602083013561059b81610558565b809150509250929050565b5f602082840312156105b6575f5ffd5b81356105c181610558565b9392505050565b5f5f602083850312156105d9575f5ffd5b823567ffffffffffffffff8111156105ef575f5ffd5b8301601f810185136105ff575f5ffd5b803567ffffffffffffffff811115610615575f5ffd5b856020828401011115610626575f5ffd5b6020919091019590945092505050565b5f60208284031215610646575f5ffd5b81516105c181610558565b83815260406020820152816040820152818360608301375f818301606090810191909152601f909201601f1916010192915050565b5f816106a057634e487b7160e01b5f52601160045260245ffd5b505f190190565b634e487b7160e01b5f52603260045260245ffdfe91d1777781884d03a6757a803996e38de2a42967fb37eeaca72729271025a9e2"

	// EIP181DefaultReverseResolverMockByteCodeHex is standards/eip181/solidity/mocks/EIP181DefaultReverseResolverMock.sol (the EIP-181 Appendix 1 DefaultReverseResolver in Solidity 0.8, no supportsInterface), constructor(registry); solc 0.8.35, 200 runs, no metadata.
	EIP181DefaultReverseResolverMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506040516104b63803806104b6833981016040819052602b91604e565b5f80546001600160a01b0319166001600160a01b03929092169190911790556079565b5f60208284031215605d575f5ffd5b81516001600160a01b03811681146072575f5ffd5b9392505050565b610430806100865f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c80633f15457f14610043578063691f3431146100725780637737221314610092575b5f5ffd5b5f54610055906001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b6100856100803660046101e3565b6100a7565b60405161006991906101fa565b6100a56100a036600461022f565b61013e565b005b60016020525f9081526040902080546100bf906102a6565b80601f01602080910402602001604051908101604052809291908181526020018280546100eb906102a6565b80156101365780601f1061010d57610100808354040283529160200191610136565b820191905f5260205f20905b81548152906001019060200180831161011957829003601f168201915b505050505081565b5f546040516302571be360e01b81526004810185905284916001600160a01b0316906302571be390602401602060405180830381865afa158015610184573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101a891906102de565b6001600160a01b0316336001600160a01b0316146101c4575f5ffd5b5f8481526001602052604090206101dc838583610376565b5050505050565b5f602082840312156101f3575f5ffd5b5035919050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f5f5f60408486031215610241575f5ffd5b83359250602084013567ffffffffffffffff81111561025e575f5ffd5b8401601f8101861361026e575f5ffd5b803567ffffffffffffffff811115610284575f5ffd5b866020828401011115610295575f5ffd5b939660209190910195509293505050565b600181811c908216806102ba57607f821691505b6020821081036102d857634e487b7160e01b5f52602260045260245ffd5b50919050565b5f602082840312156102ee575f5ffd5b81516001600160a01b0381168114610304575f5ffd5b9392505050565b634e487b7160e01b5f52604160045260245ffd5b601f821115610371578282111561037157805f5260205f20601f840160051c602085101561034a57505f5b90810190601f840160051c035f5b8181101561036d575f83820155600101610358565b5050505b505050565b67ffffffffffffffff83111561038e5761038e61030b565b6103a28361039c83546102a6565b8361031f565b5f601f8411600181146103d3575f85156103bc5750838201355b5f19600387901b1c1916600186901b1783556101dc565b5f83815260208120601f198716915b8281101561040257868501358255602094850194600190920191016103e2565b508682101561041e575f1960f88860031b161c19848701351681555b505060018560011b018355505050505056"

	// EIP634TextResolverMockByteCodeHex is standards/eip634/solidity/mocks/EIP634TextResolverMock.sol (an IERC634 resolver gated by EIP-137 registry ownership), constructor(registry); solc 0.8.35, 200 runs, no metadata.
	EIP634TextResolverMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506040516105e03803806105e0833981016040819052602b91604e565b5f80546001600160a01b0319166001600160a01b03929092169190911790556079565b5f60208284031215605d575f5ffd5b81516001600160a01b03811681146072575f5ffd5b9392505050565b61055a806100865f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c806301ffc9a71461004357806310f13a8c1461006b57806359d1d43c14610080575b5f5ffd5b61005661005136600461025e565b6100a0565b60405190151581526020015b60405180910390f35b61007e6100793660046102d1565b6100d6565b005b61009361008e36600461034a565b61019d565b6040516100629190610392565b5f631674750f60e21b6001600160e01b0319831614806100d057506301ffc9a760e01b6001600160e01b03198316145b92915050565b5f546040516302571be360e01b815260048101879052869133916001600160a01b03909116906302571be390602401602060405180830381865afa158015610120573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061014491906103c7565b6001600160a01b031614610156575f5ffd5b828260015f8981526020019081526020015f2087876040516101799291906103ed565b9081526020016040518091039020918261019492919061049f565b50505050505050565b606060015f8581526020019081526020015f2083836040516101c09291906103ed565b908152602001604051809103902080546101d990610410565b80601f016020809104026020016040519081016040528092919081815260200182805461020590610410565b80156102505780601f1061022757610100808354040283529160200191610250565b820191905f5260205f20905b81548152906001019060200180831161023357829003601f168201915b505050505090509392505050565b5f6020828403121561026e575f5ffd5b81356001600160e01b031981168114610285575f5ffd5b9392505050565b5f5f83601f84011261029c575f5ffd5b50813567ffffffffffffffff8111156102b3575f5ffd5b6020830191508360208285010111156102ca575f5ffd5b9250929050565b5f5f5f5f5f606086880312156102e5575f5ffd5b85359450602086013567ffffffffffffffff811115610302575f5ffd5b61030e8882890161028c565b909550935050604086013567ffffffffffffffff81111561032d575f5ffd5b6103398882890161028c565b969995985093965092949392505050565b5f5f5f6040848603121561035c575f5ffd5b83359250602084013567ffffffffffffffff811115610379575f5ffd5b6103858682870161028c565b9497909650939450505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f602082840312156103d7575f5ffd5b81516001600160a01b0381168114610285575f5ffd5b818382375f9101908152919050565b634e487b7160e01b5f52604160045260245ffd5b600181811c9082168061042457607f821691505b60208210810361044257634e487b7160e01b5f52602260045260245ffd5b50919050565b601f82111561049a578282111561049a57805f5260205f20601f840160051c602085101561047357505f5b90810190601f840160051c035f5b81811015610496575f83820155600101610481565b5050505b505050565b67ffffffffffffffff8311156104b7576104b76103fc565b6104cb836104c58354610410565b83610448565b5f601f8411600181146104fc575f85156104e55750838201355b5f19600387901b1c1916600186901b178355610553565b5f83815260208120601f198716915b8281101561052b578685013582556020948501946001909201910161050b565b5086821015610547575f1960f88860031b161c19848701351681555b505060018560011b0183555b505050505056"

	// EIP2304AddrResolverMockByteCodeHex is standards/eip2304/solidity/mocks/EIP2304AddrResolverMock.sol (the EIP-2304 example AddrResolver authorised by EIP-137 registry ownership), constructor(registry); solc 0.8.35, 200 runs, no metadata.
	EIP2304AddrResolverMockByteCodeHex = "0x6080604052348015600e575f5ffd5b5060405161084b38038061084b833981016040819052602b91604e565b5f80546001600160a01b0319166001600160a01b03929092169190911790556079565b5f60208284031215605d575f5ffd5b81516001600160a01b03811681146072575f5ffd5b9392505050565b6107c5806100865f395ff3fe608060405234801561000f575f5ffd5b5060043610610055575f3560e01c806301ffc9a7146100595780633b3b57de146100815780638b95dd71146100ac578063d5fa2b00146100c1578063f1cb7e06146100d4575b5f5ffd5b61006c610067366004610432565b6100f4565b60405190151581526020015b60405180910390f35b61009461008f366004610459565b610145565b6040516001600160a01b039091168152602001610078565b6100bf6100ba366004610484565b610174565b005b6100bf6100cf366004610560565b6102a6565b6100e76100e236600461058e565b610367565b60405161007891906105dc565b5f6001600160e01b03198216631d9dabef60e11b148061012457506001600160e01b031982166378e5bf0360e11b145b8061013f57506301ffc9a760e01b6001600160e01b03198316145b92915050565b5f5f61015283603c610367565b905080515f0361016457505f92915050565b61016d81610412565b9392505050565b5f546040516302571be360e01b815260048101859052849133916001600160a01b03909116906302571be390602401602060405180830381865afa1580156101be573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101e291906105ee565b6001600160a01b0316146101f4575f5ffd5b837f65412581168e88a1e60c6459d7f44ae83ad0832e670826c05a4e2476b57af7528484604051610226929190610609565b60405180910390a2603c830361027d57837f52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd261026184610412565b6040516001600160a01b03909116815260200160405180910390a25b5f848152600160209081526040808320868452909152902061029f83826106b7565b5050505050565b5f546040516302571be360e01b815260048101849052839133916001600160a01b03909116906302571be390602401602060405180830381865afa1580156102f0573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061031491906105ee565b6001600160a01b031614610326575f5ffd5b6040516bffffffffffffffffffffffff19606084901b166020820152610362908490603c90603401604051602081830303815290604052610174565b505050565b5f828152600160209081526040808320848452909152902080546060919061038e90610629565b80601f01602080910402602001604051908101604052809291908181526020018280546103ba90610629565b80156104055780601f106103dc57610100808354040283529160200191610405565b820191905f5260205f20905b8154815290600101906020018083116103e857829003601f168201915b5050505050905092915050565b5f8151601414610420575f5ffd5b61042982610772565b60601c92915050565b5f60208284031215610442575f5ffd5b81356001600160e01b03198116811461016d575f5ffd5b5f60208284031215610469575f5ffd5b5035919050565b634e487b7160e01b5f52604160045260245ffd5b5f5f5f60608486031215610496575f5ffd5b8335925060208401359150604084013567ffffffffffffffff8111156104ba575f5ffd5b8401601f810186136104ca575f5ffd5b803567ffffffffffffffff8111156104e4576104e4610470565b604051601f8201601f19908116603f0116810167ffffffffffffffff8111828210171561051357610513610470565b60405281815282820160200188101561052a575f5ffd5b816020840160208301375f602083830101528093505050509250925092565b6001600160a01b038116811461055d575f5ffd5b50565b5f5f60408385031215610571575f5ffd5b82359150602083013561058381610549565b809150509250929050565b5f5f6040838503121561059f575f5ffd5b50508035926020909101359150565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f61016d60208301846105ae565b5f602082840312156105fe575f5ffd5b815161016d81610549565b828152604060208201525f61062160408301846105ae565b949350505050565b600181811c9082168061063d57607f821691505b60208210810361065b57634e487b7160e01b5f52602260045260245ffd5b50919050565b601f821115610362578282111561036257805f5260205f20601f840160051c602085101561068c57505f5b90810190601f840160051c035f5b818110156106af575f8382015560010161069a565b505050505050565b815167ffffffffffffffff8111156106d1576106d1610470565b6106e5816106df8454610629565b84610661565b6020601f821160018114610717575f83156107005750848201515b5f19600385901b1c1916600184901b17845561029f565b5f84815260208120601f198516915b828110156107465787850151825560209485019460019092019101610726565b508482101561076357868401515f19600387901b60f8161c191681555b50505050600190811b01905550565b805160208201516bffffffffffffffffffffffff198116919060148210156107be576bffffffffffffffffffffffff196bffffffffffffffffffffffff198360140360031b1b82161692505b505091905056"

	// EIP1577ContenthashResolverMockByteCodeHex is standards/eip1577/solidity/mocks/EIP1577ContenthashResolverMock.sol (a contenthash resolver gated by EIP-137 registry ownership), constructor(registry); solc 0.8.35, 200 runs, no metadata.
	EIP1577ContenthashResolverMockByteCodeHex = "0x6080604052348015600e575f5ffd5b5060405161050e38038061050e833981016040819052602b91604e565b5f80546001600160a01b0319166001600160a01b03929092169190911790556079565b5f60208284031215605d575f5ffd5b81516001600160a01b03811681146072575f5ffd5b9392505050565b610488806100865f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c806301ffc9a714610043578063304e6ade1461006b578063bc1c58d114610080575b5f5ffd5b610056610051366004610214565b6100a0565b60405190151581526020015b60405180910390f35b61007e610079366004610242565b6100d6565b005b61009361008e3660046102b9565b610175565b60405161006291906102d0565b5f63bc1c58d160e01b6001600160e01b0319831614806100d057506301ffc9a760e01b6001600160e01b03198316145b92915050565b5f546040516302571be360e01b815260048101859052849133916001600160a01b03909116906302571be390602401602060405180830381865afa158015610120573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101449190610305565b6001600160a01b031614610156575f5ffd5b5f84815260016020526040902061016e8385836103ce565b5050505050565b5f8181526001602052604090208054606091906101919061033f565b80601f01602080910402602001604051908101604052809291908181526020018280546101bd9061033f565b80156102085780601f106101df57610100808354040283529160200191610208565b820191905f5260205f20905b8154815290600101906020018083116101eb57829003601f168201915b50505050509050919050565b5f60208284031215610224575f5ffd5b81356001600160e01b03198116811461023b575f5ffd5b9392505050565b5f5f5f60408486031215610254575f5ffd5b83359250602084013567ffffffffffffffff811115610271575f5ffd5b8401601f81018613610281575f5ffd5b803567ffffffffffffffff811115610297575f5ffd5b8660208284010111156102a8575f5ffd5b939660209190910195509293505050565b5f602082840312156102c9575f5ffd5b5035919050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f60208284031215610315575f5ffd5b81516001600160a01b038116811461023b575f5ffd5b634e487b7160e01b5f52604160045260245ffd5b600181811c9082168061035357607f821691505b60208210810361037157634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156103c957828211156103c957805f5260205f20601f840160051c60208510156103a257505f5b90810190601f840160051c035f5b818110156103c5575f838201556001016103b0565b5050505b505050565b67ffffffffffffffff8311156103e6576103e661032b565b6103fa836103f4835461033f565b83610377565b5f601f84116001811461042b575f85156104145750838201355b5f19600387901b1c1916600186901b17835561016e565b5f83815260208120601f198716915b8281101561045a578685013582556020948501946001909201910161043a565b5086821015610476575f1960f88860031b161c19848701351681555b505060018560011b018355505050505056"

	// EIP205ABIResolverMockByteCodeHex is standards/eip205/solidity/mocks/EIP205ABIResolverMock.sol (an ABI resolver gated by EIP-137 registry ownership), constructor(registry); solc 0.8.35, 200 runs, no metadata.
	EIP205ABIResolverMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506040516105f33803806105f3833981016040819052602b91604e565b5f80546001600160a01b0319166001600160a01b03929092169190911790556079565b5f60208284031215605d575f5ffd5b81516001600160a01b03811681146072575f5ffd5b9392505050565b61056d806100865f395ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c806301ffc9a7146100435780632203ab561461006b578063623195b01461008c575b5f5ffd5b6100566100513660046102c8565b6100a1565b60405190151581526020015b60405180910390f35b61007e6100793660046102f6565b6100d7565b604051610062929190610316565b61009f61009a366004610352565b6101fc565b005b5f631101d5ab60e11b6001600160e01b0319831614806100d157506301ffc9a760e01b6001600160e01b03198316145b92915050565b5f606060015b80158015906100ec5750838111155b156101e1578084161580159061012457505f85815260016020908152604080832084845290915281208054610120906103ce565b9050115b156101d9575f858152600160209081526040808320848452909152902080548291908190610151906103ce565b80601f016020809104026020016040519081016040528092919081815260200182805461017d906103ce565b80156101c85780601f1061019f576101008083540402835291602001916101c8565b820191905f5260205f20905b8154815290600101906020018083116101ab57829003601f168201915b5050505050905092509250506101f5565b60011b6100dd565b505060408051602081019091525f80825291505b9250929050565b5f546040516302571be360e01b815260048101869052859133916001600160a01b03909116906302571be390602401602060405180830381865afa158015610246573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061026a9190610406565b6001600160a01b03161461027c575f5ffd5b8315801590610295575061029160018561042c565b8416155b61029d575f5ffd5b5f85815260016020908152604080832087845290915290206102c08385836104b2565b505050505050565b5f602082840312156102d8575f5ffd5b81356001600160e01b0319811681146102ef575f5ffd5b9392505050565b5f5f60408385031215610307575f5ffd5b50508035926020909101359150565b828152604060208201525f82518060408401528060208501606085015e5f606082850101526060601f19601f8301168401019150509392505050565b5f5f5f5f60608587031215610365575f5ffd5b8435935060208501359250604085013567ffffffffffffffff811115610389575f5ffd5b8501601f81018713610399575f5ffd5b803567ffffffffffffffff8111156103af575f5ffd5b8760208284010111156103c0575f5ffd5b949793965060200194505050565b600181811c908216806103e257607f821691505b60208210810361040057634e487b7160e01b5f52602260045260245ffd5b50919050565b5f60208284031215610416575f5ffd5b81516001600160a01b03811681146102ef575f5ffd5b818103818111156100d157634e487b7160e01b5f52601160045260245ffd5b634e487b7160e01b5f52604160045260245ffd5b601f8211156104ad57828211156104ad57805f5260205f20601f840160051c602085101561048a57505f5b90810190601f840160051c035f5b818110156102c0575f83820155600101610498565b505050565b67ffffffffffffffff8311156104ca576104ca61044b565b6104de836104d883546103ce565b8361045f565b5f601f84116001811461050f575f85156104f85750838201355b5f19600387901b1c1916600186901b178355610566565b5f83815260208120601f198716915b8281101561053e578685013582556020948501946001909201910161051e565b508682101561055a575f1960f88860031b161c19848701351681555b505060018560011b0183555b505050505056"

	// EIP3668LookupMockByteCodeHex is standards/eip3668/solidity/mocks/EIP3668LookupMock.sol (signed gateway answers, chained lookups, a bubbling nested call), constructor(signer); solc 0.8.35, 200 runs, no metadata.
	EIP3668LookupMockByteCodeHex = "0x60a0604052348015600e575f5ffd5b50604051610c48380380610c48833981016040819052602b91603b565b6001600160a01b03166080526066565b5f60208284031215604a575f5ffd5b81516001600160a01b0381168114605f575f5ffd5b9392505050565b608051610bc46100845f395f8181605301526102970152610bc45ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c8063238ac9331461004e5780633424b9d314610092578063575afe01146100b2578063597bac6c146100c5575b5f5ffd5b6100757f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020015b60405180910390f35b6100a56100a03660046104dc565b6100d8565b604051610089919061057b565b6100a56100c0366004610594565b610136565b6100a56100d33660046105fe565b61037a565b6060308686868663575afe0160e01b8b8b8b8b8b604051602001610100959493929190610745565b60408051601f1981840301815290829052630556f18360e41b825261012d9796959493929160040161077e565b60405180910390fd5b60605f8080610147858701876108aa565b919450925090505f808061015d8a8c018c6109ba565b925092509250816001600160401b03164211156101985760405163bd5e8a4760e01b81526001600160401b038316600482015260240161012d565b8451602080870191909120845185830120604051601960f81b938101939093526bffffffffffffffffffffffff193060601b1660228401526001600160c01b031960c086901b166036840152603e830191909152605e8201525f90607e016040516020818303038152906040528051906020012090505f5f5f602085015192506040850151915060608501515f1a90505f8551604114610238575f610293565b604080515f81526020810180835287905260ff841691810191909152606081018590526080810184905260019060a0016020604051602081039080840390855afa158015610288573d5f5f3e3d5ffd5b505050602060405103515b90507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316816001600160a01b03161415806102dd57506001600160a01b038116155b156103065760405163bf18af4360e01b81526001600160a01b038216600482015260240161012d565b600189111561036657308b8963575afe0160e01b8e8c60018f6103299190610a39565b60405160200161033b93929190610aac565b60408051601f1981840301815290829052630556f18360e41b825261012d9594939291600401610ae1565b50959e9d5050505050505050505050505050565b60605f5f876001600160a01b0316306001600160a01b0316633424b9d38989898960016040516024016103b1959493929190610745565b60408051601f198184030181529181526020820180516001600160e01b031660e09490941b9390931790925290516103e99250610b3a565b5f60405180830381855afa9150503d805f8114610421576040519150601f19603f3d011682016040523d82523d5f602084013e610426565b606091505b50915091508161043857805160208201fd5b8080602001905181019061044c9190610b50565b98975050505050505050565b5f5f83601f840112610468575f5ffd5b5081356001600160401b0381111561047e575f5ffd5b6020830191508360208260051b8501011115610498575f5ffd5b9250929050565b5f5f83601f8401126104af575f5ffd5b5081356001600160401b038111156104c5575f5ffd5b602083019150836020828501011115610498575f5ffd5b5f5f5f5f5f606086880312156104f0575f5ffd5b85356001600160401b03811115610505575f5ffd5b61051188828901610458565b90965094505060208601356001600160401b0381111561052f575f5ffd5b61053b8882890161049f565b96999598509660400135949350505050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f61058d602083018461054d565b9392505050565b5f5f5f5f604085870312156105a7575f5ffd5b84356001600160401b038111156105bc575f5ffd5b6105c88782880161049f565b90955093505060208501356001600160401b038111156105e6575f5ffd5b6105f28782880161049f565b95989497509550505050565b5f5f5f5f5f60608688031215610612575f5ffd5b85356001600160a01b0381168114610628575f5ffd5b945060208601356001600160401b03811115610642575f5ffd5b61064e88828901610458565b90955093505060408601356001600160401b0381111561066c575f5ffd5b6106788882890161049f565b969995985093965092949392505050565b81835281816020850137505f828201602090810191909152601f909101601f19169091010190565b5f8383855260208501945060208460051b820101835f5b8681101561073957838303601f19018852813536879003601e190181126106ed575f5ffd5b86016020810190356001600160401b03811115610708575f5ffd5b803603821315610716575f5ffd5b610721858284610689565b60209a8b019a909550939093019250506001016106c8565b50909695505050505050565b606081525f6107586060830187896106b1565b828103602084015261076b818688610689565b9150508260408301529695505050505050565b6001600160a01b038816815260a0602082018190525f906107a2908301888a6106b1565b82810360408401526107b5818789610689565b6001600160e01b031986166060850152838103608085015290506107d9818561054d565b9a9950505050505050505050565b634e487b7160e01b5f52604160045260245ffd5b604051601f8201601f191681016001600160401b0381118282101715610823576108236107e7565b604052919050565b5f6001600160401b03821115610843576108436107e7565b50601f01601f191660200190565b5f61086361085e8461082b565b6107fb565b9050828152838383011115610876575f5ffd5b828260208301375f602084830101529392505050565b5f82601f83011261089b575f5ffd5b61058d83833560208501610851565b5f5f5f606084860312156108bc575f5ffd5b83356001600160401b038111156108d1575f5ffd5b8401601f810186136108e1575f5ffd5b80356001600160401b038111156108fa576108fa6107e7565b8060051b61090a602082016107fb565b91825260208184018101929081019089841115610925575f5ffd5b6020850192505b8383101561097d5782356001600160401b03811115610949575f5ffd5b8501603f81018b13610959575f5ffd5b61096b8b602083013560408401610851565b8352506020928301929091019061092c565b9650505050602085013590506001600160401b0381111561099c575f5ffd5b6109a88682870161088c565b93969395505050506040919091013590565b5f5f5f606084860312156109cc575f5ffd5b83356001600160401b038111156109e1575f5ffd5b6109ed8682870161088c565b93505060208401356001600160401b0381168114610a09575f5ffd5b915060408401356001600160401b03811115610a23575f5ffd5b610a2f8682870161088c565b9150509250925092565b81810381811115610a5857634e487b7160e01b5f52601160045260245ffd5b92915050565b5f82825180855260208501945060208160051b830101602085015f5b8381101561073957601f19858403018852610a9683835161054d565b6020988901989093509190910190600101610a7a565b606081525f610abe6060830186610a5e565b8281036020840152610ad0818661054d565b915050826040830152949350505050565b6001600160a01b038616815260a0602082018190525f90610b0490830187610a5e565b8281036040840152610b16818761054d565b6001600160e01b0319861660608501528381036080850152905061044c818561054d565b5f82518060208501845e5f920191825250919050565b5f60208284031215610b60575f5ffd5b81516001600160401b03811115610b75575f5ffd5b8201601f81018413610b85575f5ffd5b8051610b9361085e8261082b565b818152856020838501011115610ba7575f5ffd5b8160208401602083015e5f9181016020019190915294935050505056"

	// OffchainResolverMockRuntimeHex is protocols/ens/universalresolver/solidity/mocks/OffchainResolverMock.sol's runtime code, for a state override; the gateway URL template sits in storage slot 0; solc 0.8.35, 200 runs, evm cancun, no metadata.
	OffchainResolverMockRuntimeHex = "0x608060405234801561000f575f5ffd5b506004361061004a575f3560e01c806301ffc9a71461004e5780635600f04f146100765780639061b9231461008b578063b4a858011461009e575b5f5ffd5b61006161005c36600461036c565b6100b1565b60405190151581526020015b60405180910390f35b61007e6100e7565b60405161006d91906103c8565b61007e61009936600461041f565b610172565b61007e6100ac36600461041f565b61032b565b5f6301ffc9a760e01b6001600160e01b0319831614806100e15750639061b92360e01b6001600160e01b03198316145b92915050565b5f80546100f39061048b565b80601f016020809104026020016040519081016040528092919081815260200182805461011f9061048b565b801561016a5780601f106101415761010080835404028352916020019161016a565b820191905f5260205f20905b81548152906001019060200180831161014d57829003601f168201915b505050505081565b60605f61017f83856104c3565b90506001600160e01b0319811663bc1c58d160e01b036101d5576101a76024600485876104fb565b6101b091610522565b60405163134de5f560e01b81526004016101cc91815260200190565b60405180910390fd5b631d9dabef60e11b6001600160e01b03198216148015906102075750631674750f60e21b6001600160e01b0319821614155b801561022457506378e5bf0360e11b6001600160e01b0319821614155b1561022b57005b6040805160018082528183019092525f91816020015b60608152602001906001900390816102415790505090505f80546102649061048b565b80601f01602080910402602001604051908101604052809291908181526020018280546102909061048b565b80156102db5780601f106102b2576101008083540402835291602001916102db565b820191905f5260205f20905b8154815290600101906020018083116102be57829003601f168201915b5050505050815f815181106102f2576102f261053f565b6020908102919091010152604051630556f18360e41b81526101cc90309083908890889063b4a8580160e01b908390839060040161057b565b606084848080601f0160208091040260200160405190810160405280939291908181526020018383808284375f920191909152509298975050505050505050565b5f6020828403121561037c575f5ffd5b81356001600160e01b031981168114610393575f5ffd5b9392505050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f610393602083018461039a565b5f5f83601f8401126103ea575f5ffd5b50813567ffffffffffffffff811115610401575f5ffd5b602083019150836020828501011115610418575f5ffd5b9250929050565b5f5f5f5f60408587031215610432575f5ffd5b843567ffffffffffffffff811115610448575f5ffd5b610454878288016103da565b909550935050602085013567ffffffffffffffff811115610473575f5ffd5b61047f878288016103da565b95989497509550505050565b600181811c9082168061049f57607f821691505b6020821081036104bd57634e487b7160e01b5f52602260045260245ffd5b50919050565b80356001600160e01b031981169060048410156104f4576001600160e01b0319600485900360031b81901b82161691505b5092915050565b5f5f85851115610509575f5ffd5b83861115610515575f5ffd5b5050820193919092039150565b803560208310156100e1575f19602084900360031b1b1692915050565b634e487b7160e01b5f52603260045260245ffd5b81835281816020850137505f828201602090810191909152601f909101601f19169091010190565b5f60a0820160018060a01b038a16835260a0602084015280895180835260c08501915060c08160051b860101925060208b015f5b828110156105e05760bf198786030184526105cb85835161039a565b945060209384019391909101906001016105af565b5050505082810360408401526105f781888a610553565b6001600160e01b0319871660608501529050828103608084015261061c818587610553565b9a995050505050505050505056"

	// ENSIP15MockRuntimeHex is protocols/ens/universalresolver/solidity/mocks/ENSIP15Mock.sol's runtime code, for a state override: lower-cases ASCII and rejects "!"; solc 0.8.35, 200 runs, evm cancun, no metadata.
	ENSIP15MockRuntimeHex = "0x608060405234801561000f575f5ffd5b5060043610610029575f3560e01c80639f10f4b51461002d575b5f5ffd5b61004061003b3660046101b2565b610056565b60405161004d9190610220565b60405180910390f35b60605f83838080601f0160208091040260200160405190810160405280939291908181526020018383808284375f9201829052509394505050505b81518110156101a8578181815181106100ac576100ac610255565b01602001516001600160f81b031916602160f81b036100eb57848460405163b9954af760e01b81526004016100e2929190610269565b60405180910390fd5b604160f81b82828151811061010257610102610255565b01602001516001600160f81b031916108015906101435750602d60f91b82828151811061013157610131610255565b01602001516001600160f81b03191611155b156101a05781818151811061015a5761015a610255565b602001015160f81c60f81b60f81c60206101749190610297565b60f81b82828151811061018957610189610255565b60200101906001600160f81b03191690815f1a9053505b600101610091565b5090505b92915050565b5f5f602083850312156101c3575f5ffd5b823567ffffffffffffffff8111156101d9575f5ffd5b8301601f810185136101e9575f5ffd5b803567ffffffffffffffff8111156101ff575f5ffd5b856020828401011115610210575f5ffd5b6020919091019590945092505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b634e487b7160e01b5f52603260045260245ffd5b60208152816020820152818360408301375f818301604090810191909152601f909201601f19160101919050565b60ff81811683821601908111156101ac57634e487b7160e01b5f52601160045260245ffd"

	// PermissionedRegistryByteCodeHex is protocols/ens/permissionedregistry/solidity/registry/PermissionedRegistry.sol, byte-identical to the Sepolia ETH registry 0x8883AD83d864B980E4E59616064435a3E4e13Da0, constructor(labelStore, rootAccount, roleBitmap); solc 0.8.25, 1000 runs, evm cancun.
	PermissionedRegistryByteCodeHex = "0x60a060405234801561000f575f80fd5b50604051614f9e380380614f9e83398101604081905261002e91610e95565b6040517fce2f8c55f0f6fbc489417a09291281b739419d412c063df417ab075e6f052687905f90a16001600160a01b03831660805261006f5f828482610078565b505050506110bd565b5f835f0361008757505f610182565b6100908461018a565b6001600160a01b0383166100b75760405163761fe2c960e11b815260040160405180910390fd5b5f8581526002602090815260408083206001600160a01b038716845290915290205484811780821461017c575f8781526002602090815260408083206001600160a01b0389168452909152902081905581198616610117888260016101d6565b60408051848152602081018490526001600160a01b038816918a917f0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c910160405180910390a3841561017057610170888785858b610306565b60019350505050610182565b5f925050505b949350505050565b7feeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee8116156101d357604051630153d96960e51b8152600481018290526024015b60405180910390fd5b50565b5f6101e083610318565b90508115610276575f848152600360205260409020546102269082161980195f80516020614f7e83398151915291909101165f80516020614f5e83398151915216151590565b1561024e57604051631f22ca6960e31b815260048101859052602481018490526044016101ca565b5f848152600360205260408120805485929061026b908490610ee9565b909155506103009050565b5f848152600360205260409020546102b5901982161980195f80516020614f7e83398151915291909101165f80516020614f5e83398151915216151590565b156102dd57604051631f80c19b60e01b815260048101859052602481018490526044016101ca565b5f84815260036020526040812080548592906102fa908490610efc565b90915550505b50505050565b610311858484610332565b5050505050565b5f6103228261018a565b50600181901b17600281901b1790565b821580159061035857508181187311101000000000000000000000000000111010001615155b1561043c5763ffffffff831683185f908152610108602052604081209061037f8583610441565b90505f61038b82610464565b905061039981836001610480565b825483906004906103b790640100000000900463ffffffff16610f0f565b91906101000a81548163ffffffff021916908363ffffffff1602179055505f6103e6838561044160201b60201c565b905080837f4adeae13ec8831392865da923fda1c23d6894f7acb41defa2472480cd4b47d5860405160405180910390a36104378282600160405180602001604052805f8152506104ab60201b60201c565b505050505b505050565b80545f9063ffffffff808516851864010000000090920416185b90505b92915050565b5f818152602081905260408120546001600160a01b031661045e565b610489836104d3565b61043c835f84845f60405180602001604052805f8152506104fb60201b60201c565b6104b484610539565b6103005f85858583866104fb565b63ffffffff82811690921891161890565b6001600160a01b0381166101d357604051626a0d4560e21b81525f60048201526024016101ca565b6040805160018082526020820187905281830190815260608201869052608082019092529061052f8888848488885f610562565b5050505050505050565b6001600160a01b0381166101d357604051632bfa23e760e11b81525f60048201526024016101ca565b61056f87878787876105ba565b6001600160a01b038616156104375780156105975761059233888888888761072f565b610437565b602085810151908501516105af338a8a858589610850565b505050505050505050565b6105c78585858585610937565b6001600160a01b038416158015906105e757506001600160a01b03851615155b15610311578080156105fe57506105fc610b1e565b155b1561061c57604051630a9071f360e31b815260040160405180910390fd5b5f5b8351811015610727575f84828151811061063a5761063a610f31565b602002602001015190505f61065482610b8060201b60201c565b90506001609c1b610665828a610ba7565b165f03610697576040516372c7b6ad60e11b8152600481018390526001600160a01b03891660248201526044016101ca565b8380156106c057506106be827311101000000000000000000000000000011010008a610c68565b155b156106f057604051630cefe38360e31b8152600481018390526001600160a01b03891660248201526044016101ca565b5f85848151811061070357610703610f31565b6020026020010151111561071d5761071d8189895f610c99565b505060010161061e565b505050505050565b6001600160a01b0384163b156107275760405163bc197c8160e01b81526001600160a01b0385169063bc197c81906107739089908990889088908890600401610fad565b6020604051808303815f875af19250505080156107ad575060408051601f3d908101601f191682019092526107aa9181019061100a565b60015b610814573d8080156107da576040519150601f19603f3d011682016040523d82523d5f602084013e6107df565b606091505b5080515f0361080c57604051632bfa23e760e11b81526001600160a01b03861660048201526024016101ca565b805181602001fd5b6001600160e01b0319811663bc197c8160e01b1461043757604051632bfa23e760e11b81526001600160a01b03861660048201526024016101ca565b6001600160a01b0384163b156107275760405163f23a6e6160e01b81526001600160a01b0385169063f23a6e61906108949089908990889088908890600401611038565b6020604051808303815f875af19250505080156108ce575060408051601f3d908101601f191682019092526108cb9181019061100a565b60015b6108fb573d8080156107da576040519150601f19603f3d011682016040523d82523d5f602084013e6107df565b6001600160e01b0319811663f23a6e6160e01b1461043757604051632bfa23e760e11b81526001600160a01b03861660048201526024016101ca565b81518351146109665782518251604051635b05999160e01b8152600481019290925260248201526044016101ca565b5f5b8351811015610a57576020818102858101820151908501909101518015610a4d575f828152602081905260409020546001600160a01b0390811690891681146109e3576040516303dee4c560e01b81526001600160a01b038a1660048201525f602482015260448101839052606481018490526084016101ca565b6001821115610a25576040516303dee4c560e01b81526001600160a01b038a1660048201526001602482015260448101839052606481018490526084016101ca565b505f82815260208190526040902080546001600160a01b0319166001600160a01b0389161790555b5050600101610968565b508251600103610ac0576020838101518382015160408051838152938401829052919290916001600160a01b0380891692908a169133917fc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62910160405180910390a45050610311565b836001600160a01b0316856001600160a01b0316336001600160a01b03167f4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb8686604051610b0f92919061107c565b60405180910390a45050505050565b5f610b64610b2b82610cda565b600181901c8117600282901c1760039190911c177f11111111111111111111111111111111111111111111111111111111111111111690565b7311101000000000000000000000000000011010001615919050565b5f61045e82610ba28163ffffffff8116185f9081526101086020526040902090565b610cf8565b5f8281526002602090815260408083206001600160a01b0385168452909152902054821561045e575f610bd984610d46565b90506001600160a01b03811615801590610c055750826001600160a01b0316816001600160a01b031614155b8015610c3557506001600160a01b038082165f9081526001602090815260408083209387168352929052205460ff165b15610c61575f8481526002602090815260408083206001600160a01b0385168452909152902054821791505b5092915050565b5f80610c748585610d8e565b5090508015801590610c90575083610c8c8685610dad565b1681145b95945050505050565b5f8481526002602090815260408083206001600160a01b0387168452909152902054801561031157610ccd85828685610dc0565b5061072785828585610078565b5f61045e610ce783610b80565b5f9081526003602052604090205490565b5f82610d0557508161045e565b600182015461045b9084906001600160401b0316421015610d3357835463ffffffff82811690921891161890565b83546104c29063ffffffff1660016110a0565b63ffffffff811681185f90815261010860205260408120600101546001600160401b0316421015610d8757610d82610d7d83610e2c565b610464565b61045e565b5f92915050565b5f80610da2610d9c85610b80565b84610e53565b915091509250929050565b5f61045b610dba84610b80565b83610e76565b5f610dca8461018a565b5f8581526002602090815260408083206001600160a01b03871684529091529020548419811680821461017c575f8781526002602090815260408083206001600160a01b038916845290915281208290558683169061011790899083906101d6565b5f61045e82610e4e8163ffffffff8116185f9081526101086020526040902090565b610441565b5f80610e5e83610318565b5f948552600360205260409094205484169492505050565b5f61045b8383610ba7565b6001600160a01b03811681146101d3575f80fd5b5f805f60608486031215610ea7575f80fd5b8351610eb281610e81565b6020850151909350610ec381610e81565b80925050604084015190509250925092565b634e487b7160e01b5f52601160045260245ffd5b8082018082111561045e5761045e610ed5565b8181038181111561045e5761045e610ed5565b5f63ffffffff808316818103610f2757610f27610ed5565b6001019392505050565b634e487b7160e01b5f52603260045260245ffd5b5f815180845260208085019450602084015f5b83811015610f7457815187529582019590820190600101610f58565b509495945050505050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b6001600160a01b0386811682528516602082015260a0604082018190525f90610fd890830186610f45565b8281036060840152610fea8186610f45565b90508281036080840152610ffe8185610f7f565b98975050505050505050565b5f6020828403121561101a575f80fd5b81516001600160e01b031981168114611031575f80fd5b9392505050565b6001600160a01b03868116825285166020820152604081018490526060810183905260a0608082018190525f9061107190830184610f7f565b979650505050505050565b604081525f61108e6040830185610f45565b8281036020840152610c908185610f45565b63ffffffff818116838216019080821115610c6157610c61610ed5565b608051613e826110dc5f395f81816106550152611f1e0152613e825ff3fe608060405234801561000f575f80fd5b5060043610610303575f3560e01c80636352211e1161019d5780639dbba19d116100e8578063ce156e8211610093578063e4ae7d771161006e578063e4ae7d771461070f578063e985e9c514610722578063f242432a1461075d575f80fd5b8063ce156e82146106d6578063d3bf89b1146106e9578063dfa70d8b146106fc575f80fd5b8063bc7b6d62116100c3578063bc7b6d621461069d578063bd242bcb146106b0578063c41a360a146106c3575f80fd5b80639dbba19d14610650578063a02b161e14610677578063a22cb4651461068a575f80fd5b80637c300586116101485780638e77c95f116101235780638e77c95f1461062257806391b3c03714610635578063955266f514610648575f80fd5b80637c300586146105e657806380f76021146105f957806385f3e6431461060f575f80fd5b80636f537c72116101785780636f537c72146105aa5780637754305c146105bd578063781ef8db146105d3575f80fd5b80636352211e1461057157806363560a8e146105845780636f3ff72614610597575f80fd5b80632f27fa241161025d57806348688f95116102085780635569f33d116101e35780635569f33d1461052b5780635adf47241461053e5780635c622a0e14610551575f80fd5b806348688f95146104e55780634e1273f4146104f85780635357263f14610518575f80fd5b80633634f911116102385780633634f9111461048a5780633dd5ee86146104b257806344c9af28146104c5575f80fd5b80632f27fa2414610439578063341ec5591461044c57806335af62161461045f575f80fd5b806311b8e00a116102bd5780631c3fc3eb116102985780631c3fc3eb1461040c5780631e8fca2d146104135780632eb2c2d614610426575f80fd5b806311b8e00a1461039857806313c72608146103ab57806314ff5ea3146103f9575f80fd5b8063072d5d77116102ed578063072d5d7714610350578063087b0790146103635780630e89341c14610378575f80fd5b8062fdd58e1461030757806301ffc9a71461032d575b5f80fd5b61031a61031536600461310a565b610770565b6040519081526020015b60405180910390f35b61034061033b366004613149565b6107bb565b6040519015158152602001610324565b61034061035e366004613164565b610964565b6103766103713660046131d0565b610988565b005b61038b610386366004613228565b6109f2565b604051610324919061326d565b6103406103a636600461327f565b610b22565b6103e06103b9366004613228565b63ffffffff8116185f908152610108602052604090206001015467ffffffffffffffff1690565b60405167ffffffffffffffff9091168152602001610324565b61031a610407366004613228565b610b39565b61031a5f81565b61031a610421366004613228565b610b60565b6103766104343660046133e7565b610b87565b61031a610447366004613228565b610b9e565b61037661045a366004613164565b610bbc565b61047261046d36600461348e565b610c44565b6040516001600160a01b039091168152602001610324565b61049d61049836600461327f565b610cdf565b60408051928352602083019190915201610324565b6103766104c03660046134cd565b610cff565b6104d86104d3366004613228565b610e55565b60405161032491906135ac565b6103766104f33660046135ff565b610f23565b61050b610506366004613652565b610fb0565b6040516103249190613748565b61037661052636600461375a565b61107b565b6103766105393660046137b9565b611110565b61031a61054c366004613164565b611255565b61056461055f366004613228565b61126f565b60405161032491906137e3565b61047261057f366004613228565b6112ab565b61047261059236600461348e565b611302565b6103406105a53660046137f1565b611344565b6103e06105b836600461348e565b61135f565b6105c56113a1565b60405161032492919061380c565b6103406105e1366004613164565b61144f565b6103406105f4366004613836565b611465565b610601611479565b604051610324929190613861565b61031a61061d366004613882565b611524565b610340610630366004613836565b611540565b61031a61064336600461348e565b61156e565b6103406115b0565b6104727f000000000000000000000000000000000000000000000000000000000000000081565b610376610685366004613228565b611612565b61037661069836600461390b565b611732565b6103766106ab366004613164565b611741565b6104726106be366004613228565b6117cf565b6104726106d1366004613228565b6117eb565b6103406106e4366004613164565b61182f565b6103406106f7366004613836565b61184a565b61034061070a366004613836565b61185e565b61047261071d36600461348e565b611872565b61034061073036600461393b565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205460ff1690565b61037661076b366004613967565b6118ed565b5f6001600160a01b038316158015906107a25750826001600160a01b0316610797836112ab565b6001600160a01b0316145b6107ac575f6107af565b60015b60ff1690505b92915050565b5f6001600160e01b031982167f51f67f4000000000000000000000000000000000000000000000000000000000148061081d57506001600160e01b031982167fc18bd55500000000000000000000000000000000000000000000000000000000145b8061085157506001600160e01b031982167fb844ab6c00000000000000000000000000000000000000000000000000000000145b8061088557506001600160e01b031982167f35aee91600000000000000000000000000000000000000000000000000000000145b806108b957506001600160e01b031982167f6f3ff72600000000000000000000000000000000000000000000000000000000145b806108ed57506001600160e01b031982167f91b3c03700000000000000000000000000000000000000000000000000000000145b8061092157506001600160e01b031982167f6f537c7200000000000000000000000000000000000000000000000000000000145b8061095557506001600160e01b031982167f63560a8e00000000000000000000000000000000000000000000000000000000145b806107b557506107b582611904565b5f8083610972828233611941565b61097f5f8686600161198f565b95945050505050565b61099184611ab8565b5f61099b846112ab565b90506109a78133611ae4565b6109eb81868660015f88888080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250611b7592505050565b5050505050565b610107546060906001600160a01b0316610a95576101068054610a14906139cb565b80601f0160208091040260200160405190810160405280929190818152602001828054610a40906139cb565b8015610a8b5780601f10610a6257610100808354040283529160200191610a8b565b820191905f5260205f20905b815481529060010190602001808311610a6e57829003601f168201915b50505050506107b5565b610107546040517f6c55e19b000000000000000000000000000000000000000000000000000000008152306004820152602481018490526001600160a01b0390911690636c55e19b906044015f60405180830381865afa158015610afb573d5f803e3d5ffd5b505050506040513d5f823e601f3d908101601f191682016040526107b59190810190613a03565b5f80610b2e8484610cdf565b501515949350505050565b5f6107b582610b5b8463ffffffff8116185f9081526101086020526040902090565b611bb3565b5f6107b582610b828463ffffffff8116185f9081526101086020526040902090565b611bd1565b610b918533611ae4565b6109eb8585858585611c2b565b5f6107b5610bab83610b60565b5f9081526003602052604090205490565b5f80610bcb8462100000611c4e565b80547fffffffff0000000000000000000000000000000000000000ffffffffffffffff16680100000000000000006001600160a01b038716908102919091178255604051929450909250339184907fca9c8d517128edd416adf5719242ca6ff93ce234442d95234da53c0ae8a10540905f90a450505050565b5f80610ca0610c8785858080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250611cb792505050565b63ffffffff8116185f9081526101086020526040902090565b600181015490915067ffffffffffffffff16421015610cd55780546801000000000000000090046001600160a01b0316610cd7565b5f5b949350505050565b5f80610cf3610ced85610b60565b84611cc2565b915091505b9250929050565b610d0885611ab8565b5f839003610d2f57604051626a0d4560e21b81525f60048201526024015b60405180910390fd5b5f610d5185855f818110610d4557610d45613a78565b905060200201356112ab565b9050610d5d8133611ae4565b5f8467ffffffffffffffff811115610d7757610d7761329f565b604051908082528060200260200182016040528015610da0578160200160208202803683370190505b5090505f5b85811015610dd4576001828281518110610dc157610dc1613a78565b6020908102919091010152600101610da5565b50610e4c82888888808060200260200160405190810160405280939291908181526020018383602002808284375f920182905250604080516020601f8e018190048102820181019092528c81528a95509193509091508b908b90819084018382808284375f9201919091525060019250611ce5915050565b50505050505050565b6040805160a0810182525f8082526020808301828152838501839052606084018390526080840183905263ffffffff861686188352610108909152928120600181015467ffffffffffffffff1693849052919290610eb38584611bb3565b606085018190529050610ec68584611bd1565b60808501525f610ed5826117cf565b6001600160a01b03811660408701529050610ef08382611d3d565b85906002811115610f0357610f03613578565b90816002811115610f1657610f16613578565b8152505050505050919050565b641000000000610f345f8233611d74565b610106610f42848683613ad0565b50610107805473ffffffffffffffffffffffffffffffffffffffff19166001600160a01b03841617905560405133907fdf7e6d8d00864b80de2e2154ae6ccd74c37a89c700f024bda1d74d03406aafd590610fa290879087908790613b8a565b60405180910390a250505050565b60608151835114610fe15781518351604051635b05999160e01b815260048101929092526024820152604401610d26565b5f835167ffffffffffffffff811115610ffc57610ffc61329f565b604051908082528060200260200182016040528015611025578160200160208202803683370190505b5090505f5b84518110156110735760208082028601015161104e90602080840287010151610770565b82828151811061106057611060613a78565b602090810291909101015260010161102a565b509392505050565b6101006110895f8233611d74565b610104805473ffffffffffffffffffffffffffffffffffffffff19166001600160a01b0385161790556101056110bf8382613bca565b50336001600160a01b0316836001600160a01b03167fe49f02c945e0ee4a8d961a371289bd054aa21d9ca1b73250ffd4880eb708cff484604051611103919061326d565b60405180910390a3505050565b63ffffffff821682185f90815261010860205260408120906111328483611bb3565b600183015490915067ffffffffffffffff1642811161118f5767ffffffffffffffff8116158061116957506111678233611dd3565b155b1561118a5760405163311388dd60e21b815260048101839052602401610d26565b61119d565b61119d5f6201000033611d74565b8067ffffffffffffffff168467ffffffffffffffff1610156111ff576040517f68c1425a00000000000000000000000000000000000000000000000000000000815267ffffffffffffffff808316600483015285166024820152604401610d26565b60018301805467ffffffffffffffff191667ffffffffffffffff861690811790915560405133919084907f3260962d42d8f7ae0af25cbfdb2983c214a859cfa2ac6df8ea29b534c267d429905f90a45050505050565b5f61126861126284610b60565b83611de1565b9392505050565b63ffffffff811681185f9081526101086020526040812060018101546112689067ffffffffffffffff166112a66106be8685611bb3565b611d3d565b63ffffffff811681185f908152610108602052604081206112cc8382611bb3565b831415806112e85750600181015467ffffffffffffffff164210155b6112fa576112f5836117cf565b611268565b5f9392505050565b5f6112686106d184848080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250611cb792505050565b5f6107b56f010000000000000000000000000000008361144f565b5f6112686103b984848080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250611cb792505050565b60605f6101066101075f9054906101000a90046001600160a01b03168180546113c9906139cb565b80601f01602080910402602001604051908101604052809291908181526020018280546113f5906139cb565b80156114405780601f1061141757610100808354040283529160200191611440565b820191905f5260205f20905b81548152906001019060200180831161142357829003601f168201915b50505050509150915091509091565b5f828361145c5f85611de8565b16149392505050565b5f610cd761147285610b60565b8484611ea9565b6101045461010580545f926060926001600160a01b0390911691819061149e906139cb565b80601f01602080910402602001604051908101604052809291908181526020018280546114ca906139cb565b80156115155780601f106114ec57610100808354040283529160200191611515565b820191905f5260205f20905b8154815290600101906020018083116114f857829003601f168201915b50505050509050915091509091565b5f6115358787878787876001611eec565b979650505050505050565b5f8061154c8585610cdf565b509050801580159061097f5750836115648685611255565b1614949350505050565b5f61126861040784848080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250611cb792505050565b5f6115f66115bd5f610b9e565b600181901c8117600282901c1760039190911c177f11111111111111111111111111111111111111111111111111111111111111111690565b7311101000000000000000000000000000011010001615919050565b5f8061162083611000611c4e565b6040519193509150339083907f5293e83951c7b759c1ef192ceed240dc2caa652e29ddbd95cafe1d88e5a9cea8905f90a35f61165b836117cf565b90506001600160a01b038116156116e95761167881846001612432565b815482905f9061168d9063ffffffff16613c9a565b91906101000a81548163ffffffff021916908363ffffffff160217905550815f01600481819054906101000a900463ffffffff166116ca90613c9a565b91906101000a81548163ffffffff021916908363ffffffff1602179055505b506001810180546001600160e01b03191667ffffffffffffffff421617905580547fffffffff0000000000000000000000000000000000000000ffffffffffffffff1690555050565b61173d338383612457565b5050565b5f80611751846301000000611c4e565b6001810180547fffffffff0000000000000000000000000000000000000000ffffffffffffffff16680100000000000000006001600160a01b03881690810291909117909155604051929450909250339184907f9b6b420ff87c91604d447e507cbeedda5df2fa669a6b6534375e41fd3905a8d5905f90a450505050565b5f818152602081905260408120546001600160a01b03166107b5565b63ffffffff811681185f908152610108602052604081206001015467ffffffffffffffff16421015611828576118236106be83610b39565b6107b5565b5f92915050565b5f808361183d8282336124fd565b61097f5f8686600161255e565b5f610cd761185785610b60565b84846125ca565b5f610cd761186b85610b60565b84846125d7565b5f806118b5610c8785858080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250611cb792505050565b600181015490915067ffffffffffffffff16421015610cd55760018101546801000000000000000090046001600160a01b0316610cd7565b6118f78533611ae4565b6109eb8585858585612610565b5f6001600160e01b031982167f0132e43d0000000000000000000000000000000000000000000000000000000014806107b557506107b582612631565b5f61194c84836126ff565b905080198316156119895760405163d1a3b35560e01b815260048101859052602481018490526001600160a01b0383166044820152606401610d26565b50505050565b5f835f0361199e57505f610cd7565b6119a784612748565b6001600160a01b0383166119e7576040517fec3fc59200000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f8581526002602090815260408083206001600160a01b0387168452909152902054848117808214611aac575f8781526002602090815260408083206001600160a01b0389168452909152902081905581198616611a47888260016127a5565b60408051848152602081018490526001600160a01b038816918a917f0d35bf721a39b614de00ca5038e1deb0cb0c69a278645e83405a7226cf80ba3c910160405180910390a38415611aa057611aa0888785858b61293a565b60019350505050610cd7565b505f9695505050505050565b6001600160a01b038116611ae157604051632bfa23e760e11b81525f6004820152602401610d26565b50565b806001600160a01b0316826001600160a01b031614158015611b2b57506001600160a01b038083165f9081526001602090815260408083209385168352929052205460ff16155b1561173d576040517fe237d9220000000000000000000000000000000000000000000000000000000081526001600160a01b03808316600483015283166024820152604401610d26565b60408051600180825260208201879052818301908152606082018690526080820190925290611ba98888848488885f611ce5565b5050505050505050565b80545f9063ffffffff80851685186401000000009092041618611268565b5f82611bde5750816107b5565b600182015461126890849067ffffffffffffffff16421015611c0757835463ffffffff16611c1a565b8354611c1a9063ffffffff166001613cbc565b63ffffffff82811690921891161890565b611c3484611ab8565b611c3d85612945565b6109eb858585856001866001611ce5565b63ffffffff821682185f90815261010860205260408120611c6f8482611bb3565b600182015490925067ffffffffffffffff164210611ca35760405163311388dd60e21b815260048101839052602401610d26565b610cf8611cb08583611bd1565b8433611d74565b805160209091012090565b5f80611ccd8361296d565b5f948552600360205260409094205484169492505050565b611cf28787878787612987565b6001600160a01b03861615610e4c578015611d1a57611d15338888888887612b51565b610e4c565b60208581015190850151611d32338a8a858589612c72565b505050505050505050565b5f67ffffffffffffffff83164210611d5657505f6107b5565b6001600160a01b038216611d6c575060016107b5565b5060026107b5565b611d7f83838361184a565b611dce576040517f4b27a13300000000000000000000000000000000000000000000000000000000815260048101849052602481018390526001600160a01b0382166044820152606401610d26565b505050565b5f611268620100008361144f565b5f61126883835b5f8281526002602090815260408083206001600160a01b038516845290915290205482156107b5575f611e1a846117eb565b90506001600160a01b03811615801590611e465750826001600160a01b0316816001600160a01b031614155b8015611e7657506001600160a01b038082165f9081526001602090815260408083209387168352929052205460ff165b15611ea2575f8481526002602090815260408083206001600160a01b0385168452909152902054821791505b5092915050565b5f8383611eb7828233611941565b85611ed557604051631850848b60e31b815260040160405180910390fd5b611ee2868686600161198f565b9695505050505050565b6040517fbf5309690000000000000000000000000000000000000000000000000000000081525f906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063bf53096990611f53908b9060040161326d565b5f604051808303815f87803b158015611f6a575f80fd5b505af1158015611f7c573d5f803e3d5ffd5b5050895160208b012091505f9050611fa78263ffffffff8116185f9081526101086020526040902090565b9050611fb38282611bb3565b92505f611fbf846117cf565b600183015490915067ffffffffffffffff164210612031578415611fe957611fe95f600133611d74565b6001600160a01b038a16158015611fff57508615155b1561202c5760405163d1a3b35560e01b81525f600482015260248101889052336044820152606401610d26565b6120f6565b6001600160a01b03811615612074578a6040517fdef545a4000000000000000000000000000000000000000000000000000000008152600401610d26919061326d565b6001600160a01b038a166120b6578a6040517ff60759e0000000000000000000000000000000000000000000000000000000008152600401610d26919061326d565b84156120c8576120c85f601033611d74565b8567ffffffffffffffff165f036120eb57600182015467ffffffffffffffff1695505b640100000000871796505b6001600160a01b038a16156121185767ffffffffffffffff8616421015612125565b67ffffffffffffffff8616155b15612168576040517ff1d446c300000000000000000000000000000000000000000000000000000000815267ffffffffffffffff87166004820152602401610d26565b6001600160a01b038116156122005761218381856001612432565b815482905f906121989063ffffffff16613c9a565b91906101000a81548163ffffffff021916908363ffffffff160217905550815f01600481819054906101000a900463ffffffff166121d590613c9a565b91906101000a81548163ffffffff021916908363ffffffff1602179055506121fd8483611bb3565b93505b60018201805483546001600160a01b03808d16680100000000000000009081027fffffffff0000000000000000000000000000000000000000ffffffffffffffff9093169290921786558b81169091026001600160e01b031990921667ffffffffffffffff8a1617919091179091558a166122c157336001600160a01b0316835f1b857f734822851860327a80c624af1471efac6bb0ac641852fc6c7bfeeee3202ae6a88e8a6040516122b4929190613cd9565b60405180910390a461230b565b336001600160a01b0316835f1b857f2fe093918572373e9f1f0368f414dffd0043a74ae8c9fd7b0e390b26a0d20b6e8e8e8b60405161230293929190613d04565b60405180910390a45b6001600160a01b038916156123525760405133906001600160a01b038b169086907fca9c8d517128edd416adf5719242ca6ff93ce234442d95234da53c0ae8a10540905f90a45b6001600160a01b038816156123995760405133906001600160a01b038a169086907f9b6b420ff87c91604d447e507cbeedda5df2fa669a6b6534375e41fd3905a8d5905f90a45b6001600160a01b038a1615612424575f6123b38584611bd1565b9050806123c2576123c2613d3f565b604051819086907f35190fb7cb1f442974e3c68fa2be9cf56828d0043b1cfcfbd17b4efa85669296905f90a36123fa81898d5f61198f565b506124168b86600160405180602001604052805f815250612d59565b6124208584611bb3565b9450505b505050979650505050505050565b61243b83612945565b611dce835f84845f60405180602001604052805f815250611b75565b6001600160a01b038216612499576040517fced3e1000000000000000000000000000000000000000000000000000000000081525f6004820152602401610d26565b6001600160a01b038381165f81815260016020908152604080832094871680845294825291829020805460ff191686151590811790915591519182527f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c319101611103565b5f6125088483612d70565b90508019831615611989576040517fa604e31800000000000000000000000000000000000000000000000000000000815260048101859052602481018490526001600160a01b0383166044820152606401610d26565b5f61256884612748565b5f8581526002602090815260408083206001600160a01b038716845290915290205484198116808214611aac575f8781526002602090815260408083206001600160a01b0389168452909152812082905586831690611a4790899083906127a5565b5f82836115648685612dab565b5f83836125e58282336124fd565b8561260357604051631850848b60e31b815260040160405180910390fd5b611ee2868686600161255e565b61261984611ab8565b61262285612945565b6109eb85858585600186611b75565b5f6001600160e01b031982167fd9b67a2600000000000000000000000000000000000000000000000000000000148061269357506001600160e01b031982167f6352211e00000000000000000000000000000000000000000000000000000000145b806126c757506001600160e01b031982167f0e89341c00000000000000000000000000000000000000000000000000000000145b806107b557507f01ffc9a7000000000000000000000000000000000000000000000000000000006001600160e01b03198316146107b5565b5f821580159061271f57505f612714846117eb565b6001600160a01b0316145b1561272b57505f6107b5565b5f6127368484612d70565b9050831561126857608081901c610cd7565b7feeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee811615611ae1576040517f2a7b2d2000000000000000000000000000000000000000000000000000000000815260048101829052602401610d26565b5f6127af8361296d565b90508115612878575f848152600360205260409020547f888888888888888888888888888888888888888888888888888888888888888890821680197feeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeef01161615612850576040517ff91653480000000000000000000000000000000000000000000000000000000081526004810185905260248101849052604401610d26565b5f848152600360205260408120805485929061286d908490613d53565b909155506119899050565b5f848152600360205260409020547f88888888888888888888888888888888888888888888888888888888888888889019821680197feeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeef01161615612912576040517f1f80c19b0000000000000000000000000000000000000000000000000000000081526004810185905260248101849052604401610d26565b5f848152600360205260408120805485929061292f908490613d66565b909155505050505050565b6109eb858484612dc8565b6001600160a01b038116611ae157604051626a0d4560e21b81525f6004820152602401610d26565b5f61297782612748565b50600181901b17600281901b1790565b6129948585858585612ec1565b6001600160a01b038416158015906129b457506001600160a01b03851615155b156109eb578080156129cb57506129c96115b0565b155b15612a02576040517f54838f9800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5f5b8351811015612b49575f848281518110612a2057612a20613a78565b602002602001015190505f612a3482610b60565b9050731000000000000000000000000000000000000000612a55828a611de8565b165f03612aa0576040517fe58f6d5a000000000000000000000000000000000000000000000000000000008152600481018390526001600160a01b0389166024820152604401610d26565b838015612ac95750612ac7827311101000000000000000000000000000011010008a611540565b155b15612b12576040517f677f1c18000000000000000000000000000000000000000000000000000000008152600481018390526001600160a01b0389166024820152604401610d26565b5f858481518110612b2557612b25613a78565b60200260200101511115612b3f57612b3f8189895f6130b5565b5050600101612a04565b505050505050565b6001600160a01b0384163b15612b495760405163bc197c8160e01b81526001600160a01b0385169063bc197c8190612b959089908990889088908890600401613d79565b6020604051808303815f875af1925050508015612bcf575060408051601f3d908101601f19168201909252612bcc91810190613dd6565b60015b612c36573d808015612bfc576040519150601f19603f3d011682016040523d82523d5f602084013e612c01565b606091505b5080515f03612c2e57604051632bfa23e760e11b81526001600160a01b0386166004820152602401610d26565b805181602001fd5b6001600160e01b0319811663bc197c8160e01b14610e4c57604051632bfa23e760e11b81526001600160a01b0386166004820152602401610d26565b6001600160a01b0384163b15612b495760405163f23a6e6160e01b81526001600160a01b0385169063f23a6e6190612cb69089908990889088908890600401613df1565b6020604051808303815f875af1925050508015612cf0575060408051601f3d908101601f19168201909252612ced91810190613dd6565b60015b612d1d573d808015612bfc576040519150601f19603f3d011682016040523d82523d5f602084013e612c01565b6001600160e01b0319811663f23a6e6160e01b14610e4c57604051632bfa23e760e11b81526001600160a01b0386166004820152602401610d26565b612d6284611ab8565b6119895f8585855f86611b75565b5f611268612d7e8484612dab565b7fffffffffffffffffffffffffffffffff00000000000000000000000000000000811660809190911c1790565b5f612db68383611de8565b612dc05f84611de8565b179392505050565b8215801590612dee57508181187311101000000000000000000000000000111010001615155b15611dce5763ffffffff831683185f9081526101086020526040812090612e158583611bb3565b90505f612e21826117cf565b9050612e2f81836001612432565b82548390600490612e4d90640100000000900463ffffffff16613c9a565b91906101000a81548163ffffffff021916908363ffffffff1602179055505f612e768385611bb3565b905080837f4adeae13ec8831392865da923fda1c23d6894f7acb41defa2472480cd4b47d5860405160405180910390a3610e4c8282600160405180602001604052805f815250612d59565b8151835114612ef05782518251604051635b05999160e01b815260048101929092526024820152604401610d26565b5f5b8351811015612fee576020818102858101820151908501909101518015612fe4575f828152602081905260409020546001600160a01b039081169089168114612f6d576040516303dee4c560e01b81526001600160a01b038a1660048201525f60248201526044810183905260648101849052608401610d26565b6001821115612faf576040516303dee4c560e01b81526001600160a01b038a166004820152600160248201526044810183905260648101849052608401610d26565b505f828152602081905260409020805473ffffffffffffffffffffffffffffffffffffffff19166001600160a01b0389161790555b5050600101612ef2565b508251600103613057576020838101518382015160408051838152938401829052919290916001600160a01b0380891692908a169133917fc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62910160405180910390a450506109eb565b836001600160a01b0316856001600160a01b0316336001600160a01b03167f4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb86866040516130a6929190613e28565b60405180910390a45050505050565b5f8481526002602090815260408083206001600160a01b038716845290915290205480156109eb576130e98582868561255e565b50612b498582858561198f565b6001600160a01b0381168114611ae1575f80fd5b5f806040838503121561311b575f80fd5b8235613126816130f6565b946020939093013593505050565b6001600160e01b031981168114611ae1575f80fd5b5f60208284031215613159575f80fd5b813561126881613134565b5f8060408385031215613175575f80fd5b823591506020830135613187816130f6565b809150509250929050565b5f8083601f8401126131a2575f80fd5b50813567ffffffffffffffff8111156131b9575f80fd5b602083019150836020828501011115610cf8575f80fd5b5f805f80606085870312156131e3575f80fd5b84356131ee816130f6565b935060208501359250604085013567ffffffffffffffff811115613210575f80fd5b61321c87828801613192565b95989497509550505050565b5f60208284031215613238575f80fd5b5035919050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f611268602083018461323f565b5f8060408385031215613290575f80fd5b50508035926020909101359150565b634e487b7160e01b5f52604160045260245ffd5b604051601f8201601f1916810167ffffffffffffffff811182821017156132dc576132dc61329f565b604052919050565b5f67ffffffffffffffff8211156132fd576132fd61329f565b5060051b60200190565b5f82601f830112613316575f80fd5b8135602061332b613326836132e4565b6132b3565b8083825260208201915060208460051b87010193508684111561334c575f80fd5b602086015b848110156133685780358352918301918301613351565b509695505050505050565b5f67ffffffffffffffff82111561338c5761338c61329f565b50601f01601f191660200190565b5f82601f8301126133a9575f80fd5b81356133b761332682613373565b8181528460208386010111156133cb575f80fd5b816020850160208301375f918101602001919091529392505050565b5f805f805f60a086880312156133fb575f80fd5b8535613406816130f6565b94506020860135613416816130f6565b9350604086013567ffffffffffffffff80821115613432575f80fd5b61343e89838a01613307565b94506060880135915080821115613453575f80fd5b61345f89838a01613307565b93506080880135915080821115613474575f80fd5b506134818882890161339a565b9150509295509295909350565b5f806020838503121561349f575f80fd5b823567ffffffffffffffff8111156134b5575f80fd5b6134c185828601613192565b90969095509350505050565b5f805f805f606086880312156134e1575f80fd5b85356134ec816130f6565b9450602086013567ffffffffffffffff80821115613508575f80fd5b818801915088601f83011261351b575f80fd5b813581811115613529575f80fd5b8960208260051b850101111561353d575f80fd5b60208301965080955050604088013591508082111561355a575f80fd5b5061356788828901613192565b969995985093965092949392505050565b634e487b7160e01b5f52602160045260245ffd5b600381106135a857634e487b7160e01b5f52602160045260245ffd5b9052565b5f60a0820190506135be82845161358c565b67ffffffffffffffff60208401511660208301526001600160a01b036040840151166040830152606083015160608301526080830151608083015292915050565b5f805f60408486031215613611575f80fd5b833567ffffffffffffffff811115613627575f80fd5b61363386828701613192565b9094509250506020840135613647816130f6565b809150509250925092565b5f8060408385031215613663575f80fd5b823567ffffffffffffffff8082111561367a575f80fd5b818501915085601f83011261368d575f80fd5b8135602061369d613326836132e4565b82815260059290921b840181019181810190898411156136bb575f80fd5b948201945b838610156136e25785356136d3816130f6565b825294820194908201906136c0565b965050860135925050808211156136f7575f80fd5b5061370485828601613307565b9150509250929050565b5f815180845260208085019450602084015f5b8381101561373d57815187529582019590820190600101613721565b509495945050505050565b602081525f611268602083018461370e565b5f806040838503121561376b575f80fd5b8235613776816130f6565b9150602083013567ffffffffffffffff811115613791575f80fd5b6137048582860161339a565b803567ffffffffffffffff811681146137b4575f80fd5b919050565b5f80604083850312156137ca575f80fd5b823591506137da6020840161379d565b90509250929050565b602081016107b5828461358c565b5f60208284031215613801575f80fd5b8135611268816130f6565b604081525f61381e604083018561323f565b90506001600160a01b03831660208301529392505050565b5f805f60608486031215613848575f80fd5b83359250602084013591506040840135613647816130f6565b6001600160a01b0383168152604060208201525f610cd7604083018461323f565b5f805f805f8060c08789031215613897575f80fd5b863567ffffffffffffffff8111156138ad575f80fd5b6138b989828a0161339a565b96505060208701356138ca816130f6565b945060408701356138da816130f6565b935060608701356138ea816130f6565b9250608087013591506138ff60a0880161379d565b90509295509295509295565b5f806040838503121561391c575f80fd5b8235613927816130f6565b915060208301358015158114613187575f80fd5b5f806040838503121561394c575f80fd5b8235613957816130f6565b91506020830135613187816130f6565b5f805f805f60a0868803121561397b575f80fd5b8535613986816130f6565b94506020860135613996816130f6565b93506040860135925060608601359150608086013567ffffffffffffffff8111156139bf575f80fd5b6134818882890161339a565b600181811c908216806139df57607f821691505b6020821081036139fd57634e487b7160e01b5f52602260045260245ffd5b50919050565b5f60208284031215613a13575f80fd5b815167ffffffffffffffff811115613a29575f80fd5b8201601f81018413613a39575f80fd5b8051613a4761332682613373565b818152856020838501011115613a5b575f80fd5b8160208401602083015e5f91810160200191909152949350505050565b634e487b7160e01b5f52603260045260245ffd5b601f821115611dce57805f5260205f20601f840160051c81016020851015613ab15750805b601f840160051c820191505b818110156109eb575f8155600101613abd565b67ffffffffffffffff831115613ae857613ae861329f565b613afc83613af683546139cb565b83613a8c565b5f601f841160018114613b2d575f8515613b165750838201355b5f19600387901b1c1916600186901b1783556109eb565b5f83815260208120601f198716915b82811015613b5c5786850135825560209485019460019092019101613b3c565b5086821015613b78575f1960f88860031b161c19848701351681555b505060018560011b0183555050505050565b60408152826040820152828460608301375f606084830101525f6060601f19601f86011683010190506001600160a01b0383166020830152949350505050565b815167ffffffffffffffff811115613be457613be461329f565b613bf881613bf284546139cb565b84613a8c565b602080601f831160018114613c2b575f8415613c145750858301515b5f19600386901b1c1916600185901b178555612b49565b5f85815260208120601f198616915b82811015613c5957888601518255948401946001909101908401613c3a565b5085821015613c7657878501515f19600388901b60f8161c191681555b5050505050600190811b01905550565b634e487b7160e01b5f52601160045260245ffd5b5f63ffffffff808316818103613cb257613cb2613c86565b6001019392505050565b63ffffffff818116838216019080821115611ea257611ea2613c86565b604081525f613ceb604083018561323f565b905067ffffffffffffffff831660208301529392505050565b606081525f613d16606083018661323f565b90506001600160a01b038416602083015267ffffffffffffffff83166040830152949350505050565b634e487b7160e01b5f52600160045260245ffd5b808201808211156107b5576107b5613c86565b818103818111156107b5576107b5613c86565b5f6001600160a01b03808816835280871660208401525060a06040830152613da460a083018661370e565b8281036060840152613db6818661370e565b90508281036080840152613dca818561323f565b98975050505050505050565b5f60208284031215613de6575f80fd5b815161126881613134565b5f6001600160a01b03808816835280871660208401525084604083015283606083015260a0608083015261153560a083018461323f565b604081525f613e3a604083018561370e565b828103602084015261097f818561370e56fea264697066735822122053b1009d40ad9e892d8617f0723484c1d5020df4b8cab9beb6e5dc11774d55b064736f6c634300081900338888888888888888888888888888888888888888888888888888888888888888eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeef"

	// DefaultReverseRegistrarByteCodeHex is protocols/ens/defaultreverseregistrar/solidity's DefaultReverseRegistrar creation code (solc 0.8.26, 1000000 runs, paris), as deployed on Sepolia at 0x4F382928805ba0e23B30cFB75fC9E848e82DFD47.
	DefaultReverseRegistrarByteCodeHex = "0x6080604052348015600f57600080fd5b50601733601b565b606d565b600180546001600160a01b038381166001600160a01b0319831681179093556040519116919082907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e090600090a35050565b6114458061007c6000396000f3fe608060405234801561001057600080fd5b50600436106100be5760003560e01c8063c47f002711610076578063da8c229e1161005b578063da8c229e14610176578063e0dba60f14610199578063f2fde38b146101ac57600080fd5b8063c47f002714610150578063c91199411461016357600080fd5b80634ec3bd23116100a75780634ec3bd2314610100578063715018a6146101205780638da5cb5b1461012857600080fd5b8063012a67bc146100c357806301ffc9a7146100d8575b600080fd5b6100d66100d1366004610d5a565b6101bf565b005b6100eb6100e6366004610de9565b610252565b60405190151581526020015b60405180910390f35b61011361010e366004610e2b565b6102ae565b6040516100f79190610eb4565b6100d6610367565b60015460405173ffffffffffffffffffffffffffffffffffffffff90911681526020016100f7565b6100d661015e366004610ec7565b61037b565b6100d6610171366004610f09565b61038a565b6100eb610184366004610e2b565b60026020526000908152604090205460ff1681565b6100d66101a7366004610f6a565b61043e565b6100d66101ba366004610e2b565b6104d0565b600061022f3063012a67bc60e01b898989896040516020016101e696959493929190610fa1565b604051602081830303815290604052805190602001207f19457468657265756d205369676e6564204d6573736167653a0a3332000000006000908152601c91909152603c902090565b905061023e838389848a610587565b6102498786866107a0565b50505050505050565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f0c44feda0000000000000000000000000000000000000000000000000000000014806102a857506102a882610826565b92915050565b73ffffffffffffffffffffffffffffffffffffffff811660009081526020819052604090208054606091906102e29061103c565b80601f016020809104026020016040519081016040528092919081815260200182805461030e9061103c565b801561035b5780601f106103305761010080835404028352916020019161035b565b820191906000526020600020905b81548152906001019060200180831161033e57829003601f168201915b50505050509050919050565b61036f6108bd565b610379600061093e565b565b6103863383836107a0565b5050565b3360009081526002602052604090205460ff1661042e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602860248201527f436f6e74726f6c6c61626c653a2043616c6c6572206973206e6f74206120636f60448201527f6e74726f6c6c657200000000000000000000000000000000000000000000000060648201526084015b60405180910390fd5b6104398383836107a0565b505050565b6104466108bd565b73ffffffffffffffffffffffffffffffffffffffff821660008181526002602090815260409182902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001685151590811790915591519182527f4c97694570a07277810af7e5669ffd5f6a2d6b74b6e9a274b8b870fd5114cf87910160405180910390a25050565b6104d86108bd565b73ffffffffffffffffffffffffffffffffffffffff811661057b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f4f776e61626c653a206e6577206f776e657220697320746865207a65726f206160448201527f64647265737300000000000000000000000000000000000000000000000000006064820152608401610425565b6105848161093e565b50565b7f649264926492649264926492649264926492649264926492649264926492649285856105b56020826110be565b6105c1928892906110d1565b6105ca916110fb565b036106a3576040517f98ef1ed800000000000000000000000000000000000000000000000000000000815273164af34faf9879394370c7f09064127c043a35e9906398ef1ed89061062590869086908a908a90600401611180565b6020604051808303816000875af1158015610644573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061066891906111b6565b61069e576040517f8baa579f00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61071a565b6106e4838387878080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506109b592505050565b61071a576040517f8baa579f00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b42811015610754576040517f0819bdcd00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61076042610e106111d3565b811115610799576040517f5e4989ee00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b5050505050565b73ffffffffffffffffffffffffffffffffffffffff831660009081526020819052604090206107d082848361125c565b508273ffffffffffffffffffffffffffffffffffffffff167f8af7a4c7007a33f680904f3b64733396b730fef22d79555dee29801ca2e479a98383604051610819929190611376565b60405180910390a2505050565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f4ec3bd230000000000000000000000000000000000000000000000000000000014806102a857507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316146102a8565b60015473ffffffffffffffffffffffffffffffffffffffff163314610379576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e65726044820152606401610425565b6001805473ffffffffffffffffffffffffffffffffffffffff8381167fffffffffffffffffffffffff0000000000000000000000000000000000000000831681179093556040519116919082907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e090600090a35050565b60008373ffffffffffffffffffffffffffffffffffffffff163b600003610a3e576000806109e38585610a53565b50909250905060008160038111156109fd576109fd611392565b148015610a3557508573ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff16145b92505050610a4c565b610a49848484610aa0565b90505b9392505050565b60008060008351604103610a8d5760208401516040850151606086015160001a610a7f88828585610bee565b955095509550505050610a99565b50508151600091506002905b9250925092565b60008060008573ffffffffffffffffffffffffffffffffffffffff168585604051602401610acf9291906113c1565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167f1626ba7e0000000000000000000000000000000000000000000000000000000017905251610b5091906113da565b600060405180830381855afa9150503d8060008114610b8b576040519150601f19603f3d011682016040523d82523d6000602084013e610b90565b606091505b5091509150818015610ba457506020815110155b8015610be4575080517f1626ba7e0000000000000000000000000000000000000000000000000000000090610be290830160209081019084016113f6565b145b9695505050505050565b600080807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0841115610c295750600091506003905082610cde565b604080516000808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610c7d573d6000803e3d6000fd5b50506040517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0015191505073ffffffffffffffffffffffffffffffffffffffff8116610cd457506000925060019150829050610cde565b9250600091508190505b9450945094915050565b803573ffffffffffffffffffffffffffffffffffffffff81168114610d0c57600080fd5b919050565b60008083601f840112610d2357600080fd5b50813567ffffffffffffffff811115610d3b57600080fd5b602083019150836020828501011115610d5357600080fd5b9250929050565b60008060008060008060808789031215610d7357600080fd5b610d7c87610ce8565b955060208701359450604087013567ffffffffffffffff811115610d9f57600080fd5b610dab89828a01610d11565b909550935050606087013567ffffffffffffffff811115610dcb57600080fd5b610dd789828a01610d11565b979a9699509497509295939492505050565b600060208284031215610dfb57600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114610a4c57600080fd5b600060208284031215610e3d57600080fd5b610a4c82610ce8565b60005b83811015610e61578181015183820152602001610e49565b50506000910152565b60008151808452610e82816020860160208601610e46565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b602081526000610a4c6020830184610e6a565b60008060208385031215610eda57600080fd5b823567ffffffffffffffff811115610ef157600080fd5b610efd85828601610d11565b90969095509350505050565b600080600060408486031215610f1e57600080fd5b610f2784610ce8565b9250602084013567ffffffffffffffff811115610f4357600080fd5b610f4f86828701610d11565b9497909650939450505050565b801515811461058457600080fd5b60008060408385031215610f7d57600080fd5b610f8683610ce8565b91506020830135610f9681610f5c565b809150509250929050565b7fffffffffffffffffffffffffffffffffffffffff0000000000000000000000008760601b1681527fffffffff00000000000000000000000000000000000000000000000000000000861660148201527fffffffffffffffffffffffffffffffffffffffff0000000000000000000000008560601b16601882015283602c8201528183604c83013760009101604c0190815295945050505050565b600181811c9082168061105057607f821691505b602082108103611089577f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b50919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b818103818111156102a8576102a861108f565b600080858511156110e157600080fd5b838611156110ee57600080fd5b5050820193919092039150565b803560208310156102a8577fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff602084900360031b1b1692915050565b8183528181602085013750600060208284010152600060207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f840116840101905092915050565b73ffffffffffffffffffffffffffffffffffffffff85168152836020820152606060408201526000610be4606083018486611137565b6000602082840312156111c857600080fd5b8151610a4c81610f5c565b808201808211156102a8576102a861108f565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b601f82111561043957806000526020600020601f840160051c8101602085101561123c5750805b601f840160051c820191505b818110156107995760008155600101611248565b67ffffffffffffffff831115611274576112746111e6565b61128883611282835461103c565b83611215565b6000601f8411600181146112da57600085156112a45750838201355b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600387901b1c1916600186901b178355610799565b6000838152602090207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0861690835b828110156113295786850135825560209485019460019092019101611309565b5086821015611364577fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff60f88860031b161c19848701351681555b505060018560011b0183555050505050565b60208152600061138a602083018486611137565b949350505050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052602160045260246000fd5b82815260406020820152600061138a6040830184610e6a565b600082516113ec818460208701610e46565b9190910192915050565b60006020828403121561140857600080fd5b505191905056fea26469706673582212207fdc33b2df216c10d43030711fe3fa903734f24809efd3c18fae4e669c0608b364736f6c634300081a0033"

	// ERC7579AccountMockByteCodeHex is standards/erc7579/solidity/mocks/ERC7579AccountMock.sol (OpenZeppelin v5.7.0 AccountERC7579Hooked bound to EntryPoint v0.8; execute and module config only from the EntryPoint or itself),
	// constructor(validator, initData) installs the first validator; solc 0.8.35, 200 runs, no metadata.
	ERC7579AccountMockByteCodeHex = "0x608060405234801561000f575f5ffd5b50604051612b44380380612b4483398101604081905261002e91610652565b61003a60018383610041565b50506107db565b5f6100546005546001600160a01b031690565b905060606001600160a01b038216156100de5760405163d68f602560e01b81526001600160a01b0383169063d68f60259061009990339034905f9036906004016106aa565b5f604051808303815f875af11580156100b4573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f191682016040526100db91908101906106f1565b90505b6004850361013f576005546001600160a01b0316801561012257604051630c005e8d60e11b81526001600160a01b0390911660048201526024015b60405180910390fd5b50600580546001600160a01b0319166001600160a01b0386161790555b61014a8585856101ba565b6001600160a01b038216156101b357604051630b9dfbed60e11b81526001600160a01b0383169063173bf7da9061018590849060040161072a565b5f604051808303815f87803b15801561019c575f5ffd5b505af11580156101ae573d5f5f3e3d5ffd5b505050505b5050505050565b6101c383610422565b83906101e5576040516360fa2b2360e01b815260040161011991815260200190565b5060405163ecd0596160e01b8152600481018490526001600160a01b0383169063ecd0596190602401602060405180830381865afa158015610229573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061024d919061075f565b8383909161028057604051638f89476f60e01b815260048101929092526001600160a01b03166024820152604401610119565b5050600183036102ce576102945f8361043c565b838390916102c7576040516395d48a5b60e01b815260048101929092526001600160a01b03166024820152604401610119565b5050610382565b600283036102e15761029460028361043c565b60038303610382575f6102f382610457565b6001600160e01b031982165f90815260046020526040902054909350909150849084906001600160a01b03161561034f576040516395d48a5b60e01b815260048101929092526001600160a01b03166024820152604401610119565b50506001600160e01b0319165f90815260046020526040902080546001600160a01b0319166001600160a01b0384161790555b6040516306d61fe760e41b81526001600160a01b03831690636d61fe70906103ae90849060040161072a565b5f604051808303815f87803b1580156103c5575f5ffd5b505af11580156103d7573d5f5f3e3d5ffd5b5050604080518681526001600160a01b03861660208201527fd21d0b289f126c4b473ea641963e766833c2f13866e4ff480abd787c100ef123935001905060405180910390a1505050565b5f6004821480610436575061043682610499565b92915050565b5f610450836001600160a01b0384166104b6565b9392505050565b5f6060600383511161047c5760405163fa29871160e01b815260040160405180910390fd5b6104858361077e565b610490846004610502565b91509150915091565b5f60018214806104a95750600282145b8061043657505060031490565b5f8181526001830160205260408120546104fb57508154600181810184555f848152602080822090930184905584548482528286019093526040902091909155610436565b505f610436565b60606104508383855161051660201b60201c565b60606105298285516105a660201b60201c565b915061053f83835f828218828410028218610450565b92505f61054c84846107bc565b6001600160401b03811115610563576105636105b5565b6040519080825280601f01601f19166020018201604052801561058d576020820181803683370190505b509050838303846020870101602083015e949350505050565b5f828218828410028218610450565b634e487b7160e01b5f52604160045260245ffd5b5f82601f8301126105d8575f5ffd5b81516001600160401b038111156105f1576105f16105b5565b604051601f8201601f19908116603f011681016001600160401b038111828210171561061f5761061f6105b5565b604052818152838201602001851015610636575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f60408385031215610663575f5ffd5b82516001600160a01b0381168114610679575f5ffd5b60208401519092506001600160401b03811115610694575f5ffd5b6106a0858286016105c9565b9150509250929050565b6001600160a01b0385168152602081018490526060604082018190528101829052818360808301375f818301608090810191909152601f909201601f191601019392505050565b5f60208284031215610701575f5ffd5b81516001600160401b03811115610716575f5ffd5b610722848285016105c9565b949350505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f6020828403121561076f575f5ffd5b81518015158114610450575f5ffd5b805160208201516001600160e01b03198116919060048210156107b5576001600160e01b0319600483900360031b81901b82161692505b5050919050565b8181038181111561043657634e487b7160e01b5f52601160045260245ffd5b61235c806107e85f395ff3fe6080604052600436106100e0575f3560e01c8063a71763a81161007e578063d087d28811610058578063d087d2881461028e578063d691c964146102a2578063e9ae5c53146102c2578063f2dc691d146102d5576100e7565b8063a71763a81461022a578063b0d691fe14610249578063d03c79141461026f576100e7565b80633e1b0812116100ba5780633e1b0812146101985780637f5a7c7b146101b75780639517e29f146101e85780639cfd7cff14610209576100e7565b8063112d3a7d146100ff5780631626ba7e1461013357806319822f7c1461016b576100e7565b366100e757005b5f3660606100f36102f4565b80519350602001915050f35b34801561010a575f5ffd5b5061011e610119366004611cac565b61040b565b60405190151581526020015b60405180910390f35b34801561013e575f5ffd5b5061015261014d366004611d02565b610446565b6040516001600160e01b0319909116815260200161012a565b348015610176575f5ffd5b5061018a610185366004611d4a565b610506565b60405190815260200161012a565b3480156101a3575f5ffd5b5061018a6101b2366004611d99565b610533565b3480156101c2575f5ffd5b506005546001600160a01b03165b6040516001600160a01b03909116815260200161012a565b3480156101f3575f5ffd5b50610207610202366004611cac565b6105c6565b005b348015610214575f5ffd5b5061021d610614565b60405161012a9190611ded565b348015610235575f5ffd5b50610207610244366004611cac565b610634565b348015610254575f5ffd5b50734337084d9e255ff0702461cf8895ce9e3b5ff1086101d0565b34801561027a575f5ffd5b5061011e610289366004611dff565b61067c565b348015610299575f5ffd5b5061018a6106ec565b6102b56102b0366004611d02565b6106fb565b60405161012a9190611e16565b6102076102d0366004611d02565b610725565b3480156102e0575f5ffd5b5061011e6102ef366004611dff565b610738565b60605f6103096005546001600160a01b031690565b905060606001600160a01b038216156103935760405163d68f602560e01b81526001600160a01b0383169063d68f60259061034e90339034905f903690600401611ea1565b5f604051808303815f875af1158015610369573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f191682016040526103909190810190611edc565b90505b61039b61074c565b92506001600160a01b0382161561040657604051630b9dfbed60e11b81526001600160a01b0383169063173bf7da906103d8908490600401611ded565b5f604051808303815f87803b1580156103ef575f5ffd5b505af1158015610401573d5f5f3e3d5ffd5b505050505b505090565b5f60048514801561042957506005546001600160a01b038581169116145b8061043b575061043b858585856107f8565b90505b949350505050565b5f601482106104f4575f365f61045c868661088f565b919450925090506104706001845f8061040b565b156104f057604051637aa8f17760e11b81526001600160a01b0384169063f551e2ee906104a79033908b9087908790600401611ea1565b602060405180830381865afa9250505080156104e0575060408051601f3d908101601f191682019092526104dd91810190611f8f565b60015b156104f05793506104ff92505050565b5050505b506001600160e01b03195b9392505050565b5f61050f6108b9565b5f6105288585610523610100830183611fb6565b6108fc565b905061043e836109a3565b5f734337084d9e255ff0702461cf8895ce9e3b5ff108604051631aab3f0d60e11b81523060048201526001600160c01b03841660248201526001600160a01b0391909116906335567e1a90604401602060405180830381865afa15801561059c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906105c09190611ff9565b92915050565b6105ce6109c6565b61060e848484848080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250610a1d92505050565b50505050565b606060405180606001604052806033815260200161232960339139905090565b61063c6109c6565b61060e848484848080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250610b9192505050565b5f5f5f61068884610c98565b50509150915061069b825f60f81b610cd6565b806106af57506106af82600160f81b610cd6565b806106c757506106c7826001600160f81b0319610cd6565b801561043e57506106d8815f610cd6565b8061043e575061043e81600160f81b610cd6565b5f6106f65f610533565b905090565b606060025f8061070d83338484610ce8565b610718878787610d2f565b93505b5050509392505050565b61072d6109c6565b61060e838383610d2f565b5f60048214806105c057506105c082610e4d565b60605f6107635f356001600160e01b031916610e6a565b90506001600160e01b03195f35166001600160a01b0382166107aa5760405163af5a720360e01b81526001600160e01b031990911660048201526024015b60405180910390fd5b506107d981345f36336040516020016107c593929190612010565b604051602081830303815290604052610e8e565b156107ec576107e6610ea3565b91505090565b6107f4610ebc565b5090565b5f600185036108125761080b5f85610ec7565b905061043e565b600285036108255761080b600285610ec7565b600385036108855760038211801561080b57506001600160a01b03841660045f61085182828789612031565b61085a91612058565b6001600160e01b031916815260208101919091526040015f20546001600160a01b031614905061043e565b505f949350505050565b5f368161089c848661208e565b60601c6108ac8560148189612031565b9250925092509250925092565b33734337084d9e255ff0702461cf8895ce9e3b5ff10881146108f957604051637cf8632b60e01b81526001600160a01b03821660048201526024016107a1565b50565b5f5f61090786610ee8565b90506109166001825f8061040b565b61092b5761092686868686610f00565b610999565b604051639700320360e01b81526001600160a01b038216906397003203906109599089908990600401612106565b6020604051808303815f875af1158015610975573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906109999190611ff9565b9695505050505050565b80156108f9576109c2338260405180602001604052805f815250610e8e565b5050565b333081148015906109f457506001600160a01b038116734337084d9e255ff0702461cf8895ce9e3b5ff10814155b156108f957604051637cf8632b60e01b81526001600160a01b03821660048201526024016107a1565b5f610a306005546001600160a01b031690565b905060606001600160a01b03821615610aba5760405163d68f602560e01b81526001600160a01b0383169063d68f602590610a7590339034905f903690600401611ea1565b5f604051808303815f875af1158015610a90573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f19168201604052610ab79190810190611edc565b90505b60048503610b16576005546001600160a01b03168015610af957604051630c005e8d60e11b81526001600160a01b0390911660048201526024016107a1565b50600580546001600160a01b0319166001600160a01b0386161790555b610b21858585610f08565b6001600160a01b03821615610b8a57604051630b9dfbed60e11b81526001600160a01b0383169063173bf7da90610b5c908490600401611ded565b5f604051808303815f87803b158015610b73575f5ffd5b505af1158015610b85573d5f5f3e3d5ffd5b505050505b5050505050565b5f610ba46005546001600160a01b031690565b905060606001600160a01b03821615610c2e5760405163d68f602560e01b81526001600160a01b0383169063d68f602590610be990339034905f903690600401611ea1565b5f604051808303815f875af1158015610c04573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f19168201604052610c2b9190810190611edc565b90505b60048503610c8d57600554859085906001600160a01b03808316911614610c7a57604051631343d68d60e01b815260048101929092526001600160a01b031660248201526044016107a1565b5050600580546001600160a01b03191690555b610b21858585611171565b5f5f5f5f610ca6855f611336565b610cb1866001611336565b610cbc87600661136e565b610cc788600a6113a6565b93509350935093509193509193565b6001600160f81b031990811691161490565b610cf48484848461040b565b84849091610d2757604051631343d68d60e01b815260048101929092526001600160a01b031660248201526044016107a1565b505050505050565b60605f610d446005546001600160a01b031690565b905060606001600160a01b03821615610dce5760405163d68f602560e01b81526001600160a01b0383169063d68f602590610d8990339034905f903690600401611ea1565b5f604051808303815f875af1158015610da4573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f19168201604052610dcb9190810190611edc565b90505b610dd98686866113e1565b92506001600160a01b03821615610e4457604051630b9dfbed60e11b81526001600160a01b0383169063173bf7da90610e16908490600401611ded565b5f604051808303815f87803b158015610e2d575f5ffd5b505af1158015610e3f573d5f5f3e3d5ffd5b505050505b50509392505050565b5f6001821480610e5d5750600282145b806105c057505060031490565b6001600160e01b0319165f908152600460205260409020546001600160a01b031690565b5f5f5f83516020850186885af1949350505050565b6040513d81523d5f602083013e3d602001810160405290565b6040513d5f823e3d81fd5b6001600160a01b0381165f90815260018301602052604081205415156104ff565b5f610ef760208301358261147f565b60601c92915050565b5f600161043b565b610f1183610738565b8390610f33576040516360fa2b2360e01b81526004016107a191815260200190565b5060405163ecd0596160e01b8152600481018490526001600160a01b0383169063ecd0596190602401602060405180830381865afa158015610f77573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610f9b9190612209565b83839091610fce57604051638f89476f60e01b815260048101929092526001600160a01b031660248201526044016107a1565b50506001830361101c57610fe25f836114b7565b83839091611015576040516395d48a5b60e01b815260048101929092526001600160a01b031660248201526044016107a1565b50506110d0565b6002830361102f57610fe26002836114b7565b600383036110d0575f611041826114cb565b6001600160e01b031982165f90815260046020526040902054909350909150849084906001600160a01b03161561109d576040516395d48a5b60e01b815260048101929092526001600160a01b031660248201526044016107a1565b50506001600160e01b0319165f90815260046020526040902080546001600160a01b0319166001600160a01b0384161790555b6040516306d61fe760e41b81526001600160a01b03831690636d61fe70906110fc908490600401611ded565b5f604051808303815f87803b158015611113575f5ffd5b505af1158015611125573d5f5f3e3d5ffd5b5050604080518681526001600160a01b03861660208201527fd21d0b289f126c4b473ea641963e766833c2f13866e4ff480abd787c100ef12393500190505b60405180910390a1505050565b61117a83610738565b839061119c576040516360fa2b2360e01b81526004016107a191815260200190565b50600183036111e9576111af5f8361150d565b838390916111e257604051631343d68d60e01b815260048101929092526001600160a01b031660248201526044016107a1565b505061129e565b600283036111fc576111af60028361150d565b6003830361129e575f61120e826114cb565b925090506001600160a01b03831661122582610e6a565b6001600160a01b031614801561124357506001600160a01b03831615155b8484909161127657604051631343d68d60e01b815260048101929092526001600160a01b031660248201526044016107a1565b50506001600160e01b0319165f90815260046020526040902080546001600160a01b03191690555b604051638a91b0e360e01b81526001600160a01b03831690638a91b0e3906112ca908490600401611ded565b5f604051808303815f87803b1580156112e1575f5ffd5b505af11580156112f3573d5f5f3e3d5ffd5b5050604080518681526001600160a01b03861660208201527f341347516a9de374859dfda710fa4828b2d48cb57d4fbe4c1149612b8e02276e9350019050611164565b5f601f8260ff16111561135c57604051631dd4bb1b60e11b815260040160405180910390fd5b506008021b6001600160f81b03191690565b5f601c8260ff16111561139457604051631dd4bb1b60e11b815260040160405180910390fd5b506008021b6001600160e01b03191690565b5f600a8260ff1611156113cc57604051631dd4bb1b60e11b815260040160405180910390fd5b506008021b69ffffffffffffffffffff191690565b60605f5f6113ee86610c98565b505091509150611401825f60f81b610cd6565b1561141a57611411858583611521565b925050506104ff565b61142882600160f81b610cd6565b156114385761141185858361159d565b61144a826001600160f81b0319610cd6565b1561145a576114118585836116c4565b6040516358df354b60e11b81526001600160f81b0319831660048201526024016107a1565b5f600c8260ff1611156114a557604051631dd4bb1b60e11b815260040160405180910390fd5b506008021b6001600160601b03191690565b5f6104ff836001600160a01b03841661173a565b5f606060038351116114f05760405163fa29871160e01b815260040160405180910390fd5b6114f983612228565b611504846004611786565b91509150915091565b5f6104ff836001600160a01b038416611794565b60605f5f365f611531888861187e565b6040805160018082528183019092529498509296509094509250816020015b60608152602001906001900390816115505790505094506115755f87868686866118c2565b855f8151811061158757611587612266565b6020026020010181905250505050509392505050565b6060365f6115ab8686611954565b90925090508067ffffffffffffffff8111156115c9576115c9611ec8565b6040519080825280602002602001820160405280156115fc57816020015b60608152602001906001900390816115e75790505b5092505f5b8181101561071b5761169f818685858581811061162057611620612266565b9050602002810190611632919061227a565b611640906020810190612298565b86868681811061165257611652612266565b9050602002810190611664919061227a565b6020013587878781811061167a5761167a612266565b905060200281019061168c919061227a565b61169a906040810190611fb6565b6118c2565b8482815181106116b1576116b1612266565b6020908102919091010152600101611601565b60605f365f6116d38787611a1a565b6040805160018082528183019092529396509194509250816020015b60608152602001906001900390816116ef5790505093506117135f86858585611a44565b845f8151811061172557611725612266565b60200260200101819052505050509392505050565b5f81815260018301602052604081205461177f57508154600181810184555f8481526020808220909301849055845484825282860190935260409020919091556105c0565b505f6105c0565b60606104ff83838551611ad2565b5f818152600183016020526040812054801561186e575f6117b66001836122b1565b85549091505f906117c9906001906122b1565b9050808214611828575f865f0182815481106117e7576117e7612266565b905f5260205f200154905080875f01848154811061180757611807612266565b5f918252602080832090910192909255918252600188019052604090208390555b8554869080611839576118396122d0565b600190038181905f5260205f20015f90559055856001015f8681526020019081526020015f205f9055600193505050506105c0565b5f9150506105c0565b5092915050565b5f80368161188c858761208e565b60601c935061189f603460148789612031565b6118a8916122e4565b92506118b78560348189612031565b949793965094505050565b60605f806001600160a01b038716156118db57866118dd565b305b6001600160a01b03168686866040516118f7929190612301565b5f6040518083038185875af1925050503d805f8114611931576040519150601f19603f3d011682016040523d82523d5f602084013e611936565b606091505b509150915061194789898484611b53565b9998505050505050505050565b365f8260208110156119795760405163eb0bcc5d60e01b815260040160405180910390fd5b5f6119876020828789612031565b611990916122e4565b9050601f1982018111156119b75760405163eb0bcc5d60e01b815260040160405180910390fd5b5f6119c76020830183888a612031565b6119d0916122e4565b905067ffffffffffffffff8111806119ef575080602002602083850303105b15611a0d5760405163eb0bcc5d60e01b815260040160405180910390fd5b9501602001959350505050565b5f3681611a27848661208e565b60601c9250611a398460148188612031565b915091509250925092565b60605f806001600160a01b03861615611a5d5785611a5f565b305b6001600160a01b03168585604051611a78929190612301565b5f60405180830381855af49150503d805f8114611ab0576040519150601f19603f3d011682016040523d82523d5f602084013e611ab5565b606091505b5091509150611ac688888484611b53565b98975050505050505050565b6060611adf828551611bf8565b9150611aeb8383611bf8565b92505f611af884846122b1565b67ffffffffffffffff811115611b1057611b10611ec8565b6040519080825280601f01601f191660200182016040528015611b3a576020820181803683370190505b509050838303846020870101602083015e949350505050565b6060611b5f845f610cd6565b15611b7457611b6e8383611c07565b50611bf0565b611b8284600160f81b610cd6565b15611bcb5782611bc6577f2eea2f51f83910481f4b5ba28b7003a6e045d4b59f67dfff8d4c9011940500898583604051611bbd929190612310565b60405180910390a15b611bf0565b6040516323a2408560e01b81526001600160f81b0319851660048201526024016107a1565b509392505050565b5f8282188284100282186104ff565b60608215611c165750806105c0565b815115611c2b57611c2682611c44565b6105c0565b60405163d6bda27560e01b815260040160405180910390fd5b805160208201fd5b80356001600160a01b0381168114611c62575f5ffd5b919050565b5f5f83601f840112611c77575f5ffd5b50813567ffffffffffffffff811115611c8e575f5ffd5b602083019150836020828501011115611ca5575f5ffd5b9250929050565b5f5f5f5f60608587031215611cbf575f5ffd5b84359350611ccf60208601611c4c565b9250604085013567ffffffffffffffff811115611cea575f5ffd5b611cf687828801611c67565b95989497509550505050565b5f5f5f60408486031215611d14575f5ffd5b83359250602084013567ffffffffffffffff811115611d31575f5ffd5b611d3d86828701611c67565b9497909650939450505050565b5f5f5f60608486031215611d5c575f5ffd5b833567ffffffffffffffff811115611d72575f5ffd5b84016101208187031215611d84575f5ffd5b95602085013595506040909401359392505050565b5f60208284031215611da9575f5ffd5b81356001600160c01b03811681146104ff575f5ffd5b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f6104ff6020830184611dbf565b5f60208284031215611e0f575f5ffd5b5035919050565b5f602082016020835280845180835260408501915060408160051b8601019250602086015f5b82811015611e6d57603f19878603018452611e58858351611dbf565b94506020938401939190910190600101611e3c565b50929695505050505050565b81835281816020850137505f828201602090810191909152601f909101601f19169091010190565b60018060a01b0385168152836020820152606060408201525f610999606083018486611e79565b634e487b7160e01b5f52604160045260245ffd5b5f60208284031215611eec575f5ffd5b815167ffffffffffffffff811115611f02575f5ffd5b8201601f81018413611f12575f5ffd5b805167ffffffffffffffff811115611f2c57611f2c611ec8565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715611f5b57611f5b611ec8565b604052818152828201602001861015611f72575f5ffd5b8160208401602083015e5f91810160200191909152949350505050565b5f60208284031215611f9f575f5ffd5b81516001600160e01b0319811681146104ff575f5ffd5b5f5f8335601e19843603018112611fcb575f5ffd5b83018035915067ffffffffffffffff821115611fe5575f5ffd5b602001915036819003821315611ca5575f5ffd5b5f60208284031215612009575f5ffd5b5051919050565b8284823760609190911b6001600160601b0319169101908152601401919050565b5f5f8585111561203f575f5ffd5b8386111561204b575f5ffd5b5050820193919092039150565b80356001600160e01b03198116906004841015611877576001600160e01b031960049490940360031b84901b1690921692915050565b80356001600160601b03198116906014841015611877576001600160601b031960149490940360031b84901b1690921692915050565b5f5f8335601e198436030181126120d9575f5ffd5b830160208101925035905067ffffffffffffffff8111156120f8575f5ffd5b803603821315611ca5575f5ffd5b604081526121276040820161211a85611c4c565b6001600160a01b03169052565b602083013560608201525f61213f60408501856120c4565b610120608085015261215661016085018284611e79565b91505061216660608601866120c4565b848303603f190160a086015261217d838284611e79565b608088013560c08781019190915260a089013560e080890191909152908901356101008801529093506121b5925087019050866120c4565b848303603f19016101208601526121cd838284611e79565b925050506121df6101008601866120c4565b848303603f19016101408601526121f7838284611e79565b93505050508260208301529392505050565b5f60208284031215612219575f5ffd5b815180151581146104ff575f5ffd5b805160208201516001600160e01b031981169190600482101561225f576001600160e01b0319600483900360031b81901b82161692505b5050919050565b634e487b7160e01b5f52603260045260245ffd5b5f8235605e1983360301811261228e575f5ffd5b9190910192915050565b5f602082840312156122a8575f5ffd5b6104ff82611c4c565b818103818111156105c057634e487b7160e01b5f52601160045260245ffd5b634e487b7160e01b5f52603160045260245ffd5b803560208310156105c0575f19602084900360031b1b1692915050565b818382375f9101908152919050565b828152604060208201525f61043e6040830184611dbf56fe406f70656e7a657070656c696e2f636f6e7472616374732e4163636f756e7445524337353739486f6f6b65642e76312e302e30"

	// ERC7579ValidatorMockByteCodeHex is standards/erc7579/solidity/mocks/ERC7579ValidatorMock.sol: one ECDSA signer per account over raw hashes, onInstall(signer as 20 bytes); no constructor; solc 0.8.35, 200 runs, no metadata.
	ERC7579ValidatorMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506106448061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610060575f3560e01c80636d61fe7014610064578063736c0d5b146100795780638a91b0e3146100be57806397003203146100d1578063ecd05961146100f2578063f551e2ee14610116575b5f5ffd5b610077610072366004610479565b610142565b005b6100a16100873660046104d3565b5f602081905290815260409020546001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b6100776100cc366004610479565b6101f7565b6100e46100df3660046104ec565b610259565b6040519081526020016100b5565b610106610100366004610533565b60011490565b60405190151581526020016100b5565b61012961012436600461054a565b610286565b6040516001600160e01b031990911681526020016100b5565b335f818152602081905260409020546001600160a01b03161561018957604051633090a45360e21b81526001600160a01b0390911660048201526024015b60405180910390fd5b506014811480156101a657505f6101a082846105a0565b60601c14155b6101c35760405163a94f7e9f60e01b815260040160405180910390fd5b6101cd81836105a0565b335f90815260208190526040902080546001600160a01b03191660609290921c9190911790555050565b335f818152602081905260409020546001600160a01b03166102385760405163366a7a4960e21b81526001600160a01b039091166004820152602401610180565b5050335f90815260208190526040902080546001600160a01b031916905550565b5f610272338361026d6101008701876105ed565b6102b7565b61027d57600161027f565b5f5b9392505050565b5f610293338585856102b7565b6102a5576001600160e01b03196102ae565b630b135d3f60e11b5b95945050505050565b5f5f5f6102c5868686610325565b5090925090505f8160038111156102de576102de610630565b1480156102f357506001600160a01b03821615155b801561031a57506001600160a01b038088165f908152602081905260409020548382169116145b979650505050505050565b5f80806041849003610359578435602086013560408701355f1a61034b8982858561036c565b955095509550505050610363565b505f915060029050825b93509350939050565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a08411156103a557505f9150600390508261042a565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa1580156103f6573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b03811661042157505f92506001915082905061042a565b92505f91508190505b9450945094915050565b5f5f83601f840112610444575f5ffd5b50813567ffffffffffffffff81111561045b575f5ffd5b602083019150836020828501011115610472575f5ffd5b9250929050565b5f5f6020838503121561048a575f5ffd5b823567ffffffffffffffff8111156104a0575f5ffd5b6104ac85828601610434565b90969095509350505050565b80356001600160a01b03811681146104ce575f5ffd5b919050565b5f602082840312156104e3575f5ffd5b61027f826104b8565b5f5f604083850312156104fd575f5ffd5b823567ffffffffffffffff811115610513575f5ffd5b83016101208186031215610525575f5ffd5b946020939093013593505050565b5f60208284031215610543575f5ffd5b5035919050565b5f5f5f5f6060858703121561055d575f5ffd5b610566856104b8565b935060208501359250604085013567ffffffffffffffff811115610588575f5ffd5b61059487828801610434565b95989497509550505050565b80356bffffffffffffffffffffffff1981169060148410156105e6576bffffffffffffffffffffffff196bffffffffffffffffffffffff198560140360031b1b82161691505b5092915050565b5f5f8335601e19843603018112610602575f5ffd5b83018035915067ffffffffffffffff82111561061c575f5ffd5b602001915036819003821315610472575f5ffd5b634e487b7160e01b5f52602160045260245ffd"

	// ERC7579ExecutorMockByteCodeHex is standards/erc7579/solidity/mocks/ERC7579ExecutorMock.sol: execute(account, mode, executionCalldata) by the account's operator, onInstall(operator as 20 bytes); no constructor; solc 0.8.35, 200 runs, no metadata.
	ERC7579ExecutorMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506106d18061001c5f395ff3fe608060405260043610610049575f3560e01c806313e7c9d81461004d5780636d61fe701461009e5780638a91b0e3146100bf578063d80892cd146100de578063ecd05961146100fe575b5f5ffd5b348015610058575f5ffd5b5061008161006736600461034d565b5f602081905290815260409020546001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b3480156100a9575f5ffd5b506100bd6100b83660046103b2565b61012e565b005b3480156100ca575f5ffd5b506100bd6100d93660046103b2565b6101e3565b6100f16100ec3660046103f1565b610245565b6040516100959190610447565b348015610109575f5ffd5b5061011e6101183660046104cb565b60021490565b6040519015158152602001610095565b335f818152602081905260409020546001600160a01b031615610175576040516396f1314960e01b81526001600160a01b0390911660048201526024015b60405180910390fd5b5060148114801561019257505f61018c82846104e2565b60601c14155b6101af57604051630b8d45f960e31b815260040160405180910390fd5b6101b981836104e2565b335f90815260208190526040902080546001600160a01b03191660609290921c9190911790555050565b335f818152602081905260409020546001600160a01b031661022457604051636330f78960e11b81526001600160a01b03909116600482015260240161016c565b5050335f90815260208190526040902080546001600160a01b031916905550565b6001600160a01b038481165f90815260208190526040902054606091161580159061028857506001600160a01b038581165f908152602081905260409020541633145b33906102b35760405163e1c14d0960e01b81526001600160a01b03909116600482015260240161016c565b506040516335a4725960e21b81526001600160a01b0386169063d691c9649034906102e69088908890889060040161052f565b5f6040518083038185885af1158015610301573d5f5f3e3d5ffd5b50505050506040513d5f823e601f3d908101601f1916820160405261032991908101906105a9565b95945050505050565b80356001600160a01b0381168114610348575f5ffd5b919050565b5f6020828403121561035d575f5ffd5b61036682610332565b9392505050565b5f5f83601f84011261037d575f5ffd5b50813567ffffffffffffffff811115610394575f5ffd5b6020830191508360208285010111156103ab575f5ffd5b9250929050565b5f5f602083850312156103c3575f5ffd5b823567ffffffffffffffff8111156103d9575f5ffd5b6103e58582860161036d565b90969095509350505050565b5f5f5f5f60608587031215610404575f5ffd5b61040d85610332565b935060208501359250604085013567ffffffffffffffff81111561042f575f5ffd5b61043b8782880161036d565b95989497509550505050565b5f602082016020835280845180835260408501915060408160051b8601019250602086015f5b828110156104bf57603f19878603018452815180518087528060208301602089015e5f602082890101526020601f19601f8301168801019650505060208201915060208401935060018101905061046d565b50929695505050505050565b5f602082840312156104db575f5ffd5b5035919050565b80356bffffffffffffffffffffffff198116906014841015610528576bffffffffffffffffffffffff196bffffffffffffffffffffffff198560140360031b1b82161691505b5092915050565b83815260406020820152816040820152818360608301375f818301606090810191909152601f909201601f1916010192915050565b634e487b7160e01b5f52604160045260245ffd5b604051601f8201601f1916810167ffffffffffffffff811182821017156105a1576105a1610564565b604052919050565b5f602082840312156105b9575f5ffd5b815167ffffffffffffffff8111156105cf575f5ffd5b8201601f810184136105df575f5ffd5b805167ffffffffffffffff8111156105f9576105f9610564565b8060051b61060960208201610578565b91825260208184018101929081019087841115610624575f5ffd5b6020850192505b838310156106c657825167ffffffffffffffff811115610649575f5ffd5b8501603f81018913610659575f5ffd5b602081015167ffffffffffffffff81111561067657610676610564565b610689601f8201601f1916602001610578565b8181526040838301018b101561069d575f5ffd5b8160408401602083015e5f6020838301015280855250505060208201915060208301925061062b565b97965050505050505056"

	// ERC7579HookMockByteCodeHex is standards/erc7579/solidity/mocks/ERC7579HookMock.sol: logs PreCheck(account, msgSender, value, selector) and PostCheck(account, hookData), hookData = abi.encode(check count); no constructor; solc 0.8.35, 200 runs, no metadata.
	ERC7579HookMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506104e48061001c5f395ff3fe608060405234801561000f575f5ffd5b506004361061007a575f3560e01c80638a91b0e3116100585780638a91b0e3146100d8578063d68f6025146100eb578063ecd059611461010b578063f02900bf1461012f575f5ffd5b8063173bf7da1461007e57806327fff0db146100935780636d61fe70146100c5575b5f5ffd5b61009161008c36600461033e565b610151565b005b6100b26100a1366004610398565b60016020525f908152604090205481565b6040519081526020015b60405180910390f35b6100916100d336600461033e565b610198565b6100916100e636600461033e565b6101f7565b6100fe6100f93660046103b8565b610250565b6040516100bc919061040e565b61011f610119366004610443565b60041490565b60405190151581526020016100bc565b61011f61013d366004610398565b5f6020819052908152604090205460ff1681565b336001600160a01b03167f743d6274804746fab46f6a66744effc3ddaab2472a2e51aeb41165f5ef573a52838360405161018c92919061045a565b60405180910390a25050565b335f8181526020819052604090205460ff16156101d9576040516304751e7160e51b81526001600160a01b0390911660048201526024015b60405180910390fd5b5050335f908152602081905260409020805460ff1916600117905550565b335f8181526020819052604090205460ff16610235576040516001620397ed60e51b031981526001600160a01b0390911660048201526024016101d0565b5050335f908152602081905260409020805460ff1916905550565b6060337fea3dda3cc5a8eb72707a8f78d3126291f16fd6a0528e590e1e8685acb9973d9b86866102808688610488565b604080516001600160a01b03909416845260208401929092526001600160e01b0319169082015260600160405180910390a2335f90815260016020526040812080549091906102ce906104c0565b9182905550604080516020810192909252016040516020818303038152906040529050949350505050565b5f5f83601f840112610309575f5ffd5b50813567ffffffffffffffff811115610320575f5ffd5b602083019150836020828501011115610337575f5ffd5b9250929050565b5f5f6020838503121561034f575f5ffd5b823567ffffffffffffffff811115610365575f5ffd5b610371858286016102f9565b90969095509350505050565b80356001600160a01b0381168114610393575f5ffd5b919050565b5f602082840312156103a8575f5ffd5b6103b18261037d565b9392505050565b5f5f5f5f606085870312156103cb575f5ffd5b6103d48561037d565b935060208501359250604085013567ffffffffffffffff8111156103f6575f5ffd5b610402878288016102f9565b95989497509550505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f60208284031215610453575f5ffd5b5035919050565b60208152816020820152818360408301375f818301604090810191909152601f909201601f19160101919050565b80356001600160e01b031981169060048410156104b9576001600160e01b0319600485900360031b81901b82161691505b5092915050565b5f600182016104dd57634e487b7160e01b5f52601160045260245ffd5b506001019056"

	// ERC7579FallbackMockByteCodeHex is standards/erc7579/solidity/mocks/ERC7579FallbackMock.sol: whoCalled() returns (account, ERC-2771 sender), fail() reverts, supportsInterface answers for the account; no constructor; solc 0.8.35, 200 runs, no metadata.
	ERC7579FallbackMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506103278061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610060575f3560e01c806301ffc9a7146100645780636d61fe701461008c57806371f7b4c3146100a05780638a91b0e31461008c578063a9cc4718146100c8578063ecd05961146100d0575b5f5ffd5b6100776100723660046101e1565b6100e4565b60405190151581526020015b60405180910390f35b61009e61009a36600461020f565b5050565b005b6100a861016b565b604080516001600160a01b03938416815292909116602083015201610083565b61009e61017e565b6100776100de36600461027d565b60031490565b5f6301ffc9a760e01b6001600160e01b03198316148061011457506001600160e01b03198216630b135d3f60e11b145b8061012f57506001600160e01b03198216633f3f953760e01b145b8061014a57506001600160e01b03198216635f0eb67b60e11b145b8061016557506001600160e01b03198216631196dda560e11b145b92915050565b5f5f336101766101b7565b915091509091565b336101876101b7565b604051630c03d3fb60e11b81526001600160a01b0392831660048201529116602482015260440160405180910390fd5b5f80366101c5601482610294565b6101d09282906102b3565b6101d9916102da565b60601c905090565b5f602082840312156101f1575f5ffd5b81356001600160e01b031981168114610208575f5ffd5b9392505050565b5f5f60208385031215610220575f5ffd5b823567ffffffffffffffff811115610236575f5ffd5b8301601f81018513610246575f5ffd5b803567ffffffffffffffff81111561025c575f5ffd5b85602082840101111561026d575f5ffd5b6020919091019590945092505050565b5f6020828403121561028d575f5ffd5b5035919050565b8181038181111561016557634e487b7160e01b5f52601160045260245ffd5b5f5f858511156102c1575f5ffd5b838611156102cd575f5ffd5b5050820193919092039150565b80356bffffffffffffffffffffffff198116906014841015610320576bffffffffffffffffffffffff196bffffffffffffffffffffffff198560140360031b1b82161691505b509291505056"

	// ERC7579TargetMockByteCodeHex is standards/erc7579/solidity/mocks/ERC7579TargetMock.sol: hit(tag) logs Hit(sender, self, value, tag) and returns tag*2, fail(tag) reverts; no constructor; solc 0.8.35, 200 runs, no metadata.
	ERC7579TargetMockByteCodeHex = "0x6080604052348015600e575f5ffd5b5061011b8061001c5f395ff3fe608060405260043610610028575f3560e01c8063132e4f3c1461002c578063ebf6e91d1461004d575b5f5ffd5b348015610037575f5ffd5b5061004b6100463660046100e1565b610072565b005b61006061005b3660046100e1565b610091565b60405190815260200160405180910390f35b60405162baaf6160e31b81526004810182905260240160405180910390fd5b60408051348152602081018390525f91309133917fe0d483e50b5b52d34920d4c1047547bcc244df0ca75db8449b6996608f773a7e910160405180910390a36100db8260026100f8565b92915050565b5f602082840312156100f1575f5ffd5b5035919050565b80820281158282048414176100db57634e487b7160e01b5f52601160045260245ffd"

	// ERC6551AccountByteCodeHex is standards/erc6551/solidity/ERC6551Account.sol, the ERC-6551 example account (OpenZeppelin v5.4.0 SignatureChecker; CALL only);
	// no constructor; solc 0.8.35, 200 runs, no metadata.
	ERC6551AccountByteCodeHex = "0x60a0604052466080523480156012575f5ffd5b50608051610a4561002b5f395f61039a0152610a455ff3fe608060405260043610610071575f3560e01c8063523e32601161004c578063523e3260146101085780638da5cb5b14610127578063c19d93fb14610153578063fc0c546a14610175575f5ffd5b806301ffc9a71461007c5780631626ba7e146100b057806351945447146100e8575f5ffd5b3661007857005b5f5ffd5b348015610087575f5ffd5b5061009b610096366004610705565b6101ac565b60405190151581526020015b60405180910390f35b3480156100bb575f5ffd5b506100cf6100ca366004610740565b6101fd565b6040516001600160e01b031990911681526020016100a7565b6100fb6100f6366004610859565b610232565b6040516100a791906108fb565b348015610113575f5ffd5b506100cf61012236600461090d565b610366565b348015610132575f5ffd5b5061013b610386565b6040516001600160a01b0390911681526020016100a7565b34801561015e575f5ffd5b506101675f5481565b6040519081526020016100a7565b348015610180575f5ffd5b50610189610437565b604080519384526001600160a01b039092166020840152908201526060016100a7565b5f6001600160e01b031982166301ffc9a760e01b14806101dc57506001600160e01b03198216636faff5f160e01b145b806101f757506001600160e01b03198216635194544760e01b145b92915050565b5f5f61021161020a610386565b8585610489565b905080156102295750630b135d3f60e11b90506101f7565b505f9392505050565b606061023d336104f9565b61027f5760405162461bcd60e51b815260206004820152600e60248201526d24b73b30b634b21039b4b3b732b960911b60448201526064015b60405180910390fd5b60ff8216156102db5760405162461bcd60e51b815260206004820152602260248201527f4f6e6c792063616c6c206f7065726174696f6e732061726520737570706f7274604482015261195960f21b6064820152608401610276565b5f5f81546102e89061095e565b919050819055505f866001600160a01b031686868660405161030b929190610982565b5f6040518083038185875af1925050503d805f8114610345576040519150601f19603f3d011682016040523d82523d5f602084013e61034a565b606091505b50925090508061035c57815160208301fd5b5095945050505050565b5f610370846104f9565b156102295750630291f19360e51b5b9392505050565b5f5f5f5f610392610437565b9250925092507f000000000000000000000000000000000000000000000000000000000000000083146103c8575f935050505090565b6040516331a9108f60e11b8152600481018290526001600160a01b03831690636352211e90602401602060405180830381865afa15801561040b573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061042f9190610991565b935050505090565b604080516060808252608082019092525f91829182918291906020820181803683370190505090506060604d60208301303c8080602001905181019061047d91906109ac565b93509350935050909192565b5f836001600160a01b03163b5f036104e7575f5f6104a7858561051d565b5090925090505f8160038111156104c0576104c06109e4565b1480156104de5750856001600160a01b0316826001600160a01b0316145b9250505061037f565b6104f2848484610566565b905061037f565b5f610502610386565b6001600160a01b0316826001600160a01b0316149050919050565b5f5f5f8351604103610554576020840151604085015160608601515f1a6105468882858561063d565b95509550955050505061055f565b505081515f91506002905b9250925092565b5f5f5f856001600160a01b031685856040516024016105869291906109f8565b60408051601f198184030181529181526020820180516001600160e01b0316630b135d3f60e11b179052516105bb9190610a18565b5f60405180830381855afa9150503d805f81146105f3576040519150601f19603f3d011682016040523d82523d5f602084013e6105f8565b606091505b509150915081801561060c57506020815110155b801561063357508051630b135d3f60e11b906106319083016020908101908401610a2e565b145b9695505050505050565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a084111561067657505f915060039050826106fb565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa1580156106c7573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b0381166106f257505f9250600191508290506106fb565b92505f91508190505b9450945094915050565b5f60208284031215610715575f5ffd5b81356001600160e01b03198116811461037f575f5ffd5b634e487b7160e01b5f52604160045260245ffd5b5f5f60408385031215610751575f5ffd5b82359150602083013567ffffffffffffffff81111561076e575f5ffd5b8301601f8101851361077e575f5ffd5b803567ffffffffffffffff8111156107985761079861072c565b604051601f8201601f19908116603f0116810167ffffffffffffffff811182821017156107c7576107c761072c565b6040528181528282016020018710156107de575f5ffd5b816020840160208301375f602083830101528093505050509250929050565b6001600160a01b0381168114610811575f5ffd5b50565b5f5f83601f840112610824575f5ffd5b50813567ffffffffffffffff81111561083b575f5ffd5b602083019150836020828501011115610852575f5ffd5b9250929050565b5f5f5f5f5f6080868803121561086d575f5ffd5b8535610878816107fd565b945060208601359350604086013567ffffffffffffffff81111561089a575f5ffd5b6108a688828901610814565b909450925050606086013560ff811681146108bf575f5ffd5b809150509295509295909350565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f61037f60208301846108cd565b5f5f5f6040848603121561091f575f5ffd5b833561092a816107fd565b9250602084013567ffffffffffffffff811115610945575f5ffd5b61095186828701610814565b9497909650939450505050565b5f6001820161097b57634e487b7160e01b5f52601160045260245ffd5b5060010190565b818382375f9101908152919050565b5f602082840312156109a1575f5ffd5b815161037f816107fd565b5f5f5f606084860312156109be575f5ffd5b835160208501519093506109d1816107fd565b6040949094015192959394509192915050565b634e487b7160e01b5f52602160045260245ffd5b828152604060208201525f610a1060408301846108cd565b949350505050565b5f82518060208501845e5f920191825250919050565b5f60208284031215610a3e575f5ffd5b505191905056"

	// ERC7674TokenMockByteCodeHex is standards/erc7674/solidity/mocks/ERC7674TokenMock.sol (OpenZeppelin v5.5.0 ERC20TemporaryApproval; anyone may mint(to, value)),
	// constructor(name, symbol); solc 0.8.35, 200 runs, no metadata.
	ERC7674TokenMockByteCodeHex = "0x608060405234801561000f575f5ffd5b50604051610b3f380380610b3f83398101604081905261002e916100f0565b8181600361003c83826101e4565b50600461004982826101e4565b50505050506102a2565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610076575f5ffd5b81516001600160401b0381111561008f5761008f610053565b604051601f8201601f19908116603f011681016001600160401b03811182821017156100bd576100bd610053565b6040528181528382016020018510156100d4575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f60408385031215610101575f5ffd5b82516001600160401b03811115610116575f5ffd5b61012285828601610067565b602085015190935090506001600160401b0381111561013f575f5ffd5b61014b85828601610067565b9150509250929050565b600181811c9082168061016957607f821691505b60208210810361018757634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101df57828211156101df57805f5260205f20601f840160051c60208510156101b857505f5b90810190601f840160051c035f5b818110156101db575f838201556001016101c6565b5050505b505050565b81516001600160401b038111156101fd576101fd610053565b6102118161020b8454610155565b8461018d565b6020601f821160018114610243575f831561022c5750848201515b5f19600385901b1c1916600184901b17845561029b565b5f84815260208120601f198516915b828110156102725787850151825560209485019460019092019101610252565b508482101561028f57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b610890806102af5f395ff3fe608060405234801561000f575f5ffd5b50600436106100a6575f3560e01c806340c10f191161006e57806340c10f191461011f57806342232a4c1461013457806370a082311461014757806395d89b411461016f578063a9059cbb14610177578063dd62ed3e1461018a575f5ffd5b806306fdde03146100aa578063095ea7b3146100c857806318160ddd146100eb57806323b872dd146100fd578063313ce56714610110575b5f5ffd5b6100b261019d565b6040516100bf919061073d565b60405180910390f35b6100db6100d636600461078d565b61022d565b60405190151581526020016100bf565b6002545b6040519081526020016100bf565b6100db61010b3660046107b5565b610246565b604051601281526020016100bf565b61013261012d36600461078d565b610269565b005b6100db61014236600461078d565b610277565b6100ef6101553660046107ef565b6001600160a01b03165f9081526020819052604090205490565b6100b261028c565b6100db61018536600461078d565b61029b565b6100ef610198366004610808565b6102a8565b6060600380546101ac90610839565b80601f01602080910402602001604051908101604052809291908181526020018280546101d890610839565b80156102235780601f106101fa57610100808354040283529160200191610223565b820191905f5260205f20905b81548152906001019060200180831161020657829003601f168201915b5050505050905090565b5f3361023a818585610309565b60019150505b92915050565b5f3361025385828561031b565b61025e858585610372565b506001949350505050565b61027382826103d4565b5050565b5f610283338484610408565b50600192915050565b6060600480546101ac90610839565b5f3361023a818585610372565b6001600160a01b038083165f908152600160209081526040808320938516835292905290812054819081906102ee906102e1878761046e565b8101908110159190820290565b91509150816102fe575f19610300565b805b95945050505050565b6103168383836001610487565b505050565b5f610326848461046e565b9050801561035b575f19810361033c5750505050565b5f6103478284610559565b90506103568585838503610408565b909103905b811561036c5761036c848484610568565b50505050565b6001600160a01b0383166103a057604051634b637e8f60e11b81525f60048201526024015b60405180910390fd5b6001600160a01b0382166103c95760405163ec442f0560e01b81525f6004820152602401610397565b6103168383836105c6565b6001600160a01b0382166103fd5760405163ec442f0560e01b81525f6004820152602401610397565b6102735f83836105c6565b6001600160a01b0383166104315760405163e602df0560e01b81525f6004820152602401610397565b6001600160a01b03821661045a57604051634a1406b160e11b81525f6004820152602401610397565b6103168161046885856106ec565b90610736565b5f61048061047c84846106ec565b5c90565b9392505050565b6001600160a01b0384166104b05760405163e602df0560e01b81525f6004820152602401610397565b6001600160a01b0383166104d957604051634a1406b160e11b81525f6004820152602401610397565b6001600160a01b038085165f908152600160209081526040808320938716835292905220829055801561036c57826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b9258460405161054b91815260200190565b60405180910390a350505050565b5f828218828410028218610480565b5f61057384846102a8565b90505f1981101561036c57818110156105b857604051637dc7a0d960e11b81526001600160a01b03841660048201526024810182905260448101839052606401610397565b61036c84848484035f610487565b6001600160a01b0383166105f0578060025f8282546105e59190610871565b909155506106609050565b6001600160a01b0383165f90815260208190526040902054818110156106425760405163391434e360e21b81526001600160a01b03851660048201526024810182905260448101839052606401610397565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b03821661067c5760028054829003905561069a565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef836040516106df91815260200190565b60405180910390a3505050565b6001600160a01b038281165f9081527fea2d0e77a01400d0111492b1321103eed560d8fe44b9a7c2410407714583c400602090815260408083209385168352929052908120610480565b80825d5050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b80356001600160a01b0381168114610788575f5ffd5b919050565b5f5f6040838503121561079e575f5ffd5b6107a783610772565b946020939093013593505050565b5f5f5f606084860312156107c7575f5ffd5b6107d084610772565b92506107de60208501610772565b929592945050506040919091013590565b5f602082840312156107ff575f5ffd5b61048082610772565b5f5f60408385031215610819575f5ffd5b61082283610772565b915061083060208401610772565b90509250929050565b600181811c9082168061084d57607f821691505b60208210810361086b57634e487b7160e01b5f52602260045260245ffd5b50919050565b8082018082111561024057634e487b7160e01b5f52601160045260245ffd"

	// ERC7674ProbeMockByteCodeHex is standards/erc7674/solidity/mocks/ERC7674ProbeMock.sol: approve(token, value) approves itself persistently;
	// run(token, to, temporary, spend) temporarily approves itself, spends via transferFrom and logs Probed(allowance before, after) in one tx; no constructor;
	// solc 0.8.35, 200 runs, no metadata.
	ERC7674ProbeMockByteCodeHex = "0x6080604052348015600e575f5ffd5b506103c28061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c8063095ea7b314610038578063aacd63e41461004d575b5f5ffd5b61004b610046366004610318565b610079565b005b61006061005b366004610342565b6100ec565b6040805192835260208301919091520160405180910390f35b60405163095ea7b360e01b8152306004820152602481018290526001600160a01b0383169063095ea7b3906044016020604051808303815f875af11580156100c3573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906100e79190610385565b505050565b604051631088ca9360e21b8152306004820152602481018390525f9081906001600160a01b038716906342232a4c906044016020604051808303815f875af115801561013a573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061015e9190610385565b50604051636eb1769f60e11b8152306004820181905260248201525f906001600160a01b0388169063dd62ed3e90604401602060405180830381865afa1580156101aa573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101ce91906103ab565b6040516323b872dd60e01b81523060048201526001600160a01b03888116602483015260448201879052919250908816906323b872dd906064016020604051808303815f875af1158015610224573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102489190610385565b50604051636eb1769f60e11b8152306004820181905260248201525f906001600160a01b0389169063dd62ed3e90604401602060405180830381865afa158015610294573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102b891906103ab565b60408051848152602081018390529192507f2f5823b7b62d637301fe46b74f7b8953c125d0d2997bed538a4791a91ad08d0a910160405180910390a19097909650945050505050565b6001600160a01b0381168114610315575f5ffd5b50565b5f5f60408385031215610329575f5ffd5b823561033481610301565b946020939093013593505050565b5f5f5f5f60808587031215610355575f5ffd5b843561036081610301565b9350602085013561037081610301565b93969395505050506040820135916060013590565b5f60208284031215610395575f5ffd5b815180151581146103a4575f5ffd5b9392505050565b5f602082840312156103bb575f5ffd5b505191905056"

	// MetaProxyTestByteCodeHex is standards/erc3448/solidity/MetaProxyTest.sol, the ERC-3448 reference test contract (also the MetaProxy target and factory);
	// no constructor; solc 0.8.35, 200 runs, no metadata.
	MetaProxyTestByteCodeHex = "0x6080604052348015600e575f5ffd5b506112638061001c5f395ff3fe6080604052600436106100a5575f3560e01c806392277933116100625780639227793314610154578063b7b3883114610168578063c2dfd39114610187578063c535df431461019a578063d8bb8428146101c7578063e1c7392a146101e6575f5ffd5b8063174714cd146100a95780631cd28c37146100b35780634a627e61146100df5780634c6337bf1461010157806353b9515e1461012c578063577bf82a14610140575b5f5ffd5b6100b16101ee565b005b3480156100be575f5ffd5b506100c76102fc565b6040516100d693929190610d24565b60405180910390f35b3480156100ea575f5ffd5b506100f35f5481565b6040519081526020016100d6565b61011461010f366004610dab565b610314565b6040516001600160a01b0390911681526020016100d6565b348015610137575f5ffd5b506100c761038a565b34801561014b575f5ffd5b506100f36103d6565b34801561015f575f5ffd5b506100c76104b2565b348015610173575f5ffd5b506100b1610182366004610e03565b6104e3565b610114610195366004610e25565b610970565b3480156101a5575f5ffd5b506101b96101b4366004610f1e565b6109a0565b6040516100d6929190610f73565b3480156101d2575f5ffd5b506100b16101e1366004610f93565b610b13565b6100b1610b57565b5f5f5f6101f96104b2565b604051634c6337bf60e01b8152929550909350915030905f908290634c6337bf9061022c90889088908890600401610d24565b6020604051808303815f875af1158015610248573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061026c9190610fd8565b9050610277816104e3565b5060405163c2dfd39160e01b81525f906001600160a01b0383169063c2dfd391906102aa90869088908a90600401610ff3565b6020604051808303815f875af11580156102c6573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102ea9190610fd8565b90506102f5816104e3565b5050505050565b5f5f6060601f1936013580601f19823603015f37805ff35b5f61031e30610bd8565b90506001600160a01b038116610332575f5ffd5b806001600160a01b031663e1c7392a346040518263ffffffff1660e01b81526004015f604051808303818588803b15801561036b575f5ffd5b505af115801561037d573d5f5f3e3d5ffd5b5050505050949350505050565b5f5f606080602036038035808203915060405192506020810183016040528083526020830181838237505050808060200190518101906103ca91906110a5565b93509350935050909192565b5f5f5f5f306001600160a01b0316631cd28c376040518163ffffffff1660e01b81526004015f60405180830381865afa158015610415573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f1916820160405261043c91908101906110a5565b919450925090506001600160a01b0383163314610457575f5ffd5b5f548214610463575f5ffd5b8051600914610470575f5ffd5b7f72cae12487ea6a03160b77b1cb7113ecd987673c2f06d8cf5ab54053287624928383836040516104a393929190610d24565b60405180910390a15092915050565b60408051600980825261014082019092523091620c0ffe916060916020820161012080368337019050509050909192565b6001600160a01b0381166104f5575f5ffd5b5f5f5f6105006104b2565b9250925092505f8490505f5f5f836001600160a01b0316631cd28c376040518163ffffffff1660e01b81526004015f60405180830381865afa158015610548573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f1916820160405261056f91908101906110a5565b925092509250826001600160a01b0316876001600160a01b031614801561059557508186145b80156105ec5750806040516020016105ad91906110fb565b60405160208183030381529060405280519060200120856040516020016105d491906110fb565b60405160208183030381529060405280519060200120145b6105f4575f5ffd5b5050505f5f5f836001600160a01b03166353b9515e6040518163ffffffff1660e01b81526004015f60405180830381865afa158015610635573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f1916820160405261065c91908101906110a5565b925092509250826001600160a01b0316876001600160a01b031614801561068257508186145b80156106d957508060405160200161069a91906110fb565b60405160208183030381529060405280519060200120856040516020016106c191906110fb565b60405160208183030381529060405280519060200120145b6106e1575f5ffd5b50505082816001600160a01b0316634a627e616040518163ffffffff1660e01b8152600401602060405180830381865afa158015610721573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610745919061110d565b1461074e575f5ffd5b82816001600160a01b031663577bf82a6040518163ffffffff1660e01b81526004016020604051808303815f875af115801561078c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906107b0919061110d565b146107b9575f5ffd5b60408051808201909152600b81526a1a195b1b1bc81ddbdc9b1960aa1b60208201525f806001600160a01b03841663c535df43846107f78930611124565b6040518363ffffffff1660e01b8152600401610814929190611171565b5f604051808303815f875af115801561082f573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f191682016040526108569190810190611192565b91509150858214610865575f5ffd5b8451815114610872575f5ffd5b5f5f896001600160a01b03168560405160240161088f91906111d7565b60408051601f198184030181529181526020820180516001600160e01b0316631b17708560e31b179052516108c491906111e9565b5f604051808303815f865af19150503d805f81146108fd576040519150601f19603f3d011682016040523d82523d5f602084013e610902565b606091505b5090925090508115610912575f5ffd5b8460405160240161092391906111d7565b60408051601f19818403018152919052602080820180516001600160e01b031662461bcd60e51b178152915190912082519183019190912014610964575f5ffd5b50505050505050505050565b5f61031e308385888860405160200161098c94939291906111ff565b604051602081830303815290604052610c49565b5f60605f5f5f6109ae61038a565b919450925090506001600160a01b03831633146109c9575f5ffd5b5f5482146109d5575f5ffd5b80516009146109e2575f5ffd5b6109f5826001600160a01b038516611124565b86146109ff575f5ffd5b60408051808201909152600b8082526a1a195b1b1bc81ddbdc9b1960aa1b6020830152885114610a2d575f5ffd5b5f5b8151811015610a9157818181518110610a4a57610a4a61124f565b602001015160f81c60f81b6001600160f81b031916898281518110610a7157610a7161124f565b01602001516001600160f81b03191614610a89575f5ffd5b600101610a2f565b507f72cae12487ea6a03160b77b1cb7113ecd987673c2f06d8cf5ab5405328762492848484604051610ac593929190610d24565b60405180910390a17fadc3c90701fc83e987e9754e9a9224a5cdbb966ac735dcea72c6e4b942a0929288604051610afc91906111d7565b60405180910390a1509093509150505b9250929050565b5f610b1c61038a565b50909150506001600160a01b03811615610b53578160405162461bcd60e51b8152600401610b4a91906111d7565b60405180910390fd5b5050565b5f5415610b62575f5ffd5b5f306001600160a01b0316631cd28c376040518163ffffffff1660e01b81526004015f60405180830381865afa158015610b9e573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f19168201604052610bc591908101906110a5565b509150505f8111610bd4575f5ffd5b5f55565b6040517f600b380380600b3d393df3363d3d373d3d3d3d60368038038091363936013d738152606082901b60208201526c5af43d3d93803e603457fd5bf360981b60348201525f90604181016003193601806004833790810190815260208082019183900301825ff0949350505050565b5f5f602083019050610c5d84828551610c67565b9150505b92915050565b6040517f600b380380600b3d393df3363d3d373d3d3d3d60368038038091363936013d738152606084901b60208201526c5af43d3d93803e603457fd5bf360981b60348201525f9060418101825b84811015610ccd578581015182820152602001610cb5565b50830183815260208082019183900301825ff09695505050505050565b5f8151808452602084019350602083015f5b82811015610d1a578151865260209586019590910190600101610cfc565b5093949350505050565b60018060a01b0384168152826020820152606060408201525f610d4a6060830184610cea565b95945050505050565b6001600160a01b0381168114610d67575f5ffd5b50565b5f5f83601f840112610d7a575f5ffd5b50813567ffffffffffffffff811115610d91575f5ffd5b6020830191508360208260051b8501011115610b0c575f5ffd5b5f5f5f5f60608587031215610dbe575f5ffd5b8435610dc981610d53565b935060208501359250604085013567ffffffffffffffff811115610deb575f5ffd5b610df787828801610d6a565b95989497509550505050565b5f60208284031215610e13575f5ffd5b8135610e1e81610d53565b9392505050565b5f5f5f5f60608587031215610e38575f5ffd5b843567ffffffffffffffff811115610e4e575f5ffd5b610e5a87828801610d6a565b909550935050602085013591506040850135610e7581610d53565b939692955090935050565b634e487b7160e01b5f52604160045260245ffd5b604051601f8201601f1916810167ffffffffffffffff81118282101715610ebd57610ebd610e80565b604052919050565b5f5f67ffffffffffffffff841115610edf57610edf610e80565b50601f8301601f1916602001610ef481610e94565b915050828152838383011115610f08575f5ffd5b828260208301375f602084830101529392505050565b5f5f60408385031215610f2f575f5ffd5b823567ffffffffffffffff811115610f45575f5ffd5b8301601f81018513610f55575f5ffd5b610f6485823560208401610ec5565b95602094909401359450505050565b828152604060208201525f610f8b6040830184610cea565b949350505050565b5f60208284031215610fa3575f5ffd5b813567ffffffffffffffff811115610fb9575f5ffd5b8201601f81018413610fc9575f5ffd5b610c5d84823560208401610ec5565b5f60208284031215610fe8575f5ffd5b8151610e1e81610d53565b606081525f6110056060830186610cea565b6020830194909452506001600160a01b0391909116604090910152919050565b5f82601f830112611034575f5ffd5b815167ffffffffffffffff81111561104e5761104e610e80565b8060051b61105e60208201610e94565b91825260208185018101929081019086841115611079575f5ffd5b6020860192505b8383101561109b578251825260209283019290910190611080565b9695505050505050565b5f5f5f606084860312156110b7575f5ffd5b83516110c281610d53565b60208501516040860151919450925067ffffffffffffffff8111156110e5575f5ffd5b6110f186828701611025565b9150509250925092565b602081525f610e1e6020830184610cea565b5f6020828403121561111d575f5ffd5b5051919050565b80820180821115610c6157634e487b7160e01b5f52601160045260245ffd5b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b604081525f6111836040830185611143565b90508260208301529392505050565b5f5f604083850312156111a3575f5ffd5b8251602084015190925067ffffffffffffffff8111156111c1575f5ffd5b6111cd85828601611025565b9150509250929050565b602081525f610e1e6020830184611143565b5f82518060208501845e5f920191825250919050565b6001600160a01b03851681526020810184905260606040820181905281018290525f6001600160fb1b03831115611234575f5ffd5b8260051b808560808501379190910160800195945050505050565b634e487b7160e01b5f52603260045260245ffd"

	// ERC4337PaymasterMockByteCodeHex is standards/erc4337/solidity/mocks/ERC4337PaymasterMock.sol: sponsors every op; paymasterData[0] 0x01 fails the signature (AA34), 0x02 makes postOp revert
	// PostOpFailed(sender, actualGasCost), 0x03 ‖ signer checks a v0.9 paymaster signature, 0x04 returns a future v0.9 block range; constructor(entryPoint); solc 0.8.35, 200 runs, no metadata.
	ERC4337PaymasterMockByteCodeHex = "0x60a0604052348015600e575f5ffd5b506040516108a83803806108a8833981016040819052602b91603b565b6001600160a01b03166080526066565b5f60208284031215604a575f5ffd5b81516001600160a01b0381168114605f575f5ffd5b9392505050565b60805161081e61008a5f395f818160870152818160cf0152610478015261081e5ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c806352b7512c146100435780637c627b211461006d578063b0d691fe14610082575b5f5ffd5b6100566100513660046104ed565b6100c1565b60405161006492919061053c565b60405180910390f35b61008061007b366004610578565b61046d565b005b6100a97f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610064565b60605f336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146101155760405162461bcd60e51b815260040161010c9061060c565b60405180910390fd5b365f61012460e0880188610655565b90925090505f60348211610138575f610156565b8282603481811061014b5761014b61069f565b9050013560f81c60f81b5b90506001600160f81b03198116600160f81b0361018b57600160405180602001604052805f8152509094509450505050610465565b6001600160f81b03198116600160f91b036101de576101ad60208901896106ca565b604080516001600160a01b039092166020830152016040516020818303038152906040525f94509450505050610465565b6001600160f81b03198116600360f81b036103e057816094811080610238575067117192d14ba1cb2b60c11b8484610217600885610700565b610222928290610719565b61022b91610740565b6001600160c01b03191614155b806102795750838361024b600a84610700565b90610257600885610700565b9261026493929190610719565b61026d91610778565b60f01c61ffff16604114155b1561029d57600160405180602001604052805f815250909550955050505050610465565b365f85856102ac604b86610700565b906102b8600a87610700565b926102c593929190610719565b915091505f60018b848460408181106102e0576102e061069f565b919091013560f81c90506102f760205f8789610719565b610300916107ae565b61030e60406020888a610719565b610317916107ae565b604080515f8152602081018083529590955260ff909316928401929092526060830152608082015260a0016020604051602081039080840390855afa158015610362573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b038116158015906103b1575061039060496035888a610719565b610399916107cb565b60601c6001600160a01b0316816001600160a01b0316145b6103bc5760016103be565b5f5b60408051602081019091525f8152995060ff1697506104659650505050505050565b6001600160f81b03198116600160fa1b0361044c575f610402436103e861080b565b658000000000001790505f610419436107d061080b565b6580000000000017905060a081901b60d083901b1760405180602001604052805f81525090965096505050505050610465565b5f60405180602001604052805f81525090945094505050505b935093915050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146104b55760405162461bcd60e51b815260040161010c9061060c565b6104c1838501856106ca565b604051632369ff8960e01b81526001600160a01b0390911660048201526024810183905260440161010c565b5f5f5f606084860312156104ff575f5ffd5b833567ffffffffffffffff811115610515575f5ffd5b84016101208187031215610527575f5ffd5b95602085013595506040909401359392505050565b604081525f83518060408401528060208601606085015e5f606082850101526060601f19601f8301168401019150508260208301529392505050565b5f5f5f5f5f6080868803121561058c575f5ffd5b85356003811061059a575f5ffd5b9450602086013567ffffffffffffffff8111156105b5575f5ffd5b8601601f810188136105c5575f5ffd5b803567ffffffffffffffff8111156105db575f5ffd5b8860208284010111156105ec575f5ffd5b959860209190910197509495604081013595606090910135945092505050565b60208082526029908201527f455243343333375061796d61737465724d6f636b3a206e6f742066726f6d20456040820152681b9d1c9e541bda5b9d60ba1b606082015260800190565b5f5f8335601e1984360301811261066a575f5ffd5b83018035915067ffffffffffffffff821115610684575f5ffd5b602001915036819003821315610698575f5ffd5b9250929050565b634e487b7160e01b5f52603260045260245ffd5b6001600160a01b03811681146106c7575f5ffd5b50565b5f602082840312156106da575f5ffd5b81356106e5816106b3565b9392505050565b634e487b7160e01b5f52601160045260245ffd5b81810381811115610713576107136106ec565b92915050565b5f5f85851115610727575f5ffd5b83861115610733575f5ffd5b5050820193919092039150565b80356001600160c01b03198116906008841015610771576001600160c01b0319600885900360031b81901b82161691505b5092915050565b80356001600160f01b03198116906002841015610771576001600160f01b031960029490940360031b84901b1690921692915050565b80356020831015610713575f19602084900360031b1b1692915050565b80356bffffffffffffffffffffffff198116906014841015610771576bffffffffffffffffffffffff1960149490940360031b84901b1690921692915050565b80820180821115610713576107136106ec56"

	// ERC4337AggregatorMockByteCodeHex is standards/erc4337/solidity/mocks/ERC4337AggregatorMock.sol: the aggregated signature is every op's userOpHash concatenated;
	// constructor(entryPoint); solc 0.8.35, 200 runs, no metadata.
	ERC4337AggregatorMockByteCodeHex = "0x60a0604052348015600e575f5ffd5b5060405161067a38038061067a833981016040819052602b91603b565b6001600160a01b03166080526066565b5f60208284031215604a575f5ffd5b81516001600160a01b0381168114605f575f5ffd5b9392505050565b6080516105f66100845f395f818160b1015261018c01526105f65ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c8063062a422b1461004e5780632dd8113314610084578063ae574a4314610099578063b0d691fe146100ac575b5f5ffd5b61006e61005c36600461026a565b5060408051602081019091525f815290565b60405161007b91906102a9565b60405180910390f35b610097610092366004610326565b6100eb565b005b61006e6100a73660046103bf565b61017d565b6100d37f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b03909116815260200161007b565b6100f5848461017d565b80519060200120828260405161010c9291906103fe565b6040518091039020146101775760405162461bcd60e51b815260206004820152602960248201527f4552433433333741676772656761746f724d6f636b3a207369676e6174757265604482015268040dad2e6dac2e8c6d60bb1b606482015260840160405180910390fd5b50505050565b60605f5b8281101561026357817f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166322cdde4c8686858181106101cb576101cb61040d565b90506020028101906101dd9190610421565b6040518263ffffffff1660e01b81526004016101f991906104c5565b602060405180830381865afa158015610214573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061023891906105c5565b6040516020016102499291906105dc565b60408051601f198184030181529190529150600101610181565b5092915050565b5f6020828403121561027a575f5ffd5b813567ffffffffffffffff811115610290575f5ffd5b820161012081850312156102a2575f5ffd5b9392505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f5f83601f8401126102ee575f5ffd5b50813567ffffffffffffffff811115610305575f5ffd5b6020830191508360208260051b850101111561031f575f5ffd5b9250929050565b5f5f5f5f60408587031215610339575f5ffd5b843567ffffffffffffffff81111561034f575f5ffd5b61035b878288016102de565b909550935050602085013567ffffffffffffffff81111561037a575f5ffd5b8501601f8101871361038a575f5ffd5b803567ffffffffffffffff8111156103a0575f5ffd5b8760208284010111156103b1575f5ffd5b949793965060200194505050565b5f5f602083850312156103d0575f5ffd5b823567ffffffffffffffff8111156103e6575f5ffd5b6103f2858286016102de565b90969095509350505050565b818382375f9101908152919050565b634e487b7160e01b5f52603260045260245ffd5b5f823561011e19833603018112610436575f5ffd5b9190910192915050565b80356001600160a01b0381168114610456575f5ffd5b919050565b5f5f8335601e19843603018112610470575f5ffd5b830160208101925035905067ffffffffffffffff81111561048f575f5ffd5b80360382131561031f575f5ffd5b81835281816020850137505f828201602090810191909152601f909101601f19169091010190565b602081526104e6602082016104d984610440565b6001600160a01b03169052565b5f5f6020840135905080604084015250610503604084018461045b565b610120606085015261051a6101408501828461049d565b91505061052a606085018561045b565b848303601f1901608086015261054183828461049d565b608087013560a08781019190915287013560c08088019190915287013560e0808801919091529093506105799250860190508561045b565b848303601f190161010086015261059183828461049d565b925050506105a361010085018561045b565b848303601f19016101208601526105bb83828461049d565b9695505050505050565b5f602082840312156105d5575f5ffd5b5051919050565b5f83518060208601845e919091019182525060200191905056"

	// ERC4337AggregatedAccountMockByteCodeHex is standards/erc4337/solidity/mocks/ERC4337AggregatedAccountMock.sol: validateUserOp returns its aggregator, execute(target, value, data);
	// constructor(entryPoint, aggregator); solc 0.8.35, 200 runs, no metadata.
	ERC4337AggregatedAccountMockByteCodeHex = "0x60c060405234801561000f575f5ffd5b506040516104b53803806104b583398101604081905261002e9161005c565b6001600160a01b039182166080521660a052610094565b6001600160a01b0381168114610059575f5ffd5b50565b5f5f6040838503121561006d575f5ffd5b825161007881610045565b602084015190925061008981610045565b809150509250929050565b60805160a0516103ed6100c85f395f8181608f01526101c901525f818160da0152818161012901526101fb01526103ed5ff3fe608060405260043610610041575f3560e01c806319822f7c1461004c578063245a7bfc1461007e578063b0d691fe146100c9578063b61d27f6146100fc575f5ffd5b3661004857005b5f5ffd5b348015610057575f5ffd5b5061006b6100663660046102ae565b61011d565b6040519081526020015b60405180910390f35b348015610089575f5ffd5b506100b17f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610075565b3480156100d4575f5ffd5b506100b17f000000000000000000000000000000000000000000000000000000000000000081565b348015610107575f5ffd5b5061011b6101163660046102fd565b6101f0565b005b5f336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161461016f5760405162461bcd60e51b81526004016101669061038d565b60405180910390fd5b81156101be576040515f90339084908381818185875af1925050503d805f81146101b4576040519150601f19603f3d011682016040523d82523d5f602084013e6101b9565b606091505b505050505b506001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169392505050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146102385760405162461bcd60e51b81526004016101669061038d565b5f5f856001600160a01b03168585856040516102559291906103de565b5f6040518083038185875af1925050503d805f811461028f576040519150601f19603f3d011682016040523d82523d5f602084013e610294565b606091505b5091509150816102a657805160208201fd5b505050505050565b5f5f5f606084860312156102c0575f5ffd5b833567ffffffffffffffff8111156102d6575f5ffd5b840161012081870312156102e8575f5ffd5b95602085013595506040909401359392505050565b5f5f5f5f60608587031215610310575f5ffd5b84356001600160a01b0381168114610326575f5ffd5b935060208501359250604085013567ffffffffffffffff811115610348575f5ffd5b8501601f81018713610358575f5ffd5b803567ffffffffffffffff81111561036e575f5ffd5b87602082840101111561037f575f5ffd5b949793965060200194505050565b60208082526031908201527f45524334333337416767726567617465644163636f756e744d6f636b3a206e6f6040820152701d08199c9bdb48115b9d1c9e541bda5b9d607a1b606082015260800190565b818382375f910190815291905056"

	// CCIPReceiverMockByteCodeHex is protocols/chainlink/ccip/solidity/mocks/CCIPReceiverMock.sol, a CCIP receiver emitting MessageReceived(messageId, source, sender, data, token, amount)
	// and letting its owner withdraw received tokens, constructor(router, owner); solc 0.8.26, paris, 200 runs, no metadata.
	CCIPReceiverMockByteCodeHex = "0x60c0604052348015600f57600080fd5b506040516106cb3803806106cb833981016040819052602c91605d565b6001600160a01b039182166080521660a052608b565b80516001600160a01b0381168114605857600080fd5b919050565b60008060408385031215606f57600080fd5b6076836042565b91506082602084016042565b90509250929050565b60805160a05161060f6100bc60003960008181609e01526102a201526000818160dd0152610154015261060f6000f3fe608060405234801561001057600080fd5b50600436106100575760003560e01c806301ffc9a71461005c57806385572ffb146100845780638da5cb5b14610099578063f887ea40146100d8578063f940e385146100ff575b600080fd5b61006f61006a3660046103c8565b610112565b60405190151581526020015b60405180910390f35b6100976100923660046103f9565b610149565b005b6100c07f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b03909116815260200161007b565b6100c07f000000000000000000000000000000000000000000000000000000000000000081565b61009761010d36600461044c565b610297565b60006001600160e01b031982166385572ffb60e01b148061014357506001600160e01b031982166301ffc9a760e01b145b92915050565b336001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001614610199576040516335fdcccd60e21b81523360048201526024015b60405180910390fd5b600080806101aa6080850185610485565b90501115610213576101bf6080840184610485565b60008181106101d0576101d06104d6565b6101e692602060409092020190810191506104ec565b91506101f56080840184610485565b6000818110610206576102066104d6565b9050604002016020013590505b6102236040840160208501610509565b67ffffffffffffffff1683357fefd22b16d02120210ec8687e3528d040d94b6509ca1a54ecc33b9e6790abfe2461025d6040870187610533565b81019061026a91906104ec565b6102776060880188610533565b878760405161028a95949392919061057a565b60405180910390a3505050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146102e257604051630543601560e11b8152336004820152602401610190565b6040516370a0823160e01b81523060048201526001600160a01b0383169063a9059cbb90839083906370a0823190602401602060405180830381865afa158015610330573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061035491906105d4565b6040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044016020604051808303816000875af115801561039f573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906103c391906105ed565b505050565b6000602082840312156103da57600080fd5b81356001600160e01b0319811681146103f257600080fd5b9392505050565b60006020828403121561040b57600080fd5b813567ffffffffffffffff81111561042257600080fd5b820160a081850312156103f257600080fd5b6001600160a01b038116811461044957600080fd5b50565b6000806040838503121561045f57600080fd5b823561046a81610434565b9150602083013561047a81610434565b809150509250929050565b6000808335601e1984360301811261049c57600080fd5b83018035915067ffffffffffffffff8211156104b757600080fd5b6020019150600681901b36038213156104cf57600080fd5b9250929050565b634e487b7160e01b600052603260045260246000fd5b6000602082840312156104fe57600080fd5b81356103f281610434565b60006020828403121561051b57600080fd5b813567ffffffffffffffff811681146103f257600080fd5b6000808335601e1984360301811261054a57600080fd5b83018035915067ffffffffffffffff82111561056557600080fd5b6020019150368190038213156104cf57600080fd5b6001600160a01b03861681526080602082018190528101849052838560a0830137600060a08583018101919091526001600160a01b039390931660408201526060810191909152601f909201601f19169091010192915050565b6000602082840312156105e657600080fd5b5051919050565b6000602082840312156105ff57600080fd5b815180151581146103f257600080fd"

	// VRFConsumerMockByteCodeHex is protocols/chainlink/vrf/solidity/mocks/VRFConsumerMock.sol, a VRF v2.5 consumer requesting from a subscription or the wrapper and
	// forwarding LINK sent with transferAndCall to the wrapper, constructor(coordinator, wrapper); solc 0.8.35, 200 runs, no metadata.
	VRFConsumerMockByteCodeHex = "0x60e060405234801561000f575f5ffd5b50604051610df7380380610df783398101604081905261002e916100cf565b6001600160a01b03808316608052811660a081905260408051630711a57d60e21b81529051631c4695f4916004808201926020929091908290030181865afa15801561007c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906100a09190610100565b6001600160a01b031660c052506101209050565b80516001600160a01b03811681146100ca575f5ffd5b919050565b5f5f604083850312156100e0575f5ffd5b6100e9836100b4565b91506100f7602084016100b4565b90509250929050565b5f60208284031215610110575f5ffd5b610119826100b4565b9392505050565b60805160a05160c051610c766101815f395f8181610132015281816104a601526104fd01525f81816101f201528181610286015281816103480152818161052a015261059c01525f818160a40152818161025201526106680152610c765ff3fe60806040526004361061008f575f3560e01c80634b3c08f3116100575780634b3c08f314610196578063a4c0ed36146101c2578063ac210cc7146101e1578063d15099a714610214578063fc2a88c314610233575f5ffd5b80630a009097146100935780631bc404d6146100e35780631c4695f4146101215780631fe543e3146101545780632963f3c114610175575b5f5ffd5b34801561009e575f5ffd5b506100c67f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020015b60405180910390f35b3480156100ee575f5ffd5b506101116100fd366004610804565b60016020525f908152604090205460ff1681565b60405190151581526020016100da565b34801561012c575f5ffd5b506100c67f000000000000000000000000000000000000000000000000000000000000000081565b34801561015f575f5ffd5b5061017361016e36600461081b565b610247565b005b6101886101833660046108be565b610345565b6040519081526020016100da565b3480156101a1575f5ffd5b506101b56101b0366004610804565b61043c565b6040516100da91906108fe565b3480156101cd575f5ffd5b506101736101dc366004610940565b61049b565b3480156101ec575f5ffd5b506100c67f000000000000000000000000000000000000000000000000000000000000000081565b34801561021f575f5ffd5b5061018861022e3660046109e0565b610665565b34801561023e575f5ffd5b506101885f5481565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016148015906102a95750336001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001614155b156102ce576040516329d7564d60e21b81523360048201526024015b60405180910390fd5b5f838152600160208181526040808420805460ff19169093179092556002905290206102fb828483610a5a565b50336001600160a01b0316837f97be30e733878704c585e4971812d970e7ed118f60c909e207f57874774ef1f38484604051610338929190610aef565b60405180910390a3505050565b5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316639cfc058e34868686610393604051806020016040528060011515815250610793565b6040518663ffffffff1660e01b81526004016103b29493929190610b54565b60206040518083038185885af11580156103ce573d5f5f3e3d5ffd5b50505050506040513d601f19601f820116820180604052508101906103f39190610b92565b5f819055604080516001808252602082015291925082917f32ba02478a7b52b0b510f245c0c635deb2274774999ceb209195ba2f87ff3860910160405180910390a29392505050565b5f8181526002602090815260409182902080548351818402810184019094528084526060939283018282801561048f57602002820191905f5260205f20905b81548152602001906001019080831161047b575b50505050509050919050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146104e657604051635afb1e0960e11b81523360048201526024016102c5565b604051630200057560e51b81526001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690634000aea090610558907f000000000000000000000000000000000000000000000000000000000000000090879087908790600401610ba9565b6020604051808303815f875af1158015610574573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906105989190610bf0565b505f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663fc2a88c36040518163ffffffff1660e01b8152600401602060405180830381865afa1580156105f6573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061061a9190610b92565b5f8181556040805160018152602081019290925291925082917f32ba02478a7b52b0b510f245c0c635deb2274774999ceb209195ba2f87ff3860910160405180910390a25050505050565b5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316639b1c385e6040518060c001604052808a81526020018981526020018861ffff1681526020018763ffffffff1681526020018663ffffffff1681526020016106e76040518060200160405280881515815250610793565b8152506040518263ffffffff1660e01b81526004016107069190610c12565b6020604051808303815f875af1158015610722573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906107469190610b92565b5f81815560408051918252841515602083015291925082917f32ba02478a7b52b0b510f245c0c635deb2274774999ceb209195ba2f87ff3860910160405180910390a29695505050505050565b60607f92fd13387c7fe7befbc38d303d6468778fb9731bc4583f17d92989c6fcfdeaaa826040516024016107cc91511515815260200190565b60408051601f198184030181529190526020810180516001600160e01b03166001600160e01b03199093169290921790915292915050565b5f60208284031215610814575f5ffd5b5035919050565b5f5f5f6040848603121561082d575f5ffd5b83359250602084013567ffffffffffffffff81111561084a575f5ffd5b8401601f8101861361085a575f5ffd5b803567ffffffffffffffff811115610870575f5ffd5b8660208260051b8401011115610884575f5ffd5b939660209190910195509293505050565b803563ffffffff811681146108a8575f5ffd5b919050565b803561ffff811681146108a8575f5ffd5b5f5f5f606084860312156108d0575f5ffd5b6108d984610895565b92506108e7602085016108ad565b91506108f560408501610895565b90509250925092565b602080825282518282018190525f918401906040840190835b81811015610935578351835260209384019390920191600101610917565b509095945050505050565b5f5f5f5f60608587031215610953575f5ffd5b84356001600160a01b0381168114610969575f5ffd5b935060208501359250604085013567ffffffffffffffff81111561098b575f5ffd5b8501601f8101871361099b575f5ffd5b803567ffffffffffffffff8111156109b1575f5ffd5b8760208284010111156109c2575f5ffd5b949793965060200194505050565b80151581146109dd575f5ffd5b50565b5f5f5f5f5f5f60c087890312156109f5575f5ffd5b8635955060208701359450610a0c604088016108ad565b9350610a1a60608801610895565b9250610a2860808801610895565b915060a0870135610a38816109d0565b809150509295509295509295565b634e487b7160e01b5f52604160045260245ffd5b67ffffffffffffffff831115610a7257610a72610a46565b68010000000000000000831115610a8b57610a8b610a46565b805483825580841015610abf57815f528360205f20018482035f5b81811015610abb575f83820155600101610aa6565b5050505b505f8181526020812083915b85811015610ae757823582820155602090920191600101610acb565b505050505050565b602080825281018290525f6001600160fb1b03831115610b0d575f5ffd5b8260051b80856040850137919091016040019392505050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b63ffffffff8516815261ffff8416602082015263ffffffff83166040820152608060608201525f610b886080830184610b26565b9695505050505050565b5f60208284031215610ba2575f5ffd5b5051919050565b6001600160a01b0385168152602081018490526060604082018190528101829052818360808301375f818301608090810191909152601f909201601f191601019392505050565b5f60208284031215610c00575f5ffd5b8151610c0b816109d0565b9392505050565b60208152815160208201526020820151604082015261ffff604083015116606082015263ffffffff606083015116608082015263ffffffff60808301511660a08201525f60a083015160c080840152610c6e60e0840182610b26565b94935050505056"
)
