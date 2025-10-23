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
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOrRemoveOperatorWhitelist\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"isAdd\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"aggregatorAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"blsApkRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIBLSApkRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"confirmBatchId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deRegisterOperator\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"fillSymbolPriceWithSignature\",\"inputs\":[{\"name\":\"oraclePod\",\"type\":\"address\",\"internalType\":\"contractIOraclePod\"},{\"name\":\"oracleBatch\",\"type\":\"tuple\",\"internalType\":\"structIOracleManager.OracleBatch\",\"components\":[{\"name\":\"symbolPrice\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"blockHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"blockNumber\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"msgHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"oracleNonSignerAndSignature\",\"type\":\"tuple\",\"internalType\":\"structIBLSApkRegistry.OracleNonSignerAndSignature\",\"components\":[{\"name\":\"nonSignerPubkeys\",\"type\":\"tuple[]\",\"internalType\":\"structBN254.G1Point[]\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"apkG2\",\"type\":\"tuple\",\"internalType\":\"structBN254.G2Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"},{\"name\":\"Y\",\"type\":\"uint256[2]\",\"internalType\":\"uint256[2]\"}]},{\"name\":\"sigma\",\"type\":\"tuple\",\"internalType\":\"structBN254.G1Point\",\"components\":[{\"name\":\"X\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"Y\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"totalStake\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_initialOwner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_blsApkRegistry\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"operatorWhitelist\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"podIsWhitelistedForFill\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerOperator\",\"inputs\":[{\"name\":\"nodeUrl\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeOraclePodToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAggregatorAddress\",\"inputs\":[{\"name\":\"_aggregatorAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorDeRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorRegistered\",\"inputs\":[{\"name\":\"operator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"nodeUrl\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PodAddedToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PodRemoveToFillWhitelist\",\"inputs\":[{\"name\":\"pod\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VerifyOracleSig\",\"inputs\":[{\"name\":\"batchId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"totalStaking\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"signatoryRecordHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"marketPrice\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801562000010575f80fd5b50620000216200002760201b60201c565b620001ae565b5f620000386200012b60201b60201c565b9050805f0160089054906101000a900460ff161562000083576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b67ffffffffffffffff8016815f015f9054906101000a900467ffffffffffffffff1667ffffffffffffffff1614620001285767ffffffffffffffff815f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d267ffffffffffffffff6040516200011f919062000193565b60405180910390a15b50565b5f806200013d6200014660201b60201c565b90508091505090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b5f67ffffffffffffffff82169050919050565b6200018d816200016f565b82525050565b5f602082019050620001a85f83018462000182565b92915050565b61226d80620001bc5f395ff3fe608060405234801561000f575f80fd5b50600436106100fe575f3560e01c80638da5cb5b11610095578063c0c53b8b11610064578063c0c53b8b1461024a578063e03c863214610266578063f2fde38b14610296578063fa5db51b146102b2576100fe565b80638da5cb5b146101ea578063a2a2111614610208578063b9a0634d14610224578063bc5db18e1461022e576100fe565b80635df45946116100d15780635df4594614610188578063715018a6146101a65780637943b99f146101b05780638c76d2bd146101cc576100fe565b8063097c4af114610102578063380bbe531461011e5780633fd407d41461013c57806347b324481461016c575b5f80fd5b61011c6004803603810190610117919061132b565b6102ce565b005b610126610430565b60405161013391906113b5565b60405180910390f35b610156600480360381019061015191906113f8565b610455565b604051610163919061143d565b60405180910390f35b610186600480360381019061018191906113f8565b610472565b005b61019061052b565b60405161019d91906114b1565b60405180910390f35b6101ae61054e565b005b6101ca60048036038101906101c591906113f8565b610561565b005b6101d461067f565b6040516101e191906114e2565b60405180910390f35b6101f2610685565b6040516101ff91906113b5565b60405180910390f35b610222600480360381019061021d91906113f8565b6106ba565b005b61022c6107d7565b005b610248600480360381019061024391906118ac565b61091e565b005b610264600480360381019061025f9190611934565b610bf4565b005b610280600480360381019061027b91906113f8565b610d88565b60405161028d919061143d565b60405180910390f35b6102b060048036038101906102ab91906113f8565b610da5565b005b6102cc60048036038101906102c791906119ae565b610e29565b005b60035f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16610357576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161034e90611a92565b60405180910390fd5b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16633682a450336040518263ffffffff1660e01b81526004016103af91906113b5565b5f604051808303815f87803b1580156103c6575f80fd5b505af11580156103d8573d5f803e3d5ffd5b505050503373ffffffffffffffffffffffffffffffffffffffff167f11a85ea4a40584362c3d9c17685709a2e02b466ac78d5eb00b6aff73d90f58058383604051610424929190611aea565b60405180910390a25050565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6002602052805f5260405f205f915054906101000a900460ff1681565b61047a610f7e565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16036104e8576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016104df90611b7c565b60405180910390fd5b8060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050565b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b610556610f7e565b61055f5f611005565b565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146105f0576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016105e790611c0a565b60405180910390fd5b600160025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055507f0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe9568160405161067491906113b5565b60405180910390a150565b60045481565b5f8061068f6110d6565b9050805f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1691505090565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610749576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161074090611c0a565b60405180910390fd5b5f60025f8373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055507fa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f816040516107cc91906113b5565b60405180910390a150565b60035f3373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16610860576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161085790611a92565b60405180910390fd5b5f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d8cf98ca336040518263ffffffff1660e01b81526004016108b891906113b5565b5f604051808303815f87803b1580156108cf575f80fd5b505af11580156108e1573d5f803e3d5ffd5b505050507fb2c38c6252ee2d17f80059fb47a790e20f7bd75e7ba577685375e5484f412d733360405161091491906113b5565b60405180910390a1565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146109ad576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016109a490611c0a565b60405180910390fd5b8260025f8273ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f9054906101000a900460ff16610a37576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610a2e90611c98565b60405180910390fd5b5f805f8054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff166318f7ef2c86606001358760400135876040518463ffffffff1660e01b8152600401610a9d93929190611ed6565b6040805180830381865afa158015610ab7573d5f803e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610adb9190611f50565b915091505f85805f0190610aef9190611f9a565b8080601f0160208091040260200160405190810160405280939291908181526020018383808284375f81840152601f19601f8201169050808301925050505050505090508673ffffffffffffffffffffffffffffffffffffffff166328bb986c826040518263ffffffff1660e01b8152600401610b6c9190612066565b5f604051808303815f87803b158015610b83575f80fd5b505af1158015610b95573d5f803e3d5ffd5b505050507f2f8b976598490503c5965cf40bc6629717a2aa0b1c5be9b4b4d6570a9dc6a80e60045f815480929190610bcc906120b3565b91905055848484604051610be394939291906120fa565b60405180910390a150505050505050565b5f610bfd6110fd565b90505f815f0160089054906101000a900460ff161590505f825f015f9054906101000a900467ffffffffffffffff1690505f808267ffffffffffffffff16148015610c455750825b90505f60018367ffffffffffffffff16148015610c7857505f3073ffffffffffffffffffffffffffffffffffffffff163b145b905081158015610c86575080155b15610cbd576040517ff92ee8a900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6001855f015f6101000a81548167ffffffffffffffff021916908367ffffffffffffffff1602179055508315610d0a576001855f0160086101000a81548160ff0219169083151502179055505b610d1388611110565b610d1d8787611124565b5f6004819055508315610d7e575f855f0160086101000a81548160ff0219169083151502179055507fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d26001604051610d759190612190565b60405180910390a15b5050505050505050565b6003602052805f5260405f205f915054906101000a900460ff1681565b610dad610f7e565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff1603610e1d575f6040517f1e4fbdf7000000000000000000000000000000000000000000000000000000008152600401610e1491906113b5565b60405180910390fd5b610e2681611005565b50565b60015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610eb8576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610eaf90611c0a565b60405180910390fd5b5f73ffffffffffffffffffffffffffffffffffffffff168273ffffffffffffffffffffffffffffffffffffffff1603610f26576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610f1d90612219565b60405180910390fd5b8060035f8473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020015f205f6101000a81548160ff0219169083151502179055505050565b610f866111a7565b73ffffffffffffffffffffffffffffffffffffffff16610fa4610685565b73ffffffffffffffffffffffffffffffffffffffff161461100357610fc76111a7565b6040517f118cdaa7000000000000000000000000000000000000000000000000000000008152600401610ffa91906113b5565b60405180910390fd5b565b5f61100e6110d6565b90505f815f015f9054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905082825f015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508273ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e060405160405180910390a3505050565b5f7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300905090565b5f806111076111ae565b90508091505090565b6111186111d7565b61112181611217565b50565b815f806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055508060015f6101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055505050565b5f33905090565b5f7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005f1b905090565b6111df61129b565b611215576040517fd7e6bcf800000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b565b61121f6111d7565b5f73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff160361128f575f6040517f1e4fbdf700000000000000000000000000000000000000000000000000000000815260040161128691906113b5565b60405180910390fd5b61129881611005565b50565b5f6112a46110fd565b5f0160089054906101000a900460ff16905090565b5f604051905090565b5f80fd5b5f80fd5b5f80fd5b5f80fd5b5f80fd5b5f8083601f8401126112eb576112ea6112ca565b5b8235905067ffffffffffffffff811115611308576113076112ce565b5b602083019150836001820283011115611324576113236112d2565b5b9250929050565b5f8060208385031215611341576113406112c2565b5b5f83013567ffffffffffffffff81111561135e5761135d6112c6565b5b61136a858286016112d6565b92509250509250929050565b5f73ffffffffffffffffffffffffffffffffffffffff82169050919050565b5f61139f82611376565b9050919050565b6113af81611395565b82525050565b5f6020820190506113c85f8301846113a6565b92915050565b6113d781611395565b81146113e1575f80fd5b50565b5f813590506113f2816113ce565b92915050565b5f6020828403121561140d5761140c6112c2565b5b5f61141a848285016113e4565b91505092915050565b5f8115159050919050565b61143781611423565b82525050565b5f6020820190506114505f83018461142e565b92915050565b5f819050919050565b5f61147961147461146f84611376565b611456565b611376565b9050919050565b5f61148a8261145f565b9050919050565b5f61149b82611480565b9050919050565b6114ab81611491565b82525050565b5f6020820190506114c45f8301846114a2565b92915050565b5f819050919050565b6114dc816114ca565b82525050565b5f6020820190506114f55f8301846114d3565b92915050565b5f61150582611395565b9050919050565b611515816114fb565b811461151f575f80fd5b50565b5f813590506115308161150c565b92915050565b5f80fd5b5f6080828403121561154f5761154e611536565b5b81905092915050565b5f80fd5b5f601f19601f8301169050919050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52604160045260245ffd5b6115a28261155c565b810181811067ffffffffffffffff821117156115c1576115c061156c565b5b80604052505050565b5f6115d36112b9565b90506115df8282611599565b919050565b5f80fd5b5f67ffffffffffffffff8211156116025761160161156c565b5b602082029050602081019050919050565b61161c816114ca565b8114611626575f80fd5b50565b5f8135905061163781611613565b92915050565b5f6040828403121561165257611651611558565b5b61165c60406115ca565b90505f61166b84828501611629565b5f83015250602061167e84828501611629565b60208301525092915050565b5f61169c611697846115e8565b6115ca565b905080838252602082019050604084028301858111156116bf576116be6112d2565b5b835b818110156116e857806116d4888261163d565b8452602084019350506040810190506116c1565b5050509392505050565b5f82601f830112611706576117056112ca565b5b813561171684826020860161168a565b91505092915050565b5f67ffffffffffffffff8211156117395761173861156c565b5b602082029050919050565b5f6117566117518461171f565b6115ca565b905080602084028301858111156117705761176f6112d2565b5b835b8181101561179957806117858882611629565b845260208401935050602081019050611772565b5050509392505050565b5f82601f8301126117b7576117b66112ca565b5b60026117c4848285611744565b91505092915050565b5f608082840312156117e2576117e1611558565b5b6117ec60406115ca565b90505f6117fb848285016117a3565b5f83015250604061180e848285016117a3565b60208301525092915050565b5f61010082840312156118305761182f611558565b5b61183a60806115ca565b90505f82013567ffffffffffffffff811115611859576118586115e4565b5b611865848285016116f2565b5f830152506020611878848285016117cd565b60208301525060a061188c8482850161163d565b60408301525060e06118a084828501611629565b60608301525092915050565b5f805f606084860312156118c3576118c26112c2565b5b5f6118d086828701611522565b935050602084013567ffffffffffffffff8111156118f1576118f06112c6565b5b6118fd8682870161153a565b925050604084013567ffffffffffffffff81111561191e5761191d6112c6565b5b61192a8682870161181a565b9150509250925092565b5f805f6060848603121561194b5761194a6112c2565b5b5f611958868287016113e4565b9350506020611969868287016113e4565b925050604061197a868287016113e4565b9150509250925092565b61198d81611423565b8114611997575f80fd5b50565b5f813590506119a881611984565b92915050565b5f80604083850312156119c4576119c36112c2565b5b5f6119d1858286016113e4565b92505060206119e28582860161199a565b9150509250929050565b5f82825260208201905092915050565b7f506f644d616e616765722e72656769737465724f70657261746f723a207468695f8201527f7320616464726573732068617665206e6f74207065726d697373696f6e20746f60208201527f2072656769737465722000000000000000000000000000000000000000000000604082015250565b5f611a7c604a836119ec565b9150611a87826119fc565b606082019050919050565b5f6020820190508181035f830152611aa981611a70565b9050919050565b828183375f83830152505050565b5f611ac983856119ec565b9350611ad6838584611ab0565b611adf8361155c565b840190509392505050565b5f6020820190508181035f830152611b03818486611abe565b90509392505050565b7f506f644d616e616765722e61646441676772656761746f723a206167677265675f8201527f61746f72416464726573732061646472657373206973207a65726f0000000000602082015250565b5f611b66603b836119ec565b9150611b7182611b0c565b604082019050919050565b5f6020820190508181035f830152611b9381611b5a565b9050919050565b7f506f644d616e616765722e6f6e6c7941676772656761746f724d616e616765725f8201527f3a206e6f74207468652061676772656761746f72206164647265737300000000602082015250565b5f611bf4603c836119ec565b9150611bff82611b9a565b604082019050919050565b5f6020820190508181035f830152611c2181611be8565b9050919050565b7f506f644d616e616765722e6f6e6c79506f6457686974656c6973746564466f725f8201527f46696c6c3a20706f64206e6f742077686974656c697374656400000000000000602082015250565b5f611c826039836119ec565b9150611c8d82611c28565b604082019050919050565b5f6020820190508181035f830152611caf81611c76565b9050919050565b5f819050919050565b611cc881611cb6565b82525050565b5f81519050919050565b5f82825260208201905092915050565b5f819050602082019050919050565b611d00816114ca565b82525050565b604082015f820151611d1a5f850182611cf7565b506020820151611d2d6020850182611cf7565b50505050565b5f611d3e8383611d06565b60408301905092915050565b5f602082019050919050565b5f611d6082611cce565b611d6a8185611cd8565b9350611d7583611ce8565b805f5b83811015611da5578151611d8c8882611d33565b9750611d9783611d4a565b925050600181019050611d78565b5085935050505092915050565b5f60029050919050565b5f81905092915050565b5f819050919050565b5f611dda8383611cf7565b60208301905092915050565b5f602082019050919050565b611dfb81611db2565b611e058184611dbc565b9250611e1082611dc6565b805f5b83811015611e40578151611e278782611dcf565b9650611e3283611de6565b925050600181019050611e13565b505050505050565b608082015f820151611e5c5f850182611df2565b506020820151611e6f6040850182611df2565b50505050565b5f61010083015f8301518482035f860152611e908282611d56565b9150506020830151611ea56020860182611e48565b506040830151611eb860a0860182611d06565b506060830151611ecb60e0860182611cf7565b508091505092915050565b5f606082019050611ee95f830186611cbf565b611ef660208301856114d3565b8181036040830152611f088184611e75565b9050949350505050565b5f81519050611f2081611613565b92915050565b611f2f81611cb6565b8114611f39575f80fd5b50565b5f81519050611f4a81611f26565b92915050565b5f8060408385031215611f6657611f656112c2565b5b5f611f7385828601611f12565b9250506020611f8485828601611f3c565b9150509250929050565b5f80fd5b5f80fd5b5f80fd5b5f8083356001602003843603038112611fb657611fb5611f8e565b5b80840192508235915067ffffffffffffffff821115611fd857611fd7611f92565b5b602083019250600182023603831315611ff457611ff3611f96565b5b509250929050565b5f81519050919050565b5f5b83811015612023578082015181840152602081019050612008565b5f8484015250505050565b5f61203882611ffc565b61204281856119ec565b9350612052818560208601612006565b61205b8161155c565b840191505092915050565b5f6020820190508181035f83015261207e818461202e565b905092915050565b7f4e487b71000000000000000000000000000000000000000000000000000000005f52601160045260245ffd5b5f6120bd826114ca565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82036120ef576120ee612086565b5b600182019050919050565b5f60808201905061210d5f8301876114d3565b61211a60208301866114d3565b6121276040830185611cbf565b8181036060830152612139818461202e565b905095945050505050565b5f819050919050565b5f67ffffffffffffffff82169050919050565b5f61217a61217561217084612144565b611456565b61214d565b9050919050565b61218a81612160565b82525050565b5f6020820190506121a35f830184612181565b92915050565b7f506f644d616e616765722e6164644f70657261746f7257686974656c6973743a5f8201527f206f70657261746f722061646472657373206973207a65726f00000000000000602082015250565b5f6122036039836119ec565b915061220e826121a9565b604082019050919050565b5f6020820190508181035f830152612230816121f7565b905091905056fea2646970667358221220c40307665e0e3b5ac14b5c077fbac94e139dc4a6c00f24be90353d68d09fbafa64736f6c63430008160033",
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
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_OracleManager *OracleManagerTransactor) AddOraclePodToFillWhitelist(opts *bind.TransactOpts, pod common.Address) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "addOraclePodToFillWhitelist", pod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_OracleManager *OracleManagerSession) AddOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.AddOraclePodToFillWhitelist(&_OracleManager.TransactOpts, pod)
}

// AddOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0x7943b99f.
//
// Solidity: function addOraclePodToFillWhitelist(address pod) returns()
func (_OracleManager *OracleManagerTransactorSession) AddOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.AddOraclePodToFillWhitelist(&_OracleManager.TransactOpts, pod)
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
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_OracleManager *OracleManagerTransactor) RemoveOraclePodToFillWhitelist(opts *bind.TransactOpts, pod common.Address) (*types.Transaction, error) {
	return _OracleManager.contract.Transact(opts, "removeOraclePodToFillWhitelist", pod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_OracleManager *OracleManagerSession) RemoveOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.RemoveOraclePodToFillWhitelist(&_OracleManager.TransactOpts, pod)
}

// RemoveOraclePodToFillWhitelist is a paid mutator transaction binding the contract method 0xa2a21116.
//
// Solidity: function removeOraclePodToFillWhitelist(address pod) returns()
func (_OracleManager *OracleManagerTransactorSession) RemoveOraclePodToFillWhitelist(pod common.Address) (*types.Transaction, error) {
	return _OracleManager.Contract.RemoveOraclePodToFillWhitelist(&_OracleManager.TransactOpts, pod)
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

// OracleManagerPodAddedToFillWhitelistIterator is returned from FilterPodAddedToFillWhitelist and is used to iterate over the raw logs and unpacked data for PodAddedToFillWhitelist events raised by the OracleManager contract.
type OracleManagerPodAddedToFillWhitelistIterator struct {
	Event *OracleManagerPodAddedToFillWhitelist // Event containing the contract specifics and raw log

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
func (it *OracleManagerPodAddedToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerPodAddedToFillWhitelist)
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
		it.Event = new(OracleManagerPodAddedToFillWhitelist)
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
func (it *OracleManagerPodAddedToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerPodAddedToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerPodAddedToFillWhitelist represents a PodAddedToFillWhitelist event raised by the OracleManager contract.
type OracleManagerPodAddedToFillWhitelist struct {
	Pod common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPodAddedToFillWhitelist is a free log retrieval operation binding the contract event 0x0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956.
//
// Solidity: event PodAddedToFillWhitelist(address pod)
func (_OracleManager *OracleManagerFilterer) FilterPodAddedToFillWhitelist(opts *bind.FilterOpts) (*OracleManagerPodAddedToFillWhitelistIterator, error) {

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "PodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &OracleManagerPodAddedToFillWhitelistIterator{contract: _OracleManager.contract, event: "PodAddedToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchPodAddedToFillWhitelist is a free log subscription operation binding the contract event 0x0f03d73639f906b5c157addff1f4cf32050778e7631076cc5818249bf9ffe956.
//
// Solidity: event PodAddedToFillWhitelist(address pod)
func (_OracleManager *OracleManagerFilterer) WatchPodAddedToFillWhitelist(opts *bind.WatchOpts, sink chan<- *OracleManagerPodAddedToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "PodAddedToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerPodAddedToFillWhitelist)
				if err := _OracleManager.contract.UnpackLog(event, "PodAddedToFillWhitelist", log); err != nil {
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
func (_OracleManager *OracleManagerFilterer) ParsePodAddedToFillWhitelist(log types.Log) (*OracleManagerPodAddedToFillWhitelist, error) {
	event := new(OracleManagerPodAddedToFillWhitelist)
	if err := _OracleManager.contract.UnpackLog(event, "PodAddedToFillWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OracleManagerPodRemoveToFillWhitelistIterator is returned from FilterPodRemoveToFillWhitelist and is used to iterate over the raw logs and unpacked data for PodRemoveToFillWhitelist events raised by the OracleManager contract.
type OracleManagerPodRemoveToFillWhitelistIterator struct {
	Event *OracleManagerPodRemoveToFillWhitelist // Event containing the contract specifics and raw log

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
func (it *OracleManagerPodRemoveToFillWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OracleManagerPodRemoveToFillWhitelist)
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
		it.Event = new(OracleManagerPodRemoveToFillWhitelist)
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
func (it *OracleManagerPodRemoveToFillWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OracleManagerPodRemoveToFillWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OracleManagerPodRemoveToFillWhitelist represents a PodRemoveToFillWhitelist event raised by the OracleManager contract.
type OracleManagerPodRemoveToFillWhitelist struct {
	Pod common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPodRemoveToFillWhitelist is a free log retrieval operation binding the contract event 0xa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f.
//
// Solidity: event PodRemoveToFillWhitelist(address pod)
func (_OracleManager *OracleManagerFilterer) FilterPodRemoveToFillWhitelist(opts *bind.FilterOpts) (*OracleManagerPodRemoveToFillWhitelistIterator, error) {

	logs, sub, err := _OracleManager.contract.FilterLogs(opts, "PodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return &OracleManagerPodRemoveToFillWhitelistIterator{contract: _OracleManager.contract, event: "PodRemoveToFillWhitelist", logs: logs, sub: sub}, nil
}

// WatchPodRemoveToFillWhitelist is a free log subscription operation binding the contract event 0xa71248a526170e3158b0eedf7fd05aa7a4dcb2a541d97b4fd02ec3f1d15b029f.
//
// Solidity: event PodRemoveToFillWhitelist(address pod)
func (_OracleManager *OracleManagerFilterer) WatchPodRemoveToFillWhitelist(opts *bind.WatchOpts, sink chan<- *OracleManagerPodRemoveToFillWhitelist) (event.Subscription, error) {

	logs, sub, err := _OracleManager.contract.WatchLogs(opts, "PodRemoveToFillWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OracleManagerPodRemoveToFillWhitelist)
				if err := _OracleManager.contract.UnpackLog(event, "PodRemoveToFillWhitelist", log); err != nil {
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
func (_OracleManager *OracleManagerFilterer) ParsePodRemoveToFillWhitelist(log types.Log) (*OracleManagerPodRemoveToFillWhitelist, error) {
	event := new(OracleManagerPodRemoveToFillWhitelist)
	if err := _OracleManager.contract.UnpackLog(event, "PodRemoveToFillWhitelist", log); err != nil {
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
