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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x82aF49447D8a07e3bd95BD0d56f35241523fBab1",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x639Fe6ab55C921f74e7fac1ee960C0B6293ba612",
							BTCUSD:  "0x6ce185860a4963106506C203335A2910413708e9",
							USDCUSD: "0x50834F3163758fcC1Df9973b6e91f0F0F0434aD3",
							LINKUSD: "0x86E53CF1B870786351Da77A57575e79CB55812CB",
							LINKETH: "0xb7c8Fb1dB45007F98A68Da0588e1AA524C317f27",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "", // Not supported
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x50FCDD99D6762D1C170DC6A9111db944AEE6D364",
							BTCUSD:  "0xa109B535C70C8Be9995be64Bb6751AcDB27e03De",
							USDCUSD: "0x84EA90AC252Dc437031461836DB5164219147905",
							LINKUSD: "0xD37600AB06758356F0f5eE607299204785bF8c3a",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0xB31f66AA3C1e785363F0875A1B74E27b85FD66c7",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x976B3D034E162d8bD72D6b9C989d545b839003b0",
							BTCUSD:  "0x2779D32d5166BAaa2B2b658333bA7e6Ec0C65743",
							USDCUSD: "0xF096872672F44d6EBA71458D74fe67F9a77a23B9",
							LINKUSD: "0x49ccd9ca821EfEab2b98c60dC60F518E765EDe9a",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x4200000000000000000000000000000000000006",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0xa4250cE1aA15Ff4cb5E5a8655293b65694e436Ed",
							BTCUSD:  "0x32F587986D3fb47601157c19615d568BeD0BCabc",
							USDCUSD: "0x7e860098F58bBFC8648a4311b374B1D669a2bc6B",
							LINKUSD: "0x17CAb8FE31E32f08326e5E27412894e49B0f9D65",
							LINKETH: "0xc5E65227fe3385B88468F9A01600017cDC9F3A12",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0xbb4CdB9CBd36B01bD1cBaEBF2De08d9173bc095c",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x9ef1B8c0E4F7dc8bF5719Ea496883DC6401d5b2e",
							BTCUSD:  "0x264990fbd0A4796A3E3d8E37C4d5F87a3aCa5Ebf",
							USDCUSD: "0x51597f405303C4377E36123cBc172b13269EA163",
							LINKUSD: "0xca236E327F629f9Fc2c30A4E95775EbF0B89fac8",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "", // Not supported
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x1FcD30A73D67639c1cD89ff5746E7585731c083B",
							BTCUSD:  "0x128fE88eaa22bFFb868Bb3A584A54C96eE24014b",
							USDCUSD: "0xc7A353BaE210aed958a1A2928b654938EC59DaB2",
							LINKUSD: "0x6b6a4c71ec3858A024f3f0Ee44bb0AdcBEd3DcC2",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x5f4eC3Df9cbd43714FE2740f5E3616155c5b8419",
							BTCUSD:  "0xF4030086522a5bEEa4988F8cA5B36dbC97BeE88c",
							USDCUSD: "0x8fFfFfd4AfB6115b954Bd326cbe7B4BA576818f6",
							LINKUSD: "0x2c1d072e956AFFC0D435Cb7AC38EF18d24d9127c",
							LINKETH: "0xDC530D9457755926550b59e8ECcdaE7624181557",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x5555555555555555555555555555555555555555",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x017151e74fB3a393673B5B5149F53578c0Fa55B0",
							BTCUSD:  "0x71A2017296De30F4597B36FBD90b7e8Ec6E97A82",
							USDCUSD: "0xA0Adc43ce7AfE3EE7d7eac3C994E178D0620223B",
							LINKUSD: "", // Not supported
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x3bd359C1119dA7Da1D913D1C4D2B7c461115433A",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x1B1414782B859871781bA3E4B0979b9ca57A0A04",
							BTCUSD:  "0xc1d4C3331635184fA4C3c22fb92211B2Ac9E0546",
							USDCUSD: "0xf5F15f188AbCB0d165D1Edb7f37F7d6fA2fCebec",
							LINKUSD: "0x5c266b5c655664d6c99a13fF0d7F1F7eaF4Ac9ba",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x4200000000000000000000000000000000000006",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x13e3Ee699D1909E989722E753853AE30b17e08c5",
							BTCUSD:  "0xD702DD976Fb76Fffc2D3963D037dfDae5b04E593",
							USDCUSD: "0x16a9FA2FDa030272Ce99B29CF780dFA30361E0f3",
							LINKUSD: "0xCc232dcFAAE6354cE191Bd574108c1aD03f86450",
							LINKETH: "0x464A1515ADc20de946f8d0DEB99cead8CEAE310d",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x0d500B1d8E8eF31E21C99d1Db9A6444d3ADf1270",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0xF9680D99D6C9589e2a93a78A04A279e509205945",
							BTCUSD:  "0xc907E116054Ad103354f2D350FD2514433D57F6f",
							USDCUSD: "0xfE4A8cc5b5B2366C1B58Bea3858e81843581b2F7",
							LINKUSD: "0xd9FFdb71EbE7496cC440152d43986Aae0AB76665",
							LINKETH: "0xb77fa460604b9C6435A235D057F7D319AC83cb53",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x0Bd7D308f8E1639FAb988df18A8011f41EAcAD73",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x78F3556b67E17Df817D51Ef5a990cDaF09E8d3A9",
							BTCUSD:  "0xa2c5184bF03d373Dc9dE4876eb4Bce595B460251",
							USDCUSD: "0x9e6f4605992a899eE2999999F3Ec80C41F452546",
							LINKUSD: "0xe86e3422Aa9B5e8ee9f3E41a63975bC387A8bce9",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x4200000000000000000000000000000000000006",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0xBcE70e194940a157f3A80566505a7E96f5238CCa",
							BTCUSD:  "0xC13f3E310Dd7436FA24338174acB64254b9A8039",
							USDCUSD: "0xbd1cD1518eFB92a92100da62D4C488c810dFd75b",
							LINKUSD: "0x04343180ABa8543a850A87d594644D84fE38a919",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x980B62Da83eFf3D4576C647993b0c1D7faf17c73",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0xd30e2101a97dcbAeBCBC04F14C3f624E67A35165",
							BTCUSD:  "0x56a43EB56Da12C0dc1D972ACb089c06a5dEF8e69",
							USDCUSD: "0x0153002d20B96532C639313c2d54c3dA09109309",
							LINKUSD: "0x0FB99723Aee6f420beAD13e6bBB79b7E6F034298",
							LINKETH: "0x3ec8593F930EA45ea58c968260e6e9FF53FC934f",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "", // Not supported
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "", // Not supported
							BTCUSD:  "", // Not supported
							USDCUSD: "", // Not supported
							LINKUSD: "", // Not supported
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0xd00ae08403B9bbb9124bB305C09058E32C39A48c",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x86d67c3D38D2bCeE722E601025C25a575021c6EA",
							BTCUSD:  "0x31CF013A08c6Ac228C94551d535d5BAfE19c602a",
							USDCUSD: "0x97FE42a7E96640D932bbc0e1580c73E705A8EB73",
							LINKUSD: "0x34C4c526902d88a3Aa98DB8a9b802603EB1E3470",
							LINKETH: "0xf4060f80f295b34e0C2471461ba43745Aeb186d6",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x4200000000000000000000000000000000000006",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x4aDC67696bA383F43DD60A9e78F2C97Fbbfc7cb1",
							BTCUSD:  "0x0FB99723Aee6f420beAD13e6bBB79b7E6F034298",
							USDCUSD: "0xd30e2101a97dcbAeBCBC04F14C3f624E67A35165",
							LINKUSD: "0xb113F5A928BCfF189C998ab20d753a47F9dE5A61",
							LINKETH: "0x56a43EB56Da12C0dc1D972ACb089c06a5dEF8e69",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0xae13d989daC2f0dEbFf460aC112a837C89BAa7cd",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x143db3CEEfbdfe5631aDD3E50f7614B6ba708BA7",
							BTCUSD:  "0x5741306c21795FdCBb9b265Ea0255F499DFe515C",
							USDCUSD: "0x90c069C4538adAc136E051052E14c1cD799C41B7",
							LINKUSD: "0x1B329402Cb1825C6F30A0d92aB9E2862BE47333f",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "", // Not supported
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "", // Not supported
							BTCUSD:  "", // Not supported
							USDCUSD: "", // Not supported
							LINKUSD: "", // Not supported
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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
				ReceiptTimeout:      30 * time.Second,
			},
			Addresses: AddressBook{
				Standard: StandardAddressBook{
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0xfff9976782d46cc05630d1f6ebab18b2324d6b14",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x694AA1769357215DE4FAC081bf1f309aDC325306",
							BTCUSD:  "0x1b44F3514812d835EB1BDB0acB33d3fA3351Ee43",
							USDCUSD: "0xA2F78ab2355fe2f984D808B5CeE7FD0A93D5270E",
							LINKUSD: "0xc59E3633BAAC79493d908e63626716e204A45EdF",
							LINKETH: "0x42585eD362B3f1BCa95c640FdFf35Ef899212734",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x5555555555555555555555555555555555555555",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "", // Not supported
							BTCUSD:  "", // Not supported
							USDCUSD: "", // Not supported
							LINKUSD: "", // Not supported
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0xFb8bf4c1CC7a94c73D209a149eA2AbEa852BC541",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "", // Not supported
							BTCUSD:  "", // Not supported
							USDCUSD: "", // Not supported
							LINKUSD: "", // Not supported
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x4200000000000000000000000000000000000006",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0x61Ec26aA57019C486B10502285c5A3D4A4750AD7",
							BTCUSD:  "0x3015aa11f5c2D4Bd0f891E708C8927961b38cE7D",
							USDCUSD: "0x6e44e50E3cc14DD16e01C590DC1d7020cb36eD4C",
							LINKUSD: "0x53f91dA33120F44893CB896b12a83551DEDb31c6",
							LINKETH: "0x98EeB02BC20c5e7079983e8F0D0D839dFc8F74fA",
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x360ad4f9a9A8EFe9A8DCB5f461c4Cc1047E1Dcf9",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0xF0d50568e3A7e8259E16663972b11910F89BD8e7",
							BTCUSD:  "0xe7656e23fE8077D438aEfbec2fAbDf2D8e070C4f",
							USDCUSD: "0x1b8739bB4CdF0089d07097A9Ae5Bd274b29C6F16",
							LINKUSD: "0xc2e2848e28B9fE430Ab44F55a8437a33802a219C",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x7943e237c7F95DA44E0301572D358911207852Fa",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "", // Not supported
							BTCUSD:  "", // Not supported
							USDCUSD: "", // Not supported
							LINKUSD: "", // Not supported
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "0x00000000000000000000000000000000000000C8",
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "", // Not supported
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
					Multicall:    "0xcA11bde05977b3631167028862bE2a173976CA11",
					NicksFactory: "0x4e59b44847b379578588920cA78FbF26c0B4956C",
					WETH:         "0x4200000000000000000000000000000000000006",
					Permit2:      "0x000000000022D473030F116dDEE9F6B43aC78BA3",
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
						Feeds: ChainlinkFeedsAddressBook{
							ETHUSD:  "0xd9c93081210dFc33326B2af4C2c11848095E6a9a",
							BTCUSD:  "0x2AF69319fACBbc1ad77d56538B35c1f9FFe86dEF",
							USDCUSD: "0x25DdD2fEd0d51fe79d292Da47dd9f10AbdB4b3EC",
							LINKUSD: "0x331b7521a8985dbDdA5CF4FCDB57EC25465C55cB",
							LINKETH: "", // Not supported
						},
					},
					Arbitrum: ArbitrumAddressBook{
						NodeInterface: "", // Not supported
					},
					Optimism: OptimismAddressBook{
						GasPriceOracle: "0x420000000000000000000000000000000000000F",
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

	// ERC3009ByteCodeHex is OpenZeppelin's ERC3009 (v5.7.0) plus mint/burn, constructor(name, symbol); EIP-712 version "1".
	ERC3009ByteCodeHex = "0x610160604052348015610010575f5ffd5b5060405161166038038061166083398101604081905261002f91610203565b6040805180820190915260018152603160f81b602082015282908183600361005783826102f7565b50600461006482826102f7565b5050506100768261012060201b60201c565b6101205261008381610120565b61014052815160208084019190912060e052815190820120610100524660a05261010f60e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c0525061040d9050565b5f5f829050601f81511115610153578260405163305a27a960e01b815260040161014a91906103b5565b60405180910390fd5b805161015e826103ea565b179392505050565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112610189575f5ffd5b81516001600160401b038111156101a2576101a2610166565b604051601f8201601f19908116603f011681016001600160401b03811182821017156101d0576101d0610166565b6040528181528382016020018510156101e7575f5ffd5b8160208501602083015e5f918101602001919091529392505050565b5f5f60408385031215610214575f5ffd5b82516001600160401b03811115610229575f5ffd5b6102358582860161017a565b602085015190935090506001600160401b03811115610252575f5ffd5b61025e8582860161017a565b9150509250929050565b600181811c9082168061027c57607f821691505b60208210810361029a57634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156102f257828211156102f257805f5260205f20601f840160051c60208510156102cb57505f5b90810190601f840160051c035f5b818110156102ee575f838201556001016102d9565b5050505b505050565b81516001600160401b0381111561031057610310610166565b6103248161031e8454610268565b846102a0565b6020601f821160018114610356575f831561033f5750848201515b5f19600385901b1c1916600184901b1784556103ae565b5f84815260208120601f198516915b828110156103855787850151825560209485019460019092019101610365565b50848210156103a257868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b8051602080830151919081101561029a575f1960209190910360031b1b16919050565b60805160a05160c05160e05161010051610120516101405161120261045e5f395f6107f201525f6107c201525f610b6f01525f610b4701525f610aa201525f610acc01525f610af601526112025ff3fe608060405234801561000f575f5ffd5b50600436106100fb575f3560e01c806384b0196e11610093578063dd62ed3e11610063578063dd62ed3e1461020d578063e3ee160e14610245578063e94a010214610258578063ef55bec614610290575f5ffd5b806384b0196e146101c457806395d89b41146101df5780639dc29fac146101e7578063a9059cbb146101fa575f5ffd5b8063313ce567116100ce578063313ce5671461016557806340c10f19146101745780635a049a701461018957806370a082311461019c575f5ffd5b806306fdde03146100ff578063095ea7b31461011d57806318160ddd1461014057806323b872dd14610152575b5f5ffd5b6101076102a3565b6040516101149190610f10565b60405180910390f35b61013061012b366004610f44565b610333565b6040519015158152602001610114565b6002545b604051908152602001610114565b610130610160366004610f6c565b61034c565b60405160128152602001610114565b610187610182366004610f44565b61036f565b005b610187610197366004610fb6565b61037d565b6101446101aa366004611000565b6001600160a01b03165f9081526020819052604090205490565b6101cc610435565b6040516101149796959493929190611019565b610107610477565b6101876101f5366004610f44565b610486565b610130610208366004610f44565b610490565b61014461021b3660046110af565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b6101876102533660046110e0565b61049d565b610130610266366004610f44565b6001600160a01b03919091165f908152600760209081526040808320938352929052205460ff1690565b61018761029e3660046110e0565b610537565b6060600380546102b29061115b565b80601f01602080910402602001604051908101604052809291908181526020018280546102de9061115b565b80156103295780601f1061030057610100808354040283529160200191610329565b820191905f5260205f20905b81548152906001019060200180831161030c57829003601f168201915b5050505050905090565b5f33610340818585610601565b60019150505b92915050565b5f33610359858285610613565b61036485858561068f565b506001949350505050565b61037982826106ec565b5050565b604080517f158b0a9edf7a828aad02f63cd515c68ef2f50ba807396f6d12842833a159742960208201526001600160a01b03871691810191909152606081018590525f906103e4906080015b60405160208183030381529060405280519060200120610720565b90506103f28185858561074c565b6001600160a01b0316866001600160a01b03161461042357604051631df081fd60e21b815260040160405180910390fd5b61042d8686610778565b505050505050565b5f6060805f5f5f60606104466107bb565b61044e6107eb565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b6060600480546102b29061115b565b6103798282610816565b5f3361034081858561068f565b5f6104de7f7c7c6cdb67a18743f49ec6fa9b35f50d52ed05cbed4cc592e13b44501c1a22678b8b8b8b8b8b6040516020016103c99796959493929190611193565b90506104ec8185858561074c565b6001600160a01b03168a6001600160a01b03161461051d57604051631df081fd60e21b815260040160405180910390fd5b61052b8a8a8a8a8a8a61084a565b50505050505050505050565b5f6105787fd099cc98ef71107a616c4f0f941f04c322d8e254fe26b3c6668db87aae413de88b8b8b8b8b8b6040516020016103c99796959493929190611193565b90506105868185858561074c565b6001600160a01b03168a6001600160a01b0316146105b757604051631df081fd60e21b815260040160405180910390fd5b886001600160a01b03811633146105f25760405163ec442f0560e01b81526001600160a01b0390911660048201526024015b60405180910390fd5b5061052b8a8a8a8a8a8a61084a565b61060e838383600161089e565b505050565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f19811015610689578181101561067b57604051637dc7a0d960e11b81526001600160a01b038416600482015260248101829052604481018390526064016105e9565b61068984848484035f61089e565b50505050565b6001600160a01b0383166106b857604051634b637e8f60e11b81525f60048201526024016105e9565b6001600160a01b0382166106e15760405163ec442f0560e01b81525f60048201526024016105e9565b61060e838383610970565b6001600160a01b0382166107155760405163ec442f0560e01b81525f60048201526024016105e9565b6103795f8383610970565b5f61034661072c610a96565b8360405161190160f01b8152600281019290925260228201526042902090565b5f5f5f5f61075c88888888610bbf565b92509250925061076c8282610c87565b50909695505050505050565b6107828282610d3f565b60405181906001600160a01b038416907f1cdd46ff242716cdaa72d159d339a485b3438398348d68f09d7c8c0a59353d81905f90a35050565b60606107e67f0000000000000000000000000000000000000000000000000000000000000000610dc9565b905090565b60606107e67f0000000000000000000000000000000000000000000000000000000000000000610dc9565b6001600160a01b03821661083f57604051634b637e8f60e11b81525f60048201526024016105e9565b610379825f83610970565b6108548383610e06565b61085e8682610d3f565b60405181906001600160a01b038816907f98de503528ee59b575ef0c0a2576a82497bfc029a5685b209e9ec333479b10a5905f90a361042d86868661068f565b6001600160a01b0384166108c75760405163e602df0560e01b81525f60048201526024016105e9565b6001600160a01b0383166108f057604051634a1406b160e11b81525f60048201526024016105e9565b6001600160a01b038085165f908152600160209081526040808320938716835292905220829055801561068957826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b9258460405161096291815260200190565b60405180910390a350505050565b6001600160a01b03831661099a578060025f82825461098f91906111cf565b90915550610a0a9050565b6001600160a01b0383165f90815260208190526040902054818110156109ec5760405163391434e360e21b81526001600160a01b038516600482015260248101829052604481018390526064016105e9565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b038216610a2657600280548290039055610a44565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051610a8991815260200190565b60405180910390a3505050565b5f306001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016148015610aee57507f000000000000000000000000000000000000000000000000000000000000000046145b15610b1857507f000000000000000000000000000000000000000000000000000000000000000090565b6107e6604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0841115610bf857505f91506003905082610c7d565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610c49573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b038116610c7457505f925060019150829050610c7d565b92505f91508190505b9450945094915050565b5f826003811115610c9a57610c9a6111ee565b03610ca3575050565b6001826003811115610cb757610cb76111ee565b03610cd55760405163f645eedf60e01b815260040160405180910390fd5b6002826003811115610ce957610ce96111ee565b03610d0a5760405163fce698f760e01b8152600481018290526024016105e9565b6003826003811115610d1e57610d1e6111ee565b03610379576040516335e2f38360e21b8152600481018290526024016105e9565b6001600160a01b0382165f9081526007602090815260408083208484529091529020548290829060ff1615610d9857604051638f7808c160e01b81526001600160a01b03909216600483015260248201526044016105e9565b50506001600160a01b039091165f90815260076020908152604080832093835292905220805460ff19166001179055565b60605f610dd583610e75565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b81811665800000000000165f8115610e2557610e20610e9c565b610e2d565b610e2d610ea6565b65ffffffffffff1690508119841681118015610e4b57508119831681105b8484909161042d57604051634a931c1760e01b8152600481019290925260248201526044016105e9565b5f60ff8216601f81111561034657604051632cd44ac360e21b815260040160405180910390fd5b5f6107e643610eac565b5f6107e6425b5f65ffffffffffff821115610ede576040516306dfcc6560e41b815260306004820152602481018390526044016105e9565b5090565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b602081525f610f226020830184610ee2565b9392505050565b80356001600160a01b0381168114610f3f575f5ffd5b919050565b5f5f60408385031215610f55575f5ffd5b610f5e83610f29565b946020939093013593505050565b5f5f5f60608486031215610f7e575f5ffd5b610f8784610f29565b9250610f9560208501610f29565b929592945050506040919091013590565b803560ff81168114610f3f575f5ffd5b5f5f5f5f5f60a08688031215610fca575f5ffd5b610fd386610f29565b945060208601359350610fe860408701610fa6565b94979396509394606081013594506080013592915050565b5f60208284031215611010575f5ffd5b610f2282610f29565b60ff60f81b8816815260e060208201525f61103760e0830189610ee2565b82810360408401526110498189610ee2565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b8181101561109e578351835260209384019390920191600101611080565b50909b9a5050505050505050505050565b5f5f604083850312156110c0575f5ffd5b6110c983610f29565b91506110d760208401610f29565b90509250929050565b5f5f5f5f5f5f5f5f5f6101208a8c0312156110f9575f5ffd5b6111028a610f29565b985061111060208b01610f29565b975060408a0135965060608a0135955060808a0135945060a08a0135935061113a60c08b01610fa6565b989b979a50959894979396929550929360e081013593506101000135919050565b600181811c9082168061116f57607f821691505b60208210810361118d57634e487b7160e01b5f52602260045260245ffd5b50919050565b9687526001600160a01b0395861660208801529390941660408601526060850191909152608084015260a083019190915260c082015260e00190565b8082018082111561034657634e487b7160e01b5f52601160045260245ffd5b634e487b7160e01b5f52602160045260245ffd"

	// ERC4626ByteCodeHex is OpenZeppelin's mocks/token/ERC4626Mock.sol (v5.7.0) built on standards/erc4626/solidity: ERC4626 over constructor(underlying) plus share mint/burn, name "ERC4626Mock", symbol "E4626M"; solc 0.8.35, 200 runs, no metadata.
	ERC4626ByteCodeHex = "0x60c060405234801561000f575f5ffd5b5060405161146d38038061146d83398101604081905261002e91610101565b806040518060400160405280600b81526020016a455243343632364d6f636b60a81b8152506040518060400160405280600681526020016545343632364d60d01b815250816003908161008191906101d1565b50600461008e82826101d1565b5050505f5f6100a2836100ce60201b60201c565b91509150816100b25760126100b4565b805b60ff1660a05250506001600160a01b03166080525061028f565b63313ce56760e01b5f818152908190602082600481875afa5f51601f3d1190911661010082101695908602945092505050565b5f60208284031215610111575f5ffd5b81516001600160a01b0381168114610127575f5ffd5b9392505050565b634e487b7160e01b5f52604160045260245ffd5b600181811c9082168061015657607f821691505b60208210810361017457634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101cc57828211156101cc57805f5260205f20601f840160051c60208510156101a557505f5b90810190601f840160051c035f5b818110156101c8575f838201556001016101b3565b5050505b505050565b81516001600160401b038111156101ea576101ea61012e565b6101fe816101f88454610142565b8461017a565b6020601f821160018114610230575f83156102195750848201515b5f19600385901b1c1916600184901b178455610288565b5f84815260208120601f198516915b8281101561025f578785015182556020948501946001909201910161023f565b508482101561027c57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b60805160a0516111a86102c55f395f61055801525f8181610260015281816103dc01528181610bb00152610bdc01526111a85ff3fe608060405234801561000f575f5ffd5b50600436106101a1575f3560e01c806370a08231116100f3578063ba08765211610093578063ce96cb771161006e578063ce96cb771461037b578063d905777e1461038e578063dd62ed3e146103a1578063ef8b30f714610368575f5ffd5b8063ba08765214610355578063c63d75b61461028a578063c6e6f59214610368575f5ffd5b80639dc29fac116100ce5780639dc29fac14610309578063a9059cbb1461031c578063b3d7f6b91461032f578063b460af9414610342575f5ffd5b806370a08231146102c657806394bf804d146102ee57806395d89b4114610301575f5ffd5b806323b872dd1161015e578063402d267d11610139578063402d267d1461028a57806340c10f191461029e5780634cdad506146101d55780636e553f65146102b3575f5ffd5b806323b872dd14610226578063313ce5671461023957806338d52e0f14610253575f5ffd5b806301e1d114146101a557806306fdde03146101c057806307a2d13a146101d5578063095ea7b3146101e85780630a28a4771461020b57806318160ddd1461021e575b5f5ffd5b6101ad6103d9565b6040519081526020015b60405180910390f35b6101c8610468565b6040516101b79190610e45565b6101ad6101e3366004610e7a565b6104f8565b6101fb6101f6366004610eac565b610509565b60405190151581526020016101b7565b6101ad610219366004610e7a565b610520565b6002546101ad565b6101fb610234366004610ed4565b61052c565b610241610551565b60405160ff90911681526020016101b7565b6040516001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001681526020016101b7565b6101ad610298366004610f0e565b505f1990565b6102b16102ac366004610eac565b61057c565b005b6101ad6102c1366004610f27565b61058a565b6101ad6102d4366004610f0e565b6001600160a01b03165f9081526020819052604090205490565b6101ad6102fc366004610f27565b6105bb565b6101c86105d6565b6102b1610317366004610eac565b6105e5565b6101fb61032a366004610eac565b6105ef565b6101ad61033d366004610e7a565b6105fc565b6101ad610350366004610f51565b610608565b6101ad610363366004610f51565b61065e565b6101ad610376366004610e7a565b6106ab565b6101ad610389366004610f0e565b6106b6565b6101ad61039c366004610f0e565b6106bf565b6101ad6103af366004610f8a565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b5f7f00000000000000000000000000000000000000000000000000000000000000006040516370a0823160e01b81523060048201526001600160a01b0391909116906370a0823190602401602060405180830381865afa15801561043f573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906104639190610fb2565b905090565b60606003805461047790610fc9565b80601f01602080910402602001604051908101604052809291908181526020018280546104a390610fc9565b80156104ee5780601f106104c5576101008083540402835291602001916104ee565b820191905f5260205f20905b8154815290600101906020018083116104d157829003601f168201915b5050505050905090565b5f610503825f6106dc565b92915050565b5f33610516818585610714565b5060019392505050565b5f610503826001610726565b5f33610539858285610755565b6105448585856107be565b60019150505b9392505050565b5f610463817f0000000000000000000000000000000000000000000000000000000000000000611015565b610586828261081b565b5050565b5f5f1961059b565b60405180910390fd5b5f6105a5856106ab565b90506105b33385878461084f565b949350505050565b5f5f195f6105c8856105fc565b90506105b33385838861084f565b60606004805461047790610fc9565b61058682826108bf565b5f336105168185856107be565b5f6105038260016106dc565b5f5f610613836106b6565b90508085111561063c57828582604051633fa733bb60e21b81526004016105929392919061102e565b5f61064686610520565b905061065533868689856108f3565b95945050505050565b5f5f610669836106bf565b90508085111561069257828582604051632e52afbb60e21b81526004016105929392919061102e565b5f61069c866104f8565b9050610655338686848a6108f3565b5f610503825f610726565b5f6105036101e3835b6001600160a01b0381165f90815260208190526040812054610503565b5f61054a6106e86103d9565b6106f390600161104f565b6106fe5f600a611145565b60025461070b919061104f565b85919085610992565b61072183838360016109d4565b505050565b5f61054a61073582600a611145565b600254610742919061104f565b61074a6103d9565b61070b90600161104f565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f198110156107b857818110156107aa57828183604051637dc7a0d960e11b81526004016105929392919061102e565b6107b884848484035f6109d4565b50505050565b6001600160a01b0383166107e757604051634b637e8f60e11b81525f6004820152602401610592565b6001600160a01b0382166108105760405163ec442f0560e01b81525f6004820152602401610592565b610721838383610a98565b6001600160a01b0382166108445760405163ec442f0560e01b81525f6004820152602401610592565b6105865f8383610a98565b6108598483610bab565b610863838261081b565b826001600160a01b0316846001600160a01b03167fdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d784846040516108b1929190918252602082015260400190565b60405180910390a350505050565b6001600160a01b0382166108e857604051634b637e8f60e11b81525f6004820152602401610592565b610586825f83610a98565b826001600160a01b0316856001600160a01b03161461091757610917838683610755565b61092183826108bf565b61092b8483610bd7565b826001600160a01b0316846001600160a01b0316866001600160a01b03167ffbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db8585604051610983929190918252602082015260400190565b60405180910390a45050505050565b5f6109bf61099f83610c02565b80156109ba57505f84806109b5576109b5611153565b868809115b151590565b6109ca868686610c2e565b610655919061104f565b6001600160a01b0384166109fd5760405163e602df0560e01b81525f6004820152602401610592565b6001600160a01b038316610a2657604051634a1406b160e11b81525f6004820152602401610592565b6001600160a01b038085165f90815260016020908152604080832093871683529290522082905580156107b857826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925846040516108b191815260200190565b6001600160a01b038316610ac2578060025f828254610ab7919061104f565b90915550610b1f9050565b6001600160a01b0383165f9081526020819052604090205481811015610b015783818360405163391434e360e21b81526004016105929392919061102e565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b038216610b3b57600280548290039055610b59565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef83604051610b9e91815260200190565b60405180910390a3505050565b6105867f0000000000000000000000000000000000000000000000000000000000000000833084610cde565b6105867f00000000000000000000000000000000000000000000000000000000000000008383610d14565b5f6002826003811115610c1757610c17611167565b610c21919061117b565b60ff166001149050919050565b5f5f5f610c3b8686610d49565b91509150815f03610c5f57838181610c5557610c55611153565b049250505061054a565b818411610c7657610c766003851502601118610d65565b5f848688095f868103871696879004966002600389028118808a02820302808a02820302808a02820302808a02820302808a02820302808a02909103029181900381900460010185841190960395909502919093039390930492909217029150509392505050565b610cec848484846001610d76565b6107b857604051635274afe760e01b81526001600160a01b0385166004820152602401610592565b610d218383836001610de3565b61072157604051635274afe760e01b81526001600160a01b0384166004820152602401610592565b5f805f1983850993909202808410938190039390930393915050565b634e487b715f52806020526024601cfd5b6040516323b872dd60e01b5f8181526001600160a01b038781166004528616602452604485905291602083606481808c5af1925060015f51148316610dd2578383151615610dc6573d5f823e3d81fd5b5f883b113d1516831692505b604052505f60605295945050505050565b60405163a9059cbb60e01b5f8181526001600160a01b038616600452602485905291602083604481808b5af1925060015f51148316610e39578383151615610e2d573d5f823e3d81fd5b5f873b113d1516831692505b60405250949350505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f60208284031215610e8a575f5ffd5b5035919050565b80356001600160a01b0381168114610ea7575f5ffd5b919050565b5f5f60408385031215610ebd575f5ffd5b610ec683610e91565b946020939093013593505050565b5f5f5f60608486031215610ee6575f5ffd5b610eef84610e91565b9250610efd60208501610e91565b929592945050506040919091013590565b5f60208284031215610f1e575f5ffd5b61054a82610e91565b5f5f60408385031215610f38575f5ffd5b82359150610f4860208401610e91565b90509250929050565b5f5f5f60608486031215610f63575f5ffd5b83359250610f7360208501610e91565b9150610f8160408501610e91565b90509250925092565b5f5f60408385031215610f9b575f5ffd5b610fa483610e91565b9150610f4860208401610e91565b5f60208284031215610fc2575f5ffd5b5051919050565b600181811c90821680610fdd57607f821691505b602082108103610ffb57634e487b7160e01b5f52602260045260245ffd5b50919050565b634e487b7160e01b5f52601160045260245ffd5b60ff818116838216019081111561050357610503611001565b6001600160a01b039390931683526020830191909152604082015260600190565b8082018082111561050357610503611001565b6001815b600184111561109d5780850481111561108157611081611001565b600184161561108f57908102905b60019390931c928002611066565b935093915050565b5f826110b357506001610503565b816110bf57505f610503565b81600181146110d557600281146110df576110fb565b6001915050610503565b60ff8411156110f0576110f0611001565b50506001821b610503565b5060208310610133831016604e8410600b841016171561111e575081810a610503565b61112a5f198484611062565b805f190482111561113d5761113d611001565b029392505050565b5f61054a60ff8416836110a5565b634e487b7160e01b5f52601260045260245ffd5b634e487b7160e01b5f52602160045260245ffd5b5f60ff83168061119957634e487b7160e01b5f52601260045260245ffd5b8060ff8416069150509291505056"

	// ERC1271WalletByteCodeHex is OpenZeppelin's mocks/ERC1271WalletMock.sol (v5.7.0): Ownable, isValidSignature accepts the owner's ECDSA signature; constructor(originalOwner); solc 0.8.35, 200 runs, no metadata.
	ERC1271WalletByteCodeHex = "0x6080604052348015600e575f5ffd5b506040516105ac3803806105ac833981016040819052602b9160b4565b806001600160a01b038116605857604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b605f816065565b505060df565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f6020828403121560c3575f5ffd5b81516001600160a01b038116811460d8575f5ffd5b9392505050565b6104c0806100ec5f395ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c80631626ba7e1461004e578063715018a61461007f5780638da5cb5b14610089578063f2fde38b146100a3575b5f5ffd5b61006161005c3660046103c9565b6100b6565b6040516001600160e01b031990911681526020015b60405180910390f35b6100876100f0565b005b5f546040516001600160a01b039091168152602001610076565b6100876100b1366004610486565b610103565b5f80546001600160a01b03166100cc8484610145565b6001600160a01b0316146100e0575f6100e9565b630b135d3f60e11b5b9392505050565b6100f861016d565b6101015f610199565b565b61010b61016d565b6001600160a01b03811661013957604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b61014281610199565b50565b5f5f5f5f61015386866101e8565b9250925092506101638282610231565b5090949350505050565b5f546001600160a01b031633146101015760405163118cdaa760e01b8152336004820152602401610130565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f5f5f835160410361021f576020840151604085015160608601515f1a610211888285856102ed565b95509550955050505061022a565b505081515f91506002905b9250925092565b5f826003811115610244576102446104ac565b0361024d575050565b6001826003811115610261576102616104ac565b0361027f5760405163f645eedf60e01b815260040160405180910390fd5b6002826003811115610293576102936104ac565b036102b45760405163fce698f760e01b815260048101829052602401610130565b60038260038111156102c8576102c86104ac565b036102e9576040516335e2f38360e21b815260048101829052602401610130565b5050565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a084111561032657505f915060039050826103ab565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610377573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b0381166103a257505f9250600191508290506103ab565b92505f91508190505b9450945094915050565b634e487b7160e01b5f52604160045260245ffd5b5f5f604083850312156103da575f5ffd5b82359150602083013567ffffffffffffffff8111156103f7575f5ffd5b8301601f81018513610407575f5ffd5b803567ffffffffffffffff811115610421576104216103b5565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610450576104506103b5565b604052818152828201602001871015610467575f5ffd5b816020840160208301375f602083830101528093505050509250929050565b5f60208284031215610496575f5ffd5b81356001600160a01b03811681146100e9575f5ffd5b634e487b7160e01b5f52602160045260245ffd"

	// ERC1271WalletRuntimeHex is ERC1271WalletByteCodeHex's runtime code, for a state override; the owner sits in storage slot 0.
	ERC1271WalletRuntimeHex = "0x608060405234801561000f575f5ffd5b506004361061004a575f3560e01c80631626ba7e1461004e578063715018a61461007f5780638da5cb5b14610089578063f2fde38b146100a3575b5f5ffd5b61006161005c3660046103c9565b6100b6565b6040516001600160e01b031990911681526020015b60405180910390f35b6100876100f0565b005b5f546040516001600160a01b039091168152602001610076565b6100876100b1366004610486565b610103565b5f80546001600160a01b03166100cc8484610145565b6001600160a01b0316146100e0575f6100e9565b630b135d3f60e11b5b9392505050565b6100f861016d565b6101015f610199565b565b61010b61016d565b6001600160a01b03811661013957604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b61014281610199565b50565b5f5f5f5f61015386866101e8565b9250925092506101638282610231565b5090949350505050565b5f546001600160a01b031633146101015760405163118cdaa760e01b8152336004820152602401610130565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f5f5f835160410361021f576020840151604085015160608601515f1a610211888285856102ed565b95509550955050505061022a565b505081515f91506002905b9250925092565b5f826003811115610244576102446104ac565b0361024d575050565b6001826003811115610261576102616104ac565b0361027f5760405163f645eedf60e01b815260040160405180910390fd5b6002826003811115610293576102936104ac565b036102b45760405163fce698f760e01b815260048101829052602401610130565b60038260038111156102c8576102c86104ac565b036102e9576040516335e2f38360e21b815260048101829052602401610130565b5050565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a084111561032657505f915060039050826103ab565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610377573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b0381166103a257505f9250600191508290506103ab565b92505f91508190505b9450945094915050565b634e487b7160e01b5f52604160045260245ffd5b5f5f604083850312156103da575f5ffd5b82359150602083013567ffffffffffffffff8111156103f7575f5ffd5b8301601f81018513610407575f5ffd5b803567ffffffffffffffff811115610421576104216103b5565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610450576104506103b5565b604052818152828201602001871015610467575f5ffd5b816020840160208301375f602083830101528093505050509250929050565b5f60208284031215610496575f5ffd5b81356001600160a01b03811681146100e9575f5ffd5b634e487b7160e01b5f52602160045260245ffd"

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
)
