// SPDX-License-Identifier: MIT
pragma solidity ^0.8.39;

import {Test} from "forge-std/Test.sol";
import {FileRegistry} from "../src/FileRegistry.sol";

contract FileRegistryTest is Test {
    FileRegistry private registry;

    address private alice;
    address private bob;

    bytes32 private constant DIGEST = 0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef;

    bytes32 private constant ANOTHER_DIGEST = 0xabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcdefabcd;

    event FileRegistered(bytes32 indexed digest, address indexed registrant, uint96 timestamp);

    function setUp() public {
        registry = new FileRegistry();

        alice = makeAddr("alice");
        bob = makeAddr("bob");
    }

    // -------------------------------------------------------------------------
    // Registration tests
    // -------------------------------------------------------------------------

    function testRegisterStoresRecord() public {
        vm.prank(alice);
        registry.register(DIGEST);

        (address registrant, uint96 timestamp) = registry.getRecord(DIGEST);

        assertEq(registrant, alice);
        assertEq(uint256(timestamp), block.timestamp);
    }

    function testRegisterEmitsEvent() public {
        uint96 timestamp = uint96(block.timestamp);

        vm.expectEmit(true, true, false, true, address(registry));
        emit FileRegistered(DIGEST, alice, timestamp);

        vm.prank(alice);
        registry.register(DIGEST);
    }

    function testRegisterRevertsForZeroDigest() public {
        vm.expectRevert(FileRegistry.ZeroDigest.selector);

        registry.register(bytes32(0));
    }

    function testRegisterRevertsForDuplicateDigest() public {
        vm.prank(alice);
        registry.register(DIGEST);

        vm.expectRevert(abi.encodeWithSelector(FileRegistry.AlreadyRegistered.selector, DIGEST));

        vm.prank(bob);
        registry.register(DIGEST);
    }

    function testDifferentAccountsCanRegisterDifferentDigests() public {
        vm.prank(alice);
        registry.register(DIGEST);

        vm.prank(bob);
        registry.register(ANOTHER_DIGEST);

        (address aliceRegistrant,) = registry.getRecord(DIGEST);
        (address bobRegistrant,) = registry.getRecord(ANOTHER_DIGEST);

        assertEq(aliceRegistrant, alice);
        assertEq(bobRegistrant, bob);
    }

    // -------------------------------------------------------------------------
    // Existence tests
    // -------------------------------------------------------------------------

    function testExistsReturnsTrueAfterRegistration() public {
        vm.prank(alice);
        registry.register(DIGEST);

        assertTrue(registry.exists(DIGEST));
    }

    function testExistsReturnsFalseForUnregisteredDigest() public view {
        assertFalse(registry.exists(DIGEST));
    }

    // -------------------------------------------------------------------------
    // Record retrieval tests
    // -------------------------------------------------------------------------

    function testGetRecordReturnsCorrectRegistrant() public {
        vm.prank(alice);
        registry.register(DIGEST);

        (address registrant,) = registry.getRecord(DIGEST);

        assertEq(registrant, alice);
    }

    function testGetRecordRevertsForUnregisteredDigest() public {
        vm.expectRevert(abi.encodeWithSelector(FileRegistry.FileNotRegistered.selector, DIGEST));

        registry.getRecord(DIGEST);
    }

    // -------------------------------------------------------------------------
    // Timestamp tests
    // -------------------------------------------------------------------------

    function testTimestampReflectsBlockTimestamp() public {
        uint256 expectedTimestamp = 1_800_000_000;

        vm.warp(expectedTimestamp);

        vm.prank(alice);
        registry.register(DIGEST);

        (, uint96 timestamp) = registry.getRecord(DIGEST);

        assertEq(uint256(timestamp), expectedTimestamp);
    }

    function testTimestampIsStoredForEachRegistration() public {
        uint256 firstTimestamp = 1_800_000_000;
        uint256 secondTimestamp = firstTimestamp + 100;

        vm.warp(firstTimestamp);

        vm.prank(alice);
        registry.register(DIGEST);

        vm.warp(secondTimestamp);

        vm.prank(bob);
        registry.register(ANOTHER_DIGEST);

        (, uint96 aliceTimestamp) = registry.getRecord(DIGEST);
        (, uint96 bobTimestamp) = registry.getRecord(ANOTHER_DIGEST);

        assertEq(uint256(aliceTimestamp), firstTimestamp);
        assertEq(uint256(bobTimestamp), secondTimestamp);
    }

    // -------------------------------------------------------------------------
    // Fuzz tests
    // -------------------------------------------------------------------------

    function testFuzzRegisterStoresNonZeroDigest(bytes32 digest) public {
        vm.assume(digest != bytes32(0));

        vm.prank(alice);
        registry.register(digest);

        assertTrue(registry.exists(digest));

        (address registrant,) = registry.getRecord(digest);

        assertEq(registrant, alice);
    }
}

