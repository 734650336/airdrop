// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";

/**
 * CBW 代币合约（ERC20）
 * - 名称: CBW，符号: CBW，精度: 18
 * - 初始供应: 10_000_000 CBW，在部署时铸造给 deployer
 * - owner 可 mint，用于空投补充
 */
contract CBW is ERC20, Ownable {
    constructor() ERC20("CBW", "CBW") Ownable(msg.sender) {
        _mint(msg.sender, 10_000_000 * (10 ** decimals()));
    }

    /**
     * 仅 owner 可铸造，用于空投或补充流动性
     */
    function mint(address to, uint256 amount) external onlyOwner {
        _mint(to, amount);
    }
}
