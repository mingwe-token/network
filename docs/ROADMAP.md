# MINGWE Roadmap

1. **Canonical Genesis and Account Format**  
   Establish canonical genesis encoding, native account format, fixed-supply definition, and deterministic allocation rules.

2. **Deterministic Transaction and State Transition**  
   Implement deterministic transaction processing, nonce validation, fee handling, balance updates, and state commitment.

3. **CometBFT Consensus Integration**  
   Integrate CometBFT as the Byzantine Fault Tolerant consensus engine, using a configured validator set independent of token-staking PoS and without Proof of Work mining.

4. **Fixed-Supply Accounting and Fee Policy**  
   Enforce zero inflation and no staking-reward minting. Account for all genesis supply, define treatment of unallocated supply, and implement transaction-fee collection/distribution without token-staking-based consensus.

5. **State Commitment and Recovery**  
   Implement a deterministic application-state commitment; verify it across nodes and after restart/recovery. The current prototype AppHash is only a block-hash checkpoint.

6. **RPC, Wallet Security, and Explorer**  
   Harden RPC access, define stable APIs, protect wallet keys, and build wallet integration and explorer indexing.

7. **Multiple Independent Validators and P2P Security**  
   Deploy independent CometBFT validators, configure safe validator operations, and test peer/network security.

8. **Fault-Injection and Independent Review**  
   Test validator failures, restarts, network interruptions, state recovery, database integrity, and conduct an independent security review.

9. **Public Testnet**  
   Launch a public testnet only after the preceding milestones pass with documented acceptance criteria.

## Development Status

This starter does not claim production-ready consensus, validator infrastructure, wallet security, state proofs, or staking functionality. Public testnet deployment remains conditional on completing and validating the roadmap.
