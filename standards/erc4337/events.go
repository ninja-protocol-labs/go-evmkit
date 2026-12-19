package erc4337

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// UserOperationEvent is EntryPoint's UserOperationEvent(bytes32 indexed userOpHash, address indexed sender, address indexed paymaster, uint256 nonce, bool success, uint256 actualGasCost, uint256 actualGasUsed), emitted per op after execution.
type UserOperationEvent struct {
	Contract      *types.Address
	UserOpHash    *types.Hash
	Sender        *types.Address
	Paymaster     *types.Address
	Nonce         *big.Int
	Success       bool
	ActualGasCost *big.Int
	ActualGasUsed *big.Int
}

func NewUserOperationEvent(contract *types.Address, userOpHash *types.Hash, sender *types.Address, paymaster *types.Address, nonce *big.Int, success bool, actualGasCost *big.Int, actualGasUsed *big.Int) *UserOperationEvent {
	return &UserOperationEvent{
		Contract:      contract,
		UserOpHash:    userOpHash,
		Sender:        sender,
		Paymaster:     paymaster,
		Nonce:         nonce,
		Success:       success,
		ActualGasCost: actualGasCost,
		ActualGasUsed: actualGasUsed,
	}
}

// ExtractUserOperationEvents pulls every UserOperationEvent log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractUserOperationEvents(logs []core.Log) ([]UserOperationEvent, error) {
	var events []UserOperationEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !userOperationEvent.Matches(topic0) || len(log.Topics) != userOperationEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: %w", i, err)
		}
		vals, err := userOperationEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: %w", i, err)
		}
		userOpHashBytes, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: unexpected decoded type for userOpHash: %T", i, vals[0])
		}
		userOpHash := types.NewHashFromBytes(userOpHashBytes)
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		paymaster, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: unexpected decoded type for paymaster: %T", i, vals[2])
		}
		nonce, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: unexpected decoded type for nonce: %T", i, vals[3])
		}
		success, ok := vals[4].(bool)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: unexpected decoded type for success: %T", i, vals[4])
		}
		actualGasCost, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: unexpected decoded type for actualGasCost: %T", i, vals[5])
		}
		actualGasUsed, ok := vals[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationEvents: logs[%d]: unexpected decoded type for actualGasUsed: %T", i, vals[6])
		}
		events = append(events, *NewUserOperationEvent(log.Address, userOpHash, sender, paymaster, nonce, success, actualGasCost, actualGasUsed))
	}
	return events, nil
}

// AccountDeployedEvent is EntryPoint's AccountDeployed(bytes32 indexed userOpHash, address indexed sender, address factory, address paymaster), emitted when initCode deploys the sender.
type AccountDeployedEvent struct {
	Contract   *types.Address
	UserOpHash *types.Hash
	Sender     *types.Address
	Factory    *types.Address
	Paymaster  *types.Address
}

func NewAccountDeployedEvent(contract *types.Address, userOpHash *types.Hash, sender *types.Address, factory *types.Address, paymaster *types.Address) *AccountDeployedEvent {
	return &AccountDeployedEvent{
		Contract:   contract,
		UserOpHash: userOpHash,
		Sender:     sender,
		Factory:    factory,
		Paymaster:  paymaster,
	}
}

// ExtractAccountDeployments pulls every AccountDeployed log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractAccountDeployments(logs []core.Log) ([]AccountDeployedEvent, error) {
	var events []AccountDeployedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !accountDeployedEvent.Matches(topic0) || len(log.Topics) != accountDeployedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractAccountDeployments: logs[%d]: %w", i, err)
		}
		vals, err := accountDeployedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractAccountDeployments: logs[%d]: %w", i, err)
		}
		userOpHashBytes, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractAccountDeployments: logs[%d]: unexpected decoded type for userOpHash: %T", i, vals[0])
		}
		userOpHash := types.NewHashFromBytes(userOpHashBytes)
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractAccountDeployments: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		factory, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractAccountDeployments: logs[%d]: unexpected decoded type for factory: %T", i, vals[2])
		}
		paymaster, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractAccountDeployments: logs[%d]: unexpected decoded type for paymaster: %T", i, vals[3])
		}
		events = append(events, *NewAccountDeployedEvent(log.Address, userOpHash, sender, factory, paymaster))
	}
	return events, nil
}

// UserOperationRevertReasonEvent is EntryPoint's UserOperationRevertReason(bytes32 indexed userOpHash, address indexed sender, uint256 nonce, bytes revertReason), emitted when the op's callData reverted with data.
type UserOperationRevertReasonEvent struct {
	Contract     *types.Address
	UserOpHash   *types.Hash
	Sender       *types.Address
	Nonce        *big.Int
	RevertReason []byte
}

func NewUserOperationRevertReasonEvent(contract *types.Address, userOpHash *types.Hash, sender *types.Address, nonce *big.Int, revertReason []byte) *UserOperationRevertReasonEvent {
	return &UserOperationRevertReasonEvent{
		Contract:     contract,
		UserOpHash:   userOpHash,
		Sender:       sender,
		Nonce:        nonce,
		RevertReason: revertReason,
	}
}

// ExtractUserOperationRevertReasons pulls every UserOperationRevertReason log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractUserOperationRevertReasons(logs []core.Log) ([]UserOperationRevertReasonEvent, error) {
	var events []UserOperationRevertReasonEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !userOperationRevertReasonEvent.Matches(topic0) || len(log.Topics) != userOperationRevertReasonEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractUserOperationRevertReasons: logs[%d]: %w", i, err)
		}
		vals, err := userOperationRevertReasonEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractUserOperationRevertReasons: logs[%d]: %w", i, err)
		}
		userOpHashBytes, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationRevertReasons: logs[%d]: unexpected decoded type for userOpHash: %T", i, vals[0])
		}
		userOpHash := types.NewHashFromBytes(userOpHashBytes)
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationRevertReasons: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		nonce, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationRevertReasons: logs[%d]: unexpected decoded type for nonce: %T", i, vals[2])
		}
		revertReason, ok := vals[3].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationRevertReasons: logs[%d]: unexpected decoded type for revertReason: %T", i, vals[3])
		}
		events = append(events, *NewUserOperationRevertReasonEvent(log.Address, userOpHash, sender, nonce, revertReason))
	}
	return events, nil
}

// PostOpRevertReasonEvent is EntryPoint's PostOpRevertReason(bytes32 indexed userOpHash, address indexed sender, uint256 nonce, bytes revertReason), emitted when the paymaster's postOp reverted with data.
type PostOpRevertReasonEvent struct {
	Contract     *types.Address
	UserOpHash   *types.Hash
	Sender       *types.Address
	Nonce        *big.Int
	RevertReason []byte
}

func NewPostOpRevertReasonEvent(contract *types.Address, userOpHash *types.Hash, sender *types.Address, nonce *big.Int, revertReason []byte) *PostOpRevertReasonEvent {
	return &PostOpRevertReasonEvent{
		Contract:     contract,
		UserOpHash:   userOpHash,
		Sender:       sender,
		Nonce:        nonce,
		RevertReason: revertReason,
	}
}

// ExtractPostOpRevertReasons pulls every PostOpRevertReason log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractPostOpRevertReasons(logs []core.Log) ([]PostOpRevertReasonEvent, error) {
	var events []PostOpRevertReasonEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !postOpRevertReasonEvent.Matches(topic0) || len(log.Topics) != postOpRevertReasonEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractPostOpRevertReasons: logs[%d]: %w", i, err)
		}
		vals, err := postOpRevertReasonEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractPostOpRevertReasons: logs[%d]: %w", i, err)
		}
		userOpHashBytes, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractPostOpRevertReasons: logs[%d]: unexpected decoded type for userOpHash: %T", i, vals[0])
		}
		userOpHash := types.NewHashFromBytes(userOpHashBytes)
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractPostOpRevertReasons: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		nonce, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractPostOpRevertReasons: logs[%d]: unexpected decoded type for nonce: %T", i, vals[2])
		}
		revertReason, ok := vals[3].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractPostOpRevertReasons: logs[%d]: unexpected decoded type for revertReason: %T", i, vals[3])
		}
		events = append(events, *NewPostOpRevertReasonEvent(log.Address, userOpHash, sender, nonce, revertReason))
	}
	return events, nil
}

// UserOperationPrefundTooLowEvent is EntryPoint's UserOperationPrefundTooLow(bytes32 indexed userOpHash, address indexed sender, uint256 nonce), emitted when the prefund could not cover the actual cost.
type UserOperationPrefundTooLowEvent struct {
	Contract   *types.Address
	UserOpHash *types.Hash
	Sender     *types.Address
	Nonce      *big.Int
}

func NewUserOperationPrefundTooLowEvent(contract *types.Address, userOpHash *types.Hash, sender *types.Address, nonce *big.Int) *UserOperationPrefundTooLowEvent {
	return &UserOperationPrefundTooLowEvent{
		Contract:   contract,
		UserOpHash: userOpHash,
		Sender:     sender,
		Nonce:      nonce,
	}
}

// ExtractUserOperationPrefundTooLows pulls every UserOperationPrefundTooLow log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractUserOperationPrefundTooLows(logs []core.Log) ([]UserOperationPrefundTooLowEvent, error) {
	var events []UserOperationPrefundTooLowEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !userOperationPrefundTooLowEvent.Matches(topic0) || len(log.Topics) != userOperationPrefundTooLowEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractUserOperationPrefundTooLows: logs[%d]: %w", i, err)
		}
		vals, err := userOperationPrefundTooLowEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractUserOperationPrefundTooLows: logs[%d]: %w", i, err)
		}
		userOpHashBytes, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationPrefundTooLows: logs[%d]: unexpected decoded type for userOpHash: %T", i, vals[0])
		}
		userOpHash := types.NewHashFromBytes(userOpHashBytes)
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationPrefundTooLows: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		nonce, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractUserOperationPrefundTooLows: logs[%d]: unexpected decoded type for nonce: %T", i, vals[2])
		}
		events = append(events, *NewUserOperationPrefundTooLowEvent(log.Address, userOpHash, sender, nonce))
	}
	return events, nil
}

// BeforeExecutionEvent is EntryPoint's BeforeExecution(), emitted once per bundle between validation and execution.
type BeforeExecutionEvent struct {
	Contract *types.Address
}

func NewBeforeExecutionEvent(contract *types.Address) *BeforeExecutionEvent {
	return &BeforeExecutionEvent{
		Contract: contract,
	}
}

// ExtractBeforeExecutions pulls every BeforeExecution log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractBeforeExecutions(logs []core.Log) ([]BeforeExecutionEvent, error) {
	var events []BeforeExecutionEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !beforeExecutionEvent.Matches(topic0) || len(log.Topics) != beforeExecutionEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractBeforeExecutions: logs[%d]: %w", i, err)
		}
		if _, err := beforeExecutionEvent.Decode(topics, log.Data); err != nil {
			return nil, fmt.Errorf("erc4337: extractBeforeExecutions: logs[%d]: %w", i, err)
		}
		events = append(events, *NewBeforeExecutionEvent(log.Address))
	}
	return events, nil
}

// SignatureAggregatorChangedEvent is EntryPoint's SignatureAggregatorChanged(address indexed aggregator), emitted around each aggregator's ops in handleAggregatedOps.
type SignatureAggregatorChangedEvent struct {
	Contract   *types.Address
	Aggregator *types.Address
}

func NewSignatureAggregatorChangedEvent(contract *types.Address, aggregator *types.Address) *SignatureAggregatorChangedEvent {
	return &SignatureAggregatorChangedEvent{
		Contract:   contract,
		Aggregator: aggregator,
	}
}

// ExtractSignatureAggregatorChanges pulls every SignatureAggregatorChanged log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractSignatureAggregatorChanges(logs []core.Log) ([]SignatureAggregatorChangedEvent, error) {
	var events []SignatureAggregatorChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !signatureAggregatorChangedEvent.Matches(topic0) || len(log.Topics) != signatureAggregatorChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractSignatureAggregatorChanges: logs[%d]: %w", i, err)
		}
		vals, err := signatureAggregatorChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractSignatureAggregatorChanges: logs[%d]: %w", i, err)
		}
		aggregator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractSignatureAggregatorChanges: logs[%d]: unexpected decoded type for aggregator: %T", i, vals[0])
		}
		events = append(events, *NewSignatureAggregatorChangedEvent(log.Address, aggregator))
	}
	return events, nil
}

// DepositedEvent is EntryPoint's Deposited(address indexed account, uint256 totalDeposit).
type DepositedEvent struct {
	Contract     *types.Address
	Account      *types.Address
	TotalDeposit *big.Int
}

func NewDepositedEvent(contract *types.Address, account *types.Address, totalDeposit *big.Int) *DepositedEvent {
	return &DepositedEvent{
		Contract:     contract,
		Account:      account,
		TotalDeposit: totalDeposit,
	}
}

// ExtractDeposits pulls every Deposited log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractDeposits(logs []core.Log) ([]DepositedEvent, error) {
	var events []DepositedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !depositedEvent.Matches(topic0) || len(log.Topics) != depositedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractDeposits: logs[%d]: %w", i, err)
		}
		vals, err := depositedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractDeposits: logs[%d]: %w", i, err)
		}
		account, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractDeposits: logs[%d]: unexpected decoded type for account: %T", i, vals[0])
		}
		totalDeposit, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractDeposits: logs[%d]: unexpected decoded type for totalDeposit: %T", i, vals[1])
		}
		events = append(events, *NewDepositedEvent(log.Address, account, totalDeposit))
	}
	return events, nil
}

// WithdrawnEvent is EntryPoint's Withdrawn(address indexed account, address withdrawAddress, uint256 amount).
type WithdrawnEvent struct {
	Contract        *types.Address
	Account         *types.Address
	WithdrawAddress *types.Address
	Amount          *big.Int
}

func NewWithdrawnEvent(contract *types.Address, account *types.Address, withdrawAddress *types.Address, amount *big.Int) *WithdrawnEvent {
	return &WithdrawnEvent{
		Contract:        contract,
		Account:         account,
		WithdrawAddress: withdrawAddress,
		Amount:          amount,
	}
}

// ExtractWithdrawals pulls every Withdrawn log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractWithdrawals(logs []core.Log) ([]WithdrawnEvent, error) {
	var events []WithdrawnEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !withdrawnEvent.Matches(topic0) || len(log.Topics) != withdrawnEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractWithdrawals: logs[%d]: %w", i, err)
		}
		vals, err := withdrawnEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractWithdrawals: logs[%d]: %w", i, err)
		}
		account, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractWithdrawals: logs[%d]: unexpected decoded type for account: %T", i, vals[0])
		}
		withdrawAddress, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractWithdrawals: logs[%d]: unexpected decoded type for withdrawAddress: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractWithdrawals: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		events = append(events, *NewWithdrawnEvent(log.Address, account, withdrawAddress, amount))
	}
	return events, nil
}

// StakeLockedEvent is EntryPoint's StakeLocked(address indexed account, uint256 totalStaked, uint256 unstakeDelaySec).
type StakeLockedEvent struct {
	Contract        *types.Address
	Account         *types.Address
	TotalStaked     *big.Int
	UnstakeDelaySec *big.Int
}

func NewStakeLockedEvent(contract *types.Address, account *types.Address, totalStaked *big.Int, unstakeDelaySec *big.Int) *StakeLockedEvent {
	return &StakeLockedEvent{
		Contract:        contract,
		Account:         account,
		TotalStaked:     totalStaked,
		UnstakeDelaySec: unstakeDelaySec,
	}
}

// ExtractStakeLocks pulls every StakeLocked log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractStakeLocks(logs []core.Log) ([]StakeLockedEvent, error) {
	var events []StakeLockedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !stakeLockedEvent.Matches(topic0) || len(log.Topics) != stakeLockedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractStakeLocks: logs[%d]: %w", i, err)
		}
		vals, err := stakeLockedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractStakeLocks: logs[%d]: %w", i, err)
		}
		account, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeLocks: logs[%d]: unexpected decoded type for account: %T", i, vals[0])
		}
		totalStaked, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeLocks: logs[%d]: unexpected decoded type for totalStaked: %T", i, vals[1])
		}
		unstakeDelaySec, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeLocks: logs[%d]: unexpected decoded type for unstakeDelaySec: %T", i, vals[2])
		}
		events = append(events, *NewStakeLockedEvent(log.Address, account, totalStaked, unstakeDelaySec))
	}
	return events, nil
}

// StakeUnlockedEvent is EntryPoint's StakeUnlocked(address indexed account, uint256 withdrawTime).
type StakeUnlockedEvent struct {
	Contract     *types.Address
	Account      *types.Address
	WithdrawTime *big.Int
}

func NewStakeUnlockedEvent(contract *types.Address, account *types.Address, withdrawTime *big.Int) *StakeUnlockedEvent {
	return &StakeUnlockedEvent{
		Contract:     contract,
		Account:      account,
		WithdrawTime: withdrawTime,
	}
}

// ExtractStakeUnlocks pulls every StakeUnlocked log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractStakeUnlocks(logs []core.Log) ([]StakeUnlockedEvent, error) {
	var events []StakeUnlockedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !stakeUnlockedEvent.Matches(topic0) || len(log.Topics) != stakeUnlockedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractStakeUnlocks: logs[%d]: %w", i, err)
		}
		vals, err := stakeUnlockedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractStakeUnlocks: logs[%d]: %w", i, err)
		}
		account, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeUnlocks: logs[%d]: unexpected decoded type for account: %T", i, vals[0])
		}
		withdrawTime, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeUnlocks: logs[%d]: unexpected decoded type for withdrawTime: %T", i, vals[1])
		}
		events = append(events, *NewStakeUnlockedEvent(log.Address, account, withdrawTime))
	}
	return events, nil
}

// StakeWithdrawnEvent is EntryPoint's StakeWithdrawn(address indexed account, address withdrawAddress, uint256 amount).
type StakeWithdrawnEvent struct {
	Contract        *types.Address
	Account         *types.Address
	WithdrawAddress *types.Address
	Amount          *big.Int
}

func NewStakeWithdrawnEvent(contract *types.Address, account *types.Address, withdrawAddress *types.Address, amount *big.Int) *StakeWithdrawnEvent {
	return &StakeWithdrawnEvent{
		Contract:        contract,
		Account:         account,
		WithdrawAddress: withdrawAddress,
		Amount:          amount,
	}
}

// ExtractStakeWithdrawals pulls every StakeWithdrawn log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractStakeWithdrawals(logs []core.Log) ([]StakeWithdrawnEvent, error) {
	var events []StakeWithdrawnEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !stakeWithdrawnEvent.Matches(topic0) || len(log.Topics) != stakeWithdrawnEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractStakeWithdrawals: logs[%d]: %w", i, err)
		}
		vals, err := stakeWithdrawnEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractStakeWithdrawals: logs[%d]: %w", i, err)
		}
		account, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeWithdrawals: logs[%d]: unexpected decoded type for account: %T", i, vals[0])
		}
		withdrawAddress, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeWithdrawals: logs[%d]: unexpected decoded type for withdrawAddress: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractStakeWithdrawals: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		events = append(events, *NewStakeWithdrawnEvent(log.Address, account, withdrawAddress, amount))
	}
	return events, nil
}

// IgnoredInitCodeEvent is v0.9's IgnoredInitCode(bytes32 indexed userOpHash, address indexed sender, address unusedFactory), emitted instead of AA10 when the sender already has code.
type IgnoredInitCodeEvent struct {
	Contract      *types.Address
	UserOpHash    *types.Hash
	Sender        *types.Address
	UnusedFactory *types.Address
}

func NewIgnoredInitCodeEvent(contract *types.Address, userOpHash *types.Hash, sender *types.Address, unusedFactory *types.Address) *IgnoredInitCodeEvent {
	return &IgnoredInitCodeEvent{
		Contract:      contract,
		UserOpHash:    userOpHash,
		Sender:        sender,
		UnusedFactory: unusedFactory,
	}
}

// ExtractIgnoredInitCodes pulls every IgnoredInitCode log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractIgnoredInitCodes(logs []core.Log) ([]IgnoredInitCodeEvent, error) {
	var events []IgnoredInitCodeEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !ignoredInitCodeEvent.Matches(topic0) || len(log.Topics) != ignoredInitCodeEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractIgnoredInitCodes: logs[%d]: %w", i, err)
		}
		vals, err := ignoredInitCodeEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractIgnoredInitCodes: logs[%d]: %w", i, err)
		}
		userOpHashBytes, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractIgnoredInitCodes: logs[%d]: unexpected decoded type for userOpHash: %T", i, vals[0])
		}
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractIgnoredInitCodes: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		unusedFactory, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractIgnoredInitCodes: logs[%d]: unexpected decoded type for unusedFactory: %T", i, vals[2])
		}
		events = append(events, *NewIgnoredInitCodeEvent(log.Address, types.NewHashFromBytes(userOpHashBytes), sender, unusedFactory))
	}
	return events, nil
}

// EIP7702AccountInitializedEvent is v0.9's EIP7702AccountInitialized(bytes32 indexed userOpHash, address indexed sender, address indexed delegate), emitted when an op's EIP-7702 initCode runs.
type EIP7702AccountInitializedEvent struct {
	Contract   *types.Address
	UserOpHash *types.Hash
	Sender     *types.Address
	Delegate   *types.Address
}

func NewEIP7702AccountInitializedEvent(contract *types.Address, userOpHash *types.Hash, sender *types.Address, delegate *types.Address) *EIP7702AccountInitializedEvent {
	return &EIP7702AccountInitializedEvent{
		Contract:   contract,
		UserOpHash: userOpHash,
		Sender:     sender,
		Delegate:   delegate,
	}
}

// ExtractEIP7702AccountInitializations pulls every EIP7702AccountInitialized log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractEIP7702AccountInitializations(logs []core.Log) ([]EIP7702AccountInitializedEvent, error) {
	var events []EIP7702AccountInitializedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !eip7702AccountInitializedEvent.Matches(topic0) || len(log.Topics) != eip7702AccountInitializedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractEIP7702AccountInitializations: logs[%d]: %w", i, err)
		}
		vals, err := eip7702AccountInitializedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4337: extractEIP7702AccountInitializations: logs[%d]: %w", i, err)
		}
		userOpHashBytes, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractEIP7702AccountInitializations: logs[%d]: unexpected decoded type for userOpHash: %T", i, vals[0])
		}
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractEIP7702AccountInitializations: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		delegate, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4337: extractEIP7702AccountInitializations: logs[%d]: unexpected decoded type for delegate: %T", i, vals[2])
		}
		events = append(events, *NewEIP7702AccountInitializedEvent(log.Address, types.NewHashFromBytes(userOpHashBytes), sender, delegate))
	}
	return events, nil
}
