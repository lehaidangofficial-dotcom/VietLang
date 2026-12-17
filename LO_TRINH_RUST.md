# Lộ trình: đưa những gì Rust có vào VietLang

Mục tiêu: VietLang có dần các điểm mạnh của Rust (bắt lỗi trước khi chạy, xử lý lỗi rõ ràng, chạy nhanh, đa luồng an toàn), nhưng **vẫn dễ học** và **mã cũ vẫn chạy**: mọi tính năng mới đều tùy chọn.

## So sánh VietLang 1.3 với Rust

| Rust có | VietLang 1.3 | Ghi chú |
|---|---|---|
| Kiểu tĩnh, báo lỗi sai kiểu trước khi chạy | Chưa | **Giai đoạn 1 (đã làm, bản 1.4):** khai báo kiểu tùy chọn + kiểm tra trước khi chạy |
| Nhiều kiểu số (`i8`…`i64`, `f32`, `f64`) | Có | `nguyên8`…`nguyên64`, `thực32`, `thực64`, mảng số, số nguyên lớn |
| `Option<T>` (giá trị có thể rỗng) | Một phần | Bản 1.4 có `T?`. Giai đoạn 2 thêm toán tử xử lý rỗng |
| `Result<T, E>` và toán tử `?` | Chưa | Hiện dùng `thử … bắt`. Giai đoạn 2 |
| `enum` + `match` có tách dữ liệu | Chưa | Có `chọn / trường_hợp` đơn giản. Giai đoạn 2 |
| Biến bất biến mặc định (`let` / `let mut`) | Chưa | Giai đoạn 2: thêm `hằng` |
| `trait` và generic | Chưa | Có lớp, kế thừa. Giai đoạn 3 |
| Cargo: kiểm thử tích hợp, định dạng mã, quản lý thư viện | Một phần | Có `--goi`. Giai đoạn 4 |
| FFI gọi thư viện C | Một phần | Chỉ Windows, chỉ tham số nguyên / con trỏ. Giai đoạn 5 |
| Đa luồng thật, an toàn dữ liệu | Một phần | Có luồng, kênh, khóa nhưng có khóa toàn cục (giống Python). Giai đoạn 6 |
| Dịch ra mã máy, chạy nhanh như C | Chưa | Hiện là bộ thông dịch, tốc độ cỡ Python. Giai đoạn 7 |
| An toàn bộ nhớ | **Có** | VietLang dùng bộ dọn rác và kiểm tra chỉ số, nên không có lỗi tràn bộ nhớ, con trỏ treo (trừ khi gọi DLL) |
| Quyền sở hữu và mượn (borrow checker) | Không làm | Lý do bên dưới |

## Các giai đoạn

**1. Kiểu dữ liệu chặt (đã làm, bản 1.4).** `đặt x: nguyên = 1`, `hàm f(a: số): chuỗi`, `danh_sách[số]`, `từ_điển[chuỗi, số]`, `chuỗi?`, `số | chuỗi`, tên lớp làm kiểu. Báo lỗi chắc chắn sai **trước khi chạy**, kiểm tra tiếp **lúc chạy**. Lệnh `--kiem-tra`. Chi tiết: mục 13.9 trong `DacTa_VietLang.md`.

**2. Xử lý lỗi và rẽ nhánh kiểu Rust (vừa).**
- `kiểu_liệt_kê` (enum) có dữ liệu kèm theo, và `khớp … trường_hợp` tách dữ liệu ra (như `match`).
- `Kết_quả` gồm `ổn(giá_trị)` / `lỗi(…)`, toán tử `?` để trả lỗi lên hàm gọi, bộ kiểm tra nhắc khi quên xử lý lỗi.
- `hằng x = 1`: không gán lại được.

**3. Giao diện chung và kiểu tổng quát (vừa).** `giao_diện` (như `trait`): lớp khai báo `thực_hiện` thì bộ kiểm tra bắt đủ phương thức. Hàm tổng quát `hàm lớn_nhất[T](ds: danh_sách[T]): T`. Kiểm tra `thêm(ds, x)` theo kiểu phần tử.

**4. Bộ công cụ như Cargo (dễ, làm nhanh được).** Khối `kiểm_thử "tên" … hết` và lệnh `--kiem-thu`; `--dinh-dang` để tự sắp đẹp mã; file dự án `vietlang.json` ghi thư viện dùng kèm và khóa phiên bản. Kho thư viện chung trên mạng cần chỗ lưu trữ: bạn quyết sau.

**5. Gọi thư viện C đầy đủ (vừa, phải thử trên từng hệ điều hành).** Tham số số thực, hàm gọi ngược (callback), cấu trúc (struct); thêm Linux (`.so`) và macOS.

**6. Đa luồng thật (khó).** Bỏ khóa toàn cục để các luồng tính toán song song thật. Giữ an toàn theo cách của Rust nhưng đơn giản hơn: giữa các luồng chỉ gửi giá trị qua `kênh` hoặc dùng biến `hằng`; bộ kiểm tra báo lỗi khi hai luồng cùng sửa một biến mà không có khóa.

**7. Dịch ra mã máy (khó nhất, lớn nhất).** Bước 1: chuyển sang máy ảo bytecode (nhanh hơn vài lần). Bước 2: mã có khai báo kiểu đầy đủ được dịch ra mã máy, tạo `.exe` chạy nhanh gần Rust/Go. Giai đoạn 1 là nền móng cho bước này: có kiểu thì mới dịch ra mã máy nhanh được.

## Vì sao không làm "quyền sở hữu và mượn" giống hệt Rust

Đây là phần khó học nhất của Rust. Rust cần nó vì Rust không có bộ dọn rác. VietLang đã an toàn bộ nhớ nhờ bộ dọn rác, nên thêm phần này chỉ làm ngôn ngữ khó hơn mà không an toàn hơn. Thay vào đó VietLang lấy phần có ích cho người viết mã: biến `hằng` (giai đoạn 2) và luật an toàn giữa các luồng (giai đoạn 6).
