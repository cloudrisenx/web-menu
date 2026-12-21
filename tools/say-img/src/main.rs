// say-img <input> <outdir> <basename>
// Membaca JPG/PNG/WebP, memutar sesuai EXIF, memotong tengah 4:3, menulis
// <basename>-400.webp dan <basename>-800.webp (lossy). Satu proses, satu gambar.
use image::{imageops::FilterType, DynamicImage, ImageDecoder, ImageReader, Limits};
use std::{env, fs, path::Path, process::ExitCode};

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(e) => {
            eprintln!("say-img: {e}");
            ExitCode::FAILURE
        }
    }
}

fn run() -> Result<(), String> {
    let a: Vec<String> = env::args().collect();
    if a.len() != 4 {
        return Err("usage: say-img <input> <outdir> <basename>".into());
    }
    let (input, outdir, base) = (&a[1], Path::new(&a[2]), &a[3]);
    if base.is_empty() || !base.chars().all(|c| c.is_ascii_alphanumeric() || c == '-') {
        return Err("basename tidak valid".into());
    }

    let mut limits = Limits::default();
    limits.max_image_width = Some(10_000);
    limits.max_image_height = Some(10_000);
    limits.max_alloc = Some(256 * 1024 * 1024);
    let mut reader = ImageReader::open(input)
        .map_err(|e| format!("buka: {e}"))?
        .with_guessed_format()
        .map_err(|e| format!("format: {e}"))?;
    reader.limits(limits);
    let mut dec = reader.into_decoder().map_err(|e| format!("decode: {e}"))?;
    let orient = dec.orientation().map_err(|e| format!("exif: {e}"))?;
    let mut img = DynamicImage::from_decoder(dec).map_err(|e| format!("decode: {e}"))?;
    img.apply_orientation(orient);

    for w in [400u32, 800] {
        let h = w * 3 / 4;
        let rgb = img.resize_to_fill(w, h, FilterType::Triangle).to_rgb8();
        let out = webp::Encoder::from_rgb(rgb.as_raw(), w, h).encode(78.0);
        let tmp = outdir.join(format!(".{base}-{w}.tmp"));
        fs::write(&tmp, &*out).map_err(|e| format!("tulis: {e}"))?;
        fs::rename(&tmp, outdir.join(format!("{base}-{w}.webp"))).map_err(|e| format!("rename: {e}"))?;
    }
    Ok(())
}
