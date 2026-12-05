// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC20Votes token anyone may mint or burn, on a block-number or timestamp ERC-6372 clock. Never deploy it outside a testnet.

pragma solidity ^0.8.24;

import {ERC20} from "../ERC20.sol";
import {ERC20Votes} from "../ERC20Votes.sol";
import {EIP712} from "../utils/EIP712.sol";
import {ERC6372Utils} from "../utils/ERC6372Utils.sol";
import {Time} from "../utils/Time.sol";

contract ERC5805TokenMock is ERC20Votes {
    bool private immutable _timestampClock;

    constructor(string memory name_, string memory symbol_, bool timestampClock_) ERC20(name_, symbol_) EIP712(name_, "1") {
        _timestampClock = timestampClock_;
    }

    function clock() public view override returns (uint48) {
        return _timestampClock ? Time.timestamp() : Time.blockNumber();
    }

    // solhint-disable-next-line func-name-mixedcase
    function CLOCK_MODE() public view override returns (string memory) {
        return _timestampClock ? ERC6372Utils.timestampClockMode(clock()) : ERC6372Utils.blockNumberClockMode(clock());
    }

    function mint(address to, uint256 amount) external {
        _mint(to, amount);
    }

    function burn(address from, uint256 amount) external {
        _burn(from, amount);
    }
}
