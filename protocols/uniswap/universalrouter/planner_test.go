package universalrouter

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/permit2"
	v3 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v3"
	v4 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v4"
)

func TestPlanEncodeBuildsCommandsAndInputs(t *testing.T) {
	path, err := v3.EncodePath([]types.Address{*testTokenA, *testTokenB}, []*big.Int{big.NewInt(3000)})
	require.NoError(t, err)

	wrap := NewWrapETHInput(AddressThis(), ContractBalance())
	swap := NewV3SwapExactInInput(MsgSender(), ContractBalance(), big.NewInt(1), path, false, nil)
	check := NewBalanceCheckERC20Input(testTokenC, testTokenB, big.NewInt(1))
	sweep := NewSweepInput(types.ZeroAddress(), MsgSender(), big.NewInt(0))

	plan := NewPlanner().Append(wrap).Append(swap).AppendAllowRevert(check).Append(sweep)
	require.Len(t, plan.Steps, 4)

	commands, inputs, err := plan.Encode()
	require.NoError(t, err)
	require.Equal(t, []byte{0x0b, 0x00, 0x8e, 0x04}, commands)
	require.Len(t, inputs, 4)

	for i, in := range []Input{wrap, swap, check, sweep} {
		want, err := in.Encode()
		require.NoError(t, err)
		require.Equal(t, want, inputs[i])
	}

	decoded, err := DecodePlanner(commands, inputs)
	require.NoError(t, err)
	require.Len(t, decoded.Steps, 4)
	for i, s := range decoded.Steps {
		require.Equal(t, plan.Steps[i].Input.Command(), s.Input.Command())
		require.Equal(t, plan.Steps[i].AllowRevert, s.AllowRevert)
	}

	againCommands, againInputs, err := decoded.Encode()
	require.NoError(t, err)
	require.Equal(t, commands, againCommands)
	require.Equal(t, inputs, againInputs)
}

func TestPlanNestedSubPlansRoundTrip(t *testing.T) {
	inner := NewPlanner().Append(NewUnwrapWETHInput(MsgSender(), big.NewInt(0))).Append(NewTransferInput(testTokenA, testTokenB, big.NewInt(3)))
	middle := NewPlanner().AppendAllowRevert(NewExecuteSubPlanInput(inner)).Append(NewPayPortionInput(testTokenA, testTokenC, big.NewInt(25)))
	outer := NewPlanner().Append(NewWrapETHInput(AddressThis(), big.NewInt(1))).AppendAllowRevert(NewExecuteSubPlanInput(middle))

	commands, inputs, err := outer.Encode()
	require.NoError(t, err)
	require.Equal(t, []byte{0x0b, 0xa1}, commands)

	decoded, err := DecodePlanner(commands, inputs)
	require.NoError(t, err)
	require.Len(t, decoded.Steps, 2)
	require.True(t, decoded.Steps[1].AllowRevert)

	sub, ok := decoded.Steps[1].Input.(*ExecuteSubPlanInput)
	require.True(t, ok)
	require.Len(t, sub.Plan.Steps, 2)
	require.True(t, sub.Plan.Steps[0].AllowRevert)
	require.Equal(t, CommandPayPortion, sub.Plan.Steps[1].Input.Command())

	innerDecoded, ok := sub.Plan.Steps[0].Input.(*ExecuteSubPlanInput)
	require.True(t, ok)
	require.Len(t, innerDecoded.Plan.Steps, 2)
	require.Equal(t, CommandUnwrapWETH, innerDecoded.Plan.Steps[0].Input.Command())
	require.False(t, innerDecoded.Plan.Steps[0].AllowRevert)
	transfer, ok := innerDecoded.Plan.Steps[1].Input.(*TransferInput)
	require.True(t, ok)
	require.False(t, innerDecoded.Plan.Steps[1].AllowRevert)
	require.True(t, transfer.Recipient.Equal(testTokenB))
	require.Zero(t, big.NewInt(3).Cmp(transfer.Value))

	againCommands, againInputs, err := decoded.Encode()
	require.NoError(t, err)
	require.Equal(t, commands, againCommands)
	require.Equal(t, inputs, againInputs)
}

func TestPlanValidateReportsStepIndexAndCommand(t *testing.T) {
	for _, tc := range []struct {
		name string
		plan *Planner
		want string
	}{
		{"nil", nil, "invalid request: plan is nil"},
		{"empty", NewPlanner(), "invalid request: plan has no steps"},
		{"zero step", &Planner{Steps: []Step{{}}}, "invalid request: steps[0] input is nil"},
		{"nil input", &Planner{Steps: []Step{*NewStep(NewSweepInput(testTokenA, testTokenB, big.NewInt(1)), false), *NewStep(nil, true)}}, "invalid request: steps[1] input is nil"},
		{"invalid input", NewPlanner().Append(NewWrapETHInput(testTokenA, big.NewInt(1))).Append(NewTransferInput(testTokenA, nil, big.NewInt(1))), "steps[1] TRANSFER: invalid request: recipient is nil"},
		{"invalid nested", NewPlanner().Append(NewExecuteSubPlanInput(NewPlanner().Append(&PayPortionInput{Token: testTokenA, Recipient: testTokenB, Bips: big.NewInt(10_001)}))), "steps[0] EXECUTE_SUB_PLAN: plan: steps[0] PAY_PORTION: invalid request: bips 10001 exceeds 10000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.plan.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)

			commands, inputs, err := tc.plan.Encode()
			require.Nil(t, commands)
			require.Nil(t, inputs)
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "universalrouter: encodePlan: "+tc.want)
		})
	}
}

func TestDecodePlanRejectsBadShapes(t *testing.T) {
	wrap, err := NewWrapETHInput(testTokenA, big.NewInt(1)).Encode()
	require.NoError(t, err)

	_, err = DecodePlanner([]byte{0x0b, 0x0b}, [][]byte{wrap})
	require.EqualError(t, err, "universalrouter: decodePlan: 2 commands but 1 inputs")

	_, err = DecodePlanner([]byte{0x0b}, [][]byte{wrap, wrap})
	require.EqualError(t, err, "universalrouter: decodePlan: 1 commands but 2 inputs")

	_, err = DecodePlanner([]byte{0x0b, 0x8f}, [][]byte{wrap, wrap})
	require.ErrorIs(t, err, ErrUnknownCommand)
	require.ErrorContains(t, err, "universalrouter: decodePlan: steps[1]: universalrouter: decode 0x0f: ")

	_, err = DecodePlanner([]byte{0x04}, [][]byte{wrap})
	require.ErrorContains(t, err, "universalrouter: decodePlan: steps[0]: universalrouter: decode SWEEP: ")

	empty, err := DecodePlanner(nil, nil)
	require.NoError(t, err)
	require.Empty(t, empty.Steps)
	require.Error(t, empty.Validate())

	badSub, err := abi.Pack(subPlanTypes, []byte{0x0b}, []any{[]byte{0x01}})
	require.NoError(t, err)
	_, err = DecodePlanner([]byte{byte(CommandExecuteSubPlan)}, [][]byte{badSub})
	require.ErrorContains(t, err, "universalrouter: decode EXECUTE_SUB_PLAN: universalrouter: decodePlan: steps[0]: universalrouter: decode WRAP_ETH: ")

	mismatchedSub, err := abi.Pack(subPlanTypes, []byte{0x0b, 0x0b}, []any{wrap})
	require.NoError(t, err)
	_, err = DecodePlanner([]byte{byte(CommandExecuteSubPlan)}, [][]byte{mismatchedSub})
	require.ErrorContains(t, err, "2 commands but 1 inputs")
}

func TestPlanV4SwapUsesV4ActionEncoders(t *testing.T) {
	key := v4.NewPoolKey(types.ZeroAddress(), testTokenB, big.NewInt(3000), big.NewInt(60), types.ZeroAddress())
	swapData, err := v4.EncodeActionSwapExactInSingle(v4.NewExactInputSingleParams(key, true, big.NewInt(1_000), big.NewInt(990), big.NewInt(0), nil))
	require.NoError(t, err)
	settleData, err := v4.EncodeActionSettleAll(types.ZeroAddress(), big.NewInt(1_000))
	require.NoError(t, err)
	takeData, err := v4.EncodeActionTakeAll(testTokenB, big.NewInt(990))
	require.NoError(t, err)

	actions := []byte{v4.ActionSwapExactInSingle, v4.ActionSettleAll, v4.ActionTakeAll}
	params := [][]byte{swapData, settleData, takeData}

	commands, inputs, err := NewPlanner().Append(NewV4SwapInput(actions, params)).Encode()
	require.NoError(t, err)
	require.Equal(t, []byte{0x10}, commands)

	unlockData, err := v4.EncodeActions(actions, params)
	require.NoError(t, err)
	require.Equal(t, unlockData, inputs[0])

	decoded, err := DecodePlanner(commands, inputs)
	require.NoError(t, err)
	swap, ok := decoded.Steps[0].Input.(*V4SwapInput)
	require.True(t, ok)
	require.Equal(t, actions, swap.Actions)
	require.Equal(t, params, swap.Params)

	single, err := v4.DecodeActionSwapExactInSingle(swap.Params[0])
	require.NoError(t, err)
	require.True(t, single.PoolKey.Currency1.Equal(testTokenB))
	require.Zero(t, big.NewInt(990).Cmp(single.AmountOutMinimum))
}

func TestNewStepAndConstructorsSetFields(t *testing.T) {
	sweep := NewSweepInput(testTokenA, testTokenB, big.NewInt(1))
	step := NewStep(sweep, true)
	require.Same(t, sweep, step.Input)
	require.True(t, step.AllowRevert)

	plan := NewPlanner()
	require.Same(t, plan, plan.Append(sweep))
	require.Same(t, plan, plan.AppendAllowRevert(sweep))
	require.Len(t, plan.Steps, 2)
	require.False(t, plan.Steps[0].AllowRevert)
	require.True(t, plan.Steps[1].AllowRevert)

	signed := NewSignedRoute([32]byte{0x01}, [32]byte{0x02}, true, [32]byte{0x03}, []byte{0x04})
	require.Equal(t, &SignedRoute{Intent: [32]byte{0x01}, Data: [32]byte{0x02}, VerifySender: true, Nonce: [32]byte{0x03}, Signature: []byte{0x04}}, signed)

	call := NewExecuteCall(plan, big.NewInt(9), signed)
	require.Same(t, plan, call.Plan)
	require.Same(t, signed, call.Signed)
	require.Zero(t, big.NewInt(9).Cmp(call.Deadline))

	require.Equal(t, &V3SwapExactInInput{Recipient: testTokenA, AmountIn: big.NewInt(1), AmountOutMin: big.NewInt(2), Path: []byte{0x03}, PayerIsUser: true, MinHopPriceX36: []*big.Int{big.NewInt(4)}}, NewV3SwapExactInInput(testTokenA, big.NewInt(1), big.NewInt(2), []byte{0x03}, true, []*big.Int{big.NewInt(4)}))
	require.Equal(t, &V2SwapExactOutInput{Recipient: testTokenA, AmountOut: big.NewInt(1), AmountInMax: big.NewInt(2), Path: []types.Address{*testTokenB}, PayerIsUser: false}, NewV2SwapExactOutInput(testTokenA, big.NewInt(1), big.NewInt(2), []types.Address{*testTokenB}, false, nil))
	require.Equal(t, &PayPortionFullPrecisionInput{Token: testTokenA, Recipient: testTokenB, Portion: big.NewInt(5)}, NewPayPortionFullPrecisionInput(testTokenA, testTokenB, big.NewInt(5)))
	require.Equal(t, &V4SwapInput{Actions: []byte{0x06}, Params: [][]byte{{0x01}}}, NewV4SwapInput([]byte{0x06}, [][]byte{{0x01}}))
	require.Equal(t, &V3PositionManagerCallInput{Calldata: []byte{0x01}}, NewV3PositionManagerCallInput([]byte{0x01}))
	require.Equal(t, &AcrossV4DepositV3Input{Depositor: testTokenA, Recipient: testTokenB, InputToken: testTokenC, OutputToken: testTokenA, InputAmount: big.NewInt(1), OutputAmount: big.NewInt(2), DestinationChainID: big.NewInt(3), ExclusiveRelayer: testTokenB, QuoteTimestamp: 4, FillDeadline: 5, ExclusivityDeadline: 6, Message: []byte{0x07}, UseNative: true}, NewAcrossV4DepositV3Input(testTokenA, testTokenB, testTokenC, testTokenA, big.NewInt(1), big.NewInt(2), big.NewInt(3), testTokenB, 4, 5, 6, []byte{0x07}, true))
}

func TestRawCalldataInputsAreCopiedNotAliased(t *testing.T) {
	calldata := append([]byte{0x42, 0x96, 0x6c, 0x68}, make([]byte, 32)...)
	in := NewV3PositionManagerCallInput(calldata)

	encoded, err := in.Encode()
	require.NoError(t, err)
	encoded[4] = 0xff
	require.Equal(t, byte(0x00), calldata[4])

	decoded, err := DecodeV3PositionManagerCallInput(calldata)
	require.NoError(t, err)
	calldata[5] = 0xee
	require.Equal(t, byte(0x00), decoded.Calldata[5])
}

func TestPlanCalldataMatchesExecuteEncoders(t *testing.T) {
	plan := NewPlanner().
		Append(NewWrapETHInput(AddressThis(), big.NewInt(1))).
		Append(NewSweepInput(testTokenA, MsgSender(), big.NewInt(0)))
	commands, inputs, err := plan.Encode()
	require.NoError(t, err)

	withoutDeadline, err := plan.Calldata(nil)
	require.NoError(t, err)
	want, err := EncodeExecute(commands, inputs)
	require.NoError(t, err)
	require.Equal(t, want, withoutDeadline)
	decoded, err := DecodeExecuteCall(withoutDeadline)
	require.NoError(t, err)
	require.Nil(t, decoded.Deadline)
	require.Nil(t, decoded.Signed)
	gotCommands, gotInputs, err := decoded.Plan.Encode()
	require.NoError(t, err)
	require.Equal(t, commands, gotCommands)
	require.Equal(t, inputs, gotInputs)

	deadline := big.NewInt(1_900_000_000)
	withDeadline, err := plan.Calldata(deadline)
	require.NoError(t, err)
	want, err = EncodeExecuteWithDeadline(commands, inputs, deadline)
	require.NoError(t, err)
	require.Equal(t, want, withDeadline)
	decoded, err = DecodeExecuteCall(withDeadline)
	require.NoError(t, err)
	require.Zero(t, deadline.Cmp(decoded.Deadline))

	empty, err := NewPlanner().Calldata(deadline)
	require.Nil(t, empty)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "plan has no steps")

	var nilPlan *Planner
	nilCalldata, err := nilPlan.Calldata(nil)
	require.Nil(t, nilCalldata)
	require.ErrorContains(t, err, "plan is nil")
}

func TestPlanExecuteRequest(t *testing.T) {
	router := types.MustNewAddressFromHex("0x66a9893cC07D91D95644AEDD05D03f95e1dBA8Af")
	plan := NewPlanner().Append(NewWrapETHInput(AddressThis(), big.NewInt(1)))
	deadline := big.NewInt(1_900_000_000)
	native := big.NewInt(1)

	req := plan.ExecuteRequest(router, deadline, native)
	require.Same(t, router, req.Contract)
	require.Same(t, plan, req.Plan)
	require.Same(t, deadline, req.Deadline)
	require.Same(t, native, req.NativeAmount)
	require.NoError(t, req.Validate())

	req = plan.ExecuteRequest(router, nil, nil)
	require.Nil(t, req.Deadline)
	require.Nil(t, req.NativeAmount)
	require.NoError(t, req.Validate())
}

func TestNewV4SwapInputFromPlanner(t *testing.T) {
	key := v4.NewPoolKey(testTokenA, testTokenB, big.NewInt(3000), big.NewInt(60), types.ZeroAddress())
	swap := v4.NewExactInputSingleParams(key, true, big.NewInt(1000), big.NewInt(900), big.NewInt(0), []byte{})
	planner := v4.NewPlanner()
	require.NoError(t, planner.AppendSwapExactInSingle(swap))
	require.NoError(t, planner.AppendSettleAll(testTokenA, big.NewInt(1000)))
	require.NoError(t, planner.AppendTakeAll(testTokenB, big.NewInt(900)))

	input := NewV4SwapInputFromPlanner(planner)
	require.NoError(t, input.Validate())
	require.Equal(t, []byte{v4.ActionSwapExactInSingle, v4.ActionSettleAll, v4.ActionTakeAll}, input.Actions)

	swapParams, err := v4.EncodeActionSwapExactInSingle(swap)
	require.NoError(t, err)
	settleParams, err := v4.EncodeActionSettleAll(testTokenA, big.NewInt(1000))
	require.NoError(t, err)
	takeParams, err := v4.EncodeActionTakeAll(testTokenB, big.NewInt(900))
	require.NoError(t, err)
	manual := NewV4SwapInput(
		[]byte{v4.ActionSwapExactInSingle, v4.ActionSettleAll, v4.ActionTakeAll},
		[][]byte{swapParams, settleParams, takeParams},
	)
	got, err := input.Encode()
	require.NoError(t, err)
	want, err := manual.Encode()
	require.NoError(t, err)
	require.Equal(t, want, got)

	input.Actions[0] = v4.ActionSweep
	require.Equal(t, []byte{v4.ActionSwapExactInSingle, v4.ActionSettleAll, v4.ActionTakeAll}, planner.Actions())

	empty := NewV4SwapInputFromPlanner(v4.NewPlanner())
	err = empty.Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "actions is empty")
	_, _, err = NewPlanner().Append(NewWrapETHInput(AddressThis(), big.NewInt(1))).Append(empty).Encode()
	require.ErrorContains(t, err, "steps[1] V4_SWAP")
}

func TestPlannerPrependPutsStepsFirst(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	sweep := NewSweepInput(token, MsgSender(), big.NewInt(0))
	wrap := NewWrapETHInput(AddressThis(), big.NewInt(1))
	check := NewBalanceCheckERC20Input(token, token, big.NewInt(2))

	plan := NewPlanner().Append(sweep).Prepend(wrap).PrependAllowRevert(check)

	require.Len(t, plan.Steps, 3)
	require.Same(t, check, plan.Steps[0].Input)
	require.True(t, plan.Steps[0].AllowRevert)
	require.Same(t, wrap, plan.Steps[1].Input)
	require.False(t, plan.Steps[1].AllowRevert)
	require.Same(t, sweep, plan.Steps[2].Input)
	require.False(t, plan.Steps[2].AllowRevert)

	commands, _, err := plan.Encode()
	require.NoError(t, err)
	require.Equal(t, []byte{CommandBalanceCheckERC20.Byte(true), CommandWrapETH.Byte(false), CommandSweep.Byte(false)}, commands)
}

func TestPlannerAppendPlanner(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	wrap := NewWrapETHInput(AddressThis(), big.NewInt(1))
	sweep := NewSweepInput(token, MsgSender(), big.NewInt(0))
	other := NewPlanner().AppendAllowRevert(sweep)

	plan := NewPlanner().Append(wrap).AppendPlanner(other).AppendPlanner(nil)

	require.Len(t, plan.Steps, 2)
	require.Same(t, wrap, plan.Steps[0].Input)
	require.Same(t, sweep, plan.Steps[1].Input)
	require.True(t, plan.Steps[1].AllowRevert)
	other.Append(wrap)
	require.Len(t, plan.Steps, 2, "later appends to other do not reach plan")
}

func TestPlannerAppendSubPlan(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	sub := NewPlanner().Append(NewSweepInput(token, MsgSender(), big.NewInt(0)))

	plan := NewPlanner().Append(NewWrapETHInput(AddressThis(), big.NewInt(1))).AppendSubPlan(sub, true)

	require.Len(t, plan.Steps, 2)
	in, ok := plan.Steps[1].Input.(*ExecuteSubPlanInput)
	require.True(t, ok)
	require.Same(t, sub, in.Plan)
	require.True(t, plan.Steps[1].AllowRevert)

	commands, inputs, err := plan.Encode()
	require.NoError(t, err)
	decoded, err := DecodePlanner(commands, inputs)
	require.NoError(t, err)
	require.Equal(t, []Command{CommandWrapETH, CommandExecuteSubPlan, CommandSweep}, decoded.Commands())
	require.True(t, decoded.Steps[1].AllowRevert)

	_, _, err = NewPlanner().AppendSubPlan(nil, false).Encode()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestAllowRevertSubPlanFlagsOnlyTheSubPlanCommand(t *testing.T) {
	one := big.NewInt(1)
	sub := NewPlanner().Append(NewTransferInput(testTokenA, testTokenB, one)).Append(NewSweepInput(testTokenA, MsgSender(), big.NewInt(0)))
	plan := NewPlanner().Append(NewWrapETHInput(AddressThis(), one)).AppendSubPlan(sub, true).Append(NewPayPortionInput(testTokenA, testTokenC, one))

	commands, inputs, err := plan.Encode()
	require.NoError(t, err)
	require.Equal(t, []byte{CommandWrapETH.Byte(false), CommandExecuteSubPlan.Byte(true), CommandPayPortion.Byte(false)}, commands)
	require.Equal(t, byte(0xa1), commands[1])
	require.Len(t, inputs, 3)

	subCommands, subInputs, err := sub.Encode()
	require.NoError(t, err)
	require.Equal(t, []byte{CommandTransfer.Byte(false), CommandSweep.Byte(false)}, subCommands)
	nested, err := NewExecuteSubPlanInput(sub).Encode()
	require.NoError(t, err)
	require.Equal(t, nested, inputs[1])

	decoded, err := DecodePlanner(commands, inputs)
	require.NoError(t, err)
	require.False(t, decoded.Steps[0].AllowRevert)
	require.True(t, decoded.Steps[1].AllowRevert)
	require.False(t, decoded.Steps[2].AllowRevert)
	in, ok := decoded.Steps[1].Input.(*ExecuteSubPlanInput)
	require.True(t, ok)
	require.Equal(t, []Command{CommandTransfer, CommandSweep}, in.Plan.Commands())
	require.False(t, in.Plan.Steps[0].AllowRevert)
	require.False(t, in.Plan.Steps[1].AllowRevert)
	innerCommands, innerInputs, err := in.Plan.Encode()
	require.NoError(t, err)
	require.Equal(t, subCommands, innerCommands)
	require.Equal(t, subInputs, innerInputs)

	strict, _, err := NewPlanner().Append(NewWrapETHInput(AddressThis(), one)).AppendSubPlan(sub, false).Encode()
	require.NoError(t, err)
	require.Equal(t, byte(0x21), strict[1])
}

func TestPlannerRejectsASubPlanContainingItself(t *testing.T) {
	sweep := NewSweepInput(testTokenA, MsgSender(), big.NewInt(0))

	self := NewPlanner().Append(sweep)
	self.AppendSubPlan(self, true)
	err := self.Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "steps[1] EXECUTE_SUB_PLAN: invalid request: plan contains itself")
	_, _, err = self.Encode()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	a := NewPlanner().Append(sweep)
	b := NewPlanner().AppendSubPlan(a, false)
	c := NewPlanner().Append(sweep).AppendSubPlan(b, false)
	a.AppendSubPlan(c, false)
	err = NewPlanner().AppendSubPlan(a, false).Validate()
	require.EqualError(t, err, "steps[0] EXECUTE_SUB_PLAN: plan: steps[1] EXECUTE_SUB_PLAN: plan: steps[1] EXECUTE_SUB_PLAN: plan: steps[0] EXECUTE_SUB_PLAN: invalid request: plan contains itself")

	shared := NewPlanner().Append(sweep)
	nested := NewPlanner().AppendSubPlan(shared, false)
	plan := NewPlanner().AppendSubPlan(shared, true).AppendSubPlan(nested, false).AppendSubPlan(shared, false)
	commands, inputs, err := plan.Encode()
	require.NoError(t, err)
	decoded, err := DecodePlanner(commands, inputs)
	require.NoError(t, err)
	require.Equal(t, []Command{CommandExecuteSubPlan, CommandSweep, CommandExecuteSubPlan, CommandExecuteSubPlan, CommandSweep, CommandExecuteSubPlan, CommandSweep}, decoded.Commands())

	deep := NewPlanner().Append(sweep)
	for range 8 {
		deep = NewPlanner().AppendSubPlan(deep, false)
	}
	deepCommands, deepInputs, err := deep.Encode()
	require.NoError(t, err)
	decoded, err = DecodePlanner(deepCommands, deepInputs)
	require.NoError(t, err)
	againCommands, againInputs, err := decoded.Encode()
	require.NoError(t, err)
	require.Equal(t, deepCommands, againCommands)
	require.Equal(t, deepInputs, againInputs)
}

func TestPlannerCloneIsIndependent(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	wrap := NewWrapETHInput(AddressThis(), big.NewInt(1))
	sweep := NewSweepInput(token, MsgSender(), big.NewInt(0))
	sub := NewPlanner().Append(sweep)
	plan := NewPlanner().Append(wrap).AppendSubPlan(sub, false)

	clone := plan.Clone()
	clone.Append(NewTransferInput(token, MsgSender(), big.NewInt(3)))
	cloneSub := clone.Steps[1].Input.(*ExecuteSubPlanInput).Plan
	cloneSub.Append(NewUnwrapWETHInput(MsgSender(), big.NewInt(0)))

	require.Len(t, plan.Steps, 2)
	require.Len(t, sub.Steps, 1, "the original sub-plan keeps its steps")
	require.Len(t, clone.Steps, 3)
	require.Len(t, cloneSub.Steps, 2)
	require.NotSame(t, sub, cloneSub)
	require.Same(t, wrap, clone.Steps[0].Input, "inputs other than sub-plans are shared")
	require.Same(t, sweep, cloneSub.Steps[0].Input)

	planData, err := plan.Calldata(big.NewInt(1))
	require.NoError(t, err)
	freshClone, err := plan.Clone().Calldata(big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, planData, freshClone)

	var nilPlan *Planner
	require.Nil(t, nilPlan.Clone())
	require.Empty(t, NewPlanner().Clone().Steps)
}

func TestPlannerDeepCloneSharesNothing(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	amount := big.NewInt(7)
	minOut := big.NewInt(5)
	sub := NewPlanner().Append(NewSweepInput(token, MsgSender(), minOut))
	plan := NewPlanner().Append(NewWrapETHInput(AddressThis(), amount)).AppendSubPlan(sub, true).AppendAllowRevert(NewBalanceCheckERC20Input(MsgSender(), token, big.NewInt(1)))
	before, err := plan.Calldata(big.NewInt(1))
	require.NoError(t, err)

	shallow := plan.Clone()
	deep, err := plan.DeepClone()
	require.NoError(t, err)
	amount.SetInt64(11)
	minOut.SetInt64(9)

	deepData, err := deep.Calldata(big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, before, deepData)
	planData, err := plan.Calldata(big.NewInt(1))
	require.NoError(t, err)
	require.NotEqual(t, before, planData)
	shallowData, err := shallow.Calldata(big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, planData, shallowData)
	require.Equal(t, plan.Commands(), deep.Commands())
	require.True(t, deep.Steps[1].AllowRevert)
	require.True(t, deep.Steps[2].AllowRevert)

	_, err = NewPlanner().Append(NewWrapETHInput(nil, amount)).DeepClone()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "universalrouter: deepClone: ")
	var nilPlan *Planner
	clone, err := nilPlan.DeepClone()
	require.Nil(t, clone)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "universalrouter: deepClone: invalid request: plan is nil")
}

func TestPlannerLenCommandsHas(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	inner := NewPlanner().Append(NewUnwrapWETHInput(MsgSender(), big.NewInt(0)))
	sub := NewPlanner().Append(NewSweepInput(token, MsgSender(), big.NewInt(0))).AppendSubPlan(inner, false)
	plan := NewPlanner().Append(NewWrapETHInput(AddressThis(), big.NewInt(1))).AppendSubPlan(sub, true).Append(NewTransferInput(token, MsgSender(), big.NewInt(1)))

	require.Equal(t, 3, plan.Len())
	require.Equal(t, []Command{CommandWrapETH, CommandExecuteSubPlan, CommandSweep, CommandExecuteSubPlan, CommandUnwrapWETH, CommandTransfer}, plan.Commands())
	require.True(t, plan.Has(CommandUnwrapWETH), "commands two sub-plans deep are found")
	require.True(t, plan.Has(CommandExecuteSubPlan))
	require.False(t, plan.Has(CommandV4Swap))

	var nilPlan *Planner
	require.Zero(t, nilPlan.Len())
	require.Nil(t, nilPlan.Commands())
	require.False(t, nilPlan.Has(CommandSweep))
}

func TestPlanValidateRejectsUnsupportedAllowRevert(t *testing.T) {
	one := big.NewInt(1)
	sweep := NewSweepInput(types.ZeroAddress(), MsgSender(), big.NewInt(0))
	err := NewPlanner().AppendAllowRevert(sweep).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "invalid request: steps[0] SWEEP ignores allow-revert, so wrap it in AppendSubPlan(sub, true)")

	commands, inputs, err := NewPlanner().AppendAllowRevert(sweep).Encode()
	require.Nil(t, commands)
	require.Nil(t, inputs)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	err = NewPlanner().Append(NewWrapETHInput(AddressThis(), one)).AppendSubPlan(NewPlanner().AppendAllowRevert(NewTransferInput(testTokenA, testTokenB, one)), false).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "steps[1] EXECUTE_SUB_PLAN: plan: invalid request: steps[0] TRANSFER ignores allow-revert, so wrap it in AppendSubPlan(sub, true)")

	decrease, err := v3.EncodeDecreaseLiquidity(one, one, one, one, one)
	require.NoError(t, err)
	permit := NewPermit2PermitInput(permit2.NewPermitSingle(permit2.NewPermitDetails(testTokenA, one, one, one), testTokenB, one), []byte{0x01})
	key := v4.NewPoolKey(testTokenA, testTokenB, big.NewInt(3000), big.NewInt(60), types.ZeroAddress())
	supported := NewPlanner().
		AppendAllowRevert(permit).
		AppendAllowRevert(NewBalanceCheckERC20Input(testTokenC, testTokenB, one)).
		AppendAllowRevert(NewV3PositionManagerCallInput(decrease)).
		AppendAllowRevert(NewV4InitializePoolInput(key, one)).
		AppendSubPlan(NewPlanner().Append(sweep), true).
		Append(sweep)
	require.NoError(t, supported.Validate())

	data, err := sweep.Encode()
	require.NoError(t, err)
	decoded, err := DecodePlanner([]byte{0x84}, [][]byte{data})
	require.NoError(t, err)
	require.True(t, decoded.Steps[0].AllowRevert)
}

func TestV3PathDirectionForExactInAndExactOut(t *testing.T) {
	fees := []*big.Int{big.NewInt(500), big.NewInt(3000)}
	inPath, err := v3.EncodePath([]types.Address{*testTokenA, *testTokenB, *testTokenC}, fees)
	require.NoError(t, err)
	outPath, err := v3.EncodePath([]types.Address{*testTokenC, *testTokenB, *testTokenA}, []*big.Int{fees[1], fees[0]})
	require.NoError(t, err)

	plan := NewPlanner().
		Append(NewV3SwapExactInInput(MsgSender(), big.NewInt(100), big.NewInt(90), inPath, true, nil)).
		Append(NewV3SwapExactOutInput(MsgSender(), big.NewInt(90), big.NewInt(100), outPath, true, nil))
	commands, inputs, err := plan.Encode()
	require.NoError(t, err)
	decoded, err := DecodePlanner(commands, inputs)
	require.NoError(t, err)

	for i, tc := range []struct {
		first, last *types.Address
		fees        []int64
	}{
		{testTokenA, testTokenC, []int64{500, 3000}},
		{testTokenC, testTokenA, []int64{3000, 500}},
	} {
		var path []byte
		switch in := decoded.Steps[i].Input.(type) {
		case *V3SwapExactInInput:
			path = in.Path
		case *V3SwapExactOutInput:
			path = in.Path
		}
		tokens, hopFees, err := v3.DecodePath(path)
		require.NoError(t, err)
		require.True(t, tokens[0].Equal(tc.first), i)
		require.True(t, tokens[2].Equal(tc.last), i)
		require.True(t, tokens[1].Equal(testTokenB), i)
		require.Equal(t, tc.fees, []int64{hopFees[0].Int64(), hopFees[1].Int64()}, i)
	}

	againCommands, againInputs, err := decoded.Encode()
	require.NoError(t, err)
	require.Equal(t, commands, againCommands)
	require.Equal(t, inputs, againInputs)
}
