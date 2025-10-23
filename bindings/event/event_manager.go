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

// IEventManagerPredictEvents is an auto generated low-level Go binding around an user-defined struct.
type IEventManagerPredictEvents struct {
	RequestId   *big.Int
	Winner      string
	BlockHash   [32]byte
	BlockNumber *big.Int
	MsgHash     [32]byte
}

// EventManagerMetaData contains all meta data concerning the EventManager contract.
var EventManagerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOrRemoveOperatorWhitelist\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"isAdd\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"aggregatorAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"blsApkRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIBLSApkRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deRegisterOperator\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fillEventResultWithSignature\",\"inputs\":[{\"name\":\"eventPod\",\"type\":\"address\",\"internalType\":\"contractIEventPod\"},{\"name\":\"predictEvents\",\"type\":\"tuple\",\"internalType\":\"structIEventManager.PredictEvents\",\"components\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"winner\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"blockHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"blockNumber\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"msgHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"oracleNonSignerAndSignature\",\"type\":\"tuple\",\"internalType\":\"structIBLSApkRegistry.OracleNonSignerAndSignature\",\"components\":[{\"name\":\"nonSignerPubkeys\",\"type\":\"tuple[]\",\"internalType\":\"structBN254.G1Point[]\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"apkG2\",\"type\":\"tuple\",\"internalType\":\"structBN254.G2Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"},{\"name\":\"Y\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"}]},{\"name\":\"sigma\",\"type\":\"tuple\",\"internalType\":\"structBN254.G1Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"totalStake\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_blsApkRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"operatorWhitelist\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"podIsWhitelistedForFill\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerOperator\",\"inputs\":[{\"name\":\"nodeUrl\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAggregatorAddress\",\"inputs\":[{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorDeRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"nodeUrl\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PodAddedToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PodRemoveToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VerifyPredictEventSig\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"totalStaking\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"signatoryRecordHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"winner\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801562000010575f80fd5b50620000216200002760201b60201c565b620001ae565b5f620000386200012b60201b60201c565b9050805f0160089054906101000a900460ff161562000083576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b67ffffffffffffffff8016815f015f9054906101000a900467ffffffffffffffff1667ffffffffffffffff1614620001285767ffffffffffffffff815f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d267ffffffffffffffff6040516200011f919062000193565b60405180910390a15b50565b5f806200013d6200014660201b60201c565b90508091505090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b5f67ffffffffffffffff82169050919050565b6200018d816200016f565b82525050565b5f602082019050620001a85f83018462000182565b92915050565b6121be80620001bc5f395ff3fe608060405234801561000f575f80fd5b50600436106100f3575f3560e01c80637943b99f11610095578063c0c53b8b11610064578063c0c53b8b14610221578063e03c86321461023d578063f2fde38b1461026d578063fa5db51b14610289576100f3565b80637943b99f146101c15780638da5cb5b146101dd578063a2a21116146101fb578063b9a0634d14610217576100f3565b80633fd407d4116100d15780633fd407d41461014d57806347b324481461017d5780635df4594614610199578063715018a6146101b7576100f3565b8063097c4af1146100f75780631874a31814610113578063380bbe531461012f575b5f80fd5b610111600480360381019061010c91906112f9565b6102a5565b005b61012d6004803603810190610128919061172e565b610407565b005b6101376106e1565b60405161014491906117c5565b60405180910390f35b61016760048036038101906101629190611808565b610706565b604051610174919061184d565b60405180910390f35b61019760048036038101906101929190611808565b610723565b005b6101a16107dc565b6040516101ae91906118c1565b60405180910390f35b6101bf6107ff565b005b6101db60048036038101906101d69190611808565b610812565b005b6101e5610930565b6040516101f291906117c5565b60405180910390f35b61021560048036038101906102109190611808565b610965565b005b61021f610a82565b005b61023b600480360381019061023691906118da565b610bc9565b005b61025760048036038101906102529190611808565b610d56565b604051610264919061184d565b60405180910390f35b61028760048036038101906102829190611808565b610d73565b005b6102a3600480360381019061029e9190611954565b610df7565b005b60035f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff1661032e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161032590611a38565b60405180910390fd5b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16633682a450336040518263ffffffff1660e01b815260040161038691906117c5565b5f604051808303815f87803b15801561039d575f80fd5b505af11580156103af573d5f803e3d5ffd5b505050503373ffffffffffffffffffffffffffffffffffffffff167f11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f580583836040516103fb929190611a90565b60405180910390a25050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610496576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161048d90611b22565b60405180910390fd5b8260025f8273ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16610520576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161051790611bb0565b60405180910390fd5b5f805f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166318f7ef2c86608001358760600135876040518463ffffffff1660e01b815260040161058693929190611dfd565b6040805180830381865afa1580156105a0573d5f803e3d5ffd5b505050506040513d601f19601f820116820180604052508101906105c49190611e77565b915091505f8580602001906105d99190611ec1565b8080601f0160208091040260200160405190810160405280939291908181526020018383808284375f81840152601f19601f8201169050808301925050505050505090508673ffffffffffffffffffffffffffffffffffffffff16637ff41a41875f013588806020019061064d9190611ec1565b6040518463ffffffff1660e01b815260040161066b93929190611f23565b5f604051808303815f87803b158015610682575f80fd5b505af1158015610694573d5f803e3d5ffd5b505050507fcd070e92e1aa3867feed9fa674529e5a69543ef507f437ef3cb6ba0864548c76865f01358484846040516106d09493929190611fbd565b60405180910390a150505050505050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6002602052805f5260405f205f915054906101000a900460ff1681565b61072b610f4c565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610799576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161079090612077565b60405180910390fd5b8060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b610807610f4c565b6108105f610fd3565b565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146108a1576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161089890611b22565b60405180910390fd5b600160025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055507f0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe9568160405161092591906117c5565b60405180910390a150565b5f8061093a6110a4565b9050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1691505090565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146109f4576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016109eb90611b22565b60405180910390fd5b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055507fa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f81604051610a7791906117c5565b60405180910390a150565b60035f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16610b0b576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610b0290611a38565b60405180910390fd5b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d8cf98ca336040518263ffffffff1660e01b8152600401610b6391906117c5565b5f604051808303815f87803b158015610b7a575f80fd5b505af1158015610b8c573d5f803e3d5ffd5b505050507fb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d7333604051610bbf91906117c5565b60405180910390a1565b5f610bd26110cb565b90505f815f0160089054906101000a900460ff161590505f825f015f9054906101000a900467ffffffffffffffff1690505f808267ffffffffffffffff16148015610c1a5750825b90505f60018367ffffffffffffffff16148015610c4d57505f3073ffffffffffffffffffffffffffffffffffffffff163b145b905081158015610c5b575080155b15610c92576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6001855f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055508315610cdf576001855f0160086101000a81548160ff0219169083151502179055505b610ce8886110de565b610cf287876110f2565b8315610d4c575f855f0160086101000a81548160ff0219169083151502179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d26001604051610d4391906120e1565b60405180910390a15b5050505050505050565b6003602052805f5260405f205f915054906101000a900460ff1681565b610d7b610f4c565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610deb575f6040517f1e4fbdf7000000000000000000000000000000000000000000000000000000008152600401610de291906117c5565b60405180910390fd5b610df481610fd3565b50565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610e86576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610e7d90611b22565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610ef4576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610eeb9061216a565b60405180910390fd5b8060035f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055505050565b610f54611175565b73ffffffffffffffffffffffffffffffffffffffff16610f72610930565b73ffffffffffffffffffffffffffffffffffffffff1614610fd157610f95611175565b6040517f118cdaa7000000000000000000000000000000000000000000000000000000008152600401610fc891906117c5565b60405180910390fd5b565b5f610fdc6110a4565b90505f815f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905082825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508273ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a3505050565b5f7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300905090565b5f806110d561117c565b90508091505090565b6110e66111a5565b6110ef816111e5565b50565b815f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055505050565b5f33905090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b6111ad611269565b6111e3576040517fd7e6bcf800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b565b6111ed6111a5565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff160361125d575f6040517f1e4fbdf700000000000000000000000000000000000000000000000000000000815260040161125491906117c5565b60405180910390fd5b61126681610fd3565b50565b5f6112726110cb565b5f0160089054906101000a900460ff16905090565b5f604051905090565b5f80fd5b5f80fd5b5f80fd5b5f80fd5b5f80fd5b5f8083601f8401126112b9576112b8611298565b5b8235905067ffffffffffffffff8111156112d6576112d561129c565b5b6020830191508360018202830111156112f2576112f16112a0565b5b9250929050565b5f806020838503121561130f5761130e611290565b5b5f83013567ffffffffffffffff81111561132c5761132b611294565b5b611338858286016112a4565b92509250509250929050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61136d82611344565b9050919050565b5f61137e82611363565b9050919050565b61138e81611374565b8114611398575f80fd5b50565b5f813590506113a981611385565b92915050565b5f80fd5b5f60a082840312156113c8576113c76113af565b5b81905092915050565b5f80fd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b61141b826113d5565b810181811067ffffffffffffffff8211171561143a576114396113e5565b5b80604052505050565b5f61144c611287565b90506114588282611412565b919050565b5f80fd5b5f67ffffffffffffffff82111561147b5761147a6113e5565b5b602082029050602081019050919050565b5f819050919050565b61149e8161148c565b81146114a8575f80fd5b50565b5f813590506114b981611495565b92915050565b5f604082840312156114d4576114d36113d1565b5b6114de6040611443565b90505f6114ed848285016114ab565b5f830152506020611500848285016114ab565b60208301525092915050565b5f61151e61151984611461565b611443565b90508083825260208201905060408402830185811115611541576115406112a0565b5b835b8181101561156a578061155688826114bf565b845260208401935050604081019050611543565b5050509392505050565b5f82601f83011261158857611587611298565b5b813561159884826020860161150c565b91505092915050565b5f67ffffffffffffffff8211156115bb576115ba6113e5565b5b602082029050919050565b5f6115d86115d3846115a1565b611443565b905080602084028301858111156115f2576115f16112a0565b5b835b8181101561161b578061160788826114ab565b8452602084019350506020810190506115f4565b5050509392505050565b5f82601f83011261163957611638611298565b5b60026116468482856115c6565b91505092915050565b5f60808284031215611664576116636113d1565b5b61166e6040611443565b90505f61167d84828501611625565b5f83015250604061169084828501611625565b60208301525092915050565b5f61010082840312156116b2576116b16113d1565b5b6116bc6080611443565b90505f82013567ffffffffffffffff8111156116db576116da61145d565b5b6116e784828501611574565b5f8301525060206116fa8482850161164f565b60208301525060a061170e848285016114bf565b60408301525060e0611722848285016114ab565b60608301525092915050565b5f805f6060848603121561174557611744611290565b5b5f6117528682870161139b565b935050602084013567ffffffffffffffff81111561177357611772611294565b5b61177f868287016113b3565b925050604084013567ffffffffffffffff8111156117a05761179f611294565b5b6117ac8682870161169c565b9150509250925092565b6117bf81611363565b82525050565b5f6020820190506117d85f8301846117b6565b92915050565b6117e781611363565b81146117f1575f80fd5b50565b5f81359050611802816117de565b92915050565b5f6020828403121561181d5761181c611290565b5b5f61182a848285016117f4565b91505092915050565b5f8115159050919050565b61184781611833565b82525050565b5f6020820190506118605f83018461183e565b92915050565b5f819050919050565b5f61188961188461187f84611344565b611866565b611344565b9050919050565b5f61189a8261186f565b9050919050565b5f6118ab82611890565b9050919050565b6118bb816118a1565b82525050565b5f6020820190506118d45f8301846118b2565b92915050565b5f805f606084860312156118f1576118f0611290565b5b5f6118fe868287016117f4565b935050602061190f868287016117f4565b9250506040611920868287016117f4565b9150509250925092565b61193381611833565b811461193d575f80fd5b50565b5f8135905061194e8161192a565b92915050565b5f806040838503121561196a57611969611290565b5b5f611977858286016117f4565b925050602061198885828601611940565b9150509250929050565b5f82825260208201905092915050565b7f506f644d616e616765722e72656769737465724f70657261746f723a207468695f8201527f7320616464726573732068617665206e6f74207065726d697373696f6e20746f60208201527f2072656769737465722000000000000000000000000000000000000000000000604082015250565b5f611a22604a83611992565b9150611a2d826119a2565b606082019050919050565b5f6020820190508181035f830152611a4f81611a16565b9050919050565b828183375f83830152505050565b5f611a6f8385611992565b9350611a7c838584611a56565b611a85836113d5565b840190509392505050565b5f6020820190508181035f830152611aa9818486611a64565b90509392505050565b7f506f644d616e616765722e6f6e6c7941676772656761746f724d616e616765725f8201527f3a206e6f74207468652061676772656761746f72206164647265737300000000602082015250565b5f611b0c603c83611992565b9150611b1782611ab2565b604082019050919050565b5f6020820190508181035f830152611b3981611b00565b9050919050565b7f506f644d616e616765722e6f6e6c79506f6457686974656c6973746564466f725f8201527f46696c6c3a20706f64206e6f742077686974656c697374656400000000000000602082015250565b5f611b9a603983611992565b9150611ba582611b40565b604082019050919050565b5f6020820190508181035f830152611bc781611b8e565b9050919050565b5f819050919050565b611be081611bce565b82525050565b611bef8161148c565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b611c278161148c565b82525050565b604082015f820151611c415f850182611c1e565b506020820151611c546020850182611c1e565b50505050565b5f611c658383611c2d565b60408301905092915050565b5f602082019050919050565b5f611c8782611bf5565b611c918185611bff565b9350611c9c83611c0f565b805f5b83811015611ccc578151611cb38882611c5a565b9750611cbe83611c71565b925050600181019050611c9f565b5085935050505092915050565b5f60029050919050565b5f81905092915050565b5f819050919050565b5f611d018383611c1e565b60208301905092915050565b5f602082019050919050565b611d2281611cd9565b611d2c8184611ce3565b9250611d3782611ced565b805f5b83811015611d67578151611d4e8782611cf6565b9650611d5983611d0d565b925050600181019050611d3a565b505050505050565b608082015f820151611d835f850182611d19565b506020820151611d966040850182611d19565b50505050565b5f61010083015f8301518482035f860152611db78282611c7d565b9150506020830151611dcc6020860182611d6f565b506040830151611ddf60a0860182611c2d565b506060830151611df260e0860182611c1e565b508091505092915050565b5f606082019050611e105f830186611bd7565b611e1d6020830185611be6565b8181036040830152611e2f8184611d9c565b9050949350505050565b5f81519050611e4781611495565b92915050565b611e5681611bce565b8114611e60575f80fd5b50565b5f81519050611e7181611e4d565b92915050565b5f8060408385031215611e8d57611e8c611290565b5b5f611e9a85828601611e39565b9250506020611eab85828601611e63565b9150509250929050565b5f80fd5b5f80fd5b5f80fd5b5f8083356001602003843603038112611edd57611edc611eb5565b5b80840192508235915067ffffffffffffffff821115611eff57611efe611eb9565b5b602083019250600182023603831315611f1b57611f1a611ebd565b5b509250929050565b5f604082019050611f365f830186611be6565b8181036020830152611f49818486611a64565b9050949350505050565b5f81519050919050565b5f5b83811015611f7a578082015181840152602081019050611f5f565b5f8484015250505050565b5f611f8f82611f53565b611f998185611992565b9350611fa9818560208601611f5d565b611fb2816113d5565b840191505092915050565b5f608082019050611fd05f830187611be6565b611fdd6020830186611be6565b611fea6040830185611bd7565b8181036060830152611ffc8184611f85565b905095945050505050565b7f506f644d616e616765722e61646441676772656761746f723a206167677265675f8201527f61746f72416464726573732061646472657373206973207a65726f0000000000602082015250565b5f612061603b83611992565b915061206c82612007565b604082019050919050565b5f6020820190508181035f83015261208e81612055565b9050919050565b5f819050919050565b5f67ffffffffffffffff82169050919050565b5f6120cb6120c66120c184612095565b611866565b61209e565b9050919050565b6120db816120b1565b82525050565b5f6020820190506120f45f8301846120d2565b92915050565b7f506f644d616e616765722e6164644f70657261746f7257686974656c6973743a5f8201527f206f70657261746f722061646472657373206973207a65726f00000000000000602082015250565b5f612154603983611992565b915061215f826120fa565b604082019050919050565b5f6020820190508181035f83015261218181612148565b905091905056fea2646970667358221220d5993258b556aacc0003e5428a0ca135abba7a2969a61993041c76b3b6982d6264736f6c63430008160033",
}

// EventManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use EventManagerMetaData.ABI instead.
var EventManagerABI = EventManagerMetaData.ABI

// EventManagerBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use EventManagerMetaData.Bin instead.
var EventManagerBin = EventManagerMetaData.Bin

// DeployEventManager deploys a new Ethereum contract, binding an instance of EventManager to it.
func DeployEventManager(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *EventManager, error) {
	parsed, err := EventManagerMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(EventManagerBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &EventManager{EventManagerCaller: EventManagerCaller{contract: contract}, EventManagerTransactor: EventManagerTransactor{contract: contract}, EventManagerFilterer: EventManagerFilterer{contract: contract}}, nil
}

// EventManager is an auto generated Go binding around an Ethereum contract.
type EventManager struct {
	EventManagerCaller     // Read-only binding to the contract
	EventManagerTransactor // Write-only binding to the contract
	EventManagerFilterer   // Log filterer for contract events
}

// EventManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type EventManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EventManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EventManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EventManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EventManagerSession struct {
	Contract     *EventManager     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EventManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EventManagerCallerSession struct {
	Contract *EventManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// EventManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EventManagerTransactorSession struct {
	Contract     *EventManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// EventManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type EventManagerRaw struct {
	Contract *EventManager // Generic contract binding to access the raw methods on
}

// EventManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EventManagerCallerRaw struct {
	Contract *EventManagerCaller // Generic read-only contract binding to access the raw methods on
}

// EventManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EventManagerTransactorRaw struct {
	Contract *EventManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEventManager creates a new instance of EventManager, bound to a specific deployed contract.
func NewEventManager(address common.Address, backend bind.ContractBackend) (*EventManager, error) {
	contract, err := bindEventManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EventManager{EventManagerCaller: EventManagerCaller{contract: contract}, EventManagerTransactor: EventManagerTransactor{contract: contract}, EventManagerFilterer: EventManagerFilterer{contract: contract}}, nil
}

// NewEventManagerCaller creates a new read-only instance of EventManager, bound to a specific deployed contract.
func NewEventManagerCaller(address common.Address, caller bind.ContractCaller) (*EventManagerCaller, error) {
	contract, err := bindEventManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EventManagerCaller{contract: contract}, nil
}

// NewEventManagerTransactor creates a new write-only instance of EventManager, bound to a specific deployed contract.
func NewEventManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*EventManagerTransactor, error) {
	contract, err := bindEventManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EventManagerTransactor{contract: contract}, nil
}

// NewEventManagerFilterer creates a new log filterer instance of EventManager, bound to a specific deployed contract.
func NewEventManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*EventManagerFilterer, error) {
	contract, err := bindEventManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EventManagerFilterer{contract: contract}, nil
}

// bindEventManager binds a generic wrapper to an already deployed contract.
func bindEventManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EventManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EventManager *EventManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EventManager.Contract.EventManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EventManager *EventManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventManager.Contract.EventManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EventManager *EventManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EventManager.Contract.EventManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EventManager *EventManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EventManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EventManager *EventManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EventManager *EventManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EventManager.Contract.contract.Transact(opts, method, params...)
}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_EventManager *EventManagerCaller) AggregatorAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EventManager.contract.Call(opts, &out, "aggregatorAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_EventManager *EventManagerSession) AggregatorAddress() (common.Address, error) {
	return _EventManager.Contract.AggregatorAddress(&_EventManager.CallOpts)
}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_EventManager *EventManagerCallerSession) AggregatorAddress() (common.Address, error) {
	return _EventManager.Contract.AggregatorAddress(&_EventManager.CallOpts)
}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_EventManager *EventManagerCaller) BlsApkRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EventManager.contract.Call(opts, &out, "blsApkRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_EventManager *EventManagerSession) BlsApkRegistry() (common.Address, error) {
	return _EventManager.Contract.BlsApkRegistry(&_EventManager.CallOpts)
}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_EventManager *EventManagerCallerSession) BlsApkRegistry() (common.Address, error) {
	return _EventManager.Contract.BlsApkRegistry(&_EventManager.CallOpts)
}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_EventManager *EventManagerCaller) OperatorWhitelist(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _EventManager.contract.Call(opts, &out, "operatorWhitelist", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_EventManager *EventManagerSession) OperatorWhitelist(arg0 common.Address) (bool, error) {
	return _EventManager.Contract.OperatorWhitelist(&_EventManager.CallOpts, arg0)
}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_EventManager *EventManagerCallerSession) OperatorWhitelist(arg0 common.Address) (bool, error) {
	return _EventManager.Contract.OperatorWhitelist(&_EventManager.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EventManager *EventManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EventManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EventManager *EventManagerSession) Owner() (common.Address, error) {
	return _EventManager.Contract.Owner(&_EventManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EventManager *EventManagerCallerSession) Owner() (common.Address, error) {
	return _EventManager.Contract.Owner(&_EventManager.CallOpts)
}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_EventManager *EventManagerCaller) PodIsWhitelistedForFill(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _EventManager.contract.Call(opts, &out, "podIsWhitelistedForFill", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_EventManager *EventManagerSession) PodIsWhitelistedForFill(arg0 common.Address) (bool, error) {
	return _EventManager.Contract.PodIsWhitelistedForFill(&_EventManager.CallOpts, arg0)
}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_EventManager *EventManagerCallerSession) PodIsWhitelistedForFill(arg0 common.Address) (bool, error) {
	return _EventManager.Contract.PodIsWhitelistedForFill(&_EventManager.CallOpts, arg0)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_EventManager *EventManagerTransactor) AddOrRemoveOperatorWhitelist(opts *bind.TransactOpts, operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "addOrRemoveOperatorWhitelist", operator, isAdd)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_EventManager *EventManagerSession) AddOrRemoveOperatorWhitelist(operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _EventManager.Contract.AddOrRemoveOperatorWhitelist(&_EventManager.TransactOpts, operator, isAdd)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_EventManager *EventManagerTransactorSession) AddOrRemoveOperatorWhitelist(operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _EventManager.Contract.AddOrRemoveOperatorWhitelist(&_EventManager.TransactOpts, operator, isAdd)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_EventManager *EventManagerTransactor) AddOraclePodToFillWhitelist(opts *bind.TransactOpts, pod common.Address) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "addOraclePodToFillWhitelist", pod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_EventManager *EventManagerSession) AddOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.AddOraclePodToFillWhitelist(&_EventManager.TransactOpts, pod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_EventManager *EventManagerTransactorSession) AddOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.AddOraclePodToFillWhitelist(&_EventManager.TransactOpts, pod)
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_EventManager *EventManagerTransactor) DeRegisterOperator(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "deRegisterOperator")
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_EventManager *EventManagerSession) DeRegisterOperator() (*types.Transaction, error) {
	return _EventManager.Contract.DeRegisterOperator(&_EventManager.TransactOpts)
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_EventManager *EventManagerTransactorSession) DeRegisterOperator() (*types.Transaction, error) {
	return _EventManager.Contract.DeRegisterOperator(&_EventManager.TransactOpts)
}

// FillEventResultWithSignature is a paid mutator transaction binding the contract method 0x1874a318.
//
// Solidity: function fillEventResultWithSignature(address eventPod, (uint256,string,bytes32,uint256,bytes32) predictEvents, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_EventManager *EventManagerTransactor) FillEventResultWithSignature(opts *bind.TransactOpts, eventPod common.Address, predictEvents IEventManagerPredictEvents, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "fillEventResultWithSignature", eventPod, predictEvents, oracleNonSignerAndSignature)
}

// FillEventResultWithSignature is a paid mutator transaction binding the contract method 0x1874a318.
//
// Solidity: function fillEventResultWithSignature(address eventPod, (uint256,string,bytes32,uint256,bytes32) predictEvents, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_EventManager *EventManagerSession) FillEventResultWithSignature(eventPod common.Address, predictEvents IEventManagerPredictEvents, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _EventManager.Contract.FillEventResultWithSignature(&_EventManager.TransactOpts, eventPod, predictEvents, oracleNonSignerAndSignature)
}

// FillEventResultWithSignature is a paid mutator transaction binding the contract method 0x1874a318.
//
// Solidity: function fillEventResultWithSignature(address eventPod, (uint256,string,bytes32,uint256,bytes32) predictEvents, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_EventManager *EventManagerTransactorSession) FillEventResultWithSignature(eventPod common.Address, predictEvents IEventManagerPredictEvents, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _EventManager.Contract.FillEventResultWithSignature(&_EventManager.TransactOpts, eventPod, predictEvents, oracleNonSignerAndSignature)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_EventManager *EventManagerTransactor) Initialize(opts *bind.TransactOpts, _initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "initialize", _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_EventManager *EventManagerSession) Initialize(_initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.Initialize(&_EventManager.TransactOpts, _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_EventManager *EventManagerTransactorSession) Initialize(_initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.Initialize(&_EventManager.TransactOpts, _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_EventManager *EventManagerTransactor) RegisterOperator(opts *bind.TransactOpts, nodeUrl string) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "registerOperator", nodeUrl)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_EventManager *EventManagerSession) RegisterOperator(nodeUrl string) (*types.Transaction, error) {
	return _EventManager.Contract.RegisterOperator(&_EventManager.TransactOpts, nodeUrl)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_EventManager *EventManagerTransactorSession) RegisterOperator(nodeUrl string) (*types.Transaction, error) {
	return _EventManager.Contract.RegisterOperator(&_EventManager.TransactOpts, nodeUrl)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_EventManager *EventManagerTransactor) RemoveOraclePodToFillWhitelist(opts *bind.TransactOpts, pod common.Address) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "removeOraclePodToFillWhitelist", pod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_EventManager *EventManagerSession) RemoveOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.RemoveOraclePodToFillWhitelist(&_EventManager.TransactOpts, pod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_EventManager *EventManagerTransactorSession) RemoveOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.RemoveOraclePodToFillWhitelist(&_EventManager.TransactOpts, pod)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EventManager *EventManagerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EventManager *EventManagerSession) RenounceOwnership() (*types.Transaction, error) {
	return _EventManager.Contract.RenounceOwnership(&_EventManager.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EventManager *EventManagerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _EventManager.Contract.RenounceOwnership(&_EventManager.TransactOpts)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_EventManager *EventManagerTransactor) SetAggregatorAddress(opts *bind.TransactOpts, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "setAggregatorAddress", _aggregatorAddress)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_EventManager *EventManagerSession) SetAggregatorAddress(_aggregatorAddress common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.SetAggregatorAddress(&_EventManager.TransactOpts, _aggregatorAddress)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_EventManager *EventManagerTransactorSession) SetAggregatorAddress(_aggregatorAddress common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.SetAggregatorAddress(&_EventManager.TransactOpts, _aggregatorAddress)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EventManager *EventManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _EventManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EventManager *EventManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.TransferOwnership(&_EventManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EventManager *EventManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EventManager.Contract.TransferOwnership(&_EventManager.TransactOpts, newOwner)
}

// EventManagerInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the EventManager contract.
type EventManagerInitializedIterator struct {
	Event *EventManagerInitialized // Event containing the contract specifics and raw log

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
func (it *EventManagerInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventManagerInitialized)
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
		it.Event = new(EventManagerInitialized)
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
func (it *EventManagerInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventManagerInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventManagerInitialized represents a Initialized event raised by the EventManager contract.
type EventManagerInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EventManager *EventManagerFilterer) FilterInitialized(opts *bind.FilterOpts) (*EventManagerInitializedIterator, error) {

	logs, sub, err := _EventManager.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &EventManagerInitializedIterator{contract: _EventManager.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EventManager *EventManagerFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *EventManagerInitialized) (event.Subscription, error) {

	logs, sub, err := _EventManager.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventManagerInitialized)
				if err := _EventManager.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_EventManager *EventManagerFilterer) ParseInitialized(log types.Log) (*EventManagerInitialized, error) {
	event := new(EventManagerInitialized)
	if err := _EventManager.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventManagerOperatorDeRegisteredIterator is returned from FilterOperatorDeRegistered and is used to iterate over the raw logs and unpacked data for OperatorDeRegistered events raised by the EventManager contract.
type EventManagerOperatorDeRegisteredIterator struct {
	Event *EventManagerOperatorDeRegistered // Event containing the contract specifics and raw log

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
func (it *EventManagerOperatorDeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventManagerOperatorDeRegistered)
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
		it.Event = new(EventManagerOperatorDeRegistered)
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
func (it *EventManagerOperatorDeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventManagerOperatorDeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventManagerOperatorDeRegistered represents a OperatorDeRegistered event raised by the EventManager contract.
type EventManagerOperatorDeRegistered struct {
	Operator common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOperatorDeRegistered is a free log retrieval operation binding the contract event 0xb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d73.
//
// Solidity: event OperatorDeRegistered(address operator)
func (_EventManager *EventManagerFilterer) FilterOperatorDeRegistered(opts *bind.FilterOpts) (*EventManagerOperatorDeRegisteredIterator, error) {

	logs, sub, err := _EventManager.contract.FilterLogs(opts, "OperatorDeRegistered")
	if err != nil {
		return nil, err
	}
	return &EventManagerOperatorDeRegisteredIterator{contract: _EventManager.contract, event: "OperatorDeRegistered", logs: logs, sub: sub}, nil
}

// WatchOperatorDeRegistered is a free log subscription operation binding the contract event 0xb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d73.
//
// Solidity: event OperatorDeRegistered(address operator)
func (_EventManager *EventManagerFilterer) WatchOperatorDeRegistered(opts *bind.WatchOpts, sink chan<- *EventManagerOperatorDeRegistered) (event.Subscription, error) {

	logs, sub, err := _EventManager.contract.WatchLogs(opts, "OperatorDeRegistered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventManagerOperatorDeRegistered)
				if err := _EventManager.contract.UnpackLog(event, "OperatorDeRegistered", log); err != nil {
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
func (_EventManager *EventManagerFilterer) ParseOperatorDeRegistered(log types.Log) (*EventManagerOperatorDeRegistered, error) {
	event := new(EventManagerOperatorDeRegistered)
	if err := _EventManager.contract.UnpackLog(event, "OperatorDeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventManagerOperatorRegisteredIterator is returned from FilterOperatorRegistered and is used to iterate over the raw logs and unpacked data for OperatorRegistered events raised by the EventManager contract.
type EventManagerOperatorRegisteredIterator struct {
	Event *EventManagerOperatorRegistered // Event containing the contract specifics and raw log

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
func (it *EventManagerOperatorRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventManagerOperatorRegistered)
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
		it.Event = new(EventManagerOperatorRegistered)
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
func (it *EventManagerOperatorRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventManagerOperatorRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventManagerOperatorRegistered represents a OperatorRegistered event raised by the EventManager contract.
type EventManagerOperatorRegistered struct {
	Operator common.Address
	NodeUrl  string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOperatorRegistered is a free log retrieval operation binding the contract event 0x11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805.
//
// Solidity: event OperatorRegistered(address indexed operator, string nodeUrl)
func (_EventManager *EventManagerFilterer) FilterOperatorRegistered(opts *bind.FilterOpts, operator []common.Address) (*EventManagerOperatorRegisteredIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _EventManager.contract.FilterLogs(opts, "OperatorRegistered", operatorRule)
	if err != nil {
		return nil, err
	}
	return &EventManagerOperatorRegisteredIterator{contract: _EventManager.contract, event: "OperatorRegistered", logs: logs, sub: sub}, nil
}

// WatchOperatorRegistered is a free log subscription operation binding the contract event 0x11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805.
//
// Solidity: event OperatorRegistered(address indexed operator, string nodeUrl)
func (_EventManager *EventManagerFilterer) WatchOperatorRegistered(opts *bind.WatchOpts, sink chan<- *EventManagerOperatorRegistered, operator []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _EventManager.contract.WatchLogs(opts, "OperatorRegistered", operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventManagerOperatorRegistered)
				if err := _EventManager.contract.UnpackLog(event, "OperatorRegistered", log); err != nil {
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
func (_EventManager *EventManagerFilterer) ParseOperatorRegistered(log types.Log) (*EventManagerOperatorRegistered, error) {
	event := new(EventManagerOperatorRegistered)
	if err := _EventManager.contract.UnpackLog(event, "OperatorRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the EventManager contract.
type EventManagerOwnershipTransferredIterator struct {
	Event *EventManagerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *EventManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventManagerOwnershipTransferred)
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
		it.Event = new(EventManagerOwnershipTransferred)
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
func (it *EventManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventManagerOwnershipTransferred represents a OwnershipTransferred event raised by the EventManager contract.
type EventManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EventManager *EventManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*EventManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EventManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &EventManagerOwnershipTransferredIterator{contract: _EventManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EventManager *EventManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *EventManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EventManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventManagerOwnershipTransferred)
				if err := _EventManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_EventManager *EventManagerFilterer) ParseOwnershipTransferred(log types.Log) (*EventManagerOwnershipTransferred, error) {
	event := new(EventManagerOwnershipTransferred)
	if err := _EventManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventManagerPodAddedToFillWhitelistIterator is returned from FilterPodAddedToFillWhitelist and is used to iterate over the raw logs and unpacked data for PodAddedToFillWhitelist events raised by the EventManager contract.
type EventManagerPodAddedToFillWhitelistIterator struct {
	Event *EventManagerPodAddedToFillWhitelist // Event containing the contract specifics and raw log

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
func (it *EventManagerPodAddedToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventManagerPodAddedToFillWhitelist)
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
		it.Event = new(EventManagerPodAddedToFillWhitelist)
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
func (it *EventManagerPodAddedToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventManagerPodAddedToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventManagerPodAddedToFillWhitelist represents a PodAddedToFillWhitelist event raised by the EventManager contract.
type EventManagerPodAddedToFillWhitelist struct {
	Pod common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPodAddedToFillWhitelist is a free log retrieval operation binding the contract event 0x0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956.
//
// Solidity: event PodAddedToFillWhitelist(address pod)
func (_EventManager *EventManagerFilterer) FilterPodAddedToFillWhitelist(opts *bind.FilterOpts) (*EventManagerPodAddedToFillWhitelistIterator, error) {

	logs, sub, err := _EventManager.contract.FilterLogs(opts, "PodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &EventManagerPodAddedToFillWhitelistIterator{contract: _EventManager.contract, event: "PodAddedToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchPodAddedToFillWhitelist is a free log subscription operation binding the contract event 0x0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956.
//
// Solidity: event PodAddedToFillWhitelist(address pod)
func (_EventManager *EventManagerFilterer) WatchPodAddedToFillWhitelist(opts *bind.WatchOpts, sink chan<- *EventManagerPodAddedToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _EventManager.contract.WatchLogs(opts, "PodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventManagerPodAddedToFillWhitelist)
				if err := _EventManager.contract.UnpackLog(event, "PodAddedToFillWhitelist", log); err != nil {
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

// ParsePodAddedToFillWhitelist is a log parse operation binding the contract event 0x0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956.
//
// Solidity: event PodAddedToFillWhitelist(address pod)
func (_EventManager *EventManagerFilterer) ParsePodAddedToFillWhitelist(log types.Log) (*EventManagerPodAddedToFillWhitelist, error) {
	event := new(EventManagerPodAddedToFillWhitelist)
	if err := _EventManager.contract.UnpackLog(event, "PodAddedToFillWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventManagerPodRemoveToFillWhitelistIterator is returned from FilterPodRemoveToFillWhitelist and is used to iterate over the raw logs and unpacked data for PodRemoveToFillWhitelist events raised by the EventManager contract.
type EventManagerPodRemoveToFillWhitelistIterator struct {
	Event *EventManagerPodRemoveToFillWhitelist // Event containing the contract specifics and raw log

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
func (it *EventManagerPodRemoveToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventManagerPodRemoveToFillWhitelist)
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
		it.Event = new(EventManagerPodRemoveToFillWhitelist)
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
func (it *EventManagerPodRemoveToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventManagerPodRemoveToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventManagerPodRemoveToFillWhitelist represents a PodRemoveToFillWhitelist event raised by the EventManager contract.
type EventManagerPodRemoveToFillWhitelist struct {
	Pod common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPodRemoveToFillWhitelist is a free log retrieval operation binding the contract event 0xa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f.
//
// Solidity: event PodRemoveToFillWhitelist(address pod)
func (_EventManager *EventManagerFilterer) FilterPodRemoveToFillWhitelist(opts *bind.FilterOpts) (*EventManagerPodRemoveToFillWhitelistIterator, error) {

	logs, sub, err := _EventManager.contract.FilterLogs(opts, "PodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &EventManagerPodRemoveToFillWhitelistIterator{contract: _EventManager.contract, event: "PodRemoveToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchPodRemoveToFillWhitelist is a free log subscription operation binding the contract event 0xa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f.
//
// Solidity: event PodRemoveToFillWhitelist(address pod)
func (_EventManager *EventManagerFilterer) WatchPodRemoveToFillWhitelist(opts *bind.WatchOpts, sink chan<- *EventManagerPodRemoveToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _EventManager.contract.WatchLogs(opts, "PodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventManagerPodRemoveToFillWhitelist)
				if err := _EventManager.contract.UnpackLog(event, "PodRemoveToFillWhitelist", log); err != nil {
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

// ParsePodRemoveToFillWhitelist is a log parse operation binding the contract event 0xa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f.
//
// Solidity: event PodRemoveToFillWhitelist(address pod)
func (_EventManager *EventManagerFilterer) ParsePodRemoveToFillWhitelist(log types.Log) (*EventManagerPodRemoveToFillWhitelist, error) {
	event := new(EventManagerPodRemoveToFillWhitelist)
	if err := _EventManager.contract.UnpackLog(event, "PodRemoveToFillWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EventManagerVerifyPredictEventSigIterator is returned from FilterVerifyPredictEventSig and is used to iterate over the raw logs and unpacked data for VerifyPredictEventSig events raised by the EventManager contract.
type EventManagerVerifyPredictEventSigIterator struct {
	Event *EventManagerVerifyPredictEventSig // Event containing the contract specifics and raw log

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
func (it *EventManagerVerifyPredictEventSigIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EventManagerVerifyPredictEventSig)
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
		it.Event = new(EventManagerVerifyPredictEventSig)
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
func (it *EventManagerVerifyPredictEventSigIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EventManagerVerifyPredictEventSigIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EventManagerVerifyPredictEventSig represents a VerifyPredictEventSig event raised by the EventManager contract.
type EventManagerVerifyPredictEventSig struct {
	RequestId           *big.Int
	TotalStaking        *big.Int
	SignatoryRecordHash [32]byte
	Winner              string
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterVerifyPredictEventSig is a free log retrieval operation binding the contract event 0xcd070e92e1aa3867feed9fa674529e5a69543ef507f437ef3cb6ba0864548c76.
//
// Solidity: event VerifyPredictEventSig(uint256 requestId, uint256 totalStaking, bytes32 signatoryRecordHash, string winner)
func (_EventManager *EventManagerFilterer) FilterVerifyPredictEventSig(opts *bind.FilterOpts) (*EventManagerVerifyPredictEventSigIterator, error) {

	logs, sub, err := _EventManager.contract.FilterLogs(opts, "VerifyPredictEventSig")
	if err != nil {
		return nil, err
	}
	return &EventManagerVerifyPredictEventSigIterator{contract: _EventManager.contract, event: "VerifyPredictEventSig", logs: logs, sub: sub}, nil
}

// WatchVerifyPredictEventSig is a free log subscription operation binding the contract event 0xcd070e92e1aa3867feed9fa674529e5a69543ef507f437ef3cb6ba0864548c76.
//
// Solidity: event VerifyPredictEventSig(uint256 requestId, uint256 totalStaking, bytes32 signatoryRecordHash, string winner)
func (_EventManager *EventManagerFilterer) WatchVerifyPredictEventSig(opts *bind.WatchOpts, sink chan<- *EventManagerVerifyPredictEventSig) (event.Subscription, error) {

	logs, sub, err := _EventManager.contract.WatchLogs(opts, "VerifyPredictEventSig")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EventManagerVerifyPredictEventSig)
				if err := _EventManager.contract.UnpackLog(event, "VerifyPredictEventSig", log); err != nil {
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

// ParseVerifyPredictEventSig is a log parse operation binding the contract event 0xcd070e92e1aa3867feed9fa674529e5a69543ef507f437ef3cb6ba0864548c76.
//
// Solidity: event VerifyPredictEventSig(uint256 requestId, uint256 totalStaking, bytes32 signatoryRecordHash, string winner)
func (_EventManager *EventManagerFilterer) ParseVerifyPredictEventSig(log types.Log) (*EventManagerVerifyPredictEventSig, error) {
	event := new(EventManagerVerifyPredictEventSig)
	if err := _EventManager.contract.UnpackLog(event, "VerifyPredictEventSig", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
