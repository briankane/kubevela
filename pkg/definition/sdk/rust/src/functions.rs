//! A crate program that is also its packages' server: it prints the crate,
//! or, where the crate installs it as a package's server, answers that
//! package's calls.

use std::io::{BufRead, BufReader, Read, Write};
use std::net::{TcpListener, TcpStream};

use crate::crates::Crate;

/// Handler answers one function's calls: its params as JSON in, its returns
/// as JSON out, or why it failed.
pub type Handler = fn(&str) -> Result<String, String>;

/// serve answers calls to handlers on port, one connection at a time: a POST
/// to /<function> with its params, replied to with its returns. Handlers are
/// named by function.
pub fn serve(handlers: &[(&str, Handler)], port: u16) -> std::io::Result<()> {
    let listener = TcpListener::bind(("0.0.0.0", port))?;
    for stream in listener.incoming() {
        let _ = answer(stream?, handlers);
    }
    Ok(())
}

/// answer reads one request from stream and writes its reply.
fn answer(mut stream: TcpStream, handlers: &[(&str, Handler)]) -> std::io::Result<()> {
    let mut reader = BufReader::new(stream.try_clone()?);
    let mut request = String::new();
    reader.read_line(&mut request)?;
    let mut length = 0;
    loop {
        let mut header = String::new();
        reader.read_line(&mut header)?;
        let header = header.trim_end();
        if header.is_empty() {
            break;
        }
        if let Some((k, v)) = header.split_once(':') {
            if k.eq_ignore_ascii_case("content-length") {
                length = v.trim().parse().unwrap_or(0);
            }
        }
    }
    let mut body = vec![0; length];
    reader.read_exact(&mut body)?;
    let mut parts = request.split_whitespace();
    let (method, path) = (parts.next().unwrap_or(""), parts.next().unwrap_or(""));
    let name = path.trim_start_matches('/').split('?').next().unwrap_or("");
    let found = handlers.iter().find(|(n, _)| *n == name).map(|(_, h)| h);
    let (status, kind, reply) = match (method, found) {
        ("POST", Some(h)) => {
            let params = String::from_utf8_lossy(&body);
            match h(if params.is_empty() { "{}" } else { &params }) {
                Ok(r) => ("200 OK", "application/json", r),
                Err(e) => ("500 Internal Server Error", "text/plain", e),
            }
        }
        _ => ("404 Not Found", "text/plain", String::new()),
    };
    write!(stream, "HTTP/1.1 {status}\r\nContent-Type: {kind}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{reply}", reply.len())?;
    stream.flush()
}

/// main prints c's document, or serves handlers on PORT where VELA_PACKAGE
/// names the package the crate installs this program to answer.
pub fn main(c: &Crate, handlers: &[(&str, Handler)]) {
    let Ok(member) = std::env::var("VELA_PACKAGE") else {
        print!("{}", c.publish());
        return;
    };
    let port = std::env::var("PORT").ok().and_then(|p| p.parse().ok()).unwrap_or(8080);
    if handlers.is_empty() {
        eprintln!("package {member}: no handlers");
        std::process::exit(1);
    }
    if let Err(e) = serve(handlers, port) {
        eprintln!("package {member}: {e}");
        std::process::exit(1);
    }
}
