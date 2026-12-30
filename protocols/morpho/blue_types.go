package morpho

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// MarketParams identifies a Morpho Blue market; Lltv is in WAD, and Irm may be the zero address for a market without interest.
type MarketParams struct {
	LoanToken       *types.Address
	CollateralToken *types.Address
	Oracle          *types.Address
	Irm             *types.Address
	Lltv            *big.Int
}

func NewMarketParams(loanToken, collateralToken, oracle, irm *types.Address, lltv *big.Int) *MarketParams {
	return &MarketParams{
		LoanToken:       loanToken,
		CollateralToken: collateralToken,
		Oracle:          oracle,
		Irm:             irm,
		Lltv:            lltv,
	}
}

func (p *MarketParams) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: market params is nil", bind.ErrInvalidRequest)
	}

	if p.LoanToken == nil || p.CollateralToken == nil || p.Oracle == nil || p.Irm == nil {
		return fmt.Errorf("%w: market params has a nil address", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Lltv, 256) {
		return fmt.Errorf("%w: lltv %v is nil or not a uint256", bind.ErrInvalidRequest, p.Lltv)
	}

	return nil
}

// ID returns the market id, keccak256(abi.encode(p)), as MarketParamsLib.id computes it.
func (p *MarketParams) ID() (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: marketParamsID: %w", err)
	}

	encoded, err := abi.Pack(abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.Address, abi.Uint256), p.LoanToken, p.CollateralToken, p.Oracle, p.Irm, p.Lltv)
	if err != nil {
		return nil, fmt.Errorf("morpho: marketParamsID: %w", err)
	}

	return core.Keccak256(encoded), nil
}

// Value returns p as the positional tuple Value the codec takes.
func (p *MarketParams) Value() ([]any, error) {
	if p == nil {
		return nil, errors.New("market params is nil")
	}
	return []any{p.LoanToken, p.CollateralToken, p.Oracle, p.Irm, p.Lltv}, nil
}

// Market is a Morpho Blue market's state; every field is a uint128, LastUpdate a timestamp and Fee in WAD.
type Market struct {
	TotalSupplyAssets *big.Int
	TotalSupplyShares *big.Int
	TotalBorrowAssets *big.Int
	TotalBorrowShares *big.Int
	LastUpdate        *big.Int
	Fee               *big.Int
}

func NewMarket(totalSupplyAssets, totalSupplyShares, totalBorrowAssets, totalBorrowShares, lastUpdate, fee *big.Int) *Market {
	return &Market{
		TotalSupplyAssets: totalSupplyAssets,
		TotalSupplyShares: totalSupplyShares,
		TotalBorrowAssets: totalBorrowAssets,
		TotalBorrowShares: totalBorrowShares,
		LastUpdate:        lastUpdate,
		Fee:               fee,
	}
}

func (m *Market) Validate() error {
	if m == nil {
		return fmt.Errorf("%w: market is nil", bind.ErrInvalidRequest)
	}

	for _, v := range []*big.Int{m.TotalSupplyAssets, m.TotalSupplyShares, m.TotalBorrowAssets, m.TotalBorrowShares, m.LastUpdate, m.Fee} {
		if !ops.IsUint(v, 128) {
			return fmt.Errorf("%w: market field %v is nil or not a uint128", bind.ErrInvalidRequest, v)
		}
	}

	return nil
}

// Accrue returns m with interest accrued to timestamp at borrowRate per second (the IRM's borrowRateView on m), as MorphoBalancesLib.expectedMarketBalances does; m is unchanged.
func (m *Market) Accrue(borrowRate *big.Int, timestamp uint64) (*Market, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: accrue: %w", err)
	}
	if !ops.IsUint(borrowRate, 256) {
		return nil, fmt.Errorf("morpho: accrue: %w: borrow rate %v is nil or not a uint256", bind.ErrInvalidRequest, borrowRate)
	}
	now := ops.BigFromUint(timestamp)
	if now.Cmp(m.LastUpdate) < 0 {
		return nil, fmt.Errorf("morpho: accrue: %w: timestamp %d is before the last update %s", ErrMathReverts, timestamp, m.LastUpdate)
	}

	out := NewMarket(new(big.Int).Set(m.TotalSupplyAssets), new(big.Int).Set(m.TotalSupplyShares), new(big.Int).Set(m.TotalBorrowAssets), new(big.Int).Set(m.TotalBorrowShares), now, new(big.Int).Set(m.Fee))
	elapsed := new(big.Int).Sub(now, m.LastUpdate)
	if elapsed.Sign() == 0 || m.TotalBorrowAssets.Sign() == 0 || borrowRate.Sign() == 0 {
		return out, nil
	}

	growth, err := WTaylorCompounded(borrowRate, elapsed.Uint64())
	if err != nil {
		return nil, fmt.Errorf("morpho: accrue: %w", err)
	}
	interest, ok := ops.MulDivUint256(m.TotalBorrowAssets, growth, wad, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: accrue: %w", ErrMathReverts)
	}
	if interest.Cmp(maxUint128) > 0 {
		return nil, fmt.Errorf("morpho: accrue: %w: interest %s exceeds uint128", ErrMathReverts, interest)
	}
	out.TotalBorrowAssets.Add(out.TotalBorrowAssets, interest)
	out.TotalSupplyAssets.Add(out.TotalSupplyAssets, interest)

	if m.Fee.Sign() != 0 {
		feeAmount, ok := ops.MulDivUint256(interest, m.Fee, wad, ops.RoundDown)
		if !ok {
			return nil, fmt.Errorf("morpho: accrue: %w", ErrMathReverts)
		}
		feeShares, err := ToSharesDown(feeAmount, new(big.Int).Sub(out.TotalSupplyAssets, feeAmount), out.TotalSupplyShares)
		if err != nil {
			return nil, fmt.Errorf("morpho: accrue: %w", err)
		}
		if feeShares.Cmp(maxUint128) > 0 {
			return nil, fmt.Errorf("morpho: accrue: %w: fee shares %s exceed uint128", ErrMathReverts, feeShares)
		}
		out.TotalSupplyShares.Add(out.TotalSupplyShares, feeShares)
	}

	if out.TotalBorrowAssets.Cmp(maxUint128) > 0 || out.TotalSupplyAssets.Cmp(maxUint128) > 0 || out.TotalSupplyShares.Cmp(maxUint128) > 0 {
		return nil, fmt.Errorf("morpho: accrue: %w: a market total exceeds uint128", ErrMathReverts)
	}

	return out, nil
}

// SupplyAssets returns the assets p's supply shares are worth in m, rounded down as MorphoBalancesLib.expectedSupplyAssets does.
func (m *Market) SupplyAssets(p *Position) (*big.Int, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: supplyAssets: %w", err)
	}
	if p == nil {
		return nil, fmt.Errorf("morpho: supplyAssets: %w: position is nil", bind.ErrInvalidRequest)
	}
	return ToAssetsDown(p.SupplyShares, m.TotalSupplyAssets, m.TotalSupplyShares)
}

// BorrowAssets returns the assets p owes in m, rounded up as Morpho Blue does for repayment and health.
func (m *Market) BorrowAssets(p *Position) (*big.Int, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: borrowAssets: %w", err)
	}
	if p == nil {
		return nil, fmt.Errorf("morpho: borrowAssets: %w: position is nil", bind.ErrInvalidRequest)
	}
	return ToAssetsUp(p.BorrowShares, m.TotalBorrowAssets, m.TotalBorrowShares)
}

// Position is an account's position in one market: supply shares, borrow shares and collateral assets.
type Position struct {
	SupplyShares *big.Int
	BorrowShares *big.Int
	Collateral   *big.Int
}

func NewPosition(supplyShares, borrowShares, collateral *big.Int) *Position {
	return &Position{
		SupplyShares: supplyShares,
		BorrowShares: borrowShares,
		Collateral:   collateral,
	}
}

// AssetsShares is the (assets, shares) pair supply, withdraw, borrow and repay return.
type AssetsShares struct {
	Assets *big.Int
	Shares *big.Int
}

func NewAssetsShares(assets, shares *big.Int) *AssetsShares {
	return &AssetsShares{
		Assets: assets,
		Shares: shares,
	}
}

// authorizationTypes is the EIP-712 schema of Morpho Blue's Authorization.
var authorizationTypes = eip712.NewTypes("Authorization",
	eip712.NewField("authorizer", "address"),
	eip712.NewField("authorized", "address"),
	eip712.NewField("isAuthorized", "bool"),
	eip712.NewField("nonce", "uint256"),
	eip712.NewField("deadline", "uint256"),
)

// Authorization lets Authorized manage Authorizer's positions once signed and sent through setAuthorizationWithSig; Nonce must be nonce(Authorizer).
type Authorization struct {
	Authorizer   *types.Address
	Authorized   *types.Address
	IsAuthorized bool
	Nonce        *big.Int
	Deadline     *big.Int
}

func NewAuthorization(authorizer, authorized *types.Address, isAuthorized bool, nonce, deadline *big.Int) *Authorization {
	return &Authorization{
		Authorizer:   authorizer,
		Authorized:   authorized,
		IsAuthorized: isAuthorized,
		Nonce:        nonce,
		Deadline:     deadline,
	}
}

func (a *Authorization) Validate() error {
	if a == nil {
		return fmt.Errorf("%w: authorization is nil", bind.ErrInvalidRequest)
	}

	if a.Authorizer == nil || a.Authorizer.IsZero() {
		return fmt.Errorf("%w: authorizer is nil or the zero address", bind.ErrInvalidRequest)
	}

	if a.Authorized == nil {
		return fmt.Errorf("%w: authorized is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(a.Nonce, 256) {
		return fmt.Errorf("%w: nonce %v is nil or not a uint256", bind.ErrInvalidRequest, a.Nonce)
	}

	if !ops.IsUint(a.Deadline, 256) {
		return fmt.Errorf("%w: deadline %v is nil or not a uint256", bind.ErrInvalidRequest, a.Deadline)
	}

	return nil
}

// Hash returns the EIP-712 digest of a under Morpho Blue's domain, which has only chainId and verifyingContract (blue).
func (a *Authorization) Hash(chainID *big.Int, blue *types.Address) (*types.Hash, error) {
	if err := a.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: authorizationHash: %w", err)
	}

	if chainID == nil || blue == nil {
		return nil, fmt.Errorf("morpho: authorizationHash: %w: chain id or blue is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		"authorizer":   a.Authorizer,
		"authorized":   a.Authorized,
		"isAuthorized": a.IsAuthorized,
		"nonce":        a.Nonce,
		"deadline":     a.Deadline,
	}

	h, err := eip712.Hash(eip712.NewDomain("", "", chainID, blue, nil), "Authorization", authorizationTypes, message)
	if err != nil {
		return nil, fmt.Errorf("morpho: authorizationHash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over a's digest, which setAuthorizationWithSig recovers with ecrecover, so the signer must be Authorizer.
func (a *Authorization) Sign(chainID *big.Int, blue *types.Address, signer core.Signer) (*types.Signature, error) {
	digest, err := a.Hash(chainID, blue)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("morpho: authorizationSign: %w", core.ErrSignerUnset)
	}

	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("morpho: authorizationSign: %w", err)
	}

	return sig, nil
}

// BlueRequest is the input of the getters without arguments on Contract, Morpho Blue (or for GetOraclePrice a market oracle).
type BlueRequest struct {
	Contract *types.Address
}

func NewBlueRequest(contract *types.Address) *BlueRequest {
	return &BlueRequest{
		Contract: contract,
	}
}

func (r *BlueRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueIDRequest is the input of the getters keyed by market ID on Contract, Morpho Blue (or for GetRateAtTarget the AdaptiveCurveIrm).
type BlueIDRequest struct {
	Contract *types.Address
	ID       *types.Hash
}

func NewBlueIDRequest(contract *types.Address, id *types.Hash) *BlueIDRequest {
	return &BlueIDRequest{
		Contract: contract,
		ID:       id,
	}
}

func (r *BlueIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BluePositionRequest is position(id, user)'s input on Contract.
type BluePositionRequest struct {
	Contract *types.Address
	ID       *types.Hash
	User     *types.Address
}

func NewBluePositionRequest(contract *types.Address, id *types.Hash, user *types.Address) *BluePositionRequest {
	return &BluePositionRequest{
		Contract: contract,
		ID:       id,
		User:     user,
	}
}

func (r *BluePositionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueAccountRequest is the input of nonce(account) and isIrmEnabled(account) on Contract.
type BlueAccountRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewBlueAccountRequest(contract, account *types.Address) *BlueAccountRequest {
	return &BlueAccountRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *BlueAccountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueLltvRequest is isLltvEnabled(lltv)'s input on Contract.
type BlueLltvRequest struct {
	Contract *types.Address
	Lltv     *big.Int
}

func NewBlueLltvRequest(contract *types.Address, lltv *big.Int) *BlueLltvRequest {
	return &BlueLltvRequest{
		Contract: contract,
		Lltv:     lltv,
	}
}

func (r *BlueLltvRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Lltv, 256) {
		return fmt.Errorf("%w: lltv %v is nil or not a uint256", bind.ErrInvalidRequest, r.Lltv)
	}

	return nil
}

// BlueIsAuthorizedRequest is isAuthorized(authorizer, authorized)'s input on Contract.
type BlueIsAuthorizedRequest struct {
	Contract   *types.Address
	Authorizer *types.Address
	Authorized *types.Address
}

func NewBlueIsAuthorizedRequest(contract, authorizer, authorized *types.Address) *BlueIsAuthorizedRequest {
	return &BlueIsAuthorizedRequest{
		Contract:   contract,
		Authorizer: authorizer,
		Authorized: authorized,
	}
}

func (r *BlueIsAuthorizedRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Authorizer == nil || r.Authorized == nil {
		return fmt.Errorf("%w: authorizer or authorized is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueMarketRequest is the input of GetExpectedMarket and accrueInterest(marketParams) on Contract.
type BlueMarketRequest struct {
	Contract *types.Address
	Params   *MarketParams
}

func NewBlueMarketRequest(contract *types.Address, params *MarketParams) *BlueMarketRequest {
	return &BlueMarketRequest{
		Contract: contract,
		Params:   params,
	}
}

func (r *BlueMarketRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return r.Params.Validate()
}

// BlueBorrowRateRequest is borrowRateView(marketParams, market)'s input on Contract, the market's IRM.
type BlueBorrowRateRequest struct {
	Contract *types.Address
	Params   *MarketParams
	Market   *Market
}

func NewBlueBorrowRateRequest(contract *types.Address, params *MarketParams, market *Market) *BlueBorrowRateRequest {
	return &BlueBorrowRateRequest{
		Contract: contract,
		Params:   params,
		Market:   market,
	}
}

func (r *BlueBorrowRateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	return r.Market.Validate()
}

// BlueSupplyRequest is the input of supply and repay on Contract: give Assets or Shares and leave the other zero; repaying all debt takes Shares = the position's borrow shares.
type BlueSupplyRequest struct {
	Contract *types.Address
	Params   *MarketParams
	Assets   *big.Int
	Shares   *big.Int
	OnBehalf *types.Address
}

func NewBlueSupplyRequest(contract *types.Address, params *MarketParams, assets, shares *big.Int, onBehalf *types.Address) *BlueSupplyRequest {
	return &BlueSupplyRequest{
		Contract: contract,
		Params:   params,
		Assets:   assets,
		Shares:   shares,
		OnBehalf: onBehalf,
	}
}

func (r *BlueSupplyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.Assets, 256) || !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: assets %v or shares %v is nil or not a uint256", bind.ErrInvalidRequest, r.Assets, r.Shares)
	}

	if (r.Assets.Sign() == 0) == (r.Shares.Sign() == 0) {
		return fmt.Errorf("%w: exactly one of assets %s and shares %s must be zero", bind.ErrInvalidRequest, r.Assets, r.Shares)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueWithdrawRequest is the input of withdraw and borrow on Contract: give Assets or Shares and leave the other zero; the sender must be OnBehalf or authorized by it.
type BlueWithdrawRequest struct {
	Contract *types.Address
	Params   *MarketParams
	Assets   *big.Int
	Shares   *big.Int
	OnBehalf *types.Address
	Receiver *types.Address
}

func NewBlueWithdrawRequest(contract *types.Address, params *MarketParams, assets, shares *big.Int, onBehalf, receiver *types.Address) *BlueWithdrawRequest {
	return &BlueWithdrawRequest{
		Contract: contract,
		Params:   params,
		Assets:   assets,
		Shares:   shares,
		OnBehalf: onBehalf,
		Receiver: receiver,
	}
}

func (r *BlueWithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.Assets, 256) || !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: assets %v or shares %v is nil or not a uint256", bind.ErrInvalidRequest, r.Assets, r.Shares)
	}

	if (r.Assets.Sign() == 0) == (r.Shares.Sign() == 0) {
		return fmt.Errorf("%w: exactly one of assets %s and shares %s must be zero", bind.ErrInvalidRequest, r.Assets, r.Shares)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil || r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueSupplyCollateralRequest is supplyCollateral's input on Contract.
type BlueSupplyCollateralRequest struct {
	Contract *types.Address
	Params   *MarketParams
	Assets   *big.Int
	OnBehalf *types.Address
}

func NewBlueSupplyCollateralRequest(contract *types.Address, params *MarketParams, assets *big.Int, onBehalf *types.Address) *BlueSupplyCollateralRequest {
	return &BlueSupplyCollateralRequest{
		Contract: contract,
		Params:   params,
		Assets:   assets,
		OnBehalf: onBehalf,
	}
}

func (r *BlueSupplyCollateralRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.Assets, 256) || r.Assets.Sign() == 0 {
		return fmt.Errorf("%w: assets %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.Assets)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueWithdrawCollateralRequest is withdrawCollateral's input on Contract; the sender must be OnBehalf or authorized by it.
type BlueWithdrawCollateralRequest struct {
	Contract *types.Address
	Params   *MarketParams
	Assets   *big.Int
	OnBehalf *types.Address
	Receiver *types.Address
}

func NewBlueWithdrawCollateralRequest(contract *types.Address, params *MarketParams, assets *big.Int, onBehalf, receiver *types.Address) *BlueWithdrawCollateralRequest {
	return &BlueWithdrawCollateralRequest{
		Contract: contract,
		Params:   params,
		Assets:   assets,
		OnBehalf: onBehalf,
		Receiver: receiver,
	}
}

func (r *BlueWithdrawCollateralRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if !ops.IsUint(r.Assets, 256) || r.Assets.Sign() == 0 {
		return fmt.Errorf("%w: assets %v is nil, zero or not a uint256", bind.ErrInvalidRequest, r.Assets)
	}

	if r.OnBehalf == nil || r.OnBehalf.IsZero() {
		return fmt.Errorf("%w: onBehalf is nil or the zero address", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil || r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is nil or the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueSetAuthorizationRequest is setAuthorization(authorized, newIsAuthorized)'s input on Contract.
type BlueSetAuthorizationRequest struct {
	Contract        *types.Address
	Authorized      *types.Address
	NewIsAuthorized bool
}

func NewBlueSetAuthorizationRequest(contract, authorized *types.Address, newIsAuthorized bool) *BlueSetAuthorizationRequest {
	return &BlueSetAuthorizationRequest{
		Contract:        contract,
		Authorized:      authorized,
		NewIsAuthorized: newIsAuthorized,
	}
}

func (r *BlueSetAuthorizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Authorized == nil {
		return fmt.Errorf("%w: authorized is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueSetAuthorizationWithSigRequest is setAuthorizationWithSig(authorization, signature)'s input on Contract, which anyone may send.
type BlueSetAuthorizationWithSigRequest struct {
	Contract      *types.Address
	Authorization *Authorization
	Signature     *types.Signature
}

func NewBlueSetAuthorizationWithSigRequest(contract *types.Address, authorization *Authorization, sig *types.Signature) *BlueSetAuthorizationWithSigRequest {
	return &BlueSetAuthorizationWithSigRequest{
		Contract:      contract,
		Authorization: authorization,
		Signature:     sig,
	}
}

func (r *BlueSetAuthorizationWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Authorization.Validate(); err != nil {
		return err
	}

	if r.Signature == nil || r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// BlueMarketEvent is a Supply, Withdraw, Borrow, Repay, SupplyCollateral or WithdrawCollateral log; Receiver is nil for supply and repay, Shares nil for collateral.
type BlueMarketEvent struct {
	Contract *types.Address
	ID       *types.Hash
	Caller   *types.Address
	OnBehalf *types.Address
	Receiver *types.Address
	Assets   *big.Int
	Shares   *big.Int
}

func NewBlueMarketEvent(contract *types.Address, id *types.Hash, caller, onBehalf, receiver *types.Address, assets, shares *big.Int) *BlueMarketEvent {
	return &BlueMarketEvent{
		Contract: contract,
		ID:       id,
		Caller:   caller,
		OnBehalf: onBehalf,
		Receiver: receiver,
		Assets:   assets,
		Shares:   shares,
	}
}

// BlueLiquidateEvent is a Liquidate log, where bad debt is socialized to suppliers.
type BlueLiquidateEvent struct {
	Contract      *types.Address
	ID            *types.Hash
	Caller        *types.Address
	Borrower      *types.Address
	RepaidAssets  *big.Int
	RepaidShares  *big.Int
	SeizedAssets  *big.Int
	BadDebtAssets *big.Int
	BadDebtShares *big.Int
}

func NewBlueLiquidateEvent(contract *types.Address, id *types.Hash, caller, borrower *types.Address, repaidAssets, repaidShares, seizedAssets, badDebtAssets, badDebtShares *big.Int) *BlueLiquidateEvent {
	return &BlueLiquidateEvent{
		Contract:      contract,
		ID:            id,
		Caller:        caller,
		Borrower:      borrower,
		RepaidAssets:  repaidAssets,
		RepaidShares:  repaidShares,
		SeizedAssets:  seizedAssets,
		BadDebtAssets: badDebtAssets,
		BadDebtShares: badDebtShares,
	}
}

// BlueSetAuthorizationEvent is a SetAuthorization log.
type BlueSetAuthorizationEvent struct {
	Contract     *types.Address
	Caller       *types.Address
	Authorizer   *types.Address
	Authorized   *types.Address
	IsAuthorized bool
}

func NewBlueSetAuthorizationEvent(contract, caller, authorizer, authorized *types.Address, isAuthorized bool) *BlueSetAuthorizationEvent {
	return &BlueSetAuthorizationEvent{
		Contract:     contract,
		Caller:       caller,
		Authorizer:   authorizer,
		Authorized:   authorized,
		IsAuthorized: isAuthorized,
	}
}

// BlueAccrueInterestEvent is a Morpho Blue AccrueInterest log.
type BlueAccrueInterestEvent struct {
	Contract       *types.Address
	ID             *types.Hash
	PrevBorrowRate *big.Int
	Interest       *big.Int
	FeeShares      *big.Int
}

func NewBlueAccrueInterestEvent(contract *types.Address, id *types.Hash, prevBorrowRate, interest, feeShares *big.Int) *BlueAccrueInterestEvent {
	return &BlueAccrueInterestEvent{
		Contract:       contract,
		ID:             id,
		PrevBorrowRate: prevBorrowRate,
		Interest:       interest,
		FeeShares:      feeShares,
	}
}
