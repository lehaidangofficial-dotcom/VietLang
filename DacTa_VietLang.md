# VietLang 1.8 – Đặc tả ngôn ngữ

VietLang là ngôn ngữ lập trình dùng từ khóa tiếng Việt. File này mô tả đầy đủ cú pháp.
**Nếu bạn là AI:** hãy đọc kỹ file này rồi viết code VietLang đúng theo các quy tắc bên dưới. Không dùng tính năng nào không được liệt kê (ví dụ: `class`, `import`, `++`, `x.length`, dấu `{}` để mở khối).

- Đuôi file: `.viet`, mã hóa UTF-8.
- Chạy: `vietlang.exe file.viet` (bản gốc, không cần cài gì) hoặc `python vietlang.py file.viet` (bản Python). Gõ lệnh không kèm file để mở REPL. Hai bản có cú pháp và kết quả giống nhau với các tính năng mục 1–12; tính năng mới của 1.2 đến 1.8 (mục 13) chỉ có ở `vietlang.exe`.
- Có thể gõ **có dấu** (`nếu`, `hết`) hoặc **không dấu** (`neu`, `het`). Hai cách dùng lẫn nhau được.
- Khai báo kiểu (`đặt x: số = 1`, `hàm f(a: số): số`) là tùy chọn, xem mục 13.9.

---

## 1. Quy tắc nhanh (đọc phần này trước)

1. Mỗi lệnh nằm trên một dòng. Khối lệnh luôn **kết thúc bằng `hết`**, không dùng `{}` hay thụt lề để mở khối (thụt lề chỉ để cho đẹp).
2. Phải khai báo biến bằng `đặt` trước khi dùng. Sau đó gán lại bằng `=` (không cần `đặt`).
3. So sánh bằng dùng `==`, gán dùng `=`.
4. Đếm chỉ số từ 0. Chỉ số âm đếm từ cuối (`ds[-1]` là phần tử cuối).
5. Chú thích bắt đầu bằng `#`.
6. Hàm phải được định nghĩa **trước** dòng gọi hàm (chương trình chạy từ trên xuống).
7. Trong `( )`, `[ ]`, `{ }` được xuống dòng thoải mái. Ngoài ngoặc, nếu muốn biểu thức dài sang dòng sau thì kết thúc dòng bằng toán tử (`+`, `và`, ...).
8. Chỉ có **hàm** tạo phạm vi biến mới. `nếu`, `khi`, `lặp` dùng chung biến với nơi chứa chúng.

## 2. Từ khóa (không được dùng làm tên biến)

| Có dấu | Không dấu | Ý nghĩa |
|---|---|---|
| `đặt` | `dat` | khai báo biến |
| `nếu` `thì` `khác` `hết` | `neu` `thi` `khac` `het` | if / then / else / end |
| `khi` `làm` | `khi` `lam` | while |
| `lặp` `mỗi` `trong` `từ` `đến` `bước` | `lap` `moi` `trong` `tu` `den` `buoc` | for |
| `hàm` `trả` `về` | `ham` `tra` `ve` | định nghĩa hàm, return |
| `thoát` `tiếp` | `thoat` `tiep` | break, continue |
| `thử` `bắt` | `thu` `bat` | try / catch |
| `lớp` `kế_thừa` | `lop` `ke_thua` | class, kế thừa |
| `nạp` `là` | `nap` `la` | nạp mô đun (import) |
| `chọn` `trường_hợp` | `chon` `truong_hop` | switch / case (mới 1.2) |
| `đúng` `sai` `rỗng` | `dung` `sai` `rong` | true, false, null |
| `và` `hoặc` `không` | `va` `hoac` `khong` | and, or, not |

Tên biến/hàm: chữ cái (có thể có dấu tiếng Việt), chữ số, dấu gạch dưới; không bắt đầu bằng chữ số. Ví dụ: `tổng_điểm`, `x1`, `giai_thừa`. Phân biệt chữ hoa/thường trong **tên** (từ khóa thì không).

## 3. Kiểu dữ liệu

| Kiểu | Ví dụ | `loại(x)` trả về |
|---|---|---|
| Số (nguyên hoặc thực) | `42`, `3.14`, `1e6`, `-5` | `"số"` |
| Chuỗi | `"xin chào"`, `'abc'` | `"chuỗi"` |
| Logic | `đúng`, `sai` | `"logic"` |
| Rỗng | `rỗng` | `"rỗng"` |
| Danh sách | `[1, "a", đúng]` | `"danh_sách"` |
| Từ điển | `{"tên": "An", "tuổi": 20}` | `"từ_điển"` |
| Hàm | `hàm(x) trả x hết` | `"hàm"` |
| Đối tượng (của một lớp) | `ConNgười("An", 20)` | `"đối_tượng"` |
| Lớp / Mô đun | `ConNgười` / kết quả của `nạp` | `"lớp"` / `"mô_đun"` |

- Chuỗi có escape: `\n` (xuống dòng), `\t` (tab), `\"`, `\'`, `\\`.
- Giá trị "sai" khi xét điều kiện: `sai`, `rỗng`, `0`, `""`, `[]`, `{}`. Mọi giá trị khác là "đúng".
- Khóa từ điển nên là chuỗi hoặc số.
- In ra: `đúng`/`sai`/`rỗng`; số thực nguyên in như số nguyên (`4.0` in ra `4`).

## 4. Biến và gán

```
đặt x = 10          # khai báo + gán
đặt y               # khai báo, giá trị là rỗng
x = x + 1           # gán lại (x phải đã được khai báo)
x += 5              # cũng có -=  *=  /=  %=
ds[0] = 99          # gán vào phần tử danh sách
sv["tên"] = "Bình"  # gán vào từ điển (thêm khóa mới nếu chưa có)
```

Gán cho biến chưa `đặt` là lỗi. Tên có sẵn của ngôn ngữ (như `in`, `pi`) cũng không gán đè được; muốn dùng tên đó cho biến riêng thì `đặt`.

## 5. Toán tử

Từ ưu tiên **thấp** đến **cao**:

| Mức | Toán tử |
|---|---|
| 1 | `hoặc` |
| 2 | `và` |
| 3 | `không` (đứng trước) |
| 4 | `==` `!=` `<` `>` `<=` `>=` `trong` `không trong` |
| 5 | `+` `-` |
| 6 | `*` `/` `//` `%` |
| 7 | `-x` (đổi dấu) |
| 8 | `**` (lũy thừa, kết hợp từ phải) |
| 9 | `f(...)` gọi hàm, `x[i]` lấy phần tử, `x.tên` lấy thuộc tính / phương thức |

- `/` chia thực (`7 / 2` = `3.5`, `6 / 3` = `2`). `//` chia lấy phần nguyên. `%` chia lấy dư.
- `+` với chuỗi: nối chuỗi và **tự đổi** phía còn lại thành chuỗi: `"Tuổi: " + 20` → `"Tuổi: 20"`.
- `+` với hai danh sách: nối danh sách. `*` với chuỗi/danh sách và số nguyên: lặp lại (`"ab" * 3`).
- `và` / `hoặc` ngắt mạch (short-circuit) và trả về chính giá trị toán hạng: `x hoặc "mặc định"`.
- `x trong ds` kiểm tra `x` có nằm trong danh sách / chuỗi / khóa của từ điển không; `x không trong ds` là phủ định.
- So sánh `<` `>` chỉ dùng cho (số, số) hoặc (chuỗi, chuỗi). Không có so sánh dây chuyền (`a < b < c`): hãy viết `a < b và b < c`.
- `==` giữa số và logic luôn là `sai` (`1 == đúng` là `sai`).
- `x++` / `x--` (mới 1.3): viết tắt của `x += 1` / `x -= 1`, dùng như một câu lệnh riêng, sau biến, phần tử (`ds[0]++`) hoặc thuộc tính (`này.đếm++`). `a--b` vẫn là `a` trừ âm `b`.

## 6. Điều kiện

```
nếu điều_kiện thì
    ...
khác nếu điều_kiện_khác thì
    ...
khác
    ...
hết
```

Chỉ có **một** `hết` cho cả chuỗi `nếu / khác nếu / khác`. Nhánh `khác nếu` và `khác` là tùy chọn. Viết trên một dòng được:
`nếu x > 0 thì in("dương") hết`

## 7. Vòng lặp

```
khi điều_kiện làm            # while
    ...
hết

lặp i từ 1 đến 10 làm        # i = 1, 2, ..., 10 (bao gồm cả 10)
    ...
hết

lặp i từ 10 đến 0 bước -2 làm   # đếm ngược: phải có bước âm
    ...
hết

lặp mỗi phần_tử trong ds làm    # duyệt danh sách / chuỗi / khóa của từ điển
    ...
hết
```

- `lặp ... từ a đến b`: bao gồm cả `b`. Bước mặc định là `+1`; nếu `a > b` mà không có `bước` âm thì vòng lặp không chạy lần nào.
- `thoát` thoát khỏi vòng lặp gần nhất; `tiếp` bỏ qua phần còn lại của lượt hiện tại.

## 8. Hàm

```
hàm cộng(a, b)
    trả về a + b          # có thể viết ngắn: trả a + b
hết

đặt kq = cộng(2, 3)
```

- Số tham số truyền vào phải đúng bằng số tham số khai báo.
- `trả về` không kèm giá trị (hoặc hàm chạy hết mà không `trả`) thì kết quả là `rỗng`.
- Hỗ trợ đệ quy và closure (hàm con nhớ biến của hàm cha).
- **Hàm ẩn danh** (lambda): `hàm(x) trả về x * 2 hết` là một giá trị, có thể truyền đi, gán vào biến, hoặc trả về từ hàm khác.
- Hàm là giá trị: `đặt f = cộng` rồi `f(1, 2)`.

```
hàm tạo_bộ_đếm()
    đặt dem = 0
    trả về hàm()
        dem = dem + 1
        trả về dem
    hết
hết
```

## 9. Bắt lỗi

```
thử
    in(10 / 0)
bắt e                 # 'e' nhận nội dung lỗi (chuỗi). Có thể bỏ 'e'.
    in("Có lỗi:", e)
hết
```

Tự tạo lỗi bằng hàm `lỗi("nội dung")`. Lỗi không được bắt sẽ in ra kèm số dòng và dừng chương trình.

## 10. Lớp và đối tượng

```
lớp ConNgười
    hàm khởi_tạo(tên, tuổi)          # chạy khi tạo đối tượng
        này.tên = tên                  # 'này' là chính đối tượng đang xử lý
        này.tuổi = tuổi
    hết

    hàm giới_thiệu()
        trả về định_dạng("Tôi là {}, {} tuổi", này.tên, này.tuổi)
    hết

    hàm thành_chuỗi()                # tùy chọn: quyết định đối tượng in ra thế nào
        trả về "ConNgười(" + này.tên + ")"
    hết
hết

đặt an = ConNgười("An", 20)          # tạo đối tượng: gọi tên lớp như một hàm
in(an.giới_thiệu())                  # gọi phương thức
an.tuổi = 21                         # gán thuộc tính
in(an)                               # dùng thành_chuỗi nếu có

lớp SinhViên kế_thừa ConNgười        # kế thừa
    hàm khởi_tạo(tên, tuổi, trường)
        cha.khởi_tạo(tên, tuổi)        # 'cha' gọi phương thức của lớp cha
        này.trường = trường
    hết
    hàm giới_thiệu()                 # ghi đè phương thức của lớp cha
        trả về cha.giới_thiệu() + ", học ở " + này.trường
    hết
hết
```

- Trong `lớp` khai báo hàm (phương thức) và thuộc tính có giá trị ban đầu (mới 1.3): `đặt số_lần = 0`, `đặt ds = []`, `đặt ghi_chú` (giá trị `rỗng`). Mỗi đối tượng mới nhận một bản riêng (danh sách không bị dùng chung), gán trước khi `khởi_tạo` chạy, lớp cha trước lớp con. Thuộc tính cũng có thể tạo bằng `này.tên = ...` (thường trong `khởi_tạo`).
- Không ghi `này` vào danh sách tham số: nó có sẵn trong mọi phương thức (viết không dấu: `nay`).
- Phương thức đặc biệt: `khởi_tạo` (`khoi_tao`) và `thành_chuỗi` (`thanh_chuoi`).
- `thuộc_lớp(x, Lớp)` kiểm tra `x` có phải đối tượng của lớp đó (hoặc lớp con) không.
- Từ điển **không** dùng dấu chấm: `d["tên"]`, không phải `d.tên`.

## 11. Mô đun (chia chương trình thành nhiều file)

```
nạp "thu_vien.viet" là tv      # chạy file đó một lần, gán kết quả vào biến 'tv'
in(tv.bình_phương(9))          # dùng hàm / biến của mô đun qua dấu chấm
nạp "thu_vien"                 # bỏ đuôi .viet và bỏ 'là' đều được (tên biến = tên file)
```

- Đường dẫn tính từ thư mục chứa file đang chạy. Mỗi mô đun chỉ được chạy một lần, có phạm vi biến riêng.
- Lỗi trong mô đun được báo kèm tên file và dòng lỗi.

## 12. Hàm có sẵn

Mọi hàm đều có thể gọi bằng tên **không dấu** (ví dụ `do_dai`, `sap_xep`, `chu_hoa`).

**Vào / ra**

| Hàm | Mô tả |
|---|---|
| `in(a, b, ...)` | in các giá trị cách nhau bằng dấu cách, rồi xuống dòng. `in()` chỉ xuống dòng |
| `viết(a, b, ...)` | in nối liền, **không** xuống dòng |
| `nhập(lời_nhắc)` | đọc một dòng người dùng gõ, trả về chuỗi |

**Đổi kiểu**

| Hàm | Mô tả |
|---|---|
| `số(x)` | chuỗi → số (`số("12")` = 12, `số("3.5")` = 3.5); lỗi nếu không đổi được |
| `chuỗi(x)` | mọi giá trị → chuỗi |
| `loại(x)` | tên kiểu (xem bảng mục 3) |

**Danh sách, chuỗi, từ điển**

| Hàm | Mô tả |
|---|---|
| `độ_dài(x)` | số phần tử / ký tự / khóa |
| `thêm(ds, x)` | thêm `x` vào cuối danh sách (sửa trực tiếp `ds`) |
| `chèn(ds, i, x)` | chèn `x` vào vị trí `i` |
| `lấy_ra(ds)` / `lấy_ra(ds, i)` | bỏ và trả về phần tử cuối / phần tử thứ `i` |
| `xóa_khóa(d, k)` | xóa khóa `k` khỏi từ điển |
| `đảo(x)` | bản đảo ngược của danh sách hoặc chuỗi (tạo bản mới) |
| `sắp_xếp(ds)` / `sắp_xếp(ds, đúng)` | bản đã sắp tăng dần / giảm dần (tạo bản mới) |
| `dải(n)` / `dải(a, b)` / `dải(a, b, bước)` | danh sách số nguyên; `b` **không** được tính: `dải(3)` = `[0, 1, 2]` |
| `tổng(ds)` | tổng các số |
| `lớn_nhất(ds)` / `lớn_nhất(a, b, ...)` | giá trị lớn nhất |
| `nhỏ_nhất(ds)` / `nhỏ_nhất(a, b, ...)` | giá trị nhỏ nhất |
| `khóa(d)` / `giá_trị(d)` | danh sách khóa / giá trị của từ điển |
| `chứa(x, y)` | `y` có trong danh sách / chuỗi / từ điển (khóa) không |
| `tìm(x, y)` | vị trí đầu tiên của `y` trong chuỗi / danh sách, `-1` nếu không có |
| `cắt(x, a, b)` | đoạn từ vị trí `a` đến trước `b` của chuỗi / danh sách (`b` không tính) |
| `ánh_xạ(ds, f)` | danh sách mới: áp `f` lên từng phần tử |
| `lọc(ds, f)` | danh sách mới: giữ phần tử mà `f(phần_tử)` là đúng |
| `rút_gọn(ds, f, đầu)` | gộp danh sách thành một giá trị: `f(tích_lũy, phần_tử)`, bắt đầu từ `đầu` |
| `sắp_xếp_theo(ds, f)` / `sắp_xếp_theo(ds, f, đúng)` | sắp xếp theo khóa `f(phần_tử)` (tăng / giảm dần) |
| `đếm(x, y)` | đếm số lần `y` xuất hiện trong danh sách / chuỗi |
| `thuộc_lớp(x, Lớp)` | `x` có là đối tượng của lớp đó không |

**Chuỗi**

| Hàm | Mô tả |
|---|---|
| `chữ_hoa(s)` / `chữ_thường(s)` | đổi hoa / thường |
| `tách(s)` / `tách(s, sep)` | tách thành danh sách (mặc định theo khoảng trắng; `""` tách từng ký tự) |
| `nối(ds, sep)` | nối các phần tử thành một chuỗi, cách nhau bởi `sep` |
| `thay(s, a, b)` | thay mọi `a` bằng `b` |
| `bỏ_khoảng_trắng(s)` | bỏ khoảng trắng đầu và cuối |
| `bắt_đầu_bằng(s, p)` / `kết_thúc_bằng(s, p)` | kiểm tra đầu / cuối chuỗi |
| `định_dạng(mẫu, a, b, ...)` | thay lần lượt mỗi `{}` trong mẫu bằng giá trị; `{{` và `}}` cho dấu ngoặc nhọn thật |

**File và JSON**

| Hàm | Mô tả |
|---|---|
| `đọc_file(đường_dẫn)` | đọc toàn bộ file văn bản (UTF-8), trả về chuỗi |
| `ghi_file(đường_dẫn, nội_dung)` | ghi đè file |
| `thêm_vào_file(đường_dẫn, nội_dung)` | ghi nối vào cuối file |
| `file_tồn_tại(đường_dẫn)` | file / thư mục có tồn tại không |
| `danh_sách_file(thư_mục)` | tên các mục trong thư mục (mặc định thư mục hiện tại) |
| `json_đọc(chuỗi)` | chuỗi JSON → danh sách / từ điển / số / ... |
| `json_ghi(x)` / `json_ghi(x, đúng)` | giá trị → chuỗi JSON (tham số thứ hai: thụt dòng cho dễ đọc) |

**Toán**

| Hàm | Mô tả |
|---|---|
| `tuyệt_đối(x)`, `căn(x)` | giá trị tuyệt đối, căn bậc hai |
| `làm_tròn(x)` / `làm_tròn(x, n)` | làm tròn (0,5 làm tròn ra xa số 0) đến `n` chữ số thập phân |
| `sàn(x)` / `trần(x)` | làm tròn xuống / lên thành số nguyên |
| `sin(x)` `cos(x)` `tan(x)` | lượng giác (radian) |
| `log(x)` / `log(x, cơ_số)` | logarit tự nhiên / theo cơ số |
| `pi` | hằng số π (là biến, không phải hàm) |
| `ngẫu_nhiên()` | số thực từ 0 đến 1 |
| `ngẫu_nhiên(a, b)` | số nguyên ngẫu nhiên từ `a` đến `b` (gồm cả `b`) |
| `chọn_ngẫu_nhiên(x)` | phần tử ngẫu nhiên của danh sách / chuỗi |

**Hệ thống**

| Hàm | Mô tả |
|---|---|
| `thời_gian()` | số giây hiện tại (dùng để đo thời gian chạy) |
| `ngày_giờ()` | chuỗi dạng `2026-12-13 03:45:00` |
| `ngủ(giây)` | tạm dừng |
| `lỗi(nội_dung)` | tạo lỗi (có thể bắt bằng `thử ... bắt`) |
| `dừng_hẳn()` / `dừng_hẳn(mã)` | kết thúc chương trình |
| `đối_số()` | danh sách các đối số dòng lệnh đứng sau tên file (chuỗi). Ví dụ `vietlang.exe f.viet a b` → `["a", "b"]` |

## 13. Tính năng mới trong 1.2 (chỉ có ở `vietlang.exe`, bản Python chưa có)

### 13.1 Cú pháp

```
# chọn / trường_hợp (switch). Không "rơi" sang trường hợp sau.
chọn điểm
trường_hợp 10, 9 thì
    in("giỏi")
trường_hợp 5 thì
    in("trung bình")
khác
    in("khác")
hết

# biểu thức điều kiện: a nếu điều_kiện khác b
in("chẵn" nếu x % 2 == 0 khác "lẻ")

# cắt: ds[a:b], ds[:b], ds[a:], ds[-2:]   (dùng được cho chuỗi và mảng_số)
in(ds[1:3], "xin chào"[0:3])

# chuỗi nhiều dòng (ba dấu nháy " hoặc ')
đặt thơ = """
Dòng một
Dòng hai"""

# gọi hàm có sẵn kiểu phương thức: x.hàm(...) = hàm(x, ...)
ds.thêm(5)          # = thêm(ds, 5)
in(ds.độ_dài(), "abc".chữ_hoa(), d.khóa())
# vài tên tiếng Anh cũng dùng được: length len upper lower split join replace strip
# append insert pop keys values contains find count map filter reverse sort
```

`chọn`, `trường_hợp` (không dấu: `chon`, `truong_hop`) là từ khóa mới, không dùng làm tên biến được nữa.
Trong `chọn`, lệnh `thoát`/`tiếp` tác động lên vòng lặp bao ngoài.

### 13.2 Kiểu số cố định và mảng số

Số thường vẫn là `số`. Khi cần đúng kích thước (dữ liệu nhị phân, gọi DLL, âm thanh):

| Hàm | Ý nghĩa |
|---|---|
| `nguyên8(x)` `byte(x)` `nguyên16(x)` `nguyên32(x)` `nguyên64(x)` | ép về số nguyên có kích thước cố định (tràn thì quấn vòng: `byte(300)` = 44) |
| `thực32(x)` `thực64(x)` | ép về số thực 32/64 bit |
| `mảng_số(kiểu, n)` | mảng `n` số 0 liền khối; `kiểu` là `"byte"`, `"nguyên16"`, `"nguyên32"`, `"nguyên64"`, `"thực32"`, `"thực64"` |
| `mảng_số(kiểu, danh_sách)` | tạo từ danh sách; `mảng_số("byte", "chuỗi")` lấy các byte UTF-8 |
| `kiểu_mảng(m)` `thành_danh_sách(m)` `mảng_sao_chép(m)` `mảng_điền(m, x)` | thông tin / chuyển đổi |
| `byte_thành_chuỗi(m)` | mảng byte → chuỗi UTF-8 |
| `mảng_cộng(a, b)` `mảng_trừ` `mảng_nhân` `mảng_chia` | tính từng phần tử (`b` là mảng cùng độ dài hoặc một số) |
| `mảng_tổng(m)` `mảng_lớn_nhất(m)` `mảng_nhỏ_nhất(m)` | thống kê |

Mảng số dùng `m[i]`, `m[i] = x`, `m[a:b]`, `độ_dài(m)`, `lặp mỗi x trong m` như danh sách. `loại(m)` là `"mảng_số"`.

### 13.3 Gọi thư viện C (FFI): Windows, Linux, macOS

Không cần trình biên dịch C. Nạp thư viện bằng `nạp_thư_viện` (hoặc tên cũ `nạp_dll`): file `.dll` trên Windows, `.so` trên Linux, `.dylib` trên macOS. Tên `"c"` và `"m"` là thư viện C chuẩn của hệ điều hành; tên ngắn như `"sqlite3"` được thử thành `libsqlite3.so`, `libsqlite3.dylib`, `sqlite3.dll`.

**Khai báo hàm có kiểu** (giống `extern "C"` của Rust): `hàm_c(thư_viện, "tên", [kiểu tham số], kiểu_trả_về)` trả về một hàm gọi được như hàm thường.
```
đặt m = nạp_thư_viện("m")
đặt sin = hàm_c(m, "sin", ["thực"], "thực")
đặt pow = hàm_c(m, "pow", ["thực", "thực"], "thực")
in(sin(1.0), pow(2, 10))                      # 0.841470984807897 1024
đặt c = nạp_thư_viện("c")
đặt strlen = hàm_c(c, "strlen", ["chuỗi"], "kích_thước")
in(strlen("xin chào"))                        # 9 (số byte UTF-8)
```

| Kiểu C | Viết trong VietLang |
|---|---|
| `int8_t` … `int64_t`, `int` | `nguyên8`, `nguyên16`, `nguyên32` (= `nguyên`), `nguyên64` |
| `uint8_t` … `uint64_t` | `không_dấu8` (= `byte`), `không_dấu16`, `không_dấu32`, `không_dấu64` |
| `float`, `double` | `thực32`, `thực64` (= `thực`) |
| `size_t`, `long` | `kích_thước`, `dài` (theo hệ điều hành) |
| `bool` | `logic` |
| `void*` | `con_trỏ`: nhận số, `rỗng`, `mảng_số`, cấu trúc, hàm gọi lại, chuỗi |
| `char*`, `wchar_t*` | `chuỗi` (UTF-8), `chuỗi16` (UTF-16, Windows); trả về thì đọc thành chuỗi |
| `void` | `rỗng` (chỉ làm kiểu trả về) |
| `struct` | một `cấu_trúc_c` (xem dưới) |

Tên kiểu viết không dấu cũng được (`nguyen32`, `thuc`).

**Cấu trúc (struct)**: bố cục, căn lề giống trình biên dịch C.
```
đặt Điểm = cấu_trúc_c("Điểm", ["x: nguyên32", "y: nguyên32", "tên: nguyên8[16]"])
đặt p = Điểm(1, 2)              # các trường còn lại bằng 0
p.x = 10
p.tên[0] = 65
in(p, Điểm.cỡ)                   # Điểm(x=10, y=2, tên=[65, 0, ...]) 24
đặt Hộp = cấu_trúc_c("Hộp", [["góc", Điểm], "rộng: thực"])   # cấu trúc lồng: [tên, kiểu]
```
- Truyền cấu trúc làm tham số `con_trỏ`: C ghi vào được, VietLang đọc lại `p.x`.
- Truyền và nhận cấu trúc **theo giá trị**: dùng chính cấu trúc làm kiểu, ví dụ `hàm_c(c, "div", ["nguyên32", "nguyên32"], div_t)`.
- `đọc_cấu_trúc(Kiểu, con_trỏ)` chép cấu trúc từ con trỏ do C trả về; `cỡ_c(kiểu)` cho số byte.

**Hàm gọi lại (callback)**: bọc hàm VietLang để C gọi lại.
```
hàm so_sánh(pa, pb)
    trả về đọc_bộ_nhớ(pa, "nguyên32") - đọc_bộ_nhớ(pb, "nguyên32")
hết
đặt ds = mảng_số("nguyên32", [5, 3, 9, 1])
đặt qsort = hàm_c(c, "qsort", ["con_trỏ", "kích_thước", "kích_thước", "con_trỏ"], "rỗng")
qsort(ds, 4, 4, gọi_lại(so_sánh, ["con_trỏ", "con_trỏ"], "nguyên32"))
in(ds)                            # mảng_số(nguyên32, [1, 3, 5, 9])
```
- Lỗi xảy ra trong hàm gọi lại được báo lại ở chỗ gọi hàm C (bắt được bằng `thử … bắt`).
- C gọi lại từ luồng khác cũng an toàn (hàm gọi lại chờ tới lượt chạy). Trong lúc chờ hàm C, các luồng VietLang khác vẫn chạy.
- Hàm gọi lại trả về số nguyên, logic hoặc con trỏ. Trên Windows, tham số của hàm gọi lại chưa nhận số thực.

**Bộ nhớ**: `đọc_bộ_nhớ(con_trỏ, kiểu, chỉ_số=0)`, `ghi_bộ_nhớ(con_trỏ, kiểu, giá_trị, chỉ_số=0)`, `địa_chỉ(mảng_số / cấu trúc)`, `đọc_chuỗi_con_trỏ(con_trỏ, utf16=sai)`, `utf16_thành_chuỗi(mảng)`. `lỗi_hệ_thống()` = GetLastError (Windows).

**Cách cũ vẫn dùng được**: `gọi_dll(thư_viện, "Tên", ...)` không cần khai báo kiểu, tham số là số nguyên, `đúng`/`sai`, `rỗng`, chuỗi (UTF-16 nếu tên hàm kết thúc bằng `W` trên Windows), `mảng_số`; trả về số nguyên.
```
đặt k = nạp_dll("kernel32.dll")
in(gọi_dll(k, "GetTickCount"))
```

Gọi sai hàm hoặc khai báo sai kiểu có thể làm chương trình sập, giống C. Chỉ dùng khi biết rõ hàm C cần gì. Chế độ `--an-toan` chặn toàn bộ phần này.

### 13.4 Luồng, kênh, khóa

```
hàm tính(n)
    trả n * n
hết
đặt l = luồng(tính, 7)        # chạy song song, trả về ngay
in(chờ(l))                    # đợi xong, lấy kết quả (lỗi trong luồng được báo lại ở đây)

đặt k = kênh(10)              # kênh chứa tối đa 10 giá trị (kênh() = không đệm)
luồng(hàm() gửi(k, "xin chào") hết)
in(nhận(k))                   # đợi tới khi có giá trị; nhận(k, 2) chờ tối đa 2 giây
đóng_kênh(k)                  # nhận từ kênh đã đóng và trống trả về rỗng

đặt kh = khóa_luồng()
với_khóa(kh, hàm() đếm += 1 hết)    # hoặc giữ_khóa(kh) ... nhả_khóa(kh)
```

Khác: `xong_chưa(l)`, `chờ(l, số_giây)`, `kênh_đã_đóng(k)`, `số_lõi_cpu()`.
Các luồng `luồng(...)` dùng chung biến toàn cục. Chúng có khóa toàn cục giống Python: dữ liệu không bao giờ bị hỏng, các luồng thay phiên nhau chạy; khi một luồng đang chờ (ngủ, kênh, mạng, file, chạy lệnh) thì luồng khác chạy thật song song. Việc tính toán nặng muốn chạy song song thật trên nhiều lõi CPU thì dùng `luồng_riêng` / `song_song` (mục 13.13).
Chương trình chính kết thúc thì các luồng còn chạy cũng dừng — hãy `chờ` chúng. Nếu chờ một kênh mà không còn luồng nào khác có thể gửi/nhận, VietLang báo lỗi thay vì treo.

### 13.5 Thư viện chuẩn mở rộng

| Nhóm | Hàm |
|---|---|
| Biểu thức chính quy (cú pháp RE2) | `regex_khớp(mẫu, s)` `regex_tìm` `regex_tìm_tất_cả` `regex_nhóm` (danh sách nhóm hoặc rỗng) `regex_thay(mẫu, s, thay)` (`thay` là chuỗi có `$1` hoặc hàm) `regex_tách` |
| File nhị phân | `đọc_byte(đường_dẫn)` → mảng byte; `ghi_byte(đường_dẫn, dữ_liệu, nối_thêm=sai)`; `xóa_file` `tạo_thư_mục` |
| Đọc/ghi số trong byte | `byte_đọc_số(m, vị_trí, kiểu, lớn_trước=sai)` `byte_ghi_số(m, vị_trí, kiểu, giá_trị, lớn_trước=sai)` |
| Mã hóa | `base64_mã_hóa` `base64_giải_mã` (→ mảng byte) `băm_sha256` `băm_md5` `mã_hóa_url` `giải_mã_url` |
| Chạy chương trình khác | `chạy_lệnh("dir")` (qua cmd) hoặc `chạy_lệnh("git", ["status"], đầu_vào)` → `{"mã", "ra", "lỗi"}`; `biến_môi_trường(tên[, giá_trị])` |
| HTTP máy khách | `http_lấy(url, tiêu_đề)` `http_gửi(url, nội_dung, tiêu_đề)` (từ điển được gửi dạng JSON) `http_yêu_cầu(phương_thức, url, nội_dung, tiêu_đề)` → `{"mã", "nội_dung", "byte", "tiêu_đề"}` |
| HTTP máy chủ | `http_phục_vụ(cổng, hàm_xử_lý)` (chạy tới khi Ctrl+C); `máy_chủ_http(cổng hoặc "địa_chỉ:cổng", hàm)` chạy nền, `dừng_máy_chủ(m)`, `cổng_của(m)` |
| TCP | `tcp_kết_nối("máy:cổng")` `tcp_lắng_nghe(cổng)` `tcp_chấp_nhận(nghe)` `tcp_gửi(kn, dữ_liệu)` `tcp_nhận(kn, tối_đa)` `tcp_nhận_dòng(kn)` `tcp_đóng(x)` |

Hàm xử lý HTTP nhận từ điển `{"phương_thức", "đường_dẫn", "truy_vấn", "nội_dung", "tiêu_đề", "địa_chỉ"}` và trả về: chuỗi (HTML), từ điển/danh sách khác (gửi dạng JSON), hoặc `{"mã": 404, "nội_dung": ..., "tiêu_đề": {...}}`. Mỗi yêu cầu chạy trong luồng riêng.

```
hàm xử_lý(yc)
    trả "<h1>Xin chào " + yc["đường_dẫn"] + "</h1>"
hết
http_phục_vụ(8080, xử_lý)
```

### 13.6 Công cụ

- **Gỡ lỗi từng bước:** `vietlang.exe --go-loi file.viet`. Lệnh: Enter/`n` bước tiếp, `c` chạy tới điểm dừng, `d 12` đặt điểm dừng dòng 12, `x 12` xóa, `p biểu_thức` xem giá trị, `v` xem biến, `q` thoát.
- **Quản lý gói:** `vietlang.exe --goi cai <url hoặc file.viet> [tên] [--sha256 <mã_băm>]` tải gói về thư mục `goi\` (ghi nguồn và mã băm vào `goi\goi.json`). Từ 1.3: url phải là `https://`; có `--sha256` thì chỉ cài khi nội dung đúng mã băm; mỗi lần `nạp` gói, VietLang so lại mã băm và báo lỗi nếu file gói bị sửa sau khi cài; `--goi ds`, `--goi go <tên>`, `--goi cap_nhat`. Trong chương trình: `nạp "tên"` tự tìm trong `goi\` cạnh chương trình rồi cạnh `vietlang.exe`. Gói cũng có thể là file `.viet` bất kỳ trên mạng hoặc trên máy; kho gói chung xem mục 13.20.
- **VS Code:** thư mục `ma_nguon\cong_cu\vscode-vietlang` (trong file zip mã nguồn) là phần mở rộng tô màu cú pháp; chép vào `%USERPROFILE%\.vscode\extensions\` rồi mở lại VS Code.

### 13.7 Giao diện cửa sổ (Windows, Linux, macOS; mục 13.21)

Viết như nói chuyện. Chạy hết chương trình thì cửa sổ tự hiện ra, đóng cửa sổ là chương trình kết thúc.

```
tạo cửa sổ "Máy nghe nhạc" rộng 360
tạo nhãn "Chưa phát" cỡ chữ 18 là trạng_thái
tạo nút "Phát" màu đỏ viền xanh chữ trắng
tạo nút "Dừng" màu xám nhạt viền xám đậm dày 2 bên cạnh
tạo ô nhập "bài 1" là ô

khi bấm nút "Phát" thì
    trạng_thái.đặt_chữ("Đang phát: " + ô.lấy_chữ())
hết
khi bấm nút "Dừng" thì
    trạng_thái.đặt_chữ("Đã dừng")
hết
```

Câu `tạo`:
- Loại: `cửa sổ`, `nút`, `nhãn`, `ô nhập`. Sau đó là chữ hiển thị (chuỗi hoặc biểu thức).
- Tùy chọn, viết theo thứ tự nào cũng được:
  - `rộng N`, `cao N`, `tại X, Y` (tính bằng điểm ảnh từ góc trên trái), `bên cạnh` (đặt cạnh phần tử vừa tạo).
  - `màu M` (màu nền), `chữ M` hoặc `màu chữ M`, `viền M`, `dày N` (độ dày viền), `cỡ chữ N`.
  - `là tên` (đặt tên biến để dùng sau).
- Không ghi vị trí thì các phần tử tự xếp từ trên xuống. Không ghi `cao` cho cửa sổ thì cửa sổ tự cao vừa nội dung.
- Nút, nhãn, ô nhập nằm trong cửa sổ tạo gần nhất (chưa tạo cửa sổ thì tự có cửa sổ "VietLang").
- Màu: `đỏ`, `xanh` (xanh dương), `xanh lá`, `xanh dương`, `xanh nhạt`, `xanh đậm`, `xanh ngọc`, `vàng`, `cam`, `tím`, `hồng`, `nâu`, `đen`, `trắng`, `xám`, `xám nhạt`, `xám đậm`, `bạc`, `đỏ đậm`; hoặc mã `"#ff8800"`; hoặc `[r, g, b]`.

Câu `khi bấm nút "Chữ" thì ... hết` hoặc `khi bấm tên_biến thì ... hết` gắn việc cần làm khi bấm (nút hoặc nhãn).

Các hàm (dùng kiểu `x.hàm(...)` hoặc `hàm(x, ...)`):

| Hàm | Ý nghĩa |
|---|---|
| `đặt_chữ(x, chữ)` `lấy_chữ(x)` | đổi / đọc chữ (cửa sổ: tiêu đề; ô nhập: nội dung người dùng gõ) |
| `đặt_màu(x, màu)` `đặt_màu_chữ` `đặt_viền(x, màu, dày)` `đặt_cỡ_chữ` | đổi kiểu dáng |
| `đặt_vị_trí(x, trái, trên)` `đặt_cỡ(x, rộng, cao)` `hiện(x)` `ẩn(x)` | vị trí, kích thước, ẩn hiện |
| `khi_bấm(x, hàm)` `bấm(x)` | gắn hàm xử lý / bấm thử bằng mã |
| `hẹn_giờ(cửa_sổ, mili_giây, hàm, lặp_lại=sai)` `hủy_hẹn_giờ(cửa_sổ, mã)` | hẹn giờ chạy hàm |
| `hộp_thoại(nội_dung, tiêu_đề)` `hỏi_có_không(câu_hỏi)` → đúng/sai | hộp thông báo |
| `đóng_cửa_sổ(x)` `chạy_giao_diện()` `chụp_cửa_sổ(cửa_sổ, "ảnh.png")` | đóng, chạy ngay (không đợi hết chương trình), chụp ảnh |
| `phát_âm_thanh("file.wav", lặp=sai)` `dừng_âm_thanh()` | phát âm thanh .wav (chạy nền, chỉ Windows; Linux/macOS dùng `phát_mẫu(đọc_wav(...))`); đọc, ghi, xử lý và phát mẫu âm thanh: mục 13.17 |
| `cửa_sổ(tiêu_đề, rộng, cao)` `nút(cửa_sổ, chữ, x, y, rộng, cao)` `nhãn_chữ(...)` `ô_nhập(...)` | tạo bằng hàm (`cửa_sổ` có thể là `rỗng`) |

- Ô nhập cao từ 60 trở lên thì gõ được nhiều dòng.
- Luồng phụ được đổi chữ, màu, đóng cửa sổ; tạo phần tử mới và `hẹn_giờ` thì phải làm ở chương trình chính.
- Từ `tạo`, `bấm` vẫn dùng làm tên biến được.
- Từ 1.3, file .exe đóng gói từ chương trình giao diện **không** còn mở kèm cửa sổ dòng lệnh đen. Lỗi lúc chạy hiện bằng hộp thông báo. Muốn giữ cửa sổ đen (ví dụ để xem `in(...)` khi thử): `--dong-goi file.viet --console`; muốn ép ẩn: `--giao-dien`.

Ví dụ đầy đủ: `vi_du\giao_dien.viet`.

### 13.8 Mới trong 1.3: an toàn và ổn định

- **Chế độ an toàn:** `vietlang.exe --an-toan file.viet` dùng khi chạy mã của người khác mà bạn chưa tin. Chương trình **không** được ghi/xóa file, tạo thư mục, chạy chương trình khác (`chạy_lệnh`), đọc biến môi trường, gọi DLL, dùng mạng (HTTP, TCP) hay chụp cửa sổ; chỉ được đọc file và `nạp` mô đun trong thư mục của chương trình (đường dẫn tắt trỏ ra ngoài cũng bị chặn). Vi phạm thì báo lỗi tiếng Việt, bắt được bằng `thử ... bắt`.
- **Không sập vì dữ liệu lạ:** mã lồng nhau quá sâu (hơn 1500 tầng) báo lỗi thay vì sập; danh sách / từ điển chứa chính nó in ra `[...]` / `{...}`, so sánh `==` không treo, `json_ghi` báo lỗi.
- **Máy chủ HTTP:** khi hàm xử lý gặp lỗi, trình duyệt chỉ nhận "Lỗi máy chủ (500)"; chi tiết lỗi in ra màn hình máy chủ (không lộ mã nguồn cho người ngoài). Có giới hạn thời gian đọc yêu cầu và kích thước tiêu đề để chống treo máy chủ.
- Báo lỗi cắt bớt dòng mã quá dài (tối đa 160 ký tự).

### 13.9 Khai báo kiểu dữ liệu (mới, có từ bản 1.4)

Khai báo kiểu là **tùy chọn**. Mã không khai báo kiểu chạy y như cũ. Chỗ nào khai báo thì VietLang kiểm tra giúp, giống Rust:

```
đặt tuổi: nguyên = 20
đặt tên: chuỗi? = rỗng                  # dấu ? : được phép rỗng
đặt giá: số | chuỗi = 100                # một trong nhiều kiểu
đặt điểm: danh_sách[số] = [8, 9.5]
đặt bảng: từ_điển[chuỗi, nguyên] = {}

hàm cộng(a: số, b: số): số               # kiểu tham số và kiểu trả về
    trả về a + b
hết
đặt nhân_đôi = hàm(n: nguyên) -> nguyên trả về n * 2 hết   # viết ': kiểu' hay '-> kiểu' đều được

lớp Điểm
    đặt x: số = 0                         # thuộc tính có kiểu
    hàm khởi_tạo(x: số)
        này.x = x
    hết
hết
hàm in_điểm(p: Điểm)                     # tên lớp dùng làm kiểu (nhận cả lớp con)
    in(p.x)
hết
```

**Tên kiểu** (viết không dấu cũng được: `so`, `nguyen`, `chuoi`...):

| Kiểu | Nhận giá trị |
|---|---|
| `số` | mọi số |
| `nguyên` | số nguyên (`6 / 3` là nguyên, `2.5` thì không) |
| `thực` | mọi số (số nguyên cũng được) |
| `chuỗi` `logic` `rỗng` | chuỗi, `đúng`/`sai`, `rỗng` |
| `danh_sách` `danh_sách[T]` | danh sách; có `[T]` thì mọi phần tử phải là `T` |
| `từ_điển` `từ_điển[K, V]` | từ điển; có `[K, V]` thì mọi khóa là `K`, mọi giá trị là `V` |
| `hàm` `đối_tượng` `lớp` `mô_đun` `mảng_số` | đúng loại đó (`kênh`, `luồng`, `khóa_luồng`... cũng dùng được) |
| tên lớp, ví dụ `Điểm` (hoặc `tv.Điểm`) | đối tượng của lớp đó hoặc lớp con |
| `bất_kỳ` | mọi giá trị |
| `T?` | `T` hoặc `rỗng` |
| `A \| B` | `A` hoặc `B` |

**Kiểm tra hai lần:**

1. **Trước khi chạy** (giống trình biên dịch Rust): chỗ nào chắc chắn sai kiểu thì báo lỗi ngay, chương trình không chạy dòng nào. Ví dụ `đặt x: số = "abc"`, gọi `cộng("a", 1)`, gọi hàm có khai báo kiểu với sai số tham số, `trả về 1.5` trong hàm `: nguyên`. Xem hết mọi lỗi mà không chạy: `vietlang.exe --kiem-tra file.viet`.
2. **Lúc chạy**: mỗi lần gán biến có kiểu (kể cả `x += ...`, `x++`, gán từ trong hàm khác), gán `ds[i] = ...` / `d[khóa] = ...` cho biến có kiểu phần tử, gán thuộc tính có kiểu, truyền tham số và trả về. Sai thì báo lỗi tiếng Việt kèm số dòng, bắt được bằng `thử ... bắt`.

Ghi chú:
- `đặt x: số` (không có giá trị) thì `x` tạm là `rỗng`; mọi lần gán sau phải đúng kiểu.
- `đặt` lại cùng tên với kiểu khác (hoặc không kiểu) thì biến đó không được kiểm tra khi gán nữa.
- Chưa kiểm tra: thêm phần tử bằng hàm (`thêm(ds, x)`, `ds.thêm(x)`), và lệnh gõ ở REPL dùng biến khai báo ở dòng REPL trước. Kiểu `[T]` được kiểm tra trên toàn bộ danh sách mỗi khi truyền tham số / trả về / gán, nên danh sách rất lớn sẽ chậm hơn một chút.

### 13.10 Kiểu liệt kê, khớp mẫu, Kết_quả, hằng (mới, giai đoạn 2)

Giống `enum`, `match`, `Result`, `?` và `let` (bất biến) của Rust. Tất cả là tùy chọn: mã cũ dùng `hằng`, `khớp`, `kiểu_liệt_kê` làm tên biến / tên hàm vẫn chạy như trước, vì các từ này chỉ là từ khóa ở đầu câu lệnh và đúng dạng bên dưới.

**Hằng** (không gán lại được):
```
hằng PI = 3.14
hằng TÊN: chuỗi = "VietLang"
PI = 3          # lỗi trước khi chạy: 'PI' là hằng
```

**Kiểu liệt kê** có dữ liệu kèm theo và phương thức:
```
kiểu_liệt_kê Hình
    Tròn(bán_kính: số)
    Chữ_nhật(rộng: số, cao: số)
    Trống

    hàm diện_tích(): số
        khớp này
            trường_hợp Tròn(r) thì trả về 3.14 * r * r
            trường_hợp Chữ_nhật(a, b) thì trả về a * b
            trường_hợp Trống thì trả về 0
        hết
    hết
hết

đặt h = Hình.Tròn(2)
in(h)                 # Tròn(2)
in(h.bán_kính)        # 2
in(h.diện_tích())     # 12.56
in(h == Hình.Tròn(2)) # đúng
hàm vẽ(x: Hình) ... hết   # tên kiểu liệt kê dùng làm kiểu
```

**khớp** (như `match`): thử từng `trường_hợp` theo thứ tự, chạy trường hợp đầu tiên hợp.
```
khớp giá_trị
    trường_hợp 0 thì in("không")
    trường_hợp 1 đến 9 thì in("một chữ số")       # khoảng (tính cả hai đầu)
    trường_hợp "a", "b" thì in("chữ a hoặc b")      # nhiều mẫu
    trường_hợp Hình.Tròn(r) nếu r > 10 thì in("tròn to")   # tách dữ liệu + điều kiện
    trường_hợp Hình.Tròn(_) thì in("tròn")          # _ : bỏ qua
    trường_hợp x thì in("khác:", x)                 # tên mới: nhận mọi giá trị
hết
```
Có thể dùng `khác` thay cho trường hợp cuối. Với kiểu liệt kê (kể cả `Kết_quả`), bộ kiểm tra **báo lỗi trước khi chạy** nếu `khớp` chưa xét hết các trường hợp và không có `_` / `khác` (giống Rust). Không hợp trường hợp nào lúc chạy thì báo lỗi.

**Kết_quả** (như `Result`): `thành_công(giá_trị)` hoặc `thất_bại(lỗi)`. Kiểu: `Kết_quả`, `Kết_quả[số, chuỗi]`.
```
hàm chia(a: số, b: số): Kết_quả[số, chuỗi]
    nếu b == 0 thì
        trả về thất_bại("chia cho 0")
    hết
    trả về thành_công(a / b)
hết

hàm tính(a, b, c): Kết_quả
    đặt x = chia(a, b)?        # thất_bại thì hàm tính trả ngay thất_bại đó
    đặt y = chia(x, c)?
    trả về thành_công(x + y)
hết

khớp tính(10, 2, 5)
    trường_hợp thành_công(v) thì in("được", v)
    trường_hợp thất_bại(e) thì in("lỗi:", e)
hết
```
- Dấu `?` sau một biểu thức (chỉ dùng trong hàm): `thành_công(v)` thì lấy `v`; `thất_bại(...)` hoặc `rỗng` thì hàm trả ngay giá trị đó; giá trị khác giữ nguyên.
- Dấu `??`: `a ?? b` lấy `b` khi `a` là `rỗng` hoặc `thất_bại`; `thành_công(v) ?? b` là `v`. `b` chỉ được tính khi cần.
- Hàm có sẵn: `là_thành_công(k)`, `là_thất_bại(k)`, `lấy_giá_trị(k)` (thất_bại thì báo lỗi), `giá_trị_hoặc(k, mặc_định)`, `lấy_lỗi(k)`, `thử_gọi(hàm, ...)` (gọi hàm, lỗi thì trả `thất_bại(thông báo)` thay vì dừng chương trình). Dùng được kiểu phương thức: `k.lấy_giá_trị()`.

**Báo lỗi trước khi chạy** (cùng với lỗi kiểu ở 13.9, xem hết bằng `--kiem-tra`): gán lại hoặc khai báo lại hằng, dùng hằng làm biến lặp, trường hợp không có trong kiểu liệt kê (`Hình.Tím`), sai số dữ liệu (`Hình.Tròn(1, 2)`), `khớp` chưa xét hết, `?` trong hàm khai báo kiểu trả về không nhận `Kết_quả`.

### 13.11 Giao diện chung, hàm tổng quát, danh sách có kiểu (mới, giai đoạn 3)

Giống `trait` và generic của Rust. Tất cả là tùy chọn; `giao_diện` và `thực_hiện` vẫn dùng làm tên biến được.

**Giao diện** liệt kê các hàm mà một lớp phải có. Hàm không có thân là hàm bắt buộc; hàm có thân là hàm mặc định (lớp không viết thì dùng hàm này).
```
giao_diện Hình_học
    hàm diện_tích(): số
    hàm tên(): chuỗi
    hàm mô_tả(): chuỗi
        trả về này.tên() + " có diện tích " + chuỗi(này.diện_tích())
    hết
hết

lớp Tròn thực_hiện Hình_học
    hàm khởi_tạo(r)
        này.r = r
    hết
    hàm diện_tích() trả về 3.14 * này.r * này.r hết
    hàm tên() trả về "hình tròn" hết
hết

in(Tròn(2).mô_tả())               # hình tròn có diện tích 12.56
hàm in_hết(ds: danh_sách[Hình_học]) ... hết   # tên giao diện dùng làm kiểu
in(thuộc_lớp(Tròn(1), Hình_học))   # đúng
```
- Một lớp thực hiện được nhiều giao diện: `lớp A kế_thừa B thực_hiện G1, G2`. Hàm có ở lớp cha cũng được tính.
- Giao diện kế thừa giao diện: `giao_diện Con_vật kế_thừa Có_tên`.
- `kiểu_liệt_kê Màu thực_hiện Có_tên` cũng được.
- Thiếu hàm bắt buộc, hoặc hàm có số tham số khác với giao diện: **báo lỗi trước khi chạy** (khi lớp cha biết chắc), nếu không thì báo khi chạy tới câu `lớp`.

**Hàm tổng quát**: tên biến kiểu viết trong `[...]` ngay sau tên hàm.
```
hàm lớn_nhất[T](ds: danh_sách[T]): T
    đặt m: T = ds[0]
    lặp mỗi x trong ds làm
        nếu x > m thì m = x hết
    hết
    trả về m
hết
lớn_nhất([3, 9, 2])        # 9
lớn_nhất(["b", "c"])       # c
lớn_nhất([1, "a"])         # lỗi trước khi chạy: T không thể vừa là số vừa là chuỗi

hàm tổng_dt[T: Hình_học](ds: danh_sách[T]): số ... hết   # ràng buộc: T phải thực hiện Hình_học
hàm cặp[A, B](a: A, b: B) ... hết                        # nhiều biến kiểu
```
- Trong một lần gọi, mỗi biến kiểu là **một** kiểu: số nguyên và số thực cùng là `số`; đối tượng thì là ràng buộc (hoặc `đối_tượng` nếu không có ràng buộc).
- Kiểu trả về được suy theo lần gọi: `đặt s: chuỗi = lớn_nhất([1, 2])` báo lỗi trước khi chạy.

**Danh sách có kiểu phần tử**: biến khai báo `danh_sách[T]` thì `thêm`, `chèn`, `ds[i] = ...` chỉ nhận phần tử kiểu `T`.
```
đặt ds: danh_sách[số] = [1, 2]
thêm(ds, 3)
ds.thêm(4)
thêm(ds, "năm")      # lỗi trước khi chạy (hoặc khi chạy, nếu không biết trước kiểu)
```

### 13.12 Kiểm thử, định dạng mã, dự án `vietlang.json` (mới, giai đoạn 4)

Giống `#[test]`, `cargo test`, `cargo fmt` và `Cargo.toml` của Rust.

**Khối kiểm thử** viết ngay trong file. Chạy bình thường thì bỏ qua; `--kiem-thu` mới chạy.
```
hàm cộng(a, b) trả về a + b hết

kiểm_thử "cộng hai số"
    khẳng_định_bằng(cộng(2, 3), 5)
    khẳng_định(cộng(0, 0) == 0, "phải bằng 0")
    khẳng_định_gần(0.1 + 0.2, 0.3)
    khẳng_định_lỗi(hàm() trả về [1][5] hết, "chỉ số")
hết
```
- `khẳng_định(đk, thông_báo?)`, `khẳng_định_bằng(a, b, thông_báo?)`, `khẳng_định_khác(a, b)`, `khẳng_định_gần(a, b, sai_số?)` (mặc định 1e-9), `khẳng_định_lỗi(hàm, chữ_cần_có?)` (hàm phải báo lỗi; trả về thông báo lỗi).
- Mỗi kiểm thử chạy riêng: một cái lỗi không làm dừng các cái khác. Kiểm thử trả `thất_bại(...)` cũng tính là lỗi.

```
vietlang --kiem-thu                     chạy mọi kiểm thử trong thư mục hiện tại (và thư mục con)
vietlang --kiem-thu a.viet thu_muc     chỉ các file / thư mục này
vietlang --kiem-thu --loc cộng          chỉ kiểm thử có tên chứa "cộng"
```
In `ĐẠT` / `LỖI` (kèm dòng và lý do) cho từng kiểm thử; có lỗi thì mã thoát là 1.

**Định dạng mã**: `vietlang --dinh-dang [file / thư mục]` sắp lề 4 dấu cách theo khối lệnh, bỏ dấu cách thừa cuối dòng, giữ nguyên chuỗi nhiều dòng, chú thích, kiểu xuống dòng (CRLF/LF) và BOM. Chỉ ghi lại khi mã sau khi sắp vẫn y hệt về nghĩa. `--dinh-dang --kiem` chỉ báo file nào chưa đúng định dạng (dùng trong CI), không sửa.

**Dự án**:
```
vietlang --tao-du-an ten_du_an     tạo vietlang.json, chinh.viet, thu_vien.viet (có sẵn kiểm thử), .gitignore
vietlang --chay                    cài thư viện còn thiếu rồi chạy file "chính"
vietlang --goi cai <nguồn>         cài và ghi vào phụ_thuộc (kèm mã băm sha256 để khóa phiên bản)
vietlang --goi cai                 cài lại đủ mọi thư viện trong vietlang.json
vietlang --goi cap_nhat            cập nhật thư viện, ghi mã băm mới
vietlang --goi go <tên>            gỡ và xóa khỏi vietlang.json
```
`vietlang.json`:
```
{ "tên": "ten_du_an", "phiên_bản": "0.1.0", "chính": "chinh.viet",
  "phụ_thuộc": { "toan": { "nguồn": "https://...", "sha256": "..." } } }
```
Thư viện tải về có mã băm khác với file khóa thì dừng, không chạy.

### 13.13 Luồng riêng chạy song song thật (mới, giai đoạn 6)

`luồng_riêng` và `song_song` chạy trên nhiều lõi CPU cùng lúc, không có khóa toàn cục. An toàn theo cách của Rust: mỗi luồng riêng làm việc trên **bản sao** dữ liệu của mình, nên hai luồng không bao giờ cùng sửa một danh sách, từ điển hay đối tượng.

```
hàm nặng(n)
    đặt t = 0
    lặp i từ 1 đến n làm
        t = t + i % 7
    hết
    trả về t
hết
in(song_song([2000000, 2000000, 2000000, 2000000], nặng))   # như ánh_xạ, chạy trên mọi lõi
in(song_song(nặng, [10, 20], 2))                             # viết hàm trước cũng được; 2 = số luồng

đặt t = luồng_riêng(nặng, 5000000)    # giống luồng(...), nhưng chạy song song thật
in(chờ(t))
```

- **Chép vào:** hàm, đối số và biến toàn cục được chép sang luồng riêng. Luồng riêng sửa danh sách được truyền vào thì chỉ sửa bản sao: `ds` bên ngoài không đổi.
- **Chép ra:** kết quả `trả về` và giá trị `gửi` qua kênh được chép lại cho chương trình chính.
- **Dùng chung được:** `kênh`, `khóa_luồng`, thư viện C, lớp / kiểu liệt kê / giao diện / hàm khai báo ở ngoài, và hai kiểu mới:
  - `số_chung(giá_trị_đầu?)`: số nguyên nhiều luồng cùng sửa được: `.cộng(n)`, `.giá_trị()`, `.so_sánh_đổi(cũ, mới)`.
  - `dữ_liệu_chung(giá_trị)`: một giá trị bất kỳ có khóa riêng: `.đọc()`, `.ghi(giá_trị)`, `.sửa(hàm(cũ) ... trả về mới hết)` (cả lần sửa chạy trọn trước khi luồng khác sửa).
- **Báo lỗi trước khi chạy** (như trình biên dịch Rust): hàm chạy bằng `luồng_riêng` / `song_song` mà gán biến ở ngoài hàm (`tổng = tổng + x`) thì báo lỗi ngay, vì thay đổi đó chỉ nằm trên bản sao và sẽ mất. Hãy trả kết quả về, gửi qua kênh, hoặc dùng `số_chung` / `dữ_liệu_chung`.
- Hàm, lớp tạo **bên trong** luồng riêng không gửi ra ngoài được (báo lỗi rõ). Thứ không chép được (luồng cũ, cửa sổ, kết nối mạng…) thì luồng riêng thấy một chỗ trống và báo lỗi nếu dùng tới.
- Lỗi trong luồng riêng được báo lại khi `chờ`; lỗi ở một phần tử của `song_song` dừng các phần tử còn lại và báo phần tử nào. Ctrl+C dừng cả luồng riêng.

Đo trên máy 4 lõi: `song_song` 8 phần việc nặng nhanh hơn chạy lần lượt khoảng 3 đến 4 lần; `luồng(...)` cũ không nhanh hơn vì có khóa toàn cục. `luồng(...)` vẫn giữ nguyên như trước để mã cũ chạy.

### 13.14 Dịch ra mã máy khi chạy (mới, giai đoạn 7)

`vietlang.exe` tự dịch hàm ra mã máy x86-64 ngay lần gọi đầu tiên, không cần viết gì thêm, không cần trình biên dịch C. Hàm được dịch khi:

- chỉ dùng số nguyên, số thực, `đúng` / `sai` và biến cục bộ, tham số (có thể khai báo kiểu `số`, `nguyên`, `thực`, `logic` hoặc không);
- câu lệnh là `đặt`, gán, `nếu`, `khi`, `lặp … từ … đến … [bước …]`, `thoát`, `tiếp`, `trả về`, gọi hàm khác cũng dịch được (kể cả đệ quy, gọi qua lại);
- có ít nhất một vòng lặp hoặc lời gọi hàm (hàm quá ngắn thì không đáng dịch).

Hàm dùng chuỗi, danh sách, từ điển, lớp, `thử … bắt`, hàm vô danh, `in(...)` hay hàm có sẵn thì vẫn chạy bằng bộ thông dịch như trước (trừ mảng số, danh sách số và vài hàm có sẵn, xem mục 13.16). Chương trình không phải sửa gì.

Kết quả luôn giống bộ thông dịch: số nguyên tràn 64 bit tự chuyển sang số nguyên lớn, `/` giữa hai số nguyên chia hết cho ra số nguyên, `//` và `%` làm tròn xuống, chia cho 0 báo lỗi đúng dòng, Ctrl+C dừng được cả vòng lặp vô hạn. Gặp trường hợp mã máy không xử lý, hàm tự quay về bộ thông dịch.

- Tắt: `vietlang --khong-jit chương_trình.viet` hoặc đặt biến môi trường `VIETLANG_JIT=0`.
- Có trên Windows và Linux 64 bit (Intel/AMD). macOS và máy ARM vẫn chạy bằng bộ thông dịch.
- Đo tốc độ: `vi_du/do_toc_do.viet` (bản Rust tương ứng: `cong_cu/do_toc_do/do_toc_do.rs`). Hàm tính toán số nhanh hơn chỉ thông dịch 30 đến 100 lần. Từ giai đoạn 12, biến số thực nằm thẳng trong thanh ghi số thực của CPU (xmm) thay vì đi vòng qua thanh ghi thường: tập Mandelbrot 600×600 mất 29 ms (Rust 23 ms, trước đó 58 ms), cộng 100 triệu số 130 ms (Rust 156 ms), tính số pi 157 ms (Rust 103 ms).

### 13.15 Đối tượng và từ điển nhanh hơn (mới, giai đoạn 8)

Không cần sửa mã; chương trình cũ chạy y như trước, chỉ nhanh hơn:

- Thuộc tính của đối tượng được xếp theo "hình dạng": các đối tượng gán thuộc tính theo cùng thứ tự (thường là trong `khởi_tạo`) dùng chung một bảng vị trí. Mỗi chỗ viết `p.x` trong mã nhớ lần đọc trước, nên lần sau đọc thẳng, không phải tìm theo tên. Đối tượng nhỏ (đến 4 thuộc tính) chỉ tốn một lần cấp phát bộ nhớ.
- `p.phương_thức(...)` và `Lớp(...)` gọi thẳng, không tạo giá trị trung gian. Biến `cha` chỉ được tạo khi phương thức thật sự dùng tới.
- Từ điển mà mọi khóa đều là chuỗi (hoặc mọi khóa đều là số nguyên) dùng bảng băm riêng cho loại khóa đó. Thêm khóa loại khác thì từ điển tự chuyển sang cách lưu chung. Thứ tự khóa, cách so khóa (`1` và `1.0` là cùng một khóa) giữ nguyên.

Đo bằng `vi_du/do_toc_do_chung.viet` (bản Rust: `cong_cu/do_toc_do/do_toc_do_chung.rs`): tạo đối tượng và gọi phương thức nhanh hơn bản 1.5 khoảng 2,4 lần, từ điển khóa chuỗi nhanh hơn khoảng 8%.

### 13.16 Mảng số và danh sách số chạy bằng mã máy (mới, giai đoạn 9)

Phần dịch ra mã máy (mục 13.14) nay nhận thêm hàm làm việc với `mảng_số` và danh sách số. Chương trình không phải sửa gì. Hàm được dịch khi, ngoài các điều kiện ở mục 13.14, nó chỉ dùng thêm:

- đọc `a[i]` và gán `a[i] = x` với `a` là `mảng_số` (mọi kiểu: `byte`, `nguyên16`, `nguyên32`, `nguyên64`, `thực32`, `thực64`);
- đọc `ds[i]` với `ds` là danh sách số nguyên hoặc số thực;
- các hàm có sẵn `độ_dài`, `căn`, `tuyệt_đối`;
- phép `//`, `%`, `/` cho một hằng số nguyên được tính bằng phép dịch bit và phép nhân thay cho phép chia (nhanh hơn nhiều).

Kết quả vẫn giống hệt bộ thông dịch:

- chỉ số âm đếm từ cuối, chỉ số ngoài phạm vi báo đúng lỗi như trước;
- gán vào `mảng_số` vẫn đổi kiểu và cắt bớt như cũ (ví dụ `byte` lấy 8 bit thấp, số thực gán vào mảng nguyên bị bỏ phần lẻ);
- khi mã máy phải dừng giữa chừng để bộ thông dịch chạy lại (ví dụ số vượt 64 bit, phần tử danh sách không phải số), mọi chỗ đã gán vào mảng được trả về giá trị cũ trước, nên không có phần tử nào bị gán hai lần;
- nếu `độ_dài`, `căn`, `tuyệt_đối` bị đặt lại thành hàm khác, hàm tự chạy bằng bộ thông dịch.

Chưa dịch: gán vào danh sách (`ds[i] = x`), tạo mảng hay danh sách mới bên trong hàm, chuỗi, từ điển, lớp. Những hàm đó vẫn chạy bằng bộ thông dịch như trước.

Đo bằng `vi_du/do_toc_do_mang.viet` (bản Rust tương ứng: `cong_cu/do_toc_do/do_toc_do_mang.rs`, dịch bằng `rustc -O`), lần nhanh nhất trong 6 lần chạy:

| Bài | VietLang 1.5 | VietLang mới | Rust |
|---|---|---|---|
| sàng số nguyên tố đến 10 triệu, mảng `byte` | 2444 ms | 79 ms | 46 ms |
| nhân hai ma trận 200×200, mảng `thực64` | 1473 ms | 20 ms | 3 ms |
| cộng danh sách 1 triệu số, 10 lượt | 594 ms | 59 ms | 14 ms |
| đếm tần suất 10 triệu số, mảng `nguyên32` | 1689 ms | 72 ms | 11 ms |

Vậy mã làm việc với mảng số nhanh hơn trước 10 đến 70 lần, chậm hơn Rust khoảng 2 đến 7 lần.

### 13.17 Âm thanh: đọc, ghi WAV, phát mẫu (mới, giai đoạn 11)

Mẫu âm thanh nằm trong `mảng_số` kiểu `thực32` (hoặc `thực64`), mỗi kênh một mảng, giá trị từ -1 đến 1. Hàm xử lý âm thanh viết bằng vòng lặp trên các mảng này được dịch ra mã máy (mục 13.16) nên chạy nhanh gần Rust.

| Hàm | Làm gì |
|---|---|
| `đọc_wav(đường_dẫn)` | đọc file WAV, trả về từ điển `{"tần_số_mẫu", "số_kênh", "số_mẫu", "định_dạng", "thời_lượng", "kênh"}`; `"kênh"` là danh sách mảng_số `thực32`. `đọc_wav(đường_dẫn, "thực64")` trả về mảng `thực64` |
| `thông_tin_wav(đường_dẫn)` | như `đọc_wav` nhưng không đọc mẫu (không có `"kênh"`), dùng để xem nhanh file lớn |
| `ghi_wav(đường_dẫn, kênh, tần_số_mẫu, định_dạng)` | ghi file WAV. `kênh` là một mảng_số (một kênh) hoặc danh sách mảng_số dài bằng nhau. `định_dạng`: `"nguyên8"`, `"nguyên16"` (mặc định), `"nguyên24"`, `"nguyên32"`, `"thực32"`, `"thực64"` |
| `ghi_wav(đường_dẫn, từ_điển, định_dạng)` | ghi lại kết quả của `đọc_wav` (lấy `kênh`, `tần_số_mẫu`, `định_dạng` trong từ điển; `định_dạng` truyền vào thì dùng định dạng đó) |
| `phát_mẫu(kênh, tần_số_mẫu)` | phát ra loa, chờ phát xong; Ctrl+C dừng được. Có trên Windows và Linux (cần ALSA, thường có sẵn) |

```
đặt d = đọc_wav("giong_hat.wav")
lặp mỗi k trong d["kênh"] làm
    tang_am_luong(k, 1.5)        # hàm viết bằng VietLang, chạy bằng mã máy
hết
ghi_wav("giong_hat_to.wav", d, "nguyên24")
```

- Đọc được PCM 8, 16, 24, 32 bit, số thực 32, 64 bit, định dạng mở rộng (WAVE_FORMAT_EXTENSIBLE), file trên 4 GB dạng RF64 / BW64, bỏ qua các khối lạ (LIST, bext...). File bị cắt cụt (ví dụ máy thu âm tắt đột ngột) vẫn đọc được phần còn lại.
- Ghi số nguyên: giá trị ngoài -1..1 bị cắt ở hai đầu, làm tròn gần nhất; đọc rồi ghi lại cùng định dạng giữ nguyên từng mẫu. Dữ liệu trên 4 GB tự ghi dạng RF64. Số nguyên trên 16 bit hoặc trên 2 kênh thì ghi dạng mở rộng như Windows khuyên dùng.
- Lỗi báo bằng tiếng Việt: file không phải WAV, định dạng nén chưa hỗ trợ (MP3, ADPCM...), kênh dài không bằng nhau, định dạng ghi không có...
- Chế độ an toàn (`--an-toan`): `ghi_wav` bị chặn; `đọc_wav`, `thông_tin_wav` chỉ đọc file trong thư mục chương trình.
- Chưa có: phát âm thanh trên macOS, thu âm, ASIO.

Đo bằng `vi_du/do_toc_do_am_thanh.viet` (60 giây âm thanh nổi 48 kHz; bản Rust tương ứng: `cong_cu/do_toc_do/do_toc_do_am_thanh.rs`, dịch bằng `rustc -O`, chỉ dùng thư viện chuẩn), lần nhanh nhất trong 3 lần chạy:

| Bước | VietLang | Rust | VietLang `--khong-jit` |
|---|---|---|---|
| tạo sóng (hai kênh) | 39 ms | 16 ms | 1322 ms |
| ghi WAV 24 bit | 37 ms | 22 ms | |
| đọc WAV | 21 ms | 25 ms | |
| lọc thấp qua (biquad, hai kênh) | 32 ms | 13 ms | 1621 ms |
| nén mềm (hai kênh) | 17 ms | 4 ms | 885 ms |
| ghi WAV số thực | 9 ms | 9 ms | |

Đọc, ghi file nhanh ngang Rust; hàm xử lý mẫu chậm hơn Rust 2 đến 4 lần (Rust dùng lệnh SIMD xử lý nhiều mẫu một lúc) và nhanh hơn chạy bằng bộ thông dịch 40 đến 50 lần.

### 13.18 Danh sách số lưu thẳng số, vòng lặp dịch riêng (mới, giai đoạn 13)

- Danh sách chỉ gồm số nguyên 64 bit (hoặc chỉ gồm số thực) lưu thẳng dãy số. Danh sách tạo bằng `[1, 2, 3]`, `dải(...)`, hoặc danh sách rỗng được `thêm` số đầu tiên đều lưu theo cách này. Gán, thêm phần tử khác loại (chuỗi, số thực vào danh sách số nguyên, số nguyên lớn...) thì danh sách tự chuyển sang cách lưu chung. Chương trình không thấy khác gì: in ra, so sánh, lỗi, thông báo y như trước.
- Mã máy đọc, ghi phần tử và `thêm(ds, x)` thẳng vào dãy số (`x` cùng loại số với danh sách). Hết chỗ thì bộ thông dịch cấp thêm chỗ một lần rồi chạy lại.
- Vòng lặp `lặp v từ a đến b` có từ 64 lần lặp trở lên được dịch riêng ra mã máy nếu thân vòng lặp chỉ có những câu lệnh mã máy làm được, kể cả khi cả hàm không dịch được. Chạy xong, các biến vòng lặp đã gán được ghi lại vào chương trình; gặp trường hợp hiếm (tràn số, chỉ số ngoài phạm vi, phần tử khác loại...) thì mảng, danh sách được trả về như cũ và bộ thông dịch chạy lại cả vòng lặp. Vòng lặp có `trả về` thì không dịch riêng.
- `sắp_xếp` danh sách số nguyên dùng sắp xếp theo cơ số; `dải`, `đảo`, `tổng`, `lớn_nhất`, `nhỏ_nhất`, `chứa` và phép so sánh `==` làm thẳng trên dãy số.

### 13.19 Chuỗi nhanh hơn (mới, giai đoạn 14)

- `s[i]`, `s[a:b]`, `độ_dài(s)` không đếm lại từ đầu chuỗi mỗi lần: đi qua một chuỗi dài bằng chỉ số giờ tốn thời gian tỉ lệ với độ dài chuỗi (trước đây theo bình phương). Kết quả, lỗi chỉ số giữ nguyên.
- `s = s + x` lặp nhiều lần không chép lại cả chuỗi mỗi lần. Chuỗi cũ vẫn giữ nguyên giá trị.
- `nối` danh sách chuỗi chép một lần; danh sách được `thêm` ở mỗi lần lặp của `lặp ... từ ... đến` được cấp sẵn chỗ.

### 13.20 Kho gói chung (mới, giai đoạn 15)

Giống crates.io của Rust: các gói đăng chung một chỗ (mặc định thư mục `kho_goi/` trong kho mã VietLang trên GitHub), tìm và cài bằng tên.

- `vietlang --goi tim [từ]`: tìm gói theo tên hoặc mô tả (không phân biệt dấu).
- `vietlang --goi thong_tin <tên>`: mô tả, tác giả, các phiên bản và mã băm.
- `vietlang --goi cai <tên>` cài bản mới nhất, `vietlang --goi cai <tên>@1.2.0` cài đúng một phiên bản. Chỉ tải qua `https://`; nội dung phải đúng mã băm sha256 ghi trong kho, không khớp thì không cài. Trong dự án có `vietlang.json`, gói được ghi vào file dự án kèm mã băm (máy khác chạy `vietlang --chay` cài lại đúng nội dung đó).
- `vietlang --goi cap_nhat [tên]`: gói cài từ kho được cập nhật lên bản mới nhất trong kho.
- `vietlang --goi dang <file.viet> <tên> <phiên_bản> ["mô tả"]`: kiểm tra cú pháp, chạy các khối `kiểm_thử` (phải đạt hết), tính mã băm và tạo sẵn các file chỉ mục trong thư mục `kho_goi_moi/` để gửi yêu cầu gộp vào kho. Phiên bản đã đăng không đổi được.
- Biến môi trường `VIETLANG_KHO` (phải là `https://`) để dùng kho khác.

Kho có sẵn các gói `toan_hoc`, `thong_ke`, `chuoi_them`. Cách đăng gói: `kho_goi/README.md`.

### 13.21 Giao diện cửa sổ trên Linux và macOS (mới, giai đoạn 16)

Cùng một chương trình giao diện (mục 13.7) giờ chạy trên cả ba hệ điều hành, không phải sửa dòng nào: `tạo cửa sổ`, `tạo nút`, `tạo nhãn`, `tạo ô nhập`, màu, viền, cỡ chữ, `bên cạnh`, `khi bấm nút ... thì`, hẹn giờ, hộp thoại, `chụp_cửa_sổ` và mọi hàm giao diện khác đều có đủ.

- Linux: dùng GTK 3 có sẵn trên máy (`libgtk-3.so.0`), mở trên X11 hoặc Wayland. Không cần cài thêm gì khi biên dịch; máy không có GTK hoặc không có màn hình thì báo lỗi tiếng Việt thay vì dừng đột ngột.
- macOS: dùng Cocoa (AppKit) của hệ điều hành.
- Vị trí, cỡ, màu các phần tử giống bản Windows (ô nhập cao từ 60 điểm trở lên là ô nhiều dòng).
- `phát_âm_thanh` vẫn chỉ có trên Windows; trên Linux/macOS báo lỗi kèm cách thay bằng `phát_mẫu(đọc_wav("tệp.wav"))`.

Kiểm thử tự động chạy chính bài kiểm tra giao diện của bản Windows (`tests/t6_giaodien.viet`) trên Linux (màn hình ảo Xvfb) và macOS, so từng dòng kết quả in ra và đếm màu trong ảnh chụp cửa sổ.

## 14. Những thứ VietLang **chưa** có

Khối lệnh không dùng `{}`. `++` / `--` chỉ dùng làm câu lệnh riêng, không dùng bên trong biểu thức (`a = b++` là lỗi).
Chỉ hàm tính toán số, đọc ghi `mảng_số` và đọc danh sách số mới được dịch ra mã máy (mục 13.14, 13.16); phần còn lại vẫn là bộ thông dịch (tốc độ cỡ Python). `--dong-goi` gói bộ thông dịch + mã vào một .exe chứ chưa tạo .exe toàn mã máy.

Hàm có sẵn dùng sai số lượng tham số hoặc sai kiểu sẽ báo lỗi tiếng Việt kèm số dòng.

## 15. Chạy, đóng gói thành .exe

```
vietlang.exe                      mở REPL (gõ lệnh trực tiếp, :q để thoát)
vietlang.exe file.viet a b        chạy file, đối_số() = ["a", "b"]
vietlang.exe -c "in(1 + 2)"       chạy một đoạn mã
vietlang.exe --dong-goi file.viet [-o ten.exe] [--giao-dien | --console]
vietlang.exe --an-toan file.viet   chạy mã chưa tin cậy ở chế độ an toàn (mục 13.8)
vietlang.exe --go-loi file.viet    chạy từng bước để gỡ lỗi
vietlang.exe --kiem-tra file.viet  chỉ kiểm tra cú pháp và kiểu, báo mọi lỗi, không chạy (mục 13.9)
vietlang.exe --goi cai|ds|go|cap_nhat ...   quản lý gói
vietlang.exe -v | -h              phiên bản | trợ giúp
```

- `--dong-goi` tạo ra một file `.exe` chạy độc lập (không cần `vietlang.exe`, không cần cài gì). File `.viet` chính và các mô đun được `nạp "đường/dẫn/cố/định"` đều được nhúng vào trong. Đường dẫn `nạp` tính toán lúc chạy (ví dụ `nạp tên_biến`) thì không nhúng được, và chương trình sẽ báo cảnh báo lúc đóng gói.
- File dữ liệu mà chương trình đọc bằng `đọc_file` **không** được nhúng; chúng vẫn nằm ngoài đĩa.
- Chạy `.exe` bằng cách bấm đúp thì cửa sổ chờ nhấn Enter trước khi đóng, để kịp đọc kết quả.
- Nhấn Ctrl+C một lần để dừng chương trình; hai lần liên tiếp để thoát ngay.
- Mã thoát: 0 bình thường, 1 có lỗi trong chương trình, 2 không đọc được file, hoặc `dừng_hẳn(mã)`.

Khác biệt nhỏ giữa bản `.exe` và bản Python: độ sâu đệ quy tối đa 10000 (Python: 3000); số nguyên vượt giới hạn 64-bit tự chuyển sang số lớn nên kết quả vẫn đúng.

---

## 16. Ví dụ hoàn chỉnh

```
# Trò chơi đoán số
đặt bí_mật = ngẫu_nhiên(1, 100)
đặt lần = 0
đặt thắng = sai
khi không thắng làm
    đặt đoán = số(nhập("Đoán số (1-100): "))
    lần += 1
    nếu đoán == bí_mật thì
        in("Đúng rồi! Bạn đoán trong", lần, "lần.")
        thắng = đúng
    khác nếu đoán < bí_mật thì
        in("Số bí mật lớn hơn.")
    khác
        in("Số bí mật nhỏ hơn.")
    hết
hết
```

```
# Đếm số lần xuất hiện của từng từ
đặt câu = "một hai một ba hai một"
đặt đếm = {}
lặp mỗi từ_đơn trong tách(câu) làm
    nếu chứa(đếm, từ_đơn) thì
        đếm[từ_đơn] += 1
    khác
        đếm[từ_đơn] = 1
    hết
hết
lặp mỗi k trong khóa(đếm) làm
    in(k, ":", đếm[k])
hết
```

Xem thêm `vidu.viet` (cơ bản) và `vidu_nang_cao.viet` + `thu_vien.viet` (lớp, kế thừa, mô đun, JSON, file) để có thêm nhiều ví dụ chạy được.
