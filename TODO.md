# TODO List:
### like all other project i will forget about it , message to future me

- [ ] **Fix NewWal method:** Logic currently hardcodes currentSegment: 0. It must scan the directory to find the highest existing segment number.
- [ ] **Implement LSN Recovery:** NewWal must read the tail of the *active* segment to find the last LSN. Currently, restarting the app resets LSN to 0, causing duplicate sequence numbers.
- [ ] **Refactor strings.Builder in Write:** Replace string allocation with a pre-allocated []byte buffer or bytes.Buffer for binary data.

- [ ] **Fix typos and naming confusion** 

- [ ] **Add Config Struct:** Pass a struct to NewWal containing SegmentSize, FlushInterval, and SyncEnabled.

- [ ] **Implement SyncEnabled Boolean:** Use the boolean in startFsyncRoutine to allow disabling fsync.
fsync off means high performance and less reliabilty.

- [ ] **Implement Reader / Iterator:** Add ability to read the log from a specific LSN or Offset i.e lazy read

- [ ] **Verify Checksums on Read:** calculating CRC on write but not checking it