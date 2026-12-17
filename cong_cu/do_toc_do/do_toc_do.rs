// Bản Rust của vi_du/do_toc_do.viet để so tốc độ.
// Dịch: rustc -O do_toc_do.rs    Chạy: ./do_toc_do 32 100000000 2000000 600
use std::time::Instant;
fn fib(n: i64) -> i64 { if n < 2 { n } else { fib(n - 1) + fib(n - 2) } }
fn tong(n: i64) -> i64 { let mut s = 0i64; for i in 1..=n { s += i * i % 7; } s }
fn pi(n: i64) -> f64 { let mut s = 0.0; let mut d = 1.0; for k in 0..n { s += d / (2 * k + 1) as f64; d = -d; } 4.0 * s }
fn nt(n: i64) -> i64 { let mut c = 0; for x in 2..=n { let mut d = 2; let mut la = true; while d * d <= x { if x % d == 0 { la = false; break; } d += 1; } if la { c += 1; } } c }
fn mandel(n: i64) -> i64 { let mut c = 0; for py in 0..n { for px in 0..n {
  let cx = px as f64 * 3.0 / n as f64 - 2.0; let cy = py as f64 * 2.0 / n as f64 - 1.0;
  let (mut x, mut y, mut k) = (0.0f64, 0.0f64, 0);
  while k < 100 && x * x + y * y <= 4.0 { let t = x * x - y * y + cx; y = 2.0 * x * y + cy; x = t; k += 1; }
  if k == 100 { c += 1; } } } c }
fn main() {
  let a: Vec<i64> = std::env::args().skip(1).map(|x| x.parse().unwrap()).collect();
  macro_rules! d { ($t:expr, $e:expr) => {{ let t = Instant::now(); let r = $e; println!("{} {} ms: {}", $t, r, t.elapsed().as_millis()); }} }
  d!("fib(32)", fib(a[0])); d!("tong(1e8)", tong(a[1])); d!("pi(1e8)", pi(a[1])); d!("nguyen_to(2e6)", nt(a[2])); d!("mandel(600)", mandel(a[3]));
}
