// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IAny2EVMMessageReceiver} from "../interfaces/IAny2EVMMessageReceiver.sol";
import {Client} from "../libraries/Client.sol";
import {IERC165} from "../deps/openzeppelin/utils/introspection/IERC165.sol";
import {IERC20} from "../deps/openzeppelin/token/ERC20/IERC20.sol";

/// @notice Test receiver that records every CCIP message the router hands it and lets its owner pull received tokens back.
contract CCIPReceiverMock is IAny2EVMMessageReceiver, IERC165 {
  error InvalidRouter(address router);
  error OnlyOwner(address caller);

  event MessageReceived(
    bytes32 indexed messageId,
    uint64 indexed sourceChainSelector,
    address sender,
    bytes data,
    address token,
    uint256 amount
  );

  address public immutable router;
  address public immutable owner;

  constructor(address _router, address _owner) {
    router = _router;
    owner = _owner;
  }

  function ccipReceive(Client.Any2EVMMessage calldata message) external override {
    if (msg.sender != router) revert InvalidRouter(msg.sender);
    address token;
    uint256 amount;
    if (message.destTokenAmounts.length > 0) {
      token = message.destTokenAmounts[0].token;
      amount = message.destTokenAmounts[0].amount;
    }
    emit MessageReceived(
      message.messageId, message.sourceChainSelector, abi.decode(message.sender, (address)), message.data, token, amount
    );
  }

  function withdraw(address token, address to) external {
    if (msg.sender != owner) revert OnlyOwner(msg.sender);
    IERC20(token).transfer(to, IERC20(token).balanceOf(address(this)));
  }

  function supportsInterface(bytes4 interfaceId) external pure override returns (bool) {
    return interfaceId == type(IAny2EVMMessageReceiver).interfaceId || interfaceId == type(IERC165).interfaceId;
  }
}
