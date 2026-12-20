package ethregistrar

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
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ETHRegistrarSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ETHRegistrarHex     string
	PaymentTokenHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client       rpc.Client
	registrar    *ETHRegistrar
	token        *erc20.ERC20
	key          *types.PrivateKey
	from         *types.Address
	contract     *types.Address
	paymentToken *types.Address
	zero         *types.Address
	mintFn       *abi.Function
	nukeFn       *abi.Function
	minAge       uint64
	maxAge       uint64
	minDuration  uint64
	first        *Registration
	second       *Registration
	third        *Registration
	firstCommit  *core.Receipt
	firstAt      uint64
	tokenID      *big.Int
	expiry       uint64
	totalFee     *big.Int
}

func TestETHRegistrarSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.ETHRegistrar == "" || c.Addresses.Protocol.ENS.PaymentToken == "" {
		t.Skip("testenv: no ETHRegistrar with a mintable payment token configured for this network")
	}

	suite.Run(t, &ETHRegistrarSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ETHRegistrarHex:     c.Addresses.Protocol.ENS.ETHRegistrar,
		PaymentTokenHex:     c.Addresses.Protocol.ENS.PaymentToken,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ETHRegistrarSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.registrar = New(s.client)
	s.token = erc20.New(s.client)
	s.totalFee = big.NewInt(0)
	s.contract = types.MustNewAddressFromHex(s.ETHRegistrarHex)
	s.paymentToken = types.MustNewAddressFromHex(s.PaymentTokenHex)
	s.zero = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	s.mintFn = abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
	s.nukeFn = abi.NewFunction("nuke", abi.NewTypes(abi.Address), nil)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.minAge, err = s.registrar.MinCommitmentAge(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.maxAge, err = s.registrar.MaxCommitmentAge(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.minDuration, err = s.registrar.MinRegisterDuration(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)

	mintData, err := s.mintFn.EncodeCall(s.from, big.NewInt(1_000_000_000))
	s.Require().NoError(err)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.paymentToken, mintData)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	referrer := [32]byte(core.Keccak256([]byte("go-evmkit")).Bytes())
	labels := []string{fmt.Sprintf("evmkit-%x", random), fmt.Sprintf("evmkit-%x", random), fmt.Sprintf("evmkit-%x-b", random)}
	var registrations []*Registration
	for _, label := range labels {
		secret, err := NewSecret()
		s.Require().NoError(err)
		registrations = append(registrations, NewRegistration(label, s.from, secret, s.zero, s.zero, s.minDuration, referrer))
	}
	s.first, s.second, s.third = registrations[0], registrations[1], registrations[2]

	var lastAt uint64
	for i, r := range registrations {
		commitment, err := ComputeCommitment(r)
		s.Require().NoError(err)
		signed, err := s.registrar.Commit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "commit %d reverted", i)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		var block core.Block
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
		lastAt = block.Timestamp
		if i == 0 {
			s.firstCommit, s.firstAt = receipt, lastAt
		}
	}

	s.Require().Eventually(func() bool {
		var block core.Block
		if err := s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block)); err != nil {
			return false
		}
		return block.Timestamp >= lastAt+s.minAge
	}, 3*time.Minute, 2*time.Second, "commitments never reached MIN_COMMITMENT_AGE")

	s.T().Logf("SetupSuite: registrar %s, payment token %s, actor %s, labels %q, first commit block %d at %d", s.contract, s.paymentToken, s.from, labels, s.firstCommit.BlockNumber, s.firstAt)
}

func (s *ETHRegistrarSuite) TearDownSuite() {
	if s.key != nil && s.nukeFn != nil {
		ctx, cancel := context.WithTimeout(s.T().Context(), 2*time.Minute)
		defer cancel()
		nukeData, err := s.nukeFn.EncodeCall(s.from)
		if err == nil {
			var sent core.Transaction
			if sent, err = bind.Transact(ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), s.paymentToken, nukeData); err == nil {
				if hash, err := sent.Hash(); err == nil {
					if receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout); err == nil && receipt.EffectiveGasPrice != nil {
						s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
					}
				}
			}
		}
		if err != nil {
			s.T().Logf("TearDownSuite: burning leftover payment tokens failed: %v", err)
		}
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
		s.T().Logf("ETHRegistrarSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ETHRegistrarSuite) Test01DeploymentReportsItsParametersAndInterfaces() {
	grace, err := s.registrar.GracePeriod(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	minRenew, err := s.registrar.MinRenewDuration(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	registry, err := s.registrar.ETHRegistry(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	beneficiary, err := s.registrar.Beneficiary(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	oracle, err := s.registrar.RentPriceOracle(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	owner, err := s.registrar.Owner(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)

	s.Require().Greater(s.maxAge, s.minAge, "the constructor rejects maxCommitmentAge <= minCommitmentAge")
	s.Require().Positive(s.minDuration)
	s.Require().Equal(uint64(1), minRenew)
	for _, a := range []*types.Address{registry, beneficiary, oracle, owner} {
		s.Require().False(a.Equal(s.zero))
	}
	for _, a := range []*types.Address{registry, oracle} {
		var code string
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", a.String(), rpc.BlockTagLatest, &code)))
		s.Require().NotEqual("0x", code, "%s has no code", a)
	}
	for _, id := range []erc165.InterfaceID{IETHRegistrarID, IETHRenewerID, IRentPriceOracleProviderID, {0x01, 0xff, 0xc9, 0xa7}} {
		ok, err := s.registrar.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(ok, "0x%x", id)
	}
	ok, err := s.registrar.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(ok)

	s.T().Logf("ETHRegistrar Test01DeploymentReportsItsParametersAndInterfaces Result")
	s.T().Logf("\tcommitment age [%d, %d) s, min register %d s, min renew %d s, grace %d s", s.minAge, s.maxAge, s.minDuration, minRenew, grace)
	s.T().Logf("\tregistry %s, beneficiary %s, oracle %s, owner %s", registry, beneficiary, oracle, owner)
}

func (s *ETHRegistrarSuite) Test02CommitRecordsTheBlockTimestamp() {
	commitment, err := ComputeCommitment(s.first)
	s.Require().NoError(err)
	onchain, err := s.registrar.MakeCommitment(s.ctx, nil, NewMakeCommitmentRequest(s.contract, s.first))
	s.Require().NoError(err)
	s.Require().True(commitment.Equal(onchain))

	at, err := s.registrar.CommitmentAt(s.ctx, nil, NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
	s.Require().NoError(err)
	s.Require().Equal(s.firstAt, at)
	unknown, err := s.registrar.CommitmentAt(s.ctx, nil, NewCommitmentRequest(s.contract, [32]byte(core.Keccak256([]byte("never committed")).Bytes())))
	s.Require().NoError(err)
	s.Require().Zero(unknown)

	events, err := ExtractCommitmentsMade(s.firstCommit.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.contract))
	s.Require().True(events[0].Commitment.Equal(commitment))

	s.T().Logf("ETHRegistrar Test02CommitRecordsTheBlockTimestamp Result")
	s.T().Logf("\tcommitment %s made in tx %s at %d; makeCommitment and ComputeCommitment agree", commitment, s.firstCommit.TxHash, at)
}

func (s *ETHRegistrarSuite) Test03QuotesFollowTheOracleRules() {
	available, err := s.registrar.IsAvailable(s.ctx, nil, NewLabelRequest(s.contract, s.first.Label))
	s.Require().NoError(err)
	s.Require().True(available)
	renewable, err := s.registrar.IsRenewable(s.ctx, nil, NewLabelRequest(s.contract, s.first.Label))
	s.Require().NoError(err)
	s.Require().False(renewable)
	price, err := s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, s.first.Label, s.minDuration, s.paymentToken))
	s.Require().NoError(err)
	s.Require().Positive(price.Base.Sign())
	s.Require().Zero(price.Premium.Sign(), "a never-registered name carries no premium")
	longer, err := s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, s.first.Label, 2*s.minDuration, s.paymentToken))
	s.Require().NoError(err)
	s.Require().Equal(1, longer.Base.Cmp(price.Base))

	_, err = s.registrar.GetRenewPrice(s.ctx, nil, NewPriceRequest(s.contract, s.first.Label, s.minDuration, s.paymentToken))
	s.Require().ErrorIs(err, ErrNameNotRenewable)
	_, err = s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, "ab", s.minDuration, s.paymentToken))
	s.Require().ErrorIs(err, ErrNotValid)
	_, err = s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, s.first.Label, s.minDuration-1, s.paymentToken))
	short, ok := errors.AsType[*DurationTooShortError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Equal(NewDurationTooShortError(s.minDuration-1, s.minDuration), short)
	_, err = s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, s.first.Label, s.minDuration, s.contract))
	s.Require().ErrorIs(err, ErrPaymentTokenNotSupported)

	s.T().Logf("ETHRegistrar Test03QuotesFollowTheOracleRules Result")
	s.T().Logf("\t%s: %s base for %d s, %s for twice that; short label, short duration and foreign token rejected", s.first.Label, price.Base, s.minDuration, longer.Base)
}

func (s *ETHRegistrarSuite) Test04RecommittingAnUnexpiredCommitmentReverts() {
	commitment, err := ComputeCommitment(s.first)
	s.Require().NoError(err)

	signed, err := s.registrar.Commit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
	s.Require().ErrorIs(err, ErrUnexpiredCommitmentExists)
	s.Require().Nil(signed)

	s.T().Logf("ETHRegistrar Test04RecommittingAnUnexpiredCommitmentReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ETHRegistrarSuite) Test05RegisterBeforeMinCommitmentAgeIsTooNew() {
	secret, err := NewSecret()
	s.Require().NoError(err)
	r := NewRegistration(s.third.Label+"-new", s.from, secret, s.zero, s.zero, s.minDuration, [32]byte{})
	commitment, err := ComputeCommitment(r)
	s.Require().NoError(err)
	signed, err := s.registrar.Commit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	at, err := s.registrar.CommitmentAt(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
	s.Require().NoError(err)

	_, err = s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewRegisterRequest(s.contract, r, s.paymentToken))
	tooNew, ok := errors.AsType[*CommitmentTooNewError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Equal([32]byte(commitment.Bytes()), tooNew.Commitment)
	s.Require().Equal(at+s.minAge, tooNew.ValidFrom)
	s.Require().Equal(at, tooNew.BlockTimestamp)

	s.T().Logf("ETHRegistrar Test05RegisterBeforeMinCommitmentAgeIsTooNew Result")
	s.T().Logf("\tcommitted at %d in block %d: %v", at, receipt.BlockNumber, err)
}

func (s *ETHRegistrarSuite) Test06RegisterWithoutCommitmentIsTooOld() {
	secret, err := NewSecret()
	s.Require().NoError(err)
	r := NewRegistration(s.third.Label+"-none", s.from, secret, s.zero, s.zero, s.minDuration, [32]byte{})

	_, err = s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterRequest(s.contract, r, s.paymentToken))
	tooOld, ok := errors.AsType[*CommitmentTooOldError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Equal(s.maxAge, tooOld.ValidTo, "an unknown commitment counts as made at time 0")
	signed, err := s.registrar.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterRequest(s.contract, r, s.paymentToken))
	s.Require().ErrorIs(err, ErrCommitmentTooOld)
	s.Require().Nil(signed)

	s.T().Logf("ETHRegistrar Test06RegisterWithoutCommitmentIsTooOld Result")
	s.T().Logf("\t%v", err)
}

func (s *ETHRegistrarSuite) Test07ZeroOwnerIsRejectedBeforeTheCall() {
	r := NewRegistration(s.third.Label, s.zero, s.third.Secret, s.third.Subregistry, s.third.Resolver, s.third.Duration, s.third.Referrer)

	commitment, err := ComputeCommitment(r)
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().Nil(commitment)
	_, err = s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterRequest(s.contract, r, s.paymentToken))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	s.Require().NotErrorIs(err, ErrInvalidOwner)

	s.T().Logf("ETHRegistrar Test07ZeroOwnerIsRejectedBeforeTheCall Result")
	s.T().Logf("\t%v", err)
}

func (s *ETHRegistrarSuite) Test08RegisterWithoutAllowanceSurfacesTheTokenError() {
	innerKey := make([]byte, 64)
	copy(innerKey[12:32], s.from.Bytes())
	innerKey[63] = 1
	allowanceKey := make([]byte, 32, 64)
	copy(allowanceKey[12:], s.contract.Bytes())
	allowanceKey = append(allowanceKey, core.Keccak256(innerKey).Bytes()...)
	override := rpc.NewStateOverride().WithStateDiff(s.paymentToken, [32]byte(core.Keccak256(allowanceKey).Bytes()), [32]byte{})
	allowance, err := s.token.Allowance(s.ctx, bind.NewCallOptions().WithStateOverride(override), erc20.NewAllowanceRequest(s.paymentToken, s.from, s.contract))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	_, err = s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithStateOverride(override), NewRegisterRequest(s.contract, s.third, s.paymentToken))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	s.Require().NotErrorIs(err, ErrUnknown)

	s.T().Logf("ETHRegistrar Test08RegisterWithoutAllowanceSurfacesTheTokenError Result")
	s.T().Logf("\t%v", err)
}

func (s *ETHRegistrarSuite) Test09RegisterInAnUnsupportedTokenReverts() {
	_, err := s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterRequest(s.contract, s.third, s.contract))
	s.Require().ErrorIs(err, ErrPaymentTokenNotSupported)

	s.T().Logf("ETHRegistrar Test09RegisterInAnUnsupportedTokenReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ETHRegistrarSuite) Test10StateOverrideAgesACommitmentPastMaxAge() {
	commitment, err := ComputeCommitment(s.third)
	s.Require().NoError(err)
	slotKey := append(append([]byte{}, commitment.Bytes()...), make([]byte, 32)...)
	slotKey[63] = 2
	slot := [32]byte(core.Keccak256(slotKey).Bytes())
	at, err := s.registrar.CommitmentAt(s.ctx, nil, NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
	s.Require().NoError(err)
	s.Require().Positive(at)
	var aged [32]byte
	new(big.Int).SetUint64(at - s.maxAge).FillBytes(aged[:])
	override := rpc.NewStateOverride().WithStateDiff(s.contract, slot, aged)

	seen, err := s.registrar.CommitmentAt(s.ctx, bind.NewCallOptions().WithStateOverride(override), NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
	s.Require().NoError(err)
	s.Require().Equal(at-s.maxAge, seen, "commitmentAt lives in slot 2")
	_, err = s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from).WithStateOverride(override), NewRegisterRequest(s.contract, s.third, s.paymentToken))
	tooOld, ok := errors.AsType[*CommitmentTooOldError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Equal(at, tooOld.ValidTo)

	s.T().Logf("ETHRegistrar Test10StateOverrideAgesACommitmentPastMaxAge Result")
	s.T().Logf("\tcommitted at %d, overridden to %d: %v", at, seen, err)
}

func (s *ETHRegistrarSuite) Test11StateOverrideFundsAStrangerForASimulatedRegister() {
	stranger := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	secret, err := NewSecret()
	s.Require().NoError(err)
	r := NewRegistration(s.third.Label+"-sim", stranger, secret, s.zero, s.zero, s.minDuration, [32]byte{})
	commitment, err := ComputeCommitment(r)
	s.Require().NoError(err)
	price, err := s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, r.Label, r.Duration, s.paymentToken))
	s.Require().NoError(err)

	padded := make([]byte, 32)
	copy(padded[12:], stranger.Bytes())
	commitmentKey := append(append([]byte{}, commitment.Bytes()...), make([]byte, 32)...)
	commitmentKey[63] = 2
	balanceKey := append(append([]byte{}, padded...), make([]byte, 32)...)
	innerKey := append(append([]byte{}, padded...), make([]byte, 32)...)
	innerKey[63] = 1
	spender := make([]byte, 32)
	copy(spender[12:], s.contract.Bytes())
	allowanceKey := append(spender, core.Keccak256(innerKey).Bytes()...)
	var committedAt, funds [32]byte
	new(big.Int).SetUint64(s.firstAt - s.minAge).FillBytes(committedAt[:])
	price.Total().FillBytes(funds[:])
	override := rpc.NewStateOverride().
		WithStateDiff(s.contract, [32]byte(core.Keccak256(commitmentKey).Bytes()), committedAt).
		WithStateDiff(s.paymentToken, [32]byte(core.Keccak256(balanceKey).Bytes()), funds).
		WithStateDiff(s.paymentToken, [32]byte(core.Keccak256(allowanceKey).Bytes()), funds)

	balance, err := s.token.BalanceOf(s.ctx, bind.NewCallOptions().WithStateOverride(override), erc20.NewBalanceOfRequest(s.paymentToken, stranger))
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(price.Total()), "balances live in slot 0")
	allowance, err := s.token.Allowance(s.ctx, bind.NewCallOptions().WithStateOverride(override), erc20.NewAllowanceRequest(s.paymentToken, stranger, s.contract))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Cmp(price.Total()), "allowances live in slot 1")

	tokenID, err := s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(stranger).WithStateOverride(override), NewRegisterRequest(s.contract, r, s.paymentToken))
	s.Require().NoError(err)
	s.Require().Positive(tokenID.Sign())
	short := new(big.Int).Sub(price.Total(), big.NewInt(1))
	var underfunded [32]byte
	short.FillBytes(underfunded[:])
	_, underfundedErr := s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(stranger).WithStateOverride(override.WithStateDiff(s.paymentToken, [32]byte(core.Keccak256(balanceKey).Bytes()), underfunded)), NewRegisterRequest(s.contract, r, s.paymentToken))
	s.Require().ErrorIs(underfundedErr, erc20.ErrInsufficientBalance)
	available, err := s.registrar.IsAvailable(s.ctx, nil, NewLabelRequest(s.contract, r.Label))
	s.Require().NoError(err)
	s.Require().True(available, "eth_call registers nothing")

	s.T().Logf("ETHRegistrar Test11StateOverrideFundsAStrangerForASimulatedRegister Result")
	s.T().Logf("\t%s would mint token %s for %s; one unit short: %v", r.Label, tokenID, price.Total(), underfundedErr)
}

func (s *ETHRegistrarSuite) Test12RegisterConsumesTheCommitmentAndPays() {
	price, err := s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, s.first.Label, s.first.Duration, s.paymentToken))
	s.Require().NoError(err)
	beneficiary, err := s.registrar.Beneficiary(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.paymentToken, s.contract, price.Total()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	before, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.paymentToken, s.from))
	s.Require().NoError(err)

	simulated, err := s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterRequest(s.contract, s.first, s.paymentToken))
	s.Require().NoError(err)
	signed, err = s.registrar.Register(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRegisterRequest(s.contract, s.first, s.paymentToken))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "register reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	registeredAt := block.Timestamp

	events, err := ExtractNamesRegistered(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	event := events[0]
	s.Require().True(event.Contract.Equal(s.contract))
	s.Require().Zero(event.TokenID.Cmp(simulated))
	s.Require().Equal(s.first.Label, event.Label)
	s.Require().True(event.Owner.Equal(s.from))
	s.Require().True(event.Subregistry.Equal(s.zero))
	s.Require().True(event.Resolver.Equal(s.zero))
	s.Require().Equal(s.first.Duration, event.Duration)
	s.Require().True(event.PaymentToken.Equal(s.paymentToken))
	s.Require().Equal(s.first.Referrer[:], event.Referrer.Bytes())
	s.Require().Zero(event.Base.Cmp(price.Base))
	s.Require().Zero(event.Premium.Cmp(price.Premium))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.from))
	s.Require().True(transfers[0].To.Equal(beneficiary))
	s.Require().Zero(transfers[0].Value.Cmp(price.Total()))
	after, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.paymentToken, s.from))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(before, after).Cmp(price.Total()))

	commitment, err := ComputeCommitment(s.first)
	s.Require().NoError(err)
	at, err := s.registrar.CommitmentAt(s.ctx, nil, NewCommitmentRequest(s.contract, [32]byte(commitment.Bytes())))
	s.Require().NoError(err)
	s.Require().Zero(at, "register deletes the commitment")
	available, err := s.registrar.IsAvailable(s.ctx, nil, NewLabelRequest(s.contract, s.first.Label))
	s.Require().NoError(err)
	s.Require().False(available)
	renewable, err := s.registrar.IsRenewable(s.ctx, nil, NewLabelRequest(s.contract, s.first.Label))
	s.Require().NoError(err)
	s.Require().True(renewable)
	grace, err := s.registrar.GetRemainingGracePeriod(s.ctx, nil, NewLabelRequest(s.contract, s.first.Label))
	s.Require().NoError(err)
	s.Require().Zero(grace)
	s.tokenID, s.expiry = event.TokenID, registeredAt+s.first.Duration

	s.T().Logf("ETHRegistrar Test12RegisterConsumesTheCommitmentAndPays Result")
	s.T().Logf("\t%s.eth registered as token %s in tx %s (block %d, gas %d), expiry %d", s.first.Label, event.TokenID, receipt.TxHash, receipt.BlockNumber, receipt.GasUsed, s.expiry)
	s.T().Logf("\tpaid %s (base %s, premium %s) to %s", price.Total(), price.Base, price.Premium, beneficiary)
}

func (s *ETHRegistrarSuite) Test13SecondCommitmentForATakenNameIsNotAvailable() {
	s.Require().NotNil(s.tokenID, "Test12 must register first")

	_, takenErr := s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterRequest(s.contract, s.second, s.paymentToken))
	s.Require().ErrorIs(takenErr, ErrNameNotAvailable)
	_, err := s.registrar.GetRegisterPrice(s.ctx, nil, NewPriceRequest(s.contract, s.first.Label, s.minDuration, s.paymentToken))
	s.Require().ErrorIs(err, ErrNameNotAvailable)
	_, err = s.registrar.CallRegister(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRegisterRequest(s.contract, s.first, s.paymentToken))
	s.Require().ErrorIs(err, ErrCommitmentTooOld, "the consumed commitment is gone")

	s.T().Logf("ETHRegistrar Test13SecondCommitmentForATakenNameIsNotAvailable Result")
	s.T().Logf("\tsecond commitment for %s: %v", s.second.Label, takenErr)
	s.T().Logf("\tconsumed first commitment: %v", err)
}

func (s *ETHRegistrarSuite) Test14RenewExtendsTheExpiry() {
	s.Require().NotNil(s.tokenID, "Test12 must register first")
	rd := NewRenewData(s.first.Label, 86400, [32]byte(core.Keccak256([]byte("renew")).Bytes()))
	price, err := s.registrar.GetRenewPrice(s.ctx, nil, NewPriceRequest(s.contract, rd.Label, rd.Duration, s.paymentToken))
	s.Require().NoError(err)
	s.Require().Positive(price.Sign())
	signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.paymentToken, s.contract, price))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	signed, err = s.registrar.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewRequest(s.contract, rd, s.paymentToken))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renew reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesRenewed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.contract))
	s.Require().Zero(events[0].TokenID.Cmp(s.tokenID))
	s.Require().Equal(rd.Label, events[0].Label)
	s.Require().Equal(rd.Duration, events[0].Duration)
	s.Require().Equal(s.expiry+rd.Duration, events[0].NewExpiry)
	s.Require().True(events[0].PaymentToken.Equal(s.paymentToken))
	s.Require().Equal(rd.Referrer[:], events[0].Referrer.Bytes())
	s.Require().Zero(events[0].Amount.Cmp(price))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().Zero(transfers[0].Value.Cmp(price))
	s.expiry = events[0].NewExpiry

	s.T().Logf("ETHRegistrar Test14RenewExtendsTheExpiry Result")
	s.T().Logf("\t%s renewed by %d s for %s in tx %s; expiry now %d", rd.Label, rd.Duration, price, receipt.TxHash, s.expiry)
}

func (s *ETHRegistrarSuite) Test15RenewBatchPaysOnceForEveryEntry() {
	s.Require().NotNil(s.tokenID, "Test12 must register first")
	rds := []RenewData{*NewRenewData(s.first.Label, 3600, [32]byte{}), *NewRenewData(s.first.Label, 7200, [32]byte{0x01})}
	total := big.NewInt(0)
	for _, rd := range rds {
		price, err := s.registrar.GetRenewPrice(s.ctx, nil, NewPriceRequest(s.contract, rd.Label, rd.Duration, s.paymentToken))
		s.Require().NoError(err)
		total.Add(total, price)
	}
	signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.paymentToken, s.contract, total))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	signed, err = s.registrar.RenewBatch(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewBatchRequest(s.contract, rds, s.paymentToken))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renewBatch reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNamesRenewed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 2)
	s.Require().Equal(s.expiry+3600, events[0].NewExpiry)
	s.Require().Equal(s.expiry+3600+7200, events[1].NewExpiry)
	s.Require().Equal(rds[1].Referrer[:], events[1].Referrer.Bytes())
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1, "renewBatch pulls the summed price in one transfer")
	s.Require().Zero(transfers[0].Value.Cmp(new(big.Int).Add(events[0].Amount, events[1].Amount)))
	s.expiry = events[1].NewExpiry

	s.T().Logf("ETHRegistrar Test15RenewBatchPaysOnceForEveryEntry Result")
	s.T().Logf("\ttwo renewals of %s in tx %s paid %s in one transfer; expiry now %d", s.first.Label, receipt.TxHash, transfers[0].Value, s.expiry)
}

func (s *ETHRegistrarSuite) Test16RenewFailuresMapToSentinels() {
	signed, err := s.registrar.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewRequest(s.contract, NewRenewData(s.first.Label, 0, [32]byte{}), s.paymentToken))
	s.Require().ErrorIs(err, ErrDurationTooShort)
	s.Require().Nil(signed)
	zero := err

	signed, err = s.registrar.Renew(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewRequest(s.contract, NewRenewData(s.third.Label, 86400, [32]byte{}), s.paymentToken))
	s.Require().ErrorIs(err, ErrNameNotRenewable)
	s.Require().Nil(signed)
	unregistered := err

	signed, err = s.registrar.RenewBatch(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRenewBatchRequest(s.contract, []RenewData{*NewRenewData(s.first.Label, 86400, [32]byte{})}, s.paymentToken))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	s.Require().Nil(signed)

	s.T().Logf("ETHRegistrar Test16RenewFailuresMapToSentinels Result")
	s.T().Logf("\tzero duration: %v", zero)
	s.T().Logf("\tunregistered: %v", unregistered)
	s.T().Logf("\tno allowance: %v", err)
}
