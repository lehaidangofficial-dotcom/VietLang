// Bản Rust của vi_du/do_toc_do_am_thanh.viet để so tốc độ (chỉ dùng thư viện chuẩn).
// Dịch: rustc --edition 2021 -O do_toc_do_am_thanh.rs    Chạy: ./do_toc_do_am_thanh
use std::f64::consts::PI;
use std::fs;
use std::io::{BufWriter, Write};
use std::time::Instant;

fn tao_song(a: &mut [f32], h1: f64, h2: f64, s1: f64, s2: f64, bien_do: f64) {
    let (mut y1, mut y2, mut z1, mut z2) = (0.0f64, -s1, 0.0f64, -s2);
    for v in a.iter_mut() {
        let y = h1 * y1 - y2;
        y2 = y1;
        y1 = y;
        let z = h2 * z1 - z2;
        z2 = z1;
        z1 = z;
        *v = (bien_do * (0.8 * y + 0.2 * z)) as f32;
    }
}

fn loc_bac2(a: &mut [f32], b0: f64, b1: f64, b2: f64, a1: f64, a2: f64) {
    let (mut x1, mut x2, mut y1, mut y2) = (0.0f64, 0.0f64, 0.0f64, 0.0f64);
    for v in a.iter_mut() {
        let x = *v as f64;
        let y = b0 * x + b1 * x1 + b2 * x2 - a1 * y1 - a2 * y2;
        x2 = x1;
        x1 = x;
        y2 = y1;
        y1 = y;
        *v = y as f32;
    }
}

fn nen_mem(a: &mut [f32], tang: f64) {
    for v in a.iter_mut() {
        let x = *v as f64 * tang;
        *v = (x / (1.0 + x.abs())) as f32;
    }
}

fn ghi_wav(p: &str, kenh: &[&[f32]], tan_so: u32, bit: u16, so_thuc: bool) {
    let ch = kenh.len() as u16;
    let n = kenh[0].len();
    let bpm = (bit / 8) as usize;
    let data = (n * ch as usize * bpm) as u32;
    let mo_rong = !so_thuc && bit > 16;
    let fmt_co: u32 = if mo_rong {
        40
    } else if so_thuc {
        18
    } else {
        16
    };
    let mut w = BufWriter::with_capacity(1 << 20, fs::File::create(p).unwrap());
    let them = if so_thuc { 12 } else { 0 };
    w.write_all(b"RIFF").unwrap();
    w.write_all(&(4 + 8 + fmt_co + them + 8 + data + (data & 1)).to_le_bytes())
        .unwrap();
    w.write_all(b"WAVEfmt ").unwrap();
    w.write_all(&fmt_co.to_le_bytes()).unwrap();
    let tag: u16 = if mo_rong {
        0xFFFE
    } else if so_thuc {
        3
    } else {
        1
    };
    w.write_all(&tag.to_le_bytes()).unwrap();
    w.write_all(&ch.to_le_bytes()).unwrap();
    w.write_all(&tan_so.to_le_bytes()).unwrap();
    w.write_all(&(tan_so * ch as u32 * bpm as u32).to_le_bytes())
        .unwrap();
    w.write_all(&(ch * bpm as u16).to_le_bytes()).unwrap();
    w.write_all(&bit.to_le_bytes()).unwrap();
    if mo_rong {
        w.write_all(&22u16.to_le_bytes()).unwrap();
        w.write_all(&bit.to_le_bytes()).unwrap();
        w.write_all(&3u32.to_le_bytes()).unwrap();
        w.write_all(&[
            1, 0, 0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xAA, 0, 0x38, 0x9B, 0x71,
        ])
        .unwrap();
    } else if so_thuc {
        w.write_all(&0u16.to_le_bytes()).unwrap();
    }
    if so_thuc {
        w.write_all(b"fact").unwrap();
        w.write_all(&4u32.to_le_bytes()).unwrap();
        w.write_all(&(n as u32).to_le_bytes()).unwrap();
    }
    w.write_all(b"data").unwrap();
    w.write_all(&data.to_le_bytes()).unwrap();
    for i in 0..n {
        for k in kenh {
            let x = k[i] as f64;
            if so_thuc {
                w.write_all(&(x as f32).to_le_bytes()).unwrap();
            } else {
                let m = (1i64 << (bit - 1)) as f64;
                let v = (x * m).round().clamp(-m, m - 1.0) as i32;
                w.write_all(&v.to_le_bytes()[..bpm]).unwrap();
            }
        }
    }
    w.flush().unwrap();
}

fn doc_wav24(p: &str) -> Vec<Vec<f32>> {
    let b = fs::read(p).unwrap();
    let mut pos = 12;
    let mut ch = 0usize;
    loop {
        let ten = &b[pos..pos + 4];
        let n = u32::from_le_bytes(b[pos + 4..pos + 8].try_into().unwrap()) as usize;
        if ten == b"fmt " {
            ch = u16::from_le_bytes(b[pos + 10..pos + 12].try_into().unwrap()) as usize;
        } else if ten == b"data" {
            let du = &b[pos + 8..pos + 8 + n];
            let so = n / (3 * ch);
            let mut out = vec![vec![0f32; so]; ch];
            let mut q = 0;
            for i in 0..so {
                for c in 0..ch {
                    let v = ((du[q] as u32) << 8
                        | (du[q + 1] as u32) << 16
                        | (du[q + 2] as u32) << 24) as i32
                        >> 8;
                    out[c][i] = (v as f64 / 8388608.0) as f32;
                    q += 3;
                }
            }
            return out;
        }
        pos += 8 + n + (n & 1);
    }
}

fn main() {
    let tan_so = 48000u32;
    let n = tan_so as usize * 60;
    let w1 = 2.0 * PI * 440.0 / tan_so as f64;
    let w2 = 2.0 * PI * 3000.0 / tan_so as f64;
    let mut trai = vec![0f32; n];
    let mut phai = vec![0f32; n];
    let tep = "do_toc_do_am_thanh_tam.wav";
    let t = Instant::now();
    tao_song(
        &mut trai,
        2.0 * w1.cos(),
        2.0 * w2.cos(),
        w1.sin(),
        w2.sin(),
        0.5,
    );
    tao_song(
        &mut phai,
        2.0 * w1.cos(),
        2.0 * w2.cos(),
        w1.sin(),
        w2.sin(),
        0.4,
    );
    println!("tạo sóng ms: {}", t.elapsed().as_millis());
    let t = Instant::now();
    ghi_wav(tep, &[&trai, &phai], tan_so, 24, false);
    println!("ghi WAV 24 bit ms: {}", t.elapsed().as_millis());
    let t = Instant::now();
    let mut k = doc_wav24(tep);
    println!("đọc WAV ms: {}", t.elapsed().as_millis());
    let w0 = 2.0 * PI * 2000.0 / tan_so as f64;
    let al = w0.sin() / (2.0 * 0.707);
    let c = w0.cos();
    let a0 = 1.0 + al;
    let t = Instant::now();
    for a in k.iter_mut() {
        loc_bac2(
            a,
            (1.0 - c) / 2.0 / a0,
            (1.0 - c) / a0,
            (1.0 - c) / 2.0 / a0,
            -2.0 * c / a0,
            (1.0 - al) / a0,
        );
    }
    println!("lọc thấp qua ms: {}", t.elapsed().as_millis());
    let t = Instant::now();
    for a in k.iter_mut() {
        nen_mem(a, 3.0);
    }
    println!("nén mềm ms: {}", t.elapsed().as_millis());
    let t = Instant::now();
    ghi_wav(tep, &[&k[0], &k[1]], tan_so, 32, true);
    println!("ghi WAV số thực ms: {}", t.elapsed().as_millis());
    fs::remove_file(tep).unwrap();
}
