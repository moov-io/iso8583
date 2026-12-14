# Sample messages

These files are sample ISO 8583 messages for the `iso8583` CLI. The README uses them in the `describe` examples. Both files have MTI `0100` and the same three fields:

| Field | Value |
| ----- | ----- |
| 2 (Primary Account Number) | `4242424242424242` |
| 3 (Processing Code) | `123456` |
| 4 (Transaction Amount) | `100` |

The tests in [cmd/iso8583/samples_test.go](../cmd/iso8583/samples_test.go) make sure that the files agree with the steps below.

## msg.bin (`87ascii`)

`msg.bin` is the packed message for `specs.Spec87ASCII`. This program makes it:

```go
msg := iso8583.NewMessage(specs.Spec87ASCII)
msg.MTI("0100")
msg.Field(2, "4242424242424242")
msg.Field(3, "123456")
msg.Field(4, "100")

packed, err := msg.Pack()
if err != nil {
	// handle error
}

err = os.WriteFile("testdata/msg.bin", packed, 0o644)
```

Use it with the CLI:

```
iso8583 describe testdata/msg.bin
```

## msg-87hex.txt (`87hex`)

`msg-87hex.txt` is the same message for `specs.Spec87Hex`. In this format, the message is ASCII hex text:

| Part | Hex text | Meaning |
| ---- | -------- | ------- |
| MTI | `30313030` | hex codes of `0100` |
| Bitmap | `7000000000000000` | fields 2, 3 and 4 are present |
| Field 2 length | `0010` | 16 characters, as a hex number of 4 characters (field 2 is an LL field) |
| Field 2 | `34323432343234323432343234323432` | hex codes of `4242424242424242` |
| Field 3 | `313233343536` | hex codes of `123456` |
| Field 4 | `303030303030303030313030` | hex codes of `000000000100` (the spec pads the amount to 12 digits) |

This command makes the file:

```
printf '%s' 30313030 7000000000000000 0010 34323432343234323432343234323432 313233343536 303030303030303030313030 > testdata/msg-87hex.txt
```

Use it with the CLI:

```
iso8583 describe -spec 87hex testdata/msg-87hex.txt
```
