# Chính sách bảo mật

## Phiên bản được hỗ trợ

Chỉ phiên bản mới nhất trong mục **Releases** được sửa lỗi bảo mật.

## Báo lỗ hổng

Vui lòng **không** mở Issue công khai cho lỗ hổng bảo mật.

Hãy báo riêng qua GitHub: vào tab **Security** của kho này, chọn **Report a vulnerability**. Hãy ghi:

- Phiên bản VietLang (`vietlang --phien-ban`) và hệ điều hành.
- Đoạn mã `.viet` ngắn nhất gây ra lỗi.
- Điều kẻ xấu có thể làm được (đọc file, chạy lệnh, làm sập chương trình…).

Tác giả sẽ trả lời trong vòng 7 ngày và báo khi nào có bản sửa. Người báo sẽ được ghi tên trong ghi chú phát hành nếu muốn.

## Phạm vi

VietLang chạy chương trình `.viet` với **toàn quyền** của người dùng, giống Python hay Node. Một chương trình `.viet` thông thường được phép đọc/ghi file, chạy lệnh, dùng mạng và gọi DLL; đó không phải lỗ hổng.

Muốn chạy mã của người khác mà chưa tin, hãy dùng chế độ an toàn:

```
vietlang --an-toan chuong_trinh.viet
```

Được tính là lỗ hổng:

- Mã chạy ở `--an-toan` mà vẫn ghi file, chạy lệnh, dùng mạng, gọi DLL hoặc đọc file ngoài thư mục của nó.
- Gói cài bằng `--goi cai` bị sửa mà `nạp` vẫn chạy không báo lỗi.
- Máy chủ HTTP viết bằng VietLang để lộ mã nguồn hay thông tin lỗi ra trình duyệt.
- Dữ liệu đầu vào (JSON, mã nguồn, yêu cầu HTTP) làm trình thông dịch sập hẳn thay vì báo lỗi tiếng Việt.

## Kiểm tra bản tải về

Mỗi bản phát hành có file `SHA256SUMS.txt` và chứng nhận nguồn gốc bản dựng (build provenance) của GitHub. Kiểm tra trên Windows:

```
certutil -hashfile vietlang-<phiên bản>-windows.zip SHA256
```

So với dòng tương ứng trong `SHA256SUMS.txt`. Nếu có GitHub CLI:

```
gh attestation verify vietlang-<phiên bản>-windows.zip --repo lehaidangofficial-dotcom/VietLang
```
