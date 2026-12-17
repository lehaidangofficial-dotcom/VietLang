// Bản Rust của vi_du/do_toc_do_chung.viet (cùng bài, cùng kết quả) để so tốc độ.
// Dịch: rustc -O do_toc_do_chung.rs    Chạy: ./do_toc_do_chung 1000000
use std::collections::HashMap;
use std::time::Instant;
#[derive(Clone, Copy)]
struct Diem {
    x: i64,
    y: i64,
}
impl Diem {
    fn cong(&self, d: &Diem) -> Diem {
        Diem {
            x: self.x + d.x,
            y: self.y + d.y,
        }
    }
}
fn ds_so(n: usize) -> i64 {
    let mut ds = Vec::new();
    for i in 0..n {
        ds.push((i as i64 * 7919) % 10007);
    }
    let mut t = 0i64;
    for i in 0..n {
        t += ds[i];
    }
    let mut s = ds.clone();
    s.sort();
    t + s[n / 2]
}
fn tu_dien(n: usize) -> i64 {
    let mut d: HashMap<String, i64> = HashMap::new();
    for i in 0..n {
        let k = format!("k{}", i % 1000);
        *d.entry(k).or_insert(0) += 1;
    }
    d.len() as i64 + d["k7"]
}
fn chuoi(n: usize) -> i64 {
    let mut p = Vec::new();
    for i in 0..n {
        p.push(i.to_string());
    }
    p.join(",").len() as i64
}
fn doi_tuong(n: usize) -> i64 {
    let mut p = Box::new(Diem { x: 0, y: 0 });
    let b = Box::new(Diem { x: 1, y: 2 });
    for _ in 0..n {
        p = Box::new(p.cong(&b));
    }
    p.x + p.y
}
enum Cay {
    La,
    Nut(Box<Cay>, Box<Cay>),
}
fn cay(d: u32) -> Cay {
    if d == 0 {
        Cay::La
    } else {
        Cay::Nut(Box::new(cay(d - 1)), Box::new(cay(d - 1)))
    }
}
fn dem(t: &Cay) -> i64 {
    match t {
        Cay::La => 1,
        Cay::Nut(a, b) => 1 + dem(a) + dem(b),
    }
}
fn main() {
    macro_rules! d {
        ($t:expr, $e:expr) => {{
            let t = Instant::now();
            let r = $e;
            println!("{} {} ms: {}", $t, r, t.elapsed().as_millis());
        }};
    }
    let n: usize = std::env::args().nth(1).unwrap().parse().unwrap();
    d!("danh_sach(1e6)", ds_so(n));
    d!("tu_dien(1e6)", tu_dien(n));
    d!("chuoi(1e6)", chuoi(n));
    d!("doi_tuong(1e6)", doi_tuong(n));
    d!("cay(18)", dem(&cay(18)));
}
