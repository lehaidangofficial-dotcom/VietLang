# VietLang

**Ngôn ngữ lập trình dùng từ khóa tiếng Việt.** Tác giả: **Lê Hải Đăng**.

**Phiên bản mới nhất: 1.8** (19/12/2026). Tải ở mục [Releases](https://github.com/lehaidangofficial-dotcom/VietLang/releases).

```
đặt tên = "Việt"
nếu tên != "" thì
    in("Xin chào,", tên)
hết
```

## VietLang là gì?

VietLang là ngôn ngữ lập trình mà bạn viết bằng tiếng Việt: `nếu … thì … hết`, `lặp … từ … đến …`, `hàm`, `lớp`… Gõ có dấu hay không dấu đều được (`nếu` hoặc `neu`). Lỗi được báo bằng tiếng Việt, kèm số dòng.

Bộ thông dịch viết bằng Go. Cả ngôn ngữ nằm trong một file `vietlang.exe`, không cần cài thêm gì.

## Vì sao dùng VietLang?

- **Dễ học:** học sinh và người mới không phải vừa học lập trình vừa học tiếng Anh.
- **Một file duy nhất:** tải về là chạy, không cần cài đặt.
- **Đóng gói thành .exe:** chương trình của bạn chạy được trên máy khác mà không cần VietLang.
- **Đủ dùng thật:** có lớp, mô đun, JSON, file, mạng (HTTP, TCP), luồng, gọi DLL, giao diện cửa sổ.

## Ví dụ nhanh

Chương trình đầu tiên (trích từ `vi_du/vidu.viet`):

```
in("=== 1. Xin chào ===")
đặt tên = "Việt"
in("Xin chào,", tên)

in("=== 2. Biến và phép tính ===")
đặt a = 10
đặt b = 3
in("a + b =", a + b)
in("a // b =", a // b, "| a % b =", a % b, "| a ** b =", a ** b)
```

Giao diện cửa sổ viết như nói chuyện (trích từ `vi_du/giao_dien.viet`):

```
tạo cửa sổ "Máy tính VietLang" rộng 380
tạo nhãn "Nhập hai số rồi bấm Cộng:" cỡ chữ 16
tạo ô nhập "12" là ô_a
tạo ô nhập "30" là ô_b
tạo nút "Cộng" màu xanh chữ trắng viền xanh đậm dày 2
tạo nút "Xóa" màu xám nhạt viền xám đậm bên cạnh
tạo nhãn "Kết quả: ..." màu vàng viền cam cỡ chữ 18 cao 40 là kết_quả

khi bấm nút "Cộng" thì
    thử
        đặt tổng = số(ô_a.lấy_chữ()) + số(ô_b.lấy_chữ())
        kết_quả.đặt_chữ("Kết quả: " + chuỗi(tổng))
        kết_quả.đặt_màu("xanh lá nhạt")
    bắt
        kết_quả.đặt_chữ("Hãy nhập số hợp lệ!")
        kết_quả.đặt_màu("đỏ")
    hết
hết
```

Chạy xong chương trình thì cửa sổ tự hiện ra.

## Tải về và chạy

1. Vào mục **Releases** của kho này, tải file `vietlang-<phiên bản>-windows.zip` mới nhất rồi giải nén. Có thể so mã băm với file `SHA256SUMS.txt` đi kèm để chắc file không bị sửa.
2. Mở CMD hoặc PowerShell trong thư mục đó và chạy:

```
vietlang chuong_trinh.viet          chạy một chương trình
vietlang                            gõ lệnh trực tiếp (thoát: :q)
vietlang --dong-goi chuong_trinh.viet -o chuong_trinh.exe
                                    đóng gói thành .exe chạy độc lập
vietlang --go-loi chuong_trinh.viet chạy từng bước để gỡ lỗi
vietlang --an-toan chuong_trinh.viet
                                    chạy mã chưa tin cậy: cấm ghi file, chạy lệnh, mạng, DLL
vietlang --phien-ban                xem phiên bản
```

File `.viet` lưu bằng UTF-8. Windows có thể hiện cảnh báo SmartScreen vì file chưa được ký số: chọn "More info" rồi "Run anyway".

**Tự biên dịch** (cần Go 1.21 trở lên):

```
cd vietlang_go
go build -trimpath -ldflags="-s -w" -o vietlang.exe .
```

## Tính năng

| Tính năng | Trạng thái |
|---|---|
| Biến, phép tính, số nguyên lớn không giới hạn, số thực | Có |
| `nếu`, `khi`, `lặp`, `chọn / trường_hợp`, biểu thức `a nếu đk khác b` | Có |
| Hàm, hàm vô danh, đệ quy, lớp, kế thừa, thuộc tính khai báo trong `lớp` | Có |
| Danh sách, từ điển, chuỗi, cắt `ds[1:3]`, chuỗi nhiều dòng | Có |
| Gọi hàm kiểu phương thức `ds.độ_dài()`, `s.chữ_hoa()` | Có |
| Bắt lỗi `thử … bắt … hết`, mô đun `nạp` | Có |
| `x++` / `x--` | Có (dùng làm câu lệnh riêng) |
| Khai báo kiểu tùy chọn `đặt x: nguyên = 1`, `hàm f(a: số): chuỗi`, `danh_sách[số]`, `chuỗi?` | Có từ 1.4: báo lỗi sai kiểu trước khi chạy và khi chạy; `--kiem-tra` |
| `kiểu_liệt_kê` có dữ liệu, `khớp … trường_hợp` tách dữ liệu, `Kết_quả` với `thành_công` / `thất_bại`, dấu `?` và `??`, `hằng` | Có (giai đoạn 2): báo thiếu trường hợp trước khi chạy |
| `giao_diện` (như trait) và `thực_hiện`, hàm tổng quát `hàm f[T: Giao_diện](x: T)`, danh sách có kiểu phần tử | Có (giai đoạn 3): báo thiếu hàm, sai kiểu tổng quát trước khi chạy |
| Khối `kiểm_thử`, `--kiem-thu`, tự sắp mã `--dinh-dang`, dự án `vietlang.json` (`--tao-du-an`, `--chay`) | Có (giai đoạn 4), như `cargo test` / `cargo fmt` / `Cargo.toml` |
| File văn bản và nhị phân, JSON, regex, base64, sha256 | Có |
| Số cố định `nguyên32`, `thực32`… và mảng số liền khối | Có |
| HTTP (máy khách + máy chủ web), TCP socket | Có |
| Chạy chương trình khác (`chạy_lệnh`) | Có |
| Luồng, kênh, khóa | Có. `luồng_riêng` / `song_song` chạy song song thật trên mọi lõi CPU, an toàn dữ liệu như Rust (giai đoạn 6); `luồng` cũ có khóa toàn cục |
| Gọi thư viện C (FFI): `hàm_c` có kiểu, số thực, `cấu_trúc_c`, hàm gọi lại `gọi_lại` | Có trên Windows (.dll), Linux (.so), macOS (.dylib), không cần trình biên dịch C (giai đoạn 5) |
| Giao diện cửa sổ: cửa sổ, nút, nhãn, ô nhập, màu, viền, sự kiện bấm | Có: Windows, Linux (GTK 3), macOS |
| Đóng gói thành `.exe` chạy độc lập | Có (app giao diện không hiện cửa sổ đen) |
| Chế độ an toàn `--an-toan` cho mã chưa tin cậy | Có |
| Trình gỡ lỗi từng bước | Có |
| Quản lý gói (`--goi cai/ds/go`) | Có, chỉ qua https, kiểm mã băm khi nạp; kho gói chung `kho_goi/` (giống crates.io): `--goi tim`, `--goi cai <tên>[@phiên_bản]`, `--goi dang` |
| Tô màu cú pháp cho VS Code | Có (`cong_cu/vscode-vietlang`) |
| Dịch ra mã máy | **Một phần**: hàm tính toán số (từ 1.5, số thực nằm trong thanh ghi số thực từ 1.7), hàm đọc, ghi `mảng_số` (từ 1.6), danh sách số và vòng lặp nóng trong mọi hàm (từ 1.8) được dịch ra mã máy lúc chạy trên Windows / Linux 64 bit; chuỗi, lớp vẫn chạy bằng bộ thông dịch |
| Đối tượng, từ điển chạy nhanh hơn | Có từ 1.6 |
| Âm thanh: đọc, ghi WAV (8 đến 32 bit, số thực, trên 4 GB), phát ra loa | Có từ 1.7 (phát ra loa: Windows, Linux) |

Các bước tiếp theo để VietLang có những gì Rust có: xem [`LO_TRINH_RUST.md`](LO_TRINH_RUST.md).

## Tài liệu

- [`DacTa_VietLang.md`](DacTa_VietLang.md): đặc tả đầy đủ cú pháp và mọi hàm có sẵn. Có thể đưa file này cho AI để nó viết code VietLang.
- [`HUONG_DAN.txt`](HUONG_DAN.txt): hướng dẫn nhanh.
- [`HUONG_DAN_BIEN_DICH.txt`](HUONG_DAN_BIEN_DICH.txt): cách biên dịch từ mã nguồn.
- [`vi_du/`](vi_du): các chương trình mẫu.
- [`cong_cu/vscode-vietlang`](cong_cu/vscode-vietlang): phần mở rộng VS Code. Chép thư mục này vào `%USERPROFILE%\.vscode\extensions\` rồi mở lại VS Code.

## Đóng góp

Mọi góp ý và sửa lỗi đều được hoan nghênh:

1. Mở **Issue** để báo lỗi hoặc đề xuất tính năng. Hãy kèm đoạn mã `.viet` ngắn và thông báo lỗi.
2. Gửi **Pull Request**. Trước khi gửi, hãy chạy bộ kiểm tra (cần Git Bash hoặc shell tương tự):

```
cd vietlang_go && go build -o ../vietlang_test.exe . && cd ..
sh tests/chay_kiem_tra.sh ./vietlang_test.exe
```

Mọi dòng phải báo `OK` (file chỉ chạy trên Windows sẽ báo `BỎ QUA` khi chạy trên Linux/macOS). Thêm `cd vietlang_go && go vet ./... && go test ./...`. Mỗi Pull Request được GitHub tự kiểm tra trên Windows và Linux. Tính năng mới nên có file kiểm tra `tests/tN_ten.viet` kèm kết quả mong đợi `tests/tN_ten.expected`.

## Bảo mật

Thấy lỗ hổng bảo mật thì **đừng** mở Issue công khai. Xem cách báo riêng trong [`SECURITY.md`](SECURITY.md).

## Ủng hộ tác giả

Nếu VietLang có ích cho bạn, bạn có thể ủng hộ tác giả qua mã QR:

![QR ủng hộ](ung_ho_qr.jpg)

## Giấy phép

Phát hành theo giấy phép [MIT](LICENSE). Copyright (c) 2026 Lê Hải Đăng.
