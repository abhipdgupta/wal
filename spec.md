# Log format(binary)

```
[Header (21 Bytes)] [Key Payload] [Value Payload]

```
| Field   | Size       | Description |
|---------|------------|-------------|
| CRC     | 4 Bytes    | Checksum of the entry (Header + Key + Value). |
| SeqNum  | 8 Bytes    | New: The unique logical ID (1, 2, 3...) used for versioning and segment deletion. |
| Action  | 1 Byte     | New: 1 = PUT, 0 = DELETE. |
| Key_Sz  | 4 Bytes    | Length of the Key.   |
| Val_Sz  | 4 Bytes    | Length of the Value. |
| Key     | Variable   | The actual key data. |
| Value   | Variable   | The actual value data (Empty if Type is DELETE). |
