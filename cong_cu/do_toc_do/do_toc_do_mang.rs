// Bản Rust của vi_du/do_toc_do_mang.viet (cùng thuật toán, cùng kích thước).
// Dịch: rustc -O do_toc_do_mang.rs
use std::time::Instant;

fn sang_nt(a: &mut [u8], n: usize) -> i64 {
    for i in 2..=n {
        a[i] = 1;
    }
    let mut i = 2;
    while i * i <= n {
        if a[i] == 1 {
            let mut j = i * i;
            while j <= n {
                a[j] = 0;
                j += i;
            }
        }
        i += 1;
    }
    let mut dem = 0i64;
    for k in 2..=n {
        dem += a[k] as i64;
    }
    dem
}

fn nhan_ma_tran(a: &[f64], b: &[f64], c: &mut [f64], n: usize) -> f64 {
    for i in 0..n {
        for j in 0..n {
            let mut s = 0.0;
            for k in 0..n {
                s += a[i * n + k] * b[k * n + j];
            }
            c[i * n + j] = s;
        }
    }
    c[n * n - 1]
}

fn tong_ds(ds: &[i64]) -> i64 {
    let mut t = 0;
    for _ in 0..10 {
        for x in ds {
            t += x % 7;
        }
    }
    t
}

fn tan_suat(dem: &mut [i32], n: i64) -> i32 {
    let mut x: i64 = 12345;
    for _ in 0..n {
        x = (x * 1103515245 + 12345) % 2147483648;
        dem[(x % 1000) as usize] += 1;
    }
    *dem.iter().max().unwrap()
}

fn main() {
    let n = 10_000_000;
    let mut a = vec![0u8; n + 1];
    let t = Instant::now();
    let kq = sang_nt(&mut a, n);
    println!("sang_nt(1e7) {} ms: {}", kq, t.elapsed().as_millis());

    let m = 200;
    let a: Vec<f64> = (0..m * m).map(|i| (i % 17) as f64 * 0.5).collect();
    let b: Vec<f64> = (0..m * m).map(|i| (i % 13) as f64 * 0.25).collect();
    let mut c = vec![0.0; m * m];
    let t = Instant::now();
    let kq = nhan_ma_tran(&a, &b, &mut c, m);
    println!("ma_tran(200) {} ms: {}", kq, t.elapsed().as_millis());

    let ds: Vec<i64> = (0..1_000_000).collect();
    let t = Instant::now();
    let kq = tong_ds(&ds);
    println!("tong_ds(1e6 x10) {} ms: {}", kq, t.elapsed().as_millis());

    let mut dem = vec![0i32; 1000];
    let t = Instant::now();
    let kq = tan_suat(&mut dem, 10_000_000);
    println!("tan_suat(1e7) {} ms: {}", kq, t.elapsed().as_millis());
}
