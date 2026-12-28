use arbeiter_auth_sdk::AuthClient;
use std::io::{Read, Write};
use std::net::TcpListener;
use std::thread;

fn mock_server(count: usize) -> (String, thread::JoinHandle<Vec<String>>) {
    let listener = TcpListener::bind("127.0.0.1:0").unwrap();
    let address = format!("http://{}", listener.local_addr().unwrap());
    let handle = thread::spawn(move || {
        let mut requests = Vec::new();
        for index in 0..count {
            let (mut stream, _) = listener.accept().unwrap();
            let mut data = Vec::new();
            let mut buffer = [0u8; 2048];
            loop {
                let n = stream.read(&mut buffer).unwrap();
                if n == 0 { break; }
                data.extend_from_slice(&buffer[..n]);
                if complete(&data) { break; }
            }
            requests.push(String::from_utf8_lossy(&data).to_string());
            let payload = if index == 0 { r#"{"id":"u1"}"# } else { r#"{"email":"user@example.test"}"# };
            let cookie = if index == 0 { "Set-Cookie: session=opaque; Path=/; HttpOnly\r\n" } else { "" };
            write!(stream,"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n{cookie}Content-Length: {}\r\nConnection: close\r\n\r\n{payload}",payload.len()).unwrap();
        }
        requests
    });
    (address, handle)
}

/// Whether the headers and the whole body have arrived.
fn complete(data: &[u8]) -> bool {
    let text = String::from_utf8_lossy(data).to_ascii_lowercase();
    let Some((head, body)) = text.split_once("\r\n\r\n") else { return false };
    let length = head.lines().find_map(|line| line.strip_prefix("content-length:")).map_or(0, |n| n.trim().parse().unwrap());
    body.len() >= length
}

#[test]
fn retains_session_cookie_and_decodes_user() {
    let (base, server) = mock_server(2);
    let client = AuthClient::new(base).unwrap();
    client.sign_in("user@example.test","password").unwrap();
    let user = client.me().unwrap().unwrap();
    assert_eq!(user["email"],"user@example.test");
    let requests=server.join().unwrap();
    assert!(requests[1].to_ascii_lowercase().contains("cookie: session=opaque"));
}

#[test]
fn calls_invitation_and_transfer_endpoints() {
    let (base, server) = mock_server(6);
    let client = AuthClient::new(base).unwrap();
    client.transfer_organization("o/1", "u1", "secret").unwrap();
    client.list_organization_invitations("o1").unwrap();
    client.cancel_invitation("o1", "u1").unwrap();
    client.list_invitations().unwrap();
    client.accept_invitation("o1").unwrap();
    client.decline_invitation("o1").unwrap();
    let requests = server.join().unwrap();
    let lines: Vec<_> = requests.iter().map(|request| request.lines().next().unwrap()).collect();
    assert_eq!(lines, [
        "POST /v1/organizations/o%2F1/transfer HTTP/1.1",
        "GET /v1/organizations/o1/invitations HTTP/1.1",
        "DELETE /v1/organizations/o1/invitations/u1 HTTP/1.1",
        "GET /v1/invitations HTTP/1.1",
        "POST /v1/invitations/o1/accept HTTP/1.1",
        "DELETE /v1/invitations/o1 HTTP/1.1",
    ]);
    assert!(requests[0].contains(r#""user_id":"u1""#) && requests[0].contains(r#""password":"secret""#));
}
