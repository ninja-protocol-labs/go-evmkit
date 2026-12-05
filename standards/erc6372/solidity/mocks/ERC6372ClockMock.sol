// SPDX-License-Identifier: MIT
// go-evmkit test implementation: an ERC-6372 clock in one of four modes, one deliberately inconsistent. Never deploy it outside a testnet.

pragma solidity ^0.8.24;

import {IERC6372} from "../interfaces/IERC6372.sol";
import {ERC6372Utils} from "../utils/ERC6372Utils.sol";
import {Time} from "../utils/Time.sol";

contract ERC6372ClockMock is IERC6372 {
    enum Mode {
        BlockNumber,
        Timestamp,
        BlockNumberFrom,
        Inconsistent
    }

    Mode private immutable _mode;
    string private _from;

    constructor(Mode mode_, string memory from_) {
        _mode = mode_;
        _from = from_;
    }

    function clock() public view returns (uint48) {
        if (_mode == Mode.Timestamp || _mode == Mode.Inconsistent) {
            return Time.timestamp();
        }
        return Time.blockNumber();
    }

    // solhint-disable-next-line func-name-mixedcase
    function CLOCK_MODE() public view returns (string memory) {
        if (_mode == Mode.Timestamp) {
            return ERC6372Utils.timestampClockMode(clock());
        }
        if (_mode == Mode.BlockNumberFrom) {
            return string.concat("mode=blocknumber&from=", _from);
        }
        return ERC6372Utils.blockNumberClockMode(clock());
    }
}
