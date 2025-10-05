# FRP Client - TCP Only Version

Đây là phiên bản tối ưu của FRP Client chỉ hỗ trợ TCP proxy, đã loại bỏ tất cả các tính năng khác như UDP, HTTP, HTTPS, STCP, XTCP, SUDP, TCPMux và plugin system.

## Tính năng

- ✅ **TCP Proxy Only** - Chỉ hỗ trợ kết nối TCP
- ✅ **Command Line Interface** - Giao diện dòng lệnh đơn giản
- ✅ **Config File Support** - Hỗ trợ file cấu hình TOML
- ✅ **Authentication** - Xác thực bằng token
- ✅ **TLS Encryption** - Mã hóa kết nối
- ✅ **Health Checking** - Kiểm tra sức khỏe kết nối
- ✅ **Admin API** - API quản trị

## Cài đặt

<<<<<<< HEAD
1. Tải file `frpc-tcp-only.exe` (15.9MB)
=======
1. Tải file `frpc.exe` (15.9MB)
>>>>>>> 822d074 (update RÉADME)
2. Đặt vào thư mục mong muốn
3. Tạo file config `frpc.toml`

## Cách sử dụng

### 1. Chạy với config file

```bash
# Sử dụng file config mặc định
<<<<<<< HEAD
.\frpc-tcp-only.exe -c frpc.toml

# Sử dụng file config tùy chỉnh
.\frpc-tcp-only.exe -c path\to\your\config.toml
```

### 2. Chạy với command line

```bash
# TCP proxy đơn giản
.\frpc-tcp-only.exe tcp -s server.com -P 7000 -l 8080 -r 8080 -t your_token

# Với TLS
.\frpc-tcp-only.exe tcp -s server.com -P 7000 -l 8080 -r 8080 -t your_token --tls_enable

# Với compression
.\frpc-tcp-only.exe tcp -s server.com -P 7000 -l 8080 -r 8080 -t your_token --use_compression
```

### 3. Xem help

```bash
# Help chung
.\frpc-tcp-only.exe --help

# Help cho TCP command
.\frpc-tcp-only.exe tcp --help

# Verify config file
.\frpc-tcp-only.exe verify -c frpc.toml
```
=======
.\frpc.exe -c frpc.toml

# Sử dụng file config tùy chỉnh
.\frpc.exe -c path\to\your\config.toml
>>>>>>> 822d074 (update RÉADME)

## Cấu hình

### File config mẫu (frpc.toml)

```toml
# Server Configuration
<<<<<<< HEAD
serverAddr = "your_server.com"
serverPort = 7000

# Authentication
auth.token = "your_auth_token"

# Logging
log.level = "info"
log.to = "console"

# Transport
transport.protocol = "tcp"
transport.tls.enable = true

# TCP Proxies
[[proxies]]
name = "web_server"
type = "tcp"
localIP = "127.0.0.1"
localPort = 80
remotePort = 8080

[[proxies]]
name = "ssh_tunnel"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 2222
=======
serverAddr = "38.60.253.199" # FRPS IP address 
serverPort = 7000  # FRPS Listening Port to connect 

[[proxies]]
name = "plugin_socks5"
type = "tcp"
remotePort = 1080  # Socks5 proxy port to open 

[proxies.plugin]
type = "socks5"
>>>>>>> 822d074 (update RÉADME)
```

### Các field cấu hình chính

#### Server
- `serverAddr`: Địa chỉ server FRPS
- `serverPort`: Port server FRPS (mặc định: 7000)

#### Authentication
- `auth.token`: Token xác thực (bắt buộc)

#### Logging
- `log.level`: Mức độ log (debug, info, warn, error)
- `log.to`: Đích log (console hoặc file path)

#### Transport
- `transport.protocol`: Giao thức (tcp, kcp, quic, websocket, wss)
- `transport.tls.enable`: Bật TLS encryption

#### Proxy
- `name`: Tên proxy (duy nhất)
- `type`: Loại proxy (chỉ hỗ trợ "tcp")
- `localIP`: IP local để kết nối
- `localPort`: Port local để kết nối
- `remotePort`: Port remote trên server

## Ví dụ sử dụng
<<<<<<< HEAD

### 1. Expose web server local ra ngoài

```toml
[[proxies]]
name = "my_website"
type = "tcp"
localIP = "127.0.0.1"
localPort = 3000
remotePort = 8080
```

### 2. SSH tunnel

```toml
[[proxies]]
name = "ssh_access"
type = "tcp"
localIP = "127.0.0.1"
localPort = 22
remotePort = 2222
```

### 3. Database access

```toml
[[proxies]]
name = "mysql_db"
type = "tcp"
localIP = "127.0.0.1"
localPort = 3306
remotePort = 3306
```

=======
>>>>>>> 822d074 (update RÉADME)
## Troubleshooting

### Lỗi thường gặp

1. **"cannot unmarshal object into Go struct field"**
   - Kiểm tra file config có field không hỗ trợ
   - Sử dụng `verify` command để kiểm tra syntax

2. **"connect to server error: dial tcp"**
   - Kiểm tra server có đang chạy không
   - Kiểm tra địa chỉ và port server
   - Kiểm tra firewall

3. **"login to the server failed"**
   - Kiểm tra token authentication
   - Kiểm tra server có chấp nhận kết nối không

### Debug

```bash
# Chạy với log level debug
<<<<<<< HEAD
.\frpc-tcp-only.exe -c frpc.toml --log_level debug

# Verify config trước khi chạy
.\frpc-tcp-only.exe verify -c frpc.toml
=======
.\frpc.exe -c frpc.toml --log_level debug

# Verify config trước khi chạy
.\frpc.exe verify -c frpc.toml
>>>>>>> 822d074 (update RÉADME)
```

## So sánh với phiên bản gốc

| Tính năng | Gốc | TCP Only |
|-----------|-----|----------|
| TCP Proxy | ✅ | ✅ |
| UDP Proxy | ✅ | ❌ |
| HTTP Proxy | ✅ | ❌ |
| HTTPS Proxy | ✅ | ❌ |
| STCP | ✅ | ❌ |
| XTCP | ✅ | ❌ |
| SUDP | ✅ | ❌ |
| TCPMux | ✅ | ❌ |
| Plugin System | ✅ | ❌ |
| Visitor | ✅ | ❌ |
| File Size | ~50MB | ~16MB |

## Lợi ích

- **Nhẹ hơn**: Giảm 70% kích thước file
- **Đơn giản hơn**: Ít phức tạp, dễ sử dụng
- **Bảo mật hơn**: Ít attack surface
- **Ổn định hơn**: Ít bug, ít lỗi
- **Nhanh hơn**: Ít overhead, tối ưu cho TCP

## Hỗ trợ

Nếu gặp vấn đề, hãy:
1. Kiểm tra log với `--log_level debug`
2. Verify config file với `verify` command
3. Kiểm tra kết nối mạng đến server
4. Đảm bảo server FRPS đang chạy và accessible


