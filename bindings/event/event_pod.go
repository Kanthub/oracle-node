// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package event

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

// EventPodMetaData contains all meta data concerning the EventPod contract.
var EventPodMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"createEvent\",\"inputs\":[{\"name\":\"_requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_eventDescribe\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_predictPosSide\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_predictNegSide\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"eventManager\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"fetchEventResult\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"predictPosSide\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"predictNegSid\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"winner\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_eventManager\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"predictEventMapping\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"eventDescribe\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"predictPosSide\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"predictNegSide\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"winner\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setEventManager\",\"inputs\":[{\"name\":\"_eventManager\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"submitEventResult\",\"inputs\":[{\"name\":\"_requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_winner\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"CreatePredictEvent\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"eventDescribe\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"predictPosSide\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"predictNegSid\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"podAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PredictEventResult\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"winner\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"predictPosSide\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"predictNegSid\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801562000010575f80fd5b50620000216200002760201b60201c565b620001ae565b5f620000386200012b60201b60201c565b9050805f0160089054906101000a900460ff161562000083576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b67ffffffffffffffff8016815f015f9054906101000a900467ffffffffffffffff1667ffffffffffffffff1614620001285767ffffffffffffffff815f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d267ffffffffffffffff6040516200011f919062000193565b60405180910390a15b50565b5f806200013d6200014660201b60201c565b90508091505090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b5f67ffffffffffffffff82169050919050565b6200018d816200016f565b82525050565b5f602082019050620001a85f83018462000182565b92915050565b61182280620001bc5f395ff3fe608060405234801561000f575f80fd5b506004361061009c575f3560e01c80637ff41a41116100645780637ff41a41146101305780638da5cb5b1461014c5780638fd611be1461016a578063f062d90614610188578063f2fde38b146101bc5761009c565b806318bccb75146100a057806322b7478b146100bc578063485cc955146100ee578063596fd76e1461010a578063715018a614610126575b5f80fd5b6100ba60048036038101906100b59190610f63565b6101d8565b005b6100d660048036038101906100d1919061101b565b6102ed565b6040516100e5939291906110c0565b60405180910390f35b61010860048036038101906101039190611164565b6104d9565b005b610124600480360381019061011f91906111a2565b61069a565b005b61012e6106dc565b005b61014a600480360381019061014591906111cd565b6106ef565b005b610154610805565b6040516101619190611236565b60405180910390f35b61017261083a565b60405161017f9190611236565b60405180910390f35b6101a2600480360381019061019d919061101b565b61085d565b6040516101b395949392919061125e565b60405180910390f35b6101d660048036038101906101d191906111a2565b610aa7565b005b6040518060a001604052808581526020018481526020018381526020018281526020016040518060400160405280600781526020017f756e6b6e6f776e0000000000000000000000000000000000000000000000000081525081525060015f8681526020019081526020015f205f820151815f0155602082015181600101908161026291906114c5565b50604082015181600201908161027891906114c5565b50606082015181600301908161028e91906114c5565b5060808201518160040190816102a491906114c5565b509050507f923d73dcea8df29de0e60ca3cd68e149b15ea61ec33406c7991fe3df35cff4c084848484306040516102df959493929190611594565b60405180910390a150505050565b606080606060015f8581526020019081526020015f2060020160015f8681526020019081526020015f2060030160015f8781526020019081526020015f2060040182805461033a906112f8565b80601f0160208091040260200160405190810160405280929190818152602001828054610366906112f8565b80156103b15780601f10610388576101008083540402835291602001916103b1565b820191905f5260205f20905b81548152906001019060200180831161039457829003601f168201915b505050505092508180546103c4906112f8565b80601f01602080910402602001604051908101604052809291908181526020018280546103f0906112f8565b801561043b5780601f106104125761010080835404028352916020019161043b565b820191905f5260205f20905b81548152906001019060200180831161041e57829003601f168201915b5050505050915080805461044e906112f8565b80601f016020809104026020016040519081016040528092919081815260200182805461047a906112f8565b80156104c55780601f1061049c576101008083540402835291602001916104c5565b820191905f5260205f20905b8154815290600101906020018083116104a857829003601f168201915b505050505090509250925092509193909250565b5f6104e2610b2b565b90505f815f0160089054906101000a900460ff161590505f825f015f9054906101000a900467ffffffffffffffff1690505f808267ffffffffffffffff1614801561052a5750825b90505f60018367ffffffffffffffff1614801561055d57505f3073ffffffffffffffffffffffffffffffffffffffff163b145b90508115801561056b575080155b156105a2576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6001855f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff16021790555083156105ef576001855f0160086101000a81548160ff0219169083151502179055505b6105f887610b3e565b855f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508315610691575f855f0160086101000a81548160ff0219169083151502179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d260016040516106889190611646565b60405180910390a15b50505050505050565b805f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050565b6106e4610b52565b6106ed5f610bd9565b565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461077c576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610773906116f5565b60405180910390fd5b8060015f8481526020019081526020015f20600401908161079d91906114c5565b507f5b0d608efea9294ea891b8ac4430c7110170d535eda73dae09923dbfb8e73d57828260015f8681526020019081526020015f2060020160015f8781526020019081526020015f206003016040516107f99493929190611794565b60405180910390a15050565b5f8061080f610caa565b9050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1691505090565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6001602052805f5260405f205f91509050805f015490806001018054610882906112f8565b80601f01602080910402602001604051908101604052809291908181526020018280546108ae906112f8565b80156108f95780601f106108d0576101008083540402835291602001916108f9565b820191905f5260205f20905b8154815290600101906020018083116108dc57829003601f168201915b50505050509080600201805461090e906112f8565b80601f016020809104026020016040519081016040528092919081815260200182805461093a906112f8565b80156109855780601f1061095c57610100808354040283529160200191610985565b820191905f5260205f20905b81548152906001019060200180831161096857829003601f168201915b50505050509080600301805461099a906112f8565b80601f01602080910402602001604051908101604052809291908181526020018280546109c6906112f8565b8015610a115780601f106109e857610100808354040283529160200191610a11565b820191905f5260205f20905b8154815290600101906020018083116109f457829003601f168201915b505050505090806004018054610a26906112f8565b80601f0160208091040260200160405190810160405280929190818152602001828054610a52906112f8565b8015610a9d5780601f10610a7457610100808354040283529160200191610a9d565b820191905f5260205f20905b815481529060010190602001808311610a8057829003601f168201915b5050505050905085565b610aaf610b52565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610b1f575f6040517f1e4fbdf7000000000000000000000000000000000000000000000000000000008152600401610b169190611236565b60405180910390fd5b610b2881610bd9565b50565b5f80610b35610cd1565b90508091505090565b610b46610cfa565b610b4f81610d3a565b50565b610b5a610dbe565b73ffffffffffffffffffffffffffffffffffffffff16610b78610805565b73ffffffffffffffffffffffffffffffffffffffff1614610bd757610b9b610dbe565b6040517f118cdaa7000000000000000000000000000000000000000000000000000000008152600401610bce9190611236565b60405180910390fd5b565b5f610be2610caa565b90505f815f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905082825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508273ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a3505050565b5f7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300905090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b610d02610dc5565b610d38576040517fd7e6bcf800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b565b610d42610cfa565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610db2575f6040517f1e4fbdf7000000000000000000000000000000000000000000000000000000008152600401610da99190611236565b60405180910390fd5b610dbb81610bd9565b50565b5f33905090565b5f610dce610b2b565b5f0160089054906101000a900460ff16905090565b5f604051905090565b5f80fd5b5f80fd5b5f819050919050565b610e0681610df4565b8114610e10575f80fd5b50565b5f81359050610e2181610dfd565b92915050565b5f80fd5b5f80fd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b610e7582610e2f565b810181811067ffffffffffffffff82111715610e9457610e93610e3f565b5b80604052505050565b5f610ea6610de3565b9050610eb28282610e6c565b919050565b5f67ffffffffffffffff821115610ed157610ed0610e3f565b5b610eda82610e2f565b9050602081019050919050565b828183375f83830152505050565b5f610f07610f0284610eb7565b610e9d565b905082815260208101848484011115610f2357610f22610e2b565b5b610f2e848285610ee7565b509392505050565b5f82601f830112610f4a57610f49610e27565b5b8135610f5a848260208601610ef5565b91505092915050565b5f805f8060808587031215610f7b57610f7a610dec565b5b5f610f8887828801610e13565b945050602085013567ffffffffffffffff811115610fa957610fa8610df0565b5b610fb587828801610f36565b935050604085013567ffffffffffffffff811115610fd657610fd5610df0565b5b610fe287828801610f36565b925050606085013567ffffffffffffffff81111561100357611002610df0565b5b61100f87828801610f36565b91505092959194509250565b5f602082840312156110305761102f610dec565b5b5f61103d84828501610e13565b91505092915050565b5f81519050919050565b5f82825260208201905092915050565b5f5b8381101561107d578082015181840152602081019050611062565b5f8484015250505050565b5f61109282611046565b61109c8185611050565b93506110ac818560208601611060565b6110b581610e2f565b840191505092915050565b5f6060820190508181035f8301526110d88186611088565b905081810360208301526110ec8185611088565b905081810360408301526111008184611088565b9050949350505050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f6111338261110a565b9050919050565b61114381611129565b811461114d575f80fd5b50565b5f8135905061115e8161113a565b92915050565b5f806040838503121561117a57611179610dec565b5b5f61118785828601611150565b925050602061119885828601611150565b9150509250929050565b5f602082840312156111b7576111b6610dec565b5b5f6111c484828501611150565b91505092915050565b5f80604083850312156111e3576111e2610dec565b5b5f6111f085828601610e13565b925050602083013567ffffffffffffffff81111561121157611210610df0565b5b61121d85828601610f36565b9150509250929050565b61123081611129565b82525050565b5f6020820190506112495f830184611227565b92915050565b61125881610df4565b82525050565b5f60a0820190506112715f83018861124f565b81810360208301526112838187611088565b905081810360408301526112978186611088565b905081810360608301526112ab8185611088565b905081810360808301526112bf8184611088565b90509695505050505050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52602260045260245ffd5b5f600282049050600182168061130f57607f821691505b602082108103611322576113216112cb565b5b50919050565b5f819050815f5260205f209050919050565b5f6020601f8301049050919050565b5f82821b905092915050565b5f600883026113847fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82611349565b61138e8683611349565b95508019841693508086168417925050509392505050565b5f819050919050565b5f6113c96113c46113bf84610df4565b6113a6565b610df4565b9050919050565b5f819050919050565b6113e2836113af565b6113f66113ee826113d0565b848454611355565b825550505050565b5f90565b61140a6113fe565b6114158184846113d9565b505050565b5b818110156114385761142d5f82611402565b60018101905061141b565b5050565b601f82111561147d5761144e81611328565b6114578461133a565b81016020851015611466578190505b61147a6114728561133a565b83018261141a565b50505b505050565b5f82821c905092915050565b5f61149d5f1984600802611482565b1980831691505092915050565b5f6114b5838361148e565b9150826002028217905092915050565b6114ce82611046565b67ffffffffffffffff8111156114e7576114e6610e3f565b5b6114f182546112f8565b6114fc82828561143c565b5f60209050601f83116001811461152d575f841561151b578287015190505b61152585826114aa565b86555061158c565b601f19841661153b86611328565b5f5b828110156115625784890151825560018201915060208501945060208101905061153d565b8683101561157f578489015161157b601f89168261148e565b8355505b6001600288020188555050505b505050505050565b5f60a0820190506115a75f83018861124f565b81810360208301526115b98187611088565b905081810360408301526115cd8186611088565b905081810360608301526115e18185611088565b90506115f06080830184611227565b9695505050505050565b5f819050919050565b5f67ffffffffffffffff82169050919050565b5f61163061162b611626846115fa565b6113a6565b611603565b9050919050565b61164081611616565b82525050565b5f6020820190506116595f830184611637565b92915050565b7f4576656e74506f642e6f6e6c794576656e744d616e616765723a2063616c6c655f8201527f72206973206e6f7420746865206f7261636c65206d616e61676572206164647260208201527f6573730000000000000000000000000000000000000000000000000000000000604082015250565b5f6116df604383611050565b91506116ea8261165f565b606082019050919050565b5f6020820190508181035f83015261170c816116d3565b9050919050565b5f815461171f816112f8565b6117298186611050565b9450600182165f811461174357600181146117595761178b565b60ff19831686528115156020028601935061178b565b61176285611328565b5f5b8381101561178357815481890152600182019150602081019050611764565b808801955050505b50505092915050565b5f6080820190506117a75f83018761124f565b81810360208301526117b98186611088565b905081810360408301526117cd8185611713565b905081810360608301526117e18184611713565b90509594505050505056fea264697066735822122063aca6860c0985407d3732ec1fcaccd7048003eaf4772e6e554e2a008e27932564736f6c63430008160033",
}

// EventPodABI is the input ABI used to generate the binding from.
// Deprecated: Use EventPodMetaData.ABI instead.
var EventPodABI = EventPodMetaData.ABI

// EventPodBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use EventPodMetaData.Bin instead.
var EventPodBin = EventPodMetaData.Bin

// DeployEventPod deploys a new Ethereum contract, binding an instance of EventPod to it.
func DeployEventPod(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *EventPod, error) {
	parsed, err := EventPodMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(EventPodBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &EventPod{EventPodCaller: EventPodCaller{contract: contract}, EventPodTransactor: EventPodTransactor{contract: contract}, EventPodFilterer: EventPodFilterer{contract: contract}}, nil
}

// EventPod is an auto generated Go binding around an Ethereum contract.
type EventPod struct {
	EventPodCaller     // Read-only binding to the contract
	EventPodTransactor // Write-only binding to the contract
	EventPodFilterer   // Log filterer for contract events
}

// EventPodCaller is an auto generated read-only Go binding around an Ethereum contract.
type EventPodCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventPodTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EventPodTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventPodFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EventPodFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventPodSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EventPodSession struct {
	Contract     *EventPod         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EventPodCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EventPodCallerSession struct {
	Contract *EventPodCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// EventPodTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EventPodTransactorSession struct {
	Contract     *EventPodTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// EventPodRaw is an auto generated low-level Go binding around an Ethereum contract.
type EventPodRaw struct {
	Contract *EventPod // Generic contract binding to access the raw methods on
}

// EventPodCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EventPodCallerRaw struct {
	Contract *EventPodCaller // Generic read-only contract binding to access the raw methods on
}

// EventPodTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EventPodTransactorRaw struct {
	Contract *EventPodTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEventPod creates a new instance of EventPod, bound to a specific deployed contract.
func NewEventPod(address common.Address, backend bind.ContractBackend) (*EventPod, error) {
	contract, err := bindEventPod(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EventPod{EventPodCaller: EventPodCaller{contract: contract}, EventPodTransactor: EventPodTransactor{contract: contract}, EventPodFilterer: EventPodFilterer{contract: contract}}, nil
}

// NewEventPodCaller creates a new read-only instance of EventPod, bound to a specific deployed contract.
func NewEventPodCaller(address common.Address, caller bind.ContractCaller) (*EventPodCaller, error) {
	contract, err := bindEventPod(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EventPodCaller{contract: contract}, nil
}

// NewEventPodTransactor creates a new write-only instance of EventPod, bound to a specific deployed contract.
func NewEventPodTransactor(address common.Address, transactor bind.ContractTransactor) (*EventPodTransactor, error) {
	contract, err := bindEventPod(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EventPodTransactor{contract: contract}, nil
}

// NewEventPodFilterer creates a new log filterer instance of EventPod, bound to a specific deployed contract.
func NewEventPodFilterer(address common.Address, filterer bind.ContractFilterer) (*EventPodFilterer, error) {
	contract, err := bindEventPod(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EventPodFilterer{contract: contract}, nil
}

// bindEventPod binds a generic wrapper to an already deployed contract.
func bindEventPod(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EventPodMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EventPod *EventPodRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EventPod.Contract.EventPodCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EventPod *EventPodRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventPod.Contract.EventPodTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EventPod *EventPodRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EventPod.Contract.EventPodTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EventPod *EventPodCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EventPod.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EventPod *EventPodTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventPod.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EventPod *EventPodTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EventPod.Contract.contract.Transact(opts, method, params...)
}

// EventManager is a free data retrieval call binding the contract method 0x8fd611be.
//
// Solidity: function eventManager() view returns(address)
func (_EventPod *EventPodCaller) EventManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EventPod.contract.Call(opts, &out, "eventManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EventManager is a free data retrieval call binding the contract method 0x8fd611be.
//
// Solidity: function eventManager() view returns(address)
func (_EventPod *EventPodSession) EventManager() (common.Address, error) {
	return _EventPod.Contract.EventManager(&_EventPod.CallOpts)
}

// EventManager is a free data retrieval call binding the contract method 0x8fd611be.
//
// Solidity: function eventManager() view returns(address)
func (_EventPod *EventPodCallerSession) EventManager() (common.Address, error) {
	return _EventPod.Contract.EventManager(&_EventPod.CallOpts)
}

// FetchEventResult is a free data retrieval call binding the contract method 0x22b7478b.
//
// Solidity: function fetchEventResult(uint256 requestId) view returns(string predictPosSide, string predictNegSid, string winner)
func (_EventPod *EventPodCaller) FetchEventResult(opts *bind.CallOpts, requestId *big.Int) (struct {
	PredictPosSide string
	PredictNegSid  string
	Winner         string
}, error) {
	var out []interface{}
	err := _EventPod.contract.Call(opts, &out, "fetchEventResult", requestId)

	outstruct := new(struct {
		PredictPosSide string
		PredictNegSid  string
		Winner         string
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PredictPosSide = *abi.ConvertType(out[0], new(string)).(*string)
	outstruct.PredictNegSid = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Winner = *abi.ConvertType(out[2], new(string)).(*string)

	return *outstruct, err

}

// FetchEventResult is a free data retrieval call binding the contract method 0x22b7478b.
//
// Solidity: function fetchEventResult(uint256 requestId) view returns(string predictPosSide, string predictNegSid, string winner)
func (_EventPod *EventPodSession) FetchEventResult(requestId *big.Int) (struct {
	PredictPosSide string
	PredictNegSid  string
	Winner         string
}, error) {
	return _EventPod.Contract.FetchEventResult(&_EventPod.CallOpts, requestId)
}

// FetchEventResult is a free data retrieval call binding the contract method 0x22b7478b.
//
// Solidity: function fetchEventResult(uint256 requestId) view returns(string predictPosSide, string predictNegSid, string winner)
func (_EventPod *EventPodCallerSession) FetchEventResult(requestId *big.Int) (struct {
	PredictPosSide string
	PredictNegSid  string
	Winner         string
}, error) {
	return _EventPod.Contract.FetchEventResult(&_EventPod.CallOpts, requestId)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EventPod *EventPodCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EventPod.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EventPod *EventPodSession) Owner() (common.Address, error) {
	return _EventPod.Contract.Owner(&_EventPod.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EventPod *EventPodCallerSession) Owner() (common.Address, error) {
	return _EventPod.Contract.Owner(&_EventPod.CallOpts)
}

// PredictEventMapping is a free data retrieval call binding the contract method 0xf062d906.
//
// Solidity: function predictEventMapping(uint256 ) view returns(uint256 requestId, string eventDescribe, string predictPosSide, string predictNegSide, string winner)
func (_EventPod *EventPodCaller) PredictEventMapping(opts *bind.CallOpts, arg0 *big.Int) (struct {
	RequestId      *big.Int
	EventDescribe  string
	PredictPosSide string
	PredictNegSide string
	Winner         string
}, error) {
	var out []interface{}
	err := _EventPod.contract.Call(opts, &out, "predictEventMapping", arg0)

	outstruct := new(struct {
		RequestId      *big.Int
		EventDescribe  string
		PredictPosSide string
		PredictNegSide string
		Winner         string
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.RequestId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.EventDescribe = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.PredictPosSide = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.PredictNegSide = *abi.ConvertType(out[3], new(string)).(*string)
	outstruct.Winner = *abi.ConvertType(out[4], new(string)).(*string)

	return *outstruct, err

}

// PredictEventMapping is a free data retrieval call binding the contract method 0xf062d906.
//
// Solidity: function predictEventMapping(uint256 ) view returns(uint256 requestId, string eventDescribe, string predictPosSide, string predictNegSide, string winner)
func (_EventPod *EventPodSession) PredictEventMapping(arg0 *big.Int) (struct {
	RequestId      *big.Int
	EventDescribe  string
	PredictPosSide string
	PredictNegSide string
	Winner         string
}, error) {
	return _EventPod.Contract.PredictEventMapping(&_EventPod.CallOpts, arg0)
}

// PredictEventMapping is a free data retrieval call binding the contract method 0xf062d906.
//
// Solidity: function predictEventMapping(uint256 ) view returns(uint256 requestId, string eventDescribe, string predictPosSide, string predictNegSide, string winner)
func (_EventPod *EventPodCallerSession) PredictEventMapping(arg0 *big.Int) (struct {
	RequestId      *big.Int
	EventDescribe  string
	PredictPosSide string
	PredictNegSide string
	Winner         string
}, error) {
	return _EventPod.Contract.PredictEventMapping(&_EventPod.CallOpts, arg0)
}

// CreateEvent is a paid mutator transaction binding the contract method 0x18bccb75.
//
// Solidity: function createEvent(uint256 _requestId, string _eventDescribe, string _predictPosSide, string _predictNegSide) returns()
func (_EventPod *EventPodTransactor) CreateEvent(opts *bind.TransactOpts, _requestId *big.Int, _eventDescribe string, _predictPosSide string, _predictNegSide string) (*types.Transaction, error) {
	return _EventPod.contract.Transact(opts, "createEvent", _requestId, _eventDescribe, _predictPosSide, _predictNegSide)
}

// CreateEvent is a paid mutator transaction binding the contract method 0x18bccb75.
//
// Solidity: function createEvent(uint256 _requestId, string _eventDescribe, string _predictPosSide, string _predictNegSide) returns()
func (_EventPod *EventPodSession) CreateEvent(_requestId *big.Int, _eventDescribe string, _predictPosSide string, _predictNegSide string) (*types.Transaction, error) {
	return _EventPod.Contract.CreateEvent(&_EventPod.TransactOpts, _requestId, _eventDescribe, _predictPosSide, _predictNegSide)
}

// CreateEvent is a paid mutator transaction binding the contract method 0x18bccb75.
//
// Solidity: function createEvent(uint256 _requestId, string _eventDescribe, string _predictPosSide, string _predictNegSide) returns()
func (_EventPod *EventPodTransactorSession) CreateEvent(_requestId *big.Int, _eventDescribe string, _predictPosSide string, _predictNegSide string) (*types.Transaction, error) {
	return _EventPod.Contract.CreateEvent(&_EventPod.TransactOpts, _requestId, _eventDescribe, _predictPosSide, _predictNegSide)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _initialOwner, address _eventManager) returns()
func (_EventPod *EventPodTransactor) Initialize(opts *bind.TransactOpts, _initialOwner common.Address, _eventManager common.Address) (*types.Transaction, error) {
	return _EventPod.contract.Transact(opts, "initialize", _initialOwner, _eventManager)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _initialOwner, address _eventManager) returns()
func (_EventPod *EventPodSession) Initialize(_initialOwner common.Address, _eventManager common.Address) (*types.Transaction, error) {
	return _EventPod.Contract.Initialize(&_EventPod.TransactOpts, _initialOwner, _eventManager)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _initialOwner, address _eventManager) returns()
func (_EventPod *EventPodTransactorSession) Initialize(_initialOwner common.Address, _eventManager common.Address) (*types.Transaction, error) {
	return _EventPod.Contract.Initialize(&_EventPod.TransactOpts, _initialOwner, _eventManager)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EventPod *EventPodTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventPod.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EventPod *EventPodSession) RenounceOwnership() (*types.Transaction, error) {
	return _EventPod.Contract.RenounceOwnership(&_EventPod.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EventPod *EventPodTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _EventPod.Contract.RenounceOwnership(&_EventPod.TransactOpts)
}

// SetEventManager is a paid mutator transaction binding the contract method 0x596fd76e.
//
// Solidity: function setEventManager(address _eventManager) returns()
func (_EventPod *EventPodTransactor) SetEventManager(opts *bind.TransactOpts, _eventManager common.Address) (*types.Transaction, error) {
	return _EventPod.contract.Transact(opts, "setEventManager", _eventManager)
}

// SetEventManager is a paid mutator transaction binding the contract method 0x596fd76e.
//
// Solidity: function setEventManager(address _eventManager) returns()
func (_EventPod *EventPodSession) SetEventManager(_eventManager common.Address) (*types.Transaction, error) {
	return _EventPod.Contract.SetEventManager(&_EventPod.TransactOpts, _eventManager)
}

// SetEventManager is a paid mutator transaction binding the contract method 0x596fd76e.
//
// Solidity: function setEventManager(address _eventManager) returns()
func (_EventPod *EventPodTransactorSession) SetEventManager(_eventManager common.Address) (*types.Transaction, error) {
	return _EventPod.Contract.SetEventManager(&_EventPod.TransactOpts, _eventManager)
}

// SubmitEventResult is a paid mutator transaction binding the contract method 0x7ff41a41.
//
// Solidity: function submitEventResult(uint256 _requestId, string _winner) returns()
func (_EventPod *EventPodTransactor) SubmitEventResult(opts *bind.TransactOpts, _requestId *big.Int, _winner string) (*types.Transaction, error) {
	return _EventPod.contract.Transact(opts, "submitEventResult", _requestId, _winner)
}

// SubmitEventResult is a paid mutator transaction binding the contract method 0x7ff41a41.
//
// Solidity: function submitEventResult(uint256 _requestId, string _winner) returns()
func (_EventPod *EventPodSession) SubmitEventResult(_requestId *big.Int, _winner string) (*types.Transaction, error) {
	return _EventPod.Contract.SubmitEventResult(&_EventPod.TransactOpts, _requestId, _winner)
}

// SubmitEventResult is a paid mutator transaction binding the contract method 0x7ff41a41.
//
// Solidity: function submitEventResult(uint256 _requestId, string _winner) returns()
func (_EventPod *EventPodTransactorSession) SubmitEventResult(_requestId *big.Int, _winner string) (*types.Transaction, error) {
	return _EventPod.Contract.SubmitEventResult(&_EventPod.TransactOpts, _requestId, _winner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EventPod *EventPodTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _EventPod.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EventPod *EventPodSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EventPod.Contract.TransferOwnership(&_EventPod.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EventPod *EventPodTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EventPod.Contract.TransferOwnership(&_EventPod.TransactOpts, newOwner)
}

// EventPodCreatePredictEventIterator is returned from FilterCreatePredictEvent and is used to iterate over the raw logs and unpacked data for CreatePredictEvent events raised by the EventPod contract.
type EventPodCreatePredictEventIterator struct {
	Event *EventPodCreatePredictEvent // Event containing the contract specifics and raw log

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
func (it *EventPodCreatePredictEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventPodCreatePredictEvent)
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
		it.Event = new(EventPodCreatePredictEvent)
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
func (it *EventPodCreatePredictEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventPodCreatePredictEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventPodCreatePredictEvent represents a CreatePredictEvent event raised by the EventPod contract.
type EventPodCreatePredictEvent struct {
	RequestId      *big.Int
	EventDescribe  string
	PredictPosSide string
	PredictNegSid  string
	PodAddress     common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterCreatePredictEvent is a free log retrieval operation binding the contract event 0x923d73dcea8df29de0e60ca3cd68e149b15ea61ec33406c7991fe3df35cff4c0.
//
// Solidity: event CreatePredictEvent(uint256 requestId, string eventDescribe, string predictPosSide, string predictNegSid, address podAddress)
func (_EventPod *EventPodFilterer) FilterCreatePredictEvent(opts *bind.FilterOpts) (*EventPodCreatePredictEventIterator, error) {

	logs, sub, err := _EventPod.contract.FilterLogs(opts, "CreatePredictEvent")
	if err != nil {
		return nil, err
	}
	return &EventPodCreatePredictEventIterator{contract: _EventPod.contract, event: "CreatePredictEvent", logs: logs, sub: sub}, nil
}

// WatchCreatePredictEvent is a free log subscription operation binding the contract event 0x923d73dcea8df29de0e60ca3cd68e149b15ea61ec33406c7991fe3df35cff4c0.
//
// Solidity: event CreatePredictEvent(uint256 requestId, string eventDescribe, string predictPosSide, string predictNegSid, address podAddress)
func (_EventPod *EventPodFilterer) WatchCreatePredictEvent(opts *bind.WatchOpts, sink chan<- *EventPodCreatePredictEvent) (event.Subscription, error) {

	logs, sub, err := _EventPod.contract.WatchLogs(opts, "CreatePredictEvent")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventPodCreatePredictEvent)
				if err := _EventPod.contract.UnpackLog(event, "CreatePredictEvent", log); err != nil {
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

// ParseCreatePredictEvent is a log parse operation binding the contract event 0x923d73dcea8df29de0e60ca3cd68e149b15ea61ec33406c7991fe3df35cff4c0.
//
// Solidity: event CreatePredictEvent(uint256 requestId, string eventDescribe, string predictPosSide, string predictNegSid, address podAddress)
func (_EventPod *EventPodFilterer) ParseCreatePredictEvent(log types.Log) (*EventPodCreatePredictEvent, error) {
	event := new(EventPodCreatePredictEvent)
	if err := _EventPod.contract.UnpackLog(event, "CreatePredictEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventPodInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the EventPod contract.
type EventPodInitializedIterator struct {
	Event *EventPodInitialized // Event containing the contract specifics and raw log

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
func (it *EventPodInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventPodInitialized)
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
		it.Event = new(EventPodInitialized)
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
func (it *EventPodInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventPodInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventPodInitialized represents a Initialized event raised by the EventPod contract.
type EventPodInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EventPod *EventPodFilterer) FilterInitialized(opts *bind.FilterOpts) (*EventPodInitializedIterator, error) {

	logs, sub, err := _EventPod.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &EventPodInitializedIterator{contract: _EventPod.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EventPod *EventPodFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *EventPodInitialized) (event.Subscription, error) {

	logs, sub, err := _EventPod.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventPodInitialized)
				if err := _EventPod.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_EventPod *EventPodFilterer) ParseInitialized(log types.Log) (*EventPodInitialized, error) {
	event := new(EventPodInitialized)
	if err := _EventPod.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventPodOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the EventPod contract.
type EventPodOwnershipTransferredIterator struct {
	Event *EventPodOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *EventPodOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventPodOwnershipTransferred)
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
		it.Event = new(EventPodOwnershipTransferred)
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
func (it *EventPodOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventPodOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventPodOwnershipTransferred represents a OwnershipTransferred event raised by the EventPod contract.
type EventPodOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EventPod *EventPodFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*EventPodOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EventPod.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &EventPodOwnershipTransferredIterator{contract: _EventPod.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EventPod *EventPodFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *EventPodOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EventPod.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventPodOwnershipTransferred)
				if err := _EventPod.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_EventPod *EventPodFilterer) ParseOwnershipTransferred(log types.Log) (*EventPodOwnershipTransferred, error) {
	event := new(EventPodOwnershipTransferred)
	if err := _EventPod.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventPodPredictEventResultIterator is returned from FilterPredictEventResult and is used to iterate over the raw logs and unpacked data for PredictEventResult events raised by the EventPod contract.
type EventPodPredictEventResultIterator struct {
	Event *EventPodPredictEventResult // Event containing the contract specifics and raw log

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
func (it *EventPodPredictEventResultIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventPodPredictEventResult)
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
		it.Event = new(EventPodPredictEventResult)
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
func (it *EventPodPredictEventResultIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventPodPredictEventResultIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventPodPredictEventResult represents a PredictEventResult event raised by the EventPod contract.
type EventPodPredictEventResult struct {
	RequestId      *big.Int
	Winner         string
	PredictPosSide string
	PredictNegSid  string
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterPredictEventResult is a free log retrieval operation binding the contract event 0x5b0d608efea9294ea891b8ac4430c7110170d535eda73dae09923dbfb8e73d57.
//
// Solidity: event PredictEventResult(uint256 requestId, string winner, string predictPosSide, string predictNegSid)
func (_EventPod *EventPodFilterer) FilterPredictEventResult(opts *bind.FilterOpts) (*EventPodPredictEventResultIterator, error) {

	logs, sub, err := _EventPod.contract.FilterLogs(opts, "PredictEventResult")
	if err != nil {
		return nil, err
	}
	return &EventPodPredictEventResultIterator{contract: _EventPod.contract, event: "PredictEventResult", logs: logs, sub: sub}, nil
}

// WatchPredictEventResult is a free log subscription operation binding the contract event 0x5b0d608efea9294ea891b8ac4430c7110170d535eda73dae09923dbfb8e73d57.
//
// Solidity: event PredictEventResult(uint256 requestId, string winner, string predictPosSide, string predictNegSid)
func (_EventPod *EventPodFilterer) WatchPredictEventResult(opts *bind.WatchOpts, sink chan<- *EventPodPredictEventResult) (event.Subscription, error) {

	logs, sub, err := _EventPod.contract.WatchLogs(opts, "PredictEventResult")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventPodPredictEventResult)
				if err := _EventPod.contract.UnpackLog(event, "PredictEventResult", log); err != nil {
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

// ParsePredictEventResult is a log parse operation binding the contract event 0x5b0d608efea9294ea891b8ac4430c7110170d535eda73dae09923dbfb8e73d57.
//
// Solidity: event PredictEventResult(uint256 requestId, string winner, string predictPosSide, string predictNegSid)
func (_EventPod *EventPodFilterer) ParsePredictEventResult(log types.Log) (*EventPodPredictEventResult, error) {
	event := new(EventPodPredictEventResult)
	if err := _EventPod.contract.UnpackLog(event, "PredictEventResult", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
