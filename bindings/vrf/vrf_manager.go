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

// IVrfManagerVrfRandomWords is an auto generated low-level Go binding around an user-defined struct.
type IVrfManagerVrfRandomWords struct {
	RequestId   *big.Int
	RandomWords []*big.Int
	BlockHash   [32]byte
	BlockNumber *big.Int
	MsgHash     [32]byte
}

// VrfManagerMetaData contains all meta data concerning the VrfManager contract.
var VrfManagerMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOrRemoveOperatorWhitelist\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"isAdd\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"aggregatorAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"blsApkRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIBLSApkRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deRegisterOperator\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fillRandWordsWithSignature\",\"inputs\":[{\"name\":\"vrfPod\",\"type\":\"address\",\"internalType\":\"contractIVrfPod\"},{\"name\":\"vrfRandomWords\",\"type\":\"tuple\",\"internalType\":\"structIVrfManager.VrfRandomWords\",\"components\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_randomWords\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"blockHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"blockNumber\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"msgHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"oracleNonSignerAndSignature\",\"type\":\"tuple\",\"internalType\":\"structIBLSApkRegistry.OracleNonSignerAndSignature\",\"components\":[{\"name\":\"nonSignerPubkeys\",\"type\":\"tuple[]\",\"internalType\":\"structBN254.G1Point[]\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"apkG2\",\"type\":\"tuple\",\"internalType\":\"structBN254.G2Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"},{\"name\":\"Y\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"}]},{\"name\":\"sigma\",\"type\":\"tuple\",\"internalType\":\"structBN254.G1Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"totalStake\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_blsApkRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"operatorWhitelist\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"podIsWhitelistedForFill\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerOperator\",\"inputs\":[{\"name\":\"nodeUrl\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAggregatorAddress\",\"inputs\":[{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorDeRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"nodeUrl\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PodAddedToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PodRemoveToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VerifyVrfSig\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"totalStaking\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"signatoryRecordHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"_randomWords\",\"type\":\"uint256[]\",\"indexed\":false,\"internalType\":\"uint256[]\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801562000010575f80fd5b50620000216200002760201b60201c565b620001ae565b5f620000386200012b60201b60201c565b9050805f0160089054906101000a900460ff161562000083576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b67ffffffffffffffff8016815f015f9054906101000a900467ffffffffffffffff1667ffffffffffffffff1614620001285767ffffffffffffffff815f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d267ffffffffffffffff6040516200011f919062000193565b60405180910390a15b50565b5f806200013d6200014660201b60201c565b90508091505090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b5f67ffffffffffffffff82169050919050565b6200018d816200016f565b82525050565b5f602082019050620001a85f83018462000182565b92915050565b61218880620001bc5f395ff3fe608060405234801561000f575f80fd5b50600436106100f3575f3560e01c80637943b99f11610095578063c0c53b8b11610064578063c0c53b8b14610221578063e03c86321461023d578063f2fde38b1461026d578063fa5db51b14610289576100f3565b80637943b99f146101c15780638da5cb5b146101dd578063a2a21116146101fb578063b9a0634d14610217576100f3565b80633fd407d4116100d15780633fd407d41461014d57806347b324481461017d5780635df4594614610199578063715018a6146101b7576100f3565b8063097c4af1146100f75780632317fcd314610113578063380bbe531461012f575b5f80fd5b610111600480360381019061010c91906112b3565b6102a5565b005b61012d600480360381019061012891906116e8565b610407565b005b61013761069b565b604051610144919061177f565b60405180910390f35b610167600480360381019061016291906117c2565b6106c0565b6040516101749190611807565b60405180910390f35b610197600480360381019061019291906117c2565b6106dd565b005b6101a1610796565b6040516101ae919061187b565b60405180910390f35b6101bf6107b9565b005b6101db60048036038101906101d691906117c2565b6107cc565b005b6101e56108ea565b6040516101f2919061177f565b60405180910390f35b610215600480360381019061021091906117c2565b61091f565b005b61021f610a3c565b005b61023b60048036038101906102369190611894565b610b83565b005b610257600480360381019061025291906117c2565b610d10565b6040516102649190611807565b60405180910390f35b610287600480360381019061028291906117c2565b610d2d565b005b6102a3600480360381019061029e919061190e565b610db1565b005b60035f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff1661032e576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610325906119f2565b60405180910390fd5b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16633682a450336040518263ffffffff1660e01b8152600401610386919061177f565b5f604051808303815f87803b15801561039d575f80fd5b505af11580156103af573d5f803e3d5ffd5b505050503373ffffffffffffffffffffffffffffffffffffffff167f11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f580583836040516103fb929190611a4a565b60405180910390a25050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610496576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161048d90611adc565b60405180910390fd5b8260025f8273ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16610520576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161051790611b6a565b60405180910390fd5b5f805f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166318f7ef2c86608001358760600135876040518463ffffffff1660e01b815260040161058693929190611db7565b6040805180830381865afa1580156105a0573d5f803e3d5ffd5b505050506040513d601f19601f820116820180604052508101906105c49190611e31565b915091508573ffffffffffffffffffffffffffffffffffffffff166338ba4614865f01358780602001906105f89190611e7b565b6040518463ffffffff1660e01b815260040161061693929190611f55565b5f604051808303815f87803b15801561062d575f80fd5b505af115801561063f573d5f803e3d5ffd5b505050507f63c84590f52ca0c49c79136c0126442a83788fb18b23a771dde45b482a0fd4eb855f0135838388806020019061067a9190611e7b565b60405161068b959493929190611f85565b60405180910390a1505050505050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6002602052805f5260405f205f915054906101000a900460ff1681565b6106e5610f06565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610753576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161074a90612041565b60405180910390fd5b8060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6107c1610f06565b6107ca5f610f8d565b565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461085b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161085290611adc565b60405180910390fd5b600160025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055507f0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956816040516108df919061177f565b60405180910390a150565b5f806108f461105e565b9050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1691505090565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146109ae576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016109a590611adc565b60405180910390fd5b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055507fa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f81604051610a31919061177f565b60405180910390a150565b60035f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16610ac5576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610abc906119f2565b60405180910390fd5b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d8cf98ca336040518263ffffffff1660e01b8152600401610b1d919061177f565b5f604051808303815f87803b158015610b34575f80fd5b505af1158015610b46573d5f803e3d5ffd5b505050507fb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d7333604051610b79919061177f565b60405180910390a1565b5f610b8c611085565b90505f815f0160089054906101000a900460ff161590505f825f015f9054906101000a900467ffffffffffffffff1690505f808267ffffffffffffffff16148015610bd45750825b90505f60018367ffffffffffffffff16148015610c0757505f3073ffffffffffffffffffffffffffffffffffffffff163b145b905081158015610c15575080155b15610c4c576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6001855f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055508315610c99576001855f0160086101000a81548160ff0219169083151502179055505b610ca288611098565b610cac87876110ac565b8315610d06575f855f0160086101000a81548160ff0219169083151502179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d26001604051610cfd91906120ab565b60405180910390a15b5050505050505050565b6003602052805f5260405f205f915054906101000a900460ff1681565b610d35610f06565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610da5575f6040517f1e4fbdf7000000000000000000000000000000000000000000000000000000008152600401610d9c919061177f565b60405180910390fd5b610dae81610f8d565b50565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610e40576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610e3790611adc565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610eae576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610ea590612134565b60405180910390fd5b8060035f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055505050565b610f0e61112f565b73ffffffffffffffffffffffffffffffffffffffff16610f2c6108ea565b73ffffffffffffffffffffffffffffffffffffffff1614610f8b57610f4f61112f565b6040517f118cdaa7000000000000000000000000000000000000000000000000000000008152600401610f82919061177f565b60405180910390fd5b565b5f610f9661105e565b90505f815f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905082825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508273ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a3505050565b5f7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300905090565b5f8061108f611136565b90508091505090565b6110a061115f565b6110a98161119f565b50565b815f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055505050565b5f33905090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b611167611223565b61119d576040517fd7e6bcf800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b565b6111a761115f565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603611217575f6040517f1e4fbdf700000000000000000000000000000000000000000000000000000000815260040161120e919061177f565b60405180910390fd5b61122081610f8d565b50565b5f61122c611085565b5f0160089054906101000a900460ff16905090565b5f604051905090565b5f80fd5b5f80fd5b5f80fd5b5f80fd5b5f80fd5b5f8083601f84011261127357611272611252565b5b8235905067ffffffffffffffff8111156112905761128f611256565b5b6020830191508360018202830111156112ac576112ab61125a565b5b9250929050565b5f80602083850312156112c9576112c861124a565b5b5f83013567ffffffffffffffff8111156112e6576112e561124e565b5b6112f28582860161125e565b92509250509250929050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f611327826112fe565b9050919050565b5f6113388261131d565b9050919050565b6113488161132e565b8114611352575f80fd5b50565b5f813590506113638161133f565b92915050565b5f80fd5b5f60a0828403121561138257611381611369565b5b81905092915050565b5f80fd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6113d58261138f565b810181811067ffffffffffffffff821117156113f4576113f361139f565b5b80604052505050565b5f611406611241565b905061141282826113cc565b919050565b5f80fd5b5f67ffffffffffffffff8211156114355761143461139f565b5b602082029050602081019050919050565b5f819050919050565b61145881611446565b8114611462575f80fd5b50565b5f813590506114738161144f565b92915050565b5f6040828403121561148e5761148d61138b565b5b61149860406113fd565b90505f6114a784828501611465565b5f8301525060206114ba84828501611465565b60208301525092915050565b5f6114d86114d38461141b565b6113fd565b905080838252602082019050604084028301858111156114fb576114fa61125a565b5b835b8181101561152457806115108882611479565b8452602084019350506040810190506114fd565b5050509392505050565b5f82601f83011261154257611541611252565b5b81356115528482602086016114c6565b91505092915050565b5f67ffffffffffffffff8211156115755761157461139f565b5b602082029050919050565b5f61159261158d8461155b565b6113fd565b905080602084028301858111156115ac576115ab61125a565b5b835b818110156115d557806115c18882611465565b8452602084019350506020810190506115ae565b5050509392505050565b5f82601f8301126115f3576115f2611252565b5b6002611600848285611580565b91505092915050565b5f6080828403121561161e5761161d61138b565b5b61162860406113fd565b90505f611637848285016115df565b5f83015250604061164a848285016115df565b60208301525092915050565b5f610100828403121561166c5761166b61138b565b5b61167660806113fd565b90505f82013567ffffffffffffffff81111561169557611694611417565b5b6116a18482850161152e565b5f8301525060206116b484828501611609565b60208301525060a06116c884828501611479565b60408301525060e06116dc84828501611465565b60608301525092915050565b5f805f606084860312156116ff576116fe61124a565b5b5f61170c86828701611355565b935050602084013567ffffffffffffffff81111561172d5761172c61124e565b5b6117398682870161136d565b925050604084013567ffffffffffffffff81111561175a5761175961124e565b5b61176686828701611656565b9150509250925092565b6117798161131d565b82525050565b5f6020820190506117925f830184611770565b92915050565b6117a18161131d565b81146117ab575f80fd5b50565b5f813590506117bc81611798565b92915050565b5f602082840312156117d7576117d661124a565b5b5f6117e4848285016117ae565b91505092915050565b5f8115159050919050565b611801816117ed565b82525050565b5f60208201905061181a5f8301846117f8565b92915050565b5f819050919050565b5f61184361183e611839846112fe565b611820565b6112fe565b9050919050565b5f61185482611829565b9050919050565b5f6118658261184a565b9050919050565b6118758161185b565b82525050565b5f60208201905061188e5f83018461186c565b92915050565b5f805f606084860312156118ab576118aa61124a565b5b5f6118b8868287016117ae565b93505060206118c9868287016117ae565b92505060406118da868287016117ae565b9150509250925092565b6118ed816117ed565b81146118f7575f80fd5b50565b5f81359050611908816118e4565b92915050565b5f80604083850312156119245761192361124a565b5b5f611931858286016117ae565b9250506020611942858286016118fa565b9150509250929050565b5f82825260208201905092915050565b7f506f644d616e616765722e72656769737465724f70657261746f723a207468695f8201527f7320616464726573732068617665206e6f74207065726d697373696f6e20746f60208201527f2072656769737465722000000000000000000000000000000000000000000000604082015250565b5f6119dc604a8361194c565b91506119e78261195c565b606082019050919050565b5f6020820190508181035f830152611a09816119d0565b9050919050565b828183375f83830152505050565b5f611a29838561194c565b9350611a36838584611a10565b611a3f8361138f565b840190509392505050565b5f6020820190508181035f830152611a63818486611a1e565b90509392505050565b7f506f644d616e616765722e6f6e6c7941676772656761746f724d616e616765725f8201527f3a206e6f74207468652061676772656761746f72206164647265737300000000602082015250565b5f611ac6603c8361194c565b9150611ad182611a6c565b604082019050919050565b5f6020820190508181035f830152611af381611aba565b9050919050565b7f506f644d616e616765722e6f6e6c79506f6457686974656c6973746564466f725f8201527f46696c6c3a20706f64206e6f742077686974656c697374656400000000000000602082015250565b5f611b5460398361194c565b9150611b5f82611afa565b604082019050919050565b5f6020820190508181035f830152611b8181611b48565b9050919050565b5f819050919050565b611b9a81611b88565b82525050565b611ba981611446565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b611be181611446565b82525050565b604082015f820151611bfb5f850182611bd8565b506020820151611c0e6020850182611bd8565b50505050565b5f611c1f8383611be7565b60408301905092915050565b5f602082019050919050565b5f611c4182611baf565b611c4b8185611bb9565b9350611c5683611bc9565b805f5b83811015611c86578151611c6d8882611c14565b9750611c7883611c2b565b925050600181019050611c59565b5085935050505092915050565b5f60029050919050565b5f81905092915050565b5f819050919050565b5f611cbb8383611bd8565b60208301905092915050565b5f602082019050919050565b611cdc81611c93565b611ce68184611c9d565b9250611cf182611ca7565b805f5b83811015611d21578151611d088782611cb0565b9650611d1383611cc7565b925050600181019050611cf4565b505050505050565b608082015f820151611d3d5f850182611cd3565b506020820151611d506040850182611cd3565b50505050565b5f61010083015f8301518482035f860152611d718282611c37565b9150506020830151611d866020860182611d29565b506040830151611d9960a0860182611be7565b506060830151611dac60e0860182611bd8565b508091505092915050565b5f606082019050611dca5f830186611b91565b611dd76020830185611ba0565b8181036040830152611de98184611d56565b9050949350505050565b5f81519050611e018161144f565b92915050565b611e1081611b88565b8114611e1a575f80fd5b50565b5f81519050611e2b81611e07565b92915050565b5f8060408385031215611e4757611e4661124a565b5b5f611e5485828601611df3565b9250506020611e6585828601611e1d565b9150509250929050565b5f80fd5b5f80fd5b5f80fd5b5f8083356001602003843603038112611e9757611e96611e6f565b5b80840192508235915067ffffffffffffffff821115611eb957611eb8611e73565b5b602083019250602082023603831315611ed557611ed4611e77565b5b509250929050565b5f82825260208201905092915050565b5f80fd5b82818337505050565b5f611f058385611edd565b93507f07ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff831115611f3857611f37611eed565b5b602083029250611f49838584611ef1565b82840190509392505050565b5f604082019050611f685f830186611ba0565b8181036020830152611f7b818486611efa565b9050949350505050565b5f608082019050611f985f830188611ba0565b611fa56020830187611ba0565b611fb26040830186611b91565b8181036060830152611fc5818486611efa565b90509695505050505050565b7f506f644d616e616765722e61646441676772656761746f723a206167677265675f8201527f61746f72416464726573732061646472657373206973207a65726f0000000000602082015250565b5f61202b603b8361194c565b915061203682611fd1565b604082019050919050565b5f6020820190508181035f8301526120588161201f565b9050919050565b5f819050919050565b5f67ffffffffffffffff82169050919050565b5f61209561209061208b8461205f565b611820565b612068565b9050919050565b6120a58161207b565b82525050565b5f6020820190506120be5f83018461209c565b92915050565b7f506f644d616e616765722e6164644f70657261746f7257686974656c6973743a5f8201527f206f70657261746f722061646472657373206973207a65726f00000000000000602082015250565b5f61211e60398361194c565b9150612129826120c4565b604082019050919050565b5f6020820190508181035f83015261214b81612112565b905091905056fea264697066735822122016a314c868233cddc21c0aee645f1b46c0026f48faf6c7c279d3c7dfd3ecf88a64736f6c63430008160033",
}

// VrfManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use VrfManagerMetaData.ABI instead.
var VrfManagerABI = VrfManagerMetaData.ABI

// VrfManagerBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VrfManagerMetaData.Bin instead.
var VrfManagerBin = VrfManagerMetaData.Bin

// DeployVrfManager deploys a new Ethereum contract, binding an instance of VrfManager to it.
func DeployVrfManager(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *VrfManager, error) {
	parsed, err := VrfManagerMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VrfManagerBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VrfManager{VrfManagerCaller: VrfManagerCaller{contract: contract}, VrfManagerTransactor: VrfManagerTransactor{contract: contract}, VrfManagerFilterer: VrfManagerFilterer{contract: contract}}, nil
}

// VrfManager is an auto generated Go binding around an Ethereum contract.
type VrfManager struct {
	VrfManagerCaller     // Read-only binding to the contract
	VrfManagerTransactor // Write-only binding to the contract
	VrfManagerFilterer   // Log filterer for contract events
}

// VrfManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type VrfManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VrfManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VrfManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VrfManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VrfManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VrfManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VrfManagerSession struct {
	Contract     *VrfManager       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VrfManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VrfManagerCallerSession struct {
	Contract *VrfManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// VrfManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VrfManagerTransactorSession struct {
	Contract     *VrfManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// VrfManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type VrfManagerRaw struct {
	Contract *VrfManager // Generic contract binding to access the raw methods on
}

// VrfManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VrfManagerCallerRaw struct {
	Contract *VrfManagerCaller // Generic read-only contract binding to access the raw methods on
}

// VrfManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VrfManagerTransactorRaw struct {
	Contract *VrfManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVrfManager creates a new instance of VrfManager, bound to a specific deployed contract.
func NewVrfManager(address common.Address, backend bind.ContractBackend) (*VrfManager, error) {
	contract, err := bindVrfManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VrfManager{VrfManagerCaller: VrfManagerCaller{contract: contract}, VrfManagerTransactor: VrfManagerTransactor{contract: contract}, VrfManagerFilterer: VrfManagerFilterer{contract: contract}}, nil
}

// NewVrfManagerCaller creates a new read-only instance of VrfManager, bound to a specific deployed contract.
func NewVrfManagerCaller(address common.Address, caller bind.ContractCaller) (*VrfManagerCaller, error) {
	contract, err := bindVrfManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VrfManagerCaller{contract: contract}, nil
}

// NewVrfManagerTransactor creates a new write-only instance of VrfManager, bound to a specific deployed contract.
func NewVrfManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*VrfManagerTransactor, error) {
	contract, err := bindVrfManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VrfManagerTransactor{contract: contract}, nil
}

// NewVrfManagerFilterer creates a new log filterer instance of VrfManager, bound to a specific deployed contract.
func NewVrfManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*VrfManagerFilterer, error) {
	contract, err := bindVrfManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VrfManagerFilterer{contract: contract}, nil
}

// bindVrfManager binds a generic wrapper to an already deployed contract.
func bindVrfManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VrfManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VrfManager *VrfManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VrfManager.Contract.VrfManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VrfManager *VrfManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VrfManager.Contract.VrfManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VrfManager *VrfManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VrfManager.Contract.VrfManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VrfManager *VrfManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VrfManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VrfManager *VrfManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VrfManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VrfManager *VrfManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VrfManager.Contract.contract.Transact(opts, method, params...)
}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_VrfManager *VrfManagerCaller) AggregatorAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VrfManager.contract.Call(opts, &out, "aggregatorAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_VrfManager *VrfManagerSession) AggregatorAddress() (common.Address, error) {
	return _VrfManager.Contract.AggregatorAddress(&_VrfManager.CallOpts)
}

// AggregatorAddress is a free data retrieval call binding the contract method 0x380bbe53.
//
// Solidity: function aggregatorAddress() view returns(address)
func (_VrfManager *VrfManagerCallerSession) AggregatorAddress() (common.Address, error) {
	return _VrfManager.Contract.AggregatorAddress(&_VrfManager.CallOpts)
}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_VrfManager *VrfManagerCaller) BlsApkRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VrfManager.contract.Call(opts, &out, "blsApkRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_VrfManager *VrfManagerSession) BlsApkRegistry() (common.Address, error) {
	return _VrfManager.Contract.BlsApkRegistry(&_VrfManager.CallOpts)
}

// BlsApkRegistry is a free data retrieval call binding the contract method 0x5df45946.
//
// Solidity: function blsApkRegistry() view returns(address)
func (_VrfManager *VrfManagerCallerSession) BlsApkRegistry() (common.Address, error) {
	return _VrfManager.Contract.BlsApkRegistry(&_VrfManager.CallOpts)
}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_VrfManager *VrfManagerCaller) OperatorWhitelist(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _VrfManager.contract.Call(opts, &out, "operatorWhitelist", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_VrfManager *VrfManagerSession) OperatorWhitelist(arg0 common.Address) (bool, error) {
	return _VrfManager.Contract.OperatorWhitelist(&_VrfManager.CallOpts, arg0)
}

// OperatorWhitelist is a free data retrieval call binding the contract method 0xe03c8632.
//
// Solidity: function operatorWhitelist(address ) view returns(bool)
func (_VrfManager *VrfManagerCallerSession) OperatorWhitelist(arg0 common.Address) (bool, error) {
	return _VrfManager.Contract.OperatorWhitelist(&_VrfManager.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VrfManager *VrfManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VrfManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VrfManager *VrfManagerSession) Owner() (common.Address, error) {
	return _VrfManager.Contract.Owner(&_VrfManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VrfManager *VrfManagerCallerSession) Owner() (common.Address, error) {
	return _VrfManager.Contract.Owner(&_VrfManager.CallOpts)
}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_VrfManager *VrfManagerCaller) PodIsWhitelistedForFill(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _VrfManager.contract.Call(opts, &out, "podIsWhitelistedForFill", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_VrfManager *VrfManagerSession) PodIsWhitelistedForFill(arg0 common.Address) (bool, error) {
	return _VrfManager.Contract.PodIsWhitelistedForFill(&_VrfManager.CallOpts, arg0)
}

// PodIsWhitelistedForFill is a free data retrieval call binding the contract method 0x3fd407d4.
//
// Solidity: function podIsWhitelistedForFill(address ) view returns(bool)
func (_VrfManager *VrfManagerCallerSession) PodIsWhitelistedForFill(arg0 common.Address) (bool, error) {
	return _VrfManager.Contract.PodIsWhitelistedForFill(&_VrfManager.CallOpts, arg0)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_VrfManager *VrfManagerTransactor) AddOrRemoveOperatorWhitelist(opts *bind.TransactOpts, operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "addOrRemoveOperatorWhitelist", operator, isAdd)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_VrfManager *VrfManagerSession) AddOrRemoveOperatorWhitelist(operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _VrfManager.Contract.AddOrRemoveOperatorWhitelist(&_VrfManager.TransactOpts, operator, isAdd)
}

// AddOrRemoveOperatorWhitelist is a paid mutator transaction binding the contract method 0xfa5db51b.
//
// Solidity: function addOrRemoveOperatorWhitelist(address operator, bool isAdd) returns()
func (_VrfManager *VrfManagerTransactorSession) AddOrRemoveOperatorWhitelist(operator common.Address, isAdd bool) (*types.Transaction, error) {
	return _VrfManager.Contract.AddOrRemoveOperatorWhitelist(&_VrfManager.TransactOpts, operator, isAdd)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_VrfManager *VrfManagerTransactor) AddOraclePodToFillWhitelist(opts *bind.TransactOpts, pod common.Address) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "addOraclePodToFillWhitelist", pod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_VrfManager *VrfManagerSession) AddOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.AddOraclePodToFillWhitelist(&_VrfManager.TransactOpts, pod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_VrfManager *VrfManagerTransactorSession) AddOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.AddOraclePodToFillWhitelist(&_VrfManager.TransactOpts, pod)
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_VrfManager *VrfManagerTransactor) DeRegisterOperator(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "deRegisterOperator")
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_VrfManager *VrfManagerSession) DeRegisterOperator() (*types.Transaction, error) {
	return _VrfManager.Contract.DeRegisterOperator(&_VrfManager.TransactOpts)
}

// DeRegisterOperator is a paid mutator transaction binding the contract method 0xb9a0634d.
//
// Solidity: function deRegisterOperator() returns()
func (_VrfManager *VrfManagerTransactorSession) DeRegisterOperator() (*types.Transaction, error) {
	return _VrfManager.Contract.DeRegisterOperator(&_VrfManager.TransactOpts)
}

// FillRandWordsWithSignature is a paid mutator transaction binding the contract method 0x2317fcd3.
//
// Solidity: function fillRandWordsWithSignature(address vrfPod, (uint256,uint256[],bytes32,uint256,bytes32) vrfRandomWords, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_VrfManager *VrfManagerTransactor) FillRandWordsWithSignature(opts *bind.TransactOpts, vrfPod common.Address, vrfRandomWords IVrfManagerVrfRandomWords, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "fillRandWordsWithSignature", vrfPod, vrfRandomWords, oracleNonSignerAndSignature)
}

// FillRandWordsWithSignature is a paid mutator transaction binding the contract method 0x2317fcd3.
//
// Solidity: function fillRandWordsWithSignature(address vrfPod, (uint256,uint256[],bytes32,uint256,bytes32) vrfRandomWords, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_VrfManager *VrfManagerSession) FillRandWordsWithSignature(vrfPod common.Address, vrfRandomWords IVrfManagerVrfRandomWords, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _VrfManager.Contract.FillRandWordsWithSignature(&_VrfManager.TransactOpts, vrfPod, vrfRandomWords, oracleNonSignerAndSignature)
}

// FillRandWordsWithSignature is a paid mutator transaction binding the contract method 0x2317fcd3.
//
// Solidity: function fillRandWordsWithSignature(address vrfPod, (uint256,uint256[],bytes32,uint256,bytes32) vrfRandomWords, ((uint256,uint256)[],(uint256[2],uint256[2]),(uint256,uint256),uint256) oracleNonSignerAndSignature) returns()
func (_VrfManager *VrfManagerTransactorSession) FillRandWordsWithSignature(vrfPod common.Address, vrfRandomWords IVrfManagerVrfRandomWords, oracleNonSignerAndSignature IBLSApkRegistryOracleNonSignerAndSignature) (*types.Transaction, error) {
	return _VrfManager.Contract.FillRandWordsWithSignature(&_VrfManager.TransactOpts, vrfPod, vrfRandomWords, oracleNonSignerAndSignature)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_VrfManager *VrfManagerTransactor) Initialize(opts *bind.TransactOpts, _initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "initialize", _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_VrfManager *VrfManagerSession) Initialize(_initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.Initialize(&_VrfManager.TransactOpts, _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// Initialize is a paid mutator transaction binding the contract method 0xc0c53b8b.
//
// Solidity: function initialize(address _initialOwner, address _blsApkRegistry, address _aggregatorAddress) returns()
func (_VrfManager *VrfManagerTransactorSession) Initialize(_initialOwner common.Address, _blsApkRegistry common.Address, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.Initialize(&_VrfManager.TransactOpts, _initialOwner, _blsApkRegistry, _aggregatorAddress)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_VrfManager *VrfManagerTransactor) RegisterOperator(opts *bind.TransactOpts, nodeUrl string) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "registerOperator", nodeUrl)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_VrfManager *VrfManagerSession) RegisterOperator(nodeUrl string) (*types.Transaction, error) {
	return _VrfManager.Contract.RegisterOperator(&_VrfManager.TransactOpts, nodeUrl)
}

// RegisterOperator is a paid mutator transaction binding the contract method 0x097c4af1.
//
// Solidity: function registerOperator(string nodeUrl) returns()
func (_VrfManager *VrfManagerTransactorSession) RegisterOperator(nodeUrl string) (*types.Transaction, error) {
	return _VrfManager.Contract.RegisterOperator(&_VrfManager.TransactOpts, nodeUrl)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_VrfManager *VrfManagerTransactor) RemoveOraclePodToFillWhitelist(opts *bind.TransactOpts, pod common.Address) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "removeOraclePodToFillWhitelist", pod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_VrfManager *VrfManagerSession) RemoveOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.RemoveOraclePodToFillWhitelist(&_VrfManager.TransactOpts, pod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_VrfManager *VrfManagerTransactorSession) RemoveOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.RemoveOraclePodToFillWhitelist(&_VrfManager.TransactOpts, pod)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VrfManager *VrfManagerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VrfManager *VrfManagerSession) RenounceOwnership() (*types.Transaction, error) {
	return _VrfManager.Contract.RenounceOwnership(&_VrfManager.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VrfManager *VrfManagerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _VrfManager.Contract.RenounceOwnership(&_VrfManager.TransactOpts)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_VrfManager *VrfManagerTransactor) SetAggregatorAddress(opts *bind.TransactOpts, _aggregatorAddress common.Address) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "setAggregatorAddress", _aggregatorAddress)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_VrfManager *VrfManagerSession) SetAggregatorAddress(_aggregatorAddress common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.SetAggregatorAddress(&_VrfManager.TransactOpts, _aggregatorAddress)
}

// SetAggregatorAddress is a paid mutator transaction binding the contract method 0x47b32448.
//
// Solidity: function setAggregatorAddress(address _aggregatorAddress) returns()
func (_VrfManager *VrfManagerTransactorSession) SetAggregatorAddress(_aggregatorAddress common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.SetAggregatorAddress(&_VrfManager.TransactOpts, _aggregatorAddress)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VrfManager *VrfManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _VrfManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VrfManager *VrfManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.TransferOwnership(&_VrfManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VrfManager *VrfManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VrfManager.Contract.TransferOwnership(&_VrfManager.TransactOpts, newOwner)
}

// VrfManagerInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the VrfManager contract.
type VrfManagerInitializedIterator struct {
	Event *VrfManagerInitialized // Event containing the contract specifics and raw log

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
func (it *VrfManagerInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfManagerInitialized)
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
		it.Event = new(VrfManagerInitialized)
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
func (it *VrfManagerInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfManagerInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfManagerInitialized represents a Initialized event raised by the VrfManager contract.
type VrfManagerInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VrfManager *VrfManagerFilterer) FilterInitialized(opts *bind.FilterOpts) (*VrfManagerInitializedIterator, error) {

	logs, sub, err := _VrfManager.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &VrfManagerInitializedIterator{contract: _VrfManager.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VrfManager *VrfManagerFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *VrfManagerInitialized) (event.Subscription, error) {

	logs, sub, err := _VrfManager.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfManagerInitialized)
				if err := _VrfManager.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_VrfManager *VrfManagerFilterer) ParseInitialized(log types.Log) (*VrfManagerInitialized, error) {
	event := new(VrfManagerInitialized)
	if err := _VrfManager.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfManagerOperatorDeRegisteredIterator is returned from FilterOperatorDeRegistered and is used to iterate over the raw logs and unpacked data for OperatorDeRegistered events raised by the VrfManager contract.
type VrfManagerOperatorDeRegisteredIterator struct {
	Event *VrfManagerOperatorDeRegistered // Event containing the contract specifics and raw log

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
func (it *VrfManagerOperatorDeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfManagerOperatorDeRegistered)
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
		it.Event = new(VrfManagerOperatorDeRegistered)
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
func (it *VrfManagerOperatorDeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfManagerOperatorDeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfManagerOperatorDeRegistered represents a OperatorDeRegistered event raised by the VrfManager contract.
type VrfManagerOperatorDeRegistered struct {
	Operator common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOperatorDeRegistered is a free log retrieval operation binding the contract event 0xb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d73.
//
// Solidity: event OperatorDeRegistered(address operator)
func (_VrfManager *VrfManagerFilterer) FilterOperatorDeRegistered(opts *bind.FilterOpts) (*VrfManagerOperatorDeRegisteredIterator, error) {

	logs, sub, err := _VrfManager.contract.FilterLogs(opts, "OperatorDeRegistered")
	if err != nil {
		return nil, err
	}
	return &VrfManagerOperatorDeRegisteredIterator{contract: _VrfManager.contract, event: "OperatorDeRegistered", logs: logs, sub: sub}, nil
}

// WatchOperatorDeRegistered is a free log subscription operation binding the contract event 0xb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d73.
//
// Solidity: event OperatorDeRegistered(address operator)
func (_VrfManager *VrfManagerFilterer) WatchOperatorDeRegistered(opts *bind.WatchOpts, sink chan<- *VrfManagerOperatorDeRegistered) (event.Subscription, error) {

	logs, sub, err := _VrfManager.contract.WatchLogs(opts, "OperatorDeRegistered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfManagerOperatorDeRegistered)
				if err := _VrfManager.contract.UnpackLog(event, "OperatorDeRegistered", log); err != nil {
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
func (_VrfManager *VrfManagerFilterer) ParseOperatorDeRegistered(log types.Log) (*VrfManagerOperatorDeRegistered, error) {
	event := new(VrfManagerOperatorDeRegistered)
	if err := _VrfManager.contract.UnpackLog(event, "OperatorDeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfManagerOperatorRegisteredIterator is returned from FilterOperatorRegistered and is used to iterate over the raw logs and unpacked data for OperatorRegistered events raised by the VrfManager contract.
type VrfManagerOperatorRegisteredIterator struct {
	Event *VrfManagerOperatorRegistered // Event containing the contract specifics and raw log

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
func (it *VrfManagerOperatorRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfManagerOperatorRegistered)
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
		it.Event = new(VrfManagerOperatorRegistered)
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
func (it *VrfManagerOperatorRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfManagerOperatorRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfManagerOperatorRegistered represents a OperatorRegistered event raised by the VrfManager contract.
type VrfManagerOperatorRegistered struct {
	Operator common.Address
	NodeUrl  string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOperatorRegistered is a free log retrieval operation binding the contract event 0x11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805.
//
// Solidity: event OperatorRegistered(address indexed operator, string nodeUrl)
func (_VrfManager *VrfManagerFilterer) FilterOperatorRegistered(opts *bind.FilterOpts, operator []common.Address) (*VrfManagerOperatorRegisteredIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _VrfManager.contract.FilterLogs(opts, "OperatorRegistered", operatorRule)
	if err != nil {
		return nil, err
	}
	return &VrfManagerOperatorRegisteredIterator{contract: _VrfManager.contract, event: "OperatorRegistered", logs: logs, sub: sub}, nil
}

// WatchOperatorRegistered is a free log subscription operation binding the contract event 0x11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f5805.
//
// Solidity: event OperatorRegistered(address indexed operator, string nodeUrl)
func (_VrfManager *VrfManagerFilterer) WatchOperatorRegistered(opts *bind.WatchOpts, sink chan<- *VrfManagerOperatorRegistered, operator []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _VrfManager.contract.WatchLogs(opts, "OperatorRegistered", operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfManagerOperatorRegistered)
				if err := _VrfManager.contract.UnpackLog(event, "OperatorRegistered", log); err != nil {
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
func (_VrfManager *VrfManagerFilterer) ParseOperatorRegistered(log types.Log) (*VrfManagerOperatorRegistered, error) {
	event := new(VrfManagerOperatorRegistered)
	if err := _VrfManager.contract.UnpackLog(event, "OperatorRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the VrfManager contract.
type VrfManagerOwnershipTransferredIterator struct {
	Event *VrfManagerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *VrfManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfManagerOwnershipTransferred)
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
		it.Event = new(VrfManagerOwnershipTransferred)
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
func (it *VrfManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfManagerOwnershipTransferred represents a OwnershipTransferred event raised by the VrfManager contract.
type VrfManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VrfManager *VrfManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VrfManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VrfManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VrfManagerOwnershipTransferredIterator{contract: _VrfManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VrfManager *VrfManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *VrfManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VrfManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfManagerOwnershipTransferred)
				if err := _VrfManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_VrfManager *VrfManagerFilterer) ParseOwnershipTransferred(log types.Log) (*VrfManagerOwnershipTransferred, error) {
	event := new(VrfManagerOwnershipTransferred)
	if err := _VrfManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfManagerPodAddedToFillWhitelistIterator is returned from FilterPodAddedToFillWhitelist and is used to iterate over the raw logs and unpacked data for PodAddedToFillWhitelist events raised by the VrfManager contract.
type VrfManagerPodAddedToFillWhitelistIterator struct {
	Event *VrfManagerPodAddedToFillWhitelist // Event containing the contract specifics and raw log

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
func (it *VrfManagerPodAddedToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfManagerPodAddedToFillWhitelist)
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
		it.Event = new(VrfManagerPodAddedToFillWhitelist)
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
func (it *VrfManagerPodAddedToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfManagerPodAddedToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfManagerPodAddedToFillWhitelist represents a PodAddedToFillWhitelist event raised by the VrfManager contract.
type VrfManagerPodAddedToFillWhitelist struct {
	Pod common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPodAddedToFillWhitelist is a free log retrieval operation binding the contract event 0x0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956.
//
// Solidity: event PodAddedToFillWhitelist(address pod)
func (_VrfManager *VrfManagerFilterer) FilterPodAddedToFillWhitelist(opts *bind.FilterOpts) (*VrfManagerPodAddedToFillWhitelistIterator, error) {

	logs, sub, err := _VrfManager.contract.FilterLogs(opts, "PodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &VrfManagerPodAddedToFillWhitelistIterator{contract: _VrfManager.contract, event: "PodAddedToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchPodAddedToFillWhitelist is a free log subscription operation binding the contract event 0x0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956.
//
// Solidity: event PodAddedToFillWhitelist(address pod)
func (_VrfManager *VrfManagerFilterer) WatchPodAddedToFillWhitelist(opts *bind.WatchOpts, sink chan<- *VrfManagerPodAddedToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _VrfManager.contract.WatchLogs(opts, "PodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfManagerPodAddedToFillWhitelist)
				if err := _VrfManager.contract.UnpackLog(event, "PodAddedToFillWhitelist", log); err != nil {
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
func (_VrfManager *VrfManagerFilterer) ParsePodAddedToFillWhitelist(log types.Log) (*VrfManagerPodAddedToFillWhitelist, error) {
	event := new(VrfManagerPodAddedToFillWhitelist)
	if err := _VrfManager.contract.UnpackLog(event, "PodAddedToFillWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfManagerPodRemoveToFillWhitelistIterator is returned from FilterPodRemoveToFillWhitelist and is used to iterate over the raw logs and unpacked data for PodRemoveToFillWhitelist events raised by the VrfManager contract.
type VrfManagerPodRemoveToFillWhitelistIterator struct {
	Event *VrfManagerPodRemoveToFillWhitelist // Event containing the contract specifics and raw log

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
func (it *VrfManagerPodRemoveToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfManagerPodRemoveToFillWhitelist)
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
		it.Event = new(VrfManagerPodRemoveToFillWhitelist)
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
func (it *VrfManagerPodRemoveToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfManagerPodRemoveToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfManagerPodRemoveToFillWhitelist represents a PodRemoveToFillWhitelist event raised by the VrfManager contract.
type VrfManagerPodRemoveToFillWhitelist struct {
	Pod common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPodRemoveToFillWhitelist is a free log retrieval operation binding the contract event 0xa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f.
//
// Solidity: event PodRemoveToFillWhitelist(address pod)
func (_VrfManager *VrfManagerFilterer) FilterPodRemoveToFillWhitelist(opts *bind.FilterOpts) (*VrfManagerPodRemoveToFillWhitelistIterator, error) {

	logs, sub, err := _VrfManager.contract.FilterLogs(opts, "PodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &VrfManagerPodRemoveToFillWhitelistIterator{contract: _VrfManager.contract, event: "PodRemoveToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchPodRemoveToFillWhitelist is a free log subscription operation binding the contract event 0xa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f.
//
// Solidity: event PodRemoveToFillWhitelist(address pod)
func (_VrfManager *VrfManagerFilterer) WatchPodRemoveToFillWhitelist(opts *bind.WatchOpts, sink chan<- *VrfManagerPodRemoveToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _VrfManager.contract.WatchLogs(opts, "PodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfManagerPodRemoveToFillWhitelist)
				if err := _VrfManager.contract.UnpackLog(event, "PodRemoveToFillWhitelist", log); err != nil {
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
func (_VrfManager *VrfManagerFilterer) ParsePodRemoveToFillWhitelist(log types.Log) (*VrfManagerPodRemoveToFillWhitelist, error) {
	event := new(VrfManagerPodRemoveToFillWhitelist)
	if err := _VrfManager.contract.UnpackLog(event, "PodRemoveToFillWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VrfManagerVerifyVrfSigIterator is returned from FilterVerifyVrfSig and is used to iterate over the raw logs and unpacked data for VerifyVrfSig events raised by the VrfManager contract.
type VrfManagerVerifyVrfSigIterator struct {
	Event *VrfManagerVerifyVrfSig // Event containing the contract specifics and raw log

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
func (it *VrfManagerVerifyVrfSigIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VrfManagerVerifyVrfSig)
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
		it.Event = new(VrfManagerVerifyVrfSig)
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
func (it *VrfManagerVerifyVrfSigIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VrfManagerVerifyVrfSigIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VrfManagerVerifyVrfSig represents a VerifyVrfSig event raised by the VrfManager contract.
type VrfManagerVerifyVrfSig struct {
	RequestId           *big.Int
	TotalStaking        *big.Int
	SignatoryRecordHash [32]byte
	RandomWords         []*big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterVerifyVrfSig is a free log retrieval operation binding the contract event 0x63c84590f52ca0c49c79136c0126442a83788fb18b23a771dde45b482a0fd4eb.
//
// Solidity: event VerifyVrfSig(uint256 requestId, uint256 totalStaking, bytes32 signatoryRecordHash, uint256[] _randomWords)
func (_VrfManager *VrfManagerFilterer) FilterVerifyVrfSig(opts *bind.FilterOpts) (*VrfManagerVerifyVrfSigIterator, error) {

	logs, sub, err := _VrfManager.contract.FilterLogs(opts, "VerifyVrfSig")
	if err != nil {
		return nil, err
	}
	return &VrfManagerVerifyVrfSigIterator{contract: _VrfManager.contract, event: "VerifyVrfSig", logs: logs, sub: sub}, nil
}

// WatchVerifyVrfSig is a free log subscription operation binding the contract event 0x63c84590f52ca0c49c79136c0126442a83788fb18b23a771dde45b482a0fd4eb.
//
// Solidity: event VerifyVrfSig(uint256 requestId, uint256 totalStaking, bytes32 signatoryRecordHash, uint256[] _randomWords)
func (_VrfManager *VrfManagerFilterer) WatchVerifyVrfSig(opts *bind.WatchOpts, sink chan<- *VrfManagerVerifyVrfSig) (event.Subscription, error) {

	logs, sub, err := _VrfManager.contract.WatchLogs(opts, "VerifyVrfSig")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VrfManagerVerifyVrfSig)
				if err := _VrfManager.contract.UnpackLog(event, "VerifyVrfSig", log); err != nil {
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

// ParseVerifyVrfSig is a log parse operation binding the contract event 0x63c84590f52ca0c49c79136c0126442a83788fb18b23a771dde45b482a0fd4eb.
//
// Solidity: event VerifyVrfSig(uint256 requestId, uint256 totalStaking, bytes32 signatoryRecordHash, uint256[] _randomWords)
func (_VrfManager *VrfManagerFilterer) ParseVerifyVrfSig(log types.Log) (*VrfManagerVerifyVrfSig, error) {
	event := new(VrfManagerVerifyVrfSig)
	if err := _VrfManager.contract.UnpackLog(event, "VerifyVrfSig", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
