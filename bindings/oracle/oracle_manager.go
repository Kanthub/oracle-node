// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package oracle

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// BN254G1Point is an auto generated low-level Go binding around an user-defined struct.
type BN254G1Point struct {
	X *big.Int
	Y *big.Int
}

// BN254G2Point is an auto generated low-level Go binding around an user-defined struct.
type BN254G2Point struct {
	X [2]*big.Int
	Y [2]*big.Int
}

// IBLSApkRegistryOracleNonSignerAndSignature is an auto generated low-level Go binding around an user-defined struct.
type IBLSApkRegistryOracleNonSignerAndSignature struct {
	NonSignerPubkeys []BN254G1Point
	ApkG2            BN254G2Point
	Sigma            BN254G1Point
	TotalStake       *big.Int
}

// IOracleManagerOracleBatch is an auto generated low-level Go binding around an user-defined struct.
type IOracleManagerOracleBatch struct {
	SymbolPrice string
	BlockHash   [32]byte
	BlockNumber *big.Int
	MsgHash     [32]byte
}

// OracleManagerMetaData contains all meta data concerning the OracleManager contract.
var OracleManagerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOrRemoveOperatorWhitelist\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"isAdd\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"oraclePod\",\"type\":\"address\",\"internalType\":\"contractIOraclePod\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"aggregatorAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"blsApkRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIBLSApkRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"confirmBatchId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deRegisterOperator\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fillSymbolPriceWithSignature\",\"inputs\":[{\"name\":\"oraclePod\",\"type\":\"address\",\"internalType\":\"contractIOraclePod\"},{\"name\":\"oracleBatch\",\"type\":\"tuple\",\"internalType\":\"structIOracleManager.OracleBatch\",\"components\":[{\"name\":\"symbolPrice\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"blockHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"blockNumber\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"msgHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"oracleNonSignerAndSignature\",\"type\":\"tuple\",\"internalType\":\"structIBLSApkRegistry.OracleNonSignerAndSignature\",\"components\":[{\"name\":\"nonSignerPubkeys\",\"type\":\"tuple[]\",\"internalType\":\"structBN254.G1Point[]\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"apkG2\",\"type\":\"tuple\",\"internalType\":\"structBN254.G2Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"},{\"name\":\"Y\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"}]},{\"name\":\"sigma\",\"type\":\"tuple\",\"internalType\":\"structBN254.G1Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"totalStake\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_blsApkRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"operatorWhitelist\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"podIsWhitelistedForFill\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIOraclePod\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerOperator\",\"inputs\":[{\"name\":\"nodeUrl\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"oraclePod\",\"type\":\"address\",\"internalType\":\"contractIOraclePod\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAggregatorAddress\",\"inputs\":[{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorDeRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"nodeUrl\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OraclePodAddedToFillWhitelist\",\"inputs\":[{\"name\":\"oralePod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"contractIOraclePod\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OraclePodRemoveToFillWhitelist\",\"inputs\":[{\"name\":\"oralePod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"contractIOraclePod\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VerifyOracleSig\",\"inputs\":[{\"name\":\"batchId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"totalStaking\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"signatoryRecordHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"marketPrice\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801561001057600080fd5b5061001961001e565b6100d0565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a00805468010000000000000000900460ff161561006e5760405163f92ee8a960e01b815260040160405180910390fd5b80546001600160401b03908116146100cd5780546001600160401b0319166001600160401b0390811782556040519081527fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d29060200160405180910390a15b50565b6112ec806100df6000396000f3fe608060405234801561001057600080fd5b50600436106101005760003560e01c80638da5cb5b11610097578063c0c53b8b11610066578063c0c53b8b14610233578063e03c863214610246578063f2fde38b14610269578063fa5db51b1461027c57600080fd5b80638da5cb5b146101d5578063a2a2111614610205578063b9a0634d14610218578063bc5db18e1461022057600080fd5b80635df45946116100d35780635df4594614610190578063715018a6146101a35780637943b99f146101ab5780638c76d2bd146101be57600080fd5b8063097c4af114610105578063380bbe531461011a5780633fd407d41461014a57806347b324481461017d575b600080fd5b610118610113366004610bb0565b61028f565b005b60025461012d906001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b61016d610158366004610c37565b60036020526000908152604090205460ff1681565b6040519015158152602001610141565b61011861018b366004610c37565b61036b565b60005461012d906001600160a01b031681565b610118610411565b6101186101b9366004610c37565b610425565b6101c760015481565b604051908152602001610141565b7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300546001600160a01b031661012d565b610118610213366004610c37565b6104aa565b610118610525565b61011861022e366004610dae565b6105e7565b610118610241366004610ef8565b610829565b61016d610254366004610c37565b60046020526000908152604090205460ff1681565b610118610277366004610c37565b610973565b61011861028a366004610f43565b6109b1565b3360009081526004602052604090205460ff166102c75760405162461bcd60e51b81526004016102be90610f81565b60405180910390fd5b6000546040516303682a4560e41b81523360048201526001600160a01b0390911690633682a45090602401600060405180830381600087803b15801561030c57600080fd5b505af1158015610320573d6000803e3d6000fd5b50505050336001600160a01b03167f11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805838360405161035f929190610ff4565b60405180910390a25050565b610373610a82565b6001600160a01b0381166103ef5760405162461bcd60e51b815260206004820152603e60248201527f4f7261636c654d616e616765722e61646441676772656761746f723a2061676760448201527f72656761746f72416464726573732061646472657373206973207a65726f000060648201526084016102be565b600280546001600160a01b0319166001600160a01b0392909216919091179055565b610419610a82565b6104236000610add565b565b6002546001600160a01b0316331461044f5760405162461bcd60e51b81526004016102be90611023565b6001600160a01b038116600081815260036020908152604091829020805460ff1916600117905590519182527f7da7409f8db3ec60d78c584483d3becc82a2c4891002c9eb6d4d41f2983f46f391015b60405180910390a150565b6002546001600160a01b031633146104d45760405162461bcd60e51b81526004016102be90611023565b6001600160a01b038116600081815260036020908152604091829020805460ff1916905590519182527f760913fd095411dc9e223313517b8b336ac92746a9efaf1760ce1b4590bb45b9910161049f565b3360009081526004602052604090205460ff166105545760405162461bcd60e51b81526004016102be90610f81565b600054604051636c67cc6560e11b81523360048201526001600160a01b039091169063d8cf98ca90602401600060405180830381600087803b15801561059957600080fd5b505af11580156105ad573d6000803e3d6000fd5b50506040513381527fb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d739250602001905060405180910390a1565b6002546001600160a01b031633146106115760405162461bcd60e51b81526004016102be90611023565b6001600160a01b038316600090815260036020526040902054839060ff166106ac5760405162461bcd60e51b815260206004820152604260248201527f4f7261636c654d616e616765722e6f6e6c79506f6457686974656c697374656460448201527f466f7246696c6c3a206f7261636c65506f64206e6f742077686974656c697374606482015261195960f21b608482015260a4016102be565b600080546040805163063dfbcb60e21b815283926001600160a01b0316916318f7ef2c916106e99160608a013591908a01359089906004016110d8565b6040805180830381865afa158015610705573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906107299190611195565b9092509050600061073a86806111b9565b8080601f01602080910402602001604051908101604052809392919081815260200183838082843760009201919091525050604051630a2ee61b60e21b8152929350506001600160a01b038916916328bb986c915061079d90849060040161124d565b600060405180830381600087803b1580156107b757600080fd5b505af11580156107cb573d6000803e3d6000fd5b5050600180547f2f8b976598490503c5965cf40bc6629717a2aa0b1c5be9b4b4d6570a9dc6a80e93509150600061080183611260565b919050558484846040516108189493929190611287565b60405180910390a150505050505050565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a008054600160401b810460ff16159067ffffffffffffffff1660008115801561086f5750825b905060008267ffffffffffffffff16600114801561088c5750303b155b90508115801561089a575080155b156108b85760405163f92ee8a960e01b815260040160405180910390fd5b845467ffffffffffffffff1916600117855583156108e257845460ff60401b1916600160401b1785555b6108eb88610b4e565b6108f488610add565b600080546001600160a01b03808a166001600160a01b031992831617835560028054918a1691909216179055600155831561096957845460ff60401b19168555604051600181527fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d29060200160405180910390a15b5050505050505050565b61097b610a82565b6001600160a01b0381166109a557604051631e4fbdf760e01b8152600060048201526024016102be565b6109ae81610add565b50565b6002546001600160a01b031633146109db5760405162461bcd60e51b81526004016102be90611023565b6001600160a01b038216610a575760405162461bcd60e51b815260206004820152603c60248201527f4f7261636c654d616e616765722e6164644f70657261746f7257686974656c6960448201527f73743a206f70657261746f722061646472657373206973207a65726f0000000060648201526084016102be565b6001600160a01b03919091166000908152600460205260409020805460ff1916911515919091179055565b33610ab47f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300546001600160a01b031690565b6001600160a01b0316146104235760405163118cdaa760e01b81523360048201526024016102be565b7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c19930080546001600160a01b031981166001600160a01b03848116918217845560405192169182907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e090600090a3505050565b610b56610b5f565b6109ae81610ba8565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a0054600160401b900460ff1661042357604051631afcd79f60e31b815260040160405180910390fd5b61097b610b5f565b60008060208385031215610bc357600080fd5b823567ffffffffffffffff80821115610bdb57600080fd5b818501915085601f830112610bef57600080fd5b813581811115610bfe57600080fd5b866020828501011115610c1057600080fd5b60209290920196919550909350505050565b6001600160a01b03811681146109ae57600080fd5b600060208284031215610c4957600080fd5b8135610c5481610c22565b9392505050565b634e487b7160e01b600052604160045260246000fd5b6040805190810167ffffffffffffffff81118282101715610c9457610c94610c5b565b60405290565b6040516080810167ffffffffffffffff81118282101715610c9457610c94610c5b565b604051601f8201601f1916810167ffffffffffffffff81118282101715610ce657610ce6610c5b565b604052919050565b600060408284031215610d0057600080fd5b610d08610c71565b9050813581526020820135602082015292915050565b600082601f830112610d2f57600080fd5b610d37610c71565b806040840185811115610d4957600080fd5b845b81811015610d63578035845260209384019301610d4b565b509095945050505050565b600060808284031215610d8057600080fd5b610d88610c71565b9050610d948383610d1e565b8152610da38360408401610d1e565b602082015292915050565b600080600060608486031215610dc357600080fd5b8335610dce81610c22565b925060208481013567ffffffffffffffff80821115610dec57600080fd5b9086019060808289031215610e0057600080fd5b9093506040908682013581811115610e1757600080fd5b8701610100818a031215610e2a57600080fd5b610e32610c9a565b813583811115610e4157600080fd5b8201601f81018b13610e5257600080fd5b803584811115610e6457610e64610c5b565b610e72878260051b01610cbd565b818152878101955060069190911b82018701908c821115610e9257600080fd5b918701915b81831015610eb857610ea98d84610cee565b86529487019491860191610e97565b835250610ec990508a838701610d6e565b85820152610eda8a60a08401610cee565b604082015260e0820135606082015280955050505050509250925092565b600080600060608486031215610f0d57600080fd5b8335610f1881610c22565b92506020840135610f2881610c22565b91506040840135610f3881610c22565b809150509250925092565b60008060408385031215610f5657600080fd5b8235610f6181610c22565b915060208301358015158114610f7657600080fd5b809150509250929050565b6020808252604d908201527f4f7261636c654d616e616765722e72656769737465724f70657261746f723a2060408201527f7468697320616464726573732068617665206e6f74207065726d697373696f6e60608201526c0103a37903932b3b4b9ba32b91609d1b608082015260a00190565b60208152816020820152818360408301376000818301604090810191909152601f909201601f19160101919050565b60208082526044908201527f4f7261636c654d616e616765722e6f6e6c794f7261636c6557686974654c697360408201527f744d616e616765723a206e6f74207468652061676772656761746f72206164646060820152637265737360e01b608082015260a00190565b8060005b60028110156110b0578151845260209384019390910190600101611091565b50505050565b6110c182825161108d565b60208101516110d3604084018261108d565b505050565b838152600060208460208401526040606060408501526101608401855161010080606088015282825180855261018089019150602084019450600093505b808410156111475761113382865180518252602090810151910152565b938601936001939093019290850190611116565b506020890151955061115c60808901876110b6565b604089015195506111798289018780518252602090810151910152565b6060890151610140890152809650505050505050949350505050565b600080604083850312156111a857600080fd5b505080516020909101519092909150565b6000808335601e198436030181126111d057600080fd5b83018035915067ffffffffffffffff8211156111eb57600080fd5b60200191503681900382131561120057600080fd5b9250929050565b6000815180845260005b8181101561122d57602081850181015186830182015201611211565b506000602082860101526020601f19601f83011685010191505092915050565b602081526000610c546020830184611207565b60006001820161128057634e487b7160e01b600052601160045260246000fd5b5060010190565b8481528360208201528260408201526080606082015260006112ac6080830184611207565b969550505050505056fea2646970667358221220c1a999383f0946aedef91a8e4bd13bc6b0ee7bb501ea2ad900e46c152887975164736f6c63430008160033",
}

// OracleManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use OracleManagerMetaData.ABI instead.
var OracleManagerABI = OracleManagerMetaData.ABI

// OracleManagerBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use OracleManagerMetaData.Bin instead.
var OracleManagerBin = OracleManagerMetaData.Bin

// DeployOracleManager deploys a new Ethereum contract, binding an instance of OracleManager to it.
func DeployOracleManager(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *OracleManager, error) {
	parsed, err := OracleManagerMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(OracleManagerBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &OracleManager{OracleManagerCaller: OracleManagerCaller{contract: contract}, OracleManagerTransactor: OracleManagerTransactor{contract: contract}, OracleManagerFilterer: OracleManagerFilterer{contract: contract}}, nil
}

// OracleManager is an auto generated Go binding around an Ethereum contract.
type OracleManager struct {
	OracleManagerCaller     // Read-only binding to the contract
	OracleManagerTransactor // Write-only binding to the contract
	OracleManagerFilterer   // Log filterer for contract events
}

// OracleManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type OracleManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OracleManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OracleManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OracleManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OracleManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OracleManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OracleManagerSession struct {
	Contract     *OracleManager    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// OracleManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OracleManagerCallerSession struct {
	Contract *OracleManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// OracleManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OracleManagerTransactorSession struct {
	Contract     *OracleManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// OracleManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type OracleManagerRaw struct {
	Contract *OracleManager // Generic contract binding to access the raw methods on
}

// OracleManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OracleManagerCallerRaw struct {
	Contract *OracleManagerCaller // Generic read-only contract binding to access the raw methods on
}

// OracleManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OracleManagerTransactorRaw struct {
	Contract *OracleManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOracleManager creates a new instance of OracleManager, bound to a specific deployed contract.
func NewOracleManager(address common.Address, backend bind.ContractBackend) (*OracleManager, error) {
	contract, err := bindOracleManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &OracleManager{OracleManagerCaller: OracleManagerCaller{contract: contract}, OracleManagerTransactor: OracleManagerTransactor{contract: contract}, OracleManagerFilterer: OracleManagerFilterer{contract: contract}}, nil
}

// NewOracleManagerCaller creates a new read-only instance of OracleManager, bound to a specific deployed contract.
func NewOracleManagerCaller(address common.Address, caller bind.ContractCaller) (*OracleManagerCaller, error) {
	contract, err := bindOracleManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OracleManagerCaller{contract: contract}, nil
}

// NewOracleManagerTransactor creates a new write-only instance of OracleManager, bound to a specific deployed contract.
func NewOracleManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*OracleManagerTransactor, error) {
	contract, err := bindOracleManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OracleManagerTransactor{contract: contract}, nil
}

// NewOracleManagerFilterer creates a new log filterer instance of OracleManager, bound to a specific deployed contract.
func NewOracleManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*OracleManagerFilterer, error) {
	contract, err := bindOracleManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OracleManagerFilterer{contract: contract}, nil
}

// bindOracleManager binds a generic wrapper to an already deployed contract.
func bindOracleManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OracleManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OracleManager *OracleManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OracleManager.Contract.OracleManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OracleManager *OracleManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OracleManager.Contract.OracleManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OracleManager *OracleManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OracleManager.Contract.OracleManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OracleManager *OracleManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OracleManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OracleManager *OracleManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OracleManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OracleManager *OracleManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OracleManager.Contract.contract.Transact(opts, method, params...)
}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_OracleManager *OracleManagerCaller) AggregatorAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OracleManager.contract.Call(opts, &out, "aggregatorAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_OracleManager *OracleManagerSession) AggregatorAddress() (common.Address, error) {
	return _OracleManager.Contract.AggregatorAddress(&_OracleManager.CallOpts)
}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_OracleManager *OracleManagerCallerSession) AggregatorAddress() (common.Address, error) {
	return _OracleManager.Contract.AggregatorAddress(&_OracleManager.CallOpts)
}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_OracleManager *OracleManagerCaller) BlsApkRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OracleManager.contract.Call(opts, &out, "blsApkRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_OracleManager *OracleManagerSession) BlsApkRegistry() (common.Address, error) {
	return _OracleManager.Contract.BlsApkRegistry(&_OracleManager.CallOpts)
}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_OracleManager *OracleManagerCallerSession) BlsApkRegistry() (common.Address, error) {
	return _OracleManager.Contract.BlsApkRegistry(&_OracleManager.CallOpts)
}

// ConfirmBatchId is a free data retrieval call binding the contract method 0x8c76d2bd.
//
// Solidity: function confirmBatchId() view returns(uint256)
func (_OracleManager *OracleManagerCaller) ConfirmBatchId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OracleManager.contract.Call(opts, &out, "confirmBatchId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConfirmBatchId is a free data retrieval call binding the contract method 0x8c76d2bd.
//
// Solidity: function confirmBatchId() view returns(uint256)
func (_OracleManager *OracleManagerSession) ConfirmBatchId() (*big.Int, error) {
	return _OracleManager.Contract.ConfirmBatchId(&_OracleManager.CallOpts)
}

// ConfirmBatchId is a free data retrieval call binding the contract method 0x8c76d2bd.
//
// Solidity: function confirmBatchId() view returns(uint256)
func (_OracleManager *OracleManagerCallerSession) ConfirmBatchId() (*big.Int, error) {
	return _OracleManager.Contract.ConfirmBatchId(&_OracleManager.CallOpts)
}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_OracleManager *OracleManagerCaller) OperatorWhitelist(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _OracleManager.contract.Call(opts, &out, "operatorWhitelist", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_OracleManager *OracleManagerSession) OperatorWhitelist(arg0 common.Address) (bool, error) {
	return _OracleManager.Contract.OperatorWhitelist(&_OracleManager.CallOpts, arg0)
}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_OracleManager *OracleManagerCallerSession) OperatorWhitelist(arg0 common.Address) (bool, error) {
	return _OracleManager.Contract.OperatorWhitelist(&_OracleManager.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OracleManager *OracleManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OracleManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OracleManager *OracleManagerSession) Owner() (common.Address, error) {
	return _OracleManager.Contract.Owner(&_OracleManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OracleManager *OracleManagerCallerSession) Owner() (common.Address, error) {
	return _OracleManager.Contract.Owner(&_OracleManager.CallOpts)
}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_OracleManager *OracleManagerCaller) PodIsWhitelistedForFill(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _OracleManager.contract.Call(opts, &out, "podIsWhitelistedForFill", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_OracleManager *OracleManagerSession) PodIsWhitelistedForFill(arg0 common.Address) (bool, error) {
	return _OracleManager.Contract.PodIsWhitelistedForFill(&_OracleManager.CallOpts, arg0)
}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_OracleManager *OracleManagerCallerSession) PodIsWhitelistedForFill(arg0 common.Address) (bool, error) {
	return _OracleManager.Contract.PodIsWhitelistedForFill(&_OracleManager.CallOpts, arg0)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_OracleManager *OracleManagerTransactor) AddOrRemoveOperatorWhitelist(opts *bind.TransactOpts, operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "addOrRemoveOperatorWhitelist", operator, isAdd)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_OracleManager *OracleManagerSession) AddOrRemoveOperatorWhitelist(operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _OracleManager.Contract.AddOrRemoveOperatorWhitelist(&_OracleManager.TransactOpts, operator, isAdd)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_OracleManager *OracleManagerTransactorSession) AddOrRemoveOperatorWhitelist(operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _OracleManager.Contract.AddOrRemoveOperatorWhitelist(&_OracleManager.TransactOpts, operator, isAdd)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address oraclePod) returns()
func (_OracleManager *OracleManagerTransactor) AddOraclePodToFillWhitelist(opts *bind.TransactOpts, oraclePod common.Address) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "addOraclePodToFillWhitelist", oraclePod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address oraclePod) returns()
func (_OracleManager *OracleManagerSession) AddOraclePodToFillWhitelist(oraclePod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.AddOraclePodToFillWhitelist(&_OracleManager.TransactOpts, oraclePod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address oraclePod) returns()
func (_OracleManager *OracleManagerTransactorSession) AddOraclePodToFillWhitelist(oraclePod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.AddOraclePodToFillWhitelist(&_OracleManager.TransactOpts, oraclePod)
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_OracleManager *OracleManagerTransactor) DeRegisterOperator(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "deRegisterOperator")
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_OracleManager *OracleManagerSession) DeRegisterOperator() (*types.Transaction, error) {
	return _OracleManager.Contract.DeRegisterOperator(&_OracleManager.TransactOpts)
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_OracleManager *OracleManagerTransactorSession) DeRegisterOperator() (*types.Transaction, error) {
	return _OracleManager.Contract.DeRegisterOperator(&_OracleManager.TransactOpts)
}

// FillSymbolPriceWithSignature is a paid mutator transaction binding the contract method 0xbc5db18e.
//
// Solidity: function fillSymbolPriceWithSignature(address oraclePod, (string,bytes32,uint256,bytes32) oracleBatch, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_OracleManager *OracleManagerTransactor) FillSymbolPriceWithSignature(opts *bind.TransactOpts, oraclePod common.Address, oracleBatch IOracleManagerOracleBatch, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "fillSymbolPriceWithSignature", oraclePod, oracleBatch, oracleNonSignerAndSignature)
}

// FillSymbolPriceWithSignature is a paid mutator transaction binding the contract method 0xbc5db18e.
//
// Solidity: function fillSymbolPriceWithSignature(address oraclePod, (string,bytes32,uint256,bytes32) oracleBatch, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_OracleManager *OracleManagerSession) FillSymbolPriceWithSignature(oraclePod common.Address, oracleBatch IOracleManagerOracleBatch, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _OracleManager.Contract.FillSymbolPriceWithSignature(&_OracleManager.TransactOpts, oraclePod, oracleBatch, oracleNonSignerAndSignature)
}

// FillSymbolPriceWithSignature is a paid mutator transaction binding the contract method 0xbc5db18e.
//
// Solidity: function fillSymbolPriceWithSignature(address oraclePod, (string,bytes32,uint256,bytes32) oracleBatch, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_OracleManager *OracleManagerTransactorSession) FillSymbolPriceWithSignature(oraclePod common.Address, oracleBatch IOracleManagerOracleBatch, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _OracleManager.Contract.FillSymbolPriceWithSignature(&_OracleManager.TransactOpts, oraclePod, oracleBatch, oracleNonSignerAndSignature)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_OracleManager *OracleManagerTransactor) Initialize(opts *bind.TransactOpts, _initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "initialize", _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_OracleManager *OracleManagerSession) Initialize(_initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.Initialize(&_OracleManager.TransactOpts, _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_OracleManager *OracleManagerTransactorSession) Initialize(_initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.Initialize(&_OracleManager.TransactOpts, _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_OracleManager *OracleManagerTransactor) RegisterOperator(opts *bind.TransactOpts, nodeUrl string) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "registerOperator", nodeUrl)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_OracleManager *OracleManagerSession) RegisterOperator(nodeUrl string) (*types.Transaction, error) {
	return _OracleManager.Contract.RegisterOperator(&_OracleManager.TransactOpts, nodeUrl)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_OracleManager *OracleManagerTransactorSession) RegisterOperator(nodeUrl string) (*types.Transaction, error) {
	return _OracleManager.Contract.RegisterOperator(&_OracleManager.TransactOpts, nodeUrl)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address oraclePod) returns()
func (_OracleManager *OracleManagerTransactor) RemoveOraclePodToFillWhitelist(opts *bind.TransactOpts, oraclePod common.Address) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "removeOraclePodToFillWhitelist", oraclePod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address oraclePod) returns()
func (_OracleManager *OracleManagerSession) RemoveOraclePodToFillWhitelist(oraclePod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.RemoveOraclePodToFillWhitelist(&_OracleManager.TransactOpts, oraclePod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address oraclePod) returns()
func (_OracleManager *OracleManagerTransactorSession) RemoveOraclePodToFillWhitelist(oraclePod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.RemoveOraclePodToFillWhitelist(&_OracleManager.TransactOpts, oraclePod)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OracleManager *OracleManagerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OracleManager *OracleManagerSession) RenounceOwnership() (*types.Transaction, error) {
	return _OracleManager.Contract.RenounceOwnership(&_OracleManager.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OracleManager *OracleManagerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _OracleManager.Contract.RenounceOwnership(&_OracleManager.TransactOpts)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_OracleManager *OracleManagerTransactor) SetAggregatorAddress(opts *bind.TransactOpts, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "setAggregatorAddress", _aggregatorAddress)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_OracleManager *OracleManagerSession) SetAggregatorAddress(_aggregatorAddress common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.SetAggregatorAddress(&_OracleManager.TransactOpts, _aggregatorAddress)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_OracleManager *OracleManagerTransactorSession) SetAggregatorAddress(_aggregatorAddress common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.SetAggregatorAddress(&_OracleManager.TransactOpts, _aggregatorAddress)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OracleManager *OracleManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OracleManager *OracleManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.TransferOwnership(&_OracleManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OracleManager *OracleManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.TransferOwnership(&_OracleManager.TransactOpts, newOwner)
}

// OracleManagerInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the OracleManager contract.
type OracleManagerInitializedIterator struct {
	Event *OracleManagerInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *OracleManagerInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(OracleManagerInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *OracleManagerInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerInitialized represents a Initialized event raised by the OracleManager contract.
type OracleManagerInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_OracleManager *OracleManagerFilterer) FilterInitialized(opts *bind.FilterOpts) (*OracleManagerInitializedIterator, error) {

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &OracleManagerInitializedIterator{contract: _OracleManager.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_OracleManager *OracleManagerFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *OracleManagerInitialized) (event.Subscription, error) {

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerInitialized)
				if err := _OracleManager.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_OracleManager *OracleManagerFilterer) ParseInitialized(log types.Log) (*OracleManagerInitialized, error) {
	event := new(OracleManagerInitialized)
	if err := _OracleManager.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleManagerOperatorDeRegisteredIterator is returned from FilterOperatorDeRegistered and is used to iterate over the raw logs and unpacked data for OperatorDeRegistered events raised by the OracleManager contract.
type OracleManagerOperatorDeRegisteredIterator struct {
	Event *OracleManagerOperatorDeRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *OracleManagerOperatorDeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerOperatorDeRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(OracleManagerOperatorDeRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *OracleManagerOperatorDeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerOperatorDeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerOperatorDeRegistered represents a OperatorDeRegistered event raised by the OracleManager contract.
type OracleManagerOperatorDeRegistered struct {
	Operator common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOperatorDeRegistered is a free log retrieval operation binding the contract event 0xb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d73.
//
// Solidity: event OperatorDeRegistered(address operator)
func (_OracleManager *OracleManagerFilterer) FilterOperatorDeRegistered(opts *bind.FilterOpts) (*OracleManagerOperatorDeRegisteredIterator, error) {

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "OperatorDeRegistered")
	if err != nil {
		return nil, err
	}
	return &OracleManagerOperatorDeRegisteredIterator{contract: _OracleManager.contract, event: "OperatorDeRegistered", logs: logs, sub: sub}, nil
}

// WatchOperatorDeRegistered is a free log subscription operation binding the contract event 0xb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d73.
//
// Solidity: event OperatorDeRegistered(address operator)
func (_OracleManager *OracleManagerFilterer) WatchOperatorDeRegistered(opts *bind.WatchOpts, sink chan<- *OracleManagerOperatorDeRegistered) (event.Subscription, error) {

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "OperatorDeRegistered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerOperatorDeRegistered)
				if err := _OracleManager.contract.UnpackLog(event, "OperatorDeRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOperatorDeRegistered is a log parse operation binding the contract event 0xb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d73.
//
// Solidity: event OperatorDeRegistered(address operator)
func (_OracleManager *OracleManagerFilterer) ParseOperatorDeRegistered(log types.Log) (*OracleManagerOperatorDeRegistered, error) {
	event := new(OracleManagerOperatorDeRegistered)
	if err := _OracleManager.contract.UnpackLog(event, "OperatorDeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleManagerOperatorRegisteredIterator is returned from FilterOperatorRegistered and is used to iterate over the raw logs and unpacked data for OperatorRegistered events raised by the OracleManager contract.
type OracleManagerOperatorRegisteredIterator struct {
	Event *OracleManagerOperatorRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *OracleManagerOperatorRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerOperatorRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(OracleManagerOperatorRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *OracleManagerOperatorRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerOperatorRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerOperatorRegistered represents a OperatorRegistered event raised by the OracleManager contract.
type OracleManagerOperatorRegistered struct {
	Operator common.Address
	NodeUrl  string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOperatorRegistered is a free log retrieval operation binding the contract event 0x11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805.
//
// Solidity: event OperatorRegistered(address indexed operator, string nodeUrl)
func (_OracleManager *OracleManagerFilterer) FilterOperatorRegistered(opts *bind.FilterOpts, operator []common.Address) (*OracleManagerOperatorRegisteredIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "OperatorRegistered", operatorRule)
	if err != nil {
		return nil, err
	}
	return &OracleManagerOperatorRegisteredIterator{contract: _OracleManager.contract, event: "OperatorRegistered", logs: logs, sub: sub}, nil
}

// WatchOperatorRegistered is a free log subscription operation binding the contract event 0x11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805.
//
// Solidity: event OperatorRegistered(address indexed operator, string nodeUrl)
func (_OracleManager *OracleManagerFilterer) WatchOperatorRegistered(opts *bind.WatchOpts, sink chan<- *OracleManagerOperatorRegistered, operator []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "OperatorRegistered", operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerOperatorRegistered)
				if err := _OracleManager.contract.UnpackLog(event, "OperatorRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOperatorRegistered is a log parse operation binding the contract event 0x11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805.
//
// Solidity: event OperatorRegistered(address indexed operator, string nodeUrl)
func (_OracleManager *OracleManagerFilterer) ParseOperatorRegistered(log types.Log) (*OracleManagerOperatorRegistered, error) {
	event := new(OracleManagerOperatorRegistered)
	if err := _OracleManager.contract.UnpackLog(event, "OperatorRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleManagerOraclePodAddedToFillWhitelistIterator is returned from FilterOraclePodAddedToFillWhitelist and is used to iterate over the raw logs and unpacked data for OraclePodAddedToFillWhitelist events raised by the OracleManager contract.
type OracleManagerOraclePodAddedToFillWhitelistIterator struct {
	Event *OracleManagerOraclePodAddedToFillWhitelist // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *OracleManagerOraclePodAddedToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerOraclePodAddedToFillWhitelist)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(OracleManagerOraclePodAddedToFillWhitelist)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *OracleManagerOraclePodAddedToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerOraclePodAddedToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerOraclePodAddedToFillWhitelist represents a OraclePodAddedToFillWhitelist event raised by the OracleManager contract.
type OracleManagerOraclePodAddedToFillWhitelist struct {
	OralePod common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOraclePodAddedToFillWhitelist is a free log retrieval operation binding the contract event 0x7da7409f8db3ec60d78c584483d3becc82a2c4891002c9eb6d4d41f2983f46f3.
//
// Solidity: event OraclePodAddedToFillWhitelist(address oralePod)
func (_OracleManager *OracleManagerFilterer) FilterOraclePodAddedToFillWhitelist(opts *bind.FilterOpts) (*OracleManagerOraclePodAddedToFillWhitelistIterator, error) {

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "OraclePodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &OracleManagerOraclePodAddedToFillWhitelistIterator{contract: _OracleManager.contract, event: "OraclePodAddedToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchOraclePodAddedToFillWhitelist is a free log subscription operation binding the contract event 0x7da7409f8db3ec60d78c584483d3becc82a2c4891002c9eb6d4d41f2983f46f3.
//
// Solidity: event OraclePodAddedToFillWhitelist(address oralePod)
func (_OracleManager *OracleManagerFilterer) WatchOraclePodAddedToFillWhitelist(opts *bind.WatchOpts, sink chan<- *OracleManagerOraclePodAddedToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "OraclePodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerOraclePodAddedToFillWhitelist)
				if err := _OracleManager.contract.UnpackLog(event, "OraclePodAddedToFillWhitelist", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOraclePodAddedToFillWhitelist is a log parse operation binding the contract event 0x7da7409f8db3ec60d78c584483d3becc82a2c4891002c9eb6d4d41f2983f46f3.
//
// Solidity: event OraclePodAddedToFillWhitelist(address oralePod)
func (_OracleManager *OracleManagerFilterer) ParseOraclePodAddedToFillWhitelist(log types.Log) (*OracleManagerOraclePodAddedToFillWhitelist, error) {
	event := new(OracleManagerOraclePodAddedToFillWhitelist)
	if err := _OracleManager.contract.UnpackLog(event, "OraclePodAddedToFillWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleManagerOraclePodRemoveToFillWhitelistIterator is returned from FilterOraclePodRemoveToFillWhitelist and is used to iterate over the raw logs and unpacked data for OraclePodRemoveToFillWhitelist events raised by the OracleManager contract.
type OracleManagerOraclePodRemoveToFillWhitelistIterator struct {
	Event *OracleManagerOraclePodRemoveToFillWhitelist // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *OracleManagerOraclePodRemoveToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerOraclePodRemoveToFillWhitelist)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(OracleManagerOraclePodRemoveToFillWhitelist)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *OracleManagerOraclePodRemoveToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerOraclePodRemoveToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerOraclePodRemoveToFillWhitelist represents a OraclePodRemoveToFillWhitelist event raised by the OracleManager contract.
type OracleManagerOraclePodRemoveToFillWhitelist struct {
	OralePod common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOraclePodRemoveToFillWhitelist is a free log retrieval operation binding the contract event 0x760913fd095411dc9e223313517b8b336ac92746a9efaf1760ce1b4590bb45b9.
//
// Solidity: event OraclePodRemoveToFillWhitelist(address oralePod)
func (_OracleManager *OracleManagerFilterer) FilterOraclePodRemoveToFillWhitelist(opts *bind.FilterOpts) (*OracleManagerOraclePodRemoveToFillWhitelistIterator, error) {

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "OraclePodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &OracleManagerOraclePodRemoveToFillWhitelistIterator{contract: _OracleManager.contract, event: "OraclePodRemoveToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchOraclePodRemoveToFillWhitelist is a free log subscription operation binding the contract event 0x760913fd095411dc9e223313517b8b336ac92746a9efaf1760ce1b4590bb45b9.
//
// Solidity: event OraclePodRemoveToFillWhitelist(address oralePod)
func (_OracleManager *OracleManagerFilterer) WatchOraclePodRemoveToFillWhitelist(opts *bind.WatchOpts, sink chan<- *OracleManagerOraclePodRemoveToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "OraclePodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerOraclePodRemoveToFillWhitelist)
				if err := _OracleManager.contract.UnpackLog(event, "OraclePodRemoveToFillWhitelist", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOraclePodRemoveToFillWhitelist is a log parse operation binding the contract event 0x760913fd095411dc9e223313517b8b336ac92746a9efaf1760ce1b4590bb45b9.
//
// Solidity: event OraclePodRemoveToFillWhitelist(address oralePod)
func (_OracleManager *OracleManagerFilterer) ParseOraclePodRemoveToFillWhitelist(log types.Log) (*OracleManagerOraclePodRemoveToFillWhitelist, error) {
	event := new(OracleManagerOraclePodRemoveToFillWhitelist)
	if err := _OracleManager.contract.UnpackLog(event, "OraclePodRemoveToFillWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the OracleManager contract.
type OracleManagerOwnershipTransferredIterator struct {
	Event *OracleManagerOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *OracleManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(OracleManagerOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *OracleManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerOwnershipTransferred represents a OwnershipTransferred event raised by the OracleManager contract.
type OracleManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OracleManager *OracleManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*OracleManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &OracleManagerOwnershipTransferredIterator{contract: _OracleManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OracleManager *OracleManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *OracleManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerOwnershipTransferred)
				if err := _OracleManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OracleManager *OracleManagerFilterer) ParseOwnershipTransferred(log types.Log) (*OracleManagerOwnershipTransferred, error) {
	event := new(OracleManagerOwnershipTransferred)
	if err := _OracleManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleManagerVerifyOracleSigIterator is returned from FilterVerifyOracleSig and is used to iterate over the raw logs and unpacked data for VerifyOracleSig events raised by the OracleManager contract.
type OracleManagerVerifyOracleSigIterator struct {
	Event *OracleManagerVerifyOracleSig // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *OracleManagerVerifyOracleSigIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerVerifyOracleSig)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(OracleManagerVerifyOracleSig)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *OracleManagerVerifyOracleSigIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerVerifyOracleSigIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerVerifyOracleSig represents a VerifyOracleSig event raised by the OracleManager contract.
type OracleManagerVerifyOracleSig struct {
	BatchId             *big.Int
	TotalStaking        *big.Int
	SignatoryRecordHash [32]byte
	MarketPrice         string
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterVerifyOracleSig is a free log retrieval operation binding the contract event 0x2f8b976598490503c5965cf40bc6629717a2aa0b1c5be9b4b4d6570a9dc6a80e.
//
// Solidity: event VerifyOracleSig(uint256 batchId, uint256 totalStaking, bytes32 signatoryRecordHash, string marketPrice)
func (_OracleManager *OracleManagerFilterer) FilterVerifyOracleSig(opts *bind.FilterOpts) (*OracleManagerVerifyOracleSigIterator, error) {

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "VerifyOracleSig")
	if err != nil {
		return nil, err
	}
	return &OracleManagerVerifyOracleSigIterator{contract: _OracleManager.contract, event: "VerifyOracleSig", logs: logs, sub: sub}, nil
}

// WatchVerifyOracleSig is a free log subscription operation binding the contract event 0x2f8b976598490503c5965cf40bc6629717a2aa0b1c5be9b4b4d6570a9dc6a80e.
//
// Solidity: event VerifyOracleSig(uint256 batchId, uint256 totalStaking, bytes32 signatoryRecordHash, string marketPrice)
func (_OracleManager *OracleManagerFilterer) WatchVerifyOracleSig(opts *bind.WatchOpts, sink chan<- *OracleManagerVerifyOracleSig) (event.Subscription, error) {

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "VerifyOracleSig")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerVerifyOracleSig)
				if err := _OracleManager.contract.UnpackLog(event, "VerifyOracleSig", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVerifyOracleSig is a log parse operation binding the contract event 0x2f8b976598490503c5965cf40bc6629717a2aa0b1c5be9b4b4d6570a9dc6a80e.
//
// Solidity: event VerifyOracleSig(uint256 batchId, uint256 totalStaking, bytes32 signatoryRecordHash, string marketPrice)
func (_OracleManager *OracleManagerFilterer) ParseVerifyOracleSig(log types.Log) (*OracleManagerVerifyOracleSig, error) {
	event := new(OracleManagerVerifyOracleSig)
	if err := _OracleManager.contract.UnpackLog(event, "VerifyOracleSig", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
