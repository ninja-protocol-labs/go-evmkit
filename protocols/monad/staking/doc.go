// Package staking is a client for the Monad staking precompile at 0x…1000, where delegators stake MON with validators by ID.
// Stake activates at the next epoch, undelegated stake waits in one of 256 withdrawal slots until its epoch passes, and rewards are claimed or compounded.
// Validator management calls are left out, and solidity/ holds the vendored IMonadStaking interface with its provenance.
package staking
