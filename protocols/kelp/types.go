package kelp

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// DepositPoolRequest targets an LRTDepositPool call that takes no arguments.
type DepositPoolRequest struct {
	Contract *types.Address
}

func NewDepositPoolRequest(contract *types.Address) *DepositPoolRequest {
	return &DepositPoolRequest{
		Contract: contract,
	}
}

func (r *DepositPoolRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawalManagerRequest targets an LRTWithdrawalManager call that takes no arguments.
type WithdrawalManagerRequest struct {
	Contract *types.Address
}

func NewWithdrawalManagerRequest(contract *types.Address) *WithdrawalManagerRequest {
	return &WithdrawalManagerRequest{
		Contract: contract,
	}
}

func (r *WithdrawalManagerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// OracleRequest targets an LRTOracle view that takes no arguments.
type OracleRequest struct {
	Contract *types.Address
}

func NewOracleRequest(contract *types.Address) *OracleRequest {
	return &OracleRequest{
		Contract: contract,
	}
}

func (r *OracleRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ConfigRequest targets an LRTConfig view that takes no arguments.
type ConfigRequest struct {
	Contract *types.Address
}

func NewConfigRequest(contract *types.Address) *ConfigRequest {
	return &ConfigRequest{
		Contract: contract,
	}
}

func (r *ConfigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RSETHRequest targets an rsETH view that takes no arguments.
type RSETHRequest struct {
	Contract *types.Address
}

func NewRSETHRequest(contract *types.Address) *RSETHRequest {
	return &RSETHRequest{
		Contract: contract,
	}
}

func (r *RSETHRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// AssetRequest targets a view keyed by an Asset, with the ETH placeholder 0xEeee…EEeE for native ETH.
type AssetRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewAssetRequest(contract *types.Address, asset *types.Address) *AssetRequest {
	return &AssetRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *AssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// AssetAmountRequest quotes Amount of Asset: rsETH minted for a deposit, or Asset paid for Amount rsETH.
type AssetAmountRequest struct {
	Contract *types.Address
	Asset    *types.Address
	Amount   *big.Int
}

func NewAssetAmountRequest(contract *types.Address, asset *types.Address, amount *big.Int) *AssetAmountRequest {
	return &AssetAmountRequest{
		Contract: contract,
		Asset:    asset,
		Amount:   amount,
	}
}

func (r *AssetAmountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UserAssetRequest targets the User's withdrawal queue for Asset.
type UserAssetRequest struct {
	Contract *types.Address
	Asset    *types.Address
	User     *types.Address
}

func NewUserAssetRequest(contract *types.Address, asset, user *types.Address) *UserAssetRequest {
	return &UserAssetRequest{
		Contract: contract,
		Asset:    asset,
		User:     user,
	}
}

func (r *UserAssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// UserWithdrawalIndexRequest reads the User's Index-th open withdrawal of Asset, counted from the oldest.
type UserWithdrawalIndexRequest struct {
	Contract *types.Address
	Asset    *types.Address
	User     *types.Address
	Index    *big.Int
}

func NewUserWithdrawalIndexRequest(contract *types.Address, asset, user *types.Address, index *big.Int) *UserWithdrawalIndexRequest {
	return &UserWithdrawalIndexRequest{
		Contract: contract,
		Asset:    asset,
		User:     user,
		Index:    index,
	}
}

func (r *UserWithdrawalIndexRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestIDRequest reads a withdrawal by its RequestID, keccak256(asset, nonce) as RequestID computes.
type RequestIDRequest struct {
	Contract  *types.Address
	RequestID *types.Hash
}

func NewRequestIDRequest(contract *types.Address, requestID *types.Hash) *RequestIDRequest {
	return &RequestIDRequest{
		Contract:  contract,
		RequestID: requestID,
	}
}

func (r *RequestIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestID is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ContractKeyRequest looks up the address LRTConfig registers under Key, a keccak256 of a name such as "LRT_ORACLE".
type ContractKeyRequest struct {
	Contract *types.Address
	Key      *types.Hash
}

func NewContractKeyRequest(contract *types.Address, key *types.Hash) *ContractKeyRequest {
	return &ContractKeyRequest{
		Contract: contract,
		Key:      key,
	}
}

func (r *ContractKeyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Key == nil {
		return fmt.Errorf("%w: key is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UserRequest targets an rsETH view keyed by a User.
type UserRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewUserRequest(contract *types.Address, user *types.Address) *UserRequest {
	return &UserRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *UserRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositETHRequest deposits Amount ETH wei sent as msg.value, reverting below MinRSETHAmountExpected rsETH, tagged with ReferralID.
type DepositETHRequest struct {
	Contract               *types.Address
	Amount                 *big.Int
	MinRSETHAmountExpected *big.Int
	ReferralID             string
}

func NewDepositETHRequest(contract *types.Address, amount, minRSETHAmountExpected *big.Int, referralID string) *DepositETHRequest {
	return &DepositETHRequest{
		Contract:               contract,
		Amount:                 amount,
		MinRSETHAmountExpected: minRSETHAmountExpected,
		ReferralID:             referralID,
	}
}

func (r *DepositETHRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.MinRSETHAmountExpected == nil {
		return fmt.Errorf("%w: minRSETHAmountExpected is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MinRSETHAmountExpected, 256) {
		return fmt.Errorf("%w: minRSETHAmountExpected is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositAssetRequest deposits Amount of the LST Asset, pulled with transferFrom, reverting below MinRSETHAmountExpected rsETH.
type DepositAssetRequest struct {
	Contract               *types.Address
	Asset                  *types.Address
	Amount                 *big.Int
	MinRSETHAmountExpected *big.Int
	ReferralID             string
}

func NewDepositAssetRequest(contract *types.Address, asset *types.Address, amount, minRSETHAmountExpected *big.Int, referralID string) *DepositAssetRequest {
	return &DepositAssetRequest{
		Contract:               contract,
		Asset:                  asset,
		Amount:                 amount,
		MinRSETHAmountExpected: minRSETHAmountExpected,
		ReferralID:             referralID,
	}
}

func (r *DepositAssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.MinRSETHAmountExpected == nil {
		return fmt.Errorf("%w: minRSETHAmountExpected is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MinRSETHAmountExpected, 256) {
		return fmt.Errorf("%w: minRSETHAmountExpected is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawRequest redeems RSETHAmount rsETH for Asset, through the queue or instantly, tagged with ReferralID.
type WithdrawRequest struct {
	Contract    *types.Address
	Asset       *types.Address
	RSETHAmount *big.Int
	ReferralID  string
}

func NewWithdrawRequest(contract *types.Address, asset *types.Address, rsETHAmount *big.Int, referralID string) *WithdrawRequest {
	return &WithdrawRequest{
		Contract:    contract,
		Asset:       asset,
		RSETHAmount: rsETHAmount,
		ReferralID:  referralID,
	}
}

func (r *WithdrawRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	if r.RSETHAmount == nil {
		return fmt.Errorf("%w: rsETHAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RSETHAmount, 256) {
		return fmt.Errorf("%w: rsETHAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// CompleteWithdrawalRequest claims the sender's oldest withdrawal of Asset once the queue has unlocked it.
type CompleteWithdrawalRequest struct {
	Contract   *types.Address
	Asset      *types.Address
	ReferralID string
}

func NewCompleteWithdrawalRequest(contract *types.Address, asset *types.Address, referralID string) *CompleteWithdrawalRequest {
	return &CompleteWithdrawalRequest{
		Contract:   contract,
		Asset:      asset,
		ReferralID: referralID,
	}
}

func (r *CompleteWithdrawalRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.Asset.IsZero() {
		return fmt.Errorf("%w: asset is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// DistributionData is where a deposited asset sits: the pool, node delegators, EigenLayer, its unstaking queue, the converter and the unstaking vault.
type DistributionData struct {
	InDepositPool           *big.Int
	InNodeDelegators        *big.Int
	StakedInEigenLayer      *big.Int
	UnstakingFromEigenLayer *big.Int
	InConverter             *big.Int
	InUnstakingVault        *big.Int
}

func NewDistributionData(inDepositPool, inNodeDelegators, stakedInEigenLayer, unstakingFromEigenLayer, inConverter, inUnstakingVault *big.Int) *DistributionData {
	return &DistributionData{
		InDepositPool:           inDepositPool,
		InNodeDelegators:        inNodeDelegators,
		StakedInEigenLayer:      stakedInEigenLayer,
		UnstakingFromEigenLayer: unstakingFromEigenLayer,
		InConverter:             inConverter,
		InUnstakingVault:        inUnstakingVault,
	}
}

// NonceRange is a user's withdrawal queue for an asset, holding Begin through End - 1 as positions, not nonces.
type NonceRange struct {
	Begin *big.Int
	End   *big.Int
}

func NewNonceRange(begin, end *big.Int) *NonceRange {
	return &NonceRange{
		Begin: begin,
		End:   end,
	}
}

// UserWithdrawal is a user's open withdrawal: RSETHAmount locked for ExpectedAssetAmount, queued at WithdrawalStartBlock under UserNonce.
type UserWithdrawal struct {
	RSETHAmount          *big.Int
	ExpectedAssetAmount  *big.Int
	WithdrawalStartBlock *big.Int
	UserNonce            *big.Int
}

func NewUserWithdrawal(rsETHAmount, expectedAssetAmount, withdrawalStartBlock, userNonce *big.Int) *UserWithdrawal {
	return &UserWithdrawal{
		RSETHAmount:          rsETHAmount,
		ExpectedAssetAmount:  expectedAssetAmount,
		WithdrawalStartBlock: withdrawalStartBlock,
		UserNonce:            userNonce,
	}
}

// Withdrawal is withdrawalRequests' record: RSETHUnstaked for ExpectedAssetAmount from WithdrawalStartBlock, all zero once claimed.
type Withdrawal struct {
	RSETHUnstaked        *big.Int
	ExpectedAssetAmount  *big.Int
	WithdrawalStartBlock *big.Int
}

func NewWithdrawal(rsETHUnstaked, expectedAssetAmount, withdrawalStartBlock *big.Int) *Withdrawal {
	return &Withdrawal{
		RSETHUnstaked:        rsETHUnstaked,
		ExpectedAssetAmount:  expectedAssetAmount,
		WithdrawalStartBlock: withdrawalStartBlock,
	}
}
