package node

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	types2 "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/roothash-pay/oracle-node/bindings/bls"
	"github.com/roothash-pay/oracle-node/bindings/oracle"
	"github.com/roothash-pay/oracle-node/client"
	"github.com/roothash-pay/oracle-node/config"
	"github.com/roothash-pay/oracle-node/sign"

	"github.com/consensys/gnark-crypto/ecc/bn254"
)

func registerOperator(ctx context.Context, cfg *config.Config, priKey *ecdsa.PrivateKey, node string, keyPairs *sign.KeyPair) (*types2.Transaction, error) {
	ethCli, err := client.DialEthClientWithTimeout(ctx, cfg.RhsChainRpc, false)
	if err != nil {
		return nil, fmt.Errorf("failed to dial eth client, err: %v", err)
	}
	oracleContract, err := oracle.NewOracleManager(common.HexToAddress(cfg.OracleManagerAddress), ethCli)
	if err != nil {
		return nil, fmt.Errorf("failed to new OracleManager contract, err: %v", err)
	}

	fParsed, err := oracle.OracleManagerMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("failed to get OracleManager contract abis, err: %v", err)
	}
	rawOracleContract := bind.NewBoundContract(
		common.HexToAddress(cfg.OracleManagerAddress), *fParsed, ethCli, ethCli,
		ethCli,
	)

	blsRegContract, err := bls.NewBLSApkRegistry(common.HexToAddress(cfg.BlsRegistryAddress), ethCli)
	if err != nil {
		return nil, fmt.Errorf("failed to new BLSApkRegistry contract, err: %v", err)
	}

	bParsed, err := bls.BLSApkRegistryMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("failed to get BLSApkRegistry contract abis, err: %v", err)
	}
	rawBlsRegContract := bind.NewBoundContract(
		common.HexToAddress(cfg.BlsRegistryAddress), *bParsed, ethCli, ethCli,
		ethCli,
	)

	topts, err := client.NewTransactOpts(ctx, cfg.RhsChainID, priKey)
	if err != nil {
		return nil, fmt.Errorf("failed to new transaction option, err: %v", err)
	}

	nodeAddr := crypto.PubkeyToAddress(priKey.PublicKey)
	latestBlock, err := ethCli.BlockNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest block, err: %v", err)
	}

	cOpts := &bind.CallOpts{
		BlockNumber: big.NewInt(int64(latestBlock)),
		From:        nodeAddr,
	}

	msg, err := blsRegContract.GetPubkeyRegMessageHash(cOpts, nodeAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to get PubkeyRegistrationMessageHash, err: %v", err)
	}

	sigMsg := new(bn254.G1Affine).ScalarMultiplication(sign.NewG1Point(msg.X, msg.Y).G1Affine, keyPairs.PrivKey.BigInt(new(big.Int)))

	params := bls.IBLSApkRegistryPubkeyRegistrationParams{
		PubkeyRegistrationSignature: bls.BN254G1Point{
			X: sigMsg.X.BigInt(new(big.Int)),
			Y: sigMsg.Y.BigInt(new(big.Int)),
		},
		PubkeyG1: bls.BN254G1Point{
			X: keyPairs.GetPubKeyG1().X.BigInt(new(big.Int)),
			Y: keyPairs.GetPubKeyG1().Y.BigInt(new(big.Int)),
		},
		PubkeyG2: bls.BN254G2Point{
			X: [2]*big.Int{keyPairs.GetPubKeyG2().X.A1.BigInt(new(big.Int)), keyPairs.GetPubKeyG2().X.A0.BigInt(new(big.Int))},
			Y: [2]*big.Int{keyPairs.GetPubKeyG2().Y.A1.BigInt(new(big.Int)), keyPairs.GetPubKeyG2().Y.A0.BigInt(new(big.Int))},
		},
	}

	regBlsTx, err := blsRegContract.RegisterBLSPublicKey(topts, nodeAddr, params, msg)
	if err != nil {
		return nil, fmt.Errorf("failed to craft RegisterBLSPublicKey transaction, err: %v", err)
	}
	fRegBlsTx, err := rawBlsRegContract.RawTransact(topts, regBlsTx.Data())
	if err != nil {
		return nil, fmt.Errorf("failed to raw RegisterBLSPublicKey transaction, err: %v", err)
	}
	err = ethCli.SendTransaction(ctx, fRegBlsTx)
	if err != nil {
		return nil, fmt.Errorf("failed to send RegisterBLSPublicKey transaction, err: %v", err)
	}

	_, err = client.GetTransactionReceipt(ctx, ethCli, fRegBlsTx.Hash())
	if err != nil {
		return nil, fmt.Errorf("failed to get RegisterBLSPublicKey transaction receipt, err: %v, tx_hash: %v", err, fRegBlsTx.Hash().String())
	}

	regOTx, err := oracleContract.RegisterOperator(topts, node)
	if err != nil {
		return nil, fmt.Errorf("failed to craft RegisterOperator transaction, err: %v", err)
	}
	fRegOTx, err := rawOracleContract.RawTransact(topts, regOTx.Data())
	if err != nil {
		return nil, fmt.Errorf("failed to raw RegisterOperator transaction, err: %v", err)
	}
	err = ethCli.SendTransaction(ctx, fRegOTx)
	if err != nil {
		return nil, fmt.Errorf("failed to send RegisterOperator transaction, err: %v", err)
	}
	_, err = client.GetTransactionReceipt(ctx, ethCli, fRegOTx.Hash())
	if err != nil {
		return nil, fmt.Errorf("failed to get RegisterOperator transaction receipt, err: %v, tx_hash: %v", err, fRegOTx.Hash().String())
	}
	return fRegOTx, nil
}
