# Kho gói chung VietLang

Kho gói chung của VietLang (giống crates.io của Rust). Mọi người tìm, cài gói bằng tên:

```
vietlang --goi tim thống kê          tìm gói
vietlang --goi thong_tin thong_ke    xem mô tả và các phiên bản
vietlang --goi cai thong_ke          cài bản mới nhất
vietlang --goi cai thong_ke@1.0.0    cài đúng một phiên bản
vietlang --goi cap_nhat              cập nhật gói đã cài lên bản mới nhất
```

Trong chương trình: `nạp "thong_ke"` rồi `thong_ke.trung_bình([1, 2, 3])`.

Trong dự án có `vietlang.json`, gói cài từ kho được ghi vào file dự án kèm mã băm, nên máy khác chạy `vietlang --chay` sẽ cài đúng nội dung đó.

## An toàn

- Gói chỉ tải qua `https://`.
- Mỗi phiên bản ghi sẵn mã băm sha256 trong chỉ mục. Nội dung tải về khác mã băm thì không cài.
- Phiên bản đã đăng không bao giờ đổi nội dung. Muốn sửa thì đăng phiên bản mới.
- Kiểm thử tự động của kho mã VietLang kiểm tra lại mọi mục trong kho (file có đủ, đúng mã băm, đúng cú pháp, kiểm_thử trong gói đều đạt).

## Đăng gói

1. Viết gói là một file `.viet`, nên kèm các khối `kiểm_thử`.
2. Chạy:

   ```
   vietlang --goi dang ten_goi.viet ten_goi 1.0.0 "Mô tả ngắn"
   ```

   Lệnh này kiểm tra cú pháp, chạy các khối `kiểm_thử` (phải đạt hết), tính mã băm rồi tạo sẵn các file trong thư mục `kho_goi_moi/`.
3. Chép các file trong `kho_goi_moi/` vào thư mục `kho_goi/` này, thêm tên gói vào `chi_muc.json` (mô tả và phiên bản mới nhất), rồi gửi yêu cầu gộp (pull request) lên kho mã VietLang.

## Cấu trúc

```
chi_muc.json                  danh sách gói: tên, mô tả, phiên bản mới nhất
chi_muc/<tên>.json            các phiên bản của một gói: số, nguồn (https), sha256
goi/<tên>/<phiên_bản>.viet    nội dung từng phiên bản
```

Dùng kho khác (ví dụ kho riêng của công ty): đặt biến môi trường `VIETLANG_KHO` là địa chỉ `https://` của thư mục kho.
