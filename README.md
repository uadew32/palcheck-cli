# palcheck-cli

`palcheck` answers one question fast: does this candidate read the same after case and punctuation are removed? It is a small Go CLI for cron jobs, shell pipelines, and quick terminal checks.

## quick start

```sh
go build -o palcheck .
./palcheck "A man, a plan, a canal: Panama"
```

```text
"A man, a plan, a canal: Panama" -> palindrome (amanaplanacanalpanama)
```

Arguments are joined with spaces, so quoting is optional for simple phrases. The checker keeps letters and digits, lowercases them, and ignores everything else.

## flags

| flag | default | meaning |
| --- | --- | --- |
| `-quiet` | `false` | print only `yes` or `no` per candidate |
| `-json` | `false` | print newline-delimited JSON records |
| `-stdin` | `false` | read one candidate per line from stdin |
| `-file` | empty | read one candidate per line from a file |

`-stdin` and `-file` are mutually exclusive. Blank lines are skipped in both modes.

## examples

Cron-friendly pipeline:

```sh
printf '%s\n' "No lemon, no melon" "palcheck" | ./palcheck -stdin -quiet
```

```text
yes
no
```

JSON stream:

```sh
./palcheck -json "Racecar"
```

```json
{"input":"Racecar","normalized":"racecar","palindrome":true}
```

Batch file:

```sh
./palcheck -file candidates.txt
```

## exit codes

| code | meaning |
| --- | --- |
| `0` | every candidate is a palindrome |
| `1` | at least one candidate is not a palindrome |
| `2` | bad usage, unreadable file, or write failure |

## development

```sh
go test ./...
go vet ./...
```

No external modules. Clone with `git clone https://github.com/uadew32/palcheck-cli` if you want the latest tree.
