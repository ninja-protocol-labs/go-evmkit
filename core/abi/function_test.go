package abi

import (
	"math/big"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestFunctionSignature(t *testing.T) {
	fn := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	require.Equal(t, "transfer(address,uint256)", fn.Signature())
}

func TestFunctionSignatureNoArgs(t *testing.T) {
	fn := NewFunction("totalSupply", NewTypes(), NewTypes(Uint256))
	require.Equal(t, "totalSupply()", fn.Signature())
}

func TestFunctionSelectorTransfer(t *testing.T) {
	fn := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	require.Equal(t, Selector{0xa9, 0x05, 0x9c, 0xbb}, fn.Selector())
}

func TestFunctionSelectorApprove(t *testing.T) {
	fn := NewFunction("approve", NewTypes(Address, Uint256), NewTypes(Bool))
	require.Equal(t, Selector{0x09, 0x5e, 0xa7, 0xb3}, fn.Selector())
}

func TestFunctionSelectorBalanceOf(t *testing.T) {
	fn := NewFunction("balanceOf", NewTypes(Address), NewTypes(Uint256))
	require.Equal(t, Selector{0x70, 0xa0, 0x82, 0x31}, fn.Selector())
}

func TestFunctionSelectorTotalSupply(t *testing.T) {
	fn := NewFunction("totalSupply", NewTypes(), NewTypes(Uint256))
	require.Equal(t, Selector{0x18, 0x16, 0x0d, 0xdd}, fn.Selector())
}

func TestFunctionEncodeCall(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	fn := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	got, err := fn.EncodeCall(addr, amount)
	require.NoError(t, err)

	sel := fn.Selector()
	require.Equal(t, sel[:], got[:4])

	wantArgs, err := Pack(fn.Inputs(), addr, amount)
	require.NoError(t, err)
	require.Equal(t, wantArgs, got[4:])
}

func TestFunctionEncodeCallArgCountMismatch(t *testing.T) {
	fn := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	_, err := fn.EncodeCall()
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestFunctionEncodeCallNoArgs(t *testing.T) {
	fn := NewFunction("totalSupply", NewTypes(), NewTypes(Uint256))
	got, err := fn.EncodeCall()
	require.NoError(t, err)
	sel := fn.Selector()
	require.Equal(t, sel[:], got)
}

func TestFunctionAccessorsReturnCopies(t *testing.T) {
	fn := NewFunction("transfer", NewTypes(Address, Tuple(Uint256, Slice(Address))), NewTypes(Bool))
	sel := fn.Selector()
	require.Equal(t, "transfer", fn.Name())

	in := fn.Inputs()
	in[0] = Uint8
	in[1].Components[1].Elem.Kind = KindBool
	out := fn.Outputs()
	out[0] = Uint256

	require.Equal(t, "transfer(address,(uint256,address[]))", fn.Signature())
	require.Equal(t, sel, fn.Selector())
	require.Equal(t, NewTypes(Address, Tuple(Uint256, Slice(Address))), fn.Inputs())
	require.Equal(t, NewTypes(Bool), fn.Outputs())

	data, err := fn.EncodeCall(types.ZeroAddress(), []any{big.NewInt(1), []*types.Address{types.ZeroAddress()}})
	require.NoError(t, err)
	require.Equal(t, sel[:], data[:4])
}

func TestFunctionDecodeReturn(t *testing.T) {
	fn := NewFunction("balanceOf", NewTypes(Address), NewTypes(Uint256))

	returnData, err := Pack(fn.Outputs(), big.NewInt(42))
	require.NoError(t, err)

	got, err := fn.DecodeReturn(returnData)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Zero(t, big.NewInt(42).Cmp(got[0].(*big.Int)))
}

func TestFunctionDecodeReturnMultipleOutputs(t *testing.T) {
	fn := NewFunction("getReserves", NewTypes(), NewTypes(Uint256, Uint256))

	returnData, err := Pack(fn.Outputs(), big.NewInt(100), big.NewInt(200))
	require.NoError(t, err)

	got, err := fn.DecodeReturn(returnData)
	require.NoError(t, err)
	require.Zero(t, big.NewInt(100).Cmp(got[0].(*big.Int)))
	require.Zero(t, big.NewInt(200).Cmp(got[1].(*big.Int)))
}

func TestFunctionDecodeReturnNoOutputs(t *testing.T) {
	fn := NewFunction("doSomething", NewTypes(), NewTypes())
	got, err := fn.DecodeReturn(nil)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestFunctionDecodeReturnError(t *testing.T) {
	fn := NewFunction("balanceOf", NewTypes(Address), NewTypes(Uint256))
	_, err := fn.DecodeReturn(make([]byte, 16))
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestFunctionEncodeCallDecodeReturnFullRoundTrip(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	transfer := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	calldata, err := transfer.EncodeCall(addr, amount)
	require.NoError(t, err)
	require.Equal(t, []byte{0xa9, 0x05, 0x9c, 0xbb}, calldata[:4])

	decodedArgs, err := transfer.DecodeCall(calldata)
	require.NoError(t, err)
	require.Equal(t, addr, decodedArgs[0])
	require.Zero(t, amount.Cmp(decodedArgs[1].(*big.Int)))

	returnData, err := transfer.EncodeReturn(true)
	require.NoError(t, err)
	decodedReturn, err := transfer.DecodeReturn(returnData)
	require.NoError(t, err)
	require.Equal(t, true, decodedReturn[0])
}

func TestFunctionEncodeReturnMatchesPack(t *testing.T) {
	fn := NewFunction("balanceOf", NewTypes(Address), NewTypes(Uint256))

	got, err := fn.EncodeReturn(big.NewInt(42))
	require.NoError(t, err)

	want, err := Pack(fn.Outputs(), big.NewInt(42))
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestFunctionEncodeReturnDecodeReturnRoundTrip(t *testing.T) {
	fn := NewFunction("getReserves", NewTypes(), NewTypes(Uint256, Uint256))

	data, err := fn.EncodeReturn(big.NewInt(100), big.NewInt(200))
	require.NoError(t, err)

	got, err := fn.DecodeReturn(data)
	require.NoError(t, err)
	require.Zero(t, big.NewInt(100).Cmp(got[0].(*big.Int)))
	require.Zero(t, big.NewInt(200).Cmp(got[1].(*big.Int)))
}

func TestFunctionEncodeReturnArgCountMismatch(t *testing.T) {
	fn := NewFunction("balanceOf", NewTypes(Address), NewTypes(Uint256))
	_, err := fn.EncodeReturn()
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestFunctionEncodeReturnNoOutputs(t *testing.T) {
	fn := NewFunction("doSomething", NewTypes(), NewTypes())
	got, err := fn.EncodeReturn()
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestFunctionDecodeCallWrongSelectorRejected(t *testing.T) {
	transfer := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	approve := NewFunction("approve", NewTypes(Address, Uint256), NewTypes(Bool))

	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	calldata, err := approve.EncodeCall(addr, big.NewInt(1))
	require.NoError(t, err)

	_, err = transfer.DecodeCall(calldata)
	require.ErrorIs(t, err, ErrSelectorMismatch)
}

func TestFunctionDecodeCallTooShortRejected(t *testing.T) {
	fn := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	_, err := fn.DecodeCall([]byte{0x01, 0x02})
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestFunctionDecodeCallNoArgs(t *testing.T) {
	fn := NewFunction("totalSupply", NewTypes(), NewTypes(Uint256))
	calldata, err := fn.EncodeCall()
	require.NoError(t, err)

	got, err := fn.DecodeCall(calldata)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestFunctionSelectorConcurrent(t *testing.T) {
	fn := NewFunction("transfer", NewTypes(Address, Uint256), NewTypes(Bool))
	want := Selector{0xa9, 0x05, 0x9c, 0xbb}

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			require.Equal(t, want, fn.Selector())
		})
	}
	wg.Wait()
}

func TestNewFunctionCopiesTypes(t *testing.T) {
	inputs := NewTypes(Address, Tuple(Uint256, Slice(Address)))
	outputs := NewTypes(Bool)
	fn := NewFunction("f", inputs, outputs)
	sel := fn.Selector()

	inputs[0] = Uint8
	inputs[1].Components[1].Elem.Kind = KindBool
	outputs[0] = Uint256
	require.Equal(t, "f(address,(uint256,address[]))", fn.Signature())
	require.Equal(t, sel, fn.Selector())
	require.Equal(t, sel, NewFunction("f", NewTypes(Address, Tuple(Uint256, Slice(Address))), nil).Selector())
	require.Equal(t, Bool, fn.Outputs()[0])

	data, err := fn.EncodeCall(types.ZeroAddress(), []any{big.NewInt(1), []*types.Address{types.ZeroAddress()}})
	require.NoError(t, err)
	require.Equal(t, sel[:], data[:4])
}
