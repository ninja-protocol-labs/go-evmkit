// SPDX-License-Identifier: MIT
// go-evmkit test implementation: a VRF v2.5 consumer requesting through a coordinator subscription or the direct funding wrapper, paying native or LINK. Never deploy it outside a testnet.
pragma solidity ^0.8.19;

import {IVRFCoordinatorV2Plus} from "../interfaces/IVRFCoordinatorV2Plus.sol";
import {IVRFV2PlusWrapper} from "../interfaces/IVRFV2PlusWrapper.sol";
import {VRFV2PlusClient} from "../libraries/VRFV2PlusClient.sol";
import {LinkTokenInterface} from "../shared/LinkTokenInterface.sol";

contract VRFConsumerMock {
  IVRFCoordinatorV2Plus public immutable coordinator;
  IVRFV2PlusWrapper public immutable wrapper;
  LinkTokenInterface public immutable link;

  uint256 public lastRequestId;
  mapping(uint256 => bool) public fulfilled;
  mapping(uint256 => uint256[]) internal s_randomWords;

  event Requested(uint256 indexed requestId, bool direct, bool nativePayment);
  event Fulfilled(uint256 indexed requestId, address indexed from, uint256[] randomWords);

  error OnlyCoordinatorOrWrapper(address have);
  error OnlyLink(address have);

  constructor(address _coordinator, address _wrapper) {
    coordinator = IVRFCoordinatorV2Plus(_coordinator);
    wrapper = IVRFV2PlusWrapper(_wrapper);
    link = LinkTokenInterface(IVRFV2PlusWrapper(_wrapper).link());
  }

  function requestFromSubscription(
    bytes32 keyHash,
    uint256 subId,
    uint16 requestConfirmations,
    uint32 callbackGasLimit,
    uint32 numWords,
    bool nativePayment
  ) external returns (uint256 requestId) {
    requestId = coordinator.requestRandomWords(
      VRFV2PlusClient.RandomWordsRequest({
        keyHash: keyHash,
        subId: subId,
        requestConfirmations: requestConfirmations,
        callbackGasLimit: callbackGasLimit,
        numWords: numWords,
        extraArgs: VRFV2PlusClient._argsToBytes(VRFV2PlusClient.ExtraArgsV1({nativePayment: nativePayment}))
      })
    );
    lastRequestId = requestId;
    emit Requested(requestId, false, nativePayment);
  }

  function requestDirectNative(
    uint32 callbackGasLimit,
    uint16 requestConfirmations,
    uint32 numWords
  ) external payable returns (uint256 requestId) {
    requestId = wrapper.requestRandomWordsInNative{value: msg.value}(
      callbackGasLimit,
      requestConfirmations,
      numWords,
      VRFV2PlusClient._argsToBytes(VRFV2PlusClient.ExtraArgsV1({nativePayment: true}))
    );
    lastRequestId = requestId;
    emit Requested(requestId, true, true);
  }

  // LINK sent here with transferAndCall goes on whole to the wrapper with the same data, so the wrapper calls this contract back.
  function onTokenTransfer(address, uint256 amount, bytes calldata data) external {
    if (msg.sender != address(link)) {
      revert OnlyLink(msg.sender);
    }
    link.transferAndCall(address(wrapper), amount, data);
    uint256 requestId = wrapper.lastRequestId();
    lastRequestId = requestId;
    emit Requested(requestId, true, false);
  }

  function rawFulfillRandomWords(uint256 requestId, uint256[] calldata randomWords) external {
    if (msg.sender != address(coordinator) && msg.sender != address(wrapper)) {
      revert OnlyCoordinatorOrWrapper(msg.sender);
    }
    fulfilled[requestId] = true;
    s_randomWords[requestId] = randomWords;
    emit Fulfilled(requestId, msg.sender, randomWords);
  }

  function getRandomWords(uint256 requestId) external view returns (uint256[] memory) {
    return s_randomWords[requestId];
  }
}
