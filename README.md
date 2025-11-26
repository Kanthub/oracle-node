# oracle-node

Oracle-Node is an off-chain oracle network built as a centralized consensus cluster, providing high-reliability external data services for on-chain applications.
It is designed as a unified off-chain infrastructure layer that supports event prediction, price feeds, verifiable randomness generation (VRF), and KYC verification, all coordinated through a secure WebSocket-based message network.

At its core, Oracle-Node is a multi-node off-chain consensus system, where nodes:

Continuously listen to instructions from the manager layer

Exchange state updates and signatures through lightweight WebSocket channels

Perform off-chain computation (price fetching, hash commitments, VRF, KYC proofs)

Reach agreement off-chain

And finally push verified results back to the chain

This design allows the network to operate with:

High throughput

Low-latency message propagation

Strong fault isolation

Flexible off-chain computation models

Horizontal scalability for service modules

Oracle-Node acts as the bridge between off-chain real-world data and on-chain trust, enabling smart contracts to access stable, secure, and consensus-backed external information.