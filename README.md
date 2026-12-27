# Lịch âm Việt Nam

Trang lịch tháng dương kèm ngày âm Việt Nam, chạy bằng Go và chỉ dùng thư viện chuẩn. Lịch tính theo múi giờ UTC+7; không cần API, JavaScript hoặc kết nối bên thứ ba.

## Chạy

Yêu cầu Go 1.24 trở lên:

```sh
go run .
```

Mở `http://localhost:8080/` trong trình duyệt. Có thể đổi cổng bằng biến môi trường `PORT`, ví dụ `PORT=3000 go run .`.

- `/`: tháng hiện tại theo giờ Việt Nam.
- `/?year=2025&month=1`: chọn tháng dương lịch (năm 1900–2100).
- Nút ‹, › chuyển tháng; nút **Hôm nay** trở về tháng hiện tại.
- Ngày mùng 1 âm lịch được tô đỏ; tháng âm nhuận có chữ **N**.

## Dùng với iOS Shortcuts

Triển khai server Go lên một máy chủ có **HTTPS** và truy cập được từ iPhone. Tạo Shortcut với hành động **Mở URL (Open URLs)** trỏ tới `https://ten-mien-cua-ban/` để xem tháng hiện tại, hoặc `https://ten-mien-cua-ban/?year=2025&month=1` để xem tháng cụ thể. Nếu muốn truyền tháng động, dùng các biến năm và tháng của Shortcuts để ghép URL. `localhost` trên iPhone không phải máy chủ chạy Go.

## Kiểm thử

```sh
go test ./...
```

Phép tính dựa trên thuật toán thiên văn lịch âm Việt Nam (ngày sóc, kinh độ mặt trời và tháng nhuận) với múi giờ UTC+7. Lịch thiên văn có thể khác lịch công bố tại các thời điểm sát ranh giới ngày; các ngày ngoài khoảng 1900–2100 không được hỗ trợ.
