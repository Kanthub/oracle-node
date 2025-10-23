// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package vrf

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

// VrfPodMetaData contains all meta data concerning the VrfPod contract.
var VrfPodMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fulfillRandomWords\",\"inputs\":[{\"name\":\"_requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_randomWords\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getRandomWordsWithStatus\",\"inputs\":[{\"name\":\"_requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"fulfilled\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"randomWords\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_vrfManager\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"randomWordsMapping\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"fulfilled\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestRandomWords\",\"inputs\":[{\"name\":\"_requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_numWords\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setVrfManager\",\"inputs\":[{\"name\":\"_vrfManager\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"vrfManager\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"FillRandomWords\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"randomWords\",\"type\":\"uint256[]\",\"indexed\":false,\"internalType\":\"uint256[]\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RequestSent\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"_numWords\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"current\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801562000010575f80fd5b50620000216200002760201b60201c565b620001ae565b5f620000386200012b60201b60201c565b9050805f0160089054906101000a900460ff161562000083576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b67ffffffffffffffff8016815f015f9054906101000a900467ffffffffffffffff1667ffffffffffffffff1614620001285767ffffffffffffffff815f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d267ffffffffffffffff6040516200011f919062000193565b60405180910390a15b50565b5f806200013d6200014660201b60201c565b90508091505090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b5f67ffffffffffffffff82169050919050565b6200018d816200016f565b82525050565b5f602082019050620001a85f83018462000182565b92915050565b6110cb80620001bc5f395ff3fe608060405234801561000f575f80fd5b506004361061009c575f3560e01c8063715018a611610064578063715018a6146101415780638863c3e71461014b5780638da5cb5b1461017b578063c1b39a3e14610199578063f2fde38b146101b75761009c565b80631b739ef1146100a057806338ba4614146100bc578063485cc955146100d857806358c9d557146100f457806358f91bc414610125575b5f80fd5b6100ba60048036038101906100b59190610b01565b6101d3565b005b6100d660048036038101906100d19190610c8f565b6102bf565b005b6100f260048036038101906100ed9190610d43565b6103ef565b005b61010e60048036038101906101099190610d81565b6105b0565b60405161011c929190610e7d565b60405180910390f35b61013f600480360381019061013a9190610eab565b610640565b005b61014961068a565b005b61016560048036038101906101609190610d81565b61069d565b6040516101729190610ed6565b60405180910390f35b6101836106c3565b6040516101909190610efe565b60405180910390f35b6101a16106f8565b6040516101ae9190610efe565b60405180910390f35b6101d160048036038101906101cc9190610eab565b61071b565b005b60405180604001604052805f151581526020015f67ffffffffffffffff811115610200576101ff610b53565b5b60405190808252806020026020018201604052801561022e5781602001602082028036833780820191505090505b5081525060015f8481526020019081526020015f205f820151815f015f6101000a81548160ff021916908315150217905550602082015181600101908051906020019061027c929190610a57565b509050507fe697eb68c0228bd7d4e553246a2a86e8402d0895e45092ef8ae87b4cfd29f0168282306040516102b393929190610f26565b60405180910390a15050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461034c576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161034390610fdb565b60405180910390fd5b60405180604001604052806001151581526020018281525060015f8481526020019081526020015f205f820151815f015f6101000a81548160ff02191690831515021790555060208201518160010190805190602001906103ae929190610a57565b509050507ff3cb4deb0441dd096356debf166f879d78cadc19e4b94053c8bea6d3940de93a82826040516103e3929190610ff9565b60405180910390a15050565b5f6103f861079f565b90505f815f0160089054906101000a900460ff161590505f825f015f9054906101000a900467ffffffffffffffff1690505f808267ffffffffffffffff161480156104405750825b90505f60018367ffffffffffffffff1614801561047357505f3073ffffffffffffffffffffffffffffffffffffffff163b145b905081158015610481575080155b156104b8576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6001855f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055508315610505576001855f0160086101000a81548160ff0219169083151502179055505b61050e876107b2565b855f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555083156105a7575f855f0160086101000a81548160ff0219169083151502179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2600160405161059e919061107c565b60405180910390a15b50505050505050565b5f606060015f8481526020019081526020015f205f015f9054906101000a900460ff1660015f8581526020019081526020015f206001018080548060200260200160405190810160405280929190818152602001828054801561063057602002820191905f5260205f20905b81548152602001906001019080831161061c575b5050505050905091509150915091565b6106486107c6565b805f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050565b6106926107c6565b61069b5f61084d565b565b6001602052805f5260405f205f91509050805f015f9054906101000a900460ff16905081565b5f806106cd61091e565b9050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1691505090565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6107236107c6565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610793575f6040517f1e4fbdf700000000000000000000000000000000000000000000000000000000815260040161078a9190610efe565b60405180910390fd5b61079c8161084d565b50565b5f806107a9610945565b90508091505090565b6107ba61096e565b6107c3816109ae565b50565b6107ce610a32565b73ffffffffffffffffffffffffffffffffffffffff166107ec6106c3565b73ffffffffffffffffffffffffffffffffffffffff161461084b5761080f610a32565b6040517f118cdaa70000000000000000000000000000000000000000000000000000000081526004016108429190610efe565b60405180910390fd5b565b5f61085661091e565b90505f815f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905082825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508273ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a3505050565b5f7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300905090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b610976610a39565b6109ac576040517fd7e6bcf800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b565b6109b661096e565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610a26575f6040517f1e4fbdf7000000000000000000000000000000000000000000000000000000008152600401610a1d9190610efe565b60405180910390fd5b610a2f8161084d565b50565b5f33905090565b5f610a4261079f565b5f0160089054906101000a900460ff16905090565b828054828255905f5260205f20908101928215610a91579160200282015b82811115610a90578251825591602001919060010190610a75565b5b509050610a9e9190610aa2565b5090565b5b80821115610ab9575f815f905550600101610aa3565b5090565b5f604051905090565b5f80fd5b5f80fd5b5f819050919050565b610ae081610ace565b8114610aea575f80fd5b50565b5f81359050610afb81610ad7565b92915050565b5f8060408385031215610b1757610b16610ac6565b5b5f610b2485828601610aed565b9250506020610b3585828601610aed565b9150509250929050565b5f80fd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b610b8982610b43565b810181811067ffffffffffffffff82111715610ba857610ba7610b53565b5b80604052505050565b5f610bba610abd565b9050610bc68282610b80565b919050565b5f67ffffffffffffffff821115610be557610be4610b53565b5b602082029050602081019050919050565b5f80fd5b5f610c0c610c0784610bcb565b610bb1565b90508083825260208201905060208402830185811115610c2f57610c2e610bf6565b5b835b81811015610c585780610c448882610aed565b845260208401935050602081019050610c31565b5050509392505050565b5f82601f830112610c7657610c75610b3f565b5b8135610c86848260208601610bfa565b91505092915050565b5f8060408385031215610ca557610ca4610ac6565b5b5f610cb285828601610aed565b925050602083013567ffffffffffffffff811115610cd357610cd2610aca565b5b610cdf85828601610c62565b9150509250929050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f610d1282610ce9565b9050919050565b610d2281610d08565b8114610d2c575f80fd5b50565b5f81359050610d3d81610d19565b92915050565b5f8060408385031215610d5957610d58610ac6565b5b5f610d6685828601610d2f565b9250506020610d7785828601610d2f565b9150509250929050565b5f60208284031215610d9657610d95610ac6565b5b5f610da384828501610aed565b91505092915050565b5f8115159050919050565b610dc081610dac565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b610df881610ace565b82525050565b5f610e098383610def565b60208301905092915050565b5f602082019050919050565b5f610e2b82610dc6565b610e358185610dd0565b9350610e4083610de0565b805f5b83811015610e70578151610e578882610dfe565b9750610e6283610e15565b925050600181019050610e43565b5085935050505092915050565b5f604082019050610e905f830185610db7565b8181036020830152610ea28184610e21565b90509392505050565b5f60208284031215610ec057610ebf610ac6565b5b5f610ecd84828501610d2f565b91505092915050565b5f602082019050610ee95f830184610db7565b92915050565b610ef881610d08565b82525050565b5f602082019050610f115f830184610eef565b92915050565b610f2081610ace565b82525050565b5f606082019050610f395f830186610f17565b610f466020830185610f17565b610f536040830184610eef565b949350505050565b5f82825260208201905092915050565b7f446170704c696e6b5652462e6f6e6c795672664d616e616765722063616e20635f8201527f616c6c20746869732066756e6374696f6e000000000000000000000000000000602082015250565b5f610fc5603183610f5b565b9150610fd082610f6b565b604082019050919050565b5f6020820190508181035f830152610ff281610fb9565b9050919050565b5f60408201905061100c5f830185610f17565b818103602083015261101e8184610e21565b90509392505050565b5f819050919050565b5f67ffffffffffffffff82169050919050565b5f819050919050565b5f61106661106161105c84611027565b611043565b611030565b9050919050565b6110768161104c565b82525050565b5f60208201905061108f5f83018461106d565b9291505056fea2646970667358221220fdcfe457c676fe37dfdd0f60d2fd4127c91f3151314358f57098d9b08f11540064736f6c63430008160033",
}

// VrfPodABI is the input ABI used to generate the binding from.
// Deprecated: Use VrfPodMetaData.ABI instead.
var VrfPodABI = VrfPodMetaData.ABI

// VrfPodBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VrfPodMetaData.Bin instead.
var VrfPodBin = VrfPodMetaData.Bin

// DeployVrfPod deploys a new Ethereum contract, binding an instance of VrfPod to it.
func DeployVrfPod(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *VrfPod, error) {
	parsed, err := VrfPodMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VrfPodBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VrfPod{VrfPodCaller: VrfPodCaller{contract: contract}, VrfPodTransactor: VrfPodTransactor{contract: contract}, VrfPodFilterer: VrfPodFilterer{contract: contract}}, nil
}

// VrfPod is an auto generated Go binding around an Ethereum contract.
type VrfPod struct {
	VrfPodCaller     // Read-only binding to the contract
	VrfPodTransactor // Write-only binding to the contract
	VrfPodFilterer   // Log filterer for contract events
}

// VrfPodCaller is an auto generated read-only Go binding around an Ethereum contract.
type VrfPodCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VrfPodTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VrfPodTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VrfPodFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VrfPodFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VrfPodSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VrfPodSession struct {
	Contract     *VrfPod           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VrfPodCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VrfPodCallerSession struct {
	Contract *VrfPodCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// VrfPodTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VrfPodTransactorSession struct {
	Contract     *VrfPodTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VrfPodRaw is an auto generated low-level Go binding around an Ethereum contract.
type VrfPodRaw struct {
	Contract *VrfPod // Generic contract binding to access the raw methods on
}

// VrfPodCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VrfPodCallerRaw struct {
	Contract *VrfPodCaller // Generic read-only contract binding to access the raw methods on
}

// VrfPodTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VrfPodTransactorRaw struct {
	Contract *VrfPodTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVrfPod creates a new instance of VrfPod, bound to a specific deployed contract.
func NewVrfPod(address common.Address, backend bind.ContractBackend) (*VrfPod, error) {
	contract, err := bindVrfPod(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VrfPod{VrfPodCaller: VrfPodCaller{contract: contract}, VrfPodTransactor: VrfPodTransactor{contract: contract}, VrfPodFilterer: VrfPodFilterer{contract: contract}}, nil
}

// NewVrfPodCaller creates a new read-only instance of VrfPod, bound to a specific deployed contract.
func NewVrfPodCaller(address common.Address, caller bind.ContractCaller) (*VrfPodCaller, error) {
	contract, err := bindVrfPod(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VrfPodCaller{contract: contract}, nil
}

// NewVrfPodTransactor creates a new write-only instance of VrfPod, bound to a specific deployed contract.
func NewVrfPodTransactor(address common.Address, transactor bind.ContractTransactor) (*VrfPodTransactor, error) {
	contract, err := bindVrfPod(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VrfPodTransactor{contract: contract}, nil
}

// NewVrfPodFilterer creates a new log filterer instance of VrfPod, bound to a specific deployed contract.
func NewVrfPodFilterer(address common.Address, filterer bind.ContractFilterer) (*VrfPodFilterer, error) {
	contract, err := bindVrfPod(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VrfPodFilterer{contract: contract}, nil
}

// bindVrfPod binds a generic wrapper to an already deployed contract.
func bindVrfPod(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VrfPodMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VrfPod *VrfPodRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VrfPod.Contract.VrfPodCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VrfPod *VrfPodRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VrfPod.Contract.VrfPodTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VrfPod *VrfPodRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VrfPod.Contract.VrfPodTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VrfPod *VrfPodCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VrfPod.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VrfPod *VrfPodTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VrfPod.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VrfPod *VrfPodTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VrfPod.Contract.contract.Transact(opts, method, params...)
}

// GetRandomWordsWithStatus is a free data retrieval call binding the contract method 0x58c9d557.
//
// Solidity: function getRandomWordsWithStatus(uint256 _requestId) view returns(bool fulfilled, uint256[] randomWords)
func (_VrfPod *VrfPodCaller) GetRandomWordsWithStatus(opts *bind.CallOpts, _requestId *big.Int) (struct {
	Fulfilled   bool
	RandomWords []*big.Int
}, error) {
	var out []interface{}
	err := _VrfPod.contract.Call(opts, &out, "getRandomWordsWithStatus", _requestId)

	outstruct := new(struct {
		Fulfilled   bool
		RandomWords []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fulfilled = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.RandomWords = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetRandomWordsWithStatus is a free data retrieval call binding the contract method 0x58c9d557.
//
// Solidity: function getRandomWordsWithStatus(uint256 _requestId) view returns(bool fulfilled, uint256[] randomWords)
func (_VrfPod *VrfPodSession) GetRandomWordsWithStatus(_requestId *big.Int) (struct {
	Fulfilled   bool
	RandomWords []*big.Int
}, error) {
	return _VrfPod.Contract.GetRandomWordsWithStatus(&_VrfPod.CallOpts, _requestId)
}

// GetRandomWordsWithStatus is a free data retrieval call binding the contract method 0x58c9d557.
//
// Solidity: function getRandomWordsWithStatus(uint256 _requestId) view returns(bool fulfilled, uint256[] randomWords)
func (_VrfPod *VrfPodCallerSession) GetRandomWordsWithStatus(_requestId *big.Int) (struct {
	Fulfilled   bool
	RandomWords []*big.Int
}, error) {
	return _VrfPod.Contract.GetRandomWordsWithStatus(&_VrfPod.CallOpts, _requestId)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VrfPod *VrfPodCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VrfPod.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VrfPod *VrfPodSession) Owner() (common.Address, error) {
	return _VrfPod.Contract.Owner(&_VrfPod.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VrfPod *VrfPodCallerSession) Owner() (common.Address, error) {
	return _VrfPod.Contract.Owner(&_VrfPod.CallOpts)
}

// RandomWordsMapping is a free data retrieval call binding the contract method 0x8863c3e7.
//
// Solidity: function randomWordsMapping(uint256 ) view returns(bool fulfilled)
func (_VrfPod *VrfPodCaller) RandomWordsMapping(opts *bind.CallOpts, arg0 *big.Int) (bool, error) {
	var out []interface{}
	err := _VrfPod.contract.Call(opts, &out, "randomWordsMapping", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// RandomWordsMapping is a free data retrieval call binding the contract method 0x8863c3e7.
//
// Solidity: function randomWordsMapping(uint256 ) view returns(bool fulfilled)
func (_VrfPod *VrfPodSession) RandomWordsMapping(arg0 *big.Int) (bool, error) {
	return _VrfPod.Contract.RandomWordsMapping(&_VrfPod.CallOpts, arg0)
}

// RandomWordsMapping is a free data retrieval call binding the contract method 0x8863c3e7.
//
// Solidity: function randomWordsMapping(uint256 ) view returns(bool fulfilled)
func (_VrfPod *VrfPodCallerSession) RandomWordsMapping(arg0 *big.Int) (bool, error) {
	return _VrfPod.Contract.RandomWordsMapping(&_VrfPod.CallOpts, arg0)
}

// VrfManager is a free data retrieval call binding the contract method 0xc1b39a3e.
//
// Solidity: function vrfManager() view returns(address)
func (_VrfPod *VrfPodCaller) VrfManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VrfPod.contract.Call(opts, &out, "vrfManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// VrfManager is a free data retrieval call binding the contract method 0xc1b39a3e.
//
// Solidity: function vrfManager() view returns(address)
func (_VrfPod *VrfPodSession) VrfManager() (common.Address, error) {
	return _VrfPod.Contract.VrfManager(&_VrfPod.CallOpts)
}

// VrfManager is a free data retrieval call binding the contract method 0xc1b39a3e.
//
// Solidity: function vrfManager() view returns(address)
func (_VrfPod *VrfPodCallerSession) VrfManager() (common.Address, error) {
	return _VrfPod.Contract.VrfManager(&_VrfPod.CallOpts)
}

// FulfillRandomWords is a paid mutator transaction binding the contract method 0x38ba4614.
//
// Solidity: function fulfillRandomWords(uint256 _requestId, uint256[] _randomWords) returns()
func (_VrfPod *VrfPodTransactor) FulfillRandomWords(opts *bind.TransactOpts, _requestId *big.Int, _randomWords []*big.Int) (*types.Transaction, error) {
	return _VrfPod.contract.Transact(opts, "fulfillRandomWords", _requestId, _randomWords)
}

// FulfillRandomWords is a paid mutator transaction binding the contract method 0x38ba4614.
//
// Solidity: function fulfillRandomWords(uint256 _requestId, uint256[] _randomWords) returns()
func (_VrfPod *VrfPodSession) FulfillRandomWords(_requestId *big.Int, _randomWords []*big.Int) (*types.Transaction, error) {
	return _VrfPod.Contract.FulfillRandomWords(&_VrfPod.TransactOpts, _requestId, _randomWords)
}

// FulfillRandomWords is a paid mutator transaction binding the contract method 0x38ba4614.
//
// Solidity: function fulfillRandomWords(uint256 _requestId, uint256[] _randomWords) returns()
func (_VrfPod *VrfPodTransactorSession) FulfillRandomWords(_requestId *big.Int, _randomWords []*big.Int) (*types.Transaction, error) {
	return _VrfPod.Contract.FulfillRandomWords(&_VrfPod.TransactOpts, _requestId, _randomWords)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address initialOwner, address _vrfManager) returns()
func (_VrfPod *VrfPodTransactor) Initialize(opts *bind.TransactOpts, initialOwner common.Address, _vrfManager common.Address) (*types.Transaction, error) {
	return _VrfPod.contract.Transact(opts, "initialize", initialOwner, _vrfManager)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address initialOwner, address _vrfManager) returns()
func (_VrfPod *VrfPodSession) Initialize(initialOwner common.Address, _vrfManager common.Address) (*types.Transaction, error) {
	return _VrfPod.Contract.Initialize(&_VrfPod.TransactOpts, initialOwner, _vrfManager)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address initialOwner, address _vrfManager) returns()
func (_VrfPod *VrfPodTransactorSession) Initialize(initialOwner common.Address, _vrfManager common.Address) (*types.Transaction, error) {
	return _VrfPod.Contract.Initialize(&_VrfPod.TransactOpts, initialOwner, _vrfManager)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VrfPod *VrfPodTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VrfPod.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VrfPod *VrfPodSession) RenounceOwnership() (*types.Transaction, error) {
	return _VrfPod.Contract.RenounceOwnership(&_VrfPod.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VrfPod *VrfPodTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _VrfPod.Contract.RenounceOwnership(&_VrfPod.TransactOpts)
}

// RequestRandomWords is a paid mutator transaction binding the contract method 0x1b739ef1.
//
// Solidity: function requestRandomWords(uint256 _requestId, uint256 _numWords) returns()
func (_VrfPod *VrfPodTransactor) RequestRandomWords(opts *bind.TransactOpts, _requestId *big.Int, _numWords *big.Int) (*types.Transaction, error) {
	return _VrfPod.contract.Transact(opts, "requestRandomWords", _requestId, _numWords)
}

// RequestRandomWords is a paid mutator transaction binding the contract method 0x1b739ef1.
//
// Solidity: function requestRandomWords(uint256 _requestId, uint256 _numWords) returns()
func (_VrfPod *VrfPodSession) RequestRandomWords(_requestId *big.Int, _numWords *big.Int) (*types.Transaction, error) {
	return _VrfPod.Contract.RequestRandomWords(&_VrfPod.TransactOpts, _requestId, _numWords)
}

// RequestRandomWords is a paid mutator transaction binding the contract method 0x1b739ef1.
//
// Solidity: function requestRandomWords(uint256 _requestId, uint256 _numWords) returns()
func (_VrfPod *VrfPodTransactorSession) RequestRandomWords(_requestId *big.Int, _numWords *big.Int) (*types.Transaction, error) {
	return _VrfPod.Contract.RequestRandomWords(&_VrfPod.TransactOpts, _requestId, _numWords)
}

// SetVrfManager is a paid mutator transaction binding the contract method 0x58f91bc4.
//
// Solidity: function setVrfManager(address _vrfManager) returns()
func (_VrfPod *VrfPodTransactor) SetVrfManager(opts *bind.TransactOpts, _vrfManager common.Address) (*types.Transaction, error) {
	return _VrfPod.contract.Transact(opts, "setVrfManager", _vrfManager)
}

// SetVrfManager is a paid mutator transaction binding the contract method 0x58f91bc4.
//
// Solidity: function setVrfManager(address _vrfManager) returns()
func (_VrfPod *VrfPodSession) SetVrfManager(_vrfManager common.Address) (*types.Transaction, error) {
	return _VrfPod.Contract.SetVrfManager(&_VrfPod.TransactOpts, _vrfManager)
}

// SetVrfManager is a paid mutator transaction binding the contract method 0x58f91bc4.
//
// Solidity: function setVrfManager(address _vrfManager) returns()
func (_VrfPod *VrfPodTransactorSession) SetVrfManager(_vrfManager common.Address) (*types.Transaction, error) {
	return _VrfPod.Contract.SetVrfManager(&_VrfPod.TransactOpts, _vrfManager)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VrfPod *VrfPodTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _VrfPod.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VrfPod *VrfPodSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VrfPod.Contract.TransferOwnership(&_VrfPod.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VrfPod *VrfPodTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VrfPod.Contract.TransferOwnership(&_VrfPod.TransactOpts, newOwner)
}

// VrfPodFillRandomWordsIterator is returned from FilterFillRandomWords and is used to iterate over the raw logs and unpacked data for FillRandomWords events raised by the VrfPod contract.
type VrfPodFillRandomWordsIterator struct {
	Event *VrfPodFillRandomWords // Event containing the contract specifics and raw log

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
func (it *VrfPodFillRandomWordsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfPodFillRandomWords)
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
		it.Event = new(VrfPodFillRandomWords)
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
func (it *VrfPodFillRandomWordsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfPodFillRandomWordsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfPodFillRandomWords represents a FillRandomWords event raised by the VrfPod contract.
type VrfPodFillRandomWords struct {
	RequestId   *big.Int
	RandomWords []*big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFillRandomWords is a free log retrieval operation binding the contract event 0xf3cb4deb0441dd096356debf166f879d78cadc19e4b94053c8bea6d3940de93a.
//
// Solidity: event FillRandomWords(uint256 requestId, uint256[] randomWords)
func (_VrfPod *VrfPodFilterer) FilterFillRandomWords(opts *bind.FilterOpts) (*VrfPodFillRandomWordsIterator, error) {

	logs, sub, err := _VrfPod.contract.FilterLogs(opts, "FillRandomWords")
	if err != nil {
		return nil, err
	}
	return &VrfPodFillRandomWordsIterator{contract: _VrfPod.contract, event: "FillRandomWords", logs: logs, sub: sub}, nil
}

// WatchFillRandomWords is a free log subscription operation binding the contract event 0xf3cb4deb0441dd096356debf166f879d78cadc19e4b94053c8bea6d3940de93a.
//
// Solidity: event FillRandomWords(uint256 requestId, uint256[] randomWords)
func (_VrfPod *VrfPodFilterer) WatchFillRandomWords(opts *bind.WatchOpts, sink chan<- *VrfPodFillRandomWords) (event.Subscription, error) {

	logs, sub, err := _VrfPod.contract.WatchLogs(opts, "FillRandomWords")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfPodFillRandomWords)
				if err := _VrfPod.contract.UnpackLog(event, "FillRandomWords", log); err != nil {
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

// ParseFillRandomWords is a log parse operation binding the contract event 0xf3cb4deb0441dd096356debf166f879d78cadc19e4b94053c8bea6d3940de93a.
//
// Solidity: event FillRandomWords(uint256 requestId, uint256[] randomWords)
func (_VrfPod *VrfPodFilterer) ParseFillRandomWords(log types.Log) (*VrfPodFillRandomWords, error) {
	event := new(VrfPodFillRandomWords)
	if err := _VrfPod.contract.UnpackLog(event, "FillRandomWords", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfPodInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the VrfPod contract.
type VrfPodInitializedIterator struct {
	Event *VrfPodInitialized // Event containing the contract specifics and raw log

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
func (it *VrfPodInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfPodInitialized)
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
		it.Event = new(VrfPodInitialized)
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
func (it *VrfPodInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfPodInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfPodInitialized represents a Initialized event raised by the VrfPod contract.
type VrfPodInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VrfPod *VrfPodFilterer) FilterInitialized(opts *bind.FilterOpts) (*VrfPodInitializedIterator, error) {

	logs, sub, err := _VrfPod.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &VrfPodInitializedIterator{contract: _VrfPod.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VrfPod *VrfPodFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *VrfPodInitialized) (event.Subscription, error) {

	logs, sub, err := _VrfPod.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfPodInitialized)
				if err := _VrfPod.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_VrfPod *VrfPodFilterer) ParseInitialized(log types.Log) (*VrfPodInitialized, error) {
	event := new(VrfPodInitialized)
	if err := _VrfPod.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfPodOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the VrfPod contract.
type VrfPodOwnershipTransferredIterator struct {
	Event *VrfPodOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *VrfPodOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfPodOwnershipTransferred)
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
		it.Event = new(VrfPodOwnershipTransferred)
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
func (it *VrfPodOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfPodOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfPodOwnershipTransferred represents a OwnershipTransferred event raised by the VrfPod contract.
type VrfPodOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VrfPod *VrfPodFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VrfPodOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VrfPod.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VrfPodOwnershipTransferredIterator{contract: _VrfPod.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VrfPod *VrfPodFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *VrfPodOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VrfPod.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfPodOwnershipTransferred)
				if err := _VrfPod.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_VrfPod *VrfPodFilterer) ParseOwnershipTransferred(log types.Log) (*VrfPodOwnershipTransferred, error) {
	event := new(VrfPodOwnershipTransferred)
	if err := _VrfPod.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfPodRequestSentIterator is returned from FilterRequestSent and is used to iterate over the raw logs and unpacked data for RequestSent events raised by the VrfPod contract.
type VrfPodRequestSentIterator struct {
	Event *VrfPodRequestSent // Event containing the contract specifics and raw log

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
func (it *VrfPodRequestSentIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfPodRequestSent)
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
		it.Event = new(VrfPodRequestSent)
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
func (it *VrfPodRequestSentIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfPodRequestSentIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfPodRequestSent represents a RequestSent event raised by the VrfPod contract.
type VrfPodRequestSent struct {
	RequestId *big.Int
	NumWords  *big.Int
	Current   common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRequestSent is a free log retrieval operation binding the contract event 0xe697eb68c0228bd7d4e553246a2a86e8402d0895e45092ef8ae87b4cfd29f016.
//
// Solidity: event RequestSent(uint256 requestId, uint256 _numWords, address current)
func (_VrfPod *VrfPodFilterer) FilterRequestSent(opts *bind.FilterOpts) (*VrfPodRequestSentIterator, error) {

	logs, sub, err := _VrfPod.contract.FilterLogs(opts, "RequestSent")
	if err != nil {
		return nil, err
	}
	return &VrfPodRequestSentIterator{contract: _VrfPod.contract, event: "RequestSent", logs: logs, sub: sub}, nil
}

// WatchRequestSent is a free log subscription operation binding the contract event 0xe697eb68c0228bd7d4e553246a2a86e8402d0895e45092ef8ae87b4cfd29f016.
//
// Solidity: event RequestSent(uint256 requestId, uint256 _numWords, address current)
func (_VrfPod *VrfPodFilterer) WatchRequestSent(opts *bind.WatchOpts, sink chan<- *VrfPodRequestSent) (event.Subscription, error) {

	logs, sub, err := _VrfPod.contract.WatchLogs(opts, "RequestSent")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfPodRequestSent)
				if err := _VrfPod.contract.UnpackLog(event, "RequestSent", log); err != nil {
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

// ParseRequestSent is a log parse operation binding the contract event 0xe697eb68c0228bd7d4e553246a2a86e8402d0895e45092ef8ae87b4cfd29f016.
//
// Solidity: event RequestSent(uint256 requestId, uint256 _numWords, address current)
func (_VrfPod *VrfPodFilterer) ParseRequestSent(log types.Log) (*VrfPodRequestSent, error) {
	event := new(VrfPodRequestSent)
	if err := _VrfPod.contract.UnpackLog(event, "RequestSent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
