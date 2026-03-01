// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "forge-std/Script.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {AirdropVault} from "../AirdropVault.sol";

/**
 * 部署 AirdropVault，构造参数从 .env 读取：
 *   owner  = DEPLOY_ADDRESS
 *   signer = OPERATOR_PRIVATE_KEY 对应的地址（脚本内用 vm.addr 推导）
 *   token  = CBW_TOKEN_ADDRESS（CBW 代币合约地址，需已部署）
 */
contract Deploy is Script {
    function run() public {
        address owner = vm.envAddress("DEPLOY_ADDRESS");
        uint256 operatorKey = vm.envUint("OPERATOR_PRIVATE_KEY");
        address signer = vm.addr(operatorKey);
        address token = vm.envAddress("CBW_TOKEN_ADDRESS");

        vm.startBroadcast();

        AirdropVault vault = new AirdropVault(owner, signer, IERC20(token));

        vm.stopBroadcast();

        console.log("AirdropVault:", address(vault));
        console.log("Owner:      ", owner);
        console.log("Signer:     ", signer);
        console.log("CBW token:  ", token);
    }
}
