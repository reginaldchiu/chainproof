
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.39;

/// @title FileRegistry
/// @notice Registers and verifies file fingerprints on Ethereum.
contract FileRegistry {
    // -------------------------------------------------------------------------
    // Errors
    // -------------------------------------------------------------------------

    /// @notice The supplied file digest is zero.
    error ZeroDigest();

    /// @notice The file digest has already been registered.
    /// @param digest The duplicated file fingerprint.
    error AlreadyRegistered(bytes32 digest);

    /// @notice No record exists for the supplied file digest.
    /// @param digest The requested file fingerprint.
    error FileNotRegistered(bytes32 digest);

    // -------------------------------------------------------------------------
    // Types
    // -------------------------------------------------------------------------

    /// @notice A registered file record.
    /// @dev address (20 bytes) + uint96 (12 bytes) fit into one storage slot.
    struct FileRecord {
        address registrant;
        uint96 timestamp;
    }

    // -------------------------------------------------------------------------
    // Events
    // -------------------------------------------------------------------------

    /// @notice Emitted when a file fingerprint is successfully registered.
    /// @param digest The SHA-256 fingerprint of the file.
    /// @param registrant The wallet address that registered the fingerprint.
    /// @param timestamp The block timestamp when registration occurred.
    event FileRegistered(
        bytes32 indexed digest,
        address indexed registrant,
        uint96 timestamp
    );

    // -------------------------------------------------------------------------
    // Storage
    // -------------------------------------------------------------------------

    /// @dev The digest is the mapping key, so it is not duplicated in FileRecord.
    mapping(bytes32 digest => FileRecord record) private records;

    // -------------------------------------------------------------------------
    // External functions
    // -------------------------------------------------------------------------

    /// @notice Registers a file fingerprint.
    /// @dev Each digest can only be registered once.
    /// @param digest The SHA-256 fingerprint of the file.
    function register(bytes32 digest) external {
        if (digest == bytes32(0)) {
            revert ZeroDigest();
        }

        if (records[digest].registrant != address(0)) {
            revert AlreadyRegistered(digest);
        }

        // block.timestamp is uint256. uint96 has sufficient range for
        // Unix timestamps, which makes this conversion safe for this use case.
        // forge-lint: disable-next-line(unsafe-typecast)
        uint96 timestamp = uint96(block.timestamp);

        records[digest] = FileRecord({
            registrant: msg.sender,
            timestamp: timestamp
        });

        emit FileRegistered(digest, msg.sender, timestamp);
    }

    /// @notice Checks whether a file fingerprint has been registered.
    /// @param digest The SHA-256 fingerprint of the file.
    /// @return Whether the fingerprint exists.
    function exists(bytes32 digest) external view returns (bool) {
        return records[digest].registrant != address(0);
    }

    /// @notice Retrieves a registered file record.
    /// @param digest The SHA-256 fingerprint of the file.
    /// @return registrant The wallet address that registered the fingerprint.
    /// @return timestamp The block timestamp of registration.
    function getRecord(
        bytes32 digest
    ) external view returns (address registrant, uint96 timestamp) {
        FileRecord storage record = records[digest];

        if (record.registrant == address(0)) {
            revert FileNotRegistered(digest);
        }

        return (record.registrant, record.timestamp);
    }
}

