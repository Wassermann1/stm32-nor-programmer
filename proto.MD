# STM32 NOR Programmer — Serial Protocol Specification

This document describes the text-based command protocol used for communication between the GUI application and the STM32-based programmer firmware over USB CDC (Virtual COM Port).

---

## 📡 General Protocol Rules

| Aspect | Specification |
|--------|--------------|
| **Transport** | USB CDC / UART (115200 baud, 8N1, no flow control) |
| **Command Format** | ASCII text, newline-terminated (`\r\n`) |
| **Response Format** | ASCII text or binary, always ends with `\r\n` for text responses |
| **Hex Values** | Uppercase, zero-padded (`%02X`, `%04X`, `%08X`) |
| **Byte Order** | Little-endian for multi-byte values (LSB first) |
| **Binary Transfers** | Raw bytes, **no** additional framing or escaping |

Use a single outstanding command. Send CRLF (LF terminates the line). Never purge either queue after READY. USB runs at Full Speed with a 64-byte bulk endpoint. Host reads and writes can split or combine packets.

## Checked transfers (CDC1)

Send `CDC_INFO` at an idle transaction boundary. The response is `CDC1 CRC32 8192 512` with decimal read and write limits. Only an explicit `Unknown command` enables the legacy path. Use the actual chip capacity as the address limit.

All three checked commands use even byte offsets and even positive lengths in hex. The CRC is IEEE CRC-32 of the four-byte little-endian offset followed by the raw payload. The host checks both reply length and CRC.

| Command | Response and next step |
|---|---|
| `READ_BLOCK <offset> <len>` | Up to 8192 data bytes followed by a four-byte little-endian CRC. No text markers. On mismatch discard stale input until idle, then retry the same address up to twice. |
| `WRITE_CRC <offset> <len> <crc>` | Send the CRC as eight hex digits. Wait for READY, send 2–512 bytes. Firmware checks the whole payload before touching NOR. Expect WRITE_OK or Error. Only retry after CRC-protected readback. |
| `CHECK_CRC <offset> <len> <crc>` | Same receiver and checksum as WRITE_CRC. Returns CHECK_OK or Error without calling the NOR driver. |
| `READ_TEST <total> <chunk>` | Benchmark only. Both fields are decimal bytes, chunk is even and at most 8192. Same framing as READ_FULL. |

The device accepts an RX block for 1500 ms after READY. For ambiguous CDC1 writes the host waits 4.5 s, drains stale input, invalidates a partial command with 01 0A (hex), requires Unknown command and renegotiates CDC1. It reads the same block with CRC. Matching data completes the block. Otherwise it allows up to two retries if only 1-to-0 changes are needed and verifies the result. NOR errors, legacy writes and erase requests are never retried. CRC protects the serial exchange. A separate readback is needed to verify memory.

---

## 📋 Command Reference

### 1. `READ_ID`
Read Flash ID via FSMC parallel interface (faster, hardware-specific). Returns extended ID set.

**Request:**
```
READ_ID\r\n
```

**Response (Success):**
```
MM DDDD DDDD DDDD\r\n
```
| Field | Description | Format |
|-------|-------------|--------|
| `MM` | Manufacturer ID (lower byte) | 2-digit hex |
| `DDDD` (×3) | Device ID registers 1/2/3 | 4-digit hex each |

**Example:**
```
C2 22B9 0000 0000\r\n
```

**Response (Error):**
```
ERR\r\n
```

---

### 2. `READ_FULL <bytes>`
Read raw data from Flash memory starting at address `0x00000000`.

**Request:**
```
READ_FULL <bytes>\r\n
```
| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `<bytes>` | decimal uint32 | Number of bytes to read | `1048576` (1 MiB) |

**Protocol Flow:**
```
[Host] → READ_FULL 131072\r\n
[Device] → START_DUMP\r\n
[Device] → <131072 raw bytes>
[Device] → END_DUMP\r\n
```

**Notes:**
- Data is read via 16-bit FSMC bus; transfers are automatically aligned to even addresses.
- Binary payload is sent **immediately** after `START_DUMP\r\n` with no delimiters.
- Host must read exactly `<bytes>` bytes until `END_DUMP\r\n` marker.

---

### 3. `WRITE_BIN <addr> <len>`
Write a block of raw data to Flash memory.
**Request:**
```
WRITE_BIN <addr> <len>\r\n
```
| Parameter | Type | Description | Constraints |
|-----------|------|-------------|-------------|
| `<addr>` | hex uint32 | Start address in Flash memory | Must be even (16-bit aligned) |
| `<len>` | hex uint32 | Number of bytes to write | Even, 2–512 bytes |

**Protocol Flow (Handshake):**
```
[Host] → WRITE_BIN 00004000 0200\r\n
[Device] → READY\r\n
[Host] → <512 raw bytes>
[Device] → WRITE_OK\r\n   (or error response)
```

**Possible Device Responses:**
| Response | Meaning |
|----------|---------|
| `READY\r\n` | Ready to receive binary payload |
| `WRITE_OK\r\n` | Block successfully programmed |
| `Error range` | Invalid command or range |
| `Error RX incomplete or overrun` | Incomplete or oversized payload |
| `Error CRC` | Checked payload failed before programming |
| `Error ERASE_REQUIRED`, `Error VERIFY`, `Error TIMEOUT` | Programming diagnostic with offset and values |

**Critical Host Requirements:**
1. Wait for `READY\r\n` **before** sending binary data.
2. Send **exactly** `<len>` raw bytes (no `\r\n`, no framing).
3. After sending binary, wait for final text response (`WRITE_OK` or error).
4. Do **not** send the next command until the final response is fully received.

---

### 4. `CHIP_ERASE`
Perform a full chip erase operation.

**Request:**
```
CHIP_ERASE\r\n
```

**Response:**
| Response | Meaning |
|----------|---------|
| `Starting chip erase\r\n` | Operation initiated (interim) |
| `ChipErase SUCCESS\r\n` | Erase completed successfully |
| `ChipErase ERROR\r\n` | Erase failed (generic) |
| `ChipErase ERROR - timeout\r\n` | Erase operation timed out |

The host waits 5 seconds for the initial reply and up to 20 minutes plus 5 seconds for completion. Never retry an interrupted erase automatically.

---

### 5. CONFIG

Send `CONFIG <ADDSET> <ADDHLD> <DATAST> <BUSTURN>` with decimal register values in ranges 0–15, 1–15, 1–255 and 0–15 respectively. Require `FSMC timing updated`. See [timings](TIMINGS.md).

### 6. `RESET_FLASH`
Reset Flash memory to Read mode (sends `0xF0` command).

**Request:**
```
RESET_FLASH\r\n
```

**Response:**
```
OK\r\n
```

---

## 🔄 Typical Operation Sequences

### 🔍 Read Chip ID
```
[Host] → READ_ID\r\n
[Device] → 0xC2 0x22B9 0x0000 0x0000\r\n
```

### 📥 Full Dump (128 KB)
```
[Host] → READ_FULL 131072\r\n
[Device] → START_DUMP\r\n
[Device] → <131072 raw bytes>
[Device] → END_DUMP\r\n
```

### 📤 Write 512-Byte Block
```
[Host] → WRITE_BIN 00001000 0200\r\n
[Device] → READY\r\n
[Host] → <512 raw bytes>
[Device] → WRITE_OK\r\n
```

### 🗑️ Erase Chip
```
[Host] → CHIP_ERASE\r\n
[Device] → Starting chip erase\r\n
... (wait up to 1205s) ...
[Device] → ChipErase SUCCESS\r\n
```
