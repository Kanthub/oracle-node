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

// OraclePodMetaData contains all meta data concerning the OraclePod contract.
var OraclePodMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fillSymbolPrice\",\"inputs\":[{\"name\":\"price\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getSymbolPrice\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_oracleManager\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isDataFresh\",\"inputs\":[{\"name\":\"maxAge\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketPrice\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"maxAge\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"oracleManager\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setOracleManager\",\"inputs\":[{\"name\":\"_oracleManager\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateTimestamp\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MarketPriceUpdated\",\"inputs\":[{\"name\":\"oldPrice\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"price\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OracleManagerUpdate\",\"inputs\":[{\"name\":\"oldManagerAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"newManagerAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801562000010575f80fd5b50620000216200002760201b60201c565b620001ae565b5f620000386200012b60201b60201c565b9050805f0160089054906101000a900460ff161562000083576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b67ffffffffffffffff8016815f015f9054906101000a900467ffffffffffffffff1667ffffffffffffffff1614620001285767ffffffffffffffff815f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d267ffffffffffffffff6040516200011f919062000193565b60405180910390a15b50565b5f806200013d6200014660201b60201c565b90508091505090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b5f67ffffffffffffffff82169050919050565b6200018d816200016f565b82525050565b5f602082019050620001a85f83018462000182565b92915050565b61140780620001bc5f395ff3fe608060405234801561000f575f80fd5b50600436106100b2575f3560e01c8063715018a61161006f578063715018a6146101665780638da5cb5b14610170578063929e2e081461018e578063ba1ae75b146101aa578063e286b664146101da578063f2fde38b146101f8576100b2565b80631c5be3d7146100b657806328bb986c146100d457806345a15388146100f0578063485cc9551461010e578063565d878c1461012a578063687043c514610148575b5f80fd5b6100be610214565b6040516100cb9190610aea565b60405180910390f35b6100ee60048036038101906100e99190610c50565b61021a565b005b6100f861038c565b6040516101059190610d11565b60405180910390f35b61012860048036038101906101239190610d8b565b610418565b005b6101326105d9565b60405161013f9190610dd8565b60405180910390f35b6101506105fc565b60405161015d9190610aea565b60405180910390f35b61016e610603565b005b610178610616565b6040516101859190610dd8565b60405180910390f35b6101a860048036038101906101a39190610df1565b61064b565b005b6101c460048036038101906101bf9190610e46565b6106ed565b6040516101d19190610e8b565b60405180910390f35b6101e2610706565b6040516101ef9190610d11565b60405180910390f35b610212600480360381019061020d9190610df1565b610796565b005b60025481565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146102a7576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161029e90610f3a565b60405180910390fd5b5f600180546102b590610f85565b80601f01602080910402602001604051908101604052809291908181526020018280546102e190610f85565b801561032c5780601f106103035761010080835404028352916020019161032c565b820191905f5260205f20905b81548152906001019060200180831161030f57829003601f168201915b5050505050905081600190816103429190611152565b50426002819055507f2d61ba9f6e09d0b52de7637251a6d3681e5f26bd9de88995b0e5bbae55d38d9a816001600254604051610380939291906112a2565b60405180910390a15050565b6001805461039990610f85565b80601f01602080910402602001604051908101604052809291908181526020018280546103c590610f85565b80156104105780601f106103e757610100808354040283529160200191610410565b820191905f5260205f20905b8154815290600101906020018083116103f357829003601f168201915b505050505081565b5f61042161081a565b90505f815f0160089054906101000a900460ff161590505f825f015f9054906101000a900467ffffffffffffffff1690505f808267ffffffffffffffff161480156104695750825b90505f60018367ffffffffffffffff1614801561049c57505f3073ffffffffffffffffffffffffffffffffffffffff163b145b9050811580156104aa575080155b156104e1576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6001855f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff160217905550831561052e576001855f0160086101000a81548160ff0219169083151502179055505b6105378761082d565b855f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555083156105d0575f855f0160086101000a81548160ff0219169083151502179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d260016040516105c79190611331565b60405180910390a15b50505050505050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6201518081565b61060b610841565b6106145f6108c8565b565b5f80610620610999565b9050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1691505090565b610653610841565b805f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f4fa3394c69c77ebdd11178f49beb82f9fb98c08f03c354b555f536535bc8421e5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff16826040516106e292919061134a565b60405180910390a150565b5f81600254426106fd919061139e565b11159050919050565b60606001805461071590610f85565b80601f016020809104026020016040519081016040528092919081815260200182805461074190610f85565b801561078c5780601f106107635761010080835404028352916020019161078c565b820191905f5260205f20905b81548152906001019060200180831161076f57829003601f168201915b5050505050905090565b61079e610841565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff160361080e575f6040517f1e4fbdf70000000000000000000000000000000000000000000000000000000081526004016108059190610dd8565b60405180910390fd5b610817816108c8565b50565b5f806108246109c0565b90508091505090565b6108356109e9565b61083e81610a29565b50565b610849610aad565b73ffffffffffffffffffffffffffffffffffffffff16610867610616565b73ffffffffffffffffffffffffffffffffffffffff16146108c65761088a610aad565b6040517f118cdaa70000000000000000000000000000000000000000000000000000000081526004016108bd9190610dd8565b60405180910390fd5b565b5f6108d1610999565b90505f815f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905082825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508273ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a3505050565b5f7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300905090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b6109f1610ab4565b610a27576040517fd7e6bcf800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b565b610a316109e9565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610aa1575f6040517f1e4fbdf7000000000000000000000000000000000000000000000000000000008152600401610a989190610dd8565b60405180910390fd5b610aaa816108c8565b50565b5f33905090565b5f610abd61081a565b5f0160089054906101000a900460ff16905090565b5f819050919050565b610ae481610ad2565b82525050565b5f602082019050610afd5f830184610adb565b92915050565b5f604051905090565b5f80fd5b5f80fd5b5f80fd5b5f80fd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b610b6282610b1c565b810181811067ffffffffffffffff82111715610b8157610b80610b2c565b5b80604052505050565b5f610b93610b03565b9050610b9f8282610b59565b919050565b5f67ffffffffffffffff821115610bbe57610bbd610b2c565b5b610bc782610b1c565b9050602081019050919050565b828183375f83830152505050565b5f610bf4610bef84610ba4565b610b8a565b905082815260208101848484011115610c1057610c0f610b18565b5b610c1b848285610bd4565b509392505050565b5f82601f830112610c3757610c36610b14565b5b8135610c47848260208601610be2565b91505092915050565b5f60208284031215610c6557610c64610b0c565b5b5f82013567ffffffffffffffff811115610c8257610c81610b10565b5b610c8e84828501610c23565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f5b83811015610cce578082015181840152602081019050610cb3565b5f8484015250505050565b5f610ce382610c97565b610ced8185610ca1565b9350610cfd818560208601610cb1565b610d0681610b1c565b840191505092915050565b5f6020820190508181035f830152610d298184610cd9565b905092915050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f610d5a82610d31565b9050919050565b610d6a81610d50565b8114610d74575f80fd5b50565b5f81359050610d8581610d61565b92915050565b5f8060408385031215610da157610da0610b0c565b5b5f610dae85828601610d77565b9250506020610dbf85828601610d77565b9150509250929050565b610dd281610d50565b82525050565b5f602082019050610deb5f830184610dc9565b92915050565b5f60208284031215610e0657610e05610b0c565b5b5f610e1384828501610d77565b91505092915050565b610e2581610ad2565b8114610e2f575f80fd5b50565b5f81359050610e4081610e1c565b92915050565b5f60208284031215610e5b57610e5a610b0c565b5b5f610e6884828501610e32565b91505092915050565b5f8115159050919050565b610e8581610e71565b82525050565b5f602082019050610e9e5f830184610e7c565b92915050565b7f4f7261636c65506f642e6f6e6c794f7261636c654d616e616765723a2063616c5f8201527f6c6572206973206e6f7420746865206f7261636c65206d616e6167657220616460208201527f6472657373000000000000000000000000000000000000000000000000000000604082015250565b5f610f24604583610ca1565b9150610f2f82610ea4565b606082019050919050565b5f6020820190508181035f830152610f5181610f18565b9050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f6002820490506001821680610f9c57607f821691505b602082108103610faf57610fae610f58565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026110117fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82610fd6565b61101b8683610fd6565b95508019841693508086168417925050509392505050565b5f819050919050565b5f61105661105161104c84610ad2565b611033565b610ad2565b9050919050565b5f819050919050565b61106f8361103c565b61108361107b8261105d565b848454610fe2565b825550505050565b5f90565b61109761108b565b6110a2818484611066565b505050565b5b818110156110c5576110ba5f8261108f565b6001810190506110a8565b5050565b601f82111561110a576110db81610fb5565b6110e484610fc7565b810160208510156110f3578190505b6111076110ff85610fc7565b8301826110a7565b50505b505050565b5f82821c905092915050565b5f61112a5f198460080261110f565b1980831691505092915050565b5f611142838361111b565b9150826002028217905092915050565b61115b82610c97565b67ffffffffffffffff81111561117457611173610b2c565b5b61117e8254610f85565b6111898282856110c9565b5f60209050601f8311600181146111ba575f84156111a8578287015190505b6111b28582611137565b865550611219565b601f1984166111c886610fb5565b5f5b828110156111ef578489015182556001820191506020850194506020810190506111ca565b8683101561120c5784890151611208601f89168261111b565b8355505b6001600288020188555050505b505050505050565b5f815461122d81610f85565b6112378186610ca1565b9450600182165f8114611251576001811461126757611299565b60ff198316865281151560200286019350611299565b61127085610fb5565b5f5b8381101561129157815481890152600182019150602081019050611272565b808801955050505b50505092915050565b5f6060820190508181035f8301526112ba8186610cd9565b905081810360208301526112ce8185611221565b90506112dd6040830184610adb565b949350505050565b5f819050919050565b5f67ffffffffffffffff82169050919050565b5f61131b611316611311846112e5565b611033565b6112ee565b9050919050565b61132b81611301565b82525050565b5f6020820190506113445f830184611322565b92915050565b5f60408201905061135d5f830185610dc9565b61136a6020830184610dc9565b9392505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f6113a882610ad2565b91506113b383610ad2565b92508282039050818111156113cb576113ca611371565b5b9291505056fea2646970667358221220b76e27bc7f763e4b455d7f9332e00dba7ce4272f0e747f1257efe93adb3073ec64736f6c63430008160033",
}

// OraclePodABI is the input ABI used to generate the binding from.
// Deprecated: Use OraclePodMetaData.ABI instead.
var OraclePodABI = OraclePodMetaData.ABI

// OraclePodBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use OraclePodMetaData.Bin instead.
var OraclePodBin = OraclePodMetaData.Bin

// DeployOraclePod deploys a new Ethereum contract, binding an instance of OraclePod to it.
func DeployOraclePod(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *OraclePod, error) {
	parsed, err := OraclePodMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(OraclePodBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &OraclePod{OraclePodCaller: OraclePodCaller{contract: contract}, OraclePodTransactor: OraclePodTransactor{contract: contract}, OraclePodFilterer: OraclePodFilterer{contract: contract}}, nil
}

// OraclePod is an auto generated Go binding around an Ethereum contract.
type OraclePod struct {
	OraclePodCaller     // Read-only binding to the contract
	OraclePodTransactor // Write-only binding to the contract
	OraclePodFilterer   // Log filterer for contract events
}

// OraclePodCaller is an auto generated read-only Go binding around an Ethereum contract.
type OraclePodCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OraclePodTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OraclePodTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OraclePodFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OraclePodFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OraclePodSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OraclePodSession struct {
	Contract     *OraclePod        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// OraclePodCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OraclePodCallerSession struct {
	Contract *OraclePodCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// OraclePodTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OraclePodTransactorSession struct {
	Contract     *OraclePodTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// OraclePodRaw is an auto generated low-level Go binding around an Ethereum contract.
type OraclePodRaw struct {
	Contract *OraclePod // Generic contract binding to access the raw methods on
}

// OraclePodCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OraclePodCallerRaw struct {
	Contract *OraclePodCaller // Generic read-only contract binding to access the raw methods on
}

// OraclePodTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OraclePodTransactorRaw struct {
	Contract *OraclePodTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOraclePod creates a new instance of OraclePod, bound to a specific deployed contract.
func NewOraclePod(address common.Address, backend bind.ContractBackend) (*OraclePod, error) {
	contract, err := bindOraclePod(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &OraclePod{OraclePodCaller: OraclePodCaller{contract: contract}, OraclePodTransactor: OraclePodTransactor{contract: contract}, OraclePodFilterer: OraclePodFilterer{contract: contract}}, nil
}

// NewOraclePodCaller creates a new read-only instance of OraclePod, bound to a specific deployed contract.
func NewOraclePodCaller(address common.Address, caller bind.ContractCaller) (*OraclePodCaller, error) {
	contract, err := bindOraclePod(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OraclePodCaller{contract: contract}, nil
}

// NewOraclePodTransactor creates a new write-only instance of OraclePod, bound to a specific deployed contract.
func NewOraclePodTransactor(address common.Address, transactor bind.ContractTransactor) (*OraclePodTransactor, error) {
	contract, err := bindOraclePod(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OraclePodTransactor{contract: contract}, nil
}

// NewOraclePodFilterer creates a new log filterer instance of OraclePod, bound to a specific deployed contract.
func NewOraclePodFilterer(address common.Address, filterer bind.ContractFilterer) (*OraclePodFilterer, error) {
	contract, err := bindOraclePod(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OraclePodFilterer{contract: contract}, nil
}

// bindOraclePod binds a generic wrapper to an already deployed contract.
func bindOraclePod(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OraclePodMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OraclePod *OraclePodRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OraclePod.Contract.OraclePodCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OraclePod *OraclePodRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OraclePod.Contract.OraclePodTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OraclePod *OraclePodRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OraclePod.Contract.OraclePodTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OraclePod *OraclePodCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OraclePod.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OraclePod *OraclePodTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OraclePod.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OraclePod *OraclePodTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OraclePod.Contract.contract.Transact(opts, method, params...)
}

// GetSymbolPrice is a free data retrieval call binding the contract method 0xe286b664.
//
// Solidity: function getSymbolPrice() view returns(string)
func (_OraclePod *OraclePodCaller) GetSymbolPrice(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _OraclePod.contract.Call(opts, &out, "getSymbolPrice")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// GetSymbolPrice is a free data retrieval call binding the contract method 0xe286b664.
//
// Solidity: function getSymbolPrice() view returns(string)
func (_OraclePod *OraclePodSession) GetSymbolPrice() (string, error) {
	return _OraclePod.Contract.GetSymbolPrice(&_OraclePod.CallOpts)
}

// GetSymbolPrice is a free data retrieval call binding the contract method 0xe286b664.
//
// Solidity: function getSymbolPrice() view returns(string)
func (_OraclePod *OraclePodCallerSession) GetSymbolPrice() (string, error) {
	return _OraclePod.Contract.GetSymbolPrice(&_OraclePod.CallOpts)
}

// IsDataFresh is a free data retrieval call binding the contract method 0xba1ae75b.
//
// Solidity: function isDataFresh(uint256 maxAge) view returns(bool)
func (_OraclePod *OraclePodCaller) IsDataFresh(opts *bind.CallOpts, maxAge *big.Int) (bool, error) {
	var out []interface{}
	err := _OraclePod.contract.Call(opts, &out, "isDataFresh", maxAge)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsDataFresh is a free data retrieval call binding the contract method 0xba1ae75b.
//
// Solidity: function isDataFresh(uint256 maxAge) view returns(bool)
func (_OraclePod *OraclePodSession) IsDataFresh(maxAge *big.Int) (bool, error) {
	return _OraclePod.Contract.IsDataFresh(&_OraclePod.CallOpts, maxAge)
}

// IsDataFresh is a free data retrieval call binding the contract method 0xba1ae75b.
//
// Solidity: function isDataFresh(uint256 maxAge) view returns(bool)
func (_OraclePod *OraclePodCallerSession) IsDataFresh(maxAge *big.Int) (bool, error) {
	return _OraclePod.Contract.IsDataFresh(&_OraclePod.CallOpts, maxAge)
}

// MarketPrice is a free data retrieval call binding the contract method 0x45a15388.
//
// Solidity: function marketPrice() view returns(string)
func (_OraclePod *OraclePodCaller) MarketPrice(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _OraclePod.contract.Call(opts, &out, "marketPrice")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// MarketPrice is a free data retrieval call binding the contract method 0x45a15388.
//
// Solidity: function marketPrice() view returns(string)
func (_OraclePod *OraclePodSession) MarketPrice() (string, error) {
	return _OraclePod.Contract.MarketPrice(&_OraclePod.CallOpts)
}

// MarketPrice is a free data retrieval call binding the contract method 0x45a15388.
//
// Solidity: function marketPrice() view returns(string)
func (_OraclePod *OraclePodCallerSession) MarketPrice() (string, error) {
	return _OraclePod.Contract.MarketPrice(&_OraclePod.CallOpts)
}

// MaxAge is a free data retrieval call binding the contract method 0x687043c5.
//
// Solidity: function maxAge() view returns(uint256)
func (_OraclePod *OraclePodCaller) MaxAge(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OraclePod.contract.Call(opts, &out, "maxAge")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxAge is a free data retrieval call binding the contract method 0x687043c5.
//
// Solidity: function maxAge() view returns(uint256)
func (_OraclePod *OraclePodSession) MaxAge() (*big.Int, error) {
	return _OraclePod.Contract.MaxAge(&_OraclePod.CallOpts)
}

// MaxAge is a free data retrieval call binding the contract method 0x687043c5.
//
// Solidity: function maxAge() view returns(uint256)
func (_OraclePod *OraclePodCallerSession) MaxAge() (*big.Int, error) {
	return _OraclePod.Contract.MaxAge(&_OraclePod.CallOpts)
}

// OracleManager is a free data retrieval call binding the contract method 0x565d878c.
//
// Solidity: function oracleManager() view returns(address)
func (_OraclePod *OraclePodCaller) OracleManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OraclePod.contract.Call(opts, &out, "oracleManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OracleManager is a free data retrieval call binding the contract method 0x565d878c.
//
// Solidity: function oracleManager() view returns(address)
func (_OraclePod *OraclePodSession) OracleManager() (common.Address, error) {
	return _OraclePod.Contract.OracleManager(&_OraclePod.CallOpts)
}

// OracleManager is a free data retrieval call binding the contract method 0x565d878c.
//
// Solidity: function oracleManager() view returns(address)
func (_OraclePod *OraclePodCallerSession) OracleManager() (common.Address, error) {
	return _OraclePod.Contract.OracleManager(&_OraclePod.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OraclePod *OraclePodCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OraclePod.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OraclePod *OraclePodSession) Owner() (common.Address, error) {
	return _OraclePod.Contract.Owner(&_OraclePod.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_OraclePod *OraclePodCallerSession) Owner() (common.Address, error) {
	return _OraclePod.Contract.Owner(&_OraclePod.CallOpts)
}

// UpdateTimestamp is a free data retrieval call binding the contract method 0x1c5be3d7.
//
// Solidity: function updateTimestamp() view returns(uint256)
func (_OraclePod *OraclePodCaller) UpdateTimestamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OraclePod.contract.Call(opts, &out, "updateTimestamp")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UpdateTimestamp is a free data retrieval call binding the contract method 0x1c5be3d7.
//
// Solidity: function updateTimestamp() view returns(uint256)
func (_OraclePod *OraclePodSession) UpdateTimestamp() (*big.Int, error) {
	return _OraclePod.Contract.UpdateTimestamp(&_OraclePod.CallOpts)
}

// UpdateTimestamp is a free data retrieval call binding the contract method 0x1c5be3d7.
//
// Solidity: function updateTimestamp() view returns(uint256)
func (_OraclePod *OraclePodCallerSession) UpdateTimestamp() (*big.Int, error) {
	return _OraclePod.Contract.UpdateTimestamp(&_OraclePod.CallOpts)
}

// FillSymbolPrice is a paid mutator transaction binding the contract method 0x28bb986c.
//
// Solidity: function fillSymbolPrice(string price) returns()
func (_OraclePod *OraclePodTransactor) FillSymbolPrice(opts *bind.TransactOpts, price string) (*types.Transaction, error) {
	return _OraclePod.contract.Transact(opts, "fillSymbolPrice", price)
}

// FillSymbolPrice is a paid mutator transaction binding the contract method 0x28bb986c.
//
// Solidity: function fillSymbolPrice(string price) returns()
func (_OraclePod *OraclePodSession) FillSymbolPrice(price string) (*types.Transaction, error) {
	return _OraclePod.Contract.FillSymbolPrice(&_OraclePod.TransactOpts, price)
}

// FillSymbolPrice is a paid mutator transaction binding the contract method 0x28bb986c.
//
// Solidity: function fillSymbolPrice(string price) returns()
func (_OraclePod *OraclePodTransactorSession) FillSymbolPrice(price string) (*types.Transaction, error) {
	return _OraclePod.Contract.FillSymbolPrice(&_OraclePod.TransactOpts, price)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _initialOwner, address _oracleManager) returns()
func (_OraclePod *OraclePodTransactor) Initialize(opts *bind.TransactOpts, _initialOwner common.Address, _oracleManager common.Address) (*types.Transaction, error) {
	return _OraclePod.contract.Transact(opts, "initialize", _initialOwner, _oracleManager)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _initialOwner, address _oracleManager) returns()
func (_OraclePod *OraclePodSession) Initialize(_initialOwner common.Address, _oracleManager common.Address) (*types.Transaction, error) {
	return _OraclePod.Contract.Initialize(&_OraclePod.TransactOpts, _initialOwner, _oracleManager)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _initialOwner, address _oracleManager) returns()
func (_OraclePod *OraclePodTransactorSession) Initialize(_initialOwner common.Address, _oracleManager common.Address) (*types.Transaction, error) {
	return _OraclePod.Contract.Initialize(&_OraclePod.TransactOpts, _initialOwner, _oracleManager)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OraclePod *OraclePodTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OraclePod.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OraclePod *OraclePodSession) RenounceOwnership() (*types.Transaction, error) {
	return _OraclePod.Contract.RenounceOwnership(&_OraclePod.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_OraclePod *OraclePodTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _OraclePod.Contract.RenounceOwnership(&_OraclePod.TransactOpts)
}

// SetOracleManager is a paid mutator transaction binding the contract method 0x929e2e08.
//
// Solidity: function setOracleManager(address _oracleManager) returns()
func (_OraclePod *OraclePodTransactor) SetOracleManager(opts *bind.TransactOpts, _oracleManager common.Address) (*types.Transaction, error) {
	return _OraclePod.contract.Transact(opts, "setOracleManager", _oracleManager)
}

// SetOracleManager is a paid mutator transaction binding the contract method 0x929e2e08.
//
// Solidity: function setOracleManager(address _oracleManager) returns()
func (_OraclePod *OraclePodSession) SetOracleManager(_oracleManager common.Address) (*types.Transaction, error) {
	return _OraclePod.Contract.SetOracleManager(&_OraclePod.TransactOpts, _oracleManager)
}

// SetOracleManager is a paid mutator transaction binding the contract method 0x929e2e08.
//
// Solidity: function setOracleManager(address _oracleManager) returns()
func (_OraclePod *OraclePodTransactorSession) SetOracleManager(_oracleManager common.Address) (*types.Transaction, error) {
	return _OraclePod.Contract.SetOracleManager(&_OraclePod.TransactOpts, _oracleManager)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OraclePod *OraclePodTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _OraclePod.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OraclePod *OraclePodSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OraclePod.Contract.TransferOwnership(&_OraclePod.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_OraclePod *OraclePodTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _OraclePod.Contract.TransferOwnership(&_OraclePod.TransactOpts, newOwner)
}

// OraclePodInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the OraclePod contract.
type OraclePodInitializedIterator struct {
	Event *OraclePodInitialized // Event containing the contract specifics and raw log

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
func (it *OraclePodInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OraclePodInitialized)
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
		it.Event = new(OraclePodInitialized)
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
func (it *OraclePodInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OraclePodInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OraclePodInitialized represents a Initialized event raised by the OraclePod contract.
type OraclePodInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_OraclePod *OraclePodFilterer) FilterInitialized(opts *bind.FilterOpts) (*OraclePodInitializedIterator, error) {

	logs, sub, err := _OraclePod.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &OraclePodInitializedIterator{contract: _OraclePod.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_OraclePod *OraclePodFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *OraclePodInitialized) (event.Subscription, error) {

	logs, sub, err := _OraclePod.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OraclePodInitialized)
				if err := _OraclePod.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_OraclePod *OraclePodFilterer) ParseInitialized(log types.Log) (*OraclePodInitialized, error) {
	event := new(OraclePodInitialized)
	if err := _OraclePod.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OraclePodMarketPriceUpdatedIterator is returned from FilterMarketPriceUpdated and is used to iterate over the raw logs and unpacked data for MarketPriceUpdated events raised by the OraclePod contract.
type OraclePodMarketPriceUpdatedIterator struct {
	Event *OraclePodMarketPriceUpdated // Event containing the contract specifics and raw log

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
func (it *OraclePodMarketPriceUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OraclePodMarketPriceUpdated)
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
		it.Event = new(OraclePodMarketPriceUpdated)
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
func (it *OraclePodMarketPriceUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OraclePodMarketPriceUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OraclePodMarketPriceUpdated represents a MarketPriceUpdated event raised by the OraclePod contract.
type OraclePodMarketPriceUpdated struct {
	OldPrice  string
	Price     string
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMarketPriceUpdated is a free log retrieval operation binding the contract event 0x2d61ba9f6e09d0b52de7637251a6d3681e5f26bd9de88995b0e5bbae55d38d9a.
//
// Solidity: event MarketPriceUpdated(string oldPrice, string price, uint256 timestamp)
func (_OraclePod *OraclePodFilterer) FilterMarketPriceUpdated(opts *bind.FilterOpts) (*OraclePodMarketPriceUpdatedIterator, error) {

	logs, sub, err := _OraclePod.contract.FilterLogs(opts, "MarketPriceUpdated")
	if err != nil {
		return nil, err
	}
	return &OraclePodMarketPriceUpdatedIterator{contract: _OraclePod.contract, event: "MarketPriceUpdated", logs: logs, sub: sub}, nil
}

// WatchMarketPriceUpdated is a free log subscription operation binding the contract event 0x2d61ba9f6e09d0b52de7637251a6d3681e5f26bd9de88995b0e5bbae55d38d9a.
//
// Solidity: event MarketPriceUpdated(string oldPrice, string price, uint256 timestamp)
func (_OraclePod *OraclePodFilterer) WatchMarketPriceUpdated(opts *bind.WatchOpts, sink chan<- *OraclePodMarketPriceUpdated) (event.Subscription, error) {

	logs, sub, err := _OraclePod.contract.WatchLogs(opts, "MarketPriceUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OraclePodMarketPriceUpdated)
				if err := _OraclePod.contract.UnpackLog(event, "MarketPriceUpdated", log); err != nil {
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

// ParseMarketPriceUpdated is a log parse operation binding the contract event 0x2d61ba9f6e09d0b52de7637251a6d3681e5f26bd9de88995b0e5bbae55d38d9a.
//
// Solidity: event MarketPriceUpdated(string oldPrice, string price, uint256 timestamp)
func (_OraclePod *OraclePodFilterer) ParseMarketPriceUpdated(log types.Log) (*OraclePodMarketPriceUpdated, error) {
	event := new(OraclePodMarketPriceUpdated)
	if err := _OraclePod.contract.UnpackLog(event, "MarketPriceUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OraclePodOracleManagerUpdateIterator is returned from FilterOracleManagerUpdate and is used to iterate over the raw logs and unpacked data for OracleManagerUpdate events raised by the OraclePod contract.
type OraclePodOracleManagerUpdateIterator struct {
	Event *OraclePodOracleManagerUpdate // Event containing the contract specifics and raw log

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
func (it *OraclePodOracleManagerUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OraclePodOracleManagerUpdate)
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
		it.Event = new(OraclePodOracleManagerUpdate)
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
func (it *OraclePodOracleManagerUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OraclePodOracleManagerUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OraclePodOracleManagerUpdate represents a OracleManagerUpdate event raised by the OraclePod contract.
type OraclePodOracleManagerUpdate struct {
	OldManagerAddress common.Address
	NewManagerAddress common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterOracleManagerUpdate is a free log retrieval operation binding the contract event 0x4fa3394c69c77ebdd11178f49beb82f9fb98c08f03c354b555f536535bc8421e.
//
// Solidity: event OracleManagerUpdate(address oldManagerAddress, address newManagerAddress)
func (_OraclePod *OraclePodFilterer) FilterOracleManagerUpdate(opts *bind.FilterOpts) (*OraclePodOracleManagerUpdateIterator, error) {

	logs, sub, err := _OraclePod.contract.FilterLogs(opts, "OracleManagerUpdate")
	if err != nil {
		return nil, err
	}
	return &OraclePodOracleManagerUpdateIterator{contract: _OraclePod.contract, event: "OracleManagerUpdate", logs: logs, sub: sub}, nil
}

// WatchOracleManagerUpdate is a free log subscription operation binding the contract event 0x4fa3394c69c77ebdd11178f49beb82f9fb98c08f03c354b555f536535bc8421e.
//
// Solidity: event OracleManagerUpdate(address oldManagerAddress, address newManagerAddress)
func (_OraclePod *OraclePodFilterer) WatchOracleManagerUpdate(opts *bind.WatchOpts, sink chan<- *OraclePodOracleManagerUpdate) (event.Subscription, error) {

	logs, sub, err := _OraclePod.contract.WatchLogs(opts, "OracleManagerUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OraclePodOracleManagerUpdate)
				if err := _OraclePod.contract.UnpackLog(event, "OracleManagerUpdate", log); err != nil {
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

// ParseOracleManagerUpdate is a log parse operation binding the contract event 0x4fa3394c69c77ebdd11178f49beb82f9fb98c08f03c354b555f536535bc8421e.
//
// Solidity: event OracleManagerUpdate(address oldManagerAddress, address newManagerAddress)
func (_OraclePod *OraclePodFilterer) ParseOracleManagerUpdate(log types.Log) (*OraclePodOracleManagerUpdate, error) {
	event := new(OraclePodOracleManagerUpdate)
	if err := _OraclePod.contract.UnpackLog(event, "OracleManagerUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OraclePodOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the OraclePod contract.
type OraclePodOwnershipTransferredIterator struct {
	Event *OraclePodOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *OraclePodOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OraclePodOwnershipTransferred)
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
		it.Event = new(OraclePodOwnershipTransferred)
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
func (it *OraclePodOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OraclePodOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OraclePodOwnershipTransferred represents a OwnershipTransferred event raised by the OraclePod contract.
type OraclePodOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OraclePod *OraclePodFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*OraclePodOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OraclePod.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &OraclePodOwnershipTransferredIterator{contract: _OraclePod.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_OraclePod *OraclePodFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *OraclePodOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _OraclePod.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OraclePodOwnershipTransferred)
				if err := _OraclePod.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_OraclePod *OraclePodFilterer) ParseOwnershipTransferred(log types.Log) (*OraclePodOwnershipTransferred, error) {
	event := new(OraclePodOwnershipTransferred)
	if err := _OraclePod.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
