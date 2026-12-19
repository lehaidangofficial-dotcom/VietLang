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
| Dịch ra mã máy, chạy nhanh như C | **Một phần** | Hàm tính toán số được dịch ra mã máy x86-64 lúc chạy: nhanh hơn trước 30 đến 60 lần, chậm hơn Rust 1,6 đến 3 lần (giai đoạn 7). Chỉ trên Windows và Linux 64 bit (Intel/AMD); hàm dùng chuỗi, danh sách, lớp vẫn thông dịch |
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

**7. Dịch ra mã máy (đã làm phần lõi).** Hàm chỉ tính toán trên số nguyên, số thực, đúng/sai (biến cục bộ, `nếu`, `khi`, `lặp`, gọi hàm, đệ quy) được dịch thẳng ra mã máy x86-64 ngay lúc chạy, lần gọi đầu tiên, không cần trình biên dịch C. Biến hay dùng trong vòng lặp được đặt vào thanh ghi CPU. Kết quả giống hệt bộ thông dịch: tràn số vẫn tự chuyển sang số nguyên lớn, chia cho 0 vẫn báo lỗi đúng dòng, Ctrl+C vẫn dừng được, vòng lặp vô hạn trong luồng riêng vẫn dừng được. Khi gặp trường hợp mã máy không xử lý (ví dụ số vượt 64 bit), hàm tự quay lại chạy bằng bộ thông dịch. Tắt bằng `--khong-jit` hoặc biến môi trường `VIETLANG_JIT=0`.

Đo trên máy chủ 4 lõi Xeon 2,3 GHz, file `vi_du/do_toc_do.viet` so với bản Rust `cong_cu/do_toc_do/do_toc_do.rs` dịch bằng `rustc -O`:

| Bài | VietLang mới | Rust | VietLang cũ (`--khong-jit`) |
|---|---|---|---|
| fib(32), đệ quy | 16 ms | 5 ms | 465 ms |
| tổng 100 triệu số | 265 ms | 170 ms | 5419 ms |
| tính số pi, 100 triệu bước | 186 ms | 105 ms | 11049 ms |
| đếm số nguyên tố đến 2 triệu | 475 ms | 290 ms | 14330 ms |
| tập Mandelbrot 600×600 | 60 ms | 24 ms | 2847 ms |

Vậy hàm tính toán số giờ nhanh hơn trước 30 đến 60 lần, chậm hơn Rust khoảng 1,6 đến 3 lần.

Chưa làm (bước sau): hàm có chuỗi, danh sách, từ điển, lớp, `thử … bắt` vẫn chạy bằng bộ thông dịch; mã máy chỉ có trên Windows và Linux 64 bit (Intel/AMD), macOS và máy ARM vẫn thông dịch; `--dong-goi` vẫn gói bộ thông dịch chứ chưa tạo `.exe` toàn mã máy như Rust.

**8. Tăng tốc đối tượng, lời gọi phương thức, từ điển (đã làm).** Thuộc tính đối tượng xếp theo hình dạng (giống "hidden class" của V8) cùng bộ nhớ đệm tại từng chỗ đọc / gán `p.x`; gọi phương thức và tạo đối tượng không qua giá trị trung gian; từ điển khóa chuỗi hoặc khóa số nguyên dùng bảng băm riêng. Mã cũ không phải sửa, kết quả giữ nguyên. Chi tiết: mục 13.15 trong `DacTa_VietLang.md`.

Đo mã thường (không phải chỉ tính số) bằng `vi_du/do_toc_do_chung.viet`, bản Rust `cong_cu/do_toc_do/do_toc_do_chung.rs` dịch bằng `rustc -O`, cùng máy như trên, lấy lần nhanh nhất trong 5 lần chạy:

| Bài (1 triệu lần) | VietLang 1.5 | VietLang mới | Rust |
|---|---|---|---|
| danh sách: thêm, đọc, sắp xếp | 261 ms | 247 ms | 23 ms |
| từ điển khóa chuỗi | 288 ms | 265 ms | 53 ms |
| chuỗi: đổi số thành chuỗi, nối | 234 ms | 223 ms | 58 ms |
| đối tượng: gọi phương thức, tạo đối tượng mới | 621 ms | 259 ms | 8 ms |
| cây nhị phân sâu 18 (đệ quy, danh sách) | 121 ms | 114 ms | 20 ms |

Mã thường vẫn chạy bằng bộ thông dịch nên còn chậm hơn Rust nhiều (4 đến 30 lần); bước tiếp theo là đưa danh sách số vào phần dịch ra mã máy.

**9. Mảng số và danh sách số chạy bằng mã máy (đã làm).** Hàm đọc, ghi `mảng_số` (mọi kiểu phần tử) và đọc danh sách số giờ cũng được dịch ra mã máy, cùng `độ_dài`, `căn`, `tuyệt_đối`; phép chia cho hằng số được thay bằng phép nhân. Lỗi chỉ số, đổi kiểu khi gán giữ nguyên như trước; khi phải quay về bộ thông dịch, các phần tử đã gán được trả lại giá trị cũ. Chi tiết: mục 13.16 trong `DacTa_VietLang.md`.

Đo bằng `vi_du/do_toc_do_mang.viet`, bản Rust `cong_cu/do_toc_do/do_toc_do_mang.rs` (`rustc -O`), cùng máy, lần nhanh nhất trong 6 lần chạy:

| Bài | VietLang 1.5 | VietLang mới | Rust |
|---|---|---|---|
| sàng số nguyên tố đến 10 triệu | 2444 ms | 79 ms | 46 ms |
| nhân ma trận 200×200 | 1473 ms | 20 ms | 3 ms |
| cộng danh sách 1 triệu số, 10 lượt | 594 ms | 59 ms | 14 ms |
| đếm tần suất 10 triệu số | 1689 ms | 72 ms | 11 ms |

Chưa làm: gán vào danh sách, tạo mảng mới trong hàm, chuỗi, từ điển và lớp vẫn chạy bằng bộ thông dịch.

**10. Bớt việc thừa ở mã thường (đã làm một phần).** `thêm` vào danh sách lớn cấp thêm 1,5 lần thay vì khoảng 1,25 lần (bài nối chuỗi nhanh hơn khoảng 30%, bài danh sách số nhanh hơn khoảng 20%); hàm không dịch được ra mã máy được đánh dấu ngay lần gọi đầu. Đo kỹ thì phần lớn thời gian còn lại của mã thường nằm ở việc mỗi giá trị là một ô nhớ riêng và bộ dọn bộ nhớ của Go phải quét chúng; muốn gần Rust ở chuỗi, danh sách, đối tượng thì phải đổi cách lưu giá trị trong lõi (việc lớn, làm sau).

**11. Âm thanh (đã làm).** `đọc_wav`, `ghi_wav`, `thông_tin_wav`, `phát_mẫu`: đọc, ghi WAV mọi định dạng thường gặp (kể cả 24 bit, số thực, RF64 trên 4 GB), phát ra loa trên Windows và Linux. Mẫu nằm trong `mảng_số` nên hàm xử lý âm thanh viết bằng VietLang được dịch ra mã máy: đọc, ghi file nhanh ngang Rust, lọc và nén chậm hơn Rust 2 đến 4 lần, nhanh hơn thông dịch 40 đến 50 lần. Chi tiết và số đo: mục 13.17 trong `DacTa_VietLang.md`.

**12. Số thực nằm trong thanh ghi số thực (đã làm).** Mã máy giữ tối đa 10 biến số thực mỗi hàm thẳng trong thanh ghi xmm6 đến xmm15 và kết quả tạm trong xmm3 đến xmm5, không còn chép qua lại thanh ghi thường hay ngăn xếp ở mỗi phép tính. Cùng máy, lần nhanh nhất trong 5 lần chạy:

| Bài | Trước | Bây giờ | Rust |
|---|---|---|---|
| tập Mandelbrot 600×600 | 58 ms | 29 ms | 23 ms |
| tính số pi, 100 triệu bước | 181 ms | 157 ms | 103 ms |
| lọc âm thanh biquad, 60 giây nổi | 37 ms | 27 ms | 17 ms |

**13. Viết lại lõi, bước 1: danh sách số lưu thẳng số (đã làm).** Danh sách chỉ gồm số nguyên (hoặc chỉ gồm số thực) giờ lưu thẳng dãy số, không bọc mỗi số thành một ô nhớ riêng; gặp phần tử khác loại thì tự chuyển sang cách lưu chung, chương trình không thấy khác gì. Mã máy đọc, ghi, `thêm` phần tử thẳng vào dãy số. Vòng lặp `lặp ... từ ... đến` chạy nhiều lần giờ được dịch riêng ra mã máy kể cả khi cả hàm không dịch được (hàm có tạo danh sách, gọi `sắp_xếp`, `in`...). `sắp_xếp` danh sách số nguyên dùng sắp xếp theo cơ số; `dải`, `đảo`, `tổng`, `lớn_nhất`, `nhỏ_nhất`, `chứa`, so sánh bằng làm thẳng trên dãy số. Cùng máy, lần nhanh nhất trong 7 lần chạy (`vi_du/do_toc_do_chung.viet`):

| Bài | VietLang 1.7 | Bây giờ | Rust |
|---|---|---|---|
| danh sách 1 triệu số: thêm, cộng, sắp xếp | 223 ms | 16 ms | 22 ms |

**14. Viết lại lõi, bước 2: chuỗi (đã làm).** `s[i]`, `s[a:b]`, `độ_dài(s)` không còn đếm lại từ đầu chuỗi mỗi lần (chuỗi ASCII đọc thẳng theo byte, chuỗi có dấu nhớ mốc mỗi 64 ký tự); `s = s + x` lặp nhiều lần ghi tiếp vào chỗ trống sau chuỗi thay vì chép lại cả chuỗi; chuỗi ngắn và phần đầu chuỗi cấp theo lô; `nối` chép một lần; danh sách được `thêm` ở mỗi lần lặp được cấp sẵn chỗ. Cùng máy, lần nhanh nhất:

| Bài | VietLang 1.7 | Bây giờ | Rust |
|---|---|---|---|
| tạo 1 triệu chuỗi số rồi nối (`do_toc_do_chung`) | 174 ms | 118 ms | 57 ms |
| từ điển 1 triệu lần với khóa chuỗi | 259 ms | 207 ms | 52 ms |
| đi qua chuỗi 200 nghìn ký tự bằng chỉ số | 24 233 ms | 18 ms | |
| `s = s + x` 200 nghìn lần | 6 142 ms | 22 ms | |

Đối tượng, từ điển là các bước tiếp theo.

**15. Kho gói chung (đã làm).** Giống crates.io: thư mục `kho_goi/` trong kho mã VietLang là chỉ mục gói; `vietlang --goi tim`, `--goi thong_tin`, `--goi cai <tên>[@phiên_bản]`, `--goi dang`. Mỗi phiên bản khóa mã băm sha256, chỉ tải qua https, phiên bản đã đăng không đổi được; kiểm thử tự động kiểm lại cả kho. Chi tiết: mục 13.20 trong `DacTa_VietLang.md`.

**16. Giao diện cửa sổ trên Linux và macOS (đã làm).** Chương trình giao diện viết cho Windows chạy nguyên như vậy trên Linux (GTK 3) và macOS (Cocoa): cửa sổ, nút, nhãn, ô nhập, màu, viền, sự kiện bấm, hẹn giờ, hộp thoại, chụp cửa sổ. Kiểm thử tự động chạy bài kiểm tra giao diện của bản Windows trên cả hai hệ và so ảnh chụp. Chi tiết: mục 13.21 trong `DacTa_VietLang.md`.

## Vì sao không làm "quyền sở hữu và mượn" giống hệt Rust

Đây là phần khó học nhất của Rust. Rust cần nó vì Rust không có bộ dọn rác. VietLang đã an toàn bộ nhớ nhờ bộ dọn rác, nên thêm phần này chỉ làm ngôn ngữ khó hơn mà không an toàn hơn. Thay vào đó VietLang lấy phần có ích cho người viết mã: biến `hằng` (giai đoạn 2) và luật an toàn giữa các luồng (giai đoạn 6).
