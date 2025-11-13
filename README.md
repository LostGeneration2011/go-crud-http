# CRUD API with Go và Docker

Ứng dụng CRUD đơn giản được viết bằng Go, lưu trữ dữ liệu trong RAM và được đóng gói bằng Docker.

## Mục tiêu
- Thực hành CRUD (Create, Read, Update, Delete) với dữ liệu lưu trong RAM
- Triển khai đóng gói ứng dụng bằng Docker và push image lên Docker Hub

## Cấu trúc dự án

```
exx5/
├── go.mod              # Khai báo module và version Go
├── main.go             # File chính khởi động server
├── Dockerfile          # File build Docker image
├── models/
│   └── item.go         # Định nghĩa cấu trúc dữ liệu Item
├── store/
│   └── store.go        # Quản lý lưu trữ dữ liệu trong RAM
└── handlers/
    └── handlers.go     # Xử lý các HTTP requests
```

## Cấu trúc dữ liệu Item

```go
type Item struct {
    ID          int64  `json:"id"`
    Name        string `json:"name"`
    Description string `json:"description"`
}
```

## API Endpoints

| Phương thức | URL           | Mô tả                    |
|-------------|---------------|--------------------------|
| GET         | /health       | Kiểm tra trạng thái server |
| GET         | /items        | Lấy danh sách items      |
| GET         | /items/{id}   | Lấy chi tiết item        |
| POST        | /items        | Thêm item mới            |
| PUT         | /items/{id}   | Cập nhật item            |
| DELETE      | /items/{id}   | Xoá item                 |

## Chạy ứng dụng Local

### 1. Chạy trực tiếp với Go

```bash
# Chạy ứng dụng
go run main.go

# Server sẽ khởi động tại http://localhost:8080
```

### 2. Build và chạy

```bash
# Build binary
go build -o crud-api

# Chạy binary (Windows)
.\crud-api.exe

# Chạy binary (Linux/Mac)
./crud-api
```

## Chạy với Docker

### 1. Build Docker Image

```bash
# Build image với tag
docker build -t go-crud-http:local .

# Kiểm tra image đã build
docker images | grep go-crud-http
```

### 2. Chạy Container

```bash
# Chạy container (map port 9999:9999)
docker run --rm -p 9999:9999 go-crud-http:local

# Hoặc chạy ở background
docker run -d -p 9999:9999 --name crud-api-container go-crud-http:local

# Xem logs
docker logs crud-api-container

# Dừng container
docker stop crud-api-container
```

**Lưu ý về Dockerfile**:
- Sử dụng `FROM scratch` - image runtime nhỏ nhất (chỉ có binary)
- Không có shell (`sh`, `bash`) nên không thể `docker exec -it` để debug
- Copy CA certificates để hỗ trợ TLS/HTTPS outbound
- `GOOS=linux GOARCH=amd64` cho phép build trên Windows/Mac nhưng tạo binary Linux
- `EXPOSE 9999` chỉ là metadata, port thực tế do code Go quyết định

## Push lên Docker Hub

### 1. Đăng nhập Docker Hub

```bash
docker login -u <username>
# Nhập password khi được yêu cầu
```

### 2. Tag image với Docker Hub username

```bash
# Format: docker tag <image-name> <dockerhub-username>/<image-name>:<tag>
docker tag go-crud-http:local <username>/go-crud-http:1.0.0
```

### 3. Push image lên Docker Hub

```bash
# Push image với tag cụ thể
docker push <username>/go-crud-http:1.0.0

# Có thể push thêm tag latest
docker tag go-crud-http:local <username>/go-crud-http:latest
docker push <username>/go-crud-http:latest
```

### 4. Kiểm tra và Pull từ Docker Hub

```bash
# Pull image từ Docker Hub
docker pull <username>/go-crud-http:1.0.0

# Chạy container từ image đã pull
docker run -d -p 9999:9999 <username>/go-crud-http:1.0.0
```

## Kiểm thử API

### Sử dụng cURL

```bash
# 1. Health check
curl http://localhost:9999/health

# 2. Tạo item mới
curl -X POST http://localhost:9999/items \
  -H "Content-Type: application/json" \
  -d '{"name":"Item 1","description":"Description 1"}'

# 3. Lấy tất cả items
curl http://localhost:9999/items

# 4. Lấy item theo ID
curl http://localhost:9999/items/1

# 5. Cập nhật item
curl -X PUT http://localhost:9999/items/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Item","description":"Updated Description"}'

# 6. Xóa item
curl -X DELETE http://localhost:9999/items/1
```

### Sử dụng PowerShell

```powershell
# 1. Health check
Invoke-RestMethod -Uri http://localhost:9999/health -Method Get

# 2. Tạo item mới
$body = @{
    name = "Item 1"
    description = "Description 1"
} | ConvertTo-Json

Invoke-RestMethod -Uri http://localhost:9999/items -Method Post -Body $body -ContentType "application/json"

# 3. Lấy tất cả items
Invoke-RestMethod -Uri http://localhost:9999/items -Method Get

# 4. Lấy item theo ID
Invoke-RestMethod -Uri http://localhost:9999/items/1 -Method Get

# 5. Cập nhật item
$updateBody = @{
    name = "Updated Item"
    description = "Updated Description"
} | ConvertTo-Json

Invoke-RestMethod -Uri http://localhost:9999/items/1 -Method Put -Body $updateBody -ContentType "application/json"

# 6. Xóa item
Invoke-RestMethod -Uri http://localhost:9999/items/1 -Method Delete
```

### Sử dụng Postman

Có thể import Postman Collection JSON (nếu được cung cấp) để kiểm thử tất cả các endpoints.

## Ghi chú

- Dữ liệu được lưu trữ trong RAM nên sẽ mất khi restart container/server
- Server chạy trên port 9999
- Sử dụng mutex để đảm bảo thread-safe khi truy cập dữ liệu
- Docker image sử dụng `FROM scratch` để tối ưu kích thước (~5-8MB)
- Dockerfile build với `GOOS=linux GOARCH=amd64` hoạt động trên mọi hệ điều hành

## Yêu cầu nộp bài

✅ Mã nguồn đầy đủ trong thư mục `go-crud-http/` (hoặc `exx5/`)
✅ File Dockerfile hoạt động đúng
✅ Ảnh chụp kết quả test bằng Postman
✅ Link Docker Hub chứa image đã push thành công

## Yêu cầu

- Go 1.21 trở lên
- Docker (để build và chạy container)
- Docker Hub account (để push image)
- Postman (để test API)
