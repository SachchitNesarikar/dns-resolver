# dns-resolver

A high-performance DNS lookup tool written in Go. Supports concurrent lookups using `unbound` and can preserve input formatting if desired.

## Features

* Concurrent DNS resolution (250 goroutines by default)
* Respects DNS servers from `dns_servers.txt` or defaults to public DNS servers
* Can preserve original input formatting in output using the `-p` flag
* Resolves both IPv4 and IPv6 addresses
* Supports parsing standard DNS responses

## Files

| File              | Description                                                                    |
| ----------------- | ------------------------------------------------------------------------------ |
| `main.go`         | Core DNS resolver and worker logic                                             |
| `dns_parser.go`   | Parses raw DNS response strings                                                |
| `slice_reader.go` | Utilities for reading lines and appending strings                              |
| `build.sh`        | Script to build the project                                                    |
| `deploy.go`       | Deploys the compiled binary to `/usr/local/bin`                                |

---

## Build

Make sure Go modules are enabled:

```bash
export GO111MODULE=on
```

Fetch dependencies:

```bash
go get github.com/miekg/unbound
go get github.com/timtadh/getopt
```

Build the binary using the provided script:

```bash
./build.sh
```

By default, this produces a binary named `bulkdns`. To change the binary name, edit `build.sh` and modify:

```bash
go build -o dns main.go
```

## Usage

### Interactive

```bash
./dns
```

Then type domain names, one per line:

```
google.com
yahoo.com
example.org
```

Press **Ctrl+D** to process the input.

---

### From a file

Create a file with domains:

```bash
echo -e "google.com\nyahoo.com\nexample.org" > domains.txt
```

Run the resolver:

```bash
./dns < domains.txt
```

Preserve original input formatting:

```bash
./dns -p < domains.txt
```

---

### Using custom DNS servers

Create `dns_servers.txt`:

```
8.8.8.8
1.1.1.1
9.9.9.9
```

The program will automatically use these servers instead of defaults.