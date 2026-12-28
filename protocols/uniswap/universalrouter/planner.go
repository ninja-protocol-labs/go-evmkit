package universalrouter

import (
	"bytes"
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/permit2"
	v4 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v4"
)

// Step is one command of a plan, and AllowRevert lets the plan continue only past commands the router reports as failed (see AppendAllowRevert).
type Step struct {
	Input       Input
	AllowRevert bool
}

func NewStep(input Input, allowRevert bool) *Step {
	return &Step{
		Input:       input,
		AllowRevert: allowRevert,
	}
}

// Planner is an ordered list of commands that encodes to execute's commands and inputs.
type Planner struct {
	Steps []Step
}

func NewPlanner() *Planner {
	return new(Planner)
}

// Append appends input as a step that reverts the whole plan when it fails.
func (p *Planner) Append(input Input) *Planner {
	p.Steps = append(p.Steps, *NewStep(input, false))
	return p
}

// AppendAllowRevert appends input with the allow-revert flag, which only commands with SupportsAllowRevert obey and Validate rejects on the rest, so wrap those in AppendSubPlan(sub, true).
func (p *Planner) AppendAllowRevert(input Input) *Planner {
	p.Steps = append(p.Steps, *NewStep(input, true))
	return p
}

// Prepend inserts input as the first step, reverting the whole plan when it fails; it shifts every step, so build several leading steps in their own Planner and AppendPlanner the rest.
func (p *Planner) Prepend(input Input) *Planner {
	p.Steps = append([]Step{*NewStep(input, false)}, p.Steps...)
	return p
}

// PrependAllowRevert inserts input as the first step with the allow-revert flag (e.g. a PERMIT2_PERMIT that may already be used), which works only for the commands AppendAllowRevert lists.
func (p *Planner) PrependAllowRevert(input Input) *Planner {
	p.Steps = append([]Step{*NewStep(input, true)}, p.Steps...)
	return p
}

// AppendPlanner appends other's steps in order, and a nil other appends nothing.
func (p *Planner) AppendPlanner(other *Planner) *Planner {
	if other == nil {
		return p
	}
	p.Steps = append(p.Steps, other.Steps...)
	return p
}

// AppendSubPlan appends sub as one EXECUTE_SUB_PLAN step, and with allowRevert the outer plan continues when any command in sub fails, rolling back all of sub.
func (p *Planner) AppendSubPlan(sub *Planner, allowRevert bool) *Planner {
	p.Steps = append(p.Steps, *NewStep(NewExecuteSubPlanInput(sub), allowRevert))
	return p
}

// Clone returns a plan with its own step list and cloned sub-plans, never returning for a plan that contains itself (Validate rejects one), but other inputs and their big.Int and slice fields stay shared, so replace an input rather than change it, or use DeepClone.
func (p *Planner) Clone() *Planner {
	if p == nil {
		return nil
	}
	clone := NewPlanner()
	for _, s := range p.Steps {
		if sub, ok := s.Input.(*ExecuteSubPlanInput); ok && sub != nil {
			s = *NewStep(NewExecuteSubPlanInput(sub.Plan.Clone()), s.AllowRevert)
		}
		clone.Steps = append(clone.Steps, s)
	}
	return clone
}

// DeepClone returns a plan sharing no memory with p by encoding p and decoding the result, so p must pass Validate.
func (p *Planner) DeepClone() (*Planner, error) {
	if p == nil {
		return nil, fmt.Errorf("universalrouter: deepClone: %w: plan is nil", bind.ErrInvalidRequest)
	}
	commands, inputs, err := p.Encode()
	if err != nil {
		return nil, fmt.Errorf("universalrouter: deepClone: %w", err)
	}
	clone, err := DecodePlanner(commands, inputs)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: deepClone: %w", err)
	}
	return clone, nil
}

// Len returns the number of top-level steps, counting each sub-plan as one.
func (p *Planner) Len() int {
	if p == nil {
		return 0
	}
	return len(p.Steps)
}

// Commands returns every command depth first, listing each EXECUTE_SUB_PLAN followed by the commands inside it, and never returns for a plan that contains itself.
func (p *Planner) Commands() []Command {
	if p == nil {
		return nil
	}
	var commands []Command
	for _, s := range p.Steps {
		if s.Input == nil {
			continue
		}
		commands = append(commands, s.Input.Command())
		if sub, ok := s.Input.(*ExecuteSubPlanInput); ok && sub != nil {
			commands = append(commands, sub.Plan.Commands()...)
		}
	}
	return commands
}

// Has reports whether cmd appears anywhere in the plan, sub-plans included.
func (p *Planner) Has(cmd Command) bool {
	return slices.Contains(p.Commands(), cmd)
}

// Validate checks every step's input, rejects the allow-revert flag on a command without SupportsAllowRevert and a sub-plan that contains its own plan, reporting the first failure with its index and command.
func (p *Planner) Validate() error {
	return p.validate(nil)
}

func (p *Planner) validate(outer []*Planner) error {
	if p == nil {
		return fmt.Errorf("%w: plan is nil", bind.ErrInvalidRequest)
	}

	if len(p.Steps) == 0 {
		return fmt.Errorf("%w: plan has no steps", bind.ErrInvalidRequest)
	}

	for i, s := range p.Steps {
		if s.Input == nil {
			return fmt.Errorf("%w: steps[%d] input is nil", bind.ErrInvalidRequest, i)
		}

		var err error
		if sub, ok := s.Input.(*ExecuteSubPlanInput); ok {
			err = sub.validate(append(outer, p))
		} else {
			err = s.Input.Validate()
		}
		if err != nil {
			return fmt.Errorf("steps[%d] %s: %w", i, s.Input.Command(), err)
		}

		if s.AllowRevert && !s.Input.Command().SupportsAllowRevert() {
			return fmt.Errorf("%w: steps[%d] %s ignores allow-revert, so wrap it in AppendSubPlan(sub, true)", bind.ErrInvalidRequest, i, s.Input.Command())
		}
	}

	return nil
}

// Encode returns execute's commands byte string and inputs, one per step.
func (p *Planner) Encode() ([]byte, [][]byte, error) {
	if err := p.Validate(); err != nil {
		return nil, nil, fmt.Errorf("universalrouter: encodePlan: %w", err)
	}

	commands := make([]byte, len(p.Steps))
	inputs := make([][]byte, len(p.Steps))
	for i, s := range p.Steps {
		data, err := s.Input.Encode()
		if err != nil {
			return nil, nil, fmt.Errorf("universalrouter: encodePlan: steps[%d]: %w", i, err)
		}
		commands[i] = s.Input.Command().Byte(s.AllowRevert)
		inputs[i] = data
	}

	return commands, inputs, nil
}

// Calldata returns execute's calldata for p, where a nil deadline selects execute(bytes,bytes[]).
func (p *Planner) Calldata(deadline *big.Int) ([]byte, error) {
	commands, inputs, err := p.Encode()
	if err != nil {
		return nil, err
	}

	if deadline == nil {
		return EncodeExecute(commands, inputs)
	}
	return EncodeExecuteWithDeadline(commands, inputs, deadline)
}

// ExecuteRequest returns an ExecuteRequest running p on router with deadline and nativeAmount as msg.value.
func (p *Planner) ExecuteRequest(router *types.Address, deadline, nativeAmount *big.Int) *ExecuteRequest {
	return NewExecuteRequest(router, p, deadline, nativeAmount)
}

// DecodePlanner decodes execute's commands and inputs back into typed steps, recursing into sub-plans.
func DecodePlanner(commands []byte, inputs [][]byte) (*Planner, error) {
	if len(commands) != len(inputs) {
		return nil, fmt.Errorf("universalrouter: decodePlan: %d commands but %d inputs", len(commands), len(inputs))
	}

	plan := NewPlanner()
	for i, b := range commands {
		cmd, allowRevert := ParseCommandByte(b)
		input, err := DecodeInput(cmd, inputs[i])
		if err != nil {
			return nil, fmt.Errorf("universalrouter: decodePlan: steps[%d]: %w", i, err)
		}
		plan.Steps = append(plan.Steps, *NewStep(input, allowRevert))
	}

	return plan, nil
}

// DecodeInput decodes one command's input bytes into its typed Input via the command's Decode function.
func DecodeInput(cmd Command, data []byte) (Input, error) {
	var (
		in  Input
		err error
	)

	switch cmd {
	case CommandV3SwapExactIn:
		in, err = DecodeV3SwapExactInInput(data)
	case CommandV3SwapExactOut:
		in, err = DecodeV3SwapExactOutInput(data)
	case CommandPermit2TransferFrom:
		in, err = DecodePermit2TransferFromInput(data)
	case CommandPermit2PermitBatch:
		in, err = DecodePermit2PermitBatchInput(data)
	case CommandSweep:
		in, err = DecodeSweepInput(data)
	case CommandTransfer:
		in, err = DecodeTransferInput(data)
	case CommandPayPortion:
		in, err = DecodePayPortionInput(data)
	case CommandPayPortionFullPrecision:
		in, err = DecodePayPortionFullPrecisionInput(data)
	case CommandV2SwapExactIn:
		in, err = DecodeV2SwapExactInInput(data)
	case CommandV2SwapExactOut:
		in, err = DecodeV2SwapExactOutInput(data)
	case CommandPermit2Permit:
		in, err = DecodePermit2PermitInput(data)
	case CommandWrapETH:
		in, err = DecodeWrapETHInput(data)
	case CommandUnwrapWETH:
		in, err = DecodeUnwrapWETHInput(data)
	case CommandPermit2TransferFromBatch:
		in, err = DecodePermit2TransferFromBatchInput(data)
	case CommandBalanceCheckERC20:
		in, err = DecodeBalanceCheckERC20Input(data)
	case CommandV4Swap:
		in, err = DecodeV4SwapInput(data)
	case CommandV3PositionManagerPermit:
		in, err = DecodeV3PositionManagerPermitInput(data)
	case CommandV3PositionManagerCall:
		in, err = DecodeV3PositionManagerCallInput(data)
	case CommandV4InitializePool:
		in, err = DecodeV4InitializePoolInput(data)
	case CommandV4PositionManagerCall:
		in, err = DecodeV4PositionManagerCallInput(data)
	case CommandExecuteSubPlan:
		in, err = DecodeExecuteSubPlanInput(data)
	case CommandAcrossV4DepositV3:
		in, err = DecodeAcrossV4DepositV3Input(data)
	default:
		return nil, fmt.Errorf("universalrouter: decode %s: %w", cmd, ErrUnknownCommand)
	}

	if err != nil {
		return nil, err
	}

	return in, nil
}

// SignedRoute holds executeSigned's signature-specific arguments.
type SignedRoute struct {
	Intent       [32]byte
	Data         [32]byte
	VerifySender bool
	Nonce        [32]byte
	Signature    []byte
}

func NewSignedRoute(intent, data [32]byte, verifySender bool, nonce [32]byte, signature []byte) *SignedRoute {
	return &SignedRoute{
		Intent:       intent,
		Data:         data,
		VerifySender: verifySender,
		Nonce:        nonce,
		Signature:    signature,
	}
}

// ExecuteCall is decoded execute or executeSigned calldata, where Deadline is nil for execute(commands, inputs) and Signed is nil unless executeSigned.
type ExecuteCall struct {
	Plan     *Planner
	Deadline *big.Int
	Signed   *SignedRoute
}

func NewExecuteCall(plan *Planner, deadline *big.Int, signed *SignedRoute) *ExecuteCall {
	return &ExecuteCall{
		Plan:     plan,
		Deadline: deadline,
		Signed:   signed,
	}
}

// DecodeV3SwapExactInInput decodes V3_SWAP_EXACT_IN input bytes.
func DecodeV3SwapExactInInput(data []byte) (*V3SwapExactInInput, error) {
	vals, err := abi.Unpack(v3SwapTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: %w", err)
	}

	recipient, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: unexpected decoded type for recipient: %T", vals[0])
	}

	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: unexpected decoded type for amountIn: %T", vals[1])
	}

	limit, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: unexpected decoded type for amountOutMin: %T", vals[2])
	}

	path, ok := vals[3].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: unexpected decoded type for path: %T", vals[3])
	}

	payerIsUser, ok := vals[4].(bool)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: unexpected decoded type for payerIsUser: %T", vals[4])
	}

	rawHops, ok := vals[5].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: unexpected decoded type for minHopPriceX36: %T", vals[5])
	}

	minHopPriceX36 := make([]*big.Int, len(rawHops))
	for i, e := range rawHops {
		n, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_IN: unexpected decoded type for minHopPriceX36[%d]: %T", i, e)
		}
		minHopPriceX36[i] = n
	}

	return NewV3SwapExactInInput(recipient, amount, limit, path, payerIsUser, minHopPriceX36), nil
}

// DecodeV3SwapExactOutInput decodes V3_SWAP_EXACT_OUT input bytes.
func DecodeV3SwapExactOutInput(data []byte) (*V3SwapExactOutInput, error) {
	vals, err := abi.Unpack(v3SwapTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: %w", err)
	}

	recipient, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: unexpected decoded type for recipient: %T", vals[0])
	}

	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: unexpected decoded type for amountOut: %T", vals[1])
	}

	limit, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: unexpected decoded type for amountInMax: %T", vals[2])
	}

	path, ok := vals[3].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: unexpected decoded type for path: %T", vals[3])
	}

	payerIsUser, ok := vals[4].(bool)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: unexpected decoded type for payerIsUser: %T", vals[4])
	}

	rawHops, ok := vals[5].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: unexpected decoded type for minHopPriceX36: %T", vals[5])
	}

	minHopPriceX36 := make([]*big.Int, len(rawHops))
	for i, e := range rawHops {
		n, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode V3_SWAP_EXACT_OUT: unexpected decoded type for minHopPriceX36[%d]: %T", i, e)
		}
		minHopPriceX36[i] = n
	}

	return NewV3SwapExactOutInput(recipient, amount, limit, path, payerIsUser, minHopPriceX36), nil
}

// DecodeV2SwapExactInInput decodes V2_SWAP_EXACT_IN input bytes.
func DecodeV2SwapExactInInput(data []byte) (*V2SwapExactInInput, error) {
	vals, err := abi.Unpack(v2SwapTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: %w", err)
	}

	recipient, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for recipient: %T", vals[0])
	}

	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for amountIn: %T", vals[1])
	}

	limit, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for amountOutMin: %T", vals[2])
	}

	rawPath, ok := vals[3].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for path: %T", vals[3])
	}

	path := make([]types.Address, len(rawPath))
	for i, v := range rawPath {
		a, ok := v.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for path[%d]: %T", i, v)
		}
		path[i] = *a
	}

	payerIsUser, ok := vals[4].(bool)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for payerIsUser: %T", vals[4])
	}

	rawHops, ok := vals[5].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for minHopPriceX36: %T", vals[5])
	}

	minHopPriceX36 := make([]*big.Int, len(rawHops))
	for i, e := range rawHops {
		n, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_IN: unexpected decoded type for minHopPriceX36[%d]: %T", i, e)
		}
		minHopPriceX36[i] = n
	}

	return NewV2SwapExactInInput(recipient, amount, limit, path, payerIsUser, minHopPriceX36), nil
}

// DecodeV2SwapExactOutInput decodes V2_SWAP_EXACT_OUT input bytes.
func DecodeV2SwapExactOutInput(data []byte) (*V2SwapExactOutInput, error) {
	vals, err := abi.Unpack(v2SwapTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: %w", err)
	}

	recipient, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for recipient: %T", vals[0])
	}

	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for amountOut: %T", vals[1])
	}

	limit, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for amountInMax: %T", vals[2])
	}

	rawPath, ok := vals[3].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for path: %T", vals[3])
	}

	path := make([]types.Address, len(rawPath))
	for i, v := range rawPath {
		a, ok := v.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for path[%d]: %T", i, v)
		}
		path[i] = *a
	}

	payerIsUser, ok := vals[4].(bool)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for payerIsUser: %T", vals[4])
	}

	rawHops, ok := vals[5].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for minHopPriceX36: %T", vals[5])
	}

	minHopPriceX36 := make([]*big.Int, len(rawHops))
	for i, e := range rawHops {
		n, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode V2_SWAP_EXACT_OUT: unexpected decoded type for minHopPriceX36[%d]: %T", i, e)
		}
		minHopPriceX36[i] = n
	}

	return NewV2SwapExactOutInput(recipient, amount, limit, path, payerIsUser, minHopPriceX36), nil
}

// DecodeSweepInput decodes SWEEP input bytes.
func DecodeSweepInput(data []byte) (*SweepInput, error) {
	vals, err := abi.Unpack(tokenRecipientAmountTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode SWEEP: %w", err)
	}

	token, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode SWEEP: unexpected decoded type for token: %T", vals[0])
	}

	recipient, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode SWEEP: unexpected decoded type for recipient: %T", vals[1])
	}

	amountMin, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode SWEEP: unexpected decoded type for amountMin: %T", vals[2])
	}

	return NewSweepInput(token, recipient, amountMin), nil
}

// DecodeTransferInput decodes TRANSFER input bytes.
func DecodeTransferInput(data []byte) (*TransferInput, error) {
	vals, err := abi.Unpack(tokenRecipientAmountTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode TRANSFER: %w", err)
	}

	token, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode TRANSFER: unexpected decoded type for token: %T", vals[0])
	}

	recipient, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode TRANSFER: unexpected decoded type for recipient: %T", vals[1])
	}

	value, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode TRANSFER: unexpected decoded type for value: %T", vals[2])
	}

	return NewTransferInput(token, recipient, value), nil
}

// DecodePayPortionInput decodes PAY_PORTION input bytes.
func DecodePayPortionInput(data []byte) (*PayPortionInput, error) {
	vals, err := abi.Unpack(tokenRecipientAmountTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION: %w", err)
	}

	token, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION: unexpected decoded type for token: %T", vals[0])
	}

	recipient, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION: unexpected decoded type for recipient: %T", vals[1])
	}

	bips, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION: unexpected decoded type for bips: %T", vals[2])
	}

	return NewPayPortionInput(token, recipient, bips), nil
}

// DecodePayPortionFullPrecisionInput decodes PAY_PORTION_FULL_PRECISION input bytes.
func DecodePayPortionFullPrecisionInput(data []byte) (*PayPortionFullPrecisionInput, error) {
	vals, err := abi.Unpack(tokenRecipientAmountTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION_FULL_PRECISION: %w", err)
	}

	token, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION_FULL_PRECISION: unexpected decoded type for token: %T", vals[0])
	}

	recipient, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION_FULL_PRECISION: unexpected decoded type for recipient: %T", vals[1])
	}

	portion, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PAY_PORTION_FULL_PRECISION: unexpected decoded type for portion: %T", vals[2])
	}

	return NewPayPortionFullPrecisionInput(token, recipient, portion), nil
}

// DecodeBalanceCheckERC20Input decodes BALANCE_CHECK_ERC20 input bytes.
func DecodeBalanceCheckERC20Input(data []byte) (*BalanceCheckERC20Input, error) {
	vals, err := abi.Unpack(ownerTokenAmountTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode BALANCE_CHECK_ERC20: %w", err)
	}

	owner, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode BALANCE_CHECK_ERC20: unexpected decoded type for owner: %T", vals[0])
	}

	token, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode BALANCE_CHECK_ERC20: unexpected decoded type for token: %T", vals[1])
	}

	minBalance, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode BALANCE_CHECK_ERC20: unexpected decoded type for minBalance: %T", vals[2])
	}

	return NewBalanceCheckERC20Input(owner, token, minBalance), nil
}

// DecodePermit2TransferFromInput decodes PERMIT2_TRANSFER_FROM input bytes.
func DecodePermit2TransferFromInput(data []byte) (*Permit2TransferFromInput, error) {
	vals, err := abi.Unpack(permit2TransferFromTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM: %w", err)
	}

	token, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM: unexpected decoded type for token: %T", vals[0])
	}

	recipient, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM: unexpected decoded type for recipient: %T", vals[1])
	}

	amount, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM: unexpected decoded type for amount: %T", vals[2])
	}

	return NewPermit2TransferFromInput(token, recipient, amount), nil
}

// DecodeWrapETHInput decodes WRAP_ETH input bytes.
func DecodeWrapETHInput(data []byte) (*WrapETHInput, error) {
	vals, err := abi.Unpack(recipientAmountTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode WRAP_ETH: %w", err)
	}

	recipient, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode WRAP_ETH: unexpected decoded type for recipient: %T", vals[0])
	}

	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode WRAP_ETH: unexpected decoded type for amount: %T", vals[1])
	}

	return NewWrapETHInput(recipient, amount), nil
}

// DecodeUnwrapWETHInput decodes UNWRAP_WETH input bytes.
func DecodeUnwrapWETHInput(data []byte) (*UnwrapWETHInput, error) {
	vals, err := abi.Unpack(recipientAmountTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode UNWRAP_WETH: %w", err)
	}

	recipient, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode UNWRAP_WETH: unexpected decoded type for recipient: %T", vals[0])
	}

	amountMin, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode UNWRAP_WETH: unexpected decoded type for amountMin: %T", vals[1])
	}

	return NewUnwrapWETHInput(recipient, amountMin), nil
}

// DecodePermit2PermitInput decodes PERMIT2_PERMIT input bytes.
func DecodePermit2PermitInput(data []byte) (*Permit2PermitInput, error) {
	vals, err := abi.Unpack(permit2PermitTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: %w", err)
	}

	single, ok := vals[0].([]any)
	if !ok || len(single) != 3 {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle: %T", vals[0])
	}

	fields, ok := single[0].([]any)
	if !ok || len(fields) != 4 {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle.details: %T", single[0])
	}

	token, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle.details.token: %T", fields[0])
	}

	amount, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle.details.amount: %T", fields[1])
	}

	expiration, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle.details.expiration: %T", fields[2])
	}

	nonce, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle.details.nonce: %T", fields[3])
	}

	spender, ok := single[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle.spender: %T", single[1])
	}

	sigDeadline, ok := single[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for permitSingle.sigDeadline: %T", single[2])
	}

	signature, ok := vals[1].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT: unexpected decoded type for signature: %T", vals[1])
	}

	return NewPermit2PermitInput(permit2.NewPermitSingle(permit2.NewPermitDetails(token, amount, expiration, nonce), spender, sigDeadline), signature), nil
}

// DecodePermit2PermitBatchInput decodes PERMIT2_PERMIT_BATCH input bytes.
func DecodePermit2PermitBatchInput(data []byte) (*Permit2PermitBatchInput, error) {
	vals, err := abi.Unpack(permit2PermitBatchTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: %w", err)
	}

	batch, ok := vals[0].([]any)
	if !ok || len(batch) != 3 {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch: %T", vals[0])
	}

	rawDetails, ok := batch[0].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.details: %T", batch[0])
	}

	details := make([]permit2.PermitDetails, len(rawDetails))
	for i, v := range rawDetails {
		fields, ok := v.([]any)
		if !ok || len(fields) != 4 {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.details[%d]: %T", i, v)
		}

		token, ok := fields[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.details[%d].token: %T", i, fields[0])
		}

		amount, ok := fields[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.details[%d].amount: %T", i, fields[1])
		}

		expiration, ok := fields[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.details[%d].expiration: %T", i, fields[2])
		}

		nonce, ok := fields[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.details[%d].nonce: %T", i, fields[3])
		}

		details[i] = *permit2.NewPermitDetails(token, amount, expiration, nonce)
	}

	spender, ok := batch[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.spender: %T", batch[1])
	}

	sigDeadline, ok := batch[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for permitBatch.sigDeadline: %T", batch[2])
	}

	signature, ok := vals[1].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_PERMIT_BATCH: unexpected decoded type for signature: %T", vals[1])
	}

	return NewPermit2PermitBatchInput(permit2.NewPermitBatch(details, spender, sigDeadline), signature), nil
}

// DecodePermit2TransferFromBatchInput decodes PERMIT2_TRANSFER_FROM_BATCH input bytes.
func DecodePermit2TransferFromBatchInput(data []byte) (*Permit2TransferFromBatchInput, error) {
	vals, err := abi.Unpack(permit2TransferFromBatchTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM_BATCH: %w", err)
	}

	raw, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM_BATCH: unexpected decoded type for details: %T", vals[0])
	}

	details := make([]permit2.AllowanceTransferDetails, len(raw))
	for i, v := range raw {
		fields, ok := v.([]any)
		if !ok || len(fields) != 4 {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM_BATCH: unexpected decoded type for details[%d]: %T", i, v)
		}

		from, ok := fields[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM_BATCH: unexpected decoded type for details[%d].from: %T", i, fields[0])
		}

		to, ok := fields[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM_BATCH: unexpected decoded type for details[%d].to: %T", i, fields[1])
		}

		amount, ok := fields[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM_BATCH: unexpected decoded type for details[%d].amount: %T", i, fields[2])
		}

		token, ok := fields[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode PERMIT2_TRANSFER_FROM_BATCH: unexpected decoded type for details[%d].token: %T", i, fields[3])
		}

		details[i] = *permit2.NewAllowanceTransferDetails(from, to, amount, token)
	}

	return NewPermit2TransferFromBatchInput(details), nil
}

// DecodeV4SwapInput decodes V4_SWAP input bytes into V4Router actions and params.
func DecodeV4SwapInput(data []byte) (*V4SwapInput, error) {
	actions, params, err := v4.DecodeActions(data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode V4_SWAP: %w", err)
	}

	return NewV4SwapInput(actions, params), nil
}

// DecodeV3PositionManagerPermitInput decodes V3_POSITION_MANAGER_PERMIT input bytes, which are the raw NFPM calldata.
func DecodeV3PositionManagerPermitInput(data []byte) (*V3PositionManagerPermitInput, error) {
	return NewV3PositionManagerPermitInput(bytes.Clone(data)), nil
}

// DecodeV3PositionManagerCallInput decodes V3_POSITION_MANAGER_CALL input bytes, which are the raw NFPM calldata.
func DecodeV3PositionManagerCallInput(data []byte) (*V3PositionManagerCallInput, error) {
	return NewV3PositionManagerCallInput(bytes.Clone(data)), nil
}

// DecodeV4PositionManagerCallInput decodes V4_POSITION_MANAGER_CALL input bytes, which are the raw PositionManager calldata.
func DecodeV4PositionManagerCallInput(data []byte) (*V4PositionManagerCallInput, error) {
	return NewV4PositionManagerCallInput(bytes.Clone(data)), nil
}

// DecodeV4InitializePoolInput decodes V4_INITIALIZE_POOL input bytes.
func DecodeV4InitializePoolInput(data []byte) (*V4InitializePoolInput, error) {
	vals, err := abi.Unpack(v4InitializePoolTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: %w", err)
	}

	fields, ok := vals[0].([]any)
	if !ok || len(fields) != 5 {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: unexpected decoded type for key: %T", vals[0])
	}

	currency0, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: unexpected decoded type for key.currency0: %T", fields[0])
	}

	currency1, ok := fields[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: unexpected decoded type for key.currency1: %T", fields[1])
	}

	fee, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: unexpected decoded type for key.fee: %T", fields[2])
	}

	tickSpacing, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: unexpected decoded type for key.tickSpacing: %T", fields[3])
	}

	hooks, ok := fields[4].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: unexpected decoded type for key.hooks: %T", fields[4])
	}

	sqrtPriceX96, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode V4_INITIALIZE_POOL: unexpected decoded type for sqrtPriceX96: %T", vals[1])
	}

	return NewV4InitializePoolInput(v4.NewPoolKey(currency0, currency1, fee, tickSpacing, hooks), sqrtPriceX96), nil
}

// DecodeExecuteSubPlanInput decodes EXECUTE_SUB_PLAN input bytes, recursing into the nested plan.
func DecodeExecuteSubPlanInput(data []byte) (*ExecuteSubPlanInput, error) {
	vals, err := abi.Unpack(subPlanTypes, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode EXECUTE_SUB_PLAN: %w", err)
	}

	commands, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode EXECUTE_SUB_PLAN: unexpected decoded type for commands: %T", vals[0])
	}

	raw, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode EXECUTE_SUB_PLAN: unexpected decoded type for inputs: %T", vals[1])
	}

	inputs := make([][]byte, len(raw))
	for i, v := range raw {
		b, ok := v.([]byte)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode EXECUTE_SUB_PLAN: unexpected decoded type for inputs[%d]: %T", i, v)
		}
		inputs[i] = b
	}

	plan, err := DecodePlanner(commands, inputs)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode EXECUTE_SUB_PLAN: %w", err)
	}

	return NewExecuteSubPlanInput(plan), nil
}

// DecodeAcrossV4DepositV3Input decodes ACROSS_V4_DEPOSIT_V3 input bytes.
func DecodeAcrossV4DepositV3Input(data []byte) (*AcrossV4DepositV3Input, error) {
	vals, err := abi.Unpack(acrossV4DepositV3Types, data)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: decode ACROSS_V4_DEPOSIT_V3: %w", err)
	}

	f, ok := vals[0].([]any)
	if !ok || len(f) != 13 {
		return nil, fmt.Errorf("universalrouter: decode ACROSS_V4_DEPOSIT_V3: unexpected decoded type for params: %T", vals[0])
	}

	var addrs [5]*types.Address
	for i, idx := range []int{0, 1, 2, 3, 7} {
		a, ok := f[idx].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode ACROSS_V4_DEPOSIT_V3: unexpected decoded type for params[%d]: %T", idx, f[idx])
		}
		addrs[i] = a
	}

	var amounts [3]*big.Int
	for i, idx := range []int{4, 5, 6} {
		n, ok := f[idx].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode ACROSS_V4_DEPOSIT_V3: unexpected decoded type for params[%d]: %T", idx, f[idx])
		}
		amounts[i] = n
	}

	var stamps [3]uint32
	for i, idx := range []int{8, 9, 10} {
		n, ok := f[idx].(uint32)
		if !ok {
			return nil, fmt.Errorf("universalrouter: decode ACROSS_V4_DEPOSIT_V3: unexpected decoded type for params[%d]: %T", idx, f[idx])
		}
		stamps[i] = n
	}

	message, ok := f[11].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode ACROSS_V4_DEPOSIT_V3: unexpected decoded type for message: %T", f[11])
	}

	useNative, ok := f[12].(bool)
	if !ok {
		return nil, fmt.Errorf("universalrouter: decode ACROSS_V4_DEPOSIT_V3: unexpected decoded type for useNative: %T", f[12])
	}

	return NewAcrossV4DepositV3Input(addrs[0], addrs[1], addrs[2], addrs[3], amounts[0], amounts[1], amounts[2], addrs[4], stamps[0], stamps[1], stamps[2], message, useNative), nil
}
