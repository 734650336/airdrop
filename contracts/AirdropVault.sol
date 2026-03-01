// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";

/**
 * 空投金库：用户直接与合约交互领取。
 * - 后端只负责签名授权，不发送链上交易。
 * - 用户调用 claim(to, amount, nonce, deadline, signature)，自己付 gas。
 * - owner：可 setSigner、deposit、withdraw（管理用）。
 * - signer：仅用于签发 claim 签名，不持有资产、不发送交易。
 */
contract AirdropVault is Ownable, EIP712 {
    address public signer;
    IERC20 public immutable token;

    /// @dev 防重放：后端每次签发用随机 nonce，同一签名只能用一次。业务上的「每人每天限领」由后端校验。
    mapping(uint256 => bool) public usedNonces;

    bytes32 private constant _CLAIM_TYPEHASH =
        keccak256("Claim(address to,uint256 amount,uint256 nonce,uint256 deadline)");

    event Claim(address indexed to, uint256 amount, uint256 nonce);
    event Withdraw(address indexed token, address indexed to, uint256 amount);
    event Deposit(address indexed token, address indexed from, uint256 amount);
    event SignerSet(address indexed previousSigner, address indexed newSigner);

    error TransferFailed();
    error InvalidSigner();
    error ClaimExpired();
    error NonceUsed();
    error InvalidSignature();

    constructor(address initialOwner, address initialSigner, IERC20 _token)
        Ownable(initialOwner)
        EIP712("AirdropVault", "1")
    {
        if (initialSigner == address(0)) revert InvalidSigner();
        signer = initialSigner;
        token = _token;
        emit SignerSet(address(0), initialSigner);
    }

    function setSigner(address newSigner) external onlyOwner {
        if (newSigner == address(0)) revert InvalidSigner();
        address previous = signer;
        signer = newSigner;
        emit SignerSet(previous, newSigner);
    }

    /**
     * 向金库存入 ERC20：调用前需先 approve(AirdropVault, amount)。
     */
    function deposit(IERC20 depositToken, uint256 amount) external {
        if (!depositToken.transferFrom(msg.sender, address(this), amount)) revert TransferFailed();
        emit Deposit(address(depositToken), msg.sender, amount);
    }

    /**
     * 管理用：owner 可提取任意 ERC20（如误存代币）。
     */
    function withdraw(IERC20 withdrawToken, address to, uint256 amount) external onlyOwner {
        if (!withdrawToken.transfer(to, amount)) revert TransferFailed();
        emit Withdraw(address(withdrawToken), to, amount);
    }

    /**
     * 用户领取空投：任何人可调用，需携带 signer 的有效签名。
     * @param signature 65 字节：r(32) || s(32) || v(1)
     */
    function claim(
        address to,
        uint256 amount,
        uint256 nonce,
        uint256 deadline,
        bytes calldata signature
    ) external {
        if (block.timestamp > deadline) revert ClaimExpired();
        if (usedNonces[nonce]) revert NonceUsed();

        bytes32 structHash = keccak256(abi.encode(_CLAIM_TYPEHASH, to, amount, nonce, deadline));
        bytes32 digest = _hashTypedDataV4(structHash);
        address recovered = ECDSA.recover(digest, signature);
        if (recovered != signer) revert InvalidSignature();

        usedNonces[nonce] = true;
        if (!token.transfer(to, amount)) revert TransferFailed();
        emit Claim(to, amount, nonce);
    }

    function balanceOf(IERC20 t) external view returns (uint256) {
        return t.balanceOf(address(this));
    }

    // solhint-disable-next-line func-name-mixedcase
    function DOMAIN_SEPARATOR() external view returns (bytes32) {
        return _domainSeparatorV4();
    }
}
