//! Wire framing checks shared with the other SDKs: refused verbs,
//! parameters and chunk ids, and linear-time chunk cuts.

use tsp_sdk::wire::{Blob, Encoder, chunks, encode};
use tsp_sdk::{Error, wire::Message};

/// Parameter values that would break the framing.
const BAD_VALUES: &[&str] = &[
	"image/png\x1b\\\x1b]52;c;ZGF0YQ==\x07",
	"text/plain; charset=utf-8",
	"a;b",
	"a b",
	"a\nb",
	"a\x7f",
	"é",
];

#[test]
fn encode_refuses_bytes_that_break_the_framing() {
	for &value in BAD_VALUES {
		assert!(encode("b", &[("mime", value)], b"", 100, "1").is_empty(), "value {value:?}");
		assert!(
			matches!(Blob::new(b"hi".to_vec(), Some(value.to_owned())), Err(Error::InvalidMessage(_))),
			"mime {value:?}"
		);
		assert!(encode(value, &[], b"", 100, "1").is_empty(), "verb {value:?}");
		assert!(
			encode("f", &[], b"0123456789", 5, value).is_empty(),
			"chunk {value:?}"
		);
	}
	for key in ["", "a=b", "a.b", "a\x1b"] {
		assert!(encode("b", &[(key, "v")], b"", 100, "1").is_empty(), "key {key:?}");
	}
	assert!(encode("", &[], b"", 100, "1").is_empty(), "empty verb");
}

#[test]
fn chunks_cut_around_long_parameters() {
	const LIMIT: usize = 1 << 20;
	let mut key = vec![b'a'; LIMIT + 10];
	let mut value = vec![b'b'; LIMIT];
	value.push(b';');
	let mut body = std::mem::take(&mut key);
	body.push(b'=');
	body.extend_from_slice(&value);

	let sizes = |body: &[u8]| chunks(body, LIMIT).map(<[u8]>::len).collect::<Vec<_>>();
	assert_eq!(sizes(&body), [LIMIT + 10, LIMIT, 2]);
	assert_eq!(chunks(&body, LIMIT).flatten().copied().collect::<Vec<_>>(), body);

	let mut prefixed = "{\"é".as_bytes().to_vec();
	prefixed.extend_from_slice(&body);
	assert_eq!(sizes(&prefixed), [2, LIMIT + 12, LIMIT, 2]);
}

#[test]
fn encoder_refuses_invalid_blob_mime() {
	let blob = Blob::new(b"hello".to_vec(), Some("text/plain".into()));
	assert!(blob.is_ok());
	let mut encoder = Encoder::new(100);
	let msg = Message::Blob(blob.unwrap());
	assert!(matches!(encoder.encode(&msg), Ok(out) if !out.is_empty()));

	let bad = Blob {
		id: tsp_sdk::wire::blob_id(b"hello"),
		mime: Some("text/plain; charset=utf-8".into()),
		data: b"hello".to_vec(),
	};
	assert!(matches!(
		encoder.encode(&Message::Blob(bad)),
		Err(Error::InvalidMessage(_))
	));
}
