package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestSupplyRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	amount := big.NewInt(1_000)

	r := NewSupplyRequest(pool, weth, amount, user, 7)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, weth, r.Asset)
	require.Equal(t, amount, r.Amount)
	require.Equal(t, user, r.OnBehalfOf)
	require.Equal(t, uint16(7), r.ReferralCode)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *SupplyRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewSupplyRequest(nil, weth, amount, user, 7), "invalid request: contract is nil"},
		{"zero contract", NewSupplyRequest(types.ZeroAddress(), weth, amount, user, 7), "invalid request: contract is the zero address"},
		{"nil asset", NewSupplyRequest(pool, nil, amount, user, 7), "invalid request: asset is nil"},
		{"zero asset", NewSupplyRequest(pool, types.ZeroAddress(), amount, user, 7), "invalid request: asset is the zero address"},
		{"nil amount", NewSupplyRequest(pool, weth, nil, user, 7), "invalid request: amount is nil"},
		{"negative amount", NewSupplyRequest(pool, weth, big.NewInt(-1), user, 7), "invalid request: amount is negative"},
		{"amount above uint256", NewSupplyRequest(pool, weth, new(big.Int).Lsh(big.NewInt(1), 256), user, 7), "invalid request: amount exceeds uint256"},
		{"nil onBehalfOf", NewSupplyRequest(pool, weth, amount, nil, 7), "invalid request: onBehalfOf is nil"},
		{"zero onBehalfOf", NewSupplyRequest(pool, weth, amount, types.ZeroAddress(), 7), "invalid request: onBehalfOf is the zero address"},
		{"max amount", NewSupplyRequest(pool, weth, MaxAmount(), user, 7), ""},
		{"zero amount", NewSupplyRequest(pool, weth, big.NewInt(0), user, 7), "invalid request: invalid amount: amount is zero"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestWithdrawRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	amount := big.NewInt(1_000)

	r := NewWithdrawRequest(pool, weth, amount, user)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, weth, r.Asset)
	require.Equal(t, amount, r.Amount)
	require.Equal(t, user, r.To)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *WithdrawRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewWithdrawRequest(nil, weth, amount, user), "invalid request: contract is nil"},
		{"zero contract", NewWithdrawRequest(types.ZeroAddress(), weth, amount, user), "invalid request: contract is the zero address"},
		{"nil asset", NewWithdrawRequest(pool, nil, amount, user), "invalid request: asset is nil"},
		{"zero asset", NewWithdrawRequest(pool, types.ZeroAddress(), amount, user), "invalid request: asset is the zero address"},
		{"nil amount", NewWithdrawRequest(pool, weth, nil, user), "invalid request: amount is nil"},
		{"negative amount", NewWithdrawRequest(pool, weth, big.NewInt(-1), user), "invalid request: amount is negative"},
		{"amount above uint256", NewWithdrawRequest(pool, weth, new(big.Int).Lsh(big.NewInt(1), 256), user), "invalid request: amount exceeds uint256"},
		{"nil to", NewWithdrawRequest(pool, weth, amount, nil), "invalid request: to is nil"},
		{"zero to", NewWithdrawRequest(pool, weth, amount, types.ZeroAddress()), "invalid request: to is the zero address"},
		{"max amount", NewWithdrawRequest(pool, weth, MaxAmount(), user), ""},
		{"zero amount", NewWithdrawRequest(pool, weth, big.NewInt(0), user), "invalid request: invalid amount: amount is zero"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestBorrowRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	amount := big.NewInt(1_000)

	r := NewBorrowRequest(pool, weth, amount, InterestRateModeVariable, 7, user)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, weth, r.Asset)
	require.Equal(t, amount, r.Amount)
	require.Equal(t, InterestRateModeVariable, r.InterestRateMode)
	require.Equal(t, uint16(7), r.ReferralCode)
	require.Equal(t, user, r.OnBehalfOf)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *BorrowRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewBorrowRequest(nil, weth, amount, InterestRateModeVariable, 7, user), "invalid request: contract is nil"},
		{"zero contract", NewBorrowRequest(types.ZeroAddress(), weth, amount, InterestRateModeVariable, 7, user), "invalid request: contract is the zero address"},
		{"nil asset", NewBorrowRequest(pool, nil, amount, InterestRateModeVariable, 7, user), "invalid request: asset is nil"},
		{"zero asset", NewBorrowRequest(pool, types.ZeroAddress(), amount, InterestRateModeVariable, 7, user), "invalid request: asset is the zero address"},
		{"nil amount", NewBorrowRequest(pool, weth, nil, InterestRateModeVariable, 7, user), "invalid request: amount is nil"},
		{"negative amount", NewBorrowRequest(pool, weth, big.NewInt(-1), InterestRateModeVariable, 7, user), "invalid request: amount is negative"},
		{"amount above uint256", NewBorrowRequest(pool, weth, new(big.Int).Lsh(big.NewInt(1), 256), InterestRateModeVariable, 7, user), "invalid request: amount exceeds uint256"},
		{"nil onBehalfOf", NewBorrowRequest(pool, weth, amount, InterestRateModeVariable, 7, nil), "invalid request: onBehalfOf is nil"},
		{"zero onBehalfOf", NewBorrowRequest(pool, weth, amount, InterestRateModeVariable, 7, types.ZeroAddress()), "invalid request: onBehalfOf is the zero address"},
		{"max amount", NewBorrowRequest(pool, weth, MaxAmount(), InterestRateModeVariable, 7, user), ""},
		{"zero amount", NewBorrowRequest(pool, weth, big.NewInt(0), InterestRateModeVariable, 7, user), "invalid request: invalid amount: amount is zero"},
		{"none mode", NewBorrowRequest(pool, weth, amount, InterestRateModeNone, 7, user), "invalid request: invalid interest rate mode selected: interestRateMode 0, only variable (2) is accepted"},
		{"stable mode", NewBorrowRequest(pool, weth, amount, InterestRateModeStable, 7, user), "invalid request: invalid interest rate mode selected: interestRateMode 1, only variable (2) is accepted"},
		{"mode 255", NewBorrowRequest(pool, weth, amount, InterestRateMode(255), 7, user), "invalid request: invalid interest rate mode selected: interestRateMode 255, only variable (2) is accepted"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestRepayRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	amount := big.NewInt(1_000)

	r := NewRepayRequest(pool, weth, amount, InterestRateModeVariable, user)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, weth, r.Asset)
	require.Equal(t, amount, r.Amount)
	require.Equal(t, InterestRateModeVariable, r.InterestRateMode)
	require.Equal(t, user, r.OnBehalfOf)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *RepayRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewRepayRequest(nil, weth, amount, InterestRateModeVariable, user), "invalid request: contract is nil"},
		{"zero contract", NewRepayRequest(types.ZeroAddress(), weth, amount, InterestRateModeVariable, user), "invalid request: contract is the zero address"},
		{"nil asset", NewRepayRequest(pool, nil, amount, InterestRateModeVariable, user), "invalid request: asset is nil"},
		{"zero asset", NewRepayRequest(pool, types.ZeroAddress(), amount, InterestRateModeVariable, user), "invalid request: asset is the zero address"},
		{"nil amount", NewRepayRequest(pool, weth, nil, InterestRateModeVariable, user), "invalid request: amount is nil"},
		{"negative amount", NewRepayRequest(pool, weth, big.NewInt(-1), InterestRateModeVariable, user), "invalid request: amount is negative"},
		{"amount above uint256", NewRepayRequest(pool, weth, new(big.Int).Lsh(big.NewInt(1), 256), InterestRateModeVariable, user), "invalid request: amount exceeds uint256"},
		{"nil onBehalfOf", NewRepayRequest(pool, weth, amount, InterestRateModeVariable, nil), "invalid request: onBehalfOf is nil"},
		{"zero onBehalfOf", NewRepayRequest(pool, weth, amount, InterestRateModeVariable, types.ZeroAddress()), "invalid request: onBehalfOf is the zero address"},
		{"max amount", NewRepayRequest(pool, weth, MaxAmount(), InterestRateModeVariable, user), ""},
		{"zero amount", NewRepayRequest(pool, weth, big.NewInt(0), InterestRateModeVariable, user), "invalid request: invalid amount: amount is zero"},
		{"none mode", NewRepayRequest(pool, weth, amount, InterestRateModeNone, user), "invalid request: invalid interest rate mode selected: interestRateMode 0, only variable (2) is accepted"},
		{"stable mode", NewRepayRequest(pool, weth, amount, InterestRateModeStable, user), "invalid request: invalid interest rate mode selected: interestRateMode 1, only variable (2) is accepted"},
		{"mode 255", NewRepayRequest(pool, weth, amount, InterestRateMode(255), user), "invalid request: invalid interest rate mode selected: interestRateMode 255, only variable (2) is accepted"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestSetUserUseReserveAsCollateralRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	r := NewSetUserUseReserveAsCollateralRequest(pool, weth, true)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, weth, r.Asset)
	require.Equal(t, true, r.UseAsCollateral)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *SetUserUseReserveAsCollateralRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewSetUserUseReserveAsCollateralRequest(nil, weth, true), "invalid request: contract is nil"},
		{"zero contract", NewSetUserUseReserveAsCollateralRequest(types.ZeroAddress(), weth, true), "invalid request: contract is the zero address"},
		{"nil asset", NewSetUserUseReserveAsCollateralRequest(pool, nil, true), "invalid request: asset is nil"},
		{"zero asset", NewSetUserUseReserveAsCollateralRequest(pool, types.ZeroAddress(), true), "invalid request: asset is the zero address"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestGetUserAccountDataRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	r := NewGetUserAccountDataRequest(pool, user)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, user, r.User)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *GetUserAccountDataRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewGetUserAccountDataRequest(nil, user), "invalid request: contract is nil"},
		{"nil user", NewGetUserAccountDataRequest(pool, nil), "invalid request: user is nil"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestGetReserveDataRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	r := NewGetReserveDataRequest(pool, weth)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, weth, r.Asset)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *GetReserveDataRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewGetReserveDataRequest(nil, weth), "invalid request: contract is nil"},
		{"nil asset", NewGetReserveDataRequest(pool, nil), "invalid request: asset is nil"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestGetReservesListRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")

	r := NewGetReservesListRequest(pool)
	require.Equal(t, pool, r.Contract)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *GetReservesListRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewGetReservesListRequest(nil), "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestGetReserveAddressByIDRequest(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")

	r := NewGetReserveAddressByIDRequest(pool, 3)
	require.Equal(t, pool, r.Contract)
	require.Equal(t, uint16(3), r.ID)
	require.NoError(t, r.Validate())

	for _, tc := range []struct {
		name string
		req  *GetReserveAddressByIDRequest
		want string
	}{
		{"nil request", nil, "invalid request: request is nil"},
		{"nil contract", NewGetReserveAddressByIDRequest(nil, 3), "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.EqualError(t, err, tc.want, tc.name)
	}
}

func TestNewUserAccountData(t *testing.T) {
	d := NewUserAccountData(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6))
	require.Equal(t, "1 2 3 4 5 6", d.TotalCollateralBase.String()+" "+d.TotalDebtBase.String()+" "+d.AvailableBorrowsBase.String()+" "+d.CurrentLiquidationThreshold.String()+" "+d.LTV.String()+" "+d.HealthFactor.String())
}

func TestNewReserveDataLegacy(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x73a5bB60b0B0fc35710DDc0ea9c407031E31Bdbb")
	stable := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	variable := types.MustNewAddressFromHex("0x562abf6562d6A2b165aDa02b5946bc3E7b4dD653")
	strategy := types.MustNewAddressFromHex("0x705F7D9Ed0Ac3724eC974DaF6A099bA59d254b92")

	d := NewReserveDataLegacy(big.NewInt(1), big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6), 7, 8, aToken, stable, variable, strategy, big.NewInt(9), big.NewInt(10), big.NewInt(11))
	require.Equal(t, "1 2 3 4 5 6", d.Configuration.String()+" "+d.LiquidityIndex.String()+" "+d.CurrentLiquidityRate.String()+" "+d.VariableBorrowIndex.String()+" "+d.CurrentVariableBorrowRate.String()+" "+d.CurrentStableBorrowRate.String())
	require.Equal(t, uint64(7), d.LastUpdateTimestamp)
	require.Equal(t, uint16(8), d.ID)
	require.Equal(t, aToken, d.ATokenAddress)
	require.Equal(t, stable, d.StableDebtTokenAddress)
	require.Equal(t, variable, d.VariableDebtTokenAddress)
	require.Equal(t, strategy, d.InterestRateStrategyAddress)
	require.Equal(t, "9 10 11", d.AccruedToTreasury.String()+" "+d.Unbacked.String()+" "+d.IsolationModeTotalDebt.String())
}

func TestInterestRateModeValues(t *testing.T) {
	require.Equal(t, InterestRateMode(0), InterestRateModeNone)
	require.Equal(t, InterestRateMode(1), InterestRateModeStable)
	require.Equal(t, InterestRateMode(2), InterestRateModeVariable)
}
