# Lộ trình: đưa những gì Rust có vào VietLang

Mục tiêu: VietLang có dần các điểm mạnh của Rust (bắt lỗi trước khi chạy, xử lý lỗi rõ ràng, chạy nhanh, đa luồng an toàn), nhưng **vẫn dễ học** và **mã cũ vẫn chạy**: mọi tính năng mới đều tùy chọn.

## So sánh VietLang 1.3 với Rust

| Rust có | VietLang 1.3 | Ghi chú |
|---|---|---|
| Kiểu tĩnh, báo lỗi sai kiểu trước khi chạy | Chưa | **Giai đoạn 1 (đã làm, bản 1.4):** khai báo kiểu tùy chọn + kiểm tra trước khi chạy |
| Nhiều kiểu số (`i8`…`i64`, `f32`, `f64`) | Có | `nguyên8`…`nguyên64`, `thực32`, `thực64`, mảng số, số nguyên lớn |
| `Option<T>` (giá trị có thể rỗng) | **Có** | `T?`, toán tử `??` và `?` (giai đoạn 2) |
| `Result<T, E>` và toán tử `?` | **Có** | `Kết_quả`, `thành_công` / `thất_bại`, `?` (giai đoạn 2) |
| `enum` + `match` có tách dữ liệu | **Có** | `kiểu_liệt_kê`, `khớp`, báo thiếu trường hợp trước khi chạy (giai đoạn 2) |
| Biến bất biến mặc định (`let` / `let mut`) | Một phần | `hằng` không gán lại được (giai đoạn 2); biến thường vẫn gán lại được để mã cũ chạy |
| `trait` và generic | **Có** | `giao_diện`, `thực_hiện`, hàm mặc định, hàm tổng quát `[T: Ràng_buộc]` (giai đoạn 3) |
| Cargo: kiểm thử tích hợp, định dạng mã, quản lý thư viện | Có | `kiểm_thử`, `--kiem-thu`, `--dinh-dang`, `vietlang.json` (giai đoạn 4) |
| FFI gọi thư viện C | **Có** | `hàm_c` có kiểu (số thực, chuỗi, struct theo giá trị và con trỏ), hàm gọi lại, Windows / Linux / macOS (giai đoạn 5) |
| Đa luồng thật, an toàn dữ liệu | **Có** | `luồng_riêng`, `song_song` chạy trên mọi lõi CPU; mỗi luồng giữ bản sao dữ liệu, dùng chung qua `kênh`, `số_chung`, `dữ_liệu_chung`; báo lỗi trước khi chạy khi luồng gán biến ngoài (giai đoạn 6) |
| Dịch ra mã máy, chạy nhanh như C | Chưa | Hiện là bộ thông dịch, tốc độ cỡ Python. Giai đoạn 7 |
| An toàn bộ nhớ | **Có** | VietLang dùng bộ dọn rác và kiểm tra chỉ số, nên không có lỗi tràn bộ nhớ, con trỏ treo (trừ khi gọi DLL) |
| Quyền sở hữu và mượn (borrow checker) | Không làm | Lý do bên dưới |

## Các giai đoạn

**1. Kiểu dữ liệu chặt (đã làm, bản 1.4).** `đặt x: nguyên = 1`, `hàm f(a: số): chuỗi`, `danh_sách[số]`, `từ_điển[chuỗi, số]`, `chuỗi?`, `số | chuỗi`, tên lớp làm kiểu. Báo lỗi chắc chắn sai **trước khi chạy**, kiểm tra tiếp **lúc chạy**. Lệnh `--kiem-tra`. Chi tiết: mục 13.9 trong `DacTa_VietLang.md`.

**2. Xử lý lỗi và rẽ nhánh kiểu Rust (đã làm).**
- `kiểu_liệt_kê` (enum) có dữ liệu kèm theo và phương thức, và `khớp … trường_hợp` tách dữ liệu ra (như `match`), có khoảng `1 đến 9`, nhiều mẫu, `_`, điều kiện `nếu`.
- `Kết_quả` gồm `thành_công(giá_trị)` / `thất_bại(lỗi)` (không dùng tên `lỗi` vì đã là hàm có sẵn), toán tử `?` để trả lỗi lên hàm gọi, `??` lấy giá trị thay thế. Bộ kiểm tra báo lỗi khi `khớp` chưa xét hết trường hợp.
- `hằng x = 1`: không gán lại được.
Chi tiết: mục 13.10 trong `DacTa_VietLang.md`.

**3. Giao diện chung và kiểu tổng quát (đã làm).** `giao_diện` (như `trait`) có hàm bắt buộc và hàm mặc định, giao diện kế thừa giao diện; lớp và kiểu liệt kê khai báo `thực_hiện` thì bộ kiểm tra bắt đủ hàm, đúng số tham số. Hàm tổng quát `hàm lớn_nhất[T](ds: danh_sách[T]): T`, có ràng buộc `[T: Hình_học]`. `thêm(ds, x)`, `chèn`, `ds[i] = x` kiểm tra theo kiểu phần tử. Chi tiết: mục 13.11 trong `DacTa_VietLang.md`.

**4. Bộ công cụ như Cargo (đã làm).** Khối `kiểm_thử "tên" … hết` với `khẳng_định_bằng`… và lệnh `--kiem-thu` (như `cargo test`); `--dinh-dang` tự sắp lề mã (như `cargo fmt`); `--tao-du-an`, `--chay` và file `vietlang.json` ghi thư viện dùng kèm, khóa bằng mã băm sha256 (như `Cargo.toml` + `Cargo.lock`). Kho thư viện chung trên mạng cần chỗ lưu trữ: bạn quyết sau. Chi tiết: mục 13.12 trong `DacTa_VietLang.md`.

**5. Gọi thư viện C đầy đủ (đã làm).** `hàm_c(thư_viện, "tên", [kiểu], kiểu_trả_về)` có tham số và kết quả số thực, chuỗi, cấu trúc (`cấu_trúc_c`, truyền theo giá trị hoặc con trỏ, lồng nhau, có mảng), hàm gọi lại (`gọi_lại`, kể cả khi C gọi từ luồng khác). Chạy trên Windows, Linux, macOS mà không cần trình biên dịch C; kiểm tra tự động trên cả ba hệ điều hành. Chi tiết: mục 13.3 trong `DacTa_VietLang.md`.

**6. Đa luồng thật (đã làm).** `luồng_riêng` và `song_song` chạy song song thật trên mọi lõi CPU, không có khóa toàn cục (máy 4 lõi: nhanh hơn chạy lần lượt 3 đến 4 lần). An toàn theo cách của Rust: mỗi luồng làm việc trên bản sao dữ liệu của mình (như quy tắc `Send`), dùng chung qua `kênh`, `khóa_luồng`, `số_chung` (như `AtomicI64`), `dữ_liệu_chung` (như `Mutex<T>`). Bộ kiểm tra báo lỗi trước khi chạy khi hàm chạy trong luồng riêng gán biến ở ngoài. `luồng(...)` cũ vẫn giữ nguyên. Chi tiết: mục 13.13 trong `DacTa_VietLang.md`.

**7. Dịch ra mã máy (khó nhất, lớn nhất).** Bước 1: chuyển sang máy ảo bytecode (nhanh hơn vài lần). Bước 2: mã có khai báo kiểu đầy đủ được dịch ra mã máy, tạo `.exe` chạy nhanh gần Rust/Go. Giai đoạn 1 là nền móng cho bước này: có kiểu thì mới dịch ra mã máy nhanh được.

## Vì sao không làm "quyền sở hữu và mượn" giống hệt Rust

Đây là phần khó học nhất của Rust. Rust cần nó vì Rust không có bộ dọn rác. VietLang đã an toàn bộ nhớ nhờ bộ dọn rác, nên thêm phần này chỉ làm ngôn ngữ khó hơn mà không an toàn hơn. Thay vào đó VietLang lấy phần có ích cho người viết mã: biến `hằng` (giai đoạn 2) và luật an toàn giữa các luồng (giai đoạn 6).
