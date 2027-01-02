# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

OctoGo is a special-purpose, Go-inspired programming language and its compiler,
targeting the Parallax Propeller 2 (P2) 8-core microcontroller. The compiler is a
source-to-source transpiler written in Go: it parses a strict LL(1) subset of a
Go-like language, statically checks it against the P2's zero-allocation/no-GC
hardware model, and emits C that is compiled to a P2 binary by an in-process,
transpiled copy of the flexspin/flexcc C compiler.

This is early-stage work in progress, but the whole pipeline is connected: the
frontend (scanner, parser, formatter), the checker, C emission and the backend
all work, and `ogo build` produces a P2 binary while `ogo run` loads it onto a
board. What is missing is breadth, not a stage -- see **Implementation status**.

## Working rules

Each of these was learned by breaking it; the stories are in `doc/LESSONS.md` (see
**Lessons** below).

- **The board is shared.** Every use of the P2's serial port -- `make board`, `ogo
  run`, `ogo test`, `ogo loadp2`, `scripts/board.sh`, `scripts/cboard.sh` -- runs
  under `flock -w 900 /tmp/p2-board.lock` (`flock -o` where the command starts
  children), as agreed with the p2-11 session that uses the same board. A second
  loader on the port talks over the first; `Prop_Ver G` in a capture is that.
- **The machine is shared**: the user's builder VMs run on it. A batch runs at
  `xargs -P 4` at most, 2 beside `make test`, one heavy batch at a time.
- **A compiler run in a sweep is capped** (`scripts/capped.sh`), and dumpc's exit
  status is the verdict: 0 compiled, 1 refused, anything else a compiler FAULT --
  never logged as a refusal.
- **A commit is gated on the suite log's `exit=0` line and the absence of `FAIL`**,
  never on `cat log &&`. **A change to the checker is built against obeam and
  p2-11 before it is pushed**: they are the packages of several files the suite
  does not have. No edits to `internal/octogo/*.go` while a full suite
  runs: `TestTargetGoStack` and `TestTargetBuildExamples` build `ogo` from the
  working tree as they go.
- **A change to what the emitter writes around every call or every dereference --
  a check, a helper -- is run through `make board` before it is committed**, and so
  is a change to how narrow values or constants are spelled: the host's compiler is
  no witness for the target's typing rules.
- **A new goroutine run case is run with `-count=5`** before it is committed.
- **A change for one shape touches only that shape's programs**:
  `scripts/dumpcorpus.sh` before and after, `scripts/corpusdiff.sh` between them,
  and the two listings' COUNTS compared -- a newly refused program is a file missing
  from the after listing, which corpusdiff does not report.
- Before/after and provenance checks use a **git worktree, never `git stash`**.
- p2-11 (`../p2-11`) is built and tested from a `git archive` copy in a scratch
  directory, never in its own tree (the p2-11 session's request).
- **Pushing and tagging only when the user asks.** Anything posted upstream
  (spin2cpp, flexprop) is shown to the user and approved first, and spin2cpp
  commits carry no Claude trailers.

## The v1.0 exit criterion

v1.0 is gated on a measured criterion, not a date (the user's call, 2026-10-25).
A ROUND is a new domain program written as Go (A DOMAIN PROGRAM IS A PROBE), its
mutants -- about 400 -- against Go on the host and on the board, and a board
sweep of any fuzzer part changed since the round before. A round is CLEAN when it
finds no silent fault: no wrong output, on the host or the board, and no program
Go rejects accepted. A SILENT fault is one the compiler gives no sign of: the
program builds and prints otherwise than Go does, or a program Go rejects
builds. A loud fault, a crash or a refusal the user sees, is fixed but fails no
round, and a refusal of valid Go is a gap, fixed or listed, not a fault. A
release candidate follows three clean rounds in a row; a round that finds a
silent fault FAILED, and puts the count back to 0 (until 2026-12-10 the records
called such a round "silent", after its fault, which read as "nothing found").
Each round's account is in `doc/LESSONS.md`, its count here:

- dom61 (2026-10-24), a measurement chain over float64: failed: a silent fault
  (float64 folds and call order, a typed float constant's rounding) -- 0
- dom62 (2026-10-24), an expression calculator: clean -- 1
- dom63 (2026-10-25), linear algebra over float64: clean, one refusal (the row
  swap through pointers) -- 2
- dom64 (2026-10-25), motor control in float32: failed: a silent fault (a
  float32 compound constant computed in doubles on the host) -- 0
- dom65 (2026-10-25), a firmware update path over Intel HEX: clean -- 1
- dom66 (2026-10-25), text on a character display: failed: a silent fault (%q
  wrote a rune that does not print as it stood) -- 0
- dom67 (2026-10-25), a vacuum system's PLC: clean, one false refusal fixed (an
  inner block's slice holding a view of an outer block's storage) -- 1
- dom68 (2026-10-26), a G-code interpreter and motion planner: clean -- 2
- dom69 (2026-10-26), settings in NOR flash: failed: a silent fault (the
  lifetime summaries: a bare return handed back nothing, and a callee's store
  through a local's address was not the local's), one false refusal fixed (a
  call's error beside a view of a local buffer) -- 0
- dom70 (2026-10-26), a CAN network: failed: a silent fault (an array of structs
  holding an array, a literal's field, copied as one element) -- 0
- dom71 (2026-10-26), a sealed telemetry link (SHA-256, HKDF,
  ChaCha20-Poly1305): failed: a silent fault (a goto back's declarations kept
  from the first pass; a deferred call's change to a named result lost after a
  forwarded call), three false refusals fixed (a parameter given a view of the
  body's local, an error beside a view through a field, an interface and a
  forwarded call), one listed (an if's local kept by a parameter) -- 0
- dom72 (2026-10-26), an SD card's FAT16 file system under a data logger:
  failed: a silent fault (a string a Builder over a local array hands out, and
  the Builder itself held in a field, kept past the frame), two false refusals
  fixed (a store through a name that holds a pointer), two loud C refusals fixed
  (a by-value struct named like a member, on the board; an array of Builders),
  one listed (a callee keeping a string field beside a buffer) -- 0
- dom73 (2026-10-27), the network side of a sensor node (ARP, IPv4 fragments,
  DHCP, DNS, TCP over a cable that loses frames): failed: a silent fault (a
  slice of a struct's array of a defined array type typed by its extents, `%T`
  of it wrong), two false refusals fixed (a callee's spread into append taken to
  keep the slice; copy between the two typings) -- 0
- dom74 (2026-10-27), a polyphonic synthesizer (a MIDI track, six voices, a DAC
  cog): clean, one loud fault fixed (the lifetime summaries' walk through the calls
  a rebound buffer holds never ended) -- 1
- dom75 (2026-10-27), compressed assets in flash (Go's flate, zlib and gzip
  readers ported, an LZ77 and Huffman encoder, a flash cog, a logger cog): clean,
  one false refusal listed (a field kept out of a struct holding a view of the
  frame in another) -- 2
- dom76 (2026-10-27), configuration and telemetry over JSON-RPC (encoding/json's
  scanner, strconv's parsers and utf8 ported, COBS frames over a spoiling line, a
  retransmitting client cog): clean, one loud host fault fixed (the host shim did
  not say a panic does not return) -- 3
- **v1.0.0-rc.1** (2026-10-27), tagged after dom76: rounds against it count from
  0 of 3, and its two weeks in public from its release
- dom77 (2026-10-27), a sensor node's messages in protobuf's wire format
  (protowire and encoding/base64 ported, a producer cog framing batches onto
  base64 lines): failed: a silent fault (a callee's view of a view of its
  parameter kept past the frame; what a call hands back holds, asked nowhere it
  is bound), one false refusal fixed (a []byte's contents held to a holder's
  marks), a loud fault fixed (a slice of slices of pointers named a typedef
  nobody declared, and two element types were one C name), two listed (a store
  two pointers past a receiver; a slice literal's backing dated to the inner
  block it is read in) -- 0
- dom78 (2026-10-28), a scheduler on a real-time clock (Go 1.20's time calendar,
  Format, Parse and Duration, sort and container/heap ported, cron specs, a
  clock cog): failed: a silent fault (a typed integer constant computed through
  a float, written as C doubles; what a method hands back of its receiver's
  holdings, unasked in a callee's summary; the backend's copy of a struct
  argument, never given back by a function with no frame, fixed in the backend
  and all five regenerated; a struct embedding an array type, its member taken
  for no array), one false refusal fixed (a Swap of a local slice's elements,
  dom77's sort) -- 0
- **v1.0.0-rc.2** (2026-10-28), tagged after dom78 on its fixes: rounds against
  it count from 0 of 3, and its two weeks in public from its release
- dom79 (2026-10-28), signed firmware updates (Ed25519 over ref10, SHA-512, an
  uploader cog's CRC-32 frames, A/B slots and rollback), the first round against
  rc.2: clean -- 1
- dom80 (2026-10-28), an oscillatory rheometer's measurement chain (gonum's real
  FFTPACK, windows and stat over float64, a sampling cog), the second round
  against rc.2: clean, two false refusals fixed (len of a package array declared
  below; a value list of package arrays and slices) -- 2
- dom81 (2026-10-29), an instrument panel's display (x/image's vector
  rasterizer, math/fixed, font and basicfont, image/draw's DrawMask and
  Floyd-Steinberg, an ST7789 cog), the third round against rc.2: failed: a
  silent fault (the backend's compound assignment of a row's element, whose
  index holds a call, loaded nothing; a goroutine's last byte lost at the
  program's end), two loud faults fixed (a comma-ok assertion declaring the name
  it asserts; a struct parameter's address in an interface), two false refusals
  fixed (a struct literal's methods chained; a parameter named like a package
  function), two listed (a comma-ok assertion in a for clause's init; a
  parenthesised element type) -- 0
- **v1.0.0-rc.3** (2026-10-29), tagged after dom81 on its fixes, with `ogo run -9`
  (the user's call: in before v1.0.0): rounds against it count from 0 of 3, and its
  two weeks in public from its release
- dom82 (2026-10-29), a temperature controller on a Modbus RTU line
  (goburrow/modbus's client, mbserver's server on a cog, a PID loop in float64, a
  line that spoils frames), the first round against rc.3: clean, one false refusal
  fixed (an empty slice literal handed back), two listed (a string conversion bound
  to a local; a parenthesised element type in an array type) -- 1
- dom83 (2026-10-29), QR codes on an instrument's labels (rsc.io/qr's gf256,
  coding and PNG writer ported, a scanner's read-back, a label printer cog), the
  second round against rc.3: failed: a silent fault (a typed constant's method's
  result typed by nothing, so Go's rejects of it built; what a method hands back
  of a receiver in a parameter's contents, and a Builder in a struct, unasked in
  a callee's summary), one loud fault fixed (a chain past a constant's method),
  one listed (a method's slice through a pointer to a local taken for the
  local's) -- 0
- dom84 (2026-10-29), an environmental station's sensors (periph.io's physic
  units, I2C, mmr, 1-Wire and the bmxx80, ina219, mcp9808 and ds18b20 drivers
  with their tests, a bus cog modelling the chips), against master on dom83's
  fixes: failed: a silent fault (a slice of a call's string taken for a slice,
  so Go's rejects of it built; the address of a string's byte), one loud fault
  fixed (an interface method through a field, an element or a call's result
  given no parameter types) -- 0
- dom85 (2026-10-30), a telemetry logger's records in Snappy (golang/snappy's block
  and framing formats, io's readers, binary's varints and crc32's Castagnoli table
  ported, a sampler cog and a flash cog's NOR flash), against master on dom84's
  fixes: clean, one false refusal listed (a store into what a call hands back of a
  local, opaque to the permit) -- 1
- dom86 (2026-10-30), an instrument's front panel (TinyGo's ds3231, mcp23017,
  at24cx and lis3dh drivers with regmap, legacy and the tester their tests run
  on, a world cog's keys, tilts and power cycle), against master on dom84's
  fixes: failed: a silent fault (printf's literal text past ASCII written as the
  runes of its bytes), one false refusal fixed (a parameter named like a package
  variable, a store to it taken for the package's in the summary), one listed
  (an inner block's local named so) -- 0
- dom87 (2026-10-30), a LoRaWAN sensor node (TinyGo's lora, lorawan, region and
  sx127x drivers over Go's crypto/aes, AES-CMAC over unsafe.Pointer, an SX1276
  modelled under the driver, a network server on a cog), against master on dom86's
  fixes: clean, two false refusals fixed (byte and uint8 in an append, and an alias
  of a predeclared type anywhere; a uintptr compared, Go's overlap check, taken to
  keep a local's slices) -- 1
- dom88 (2026-10-30), a GNSS asset tracker (TinyGo's gps driver, paulmach/orb's
  geometry, simplify, maptile, project and clip, a u-blox on a cog), against
  master on dom87's fixes: failed: a silent fault (a switch clause's
  declarations read in the next clause by their types, and in the body a
  fallthrough leads to; a shadowing declaration dropping the outer variable's
  marks; a variadic call's fixed arguments evaluated after what it packs; an
  untyped constant past int handed to printf), one loud fault fixed (a variadic
  call's fixed arguments not converted as a call's are), two false refusals
  fixed (sibling clauses' declarations of one name; a shadowing local's marks
  given to the variable outside), one listed (a literal's method of an array
  result) -- 0
- dom89 (2026-10-31), a pump station's cellular modem (Go 1.20's regexp and
  regexp/syntax ported, a SIM7000's AT commands on a cog, an SMS router),
  against master on dom88's fixes: failed: a silent fault (a string or a slice
  from a call of a call handed to a function value), three loud faults fixed
  (the summaries' walk of a name a dozen calls rebind ran past the machine's
  memory; nil written to a slice an element or a chain reaches; a string or a
  slice a function value returns handed on), one listed (a call through an
  interface no type implements, taken to reach every function whose address is
  taken) -- 0
- dom90 (2026-10-31), a greenhouse's irrigation over MQTT (paho.mqtt.golang's
  packets, router, store and message identifiers ported with their tests, Go's
  bytes.Buffer and container/list, a broker and three clients over in-memory links,
  the soil and the valves on a cog), against master on dom89's fixes: clean, one
  loud fault fixed (an empty literal of a struct leading with an aggregate, inside
  another literal, refused by the host's compiler) -- 1
- dom91 (2026-10-31), a tunnel oven's recipes and batch log in CSV (Go's bufio
  and encoding/csv ported with their tests, io's readers, strconv's ParseInt, a
  sensors cog and a logger cog), against master on dom90's fix: failed: a silent
  fault (bytes.TrimSpace of nothing but white space handed back an empty slice
  where Go's is nil, which a Scanner takes for no token), one false refusal
  fixed (a method value of a type defined over a scalar, and the emitter's of a
  defined slice type and of a variable given a typed array's literal), one loud
  fault fixed (a package array of a defined slice type given type-elided rows),
  one listed (a *Builder in an interface) -- 0
- dom92 (2026-10-31), a concrete plant's batching scale (Go's text/scanner and
  text/tabwriter ported with their tests and examples, unicode's letter and
  digit tables, a load cell's cog and a ticket printer's), against master on
  dom91's fixes: failed: a silent fault (an import Go reports unused taken for
  used: a field or a local of its name was a use, and a package the main package
  imports was never asked) -- 0
- dom93 (2026-10-31), an electricity meters' data concentrator (Go 1.27's strconv
  ported with its tests -- the unrounded scaling, the decimal's slow path, ftoa and
  atof over Paxson's and testbase's data -- four IEC 62056-21 meters on cogs, a
  concentrator's select over their lines), against master on dom92's fix: clean,
  one loud fault fixed (`ogo build --report` left the data of a program asking
  unsafe.Sizeof unitemized) -- 1
- dom94 (2026-11-01), a cash register's fiscal module (Go 1.27's math/big ported
  with its tests -- nat, Karatsuba, the recursive division, the conversions,
  Int, the Miller-Rabin and Lucas tests -- EAN-13 codes off a scanner cog,
  receipts signed by RSA and chained, a printer cog, the Z report), against
  master on dom93's fix: failed: a silent fault (a value receiver handed on
  whole, `return z` of a `func (z nat)`, was taken to hand on nothing of what
  the method is called on, and a method called on a conversion was no method
  call to the summaries; a part read out of a holder was asked for its contents
  by nothing), two false refusals fixed (a list of pointer bindings; a method of
  several results on a conversion), two loud faults fixed (a slice declared
  without a value under a name C's library has; an anonymous struct's typedef a
  summary's question minted and forgot), three listed (a field read through a
  pointer to a composite literal; a Word stored past a pointer; a field of what
  a method on a literal's address hands back) -- 0
- dom95 (2026-11-01), a door access controller (Go 1.27's crypto/sha1, md5,
  sha256, sha512, hmac and subtle, encoding/base32 and hex ported with their
  tests, two Wiegand readers on cogs, PINs and TOTP secrets, an access log
  chained by HMAC), against master on dom94's fix: clean, one loud fault fixed (a
  name C leaves to the implementation, `asm` or `__restrict`, declared as
  written), one listed (an append to a make) -- 1
- dom96 (2026-11-02), a warehouse tug localized by UWB ranges (Go 1.27's
  math/rand/v2 and internal/chacha8rand ported with their tests, a plant and a
  radio on cogs, a particle filter, orders by Zipf's law toured by 2-opt),
  against master on dom95's fix: clean -- 2
- dom97 (2026-11-02), an industrial gateway's firewall (Go 1.27's net/netip
  ported with its tests, an access list, routes in a trie, connection tracking
  and NAT, the OT and IT networks on cogs merged by time), against master on
  dom95's fix: failed: a silent fault (the initialization order: a variable a
  header's `:=` declares, in a function an initializer calls, read nothing, and
  a method called on a receiver the pass could not type stood for every method
  of its name; and, found gating the fix against go/types' order, the steps
  placed in passes, not as Go places them, a package slice's fill named by its
  backing, a group's typed and interface variables run after the rest, a blank
  variable's initializer dropped, and a variable C initializes statically ready
  from the start, a cycle through one built; and, read off the mutants'
  refusals, a field of a variable typed by a struct written out and inferred, a
  range over a table of test cases, asked nothing, so Go's rejects of it built),
  two false refusals fixed (an empty slice declared and handed back; a value
  list read from above), three listed (a view of a local array of no elements; a
  blank initializer that only panics; a range variable read only by `%T`, on the
  host) -- 0
- dom98 (2026-11-03), a refrigeration compressor watched by a thermal camera (Go
  1.27's compress/lzw and image/gif ported with their tests, image, color,
  palette and draw's Floyd-Steinberg, an 8x8 thermopile on a cog, its frames in
  an animated GIF), against master on dom97's fixes: failed: a silent fault (a
  method called on a type assertion of a name typed by nothing, so println wrote
  its words; a print writing its line up to an argument that panics, on the host
  and more on the board, DIFFERENCES.md's entry gone on the user's call; a
  panic's string written up to a NUL and not indented as Go's runtime writes it,
  and a deferred one evaluated at the return), one false refusal fixed (a zero
  literal stored into a struct holding an array made on the stack, lzw's 64 KB
  `*w = Writer{}`) -- 0
- dom99 (2026-11-04), a wildlife camera trap (Go 1.27's image/jpeg ported with
  its tests, image's YCbCr and its subsample ratios, imageutil's DrawYCbCr, a
  sensor cog encoding each frame in colour by day and in gray under an infrared
  lamp by night, main finding what moved by blocks against a background and
  capturing it as a thumbnail), against master on dom98's fixes: clean -- 1
- dom100 (2026-11-04), a signal box's juridical recorder (Go 1.27's
  index/suffixarray ported with its tests over dom89's regexp, the track's and
  the signals' controllers on cogs, the log sealed in blocks by the suffix
  array's Burrows-Wheeler transform, an FM-index and Index.Write to flash, an
  investigator's FindAllIndex and Lookup), against master on dom98's fixes:
  clean, one false refusal listed (a slice make not stored into a variable) -- 2
- dom101 (2026-11-05), a gas pressure-regulating station's RTU and its SCADA
  master (Go 1.27's crypto/mlkem and crypto/sha3 ported with their tests,
  internal/testhash and subtle, the RTU on a cog reporting in KMAC256 frames,
  its link rekeyed by ML-KEM, a spoiled ciphertext met by implicit rejection),
  against master on dom98's fixes and its own: failed: a silent fault (the
  backend's peephole dropped the AND after a shift right whose mask covered the
  bits below the shift's top one, `x >> 31 & m` and `v >> 30 & 1`, fixed in the
  backend and regenerated; and, found by the regeneration's check, a whole float
  constant past the int64s given to a uint64, strconv's `1e19`, written as a
  double the target converts through 32 bits), one false refusal fixed (a
  uintptr computed with on the way to a comparison, subtle's alignment check),
  one loud fault fixed (a range variable named like a package constant) -- 0
- dom102 (2026-11-05), a card terminal's PIN pad and its acquirer host (Go 1.27's
  crypto/des, crypto/cipher's modes and crypto/aes's generic block ported with their
  tests and cryptotest's, X9.24's TDES DUKPT, ISO 9564 PIN blocks, IBM 3624 offsets,
  the retail MAC, the PIN pad on a cog), the first round against master on dom101's
  fixes: clean, two loud faults fixed (a cast the emitter writes over a compound
  literal, a string's byte at `nibble(v[:], i)`; the backend's crash on a block store
  in a branch a switch's inlined call leaves dead, fixed in the backend and all five
  regenerated) -- 1
- dom103 (2026-11-06), a volcano observatory's seismic station (Go 1.27's
  compress/bzip2, hash/crc64, hash/adler32, hash/fnv and encoding/ascii85 ported
  with their tests, slices.SortFunc and cmp.Compare stenciled, the configuration
  bundles bzip2'd and armoured over a radio cog's text link, a seismometer cog,
  STA/LTA, events reported back), the second round against master on dom101's
  fixes: clean, one loud fault fixed (an operand compared with itself, the NaN
  test cmp.Compare reads of an integer, refused by the host's compiler) -- 2
- dom104 (2026-11-06), an ocean buoy's data logger on a satellite link (Go 1.27's
  compress/flate -- its new encoders of levels 1 to 6, the lazy matcher, the
  decompressor -- and compress/zlib ported with their tests, scaled for the Hub
  RAM and split for the cog's registers, a sensor cog, batches at four levels and
  with the last as the dictionary, frames over a link that loses one), the third
  round against master on dom101's fixes: clean, one loud fault fixed (a
  range body declaring again what its clause declares, `v := v`), one listed (an
  array ranged for its indices alone, unused in the host's C) -- 3
- the listed gaps measured again for rc.4's notes (2026-11-07), against master
  on dom104's fix, rc.4 not tagged: failed: a silent fault (a Builder declared
  from NewBuilder, a pointer to one, a field or an element of one went into an
  interface with methods, and what its String handed a callee through it was
  followed nowhere, a view of a dead frame kept; a blank package variable's
  initializer that may panic left out, a difference filed as a gap since dom97)
  -- 0
- dom105 (2026-11-07), an EV charger's calibration-law meter (Go 1.27's fips140
  nistec, fiat, bigmod and ecdsa ported with their tests, a meter cog signing
  its readings by ECDSA over P-256 in OCMF records, a backend billing them
  across a spoiling gateway), the first round against master on the recheck's
  fixes: failed: a silent fault (a Builder in an interface asking for nothing,
  asserted to one asking for its methods, answered false), two loud faults fixed
  (errors.New taken as a value; testing's Log and its kin as values and a
  testing.T in a method table, every test package asserting to an interface
  asking for Log among them), two false refusals fixed (a method on a call's
  result handed len of a local slice; a method of several results on what a
  field holding a function returns, loud forwarded whole), two listed (a
  lifetime refusal in a branch a constant leaves dead; `*q` of an assertion to a
  pointer to a pointer of another package's type) -- 0
- dom106 (2026-11-08), an electronic shelf label system (Go 1.27's image/png
  reader ported with its tests, image, image/color and hash/crc32, the tags the
  shop's server encodes with Go's own image/png relayed by a base station to the
  labels' cog over a link that loses and spoils frames), the first round against
  master on dom105's fixes: clean, one loud host fault fixed (an interface
  converted to another, rebound at column 0 under an indented statement), one
  listed (a method of several results on an element of a head in parentheses)
  -- 1
- dom107 (2026-11-08), a bench oscilloscope's web interface (Go 1.27's image/png
  writer, net/http's chunked coding, content sniffing and ascii ported with their
  tests, image/draw's general paths, bufio's Writer, a scope's MCU on a cog
  drawing its screen and serving it as PNGs over HTTP/1.1 to a browser that
  decodes them), the second round against master on dom105's fixes: clean -- 2
- dom108 (2026-11-09), a building controller's rule engine (Go 1.27's go/token,
  go/scanner, path and strconv's quoting ported with their tests, rules in Go's
  syntax with //line directives compiled for a controller's cog, a plant on
  another), the third round against master on dom105's fixes: clean, one false
  refusal fixed and a loud fault of its cause (a pointer to a pointer a call
  hands back, compared with nil; Go's rejects of it refused by the backend), one
  listed (a duplicate index refused with no position) -- 3
- **v1.0.0-rc.4** (2026-11-09), tagged after dom108, the third clean round in a
  row, on master as dom105's, dom106's and dom108's fixes left it: rounds against
  it count from 0 of 3, and its two weeks in public from its release
- dom109 (2026-11-09/10), a pick-and-place arm's controller (gonum's num/quat,
  num/dual, num/hyperdual, num/dualquat, spatial/r3 and floats/scalar ported with
  their tests, the kinematics in dual quaternions, the Jacobians in dual numbers,
  the trajectories in hyperdual ones, the drives, the IMU and a camera on cogs),
  the first round against rc.4: clean, two listed (printf's explicit argument
  index; a package's tables of calls outgrowing a cog in its initialization, the
  advice naming main) -- 1
- dom110 (2026-11-10), a cold store's alarm notifier (Go 1.27's net/textproto,
  net/smtp, net/mail, mime and mime/quotedprintable ported with their tests, the
  alarms mailed through an SMTP relay on a cog and read back from its mailbox),
  the second round against rc.4: failed: a silent fault (the target's compiler
  answers 4 for sizeof(_Bool), and an array of bools handed back was copied four
  times its size over the caller's frame, on the board), two false refusals
  fixed (an AND NOT of a constant through a value past 64 bits; a method of
  several results promoted from an embedded struct, called through a field), two
  host-only faults fixed (a named result beside a function literal's own; a
  trigraph in a string), two listed (a method of several results on a
  parenthesised literal's address; a value read out of a local table taken to
  hold the frame) -- 0
- dom111 (2026-11-10), a solar inverter's web API and its cloud uplink (Go
  1.27's net/url ported with its tests and examples, the inverter's HTTP API on
  a cog parsing request targets, queries and forms, the uplink's batches
  redirected through ResolveReference by a cloud on another), the first round
  against master on dom110's fix: failed: a silent fault (a program gc refuses
  for a //go: directive built, only //go:noescape asked where it stands;
  d7ba3b0) -- 0
- dom112 (2026-11-10), a laboratory's instruments found on its network by
  multicast DNS (x/net's dns/dnsmessage ported with its tests, three instruments
  answering mDNS and DNS-SD on cogs, two of them probing for one name, a browser
  caching what they say, a resolver for the vendor's cloud on a fourth), the
  first round against master on dom111's fix: failed: a silent fault (a
  composite literal's values bound for their order rendered with the literal
  still the owner of their copies, so an element's struct holding an array went
  into the outer literal; a value of such a struct left unbound, run before the
  values written before it; 0a4e7ee; a target through a star of a call's several
  results asked neither its name nor its pointer, so Go's rejects of it built;
  9c8b533), two loud faults fixed (a pointer bound for an interface field, an
  internal error; a call standing as an interface field, its argument's copy
  written through the interface) -- 0
- dom113 (2026-11-11/12), a wind turbine's condition monitor reporting to its
  operator's server over HTTP/2 (x/net's http2 framer and http2/hpack ported
  with their tests, httpguts and httpsfv's parsers, the monitor on a cog and the
  server on main's: windows, settings, trailers, priorities, CONTINUATION, a
  reset, a 431 and a GOAWAY), the first round against master on dom112's fixes:
  failed: a silent fault (a bare return's blank array result copied from address
  0, the Hub RAM's first bytes on the board; aa20908), one false refusal fixed
  (a value copied out of a struct parameter's slice of bytes taken to keep its
  contents, the framer's WriteHeaders; 0dce82c), two loud faults fixed (a bare
  return's aggregate result with no variable written 0; printf's %v of a pointer
  to a pointer; 1ad002e), one listed (a struct holding a field of no bytes
  initialized for the target), and one loud fault fixed after the round on the
  user's call (a call through a function value the backend drops as dead
  charging its function every taken function's stack, a false stack overflow on
  the board; d153c3d) -- 0
- dom114 (2026-11-13/14), a supermarket checkout's text (golang.org/x/text's
  transform, encoding, charmap and unicode ported with their tests, the till on
  main and its display, printer, scale and back office on cogs, each another
  charset), the first round against master on dom113's fixes and m0221's:
  failed: a silent fault (a rune literal's \x or octal escape past 0x7f was
  U+FFFD, 253 in a byte; 4152c2f; a byte order mark past a file's beginning,
  which gc's scanner refuses, built; 565f0f5), three listed (a view of an
  element of a slice of arrays taken for the slice's own storage; the address of
  an element of a variable its initializer types, taken for a pointer to the
  element's kind where it goes into an interface with methods; a function
  literal of an array result, refused in another's words) -- 0
- dom115 (2026-11-15), a building's e-paper door signs (golang.org/x/image's
  riff, vp8, vp8l and webp ported with their tests, Go 1.27's NYCbCrA, the
  screens WebP files sent frame by frame over a radio link that spoils frames, a
  sign's controller on a cog decoding and dithering them for its panel), the
  first round against master on dom114's fixes: failed: a silent fault (a call
  statement through a nil function value of no result, reached through an
  element, a field of one or a call's result, written with no nil check: on the
  board it called address zero and went on as if made; 68fcfe2) -- 0
- dom116 (2026-11-16), a ferry terminal's departure boards
  (github.com/golang/freetype's raster, truetype and freetype and x/image's
  math/fixed and font ported with truetype's tests, the boards rendered in
  TrueType by a controller on a cog), the first round against master on
  dom115's fix: clean, a formatter fault fixed (`a & ^b` written `a&^b`;
  1203cd8), eight formatter shapes fixed (32c2653, 1203cd8), three listed -- 1
- dom117 (2026-11-17), a theatre's lighting console (go-colorful, Go 1.27's
  math/rand and sort ported with their tests, the cues faded in perceptual
  colour spaces, a DMX cog), the first round against master on dom116's records:
  failed: a silent fault, on the host (a constant an int holds by way of a value
  it does not written unsigned, `1<<31-1-1` as `(2147483648U - 1 - 1)`, so a
  comparison, a division and a remainder beside a signed operand were unsigned;
  294d151) -- 0
- dom118 (2026-11-18), an APRS weather station, its own digipeater and igate
  (Go 1.27's fmt ported with fmt_test.go's rows, github.com/ebarkie/aprs with
  its tests, a TNC's Bell 202 modem, the air and an APRS-IS server on cogs),
  the first round against master on dom117's records: clean, two false
  refusals fixed (a type switch case naming error or any, the emitter's, with
  no position; 5faaf4c; a slice read out of a struct viewing a local array, its
  bytes taken to keep the array; d7c0627), two listed (a string field kept out
  of a receiver holding a literal's address in another, dom75's; a trailing
  comment's column after a long row, the formatter's) -- 1
- dom119 (2026-11-20), a Holter monitor's recorder (klauspost/compress's fse and
  huff0 and x448/float16 ported with their tests, Go 1.27's fmt carried, an ECG
  front end and a NOR flash on cogs), the first round against master on dom118's
  records: failed: a silent fault (a var group's later spec read an earlier
  one's name before the group declared it, through a value bound ahead of the
  statement; faad282), two loud faults fixed (a constant of a defined type with
  methods going into an interface; 82589ce; a call through an interface no type
  is put into taken to call every taken function, a false stack overflow on the
  board, dom89's listed gap; a46a566), one listed (a method's result through a
  pointer to a local array's element taken for the local's, dom83's) -- 0
- dom120 (2026-11-21), a CubeSat's housekeeping downlink (vivint/infectious's
  Reed-Solomon code and Berlekamp-Welch, dgryski/go-tsz's Gorilla series and
  x/crypto's blake2s ported with their tests, a housekeeping board and a radio
  link on cogs), the first round against master on dom119's records: clean,
  one loud fault fixed (an empty literal of a package array of arrays written
  `{0}`, which the target's compiler refuses for a static; 92d525c), one false
  refusal fixed (the address of a parenthesised array operand declared, with no
  position; 32ef165), one listed (a field read through a pointer to a literal
  or a local, dom94's) -- 1
- dom121 (2026-11-22), a PRP redundancy box's duplicate discard on a
  substation's process bus (bits-and-blooms' bitset and bloom, cespare/xxhash
  and twmb/murmur3 ported with their tests, the two LANs on a cog), the first
  round against master on dom120's records: failed: a silent fault (a call's
  several results forwarded whole held to where they go by their Kinds alone, so
  Go's rejects of it built and a typed var declaration from a call dropped its
  type; 5454ba6; a method's result called on a conversion to a pointer type
  typed by nothing, printed by %d on the host and the board; 54e324b), two false
  refusals fixed (a type defined over a struct type lacking what its embedded
  fields promote; af9b8d5; a method of several results on a conversion to a
  pointer type, with no position; eca89bb), one listed (a return forwarding
  results Go assigns but of other C types, and a typed var declaration of an
  aggregate from a call, with no position) -- 0
- dom122 (2026-11-23), an industrial controller's operator logins and credential
  vault (x/crypto's blowfish, bcrypt, salsa20, scrypt, blake2b and argon2 and Go
  1.27's pbkdf2 ported with their tests, argon2's lanes on cogs, a panel and a
  maintenance link on cogs), the first round against master on dom121's records:
  failed: a silent fault (a typed constant's arithmetic past its type in a
  condition, a switch's tag, a case or an index asked nothing, so Go's rejects
  of it built; 46c03e4), a formatter shape fixed (an empty composite literal
  written on two lines; 64e8508), two listed (a string conversion handed to a
  callee that keeps nothing, which gc copies into the frame; an undefined field
  with steps after it refused by the emitter, a third of the rows with no
  position) -- 0
- dom123 (2026-11-24), a process plant's alarm management (gobwas/glob's lexer,
  parser, compiler and matchers and google/uuid ported with their tests, Go
  1.27's time and unicode's folds cut from GOROOT, two field controllers and a
  pager on cogs), the first round against master on dom122's records: failed: a
  silent fault (printf of a value of a defined array type with a String or an
  Error method wrote the array, a uuid.UUID its bytes; 8881189), two loud faults
  fixed (a struct holding a function returning it among several results, C no
  compiler builds; 58c9799; a pointer to such an array, C naming a question's
  stand-in; 8881189), a false refusal fixed (%s of such an array with an Error;
  8881189), one listed (a slice read out of a struct holding a slice literal,
  its contents taken for the literal's) -- 0
- dom124 (2026-11-25), a water treatment plant's process historian (google/btree
  and montanaflynn/stats ported with their tests, three field controllers on
  cogs, a B-tree's copy-on-write clones handed to a reporter cog), the first
  round against master on dom123's records: failed: a silent fault (a name two
  type switches bind kept the later switch's operand alone; d55a4a4; a method
  called on a local two declarations give two types, or one bound by a copy of a
  package variable, a call's result or a range value, was of no method to the
  summaries, so what it kept was kept in silence; 842aa6e; %T of a type holding
  an interface written out spelled as a diagnostic spells it; 2f4e450), two loud
  faults fixed (a slice of an interface written out whose methods take a slice,
  C no compiler builds; 2f4e450; a package variable of another file read by the
  asking file's tokens, a crash of the checker; 1b97881), two false refusals
  fixed (a type switch case of a pointer to a type holding an interface written
  out; d07ebad; a method of several results on a call's result of a defined
  slice type, with no position; 043db0f), one listed (the same of a defined
  array type) -- 0
- dom125 (2026-11-26), a solar tower's heliostat field (soniakeys/meeus's base,
  interp, julian, deltat, sidereal, nutation, globe, coord, solar, refraction
  and eqtime, unit and sexagesimal ported with their tests, Go 1.27's time cut,
  a clock and three rows of heliostats on cogs), the first round against master
  on the ccgo experiment's records: failed: a silent fault (a method's result on
  a run of binary operators in parentheses and a field of a variable declared
  from a literal of a struct written out typed by nothing, so Go's rejects of
  them built; b0b6703, 906bec9; what a method of several results hands back of
  its receiver's holdings, cleared where its results are taken apart; cc275b1; a
  method on a call or a conversion in parentheses, no chain to the lifetime
  rules; 3df0feb; and, found by the gates, a struct literal read or called on
  where it stands, and a marked holder's method of several results, handing on a
  local array's view; b594d08), a false refusal fixed and a loud fault of its
  cause (a method of several results on a parenthesised operand, with no
  position, and as a call's arguments C no compiler builds; 0070644), two listed
  (a method's result through a local pointer to a literal taken to hold the
  receiver whatever it returns; a receiver stored past every frame refused with
  no position) -- 0
- dom126 (2026-11-27), a bat detector's recorder (mewkiz/flac's flac, frame,
  meta and internal packages and icza/bitio ported with their tests, a
  microphone's cog and an encoder's cog recording a night's calls in FLAC onto
  a card), the first round against master on dom125's records: clean, one
  listed (a statement opening with a composite literal, refused as a syntax
  error) -- 1
- the listed gaps measured again for rc.5's notes (2026-11-28), against master
  on dom126's records, on the user's call to tag rc.5 out of order: failed: a
  silent fault (a value read through a dereference written out of a local
  pointer holding a composite literal's address, `(*z).ex`, and any through two
  stars, asked nothing; 1134d89; a pointer method keeping its receiver, or
  storing it through an argument, called on a literal's address; 31c000d), two
  records found wrong (dom106's row stands, dom124's listed row no gap of its
  own) -- 0
- **v1.0.0-rc.5** (2026-11-28), tagged out of order on the user's call, so that
  the fixes since rc.4 are in a release, on master as the measurement's fixes
  left it: it starts no clock, the count is 0, and the next candidate is the one
  tagged after three clean rounds in a row
- dom127 (2026-11-29), an autonomous yard truck's CAN network (einride/can-go's
  frames, DBC parser, descriptors, text and JSON encodings, its DBC compiler and
  the code it generates for its example database, Go 1.27's text/scanner, sort
  and a cut of encoding/json ported with their tests, the motor controller, the
  sonars and the IO board on cogs), the first round against rc.5: failed: a
  silent fault (a call heading a chain through an interface's method made twice;
  a conversion written around a literal making it twice and four times; a
  conversion of a value reaching the frame kept past it; b0be216; a defined
  struct's slice or pointer given one of a struct written out with its fields,
  so Go's rejects of it built; d534341), two loud faults fixed (a blank package
  variable of a literal's address, on the host; b0be216; a slice or a pointer of
  a struct written out given one of other fields, C no compiler builds;
  d534341), a difference stated (unsafe's layout the target's; 2fccc92), two
  false refusals listed (a conversion to a type in parentheses of a constant no
  constant; Offsetof of a literal's field) -- 0
- dom128 (2026-11-30), a tram's passenger information displays
  (github.com/rivo/uniseg's grapheme clusters, word and sentence boundaries,
  line breaking and East Asian width ported with its tests and examples, the
  vehicle bus, the front sign and the interior display on cogs), the second
  round against rc.5's line, on master d021f8a: clean, one loud gap listed (a
  switch of many cases whose results the C writes through a pointer, past a
  cog's registers) -- 1
- dom129 (2026-12-01), an office fax machine (golang.org/x/image's ccitt and
  tiff ported with their tests, the machine's own T.4 and T.6 encoder over
  ccitt's tables, the scanner and an ECM line on cogs, the page filed as TIFFs
  read back), the third round against rc.5's line, on master 3069c3b: clean,
  one loud host gap listed (a variable read by nothing but unsafe.Sizeof,
  Alignof or Offsetof, unused in the host's C) -- 2
- dom130 (2026-12-02), an apartment building's door intercom (pion/opus's SILK
  decoder, range decoder, table of contents header and Ogg reader and pion/rtp's
  packets, header extensions, packetizer and Opus payloading ported with their
  tests, the door station and the line on cogs), the fourth round against rc.5's
  line, on master 4cb905a: failed: a silent fault (a blank target of a list
  whose value may panic evaluated nothing, `_, _ = a[i], 0` past the end, and a
  blank name of a package list declaration ran nothing, a call included;
  280e47f), three listed (a method promoted from an embedded struct called on a
  literal's address in parentheses, with no position; a store of the frame's
  view through a local holding a literal's address; a blank list whose values
  nothing reads, unused in the host's C) -- 0
- dom131 (2026-12-03), a village church's bell tower
  (github.com/teambition/rrule-go ported with its tests and examples over Go
  1.27's time and its zone database, DCF77's transmitter and receiver on cogs
  setting the clock, the tower's schedules RFC 5545 text walked across Easter
  night and the change to summer time, a ringer cog), the first round against
  master on dom130's records, 8bf7fb0: clean, one loud fault fixed (a struct
  of a 64-bit member passed by value and named like a member the function
  selects, C the target's compiler refuses; bfd12c9) -- 1
- dom132 (2026-12-04), a sailing yacht's chartplotter
  (github.com/adrianmo/go-nmea's parser and 31 sentence types and
  github.com/tidwall/geodesic ported with their tests, a GPS, an instrument
  bus and an ARPA radar on cogs, the route's cross-track error, a ferry's
  closest approach and the race area on the ellipsoid), the second round
  against master on dom131's records, 1c31042: clean, one loud fault fixed
  (constants assigned together to float64 targets, `a, b = 0, 1`, C neither
  compiler builds; f0022f7), one loud gap listed (a function whose parameters
  take more than 32 words crashes the backend), one false refusal listed (a
  call through a function value held in a field, handed a local's address),
  a formatter shape listed -- 2
- dom133 (2026-12-05), a quadcopter's flight controller
  (github.com/chewxy/math32 and go-gl/mathgl's mgl32 ported with their tests,
  the airframe and the radio's SBUS frames on cogs, Mahony's filter, PID loops
  and a failsafe landing), the third round against master on dom132's records,
  34675bf: failed: a silent fault (an untyped constant level dividing by a float
  constant, where a float32 takes it, left to C under an int divisor's guard,
  `4.0 / 5.477` 0.8 and `2.5 / 0.5` a divide by zero; cbcdc62; an array field of
  a small local struct the backend holds in registers, indexed by a variable,
  read at the struct's first register, on the board, the backend's, routed
  around through the struct's address; 8af0d86), one loud fault fixed (a negated
  untyped float constant in an initializer written `--2.5`; cbcdc62) -- 0
- dom134 (2026-12-06), an ADS-B ground station (github.com/twuillemin/modes's
  Mode S and ADS-B decoding, its BDS registers, CPR and Gillham altitudes ported
  with their tests, Go 1.27's fmt carried, the air of five aircraft squittering
  at 2 MHz on a cog, a demodulator cog, main's parity checks, single-bit fixes,
  tracks and alerts), the first round after dom133's failed one, on master
  a03addf, its regeneration: clean, a loud fault fixed (a pointer to a literal
  of a struct written out holding an interface or a function, C naming a type
  nothing declared; 7497d0f), three refusals with no position fixed (an embedded
  field of a struct written out asked nothing, the bitutils tests' `[]struct{
  string; int32 }`, and `any` embedded refused; c2417ec; a member promoted
  through an embedded field on a struct literal where it stands; 3eca660), two
  listed (a method on an element of an array or slice literal; a promoted method
  on a literal's address in parentheses, dom130's), with no position -- 1
- dom135 (2026-12-07), a parcel hub's labelling line
  (github.com/boombuler/barcode's Aztec, Codabar, Code 128, Code 39, Code 93,
  Data Matrix, EAN, PDF417, QR and 2 of 5 encoders ported with their tests, a
  printer's thermal head and a verifier on cogs), the second round after
  dom133's failed one, on master d336ea9: failed: a silent fault (nil in
  parentheses no nil to the checker or the emitter, so `return (nil)` of a slice
  or an interface was wrong on the board and Go's rejects of it built; 83134bc,
  1d86c59), a loud fault fixed (a defined slice type declared nil, `L r = 0;`;
  fb3e8ec), three false refusals fixed (a range over a defined slice of
  pointers; c73f346; a range over a conversion of a local slice, since dom127's
  fix; 76e8452; a call of a method's function value of several results;
  81bf88e), one listed (a package array of slice literals past a cog's registers
  in the initialization, dom109's row) -- 0
- dom136 (2026-12-08), a hardware wallet's signing core
  (github.com/decred/dcrd's secp256k1, ecdsa, schnorr and blake256 ported with
  their tests, the wallet software and the user's buttons on cogs), the first
  round after dom135's failed one, on master 05ce9ad: failed: a silent fault (a
  package variable's literal holding an array a call returns made each call
  twice; 119babe), two false refusals listed (printf of a pointer to an array or
  a slice under a verb but %v; a slice literal of elements a call fills, nested
  in a package variable's literal, with no position), a formatter shape listed
  (an import block left unsorted) -- 0
- dom137 (2026-12-09), a smart infusion pump's drug library and orders
  (github.com/buger/jsonparser and Go 1.27's encoding/json scanner ported with
  their tests, the pharmacy's server and the syringe's motor on cogs), the first
  round after dom136's failed one, on master c416791: failed: a silent fault (a
  function literal's body checked in a block below its parameters and results,
  so := over one declared a second variable, and Go's rejects of it built;
  b353db6), a refusal with no position fixed (printing a slice of slices;
  a07cf91), two false refusals listed (a method called through an interface
  taken to keep its receiver; what any implementation keeps of an argument taken
  to be kept by every call through the interface) -- 0
- dom138 (2026-12-10), a pharmaceutical QC laboratory's titrator and its GLP
  reports (Go 1.27's text/template/parse ported with its tests, the reports
  written by templates main executes, the titrator and the printer on cogs), the
  first round after dom137's failed one, on master bd94747: failed: a silent
  fault (a recursion through an interface method, or a chain of ten methods
  behind interfaces, ran past the cog's eight-level hardware return stack, on
  the board, flexprop#118's nine nested calls, worked around in the build;
  f1a047a; a type switch binding the name of its operand asked its clauses
  nothing, so Go's rejects of them built; f8441fe), a false refusal with no
  position fixed (a type switch case in parentheses; 59bd3f5), one listed (an
  interface, a type written out or `*(T)` in parentheses as a case) -- 0
- dom139 (2026-12-11), a building network's tap (golang.org/x/net's bpf and
  github.com/dchest/siphash ported with their tests, BACnet and Modbus
  traffic filtered by BPF, flows keyed by SipHash, the wire and a capture on
  cogs), the first round after dom138's failed one, on master 1a489c3:
  failed: a silent fault (an interface stored from a nil interface of
  another interface type kept the target's old table, so it was not nil, on
  the host and the board; ffdc52b), two loud faults fixed (a sign before a
  constant spelled negative in a literal or a package variable's value
  written `--4096`; a37b58e; an interface viewed as another tested by a
  chain of else-if the backend's dead-register pass kept past ten minutes;
  b10be2d), three listed (the backend's own time on such chains, reported
  upstream as a draft; type switches binding a name over about 80 cases
  past the backend's registers; a variable declared from a local literal
  keeping its mark when assigned again) -- 0
- dom140 (2026-12-12), a data centre's power gateway (golang.org/x/net's
  html tokenizer and html/atom ported with their tests, two PDUs' and a
  UPS's status pages scraped, the rack on a cog serving them in chunks),
  the first round after dom139's failed one, on master 0f8edc3: failed: a
  silent fault (a defer between a label and a goto back to it ran once,
  with the last pass's arguments, where Go defers every pass's, on the
  host and the board; refused now as one in a for loop is; 357c29e) -- 0
- dom141 (2026-12-13), an induction hardening line (gonum's mathext over its
  cephes and gonum internals, mathext/prng and floats/scalar ported with
  their tests, the plant and a tester on cogs, the shift's quality
  statistics over the special functions), the first round after dom140's
  failed one, on master 14cbe34: clean, one loud fault fixed (nil handed to
  a goroutine's or a deferred call's parameter, written 0 for a slice, C
  neither compiler builds, or asked a type it has none of, a refusal;
  1e94af7) -- 1
- dom142 (2026-12-15), a bottling line's servo network
  (github.com/HdrHistogram/hdrhistogram-go's dense and packed histograms,
  its window and zig-zag varints ported with their tests, the fieldbus
  master and a SCADA station on cogs, the axes' latencies corrected for the
  coordinated omission), the second round after dom140's failed one, on
  master 36a272c: clean, two notes fixed (a statement after a break or a
  continue, which vet reports, builds as in Go, where specs.go said the
  refusal stood exactly where vet reports; a printf verb not suiting its
  argument missing from DIFFERENCES.md's refused list; 6983226) -- 2
- dom143 (2026-12-15), a regional train's passenger announcements
  (github.com/jfreymuth/oggvorbis and vorbis ported with their tests, a
  Vorbis I decoder in float32, the clips in a flash of two banks, an
  announcer cog and a DAC cog), the third round after dom140's failed one,
  on master 929c137: failed: a silent fault (an unexported field of another
  package reached past the chain's first step, read or written; 98db24a; a
  value of another type stored where a call leads, a float truncated into
  an int, and a call's value a place in a for's init; c680f65), a loud
  fault fixed (a string's byte stepped or incremented, C neither compiler
  builds; 35345e8), a loud gap fixed (a place a call leads to, stepped or
  assigned in a header or a list, refused with no position; 618b116), a
  false refusal fixed (a chain past another package's function's result,
  "cannot assign to lib.PM"; c680f65), a difference stated (the sign of a
  NaN an operation makes, and a float32 NaN's bits; 2837eeb), three listed
  (a receiver's holdings kept whole, dom75's and dom77's row; a star over a
  parenthesised dereference's field in a header; a star over a chain in a
  receive clause) -- 0
- dom144 (2026-12-15), a delivery truck's tachograph and its depot
  (github.com/ulikunitz/xz's xz, lzma and internal/hash ported with their
  tests, the sensor and the recorder on cogs, each day an xz file checked at
  the depot against the EU's rules of driving and rest), the first round
  after dom143's failed one, on master 486c1f6: failed: a silent fault (a
  --gostack slot held to its goroutine's chains of direct calls alone, so a
  goroutine whose deep frames are behind interfaces or function values
  built in a slot too small and ran over the next, on the board; 779933d),
  a loud fault fixed (a recursion's first check panicked where the build
  said the stack fits, its margin charged to no hold, main's since
  2026-10-18; 39b48bd), one false refusal listed (a method's result on a
  local holding a composite literal taken to hold the literal, dom125's) --
  0
- dom145 (2026-12-15/16), an orchard's harvest robots (gonum's spatial
  r2, r3, kdtree, vptree, barneshut and curve, stat's mean and variance and
  floats/scalar ported with their tests, a scout and the robots' motors on
  cogs, the trees graded in a vantage point tree and sought in a k-d tree),
  the first round after dom144's failed one, on master fb218de: clean, two
  listed rows met again (a statement opening with a composite literal,
  dom126's; a duplicate index refused with no position, dom108's) -- 1
- dom146 (2026-12-16), a brewery's fermentation cellar (github.com/tinylib/msgp's
  runtime and the code its generator writes for the cellar's types, and
  github.com/philhofer/fwd, ported with their tests, the tank controllers
  speaking MessagePack-RPC and a logger reading Fluentd's forward messages on
  cogs), the second round after dom144's failed one, on master 5fe3138:
  failed: a silent fault (a value of one empty interface viewed as another
  held nothing where it held a type no name of the program's stands for, and
  `case any:` and `.(any)` nothing whatever it held; a4ea6f5; a pointer to an
  interface in a type switch's case taken for the interface, and Go's rejects
  of it built; 25c9cb0), a false refusal fixed (an address of a basic type
  appended to an interface slice; fee022a), a loud fault fixed (a program
  whose C runs past line 32,767 refused as a fault of ogo's; 29f1d6c), two
  listed (a struct field's tag; a case of a pointer to a channel or an
  interface written out) -- 0
- dom147 (2026-12-17), an airport's baggage handling system's PLC software
  distribution (golang.org/x/mod's semver, module, sumdb/tlog, sumdb/note
  and sumdb/dirhash ported with their tests, the distribution server on
  main, the sorter's and the screening line's PLCs on cogs checking each
  release's signed note, its proofs and its files' hash), the first round
  after dom146's failed one, on master 55c69d2: failed: a silent fault (a
  named result hidden by an inner declaration written by its name, so a
  return under a deferred call stored the inner variable and the deferred
  call changed a result the caller never saw; a bare return where a name
  hides a result, which gc refuses, built; b0926f9), a loud host fault
  fixed (a function ending in a select every clause of which ends it, no
  build under gcc -Werror; a270b17), four listed (an element of an array
  through a dereference in parentheses, with no position; a deferred
  method of a struct holding a result's address, dom75's row; a named
  slice result once a view of a local; an array only written by element,
  unused in the host's C, dom79's) -- 0
- dom148 (2026-12-18), a land border crossing's e-gates (golang.org/x/text's
  transform, unicode/norm, width and runes ported with their tests, a
  passport reader and an officer's screen on cogs), the first round after
  dom147's failed one, on master 9ef30c8: failed: a silent fault (a for
  clause's names given a list of values read in its condition as the
  variables outside the loop are typed, `b/2` of an int unsigned beside an
  outer uint32, and an error's nil compared with 0, C no compiler builds;
  80f0812), two listed (a method on a local whose members keep a view of it
  and hand it on through a field's function, refused with no position; a
  variable read only by len of an array, unused in the host's C, dom129's
  row) -- 0
- dom149 (2026-12-19), an ROV's video tether (github.com/pion/rtcp ported
  with its tests, the camera and the tether's modem on cogs, the pilot's
  console reading the stream and sending receiver reports, NACKs, PLIs,
  REMBs and transport-wide feedback), the first round after dom148's
  failed one, on master 28697f8: failed: a silent fault (a method a type
  declares itself lost to the method of its name of an interface it
  embeds, the checker and the emitter asking Go's one search by a lookup
  per kind; 8c47e3b), one loud gap listed (a method promoted from an
  embedded interface taken as a method value, deferred, called on a
  field's chain or a call's result, or as a method expression, refused,
  two with no position) -- 0
- the listed gaps measured again for rc.6's notes (2026-12-19/20), against
  master on dom149's records, b05281d, on the user's call to tag rc.6 out of
  order: failed: eight silent faults (a part of a literal a local pointer
  holds, and a literal's address a field or an element holds, handed on or
  kept by a method, SF-A and SF-G; d0d9475; an interface holding a literal's
  address handed to a method keeping it, SF-B; 42d9d0f; a chain of methods
  handing back their receiver on a literal's or a local's address, SF-C;
  1c300bc; a value read through a star over a chain or a call, `(*o.in).ex`
  and `*second(&x)`, SF-E; 7831578; and three programs Go rejects built: a
  conversion to a type in parentheses no constant, SF-D; 4933ee8; a typed
  float constant's step past its type, SF-F; 1c22f48; an element of an array
  a call hands back typed by its kind, SF-H; 6f05915), one loud fault listed
  (a defined struct's value where a struct written out with its fields
  stands, beside a second type over them, C no compiler builds, L1); the
  gates found SF-E's first form refusing dom120's `unsafeBytes` and
  sweeps/lit-heads' literal of package storage, both fixed before the
  commits -- 0
- **v1.0.0-rc.6** (2026-12-20), tagged out of order on the user's call, so
  that the fixes since rc.5 are in a release, on master as the measurement's
  fixes left it: it starts no clock, the count is 0, and the next candidate
  is the one tagged after three clean rounds in a row
- dom150 (2026-12-20), a container terminal's automated stacking cranes
  (github.com/google/flatbuffers' Go runtime and the code flatc writes for
  its test schemas ported with its tests, the terminal operating system's
  job lists and the cranes' reports read in place, three cranes on cogs),
  the first round against rc.6, on master 091770f: failed: a silent fault
  (a slice of a row two indexes down, its row's C type asked by rendering
  it, called its indexes up to five times; ef91606; == of arrays and
  structs handed both operands to a helper, whose arguments C evaluates in
  no order; b2ba0fa; a literal's element of an array type, copied in after
  the literal, and an append's array values, run out of Go's order beside a
  call; 31d6908), a loud fault fixed (an append of a two-dimensional array
  value, C neither compiler builds; 13a6477) -- 0
- dom151 (2026-12-20/21), a city bus's mobile video recorder
  (github.com/bluenviron/mediacommon/v2's bits and codecs -- H.264, H.265,
  AV1, VP8, VP9, MPEG-4 and MPEG-1 audio, MPEG-4 video, AC-3, E-AC-3,
  Opus, G.711, JPEG and FLAC -- ported with their tests, two cameras and
  a cabin unit on cogs, main keeping the pre-event buffer an incident
  saves), the second round against rc.6's line, on master 43abdfa: clean,
  two false refusals listed (a parameter's contents stored through
  another pointer parameter, or through the receiver one call down, the
  summaries' price of 2026-09; a local holding a literal's address stored
  into an outer variable from an inner block), two listed rows met again
  (dom126's; dom114's) -- 1
- dom152 (2026-12-21), a dam's spillway gate controller (Go 1.27.4's
  crypto/internal/fips140/mldsa and crypto/mldsa ported with their tests,
  each command signed by ML-DSA-44, the link and the plant on cogs), the
  third round against rc.6's line, on master c182c18: clean, one loud
  fault fixed (a struct of more than four longs passed by value and named
  like a member the function selects, Go's own newPublicKey, C the
  target's compiler refuses; 19d2c92), a harness hole fixed (two hangs
  compared as the word TIMEOUT and never loaded, 65 here and 19 of four
  rounds before, these compared since, all 24 with five never on the
  board Go's lines up to the hang, host and board) -- 2
- dom153 (2026-12-22/23), a fleet's firmware updates over a lossy radio
  link (lukechampine.com/blake3's guts, blake3 and bao ported with their
  tests, two field units on cogs verifying each image by its Bao tree), the
  third round against rc.6's line, on master 4fca871: failed: a silent fault
  (a failed assertion of an interface to another named in its panic no
  method, or the wrong one, the helper asking a method's name alone;
  eccd1b5; a conversion to an array or a slice type written out typed by
  nothing, so Go's rejects of it built; 0c901ef; a channel variable declared
  from a defined channel type's value losing the type's name, `var d D = x`
  built; 45ad3b8), a loud fault fixed (append of a channel of another
  element, stopped by the backend's warning; 45ad3b8), a loud gap fixed (a
  conversion to a channel type written out, refused with no position, two
  false refusals beside it; 45ad3b8), one listed (a type assertion past a
  chain's first step, Go's rejects refused with no position, and
  `(*pi).(*A)`) -- 0
- dom154 (2026-12-24/25), a pipeline inspection gauge's data logger
  (github.com/pierrec/lz4/v4's lz4block, lz4stream, xxh32 and frame Reader,
  Writer and CompressingReader ported with their tests, the sensors and the
  logger on cogs writing LZ4 frames to flash, the station reading them back
  on main), the first round after dom153's failed one, on master 0b3f448:
  failed: a silent fault (a method or a field named _ selected, `t._()`,
  `T._`, `s._ = 1`, `S{_: 1}`, and an interface declaring a method `_`, so
  Go's rejects built; 7054579, 5e6849d, c833c5f), a loud fault fixed (two
  `func _()`, C no compiler builds; d9be1b9), a false refusal fixed (two
  methods named _ of one type; 7054579), a refusal with no position fixed (an
  interface a package variable's initializer widens, still refused;
  b244dc7), three listed (`[]byte("abcde")[:n]`; a call's value for a field of
  no bytes and a package variable nothing uses, unused in the host's C) -- 0
- dom155 (2026-12-25/26), a distribution substation's RTU and its control
  centre over IEC 60870-5-104 (github.com/thinkgos/go-iecp5's asdu and cs104's
  APCI and configuration ported with their tests, the session written at both
  ends, the RTU and the plant on cogs, the centre on main across a WAN
  outage), the first round after dom154's failed one, on master ed9fd7e:
  clean, one listed row met again (a tests table's row holding a frame
  literal taken to hold it in every part, dom75's) -- 1
- dom156 (2026-12-26/27), an office floor's KNX/IP router
  (github.com/vapourismo/knx-go's util, cemi, knxnet and dpt ported with their
  tests, the tunnelling session written at both ends, the TP1 line and the
  router on cogs, a panel, the BMS and a commissioning tool on main), the
  second round after dom154's failed one, on master 606a594: failed: a
  silent fault, found sweeping its loud fault's row (a struct holding by
  value a type defined over a struct that points to it, declared before
  the struct's body, C gcc refuses and the target's compiler built with
  what follows laid out as if the type had no bytes, wrong on the board;
  30bed27), two loud faults fixed (an expression past the backend's 79
  terms, written over every type implementing an interface or every Sizeof
  site, refused as a fault of ogo's; 167070e; a slice of a type defined
  over a struct holding a slice, C no compiler builds; 30bed27), a false
  refusal fixed (a field of a function type called on a variable of such a
  type; c921d2f), two listed (a run of 80 operands of another operator, `a
  + b + ...`; a type switch case of about 130 concrete types, past a cog's
  registers), a board reset mid-run counted outside the program, its
  binary holding no instruction that resets the chip (m0225) -- 0
- dom157 (2026-12-28), a harbour's vessel traffic service
  (github.com/golang/geo's s1, r1, r2, r3 and s2's cells, caps, rectangles,
  cell unions and region coverer ported with their tests, the exact
  predicates over exact binary floats in math/big's place, AIS on a cog, the
  harbour's zones as S2 regions), the first round after dom156's failed one,
  on master de2cc0c: clean, one loud fault fixed after the round (a method of
  a struct result returned through an out parameter, called on a
  parenthesised call where a value stands, C no compiler builds; d659399),
  one loud gap (`r := I(mk(3))` of a value refused with no position), one
  listed (a method of a defined array result on a parenthesised head where a
  value stands, refused with no position), two listed rows met again
  (dom106's; dom75's) -- 1
- dom158 (2026-12-28/29), a desalination plant's operator panel and alarm
  printer (golang.org/x/text's unicode/bidi ported with its tests, the
  Unicode Bidirectional Algorithm over its 17.0.0 tables and subsets of the
  UCD's test files, the plant's two trains and the alarm printer on cogs,
  the panel's Arabic alarms with Latin tags, numbers and units laid out
  right to left), the second round after dom156's failed one, on master
  254ddc2: clean -- 2
- dom159 (2026-12-29), an SMT line's automated optical inspection station
  (github.com/disintegration/imaging over Go 1.27's image, image/color and
  palette ported with imaging's tests, a camera and a diverter on cogs,
  main inspecting each board against the golden one by its histograms,
  edges and gray levels, a reject sheet of thumbnails), the third round
  after dom156's failed one, on master 4eb5ae2: clean -- 3
- the listed gaps measured again for rc.7's notes (2026-12-29), against
  master on dom159's records, 9902ce1: failed: a silent fault (printf's %T of
  an operand that may panic, and a print of an array of no elements, written
  from the type alone with the operand unevaluated, `printf("%T\n", 7/z)`
  printing int where Go panics, in rc.6 too; 0a29d9f), two loud faults fixed
  (an assertion on a parenthesised head where an interface stands, C neither
  compiler builds, and on a call refused with no position; a literal of an
  array with an empty extent further in written `{0}` a row, gcc refusing it
  and the target's compiler crashing at file scope; 0a29d9f) -- 0
- dom160 (2026-12-29), an office tower's elevator group controller
  configured in TOML (github.com/pelletier/go-toml/v2's unstable parser,
  characters, danger, tracker and assert, toml's literals, local times and
  highlighted DecodeError ported with their tests and the toml-test suite,
  a decoder of its AST held to the real library's goldens, Go 1.27's time
  cut, three cars on cogs, main's dispatcher and a maintenance tool's
  patches), the first round after the rc.7 measurement's failed one, on
  master bf2e267: clean, one loud row met again (a type assertion to a
  value type past a chain's first step refused with no position, dom153's
  listed row, an assertion Go accepts), a mutant's panic a limit of the
  port (fmt.Printf's 512-byte buffer) -- 1
- dom161 (2026-12-29/30), a dosing skid's gateway reading its devices'
  protobuf frames by their .proto schemas (github.com/emicklei/proto ported
  with its tests over Go 1.27's text/scanner, the flow meter, the pump and
  the tank on cogs), the second round after the rc.7 measurement's failed
  one, on master ca42d5a: failed: a silent fault (a constant slice bound
  past an array's or a constant string's end beside a variable bound,
  `s.srcBuf[i:bufLen]`, asked nothing, so Go's rejects of it built; 3ec72cb),
  one listed (a slice of a parenthesised element declared, `s :=
  (m[1])[i:4]`, refused with no position) -- 0
- dom162 (2026-12-30), a pump factory's fibre laser marking and cutting
  serial plates (github.com/srwiley/rasterx and x/image's vector and
  math/fixed ported with their tests over cuts of Go 1.27's image, the
  laser's head and the lid's interlock on cogs), the first round after
  dom161's failed one, on master 56ae4ab: clean -- 1
- dom163 (2026-12-30), a water utility's data diode at its OT boundary
  (github.com/gabriel-vasile/mimetype's tree of MIME types and its
  detectors ported with their tests over cuts of Go 1.27's mime, unicode
  and time, the fibre and the office's receiver on cogs), the second round
  after dom161's failed one, on master 62bb5f8: clean -- 2
- dom164 (2026-12-31/2027-01-01), a museum showcase's climate and
  lighting controller (periph.io/x/devices' hdc302x, scd4x, ads1x15,
  aht20, mcp23xxx and apa102 drivers over periph.io/x/conn's i2c, spi,
  gpio and physic ported with their tests and the chips' recordings they
  replay, the chips modelled on a bus cog), the third round after
  dom161's failed one, on master 5cdb75e: clean, two loud faults fixed (a
  constant 64-bit divisor in a literal's element written in one word,
  refused by the backend's warning; 744a1e5; a small function of an
  int64 or a float32 parameter on a recursion inlined into itself until
  the build was killed; 1b43a3e) -- 3
- **v1.0.0-rc.7** (2027-01-01), tagged after dom164, the third clean round
  in a row, on master as dom164's fixes left it: rounds against it count
  from 0 of 3, and its two weeks in public from its release
- dom165 (2027-01-01), a fuel dispenser's calculator
  (github.com/shopspring/decimal v1.4.0 over dom94's math/big and Go
  1.27's rat.go and ratconv.go, ported with its tests, the flow meter's
  pulser and the POS link on cogs, each fill priced to the cent half to
  even), the first round against rc.7, on master a01021f: failed: a
  silent fault (a function or a method named _ written as nothing, so the
  emitter's checks of a constant index and slice bound past an array's end
  were asked of no body, and stringer's guard past the end built, in rc.7
  alone; 4b69e8a), no candidate tagged on the fix (the user's call), one
  listed for after v1.0.0 (a call through an interface reaching every type
  put into it, strconv's NumError.Error a recursion no run makes, about 8 KB
  of a goroutine's stack) -- 0

**From a release candidate to v1.0** (the user's call, 2026-10-27, after an
outside review read three clean rounds as the start of a stabilization, not its
end): a release candidate freezes `master` to fixes -- of silent and loud faults,
and of a false refusal whose fix is local; a redesign waits on a branch until
v1.0.0 is tagged, the per-field lifetime marks (dom75's listed refusal) among
them. The rounds go on against `master` as it stands. v1.0.0 is tagged when a
candidate has passed three more clean rounds and two weeks in public with no
silent fault found; a silent fault is fixed, the fix is the next candidate, and
both counts start again. Each candidate and v1.0.0 publish their validation with
their notes: the commit, the host suite's and `make board`'s results, p2-11's on
the board, obeam's builds, the rounds since the last. **The next candidate is
tagged when it has passed three clean rounds in a row**, as rc.1 was (2026-10-30,
the call left to judgment by the user: rc.1, rc.2 and rc.3, each tagged on its
fixes, met a failed round within two days, and a tag per fix pays a release's
validation for a two-week clock the next failed round stops). Until then the
candidate is `master` on its last fix, and the rounds count against it; its three
more and its two weeks in public count from its tag.

## Language feature policy (read before assuming something is excluded)

**The goal is to support what pre-generics Go supports, wherever that is feasible
on the target.** A construct that does not work is therefore *work not yet done*,
not a decision taken -- unless it is one of the hardware-rooted exceptions below.

This distinction matters because it is easy to get backwards. The grammar was
frozen early to reach a proof of concept, and the notes written then ("OctoGo does
not support X") have been read since as design decisions when they were only
status. Floats, the sized integer types, `&&`/`||`, three-clause and range `for`,
labels, multi-package programs and directional channels were all once "not
supported" and are now in the language (specs.go called the last "To maintain a
strict LL(1) grammar" -- it took one extra production, 2026-09-18). So was the bare
conversion `[]int(x)`, parenthesised by rule for the parser's sake until an
alternative measured at one First/Follow decision, settled as Go settles it, took it
(2026-09-21). **Before treating any such note as settled, check whether the
feature actually works** -- and if a stale note is found, fix the note.

The deliberate exceptions, all rooted in the Propeller 2 hardware:

- **No heap.** Nothing allocates at run time. This is what rules out `new`, every
  `make` form but the slice and the (unbuffered) channel one, maps, runtime string
  concatenation, and a function literal that captures its surrounding scope.
- **A goroutine is a physical cog** (there are eight). No scheduler, no
  preemption; `go` starts a real core, not a task.
- **A channel is a P2 hardware lock** over a cell in Hub RAM, static or the
  frame's -- a synchronous rendezvous with no scheduler behind it.
- **An interface value holds a POINTER**, and only a pointer: `var s Shape = &q`,
  never `= q`. Shipped 2026-08-03 -- a data pointer beside a pointer to a statically
  emitted vtable, one table per (concrete type, interface) pair, with type
  assertions and type switches on top. Go copies the value in and allocates for it;
  there is no heap here, so the value form is refused rather than made a silently
  aliasing reference. That is what keeps "a program that compiles here means what it
  means in Go". Devirtualization is the piece still open. See
  `internal/octogo/octogo.go`.

**Generics are a separate category: not supported, not planned, not ruled out.**
A question for after v1 -- whether an LL(1) grammar can describe them at all,
whether they earn their complexity on a microcontroller, and how they meet the
whole-program specialization the compiler already intends. Do not build toward
them, and do not design them out.

**Complex numbers are PLANNED, for release 1.1** (the user's call, 2026-09-24: 1.0
is not rushed, and correctness comes before completeness, so they land after it as
a purely additive change with time to bake). They need no heap, so they are owed,
not excluded. specs.go's "Complex types (planned)" specifies them ahead of the work
-- Go's, a value two floats of its float type, so complex128 is as precise as
float64 is -- and nothing before 1.1 should foreclose any of it.
Until then an imaginary literal (the scanner) and complex64/complex128 where the
program declares no such name (`errUndefined`) say "complex numbers are not
supported yet"; flexcc has no `_Complex`, so the emitter will lower them itself.

**float64 is IEEE double precision, in software** (the user's call, 2026-10-08,
following an outside review; built on a branch 2026-10-24, its costs weighed by the
user and merged the same day, c9eb76c, with obeam's arenas shrunk to keep its VMs
within the SD card's boot limit and the speed of the math functions left for
later: a faster multiplication, which every one of them rests on, and a square
root seeded by the CORDIC). A float64 is `ogo_f64`, a struct of its two words
(`internal/octogo/float64.go`): the arithmetic in words (SoftFloat-2's structure),
the conversions, Go's strconv ported for printing, all emitted only where the C
names the type (f64Section), so a program with no float64 has the C it had. Every
untyped constant meeting a float64 is spelled as the float64 Go rounds it to
(the checker's f64Consts, f64ConstOf), no literal converting to a struct. `math` is
Go's own pure Go source (mathSrc), but Sqrt and the bits functions. The P2 has no
floating-point hardware, so float32 is software already and binary64 costs a
factor more: an addition 860 clocks to a float32's 660, a division 2,900 to 560,
math.Sin 34,000 to the CORDIC-assisted C library's 4,000. Refusing float64 was
declined, since an untyped float constant would then default to float32 and `x :=
0.5` would differ from Go in its type. **A new representation is asked every
workaround its width already has**: each board fault the branch met was one the
emitter routes around for an int64 or a struct, which the two-word float64 had not
been given (a member of a call's result, a 64-bit cast of a 64-bit expression, a
function value's two-word result, an aggregate element). The whole account is in
`doc/LESSONS.md`, "A FLOAT64 OF TWO WORDS".

**A channel is made as Go makes one** (the user's call, 2026-10-08, the review's
first item; done 2026-10-09): `var ch chan T` is nil, `make(chan T)` makes one
(emitMakeChan), its cell static in a package variable's initializer and the
block's in a function, held there by the lifetime rules as a composite literal's
address is (chanMakeRef; a channel counts as a reference, carriesReference and
noteDeclFrameHolder), so a channel a function makes is not returned, kept, sent or
handed to a goroutine -- but for main's outermost block, below. Every cell one make
site makes shares the site's lock, taken first thing in package initialization
(chanSiteInit), so a make costs no lock at run time; the sites take eight locks at
most (chanSiteLocks). A channel variable declared without a value that nothing
writes or addresses and that a channel operation uses is refused as never made
(neverMade). **Buffered channels** (the user's call, 2026-10-09): `make(chan T, n)`
for a constant n declares n slots beside the cell (emitMakeChan, chanInitBufCName),
and the cell carries a ring only for an element some buffered make uses
(chanBufElems), so a program with none is the C it was. The size is the one the
checker computed (chanSizes, by make's second argument), and an element of no bytes
in Go shares one slot (goZeroSized). Two rules the work left: **A migration that
moves every program to a new spelling asks the new spelling every question the old
one was asked** -- the spec tests are that net when they are migrated rather than
rewritten -- and **A value the checker computes is handed to the emitter, not
computed again**: two folds are two answers. The whole story is in
`doc/LESSONS.md`, "The language feature policy's history".

**Main's outermost block outlives every cog** (the user's call, 2026-10-09, the
first step of the channel design): every return from main stops the other cogs
inside main's frame (ogo_end_program) and a panic stops them all or reboots, so a
reference to a variable declared directly in main's body, or to what a statement
there makes, may go to a goroutine, a send or a package variable -- `var buf
[64]byte; go fill(buf[:])` and `ch := make(chan int); go worker(ch)` in main. The emitter's frameRefOf answers no reference for it
(outlivesCogs: main's own body, blockDepthOf <= 1) and the checker's escapesFrame
the same (mainOutlivesCogs, File.mainScope); neither where the program references
its own main (Package.mainReferenced, cached) or main has a goto back
(backwardGoto), which can run a declaration again over storage a goroutine holds. 108 subtests of twelve lifetime
tests had written their refused shape in main and were moved into a `run()` main
calls: **a lifetime test writes its refused shape in a function other than main**.

**Later, from the same review** (recorded at the user's request, not scheduled): a
`go` that reports a cog it could not start instead of panicking; explicit Load/Store operations
beside the defined plain accesses; a `tryAppend` name for the ok form of append; and splitting
specs.go into the rules, the implementation status and the rationale. Done since:
stack slots sized per goroutine (2026-10-17, goslots.go): a go statement that runs
at most once has a slot of its own, sized for its goroutine, where every one of the
program's does; any other program keeps seven slots of the deepest one's size. And
a resource report, `ogo build --report` (2026-10-17, internal/build/report.go): Hub
RAM by its parts, goroutine slots and their needs, locks, data by package variable
and the largest functions, every size the backend's -- the layout off a listing of
the binary's own assembly assembled again (or, where the assembler will not take
it back, of the C compiled with a listing, which the backend optimizes a little
differently and the report says so), each object's size off a `sizeof` table built
into a second compile and read out of its binary (octogo.SizeProbe), the names off
the emitter (octogo.WithReport). And a check at the entry of each function on a
recursion (2026-10-18, stackcheck.go), where it may run: main's cog and a goroutine
of a --gostack slot panic "goroutine stack overflow" before a recursion writes past
the end of the stack, what the panic needs kept free; the margins are the listing's,
in rounds of compiles. A recursion through a function value is seen by what the
value's type may hold (funcclasses.go): the build spells each such call
`OGO_FV(type, callee)` and the C carries a table of each type's functions, two
defined types being two types to the checker since the same day -- and a stack's
size by the same table since 2026-10-21 (the user's call): it names what a value
IS, a method value's lifted wrapper and a several-result function's among them
(fvHeld), and a pointer to one function type read as a pointer to another, through
unsafe.Pointer or converted, opens the signature (noteFuncValuePun).

**A program ends as Go's does, every cog with it** (the user's call, 2026-10-07): a
debug build's panic stops every other cog and then its own (panicHaltC), and a return
from main stops every other cog (ogo_end_program, written where main returns in a
program that starts a cog -- a goroutine or a Spin2 object, whose driver may -- and
nowhere else, so no other program's C changed; on the host it `_Exit`s), on the
target taking the stdio lock first, so no cog begins a print after it, and draining
the line ten milliseconds before it stops them (dom81). A program
calling its own main ends only in the run of main it began with (ogo_main_top). A
stopped cog releases its pins and holds its smart pins in reset, so an ended program
leaves the pins as a reset does. Inside a panic the order is the message, then the
other cogs stopped, then a ten-millisecond drain before the cog stops ITSELF (a
stopped cog resets its smart pins, the line's among them; no drain on the host) --
not the others before the message, the target's stdio taking a lock (__lockio) a
stopped cog could hold. ogo_panicking, set first thing in every panic, makes main's
return wait for a panic under way on another cog. TestOnBoardProgramEnd reads past
the expected text and asks that nothing followed, and `ogo test` stops reading at a
panic's line (loadp2.Capture). **A change to how a program ends is asked which cog
wins a race between the end and a panic.**

**recover is PLANNED, for after v1** (the user's call, 2026-10-07), and with it
the deferred calls a panic runs on its way out. Neither needs a heap -- a record of
each frame with deferred calls, set up on entry, which a panic unwinds to -- so they
are owed, not excluded; but they touch the defer lowering, the goroutine
trampolines, the inlined copies and the stack sizing, cost every call of a function
that defers, and rest on setjmp/longjmp on the target -- measured since 2026-10-08,
when testing's FailNow was built on them: the target's longjmp restores the frame
pointer, the hub stack and the frames' registers and NOT the cog's eight-level
hardware return stack, where a frameless function keeps its return address while it
calls, so a stale address survives the jump and a later return takes it (main's
returned into a test long finished). run saves all eight levels after its setjmp and
restores them where the longjmp lands (testingHWStackC); recover needs the same, at
every frame it can land in. Until then
recover is "not supported yet" and a panic runs no deferred call. Nothing before
then should foreclose it; the one thing that would pull the deferred calls forward
is firmware wanting a `defer` to put a pin safe on a panic.

`specs.go`'s "Relationship to Go" section states the same policy for language
users; keep the two in step.

## Module path vs. directory (important)

- Repo directory on disk: `modernc.org/ogo`
- `go.mod` module path: `modernc.org/ogo`
- Installed binary / CLI command: `ogo` (`go install modernc.org/ogo@latest`)
- Internal packages import as `modernc.org/ogo/internal/...`

The package name inside `internal/octogo` is `octogo` while the module is `ogo`;
that mismatch is deliberate and is the only one left. The stale `// import "..."`
comments that used to contradict all of this have been removed.

The canonical repository is GitLab (`cznic/ogo`); GitHub (`modernc-org/ogo`) is a
mirror that accepts issues/PRs which are then manually merged upstream.

## Commands

```sh
go build ./...              # build everything
go install                 # build + install the `ogo` CLI onto PATH
go test ./...              # fast test of all packages
make test                  # full suite: gofmt, go install, `ogo fmt`, then go test -timeout 24h -count=1 -failfast ./...
make -C internal/octogo race   # go test -race + golint + staticcheck for the compiler core
gofmt -l -s -w .           # canonical Go formatting (CI enforces this)
```

Running one semantic-check spec test (files live in `internal/octogo/testdata/*.ogo`):

```sh
go test ./internal/octogo/ -run 'TestOctoGoSpecs/05_scope_shadowing.ogo' -v
go test ./internal/octogo/ -re '05_' -run TestOctoGoSpecs -v   # -re is a custom flag filtering which .ogo files run
```

CLI subcommands (`ogo <cmd>`): `build`, `run`, `test`, `fmt`, `loadp2`, `smith`,
`help` and `version` all work. There is no stub left.

```sh
ogo fmt -l -w --exclude='\/testdata\/' .   # gofmt-style reformat of .ogo sources in place
ogo smith -seed 12345                      # emit a random OctoGo program to stdout (compiler fuzzer)
ogo smith -seed 12345 -o DIR               # the same into DIR, with a package of its own (pkx) where drawn
ogo build --clock 200MHz .                 # ask for a system clock; default is 160 MHz
ogo build --no-inline .                    # leave inlining to the C backend, as before 2026-09-29
ogo build --report .                       # what the binary takes: Hub RAM, stacks, locks, data, code
```

The run cases -- `emitRunCases` in `internal/octogo/run_test.go`, the programs most
changes are measured by -- run three ways. A subtest is the case's name with its
spaces as `_`, and the pattern is a regexp, so `(`, `)`, `.` and `*` are escaped:

```sh
go test ./internal/octogo -run 'TestEmitCRun/<name>'      # host: gcc and the testdata/hostp2 pthread shim
go test ./internal/octogo -run 'TestTargetBuild/<name>'   # built by the real backend, no board needed
flock -o -w 900 /tmp/p2-board.lock make board             # every case on a P2 (OGO_BOARD_PORT, default /dev/ttyUSB0)
OGO_BOARD_PORT=/dev/ttyUSB0 flock -o -w 900 /tmp/p2-board.lock go test -v ./internal/octogo -run 'TestOnBoard/<name>'
```

## The board

**The clock is a BUILD-time choice and 160 MHz is the default**, which surprises
people (the `ogo run` help claimed 200 MHz until 2026-08-12 and was simply wrong).
flexcc falls back to 160 MHz -- mode `0x010007fb`, a 20 MHz crystal times eight --
whenever the program declares no `_clkfreq`/`_clkmode` pair, and it reads those two
by name from the program's own constants (`GetClkFreq` in the transpiled sources).
`--clock` computes the PLL divisors and emits that pair; `internal/octogo/clock.go`
holds the arithmetic, and its test pins the 160 MHz word against the backend's own
fallback so the encoding cannot drift from the compiler that consumes it. A program
asks what it was built for with `p2.ClockFreq()` (2026-09-28), the backend's
`_clockfreq` -- a FUNCTION and not a constant, the clock being an option of the
emitter's that the checker folding constants has not seen; measured on a P2-EDGE at
the default and at `--clock` 200, 180 and 100 MHz.

**loadp2's `-f` does NOT set the program's clock**, whatever the name suggests: a
flexcc program sets its own as it starts, and the same binary measures 160061416 Hz
with `-f 200000000` or with no `-f`. `-f` is for the loader's own timing.

**`Could not find a P2 on port` can mean the board, not the loader** (2026-09-17, first
session on the second dev machine). This P2-EDGE's flash holds TAQOZ Reloaded, which
boots ~218 ms after any reset that no loader handshake follows and talks at 921600 baud,
so garbage at other bauds after a reset is TAQOZ, not noise. The ROM answers the loader's
`Prop_Chk` for ~130 ms after a reset and the loader's first try lands at ~24 ms, so a
healthy board is found on the first try; the reset is the DTR deassert edge, at any pulse
width from 1 ms. When every load fails while `ogo loadp2 -xTERM -b 921600 -p /dev/ttyUSB0`
plus Ctrl-C still prints the TAQOZ banner, the chip is alive and the DTR-to-RESn path is
dead: it degraded over hours and only a board power cycle restored it (24/24 loads and a
green `make board` afterwards). The transpiled loader measured identical to a native
loadp2 and to a hand-written replica throughout -- do not start there.

**A load lost to "Error writing port" or a timeout was the loader's until
modernc.org/loadp2 v0.3.2** (2026-10-19): loading in a Go process, it took a write
the runtime's preemption signals cut short for a failure and a select they
interrupted for a timeout (obeam lost 8 loads of 10 on macOS). The board tests'
"transient serial flake" retries were 5 to 26 a `make board` before it and 2 in the
first run after; a retry that remains is not this until a load under signals says so
(the harness: SIGURG to every thread every 100 µs, the loader's CLAUDE.md record).

## Code generation

Four generated artifacts are checked in. Regenerate only when changing their
inputs, and never hand-edit the outputs.

1. **Grammar → parser.** `internal/octogo/parser.go` (marked `DO NOT EDIT`) is
   produced by [`modernc.org/egg/v2`](https://gitlab.com/cznic/egg) from
   `internal/octogo/octogo.ebnf`, which is in turn *extracted from the package
   doc comment of `specs.go`* (root). The grammar is authored as `//\t`-prefixed,
   ` .`-terminated EBNF lines inside that doc comment. **To change the language
   syntax, edit `specs.go`'s doc comment**, then:
   ```sh
   go install modernc.org/egg/v2@latest   # v2.0.1 and v1.4.1 emit the same parser; v1.2.3 does not
   make -C internal/octogo parser.go   # extract_grammar.go -> octogo.ebnf -> egg -> parser.go (+ sed cleanup)
   ```
   Note: the grammar is intentionally looser than the language — it accepts more
   than is legal, and the semantic checker narrows it down.

2. **Stringers.** `internal/octogo/stringer.go` (`stringer -type Kind,ScopeKind,gate`),
   regenerated by `make -C internal/octogo editor`.

3. **flexcc backend.** `internal/flexcc/ccgo_<goos>_<goarch>.go` (~12 MB, ~455k
   lines each) is the flexspin/flexcc C compiler transpiled to Go by
   `modernc.org/ccgo`. Five targets are committed — `ccgo_linux_amd64.go`,
   `ccgo_linux_arm64.go`, `ccgo_windows_amd64.go`, `ccgo_darwin_arm64.go` and
   `ccgo_darwin_amd64.go` — plus `ccgo.go` and `ccgo_g_*.go`, the shared decls
   `undup` (`modernc.org/undup`) folds out of them under shared build tags. The
   same-ABI LP64 linux amd64+arm64 pair now shares a lot (like loadp2's ~2x),
   while the LLP64 windows and the darwin transpiles share little cross-ABI. Do not
   hand-edit any of them. `internal/generator.go`
   (build-tagged `//go:build
   ignore`) drives both: it clones `totalspectrum/flexprop` (the wrapper pinned to
   tag **`v7.7.0`** via `flexpropRef`, and inside it the `spin2cpp` submodule — the
   compiler itself — checked out at **`spin2cppRef`**, a commit past the tag since
   2026-08-29, because a fix lands in spin2cpp weeks before a flexprop release
   carries it), applies `internal/mcpp_main.c.diff` (an adaptation to the
   transpile; a fix carried ahead of upstream goes in the same list --
   `optimize_ir.c.diff`, `functions.c.diff`, `outasm.c.diff` and `asm_peep.c.diff`
   today -- and goes
   with the pin that carries upstream's), transpiles, and rewrites the emitted
   `main` package into a reusable `flexcc`
   library (threading a `*CC` state struct through the C globals, via `main2lib`).
   The linux backend is transpiled natively (`ccgo -exec make`, `transpileLinux`);
   the windows backend is cross-compiled on a linux/amd64 host with MinGW
   (`transpileWindows`: a native `make` to produce the bison/xxd-generated C sources,
   then a direct `ccgo --goos windows --goarch amd64 --cpp x86_64-w64-mingw32-gcc`
   pass over the explicit flexcc source list). The two darwin backends are generated
   natively on a darwin host (`transpileDarwin`, same native-make-then-direct-ccgo
   shape as windows but with `--cpp clang`): darwin/arm64 directly, darwin/amd64 on
   an arm64 mac under Rosetta 2 (the amd64 go+ccgo toolchain via `arch -x86_64`; the
   generator uses the homebrew `gmake`/`gsed` since macOS ships BSD make/sed).
   transpileDarwin shadows `<mach-o/dyld.h>` with a one-symbol shim (its real form
   drags in `<mach/message.h>`, which `modernc.org/cc` cannot size) and passes
   `-D_FORTIFY_SOURCE=0` (macOS defaults it to 2, emitting `__builtin___*_chk`
   fortify calls ccgo cannot resolve). The linux run also emits two sibling
   artifacts that keep the in-repo compiler self-contained (the windows run reuses
   them, being target-independent): `internal/flexcc/p2include.tar.gz` — the installed
   flexprop P2 include/lib tree (headers, libc sources, `libc.a`) packed as a
   deterministic gzip'd tar, `go:embed`ed by `flexcc/p2include.go` and extracted at
   runtime so `flexcc.Main` needs no external flexprop install — and
   `internal/flexcc/LICENSE-flexprop` for attribution. Regeneration is `cd internal &&
   go generate` (or `go run generator.go`) on a linux host of the target
   architecture — linux/amd64 or linux/arm64, native either way (`ccgo -exec make`,
   no ccgo CLI needed); `cd internal && TARGET_GOOS=windows TARGET_GOARCH=amd64
   go run generator.go` (windows, needs `x86_64-w64-mingw32-gcc` and the `ccgo` CLI
   on PATH); or `cd internal && go run generator.go` on a darwin host for
   darwin/arm64 and `arch -x86_64 <amd64-go> run generator.go` (with an amd64 `ccgo`
   on PATH) for darwin/amd64 — heavy and network-dependent; to adopt a changed pin,
   `rm -rf internal/flexprop internal/flexprop_install` first so it is re-cloned. A
   clone the generator finds is used only at the pins with exactly its diffs applied
   (`checkClone`); any other is refused with that command.
   Generating a second target after a first (without resetting between) accumulates
   both into the fold; e.g. run darwin/amd64 after darwin/arm64 on the mac.
   The generator handles the `undup` fold itself so the steps can't be run out of
   order: it `undup.Expand`s the prior fold to full per-target files, regenerates this
   target, `gofmt -s`s so the shared decls are byte-canonical across targets, then
   `undup.Dedup`s to re-fold (`modernc.org/undup/lib`, pinned via go.mod's `tool
   modernc.org/undup` directive so `go mod tidy` keeps it despite the import living
   only in the `//go:build ignore` generator). No manual expand/gofmt/dedup needed.
   The windows backend also needs two hand-written companions:
   `internal/flexcc/supplement_windows_amd64.go` (the CRT/Win32 functions
   `modernc.org/libc` lacks or stubs for windows) and `freopen_notwindows.go` (the
   linux/other-unix counterpart, tagged `!windows && !darwin`); see the windows
   record of 2026-07-22 in `doc/REGEN-HISTORY.md`. Darwin has its own `internal/flexcc/supplement_darwin.go` (the libc
   functions — `stpcpy`, `wcrtomb`, `asctime`, `fseeko`/`ftello`, `powl`/`frexpl`,
   `freopen`, and the `ungetc`/`abort` todo-stub redirects — that libc lacks or
   stubs for both darwin arches).

   > **Backend regenerated on 2026-12-05 at the same pin, spin2cpp `b5993a84`, with a
   > third change in `internal/outasm.c.diff` and a third hunk in
   > `internal/functions.c.diff`** (inside flexprop `v7.7.0`; ccgo v4.36.1, libc
   > v1.77.1), for two silent faults of a small local struct the backend holds in
   > registers -- 16 bytes or fewer, its members four-byte values or arrays of them,
   > its address never taken (TypeGoesOnStack, the class's longOnly). A member is a
   > subregister of the struct's first register, and ApplyArrayIndex and OffsetMemory
   > folded its offset where only the constant index's path reads it: an array member
   > past the first long indexed by a variable was read and written at the first
   > register plus the index, `s.v[i]` of a `struct { int w; int v[3]; }` reading s.w
   > for s.v[0] (doc/reg-struct-array-index.c; dom133 found it, mgl32's quaternions on
   > the board; offered upstream as spin2cpp#527). And AddInitializers initializes such
   > a struct member by member and assigned an array member a single value whole --
   > the 0 of `{0}` with its braces elided, or the 0 a member past the list's end is
   > given -- which set its first element only: `var s T` of a `struct { A [3]int; N
   > int }` read s.A[1] and s.A[2] as the registers held them
   > (doc/reg-struct-zero-init.c; found measuring this regeneration, F3's row of a
   > struct declared without a value still wrong with the first fix alone). Both in
   > every release, and natively on upstream master 29125040; the emitter routes
   > around both (regHeldArrayField, 8af0d86; zeroInFull, 15ae156), and the
   > workarounds stay. Measured natively before adoption, the pin with the five
   > carried diffs against the same with the first fix, and that against the same with
   > both: spin2cpp's `make -k test_offline` gives the same result lines each time (572
   > passed, the 16 goldens the carried diffs change failing, the outputs they leave
   > byte-identical), and upstream's passes 590 of 590 on master with either fix; of
   > 1740 programs (the run cases, seeds 1-400, doc/, the domain programs, and dom133's
   > 15 rows by the dumpc before the emitter's workaround) the first fix builds 16
   > differently, the rows and the reproducer, and of 1752 (Z1's sweep of 12 added)
   > the second builds 9 differently, the sweep's 5 wrong on the board, two of the
   > rows and two run cases. On a P2-EDGE all 23 print the host's lines, and the
   > reproducers gcc's. Each builder's turn changed its own target only (the fold
   > expanded and hashed after each), and in each of the five expanded transpiles, the
   > string table's offsets masked, the one change is the 29 fixed lines. The five
   > scripts/flexcc lists are the native build's but for
   > doc/switch-case-span-overflow.c, which the linux transpiles' qsort never
   > finishes, doc/register-limit-crash.c, which crashes the backend in every build,
   > and dom93's C, which the native build crashes on at the old pin as at the new and
   > every transpile builds to the old backend's binary. p2-11's and obeam's
   > thirteen binaries are byte-identical, and so they were across the emitter's
   > workaround. Host suite and `make board` (1158 run cases, every TestOnBoard
   > test) green, and p2-11's 73 tests on the board.
   >
   > Every regeneration's record, this one included, is in `doc/REGEN-HISTORY.md`,
   > newest first; the next one goes there and replaces the entry above. What still
   > stands from those records: a regeneration is measured natively before it is
   > adopted (upstream's `make test_offline`; the run cases, fuzzer seeds and `doc/`
   > through `scripts/cccorpus.sh` against the old pin; every program that builds
   > differently run on a P2-EDGE), each builder's turn is checked to change its own
   > target only (the undup fold expanded and hashed after each), and the five
   > platforms' `scripts/flexcc` must build the corpus to a native build's cccorpus
   > list. Every emitter workaround stays until a regeneration measures its fault
   > gone -- most of them cost nothing and stay even then -- so the `doc/`
   > reproducers are re-run each time. Afterwards `rm -rf internal/flexprop
   > internal/flexprop_install`: git-ignored clones that otherwise break `go build
   > ./...` and `go test ./...`. The flexcc `--help` golden needs no refresh
   > (`versionLineRE`). The windows pass's `main2lib` fixups and the
   > `supplement_windows_amd64.go` redirects are explained in the 2026-07-22 record.
   > Base flexspin loses a return address at nine nested calls through functions
   > without a frame, the cog's hardware stack holding eight (flexprop#118): dom138
   > reached it through an interface's thunks, and the build gives a frame where the
   > listing shows a recursion or a chain past eight levels (internal/build/hwstack.go,
   > f1a047a; doc/frameless-calls-nine-deep.c). And
   > `mcpp_main.c.diff` removes mcpp's setjmp, so any preprocessor fatal error is
   > libc's "unsupported setjmp/longjmp usage" panic; libc v1.77.1's longjmp model
   > makes keeping the setjmp worth a try at a regeneration.

4. **C library names.** `internal/octogo/cnames.go` (marked `DO NOT EDIT`) lists
   every macro and every file-scope name the target's C library speaks for, and the
   host's, which the emitter renames when a program uses one (`cUnusable` for a
   macro and for a TYPE, in every position -- the target's compiler cannot parse a
   declarator named like a typedef in scope, where gcc lets a local shadow one, so
   a local `FILE` passed the host and failed the board; `cReserved` for the rest,
   at top level). The main
   package's symbols keep their source names in the C, so a program naming a
   function `read`, `close`, `clock` or `sleep`, a type `FILE` or a field `EOF`
   collided with the library: flexcc refuses some of these inside the library's own
   source (`posixio.c: redefining function or subroutine close`), only warns about
   others, takes the rest in silence, and a macro turns a field's declaration into
   `_Bool (-1);`. The hand-written lists covered what a program seemed likely to
   name until 2026-09-25. `TestCNames` derives the target's part from the embedded
   `p2include.tar.gz` -- the headers the emitter includes, read from `emit.go`, and
   every `libc/` and `libsys/` source, preprocessed with gcc under flexcc's
   predefined macros -- and fails when the tree names something the lists lack, so a
   backend regeneration that adds a library function fails the suite until this is
   rerun **with the new pin's spin2cpp checkout**, whose system modules (`sys/*.spin`,
   `_tx`, `bytefill`, ...) are compiled into every program and are in no include tree:
   ```sh
   go test ./internal/octogo -run TestCNames -args -cnames-update -cnames-spin2cpp <spin2cpp checkout>
   ```
   Names are only ever added, so an update on another host or without the checkout
   keeps what an earlier one found. `TestFileScopeNames` pins the scanner: static
   declarations are left out (a user function named like posixio.c's static
   `_txputc` builds), and an old-style definition's parameter declarations name
   nothing (`wcsncat(dst, src, n) wchar_t *dst; ...` put `dst` and `n` on the list
   until it knew them).

## Architecture

`main.go` is a thin CLI dispatcher (arg parsing via `modernc.org/opt`) that routes
subcommands to `internal/*` packages.

- **`internal/octogo`** — the compiler core. `Build()` in `build.go` orchestrates a
  concurrent, multi-phase pipeline over a package's `.ogo` files, coordinated by a
  `BuildContext` that resolves imports and detects import cycles (namespaces are
  implicit from directory name; there is no `package` keyword). The intended
  phase structure — parallel local-scope population, serial package-scope merge,
  serial top-level type/const evaluation (with a `gate` state machine for cycle
  detection), parallel body checking of hardware constraints, then a serial deep
  init-cycle pass — is documented in detail in the package doc comment of
  `octogo.go`, which also specifies the later Whole-Program-Optimization /
  monomorphization / devirtualization design.

  The **AST is a flat `[]int32` slice** (zero pointers, cache-local), not a tree
  of node structs. Traverse it with the `it(ast []int32) iter.Seq[Node]` iterator
  (Go 1.23+ range-over-func); each `Node` carries a `sym Symbol` for non-terminals
  or a `tok` for terminals. Tokens are named `TOK_<keyword>` or `TOK_<hex-of-rune>`
  (e.g. `TOK_003b` is `;`); readable aliases (`ARROW`, `SEMICOLON`, `IDENT`, …)
  are defined at the top of `scanner.go`. Key files: `scanner.go` (lexer with
  Go-style automatic semicolon insertion), `check.go` (semantic analysis, the
  largest file), `decl.go`/`type.go`/`value.go`/`const.go` (declarations, the type
  and value model), `format.go` (the `.ogo` pretty-printer behind `ogo fmt`) with
  `format_table.go` (its alignment: gofmt's tabwriter, emulated) and
  `format_doc.go` (a doc comment as go/printer's formatDocComment writes it).

- **`internal/format`** — thin `ogo fmt` subcommand wrapper: walks paths, runs
  files through `octogo.FormatFile` concurrently, handles `-l`/`-w`/`-exclude`.

- **`internal/smith`** (package `octosmith`) — the `ogo smith` fuzzer. It is an
  *oracle fuzzer*: it interprets the program as it generates it, so it knows the
  expected final state and emits a self-checking checksum assertion into the
  output. A compiled binary that fails the assertion implicates the compiler/backend
  with zero false positives. `gemini.go` drives type-directed generation over the
  LL(1) grammar; `vm.go`/`vmapi.go`/`env.go`/`types.go` are the generation-time VM
  (scope, memory, arithmetic). Design notes in `OctoSmith Fuzzer Architecture Document.md`.

- **`internal/flexcc`** — the C backend as a library. `flexcc.go`'s `Main()` runs
  the transpiled compiler in-process over a `libc.TLS`, capturing stdout/stderr
  into Go writers. Wired into `ogo build` through `internal/build`, which is how
  every board binary is produced; `all_test.go`'s `--help` golden exercises it
  standalone too.

Data flow: `.ogo` sources → scanner/parser (`internal/octogo`) → flat AST →
semantic checks → emitted C → `internal/flexcc` → P2 binary → `loadp2` →
board. That whole path runs today (`ogo build`, `ogo run`); WPO is the one stage
still design-only.

## Implementation status (where the TODOs are)

The current state, condensed. The full text it was condensed from, with what each
step found on the way, is `doc/LESSONS.md`'s "Implementation status, as CLAUDE.md
had it on 2026-10-13"; the sections named in capitals below are its journal's.

- `Build()` runs phases 1–3 fully, and phase 4 carries the full statement
  type-checker (`checkBlock` and everything under it). Phase 5 reports
  value-recursive (infinite-size) types; global initialization-order cycles are
  refused by the EMITTER's ordering pass (`internal/octogo/initorder.go`, since
  2026-09-04), which also gives Go's dependency ORDER through function and method
  bodies -- so neither is an open gap, they just live where names are resolved.
  The hardware-side refusals (escape across cogs, the ABI walls, frame lifetime)
  likewise live in emitter passes. WPO is design-only. C emission is **not** a
  stub -- `internal/octogo/emit.go` is the largest single piece of the compiler
  and is wired through `internal/build` to flexcc and loadp2.
- `TestOctoGoSpecs` (`internal/octogo/tests_test.go`) runs every `*.ogo` file in
  `internal/octogo/testdata` — there is no skip list (the historical one was
  retired as the checker caught up). Each file is annotated `// COMPILE` or
  `// ERROR <regexp>`; all currently pass, but the checker is still partial, so a
  green spec is not proof a whole feature is finished — the testdata covers only
  what has been wired up.
- `ogo test` runs a package's `*_test.ogo` tests **on the board** and nowhere else
  (a host mode was considered and rejected -- see `internal/build/test.go`): it
  builds them with a generated runner, loads the result and reads the verdict back
  over the serial line, the P2 returning no exit status. `-c` builds without
  running, which is what CI with no board can honestly do. Its flags are go test's:
  `-run` and `-bench` (selecting subtests and sub-benchmarks as go test's match.go
  does: splitTestPattern and TestFilter in `internal/octogo/testfilter.go`, the
  levels below the test matched on the board by a Pike machine the runner hands
  in), `-benchtime`, `-benchmem`, `-timeout`.
  The `testing` package is EMBEDDED SOURCE, not an intrinsic: `embeddedPkgs` in
  `internal/octogo/build.go` maps the import path to ordinary OctoGo, compiled and
  mangled like any other package. T has Log, Logf, Error, Errorf, Fatal, Fatalf,
  Skip, Skipf, FailNow, SkipNow, Name, Helper and Run; B the same messages, b.N's
  ramp, Loop, Run, ns/op computed in integers, MB/s and metrics. The formatting
  methods have no body and are written at each call (emitTestingCall, go test's
  "    file:line: " decoration), their arguments checked as printf's are; `run`, the
  package's other bodiless function, is written behind its own header
  (emitTestingIntrinsic), and FailNow and SkipNow longjmp to it, which saves and
  restores the cog's hardware return stack (testingHWStackC; see recover above). A
  subtest is named and numbered as go test names it (Go 1.27's unique, every rune
  strconv.IsPrint says does not print escaped). Output, names, counts and
  benchmark lines -- and since 2026-10-15 each result's time, `PASS` and the
  package's line by import path with the run's time (testTimeLine, TestTestTimes)
  -- are held byte for byte to go test -v's on the host
  (TestFilterMatchesGoTest, TestSubtestNamesMatchGoTest, TestD,
  TestBenchmarkFakeClock under the shim's OGO_FAKE_CLOCK) and on the board
  (TestOnBoardOgoTest, ...Filter, ...Bench, ...Names). Not yet: Cleanup,
  RunParallel, Elapsed, a deferred or started t.Log (refused), t.Log as a value and a
  *testing.T in an interface, `any` among them (refused: no function stands for Log,
  whose line is the caller's), the deferred calls FailNow skips, Helper's
  attribution of a line to the caller. A table-driven test
  or benchmark cannot capture its case in a literal (no closures); it goes through
  a package variable.
  The rules it left: **A library function a goroutine may call does not recurse**.
  **A runtime shared by every program of a kind is held to its old register
  count**: p2-11's tests build near the cog's limit and are the measure, and
  TestBuildTestingFrugal reads the listing. **What only some runs use is handed in
  by the code those runs generate** (`testing.SetFilter`, `testing.SetSubtests`):
  flexcc keeps every function whose address is taken anywhere, and every global
  such a function touches. **What a library adds for one kind of program is
  measured in a program of the other kind, by its binary.** **An oracle comparison
  is asked to fail before it is believed**, and **the oracle's source is read, not
  remembered** (`$(go env GOROOT)/src/testing/match.go`).
- **Interfaces are done and devirtualization is not.** A method call through an
  interface is an indirect call through a static vtable, always; the WPO pass that
  would make it direct where the concrete type is provable is design-only. Nothing
  is rejected for failing to prove one -- rejection is spent on lifetime. A case or
  an assertion naming an INTERFACE tests every type of the program that implements
  both (implementsIface), compared by C signature (methodHasSig). **A question the
  checker answers for an assignment is asked again wherever the emitter enumerates
  on its own.** An interface written out, `interface{ Unwrap() error }`, is a type
  named by its spelling (ifaceLitName; AN INTERFACE WRITTEN OUT IS A TYPE).
- **Method values bind their receiver at compile time**, which is why they cost
  nothing that other function values pay. Go's representation (a value pointing at a
  struct whose first word is the code pointer) was measured on hardware and declined:
  `doc/funcval-cost.c` has the numbers, the attribution and how to revisit it. Do not
  re-open that without re-reading it. The binding is an ADDRESS, so a receiver Go
  would SAVE is refused: a value receiver (Go copies it), a local (its address dies),
  and since 2026-09-23 a POINTER -- a pointer variable or an embedded pointer the
  method is promoted through (`methodValueSavesPtr`, checker and emitter): a pointer
  variable's bound the pointer's own address and printed garbage on the board, and an
  embedded one was read at each call rather than when the value was taken. A function
  literal calling the method is the spelling that reads the pointer at each call.
  A receiver reached from a package-level variable through fields of struct values
  and constant indexes into arrays, `dev.Reg.get`, `rs[2].get`, is bound the same
  way since 2026-10-16, its address being fixed (methodValueRecv; the checker's
  reportChainMethodValue and chainRecvUnfixed refuse, each by name, a pointer on
  the way, a slice element and a variable index, which Go reads when the value is
  taken).
- Composite literals cover positional and keyed structs (`P{1, 2}`, `P{x: 1}`),
  positional array/slice literals (`[3]int{1, 2, 3}`, `[]int{1, 2, 3}`), and
  indexed array/slice literals (`[]int{2: 5}`, `[5]int{0: 1, 4: 9}`, mixed
  `[]int{1, 4: 9}`) with constant indices -- expanded to positional C initializers
  (gaps zero-filled), a slice's length being the highest index plus one. A
  non-constant index is refused.
- Multi-package programs work, and **`ogo.mod` says where import paths are read
  from** (2026-08-20). A one-line `module example.com/proj` marks the root;
  `moduleContext` (`internal/build/module.go`) searches upward from the package
  being built for the nearest one and hands `octogo.BuildModule` the module path,
  the package's directory within the root, and `os.DirFS(<root>)`, and an import is
  written as Go writes it, prefix and all. It is deliberately **not** go.mod:
  searching for one would find *this repo's* go.mod from `_examples/` and adopt
  `modernc.org/ogo` as the root. **With no ogo.mod** the directory being BUILT is
  the root and paths are relative to it (`import "sensor"`), which is what every
  test, the fuzzer and every `_examples/` program does. A package's identity inside
  the compiler is its **module-relative directory**, not the path written to import
  it (module paths carry dots, which `cIdent` would hex-escape into C symbols), and
  `importGraph`/`importTasks` are keyed by it -- keyed by the written path, an import
  cycle **deadlocks** instead of being reported. Importing the main package is
  refused (`mainDir`). The whole program is emitted into **one C translation unit**
  in dependency order, top-level symbols mangled into their package's namespace.
  `import "p2"` is the one dotless, directory-less import, of the hardware
  intrinsics; `unsafe`, `testing`, `strings`, `bytes`, `math` and `errors` are
  likewise bare, module or not. There is no standard library beyond those.
- **The `errors` package** (2026-10-09, `errorsSrc` in build.go, the compiler's part
  in `internal/octogo/errorspkg.go`): Go's but for Join, held to Go by
  TestErrorsMatchesGo and TestOnBoardErrors. `New` has no body and is written at
  the call (errorsNewC) as the address of an errorString made where the call stands
  -- static in a package variable's initializer (the sentinel), two temporaries of
  the block in a function, which the lifetime rules treat as `&T{}`
  (errorsNewRef). `asTarget`, As's assignability test, is minted after the last body
  (mintErrorsAsTarget) and its summary seeded (seedErrorsAsTarget), which is what
  refuses `errors.As(localErr, &gp)`. Is and As walk iteratively, an explicit stack:
  written recursively, every goroutine calling errors.Is was refused for want of a
  stack bound.
- **Functions implemented in Spin2** (2026-09-30, `internal/octogo/spin2.go`) are
  OctoGo's .s files, asked for by p2-11's VGA console. A package may carry
  `.spin2` files; a function declared without a body binds to the PUB method of
  its name, whatever the case, of one of them (`bindSpin2`, `scanSpin2`), the
  parameter and result counts checked. The emitter declares one instance per
  object, `struct __using("<path from the build root>")` under `__FLEXC__` and an
  `#error` for the host (`emitSpin2Objects`), and a bound function forwards to the
  method (`emitSpin2Func`); what crosses is an integer of 32 bits or fewer, a bool
  or a pointer (`spin2Crosses`). The method is out of sight and taken to keep what
  it is handed (`seedSpin2Cross`) -- but under Go's `//go:noescape` (the user's
  call, 2026-10-16, the review's "contracts" item), which says it keeps nothing, so
  a local buffer may go to a checksum in PASM: the directive is read off the `func`
  token's separator (`noescapeOf`) and refused anywhere else in gc's words
  (`checkDirectives`, `testdata/noescape_directive.ogo`), and since 2026-11-10
  (dom111) whatever gc refuses of its other directives is refused as gc refuses
  it in the file's twin, misplaced, //go:build anywhere, //go:embed, //go:linkname
  without unsafe or naming nothing (`directives.go`, its model cmd/compile's noder,
  `testdata/go_directives*.ogo`, build/probes/sweeps/directives' 606 rows). `ogo build` and `ogo
  test` pass the build's root to the backend as `-I`. Tests: TestScanSpin2,
  TestSpin2Binding, TestSpin2Emit, TestSpin2Refusals (host), TestBuildSpin2 and
  TestTestSpin2 (the backend), TestOnBoardSpin2. A new way a value reaches the frame
  is a row of the lifetime matrices, and so is a new way to name a callee.
- **`unsafe.Pointer`** (2026-10-01, asked for by p2-11): `unsafe` is an embedded,
  intrinsic package (`unsafeSrc`) whose `Pointer` is the Kind
  `PredeclaredUnsafePointer` (`unsafePointerDecl`), mixing with nothing but itself
  and nil (`catUnsafePointer`), and `void*` in C (`cUnsafePtr`). Its conversions
  are checked (`checkUnsafeConversion`, `checkPtrConvOperand`); `uintptr(x)` of
  what reaches the frame is refused and a summary keeps whatever x reaches
  (`uintptrConvOperands`), a number going where no rule follows it, but where it is
  all of a comparison's operand, which makes a bool (dom87); a store through a
  conversion binds the converted pointer first (`bindPtrConv`). `Add` and `Slice`
  since 2026-10-08 (`checkUnsafeAddSlice`, `emitUnsafeAddSlice`). `Sizeof`,
  `Alignof` and `Offsetof` (`unsafelayout.go`) are constants computed from the
  TARGET's layout (`targetLayout`; the emitter's copy is `cLayout`): spin2cpp lays
  a struct out twice, and the passes part on a zero-sized member, which is declared
  over `uint8_t` where it would move (`zeroSizedDecl`). Each Sizeof of a type the
  emitter names adds `sizeof(T) == v` to `ogo_layout_check` under `__FLEXC__`, so
  a wrong model fails the build. A conversion to a pointer to a type written out,
  `(*[16]uint32)(unsafe.Pointer(a))`, works (`starLitCAt`, `sliceArrayPtrC`), so
  does one to a pointer of any other shape a parenthesised type has, `(**T)(p)`,
  `(*chan T)(p)`, `(*error)(p)` (`pointerTypeAST`, 2026-10-21) but `*struct{...}`
  and `*func(...)`, which do not parse in an expression, and so do a case and an
  assertion of a pointer to a predeclared, written-out or
  defined array type, `case *int:`, `case *[3]int:`. Not yet: a type DEFINED over
  unsafe.Pointer (an alias is taken), `String`, `StringData`, `SliceData`, printf
  verbs but `%v` and `%T`, and a parenthesised qualified conversion `(lib.T)(x)`.
- **Two test suites.** `TestEmitCRun` builds each program in the `emitRunCases`
  table with the host C compiler and runs it against a pthread shim
  (`testdata/hostp2`). `TestOnBoard` builds the *same* table with the real
  backend and runs it on a real P2, gated on `OGO_BOARD_PORT` (`make board`).
  The second exists because flexcc and gcc have been observed to disagree on
  semantics, not just warnings -- a host-green emit feature is not verified.
  `make board` builds checked; the table was first run on the board built
  `--unchecked` on 2026-10-04 (a scratchpad tool taking the board lock per case):
  all 754 cases that do not panic printed what they print checked.
- **A backend diagnostic fails the target-build tests, even when `ogo build`
  succeeds.** flexcc warns where it should refuse -- given a duplicate declaration
  in one block it says `Redefining x` and builds a binary holding the wrong value --
  so `boardBuild` treats any output from a *successful* build as a failure, which
  puts the check in `TestTargetBuild`: no board needed, in the default `go test
  ./...`. A clean build is silent. A diagnostic examined and found harmless goes in
  the case's `backendWarning` field with the reason; there are none. `ogo build`
  holds a USER's build to the same rule (backendFault in internal/build): a backend
  warning about the emitted C fails the build, the C kept for a report,
  `--allow-backend-warnings` the way round it; a warning about the program's own
  `.spin2` object passes, and so do those in `harmlessWarnings`. A refused build
  keeps its C too (backendRefusal), and "final output size ... exceeds maximum of
  524288" is the PROGRAM's size, not a fault of ogo's (hubOverflow). Every test
  building for the target also reads the listing for the backend's heap
  (`heapFree` in board_test.go; A STRUCT THE BACKEND DOES NOT RETURN IN REGISTERS IT
  RETURNS ON A HEAP), and for a function that takes stack it does not give back
  (`stackGivenBack`; doc/struct-argument-copy-frameless.c).
- `smith` (`internal/smith`, package `octosmith`; `ogo smith -seed N`) is an
  *oracle fuzzer*: it interprets the program as it generates it, so it knows the
  final state and emits a self-checking checksum, and a binary failing it
  implicates the compiler or the backend with no false positives. Every seed is
  reproducible. `TestOracle` compiles a fixed seed corpus to C and runs it on the
  host shim. **`TestGeneratorCoverage` guards the fuzzer's own blind spot**: a
  generator that produces less still passes the oracle, so **adding a construct to
  the generator means adding it to `generatedConstructs`**. Calls are counted --
  every generated function adds its weight to `octosmith_calls`, asserted before
  the checksum -- so **a new call site in the generator calls `noteCall`**, once for
  each time the program runs the call, and **a new call site by name counts
  `fn.Sites`**. A part added since 2026-10-06 draws from its own source (`aggRand`,
  `wideRand`, `convRand`, `mwRand`, `emRand`, `lbRand`, `pkRand`, `paRand`,
  `swRand`, `wrRand`; the
  aggregates mint no name from VarSeq either), so every other part of a seed's
  program stays what it was.
  Beyond plain statements it
  writes constants in every spelling (consts.go), static tables (tables.go), structs
  and arrays passed
  and returned by value (aggregates.go), values of several words where a call
  stands (multiword.go), embedded structs, promoted methods, variadic calls and
  string(b) views (embed.go), the strings, bytes and errors packages and a Builder,
  their answers Go's own (library.go, its imports drawn first, drawImports), a
  package of the program's own reached by qualified names (pkg.go, only with
  `ogo smith -o`/Files; TestOraclePackages), a 64-bit operation handed on before
  arguments of other types (pairs.go), switches of constant cases on every integer
  type (switches.go), what Go defines and C does not -- overflow, the most negative
  value over -1, shifts at and past the width -- in every target form (wrap.go; the
  VM's own arithmetic keeps to what C defines), names C has spoken for and names of the
  universe (`cNames`, `universeNames`), calls in headers, a function of several
  returns for the inliner's single-exit rewrite, and widened and cross-converted
  folds. **What was swept is swept FOR A GENERATOR**: a change to it makes every
  seed that draws the changed choice a new program. A generated program is built
  with the oracle test's gcc flags, not probe.sh's `-Wall -Werror`. On the board a
  sweep loads one seed at a time under the board lock and keeps the builds the
  backend warned about apart -- **a sweep that runs only what built silently misses
  a fault the backend warned about**. Seeds 1-10000 have been swept on a P2-EDGE
  with the generators of their day, the latest (9501-10000, f4399f4) with none
  failing; 9051 of the one before found the emitter reading the largest uint64 as
  -1. A seed that outgrows a cog can take ten minutes to say so.
- A shadowing local whose initializer reads the shadowed name, `var x = x + 5`, is
  captured into a fresh temporary before the C variable shadows it (`initRefsName`,
  `newTmp`), and a declaration changing the KIND of the name it shadows forgets the
  other kinds (`shadow`) and reads its value first (`declareCopy`). These are
  targeted captures, not the general scope-aware C-naming layer the emitter still
  lacks.

## Test conventions

Semantic-check tests are table-driven over `.ogo` files in
`internal/octogo/testdata`, annotated with directives read by `tests_test.go`:

- `// COMPILE` — the whole file must type-check with zero errors.
- `// ERROR <regexp>` — the *next* line must produce an error matching `<regexp>`.

`etc.go` in each package provides the `todo()`/`trc()` position-tagged debug
helpers (guarded with `//lint:ignore U1000`); prefer them for temporary tracing.

`DIFFERENCES.md` (2026-10-08) is read by `internal/octogo/differences_test.go`: each
"### " entry's program joins `emitRunCases` in an init, named "DIFFERENCES.md:
<title>", so it runs on the host, builds for the target and runs in `make board`;
`TestDifferencesGo` runs it under Go and holds the "Go prints" block to what Go
prints (a panic's trace dropped). `<!-- board-only: ... -->` keeps an entry off the
host (its stack has no check, `boardOnly`), `<!-- go-varies: ... -->` leaves
Go's output unchecked, and `<!-- hangs: ... -->` marks a program OctoGo never ends
(`hangs`): the host runs it for three seconds, built with the shim's
`OGO_UNBUFFERED`, and asks that it did not end. **A behaviour that differs from Go is an entry there**, not
only a paragraph of specs.go -- the page is what a Go programmer reads first.

## Probe harness (`scripts/`)

The method that finds most bugs is not the test suite but a PROBE: a program a
user would write, compared against real Go, with every accessor bumping a package
counter that is printed beside the values so a double or a late evaluation shows as
a number. The scripts are portable (paths from the repo root, tools built from the
tree being probed) and read from the top of each file. The Go tool the probes build is
`scripts/dumpc` (DIR in, the checked C of TestEmitCRun out, a refusal on stderr); it
reads an `ogo.mod` above the directory as `ogo build` does, so a MULTI-PACKAGE
program can be probed on the host -- without that the whole cross-package dimension
had no sweep, and the first one written found an elided literal filling another
package's unexported field (2026-09-20). It
was first committed as `./build/dumpc`, and `/build/` is git-ignored, so the harness
reached the second machine without it; it lives under `scripts/` for that reason:

- `scripts/probe.sh DIR [SED]` -- one program vs its Go twin (GOARCH=386, so int is
  32 bits) on the host, with TestEmitCRun's exact gcc flags. Verdicts MATCH, DIFFER,
  REFUSED, GCC FAIL. SED rewrites the twin only, for `var out chan T` (Go needs make).
- `scripts/stmtprobe.sh DIR HEAD TAIL < statements` -- a position sweep, one program
  per statement line; a shape gcc refuses is also built for the target, since flexcc
  accepting what gcc refuses is the silent kind.
- `scripts/dumpcorpus.sh OUT [SEEDS]` + `scripts/corpusdiff.sh BEFORE AFTER` -- the C
  of every run case and fuzzer seed before and after an emitter change, compared by
  content with temporaries renumbered. A change for one shape must touch only that
  shape's programs.
- `scripts/board.sh DIR OUT` -- build with the tree's compiler, load, capture the
  serial output. A board match is the verdict; a host match is a candidate.
- `scripts/cboard.sh FILE.c` -- compile one C file with the in-process flexcc and run
  it on the board: how a reproducer in `doc/` is measured, and re-measured after a
  backend regeneration.
- `scripts/rejects.sh [-v] PARENT...` -- the sweep of programs Go REJECTS (see "A
  PROGRAM GO REJECTS IS A ROW" in `doc/LESSONS.md`): every PARENT/NAME/main.ogo
  through `go build` and through the tree's compiler, a row wherever the two
  disagree, and the exit status 1 when the compiler FAULTED on any. `DUMPC=` takes an older commit's dumpc,
  which is how a sweep's finds are counted after its fixes are in.
- `scripts/capped.sh [-t SECS] [-m KB] CMD...` -- a memory cap and a SIGKILL timeout
  around one command. probe.sh, stmtprobe.sh, rejects.sh and dumpcorpus.sh run the
  compiler through it; an ad-hoc loop over probe programs must too. dumpcorpus.sh did
  not until 2026-09-22 -- sixteen uncapped compiles at a time, and a crashed one
  deleted like a refused one -- and was the command running when the machine was
  next exhausted; rerun capped afterwards it measured small (~20 MB a seed, 880 MB
  for a fresh compile of the test binary) and found no fault, so the cause was never
  shown to be it. A seed that FAULTS leaves smithNNNN.fault now.
- `scripts/fmtcmp.sh [-v N] FILE.ogo...` -- each source through gofmt (a package
  clause prepended) and through the tree's `ogo fmt`, naming the files the two lay
  out differently. NOT `ogo fmt -l`, which lists nothing for a program already in
  `ogo fmt`'s layout however far that is from gofmt's.
- `scripts/flexcc` + `scripts/cccorpus.sh [-I INC] [-k KEEP] FLEXCC OUT DIR...` --
  the tree's in-process backend as a command, and every C file of some directories
  compiled by ONE flexcc into sorted `NAME RC SHA` lines; `LC_ALL=C join` two lists
  and the lines that disagree are the programs two backends build differently. How
  a backend regeneration is measured (2026-09-21): FAITHFUL to a native build of its
  spin2cpp commit (`-I` that checkout's include/), against the backend it replaces
  (which programs to run on the board), and across the five platforms, with
  scripts/flexcc built under GOOS/GOARCH -- over doc/ and a dumpcorpus.sh dump, about
  1670 programs in four minutes.

## Lessons (the index of `doc/LESSONS.md`)

`doc/LESSONS.md` is the journal behind the rules: what each probe, sweep, mutation
batch, domain program and review found, and how. Below are the rules it left, each
word for word as it stands there in bold, so `grep -n '<its first words>'
doc/LESSONS.md` finds the story. A rule in capitals is the title of a journal
section. A new finding goes there; the rule it leaves goes here too.

**Finding faults**

- **A DOMAIN PROGRAM IS A PROBE**: **write a program a user would write, and when it
  hits something, sweep the row it belongs to.** **A domain program written as Go is
  written finds what one written for this compiler does not**. **A domain program
  is run on the board even when the host matched**. **A run cut short on the board
  is run again past its time before it is called slow: a program that stops
  printing where Go and the host finish in a fraction of a second has died**
  (dom78). **A domain program's time on the board is every mutant's: it is
  measured before the mutants are drawn** (dom99). **A domain program's build
  time is every mutant's prebuild: one build is timed before the slot is asked
  for.** (dom133, its prebuild six hours).
  **A build's time is asked of its first compile: one register past the cog's
  480, and the build fell back to plainer C, 206 s where 73 s once the first
  fitted.** (dom136, its first compile). **A build's first compile is asked
  of the Hub RAM as well as of the cog's registers: the C marked for inlining
  was 533,832 bytes, past the 524,288, every compile round compiled twice
  more, and the build took 375 s where 103 s once it fitted.** (dom142, its
  first compile). **A build slower than its --no-inline build is asked
  which function's inlined copy outgrows the cog: the build names none,
  and a trace of compileMarked named the cell's own cellCabinTU, 157
  registers with its calls inlined, 228 s a build where 90 s once it was
  split.** (dom151, the cell). **A stack margin a build reports is asked
  of the deepest recursion the program's tests make: json fitted with
  2,408 bytes to spare, and TestMaxRecursion's 100 levels of about 300
  bytes stopped at their check on the board.** (dom163, T1). **A twin at
  GOARCH=386 wraps where the port does: the cell's products passed 2^31
  in both, and the probe matched on readings no showcase would show.**
  (dom164, the cell). **A domain
  program's twin is run as run.py runs it, at GOMAXPROCS=1, before the
  mutants are drawn: a race
  of the program's own shows there first** (dom107). **A domain program's twin
  is run under Go's race detector before the mutants are drawn: a race no
  output shows is the first question a mutant's DIFF asks** (dom108). **An arena
  two cogs allocate from grows a slice in place by how their allocations
  interleave: its peak is the scheduler's, and no output.** (dom113). **A
  release of an arena asks what outlives it of what the walk made: a time
  holds a pointer to its Location, which Go's collector keeps alive.**
  (dom131, the cell).
  **A rewind of an arena asks what the pass keeps past its mark: TestTree's
  tile map kept its tiles' data above what ReadTileData read, and the rewind
  freed 389 of 1,778 hashes until the map and its data had their room before
  the loop.** (dom147, tools/testedits.py).
  **A tool that rewrites a loop it finds by the head's text names every head
  it does not read: passmarks.py's pattern ended at the brace, a comment after
  the brace hid four scaled loops, and each pass would have kept what it
  made.** (dom157, tools/passmarks.py). **A program scaled for the board's
  time is sized again: the scaled tests drew other random numbers, and
  s2cover's cellIDs, sized at the unscaled draws' highs, ran out on both
  sides.** (dom157, tools/measure.sh). **A test's pristine run is asked what
  it fetches before it runs: x/text's tests open the UCD through internal/gen,
  which downloads whatever a local mirror lacks, and three files no grant had
  named came from unicode.org.** (dom158, the slot's fetch). **A tool that
  reads a pass's declarations reads every declaration form: passmarks.py took
  the names of a `var ( ... )` group in TestBidiCharacters' loop for stores to
  what outlives the pass, kept every pass's allocations, and the twin ran out
  of its strings arena.** (dom158, tools/passmarks.py).
  **A port that walks storage by unsafe.Sizeof walks it by the target's
  layout: the host's 64-bit C lays a struct out otherwise, and go-toml's
  Node.Next stepped into nothing on the host.** (dom160,
  tools/adapt/portable.py).
  **An arena's high mark is an output: a call made twice that hands back the
  same value prints nothing else wrong, and the mark stood 960 bytes over
  Go's.** (dom136, blockVecs). **A pool's high mark is an output where the
  tests ask only that a call fails: x/mod's tests passed on the host, and
  the pool of InvalidPathError stood at 120 where Go's made 200, 80 errors a
  deferred call wraps handed back unwrapped.** (dom147, F1). **A
  runner's list is counted against the tests it is listed from: a pattern blind
  to gofmt's alignment of one-line functions left three unrun, in the twin as in
  the program.** (dom121, testlist.py). **A runner's list is read off the Go
  file's own Test functions: port.py names a helper testArgon2d
  argon2TestArgon2d, which a pattern takes for a test.** (dom122, testlist.py).
  **An error of a comparable value type is interned in its pool: an interface
  holds a pointer here, and == of two such errors compares as Go's only where
  each value has one address.** (dom122, tables.py). **A table of calls costs
  its temporaries where it is built: a package's initializers are one C
  function, and the backend lays every temporary of every table into its one
  frame, which main's stack pays.** (dom123, C1). **A package's literals
  holding a function value or a pointer are code in its initializer, not
  data: mimetype's tree of 205 nodes was 76,636 bytes of ogo_pkg_init, and
  built by one loop from static tables of strings, indexes and function
  values it was 234 lines of C where 1,094 had been.** (dom163,
  tools/adapt/treetab.py). **A fix's sweep is run after the fix as well as
  before it: the rows the fix leaves are the next
  find.** **A sweep's control that does not build is no control: a variable
  -Werror refuses as unused hid six of F2's silent rows as GCC FAIL.** **A
  run case written for a regression is built by the commit that had it:
  the amend's array was a [3]int, 12 bytes, under the size the first fix
  asked, and passed by it.** (dom152's gates). **A run case's want is
  copied from the twin's output: written by hand from Go's builtin
  println, the L2 case's float read +1.200000e+001 where the twin printed
  12.** (dom164, the L2 case). **A fix's rows are asked
  without the shape they fix: the controls without the conversion built
  two programs Go rejects on master, the conversion no part of either.**
  (dom153, found/l2-chan-conv). **A
  pass over every program the probes left behind asks what the corpus does
  not: a domain program's parts are a package of several files, and the
  checker read one file's declaration by another's tokens.** (dom124). **A
  transpiler's output is a probe of the shapes no person writes: ccgo writes a
  label on ";" at every label, an alias for every C typedef and a fallthrough
  through a default written mid-list, and each was a fault here that no round
  had met.** (mquickjs through ccgo, build/probes/mquickjs). **A listed gap a
  fix closes is a shape that newly compiles: N2's closed dom106's and dom110's
  rows unasked, and asked where it keeps a view, a literal's kept a local
  array's past the frame in every release.** **A split of a change into commits
  is built commit by commit: two alignments of one diff put a row's closing
  brace in two parts.** (dom125, F5 and the split). **A split of one diff into
  commits places each hunk where the base has it: git apply looks for a hunk
  from its new start, and a subset's new starts are not the whole diff's.**
  (rc.6's measurement, gaps6/fix/tools/split.py).
  **A false refusal is asked of the last release before it is called old: P3 was
  refused by master and built by rc.5, a regression of the fix of the silent
  fault beside it, and its row by rc.5's compiler showed both.** (dom135,
  bisect-p3.sh).
  **A loud fault's path through the emitter is read for what else it writes:
  tracing L2's chain asked what a nil source sets, and it set nothing.**
  (dom139, found/f1-widen-nil).
  **A loud fault the host's compiler refuses is swept where the same
  rendering compiles: `err == nil` written `err == 0` failed gcc, and the
  condition read by an outer variable's type was a wrong answer wherever C
  converted the types instead of refusing them.** (dom148,
  found/f1-for-header-names).
  **C the host's compiler refuses is built for the target before its row is
  called loud: gcc refused a struct holding an incomplete R, and the
  target's compiler built it, what follows laid out as if R had no
  bytes.** (dom156, found/l1-defined-struct-slice/cycle).
  A sweep's
  accessors record ORDER, `calls = calls*10 + k`, not a count ("Process rules
  learned the hard way").
- **A MUTATED PROGRAM IS A PROBE OF THE FRONT END**; **A MUTATION WITH GO AS THE
  ORACLE IS A PROBE OF THE CHECKER**; **A MUTANT GO ACCEPTS IS A PROBE OF THE
  EMITTER** -- **A mutant that compiles is run**; **A MUTANT IS RUN ON THE BOARD, AND
  SO IS EVERY CHANGE TO A CHECK**. **A mutator that keeps programs valid is the
  emitter's probe; one that breaks them is the checker's**. **A program's own
  mutations are the run cases' mutations for the shapes it brings**. **A batch's
  REJ/REJ list is a net too**. **A REJ/REJ whose refusals miss Go's line is
  asked of that line alone: m0285's checker errors came first, and the
  emitter's bound check, which refuses every row in Go's words, was never
  reached.** (dom154, found/f1-const-slice-bound). **When a mutant is taken, probe its line alone before
  writing a rule: what is missing may be the variable's type.** **A harness's
  header is checked against what it runs** (run.py's twins, amd64 for 386).
  **A harness's filter of the loader's lines is asked of what the program
  prints: "( " began the banner's line and an example's.** (dom128,
  mutate/board.sh). **A comparison a harness makes by the text of two lines is
  asked what the twin rewrites: printf is fmt.Printf there, and Go's line read
  as another.** (dom129, rejwhy.sh). **A mutant's DIFF where one cog panics
  while another prints is asked of Go's own twin at GOMAXPROCS above 1: where
  Go's output varies too, the order is the scheduler's.** (dom130).
  **A race Go's scheduler always wins one way is asked with the winner slowed:
  m0271's twin gave the DAC's report first in 40 runs, and with the DAC's
  metering as slow as the board's printed the board's lines.** (dom143,
  round/race/m0271).
  **A race slowed both ways is asked of the interleavings between: main's
  write and the controllers' read, each whole in its order, printed two
  outputs more, and the board's was the header written before the read and
  the rest after.** (dom146, round/m0249).
  **A race slowed to the board's output is slowed where the board's output
  first parts from Go's: slowed on every pass, m0024's twin tore the first
  odd board's frame and ran out of its arena at board 1, and slowed for
  board 5's inspection and board 6's render alone it printed the board's
  131 lines byte for byte.** (dom159, round/slow024).
  **A panic past a capacity is asked of every fixed capacity the port
  holds, not only the arenas it sizes: m0318's append stood at 16 times
  every arena and pool, and was fmt.Printf's 512-byte buffer on its
  frame.** (dom160, chk318).
  **A depth read off Go's trace counts the frames it elides: m0057's
  showed 46 levels of a recursion and "...356 frames elided...", 224
  levels in all, and read at the 46 shown, the board's overflow looked
  like a check firing with more than half main's stack free.** (dom145,
  round/m0057).
  **A mutant's hang is compared up to where it hangs: the host built unbuffered
  printed Go's 190 lines before the deadlock, which the shim's buffer had lost
  at the timeout.** (dom137, m0083). **A verdict a harness gives two
  timeouts is asked what it compared: run.py kept the word TIMEOUT of each
  side, two hangs matched whatever either printed, and the board skipped
  them; 65 of dom152's, and 19 of four rounds before it, were compared by
  nothing.** (dom152, mutate/run.py). **A verdict a harness gives two
  files asks first that both exist: cmp of two binaries no build had left
  printed DIFFER for dom148's and dom165's boards, refused alike for want
  of --gostack.** (dom165, tools/round/gate165.sh). **A capture a stop cuts is compared
  by its raw bytes: grep ends the cut line with a newline, and nine hangs
  read as a difference in their last line, each a prefix of Go's.** (the
  old hangs, mutate/hangcmp.py). **A harness reading a child's status asks
  what its language reports for a signal: Python's subprocess gives -9 where
  bash gives 137, and a hang on both sides read as a DIFF.** (dom154,
  tools/round/run154.py). **A gate's status is the test's, not its
  report's: a step that printed exit=1 and ended with an echo committed two
  trees a spec failed in.** (dom156, tools/round/split156.sh). **A
  script a stage runs is never edited while it runs: bash reads it as it
  goes, and a stage inserted into gate164.sh while domains ran ended it
  in a syntax error at line 188.** (dom164, tools/round/gate164.sh).
  **A harness's cap is asked of the program's size: run.py gave the twin's
  go build 120 s, and four twins of 600 KB built at once made 13 Go
  rejections no Go made.** (dom150, tools/round/run150b.py). **A
  probe script runs bare as all.sh runs it: every argument has a default, and
  nothing it writes lands where it is run** (dom87). **A board check that stops at
  a panic reads what came before it, or the board pins none of it.** **A harness
  that stops at a panic reads the panic's line to its end: the message is the
  program's output too** (dom98, mutate/panicmsg.py). **A mutant built to the
  original's binary is asked why: a change the compiler drops is in the bytes
  before it is in any output** (dom101, mutate/prebuild.sh). **A board run that
  ends in the flash's banner asks the binary what can reset the chip: a fault
  of the program's shows as a hang, garbage or a panic's line, and m0225's
  listing held no HUBSET but the clock's, so the reset came from outside it,
  the DTR line or the board's power.** (dom156, m0225). **A crash a mutant
  finds is asked for the program a user writes that reaches it: a loop that never
  runs is a switch that is off.** (dom102, doc/dead-block-store-crash.c).
  **A value Go leaves to the implementation is asked of gc's other ports before
  its DIFF is called a fault: an int of a NaN is -2147483648 on 386 and 0 on
  arm64.** (dom109). **A DIFF where gc's ports differ too is asked again with
  the implementation's choice taken away: the board differed from both ports,
  and only the conversions made defined, ports and board agreeing, showed
  nothing else was wrong.** (dom133, tools/round/guard.py). **A difference a
  mutant shows is stated in DIFFERENCES.md before it is called by design: the
  prints of two cogs mixing was noise to the rounds of October, and no page
  said so.** (dom110). **A difference stated for one part of a value is asked
  of the whole: the entry said a float32 NaN's sign was the C compiler's, and
  the board's NaN was 0x7ff00000, bits no port of gc makes.** (dom143,
  found/p-nan-bits). **A mutator's comment is
  the language's: a library translated from C writes /* */, and an apostrophe
  in one hid 943 lines of its code from every mutant while 49 of 400 changed
  nothing but a comment.** (dom132, mutate/mutate.py).
- **A PROGRAM GO REJECTS IS A ROW** (`scripts/rejects.sh`): **What `ogo build` does
  with such a program is the measure** -- **And measure with a struct of MORE THAN
  ONE WORD, and RUN the binary**. **A check written for one of gc's directives
  asks what gc asks of all of them: //go:noescape's place was refused in gc's
  words, and a stray //go:linkname built.** **A sweep of programs Go refuses keeps
  its rows under testdata: go test ./... builds every package the module's tree
  holds.** (dom111, sweeps/directives). **A character gc's scanner refuses
  wherever it stands is asked inside every token that holds text: a byte
  order mark in a string, a rune literal or a comment was text to the
  grammar, and built.** (dom114, sweeps/bom). **A shape a fix makes valid is
  asked of every tool that reads the source, and capped: the formatter
  looped for ever on the BOM the scanner let stand.** (dom114). **A row of
  programs Go refuses is read for Go's reason: a generator's slip made a syntax
  error both refuse, and it counted as agreement until it was read.** (dom125,
  sweeps/typed-heads). **A reject a sweep's compiler takes is asked of both C
  compilers before it is called silent: dumpc wrote C for 181 of L2's rows, and
  neither compiler built one.** (dom143, rej/builds.sh).
- **A PROGRAM OF SIZE ASKS WHAT NO SWEEP ASKS**: **a build's TIME is a verdict**;
  **a line's length is a limit of the backend**. **A limit of the C the backend
  reads is asked of a program of size: mcpp warns at its first line past C90's
  32,767, and every program whose C ran past was refused as a fault of
  ogo's.** (dom146, dropLineLimit; found/l1-c-lines)
- **A refusal for what a construct costs asks what Go's compiler pays for it where
  it stands: an allocation Go does not make is not one** (`switch string(word)`).
  **What Go's compiler copies is asked of it, `-gcflags=-m`, not remembered**
  (`range []byte(s)`). **What Go zeroes in place is zeroed in place: a temporary
  of the zero value costs its size where Go pays nothing** (dom98).
  **A harness's rewrite is asked what Go's compiler pays where it rewrites:
  string(b) compared copies nothing in gc, and boxargs' copy of each took 40 KB
  of the Hub RAM a port had no room for.** (dom137, build/probes/tools/boxargs).
- **A REVIEW IS A PROBE FROM OUTSIDE THE SWEEPS**. **A review's claim about the
  compiler is probed before it is answered: a note it read may be months behind the
  code.** **A note calling a row "by design" is checked against specs.go before it
  is believed.** **A limitation listed for users is checked against the compiler
  like any other note**. **A gap listed for users is measured before a release
  lists it: a refusal keyed on one declaration form is a hole in the others.**
  **Only a refusal is a gap: a program that builds and does otherwise than Go is
  a fault, whatever list it was put on** (rc.4's recheck). **A limit kept for its cost is measured at its cost: the
  table "this target has no room for" was 1750 bytes.** **A spelling a record gives as the one that builds
  is a row of the rule it builds past: `(*em).err` was the hole beside `em.err`'s
  refusal, not the way round it.** **A gap a commit is recorded as closing is
  measured closed: the commit that closed dom110's row was written down as
  closing dom106's.** **A silent fault a release's validation finds counts as a
  round's does: the count goes back to 0, and the candidate is tagged on the
  fix.** (rc.5's measurement, build/probes/tools/release/gaps5). **A rule a
  note says stands where another tool reports is swept against that tool: vet
  reports a statement after a break or a continue, which is no terminating
  statement, and the refusal said to stand "exactly where go vet reports it"
  let both build.** (dom142, found/p-unreachable-vet).
- **The target's build of every program the probes left behind is a probe of its
  own**; **A probe's program is a target-build test too, and the warnings are
  read.** **A form the host's compiler refuses is a form nothing tests, and is run
  on the board by hand.** **What the target's runtime does, the host's compiler is
  told: a panic it took for a call that returns made every function of a result
  ending in one a form nothing tested** (dom76). **The fuzzer's board sweep finds
  what the host oracle cannot: a spelling only the target's typing rule reads
  wrong.** **The host's C is no model of the memory a uintptr takes: a program
  reading storage as uintptrs is asked on the board** (dom87). **A spelling a
  compiler checks at the end of an initializer is asked of everything written
  inside its braces: a call's argument in a compound literal is inside them**
  (dom90). **A value written inside a literal's braces is spelled as a
  call's argument where it is one: a literal's values are written bare,
  and a constant divisor of ogo_div_int64_t inside one went in one word
  where the helper takes two.** (dom164, wideArgLit;
  found/l1-div-in-literal). **An expression the emitter writes as Go wrote it is asked what the
  host's warnings make of it: isNaN's `x != x`, stenciled for an integer, is always
  false to gcc, and under -Werror no build** (dom103). **Text the emitter writes
  in several lines is indented line by line at the depth it lands at: the host's
  compiler reads the columns, and an if they mislead is no build under -Werror**
  (dom106). **A run case's values fill its type's width: 107 printed by %d read
  right on the host and wrong on the board, and 7000000049 would have failed
  both.** (dom121). **An operand Go does not evaluate is still a use: a
  variable only unsafe.Sizeof asks of is one the host's C reads nowhere, the
  row of dom104's array ranged for its indices alone and rc.4's field read only
  by %T.** (dom129, listed).
- **When a new refusal fails an old test, ask Go about the test's program before
  doubting the refusal.** **A false refusal fixed in the checker is a program the
  emitter is handed next**. **A new summary rule is run over every program the
  probes left behind, not only the corpus.** **an ERROR line in a COMPILE file is an
  expectation nobody checks**.
- **A probe that makes the backend lay out a gigabyte of data costs the machine**.
- **A VALUE OF SEVERAL WORDS IS A ROW OF EVERY POSITION, ON THE BOARD**: **A sweep of
  a value's shapes is run on the board before it is called clean: the host's
  compiler evaluates in another order what C leaves to it, and reads right what the
  target's reads wrong.**
- Open items: "Known open items, all loud refusals or design walls" and "Latent
  ones" (measured, not faults today).

**Rows: what a rule is asked of**

- **A DEFINED TYPE OVER U IS A ROW**: **A name a resolution keeps for one question
  is asked by every question of the type: the element's name was kept for its
  methods and not for its slices** (dom73). **A question whether a field is an
  array asks its type as well as its extents: an embedded defined array carries
  them in its typedef's name** (dom78, fieldDim). **A walk that reads a type's
  levels off its brackets asks what each name it stops at stands for: a defined
  slice type is a slice level** (dom91). **A struct's questions are asked of a
  type defined over it: `type D T` embeds what T embeds, and what its embedded
  fields promote was asked of nothing.** (dom121, definedStruct;
  sweeps/defined-promoted). **A member asked of a literal is asked as a
  selector finds it: what its embedded fields promote, an interface's methods
  among them, was no member of `T{B{7}}`, and five sites asked the type's
  own.** (dom134, litMethod; sweeps/lit-promoted).
  **An element asked of a variable with no type written is read off the type's
  definition: a range over a defined slice of pointers declared a value of the
  element's name, and no pointer.** (dom135, elemIsPointer;
  sweeps/range-defined-elem).
  **A PACKAGE BOUNDARY IS A
  ROW**: **A
  boundary sweep crosses two packages and three**; **Every row swept in one package
  is swept across the boundary too, with the qualified spelling in every
  position**; **A row swept in one package is swept with the qualified spelling**.
  **A rule asked of a chain's first steps is asked of every step: the export
  rule was asked one field past another package's name, and every longer chain
  read and wrote another package's unexported fields.** (dom143,
  checkQualifiedChainExport; found/l1-header-call-target/rej2)
- **A C NAME IS A ROW**: **A list read off what the headers declare misses what
  the compiler itself takes: a name C leaves to the implementation is asked by its
  form** (dom95). **NIL IS A ROW**: **A cursor that carries a type by its
  element is asked for the type where a value of it is written whole: nil is the
  header's zero** (dom89). **What a library function hands back is asked as Go's
  is asked, `== nil` among the questions: an empty slice is no token to a Scanner,
  and nil is** (dom91).
  **A spelling the emitter asks for by its token is asked through parentheses
  too: nil in parentheses was no nil, and `return (nil)` of a slice wrote an
  integer for a header, which the target's compiler takes.** (dom135,
  unparenExpr; sweeps/paren-nil). **nil is written as the zero of the type it
  meets, asked by the type's underlying type: a defined slice type declared nil
  was `L r = 0;`, a pointer's nil, which no C compiler builds.** (dom135,
  sweeps/nil-decl). **A store writes every word of the value it stores: the
  rebind of one interface as another set the table only where the source
  held a type, and a target already holding one kept it beside a nil data
  word.** (dom139, found/f1-widen-nil).
  **A VARIADIC CALL IS A ROW**: **A variadic call is a
  call: its fixed arguments are asked every question a call's are, and evaluated
  before what it packs** (dom88). **A FUNCTION VALUE'S CALL IS A ROW**: **A check
  a call through a value is given is asked of every path that writes one: the
  statement path of a call of no result wrote its callee bare, and a nil element
  called address zero.** (dom115, sweeps/nilfv).
  **A method call is one call: a call of what a method's call hands back is a
  function value's call, and the method's result count was read for it.**
  (dom135, exprMethodCall; sweeps/method-fv-call).
  **AN ARRAY
  RESULT IS A ROW**: **A result with no variable is the zero of its type where a
  return hands it back: 0 is a scalar's zero, and an array copied from it read
  the Hub RAM's first bytes.** (dom113, sweeps/blankret). **PRINTING A VALUE IS
  A ROW**: **A value no walk types is
  printed as an int: println's default is the silent side of what printf
  refuses** (dom98). **A head a walk types is asked what a call on it returns: a
  conversion to a pointer type typed its fields and not its methods' results,
  and println wrote a uint64 by %d.** (dom121, ptrConvCType;
  sweeps/ptrconv-type). **A question asked of a value's C type is asked of an
  array by its defined type: an array has no C value type, and the String() of
  a uuid.UUID, a [16]byte, was never asked.** (dom123, printArrayShape's name;
  sweeps/array-stringer). **A spelling the diagnostics give a type is no
  spelling %T prints: Go's reflect writes `interface {}`, a method's package
  and its types' names, and an interface written out was left to the
  diagnostics'.** (dom124, typeNameForT; sweeps/iface-typename). **A CALL'S RESULTS FORWARDED WHOLE ARE A ROW**. **A
  question asked of a value where it goes is asked of each result a call
  forwards whole: a Kind was asked, and []byte went for []int, and a typed var
  declaration from a call was asked nothing at all.** **A check added beside
  older ones asks after them: asked first, its plain words took the place of
  theirs.** (dom121, resultAssignable; sweeps/fwd-types). **A DEFERRED OR
  STARTED CALL IS A ROW**: **a new callee shape
  is swept under plain, `defer` and `go`, with a store into the callee after the
  statement**. **An argument's shape is swept under plain, `defer` and `go` as a
  callee's is: nil at a slice was its parameter's zero in a plain call, 0 in a
  goroutine's slot, and no type at all to a deferred call's capture.** (dom141,
  found/l1-nil-arg).
- **WHAT HAS NO KIND IS ASKED NOTHING**: **when a rule is written against a Kind, ask
  what it says of each category that has none**. **FIFTEEN RULES ACROSS THE
  CATEGORIES**: **A new rule refusing on a category asks it of each way the checker
  misreads one: a pointer to a pointer, an address, the element of a slice
  expression.** **Go's exceptions are part of a category rule**.
- **A CASE WAS A POSITION NOTHING WALKED**: **when a rule is written, ask which
  positions its walk never reaches**. **A TARGET IS A POSITION**: **a new store rule
  is asked at every site its siblings are**; **A rule asked at some store sites is a
  row of the others**. **A question asked of a target in one form of assignment is
  asked in every form: a star's name was asked of one value and of a list of them,
  and of a call's several results by nothing.** (dom112, checkResultTargetBase).
- **A RECEIVE HAD NO TYPE**: **A value with no type is a row across the targets**.
  **A value of no name is asked what it is in every shape it comes in -- a receive
  is one of them**. **A variable is a row of every declaration form**. **A value
  nothing typed hides every misreading of it**.
- **TWO DEFINED TYPES OVER ONE KIND ARE TWO TYPES**: **when a rule is gated on what
  the checker records, sweep the SHAPES that produce a value of the type -- a
  conversion, each operator, parentheses -- as well as the positions the value goes
  into**; **The value-producing shapes of a type are a list to walk whole**; **a
  builtin that reads a variable's declaration reads the sliced variable's too**.
- **A CONSTANT IS A VALUE, OF THE TYPE IT MEETS**. **A constant's SIZE is a row**.
  **A constant's CLASS against its TYPE is a row**. **A constant in a shift's
  expression is asked what the shifted one is.** **A step one declaration form
  takes is asked of the others**. **A constant's value is exact, and a C spelling
  of it that is not -- a sign on a zero -- is the C compiler's arithmetic, not
  Go's.** **A typed constant takes its value from the exact fold, whatever kind the
  fold answers: a whole float is an integer to an integer type** (dom78).
  **A literal is decoded once, the checker's way: strconv.Unquote of a rune
  literal is a string's bytes, and '\x80' was U+FFFD to the emitter's second
  decoding.** (dom114, sweeps/runelit). **A model of the type C computes a
  constant in is asked its sign as well as its range: every value of
  `1<<31-1-1` fits an unsigned int, and the level stood as written, unsigned
  beside Go's int.** (dom117, sweeps/uconst). **A step a constant's fold is
  asked at is asked wherever the expression stands: a condition, a switch's
  tag, a case and an index have no type to fit, and a typed constant past its
  type went to the C there.** (dom122, checkFoldSteps; sweeps/const-overflow-pos).
- **AN INTERFACE WRITTEN OUT IS A TYPE**: **A rule asked by name is a row of every
  type that has none.** **A value no interface may hold is refused by every
  interface, one asking for nothing among them: what it holds is asserted to the
  others, and the assertions test only the types that have a table** (dom105).
  **A check that finds a name's declaration asks each kind it may find: the
  interface's question was asked of a variable, and a constant of a defined type
  went in unasked.** (dom119, checkImplements). **A table chosen among the
  program's named types is asked of every type a value can hold: a *int has no
  name of the program's, and an empty interface viewed as another held
  nothing.** (dom146, mintEmptyRebinds; found/f1-empty-rebind). **A name a
  lowering gives one shape is asked of every shape it names: the table a *I is
  held under is named I, and a case of *I was read as a case of the
  interface.** (dom146, casePointerC; found/f2-case-ptr-iface). **AN ALIAS OF A TYPE WRITTEN OUT IS THAT TYPE**: **a type
  that names no defined type is stored under the literal's table, and every place
  naming a table asks the same name**. **A name in a type position is a row of every
  declaration that resolves to no package**.
- **A numeric domain program crosses the element WIDTHS with the dimensions**.
  **Package declarations are in no order, and every pass that resolves them in
  source order is a row of it.**

**The checker**

- **One question, one helper**. **Two answers to one question are a false refusal or
  a hole, and the second answer hides what the first lacks**. **A rule that refuses
  an operand asks it through parentheses: the operand in them is the operand**
  (dom84). **A lookup that types an operand reads it through its parentheses:
  `&(precomputed[k])` was a name and a chain to no lookup, and a declaration had
  nothing else to go on.** (dom120, inferCType; sweeps/addr-paren). **A rule
  comparing types by name asks what each name is: byte is uint8, rune is int32,
  and an alias of a predeclared type is that type** (dom87). **A
  builtin that prints is asked of its arguments what each of its siblings asks:
  printf's took what println's refused** (dom88).
  **An operand asked of append is asked as every other value going into an
  interface is: exprType answers an address with its pointee's Kind, and
  append alone took &x of an int for an int.** (dom146, checkAppendValues;
  found/n1-append-addr).
  **A scope one form of function is checked in is asked of every form: a
  declared function's parameters were of its body's block and a literal's a
  block above it, so := at the literal's top declared a second variable over a
  parameter.** (dom137, checkFuncLiterals; found/f1-lit-param-scope).
  **A name a statement binds for its clauses is asked where the statement
  reads its operand: a type switch binding the operand's name stood in the
  scope its clauses read the operand from, and every question of them was
  asked of a variable typed by nothing.** (dom138, opScope;
  found/f2-tswitch-case).
  **A rule asked of a for loop is asked of the loop a goto back makes: a
  defer was refused in one and built in the other, its call run once with
  the last pass's arguments.** (dom140, checkGotos; found/f1-defer-goto).
  **A question Go answers by one search is asked by one search: a declared
  method, an embedded interface's method and a field were three lookups,
  each finding its own kind alone, and the interface's took the place of
  the method the type declares itself.** (dom149, selectorHitsOf;
  found/f1-shadowed-promoted).
  **A message naming what a check found missing asks what the check
  asks: implementsIface asked the signature and an embedded interface's
  methods, the panic's helper the name alone, and it named no method or
  the wrong one.** (dom153, holdsIfaceMethod; found/f1-assert-miss-sig).
  **A name Go declares and no selector can name is asked of the tokens: `_`
  after a "." was a field or a method to every lookup, and `t._()` called a
  method Go never finds.** (dom154, checkBlankSelectors;
  found/l2-blank-funcs/rows).
  **A check Go makes of each operand on its own is made of each on its own:
  the slice bounds were asked only where all of them folded, and a constant
  past an array's end beside a variable built, in every release since
  v0.11.0.** (dom161, reportConstSliceBounds; found/f1-slice-bound-var).
  **A declaration the emitter stops writing is asked what its writing
  checked: d9be1b9 wrote nothing of a function named _, taking the checker
  for all Go asks of its body, and the constant index and slice bound past
  an array's extent, the emitter's, were asked of no stringer's guard.**
  (dom165, blankCName; found/f1-blank-func-checks).
- **A question a walk answers is answered by the walk wherever it is asked: a field
  asked one step away read only the written type, and a table of test cases has
  none** (dom97, sweeps/anon-fields). **A walk that types a literal's variable
  reads every alternative of the Factor that makes a literal: a struct written out
  is one, and its fields were typed by nothing.** (dom125, litOrConvType)
  **A conversion is typed where it stands as a literal is: `[32]byte(s)` was
  asked what goes in, nothing typed what comes out, and append took a
  [32]byte for a [31]byte.** (dom153, bracketConvType;
  found/f2-array-conv-type)
- **A table read by its value is asked by its key, and asked what else it holds: an
  empty struct's fields are nil, and so are an interface's** (isStruct, fieldEqCmp).
  **Two keys for one type are two tables: the reader asks by the key the writer
  wrote** (funcTypeID, dom53).
- **A mark a refusal reads is asked what else carries it: isPtr marks a type
  switch's binding of an interface as well as a pointer** (A POINTER TYPE IN
  PARENTHESES IS ANY TYPE). **A type the flags cannot say is recorded whole, as a
  declaration would write it: an unnamed variable is one every rule asking a name
  skips** (`pp := &w.head`, dom59). **A name a walk records is a mark like the
  flags: a check reading a name as a defined type's asks the type the walk gave
  first** (`p := &a[1]; *p = 300`, A FLOAT64 IS ASKED WHAT A DOUBLE WAS). **A name
  a declaration records for what a pointer points at is asked how many stars
  down it is: the type the initializer gave answers first** (dom108). **A check
  reading a value against a type reads each by its own file: the value's file asks,
  and the type goes by its scope** (A COUNTER THAT COUNTS PASSES EVERY ORDER).
- **WHAT THE FLAGS SAY IS A TYPE**: **A walk that types by what was written answers
  for a variable that has only flags: the flags say a type, and every pointer to the
  variable is untyped until the walk reads them.** **A list of names kept beside the
  declarations it names is asked of each declaration: six predeclared types had
  none.**
- **A RUN HAS A TYPE AT EVERY OPERATOR**: **A check asked of a run's innermost
  operator is asked of each operator out: the operand of each is what the operators
  inside it yield.** **A walk that types an operand asks every shape the grammar's
  repetition makes: a unary operator's operand was typed and a run of binary
  operators was not, so a method's result on `(n - m)` was typed by nothing.**
  (dom125, runOperandType; sweeps/typed-heads)
- **A HEAD IS READ BY EVERY TARGET READER**: **A target reader that dispatches on
  its head asks what a qualifier is: `*lib.P` is a star over another package's
  variable, not over a field of one named lib.** **A shape that newly compiles is
  asked every type question too: a reader that reads it as nothing stores whatever
  it is handed.**
- **A VALUE IS ASKED WHERE IT GOES, IN EVERY SHAPE IT COMES IN**: **A sweep that
  types a shape where it declares a variable asks it in every position a value goes
  into.** **A question answered by a name is asked of the walk where no name
  answers: an element of a defined array has a type and no name.** **A binding a
  clause makes is typed as the statement's: a select's receive and a range's are
  declarations.**
- **A rule that refuses on failing to resolve is a false refusal waiting for a shape
  it does not know**; **A rule that refuses by failing to resolve is found by
  widening the resolver and running the rejects again**; **A rule refused by
  accident is a rule nobody wrote**; **A rule that refuses on what the checker knows
  must ask what the checker fails to record, not only what it records**. **A shape
  made to compile is asked what Go refuses near it: a refusal by accident was
  refusing a cycle too** (dom80, specTypeSettled). **A check asked of a
  selection alone is asked of the chain it heads: `c.p[0]` was no field
  selection to the checker, and the emitter refused it by accident, a third of
  the rows with no position.** (dom122, fieldSelector; sweeps/undef-field).
  **A check that finds two types different and cannot spell them still refuses:
  the identities of two structs written out differed, typeNodeString had no name
  for either, and the check returned, the C compilers left to refuse it, or,
  where one struct had a defined twin's C type, to build it.** **A declaration
  form records its type in every shape a type is written: a local
  `*struct{...}` recorded none, and every rule asking a variable's type skipped
  it.** (dom127, sweeps/anon-ref-identity). **A check asked of a type where it
  is declared is asked wherever the type is written: a struct written out in a
  variable's declaration, a literal, a signature or an element type asked
  nothing of its embedded fields, and the emitter refused it with no
  position.** (dom134, structEmbedNamesResolve; sweeps/embed-anon)
- **A CALL'S RESULT HAD NO STEPS**: **A walk that types a value hands its type back
  to every rule, and a rule asked of a value asks the walk**. **A walk that passes a
  call hands the call to the argument check.** **A lowering that makes a shape
  writable makes it a row of the checker's walks.** **a shape the emitter learns to
  read is a shape the checker must refuse the same way**. **A head a walk types is
  asked in every kind a name has: a constant is a receiver too, and its method's
  result was typed by nothing** (dom83). **A question answered for one head is
  answered for every head the language allows there: an assertion of an
  expression was typed by the renderer, of a name by a walk of fields** (dom98).
  **A walk that types a target asks every head a chain is read from: the walks
  typed a call's result where a value is read, and a value stored where a call
  leads went in unasked, a float truncated into an int.** (dom143,
  targetTypeNodeCalled; found/l1-header-call-target/rej3)
- **A new helper following type definitions goes through typeIdentDecl.** **a file
  is found from a qualified name's QUALIFIER**. **A name the checker reads off
  another package's declaration is resolved there whether or not it is exported;
  only a name this file wrote is held to the export rule.** **A new bare-name lookup
  into a package-level registry asks bareGlobal**. **A map keyed by a source name is
  asked through the one function that knows what the name means here.** **A
  dispatch on a name asks what the name means where it is written**. **A gate that
  takes "not found" for "a qualifier" is a row of every scope a name can be found
  in: a function literal's finds the import itself** (foundOrQualifier, dom53). **A
  use is asked where the language reads one: a package's name is used heading a
  selector, and every package of the program is asked, not only the one built**
  (dom92).
- **a rule that declares a variable is asked which type Go gives it**; **`%T`
  against Go is the cheap oracle for what type a declaration gives**.
- **A LABELED BREAK REFERS FROM ANY DEPTH** (a termination rule is written into a
  missing-return sweep and a reachability sweep both). **A STATEMENT IN A HEADER IS
  THE STATEMENT**: **the statement is put back once** (headerStmt). **Check Factor
  and HeaderFactor against each other when either changes**.

**Lifetime**

- **The lifetime rules are asked of SHAPES, and a shape nobody asked about is a
  hole**: **A new binding form, or a new way to write a value, is a new row or column
  there** (TestEmitCFrameRefForms and its siblings). **A literal is asked what it
  hands on wherever it stands with steps: its elements were asked where it is
  handed on whole, and a part read or a method called on it handed on what they
  reach.** (dom125, litHeadRef; sweeps/lit-heads). **A conversion is its operand
  to every rule that follows a reference, in every spelling the grammar gives it,
  where it hands the operand on: the lifetime rules read `Nums(x)`, a call of a
  name, and a frame's literal went out through `[]int(x)`, `([]int)(x)` and
  `(Nums)(x)`; and `[]byte("xy")` copies into the frame, its own reference, which
  read as its operand went out unasked.** (dom127, sweeps/conv-sink)
  **A walk taught a shape is asked of its sibling walks: dom127 taught the
  reference rules that a conversion is its operand, and sliceElemOrigin, the
  walk of what a slice's elements reach, took a conversion's whole answer for
  its elements', refusing what rc.5 built.** (dom135, sweeps/range-conv-elem)
  **A new reader of a shape asks what the readers before it answer:
  methodOnHeadRef read a literal's address by the holder rule where litHeadRef
  reads its elements, and six rows rc.5 built right were refused.** (rc.6's
  measurement, sweeps/lit-heads)
- **KNOWN MEANS MUST**: a rule that PERMITS on what it knows needs what is true on
  every path, one that refuses may believe a mark. **"Nothing here can name it" is an
  answer for a refusal, never for a permission**. **A permission read off a
  summary asks what the summary misses: what a method hands back of its receiver
  was read where the result's type answered, and two programs the type refused
  went by.** **A mark that names one origin answers one question: a local
  holding a literal's address is marked with the literal's storage, not with
  what its elements reach, and a refusal of whatever its methods return is the
  answer that keeps no hole.** (dom125, N1's fix reverted; the holder rule)
- **A STORE RULE IS ASKED AT EVERY STORE SITE**: **A new place that stores calls
  both** (refuseStore and noteStoredThrough); **A new way a callee stores is read by
  those two and sunk by that one.**
- **A RULE ASKED OF A ROOT MISSES WHAT A POINTER REACHES**. **A STORE A SUMMARY
  RECORDS IS ASKED HOW FAR IT GOES**: **one pointer from a value the caller or this
  frame chose is the call site's question; any other lands where no rule can name**,
  and **what a name's value is, is asked of its bindings, not of what is stored into
  it**. **A BINDING IS EVERY FORM THAT GIVES A NAME A VALUE**: **a binding is every
  form that gives a name a value -- a statement, a clause, a header, a guard -- and a
  rule reading a name's bindings reads every form**, **a target no walk types is
  asked as one through a pointer**, and **what a call hands back of its receiver is
  asked how far past it the result is**. **A map a summary keeps by a name is
  asked what a second binding of the name does to it: a type switch's operand
  was the name's one entry, and the later switch wrote over the earlier.** **A
  walk that types a name by its bindings is asked wherever the name is typed:
  rootCur answered for a pointer, the receivers asked a written type, and a
  method on a copy of anything else was a call of no method.** (dom124,
  typeSwitchAliases, localValue; sweeps/tswitch-rebind, recv-bindings). **AN
  EMBEDDED POINTER IS A POINTER THE CHAIN
  DOES NOT SPELL**: **a promoted field or method is asked as the chain its promotion
  spells: every pointer step a rule asks of, it asks of the members the promotion
  goes through**. **A STAR IS GO'S SHORTHAND OVER ONE POINTER**: **a reader that
  drops a dereference asks whether Go's shorthand drops it: one star over a pointer
  to a struct or an array is the shorthand, and any other is what the call is made
  on**. **A rule reading through a star asks what the operand reaches, as a
  pointer's binding is read: `*(*[]byte)(unsafe.Pointer(&a))` is a's value, and
  read as a pointer into a, dom120's unsafeBytes was refused.** (rc.6's
  measurement, SF-E's first form). **A VIEW IS AN ADDRESS**: **a slice of an array is the address of its first
  element: every rule asking where an address points asks it of the view**; **A
  VIEW THROUGH A POINTER IS OF WHAT IT POINTS AT**: **A view's storage is asked of
  what is sliced: a slice of a pointer to an array views what the pointer reaches,
  which the pointer's root is not.** **A slice holds no storage: a rule asking
  where a view's storage lives asks what it views, not where the slice is
  declared** (dom67, markBacked). **A rule read off one step is asked of a chain
  of them: a view of a view is the view, at any length** (dom77). **A
  type a rule does not know is asked which rules read it as a default**. **A MARK IS MADE IN EMISSION ORDER, AND A LOOP RUNS ITS BODY AGAIN**: **A mark is a fact about a
  variable at a point; a rule reading one asks what reaches that point -- a loop's
  back edge and an alias both do.** **A mark is the variable's, not the name's: a
  declaration that shadows a name sets the outer variable's marks aside for the
  block's end, and the block's own variable takes its marks with it** (dom88).
- **A summary of a call is asked by result: one answer for the whole call gives
  every result every argument** (resultPos). **A return is asked in every form: a
  bare one returns the named results, and under a defer every return does.** **A
  binding a callee makes is asked of the closed summaries: a local whose address a
  call hands on holds what the callee stores there** (applyIntoCands; dom69). **A
  position a summary keeps is asked wherever a call's results are taken apart: at a
  call site, in a callee's summary, through an interface, and where a return hands
  them on.** **A return is asked in every form, a forwarded call among them.**
  **A block is counted as Go declares it: the parameters are of the body's
  outermost block.** **A name a summary reads is asked what the function declares
  before what the package does: a parameter is of the body's outermost block,
  whatever the package names** (dom86). **A loop is every way a statement runs
  again: a goto back is one** (dom71). **A store through a name is asked what the
  name IS, not what it holds: a pointer stored into it is reached only by a target
  that goes through it.** **A value that may be a reference is asked at every gate
  that asks a type whether it can carry one: a string a Builder hands out was
  followed only where `sb.String()` stood written** (dom72). **What a spread keeps
  is what its elements reach: append's last argument under `...` is read as copy
  reads its source, never as the slice it spreads** (dom73). **A cost a comment
  calls rare is swept before it is believed: the per-variable mark was to refuse one
  program, and it refuses every field kept out of the holder** (dom75,
  sweeps/field-holder; listed). **What a call hands back is asked where it is bound
  as where it is written, and a method is asked what its receiver holds as well as
  what it is** (dom77, sweeps/result-contents). **A rule a caller's statement asks
  of a call is asked by a callee's summary too: what a method hands back of what its
  receiver holds was followed where a statement read it and nowhere a summary did.**
  **A summary kept one level deep is asked what the level holds: the contents of a
  []byte are bytes, and a callee keeping them keeps nothing of the struct they were
  copied from** (dom78, sweeps/callee-recv-contents). **A struct's contents are a
  level above a slice's: a value copied out of a struct's slice holds what the
  slice's elements reach, and where they are bytes, nothing.** (dom113,
  sweeps/reffree). **A summary kept by position is asked by every map it keeps: a
  result's question asked three of the four, and what a method of several results
  hands back of its receiver's holdings was clean.** (dom125,
  calleeResultsCarryNothing; sweeps/paren-multi)
- **A PARENTHESISED HEAD IS A ROW OF EVERY SCAN**: **A new scan reads heads through
  them, and a new shape the emitter reads through parentheses is a row in each
  scan.** **A splice that reads a head through its parentheses is asked of every
  shape a head takes: a variable and its steps were spliced, and a call in
  parentheses was no chain.** (dom125, spliceParenShape)
  **A splice of parentheses that group nothing is asked of every step that can
  follow them: fields, indexes and a method were spliced, and an assertion was
  bound to a temporary no step reads, typed by nothing where it went into an
  interface.** (rc.7's measurement, spliceParenAssert;
  gaps7/new/F1-paren-assert-iface)
- **A CALL'S RESULT IN A LOCAL IS A ROW OF THE SUMMARIES**: **A new way a value
  passes through a call is a gate there, not a new edge kind.** **WHAT A CALL HANDS
  BACK IS ASKED ONCE**: **A new way to call is a row there, and a new kind of
  parameter -- packed, received, bound -- is asked what it HOLDS.** **A walk over
  what names hold carries its path**; **A walk whose answer is a set is kept by
  what it answers, not by the path it took: a path through the calls a rebound
  name holds was walked in every order of them** (dom74). **A walk kept by sets is
  asked how many sets it can make: kept whole, a name rebound by n calls is its 2^n
  subsets, and only the minimal ones say what the edge holds** (dom89).
- **A WALK ASKS WHAT ITS VALUE CAN HOLD**: **A walk for what reaches the frame asks
  first whether the value can hold a reference: a number reaches nothing, and
  walking it costs what the walk's branching costs.** **A conversion taken to keep
  what it reaches is asked where its value goes: a uintptr compared makes a bool,
  and keeps nothing** (dom87).
- **A slot a summary has for a parameter, it has for the receiver**. **WHAT GOES
  NOWHERE MAY STAY BEHIND**: **A store a summary drops for keeping nothing is asked
  what it leaves behind: the receiver into itself goes nowhere, and its storage holds
  a pointer into itself.** **A new way to
  reach a receiver is a row in methodCallOf, under a plain call, `defer` and `go`.**
  **A receiver a summary follows is asked where the call finds it: a method called
  on what a parameter holds hands back of the parameter's contents** (dom83).
  **A receiver is a parameter: a value method's copy is what the method is called
  on holds, taken whole as well as by its parts** (dom94).
  **A summary is asked what the value it records can hold**. **A new place a pointer
  can stand -- an operand, a header, a clause's name -- is a row in
  TestEmitCAssertLifetime's matrix, and a statement form a header can hold is a row
  of eachStmt.** **Making a shape WRITABLE asks the summaries what they read of
  it**. **A shape that newly compiles is asked every lifetime question**. **A shape
  made to compile is asked of a callee's summary as well as of the function it
  stands in: the summary reads the statement by its own readers, and a head none of
  them knows stores nothing.**

**The emitter: order and binding**

- **A walk that answers a question must not change the program**. **A question
  asked with a stand-in for the value writes nothing: the guard of a pointer to
  an array is a statement, and stringerCallC's "_" was written into the
  program.** (dom123, stringerMethodC). **An owner of
  deferred work is the storage the literal fills, not whatever is being rendered
  when it is found.** **What a question forgets of what it minted, it forgets
  whole: a name cached and a flag set are minting too** (dom72). **A clause is a
  block: what the emitter records of a name a clause declares ends with the clause,
  in C and in the emitter alike** (dom88). **A name a clause declares is spelled
  as the new variable's, not rendered as what the name stands for where the
  clause is written: rendered, a range's key was a constant's value** (dom101).
  **A block Go nests that the C folds into another is asked what both declare: a
  range clause's variables and its body's were one C block, and `v := v` declared
  v twice** (dom104). **A store the C writes by a Go name is asked what C's
  scope makes of the name: a return under `defer wrap(&err)` was `err =
  err;`, and C read both sides as the variable an if's header declared.**
  (dom147, found/f1-hidden-result). **A declaration form of several names is
  asked what the form of one asks: a for clause's one name was recorded
  before its condition since a shadowed string's fault, and a list's names
  after it, read as the variables outside.** (dom148, emitForInitDefine;
  found/f1-for-header-names). **A value bound ahead of a statement for its order is
  rendered as what it is there, the argument of nothing around it: an owner a walk
  keeps for the literal it stands in is the literal's, not the value's.** (dom112,
  bindLitValues). **A binding a walk makes for an occurrence is read back by every
  path that renders the occurrence: the direct call's chain read it by the call's
  position, and an interface's method and a function value's read nothing, so the
  call ran twice.** **A question asked by rendering forgets all the rendering
  minted, the file's static objects among them: unminted forgot the typedefs and
  kept the object, and a conversion's operand rendered to type it went into the
  program twice and four times.** (dom127, sweeps/len-call-chain, conv-paren,
  blank-lit). **A forgetting written for one cache is asked of every cache
  that mints: dom94 taught unminted the anonymous structs' and left the
  interfaces' and the function types', and `&struct{ e error }{}` named a
  typedef nothing declared.** (dom134, unminted; sweeps/embed-anon)
  **What one render binds is read by the next render of the same step: a package
  literal's values and the copies filling its arrays were two renders, the
  second from no binding, and every call was made again.** (dom136,
  pkgInitRenderFrom; found/f1-pkg-lit-array-call-twice)
  **A question asked by rendering keeps nothing the rendering wrote: the C
  type of a row two indexes down was asked by rendering the row, and each
  asking bound its indexes into the statement again, an index called up to
  five times.** (dom150, capturePrologue; found/f1-copy-index)
- **Where a statement renders a part of itself that Go evaluates conditionally,
  later, or repeatedly, that part is rendered inside emitOwnPrologue**; **a
  statement that renders parts of itself asks where each part's hoisted statements
  land**; **a lowering with two branches asks the ordering discipline of both**; **A
  head the emitter writes as text is asked where its effects land against the
  arguments'**. **A call is asked of every head a call can follow: a name, a
  parenthesis, a dereference, a conversion, a call** (nodeHasEffect). **A
  statement that declares as it goes is given a prologue per declaration: a var
  group's later spec reads what the earlier ones declare, and a value bound ahead
  of the group read the name before it was there.** (dom119, emitVarDecl). **A
  question one form asks of a blank's value is asked by every form: the single
  `_ = x` and a blank package variable asked whether the value may panic, and
  a list's blank asked only whether it calls.** (dom130, sweeps/blank-list).
  **An operand a print writes from its type alone is still evaluated as Go
  evaluates it: %T folded into the format and an array of no elements printed
  from its type asked only whether the operand calls, and `7/z` printed its type
  where Go panics.** (rc.7's measurement, evalMayPanic;
  gaps7/new/F2-printfT-eval).
- **A RUN OF PREFIX OPERATORS IS ONE NODE**: **A rule written for an operator and
  its operand asks what the grammar's repetition hands it: a run of prefix
  operators is one node, and the operand of the first is the rest of the run.**
  **A question asked of an operand's first token is asked of the text it
  renders as: a constant in a literal is written as its value, and a minus
  before a negative one was a decrement.** (dom139, found/l1-neg-neg-const).
- **A head the emitter binds to a temporary is asked whether C copies it: an array
  a pointer points at is reached through the pointer** (emitParenChain; A VALUE IS
  ASKED WHERE IT GOES); **a dereference is storage, and a head the emitter binds
  asks whether Go could take its address** (a struct's too, `&(*h.ps).f`; A VIEW
  THROUGH A POINTER IS OF WHAT IT POINTS AT).
- **A rule that dispatches on a table asks for the table it compares with, not only
  the one it stores.** **A type the emitter writes after the globals names its
  members with the `ogo_` prefix**. **A helper is written by the gate of what it
  serves: two float32 helpers in the float64 runtime were missing from every
  program that called them and had no float64** (dom64).
- **A method the compiler writes in C asks of its receiver what a body's dereference
  would** (the Builder's helpers and a nil *Builder). **A function the compiler
  writes where it is called is asked where it is named without a call: a value of
  it, a method value, a method expression and a method table each name a function
  nothing defines** (dom105). **A byte converted to a
  string is a rune of its number: text is copied by slicing, never by converting
  its bytes** (dom86, parsePrintfFormat). **A string handed to C as its char* is
  asked where C stops reading it: a Go string ends at its length, and a NUL is a
  byte of it** (dom98, ogo_panic_str).
- **A call on the way to a value of several words is bound in the one word it
  yields: a pointer, or a struct element's address** (the target's compiler copies
  such a value a word at a time; A VIEW THROUGH A POINTER IS OF WHAT IT POINTS AT).
- **Two operands that do something in one C expression are bound in Go's order,
  whichever compiler builds it** (indexOnceC, bindTargetOrder; A VALUE OF SEVERAL
  WORDS IS A ROW OF EVERY POSITION, ON THE BOARD). **What one C call does at once
  the target's compiler may do piece by piece: a printf of a constant format is
  print calls on the board, and a fold into one call is no order there** (dom98).
  **a refactor that reorders two calls that each bind what they read reorders the
  statement's prologue, and the corpus dump is what shows it.** (dom102, castC).
  **A value a binding leaves unbound still runs, and is asked where: a struct
  holding an array was bound nowhere and ran ahead of the statement, before what
  Go runs first.** (dom112, sweeps/litorder). **A helper's arguments are
  operands C evaluates in no order: == of arrays and structs handed both of
  Go's operands to ogo_eq_*, and gcc ran the right one first.** (dom150,
  leftOperandBound; found/f2-eq-order). **A value copied in after a literal
  is run after the literal: an element of an array type, filled past the
  literal's end, ran after every call the literal holds beside it.** (dom150,
  bindLitValues; found/f3-array-operand-order).
- **A STRUCT HOLDING AN ARRAY IS COPIED, NEVER ASSIGNED**: **A check asked of a
  position's C type asks first whether the position is an array: an array's ctype
  is its element's** (dom70). **A STRUCT OF MORE THAN
  FOUR WORDS PASSED WHERE A CALL STANDS**: **A new place a struct-valued call is
  handed on binds it first**.
- **A node's place in a list is its index: a non-terminal's token is 0.** **A
  default a walk takes where it cannot tell is asked what it decides: a
  dependency Go does not have is a wrong order as much as one it misses** (dom97,
  initorder.go). **An order is asked of what computes it: go/types' InitOrder of
  a twin is Go's order, and the C is read against it.** **A schedule is asked
  step by step: an item placed in passes is placed after what became ready
  after it.** **A Go defer in an emitter's loop runs when the function returns,
  last first: a step appended under one is out of its place.** **A variable C
  initializes statically is still a step of Go's order: what reads it waits for
  its place** (dom97, sweeps/init-schedule, tools/goinitorder).

**The target and its backend**

- **A LIBRARY FUNCTION IS BUILT ALONE FOR THE TARGET**: **A function ported into a
  library is built alone for the target before it is called done: a function no
  program can fit in a cog is no function.**
- **A FLOAT64 OF TWO WORDS**: **A new representation is asked every workaround its
  width already has: grep the gates for the int64 and the struct, and add the type,
  before the board finds them one at a time.** **A FLOAT64 IS ASKED WHAT A DOUBLE
  WAS**: **A new spelling of a type is grepped for in every test of the old one:
  each `"double"` the float64 was not added to was a question it had not been
  asked.** **A grep that moves a type to a new spelling is closed by a sweep of
  the shapes each hit gates, not by the hits it changed: a month after
  binary64, constTmpCType's "double" stood without cF64, and `a, b = 0, 1` of
  two float64s built nowhere.** (dom132, found/f1-f64-multiassign-const)
  **A sweep of the places a spelling gates asks each place of every value
  that reaches it under that spelling: dom132 asked emit.go's "double" sites
  of float64 values, and an untyped float constant meeting a float32,
  inferred cF64, went through two of them unasked.** (dom133,
  found/f1-f32-untyped-const-level)
- **A TEMPORARY IS A COG REGISTER**: every C local takes one of a pool of 480
  (`grep -c '\tres\t1' prog.p2asm` counts them), so a new lowering is asked what it
  hands a call BY VALUE. **A program written as Go that fails the cog's registers is
  split where its message says, and the split is the program's: the backend keeps
  every printf argument live through the call** (dom63). **A limit the backend
  reports with no name is found by stubbing: the functions whose bodies, taken
  away, take the error with them are the ones to split** (dom106,
  build/probes/tools/regstub.py). **A package's initializer is one frame on main's
  stack: a table moved to package scope to free a function's registers costs
  main's stack every temporary its literal takes. And a local struct of n words
  takes n of the cog's registers: a mark of every arena and pool, held in each
  subtest, took 65.** (dom127). **A result written through a pointer is asked
  what each branch storing it costs the cog: a switch returning (int, bool,
  int) kept four registers a case, where (int, int, int), returned in
  registers, kept none.** (dom128, found/f1-outparam-switch-registers)
  **A function the backend's register limit refuses is the function with its
  callees inlined: a count of each function's own locals named ten others,
  the search kept each with its callees two levels down, and seven functions
  past the cog's pool showed only once the limit was passed.** (dom157,
  tools/regfind2.py)
  **A build's registers are counted off the listing of the compile that
  failed: an estimate of the C named another function, and the marked
  listing named two tests' copies of one block of checks, three registers
  past the cog in all five rounds, the build 374 s where 143 s once they
  were one function.** (dom162, tools/round/regcount.py)
- **A CALL IS DEAR, AND THE BACKEND INLINES WHAT IT IS TOLD TO**: **every inlined
  copy brings the registers of its locals to where it lands**; **A policy is
  measured by what it breaks**; **no program fails to build for having been made
  faster**; **that the copies are right where they land is verified on the board
  and nowhere else**; **Whatever emits what a build emits passes both** (`Checked()`
  and `Inline()`); **A change that makes code smaller makes more of it small enough
  to inline: a build at its limit is asked again without the marks** (A STRUCT'S
  REGISTERS ARE GIVEN BACK). **A claim a comment makes of the backend is
  asked of every type it gates: the mark's comment said a recursive
  function stays a call, true over ints, and over an int64 or a float32
  the inliner copied it into itself until the build was killed.**
  (dom164, found/l2-recursive-build-hang). **A graph a fix keys by name
  is asked what each name stands for: keyed by the Go name, the
  recursion graph joined every method of one name and took 988 of the
  domain programs' 7,849 inline marks, where 29 are on a cycle of the
  C.** (dom164, inlinerec.go; tools/round/marks164.py).
- **A CHECK THE PROGRAM PROVES IS NOT WRITTEN**: **A check the emitter writes is a
  cost the program pays at every run; one Go's own compiler proves away is one this
  one should**; **a change to how narrow values are written is measured on the
  board**.
- **A READ IN A LOOP IS MADE ON EVERY PASS**: **The rule is known at -O1 only**
  (TestBuildSharedVariables reads the listing).
- **A STRUCT THE BACKEND DOES NOT RETURN IN REGISTERS IT RETURNS ON A HEAP**: **A
  promise the language makes about the hardware is checked in the listing**
  (`__system___gc_` in it is the backend's heap). **A copy the backend makes for a
  call is asked where it is given back: a function with no frame gives back
  nothing, and every listing is read for one** (dom78, stackGivenBack). **A
  lowering a call's result is given is asked of every path that writes the
  call: the chain's path handed a struct result its out parameter, and
  emitParenMethod, which writes a method on a parenthesised head, wrote the
  call as a value with none.** (dom157, structOutCallC;
  found/l4-paren-call-outparam).
- **A GOROUTINE'S STACK IS READ OFF THE LISTING**: **A listing is a probe of what
  the C costs**; **a bound with no answer still has a floor**; **A size taken as
  asked is still held to the floor the build knows: what the user gave is no reason
  to run past it in silence** (dom55); **A bound that is capped is a bound that is
  not kept**; **The decision a precise bound rests on is
  made where it is verifiable**; **A floor a measured bound replaces is asked, with
  a moat past the bound, what it was hiding**; **A runtime made general for a new
  shape keeps the old shape's C: a program at its limit pays for a generality it
  does not use** (goslots.go); **A listing asked for to look at a program is a
  different build: its binary is compared with the one shipped**; **a size the
  backend gives is asked of the backend** (`ogo build --report`); **A rule a call
  graph's bound rests on is asked of every kind of edge the graph has: one written
  for direct calls is a row of the interface's and the function value's**; **A moat
  sweep measures the programs it sweeps: each rule the bound rests on is asked by a
  program written to break it** (ONE PASS THROUGH AN INTERFACE); **A check the
  program pays at run time is written where the listing proves it needed, and
  sized off the listing of the program it is in** (A RECURSION IS CHECKED WHERE IT
  RUNS); **A fact about the emitted code rides in its text: the emitter renders text
  it throws away, and a record kept beside the text counts renderings that never
  reached the C**; **A finer edge found for one question is read for that question:
  what a recursion is told is no stack's size until the size can rest on it** (WHAT
  A FUNCTION VALUE'S TYPE MAY HOLD); **A question answered off a graph is asked of
  the edges it is about: a size's edges answered a recursion**; **A copy is counted
  as many times as it is made: a function inlined twice brings its calls twice**
  (dom53); **A test that a fact is exact answers whether it may stand for the
  whole, not whether it is true: a copy that lost a call still makes the others**;
  **A claim that a change leaves the binaries alone is measured by building them,
  the newest run cases among them**; **A table read for a size names what the value
  IS: a wrapper the emitter lifts for it is the value, and its frame is the call's**;
  **A bound a value's type gives is asked of every way memory is read as another
  type: a pointer converted, through unsafe.Pointer or not, makes a value of one
  type a value of another** (A VALUE'S TYPE IS A STACK'S SIZE); **A call through an
  interface no type implements reaches nothing: one taken to reach every taken
  function closes cycles no run makes** (dom89, listed; fixed in dom119). **A
  bound read off the listing against the C asks what the backend dropped: a call
  in a dead branch is in the C and not in the listing, and an exact count of the
  two takes the function for one calling everything.** (dom113, fixed after the
  round). **A gap listed for one consequence is asked what else reads its answer:
  an interface no type implements was listed for the cycles it closed, and a
  stack check's margin read the same unknown and stopped a program with room to
  spare.** (dom119, CallScan.Targets). **A return address the hardware keeps
  is a resource of the call graph: a thunk with no frame holds one of the
  cog's eight levels while its method runs, and a recursion through an
  interface ran past them where a direct one was given a frame.** (dom138,
  internal/build/hwstack.go; doc/frameless-calls-nine-deep.c). **A bound
  kept in two places is asked in both: a goroutine's slot was sized by
  every call through a register, and the floor a --gostack slot is held to
  read direct calls alone, so a goroutine whose deep frames were behind
  interfaces ran over the next slot.** (dom144, found/f1-gostack-iface).
  **A hold is charged what the check it hands over to asks: a recursion's
  check asks for its margin past its frame, and a stack held to the frame
  alone panicked at its first check where the build said it fit.** (dom144,
  found/f1-gostack-iface/rows/r13, r14).
- **Two programs that should cost the same are compared by their BINARIES**.
- **What the backend makes of a library call is read in the listing for what it
  holds while the arguments run**; **A goroutine's output is asked with main
  waiting in each way it can wait, a print of a receive among them** (A PRINT HOLDS
  A LOCK). **A program's end is asked what the line still holds: the byte a stopped
  cog was shifting out was the program's last** (dom81).
- **A backend fault measured for one type is asked of every type of its size: the
  target's compiler lays out bytes, not Go's types** (wideRowC; A VALUE OF SEVERAL
  WORDS IS A ROW OF EVERY POSITION, ON THE BOARD).
- **Where the target's compiler keeps a value is a row of every access to it: a
  local struct of four longs or fewer, its address never taken, lives in the
  cog's registers, and an array member indexed by a variable was read at the
  struct's first register.** (dom133, regHeldArrayField;
  doc/reg-struct-array-index.c) **A backend fix is measured by every program
  it changes, and a program it leaves wrong is asked why: F3's row of a struct
  declared without a value came out of the fixed backend wrong in its last
  element, a second fault, the struct's initialization.** (dom133's
  regeneration, zeroInFull; doc/reg-struct-zero-init.c)
- **A STATIC INITIALIZER IS LAID OUT BY ANOTHER RULE THAN ITS TYPE**: **A rule about
  the target's layout is measured on the board in C first**; **The host's compiler
  is no witness for an initializer's layout**. **A field of no bytes is asked of
  every initializer the target's compiler reads: it counts the field in a
  local's and not in a static's.** (dom113, listed). **A ROW OF 64-BIT ELEMENTS
  INDEXED BY
  A CALL IS LOST ON THE TARGET**. **A float literal the emitter writes is one the
  target reads exactly**. **A size the emitter asks of the target's compiler by a
  type's name is asked against the type's stride: sizeof(_Bool) is 4 on the board,
  and a bool takes one byte** (dom110, doc/bool-sizeof.c). **A zero a static
  has from the start is written as nothing: "{0}" stood for an empty literal at
  file scope as in a function, and the target's compiler reads a static's
  braces row by row.** (dom120, emitArrayLitVarNamed). **A dependency a
  declaration is given is asked how the declaration uses it: a function type
  writing its results through a pointer needs the pointer, and its results by
  value closed a cycle no C compiler builds.** (dom123, untieOutResults).
- **A fault measured in one statement form is measured in the others: a plain store
  right says nothing of its compound form** (doc/row-call-compound.c). **A
  workaround's gate is asked of every shape its fault takes: the fault was an
  array-typed value reached through a call, and the gate asked for the member that
  made one in the first shape** (dom81, doc/compound-row-element.c). **A
  workaround's gate is asked of every cast the emitter writes, not only of the
  casts the program writes: a conversion was bound, and the narrowing and the byte
  the emitter adds itself were not.** (dom102, castC). **A gate asking
  what the backend keeps whole asks the widths on both sides of a long: a
  member narrower than one was asked, and time.Time's uint64 and int64,
  wider, were not.** (dom131, memberShadowParam;
  found/f1-param-64bit-member/sweep). **A gate asking what the backend
  keeps whole asks the struct's size as well as its members: eight ints
  were longs alone, and past 16 bytes the backend received them under the
  member's name.** (dom152, memberShadowParam; found/l1-param-member).
  **A gate widened for one kind is asked of the kinds it does not mean:
  the size asked of a struct was asked of an array value too, which
  crosses as a pointer, and `T t = _ogo_t;` was C gcc refuses and the
  target's compiler only warns about.** (dom152's gates). **A dropped
  load leaves a mark in the listing: a register a function reads and no instruction
  of it writes** (build/probes/tools/unwritten.py).
- **A workaround written from a symptom covers the symptom: the backend's source is
  read for the cause before the workaround is called whole**; **a row measured last
  in its argument list says nothing of the same argument with another after it**
  (doc/call-arg-after-expr.c).
- **A callee in a reproducer reads every word of what it is handed**; **a fuzzer
  part written for one fault is run on the board before its fix is called whole**
  (genPairs, valueCallArgC).
- **A row is swept on both sides, what goes in and what comes back, before its fix
  is released**; **a fuzzer part widened to the shapes next to the fault finds the
  faults next to it** (valueResultC, hoistArgs). **A workaround written for one
  width is asked of every value of several words: the function value's call read
  a string and a slice as wrong as an int64** (dom89).
- **A backend fault in a call is a row of every call the C makes, the emitter's own
  helpers among them**; **where the backend misreads a spelling everywhere it
  stands, the spelling is changed where it is written, not bound where it is used**
  (shl32C).
- **A speedup is measured shape by shape on the program that asked for it: a mean
  hides who pays**; **a source ordered for one lowering is a measure of that
  lowering, not of the one replacing it**; **a cost written down as the backend's
  is checked against the C the emitter writes** (switchCaseLabels).
- **A change that saves registers in one function is asked what it costs in another,
  and a fallback with one step is asked what a second change needs of it**
  (compileMarked, plainerC).
- **A generator's model of a statement is held to Go before it is held to the
  compiler** (genSwitches). **A fuzzer's counter records the order of its calls:
  one that counts them passes every order the emitter writes** (A COUNTER THAT
  COUNTS PASSES EVERY ORDER).
- **A build the sweep's cap killed is built by the compiler before the change before
  it is called slow** (doc/switch-case-span-overflow.c).
- **A fuzzer that keeps to what C defines never reaches a guard the emitter writes
  for what C does not: the oracle's arithmetic is the language's** (genWraps).
- **An unsigned constant past INT32_MAX is a negative number to the backend: every
  place it reads a constant's value is asked of one** (doc/udiv-negative-power.c,
  doc/switch-case-span-overflow.c).
- **An unsigned constant past INT64_MAX is a negative number to the emitter's fold: a
  decision taken on a folded value's sign, or on its being -1, asks the type it is
  of** (remByOne, shiftCountU64). **A rule written for an untyped constant asks
  first whether the constant is typed** (checkShiftCount). **A program a backend
  builds differently on two hosts is asked what its C leaves to the host: a double
  converted out of range is the host's arithmetic** (dom101, wholeConstC).
- **A warning the backend gives a user's build is a fault until shown harmless**.
  **A run that reads a register nothing wrote can look right by luck: the listing is
  the measure, and a C harness passing a constant after a 64-bit argument is a
  second fault of its own**.
- **A build's time is the backend's walk over the jumps the emitter writes: a
  chain of else-if is a tree to its dead-register pass, eight jumps deep each
  way, and twenty tests ten times in one function kept the build past ten
  minutes where flat tests took 0.3 s.** (dom139, found/l2-iface-conv-chain).
- **A chain the emitter writes over every type or every site of a program is
  asked of the backend's depth: spin2cpp's EvalExpr stops at 80 terms, and an
  assertion to fmt's Stringer over 187 types and a layout check of 151 sizes
  were C the target's compiler refuses, reported as ogo's own fault.** (dom156,
  found/l2-expr-depth).

**The formatter**

- **THE FORMATTER'S ORACLE IS GOFMT ON A PROGRAM'S OWN SOURCES**: **A width is read
  off what was written, never measured from the tree**; **What begins a section is
  go/printer's and is copied, not derived**; **A formatter test holds its
  expectation against gofmt where there is one**; **a domain program's source
  through both formatters is the formatter's probe**.
- **A variable the oracle's source asks is read where it is set, not by its name**
  (go/printer's lastTok, format_doc.go).
- **A probe a round takes up is run over the programs the rounds before left
  behind: fmtcmp ran on dom115 first, and 18 of the 58 domain programs were laid
  out otherwise than by gofmt, one of them by a formatter changing its tokens.**
  **The problem pairs of go/printer are read off its source, all of them: the
  formatter had three of five, and `a & ^b` came back `a&^b`, another
  operator.** (dom116, scripts/fmtcmp.sh). **A list go/printer prints through
  exprList is written as exprList writes an empty one: no line break for no
  element, `[]int{}`.** (dom122, formatSep).

## Notes

- `specs.go`'s doc comment is the authoritative **language spec + grammar**;
  `internal/octogo/octogo.go`'s doc comment is the authoritative **compiler-internals
  design** (check phases + WPO). `web/` holds logo assets only — the landing-page
  outline that used to live there was deleted 2026-07-18 (it was a raw LLM chat
  transcript pitching a paid-license model that the BSD LICENSE and the README's
  GitHub Sponsors tiers had already superseded). (`gem.md`, the original Gemini
  design corpus, was deleted 2026-07-10; its unique, still-unreconciled bits are
  salvaged in the appendix below.)
- Requires Go 1.26+ (the go directive follows modernc.org/libc's, 1.26 since
  2026-09-27; the code itself wants 1.23's iterators, `maps`/`slices` and
  range-over-func).

## The `p2` package — 1:1 mapping to flexprop C intrinsics


The `p2` package (resolved from the dotless import `"p2"`) is a thin, strongly-typed
wrapper over flexcc's built-in P2 intrinsics — zero runtime overhead, no custom PASM.

**It is EMBEDDED SOURCE**, like `testing`: `p2Src` in `internal/octogo/build.go`
declares every function BODYLESS (the grammar's form for a function implemented
elsewhere) and every constant, so the checker sees real signatures and a misspelt
name is caught by the compiler rather than by C. Nothing of it is emitted — it is in
`intrinsicImports`, which `reachablePackages` skips — because every declaration is
substituted at the use: a function by its C intrinsic (`p2Intrinsics`, which carries
the result C type so a uint32 one like `Rnd` prints unsigned), a constant by its
value. The constant VALUES live once, in `p2Constants`, and `p2ConstDecls` renders
the source's const block from them so the two cannot drift. Currently wired (verified on the P2 via `TestOnBoard`, and off-target
via the `testdata/hostp2` shim which now stubs these):

| OctoGo | intrinsic (→ result) | OctoGo | intrinsic (→ result) |
| --- | --- | --- | --- |
| `p2.PinHigh(pin)` | `_pinh` | `p2.WritePinMode(pin,m)` | `_wrpin` |
| `p2.PinLow(pin)` | `_pinl` | `p2.WritePinX(pin,x)` | `_wxpin` |
| `p2.PinToggle(pin)` | `_pinnot` | `p2.WritePinY(pin,y)` | `_wypin` |
| `p2.PinFloat(pin)` | `_pinf` | `p2.ReadPin(pin)` | `_rdpin`→uint32 |
| `p2.PinIn(pin)` | `_pinr`→int | `p2.AckPin(pin)` | `_akpin` |
| `p2.PinWrite(pin,v)` | `_pinw` | `p2.GetCt()` | `_cnt`→uint32 |
| `p2.PinStart(p,m,x,y)` | `_pinstart` | | |
| `p2.WaitMs(ms)` | `_waitms` | `p2.GetMs()` | `_getms`→uint32 |
| `p2.WaitUs(us)` | `_waitus` | `p2.GetSec()` | `_getsec`→uint32 |
| `p2.WaitCycles(n)` | `_waitx` | `p2.GetUs()` | `_getus`→uint32 |
| `p2.WaitUntil(t)` | `_waitcnt` | `p2.ClockFreq()` | `_clockfreq`→uint32 |
| `p2.Rnd()` | `_rnd`→uint32 | | |
| `p2.Rev(x)` | `_rev`→uint32 | `p2.Reboot()` | `_reboot` |
| `p2.ReadLUT(a)` | `ogo_rdlut`→uint32 | `p2.WriteLUT(a,v)` | `ogo_wrlut` |
| `p2.SetBaud(n)` | `_setbaud` | `p2.ReadByte(t)` | `_rxraw`→int |
| `p2.WriteByte(b)` | `_txraw` | | |
| `p2.NewLock()` | `_locknew`→int | `p2.TryLock(l)` | `_locktry`→bool |
| `p2.Unlock(l)` | `_lockrel` | `p2.FreeLock(l)` | `_lockret` |

`ReadLUT`/`WriteLUT` (2026-10-03, asked for by p2-11, whose emulated registers live
in Hub RAM) are the one pair that is no flexcc intrinsic: `lutHelperDef` emits
`ogo_rdlut`/`ogo_wrlut` where a program calls one (`usesLUT`), each an `__asm const`
RDLUT or WRLUT marked `__attribute__((inline))`, which the backend inlines to the
bare instruction -- the listing shows no call -- and a `__thread` array of 256 on the
host, a thread being a cog there. The address is 0 to 255: LUT $200-$2FF, which
flexcc leaves to the program while no function is placed in LUT (nothing OctoGo
emits is); $300 up is the backend's. A checked build compares and panics before the
instruction, a constant address folds the compare away, and a constant past 255 is
refused by the emitter (`lutAddrOK`). Measured on a P2-EDGE in hub execution, eight
in a row at eight alignments: RDLUT 3 clocks and WRLUT 2, against RDLONG 15 and
WRLONG 8 (15 for one alone); and a goroutine's cog sees its own LUT (the run case
"the LUT RAM of each cog").

The package also exports the pin-configuration CONSTANTS a smart pin is brought up
with -- `p2.DAC990R3V`, `p2.DACDitherPWM`, `p2.OutputEnable` and the rest of the DAC
set, and since 2026-08-12 the ADC one that mirrors it: the input ranges `p2.ADC1X`
through `p2.ADC100X`, the sampling modes `p2.ADCSample`/`ADCSampleExt`/`ADCScope`,
and `p2.ADCGround`/`p2.ADCSupply`/`p2.ADCFloat`, the internal references a
ratiometric reading has to be scaled between; and the pin DRIVE strengths,
`p2.DriveHigh15K` through `p2.DriveHighFloat` and their `DriveLow` mirrors -- in
`p2Constants`
(`internal/octogo/emit.go`), values from flexcc's `smartpins.h`. **`ADCSample`'s X
is a sample period of 2^X clocks and is usable to 13 and no further**: measured on a
P2-EDGE the doubling is exact up to there and at 14 every reading is 0, above that
noise, whatever the Y register says. So the mode's best is ~10640 counts between the
references, a little over 13 bits. Nothing reports the overrun.

**A pull-up is a weak HIGH drive plus a floating LOW one** -- the P2 has no pull-up
bit and nothing named like one, so `p2.DriveHigh15K|p2.DriveLowFloat` through
`WritePinMode` and then `PinHigh` is the whole recipe, and the mirror with `PinLow`
is a pull-down. Verified on the board: pulled down a pin read 0 where the same pin
left floating read 1. Reading an input with neither a pull nor an external driver is
what these exist to prevent. They are emitted as literals, since the p2 package has no source to
define a symbol in. They exist because the hex is unforgiving in a way that looks
like working code: `_examples/gopher` was written with `0x140006`, which is the DAC
range and the mode and no OUTPUT ENABLE, and drives nothing. They work in a `const`
declaration as any package's constants do (qualifiedConst in check.go,
foldedQualifiedInt in emit.go), and a call into p2 -- like a call into any imported
package -- is checked against its signature (checkQualifiedRef -> checkArgsIn,
which resolves the parameter types in the CALLEE's scope).

The four lock entries are the P2's 16 hardware locks, the same pool the channel
runtime draws from. **`NewLock` does not report exhaustion**: after handing out
0..15 the toolchain's `_locknew` returns 15 for every further call rather than -1,
measured on a P2-EDGE (`doc/locknew-never-fails.c`). So a caller cannot detect it,
and two logically distinct locks alias -- harmless where sharing only costs
contention, as in the channel rendezvous, and a hang where a program nests two
locks it believes are independent, `_locktry` not being reentrant. There is no blocking
acquire in the hardware, so waiting is a spin on `TryLock`, which is why it is the
one intrinsic typed `bool`. They are what lets user code write a multi-producer
structure; a single-producer/single-consumer ring buffer needs no lock and works
(verified on the board), which specs.go's "Memory shared between cogs" makes a rule
since 2026-10-03 -- see A READ IN A LOOP IS MADE ON EVERY PASS in `doc/LESSONS.md`.

~~A `select` waiting on a Smart Pin~~ SETTLED 2026-09-04: no pin clause. The
default-arm polling idiom (select over channels, `default:` polls `p2.PinIn` +
`p2.AckPin`) is the supported form -- hardware-verified in `_examples/pinselect`
and specified in specs.go's select section. Revisit only if real programs show the
idiom wearing badly.

## Appendix: salvaged design notes from gem.md (unreconciled — process later)

> **Status: historical design intent, NOT current authority.** Extracted from
> `gem.md` (a Google Gemini "Gem" design corpus) before it was deleted on
> 2026-07-10. It predates the `octogo → ogo` / `.octo → .ogo` rename. Most of
> gem.md already migrated into `specs.go` (language spec) and
> `internal/octogo/octogo.go` (checker/WPO design); the items below are the ones
> that lived *nowhere else*. Reconcile against those two files before acting on
> any of this, and delete each item from here once it has been folded into the
> real spec or implemented.

### 1. Dropped CLI split: `compile` vs `build`

gem.md intended two backend commands: `ogo compile` (emit intermediate C + headers
only) and `ogo build` (wrap flexprop to produce the P2 binary). Current `main.go` has
only `build`. gem.md itself flagged the doubt — *"with WPO `compile` might be no
[longer] possible"* — because whole-program optimization fights per-package separate
compilation. Decide `compile`'s fate deliberately when wiring the backend.

### 2. Misc hardware / codegen intent

- **P2 budget:** 8 Cogs; 512 KB shared Hub RAM; 512 longs (2 KB) local Cog RAM per Cog.
- **Local zero-init:** Cog-stack locals are NOT auto-zeroed by C, so the emitter must
  emit an explicit `= 0` for every `var x T` without initializer (globals rely on the
  BSS segment — already covered in `specs.go`).
- **`init()` stitching:** WPO should topologically sort global-var initializers and
  concatenate all `init()` bodies into one synthesized `__octogo_init()`, injected at
  the top of the C `main()`. (This mechanism name appears only in gem.md.)
- **Translation-unit tension:** the "one directory = one package = one C translation
  unit" model may not survive WPO, whose passes cross the per-directory boundary.
  gem.md flagged this as unresolved.
