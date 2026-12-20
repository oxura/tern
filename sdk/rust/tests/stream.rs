//! Shared with the Go, Python and TypeScript suites. Keep the inputs in
//! this crate so the published crate's tests can run on their own.

use serde::Deserialize;
use serde_json::{Value, json};
use tern_sdk::{
	Event,
	input::{Item, Parser},
	keys::Decoder,
};

#[derive(Deserialize)]
struct Case {
	input:    String,
	expected: Vec<Value>,
}

/// Byte 46 is inside `界`. A frame must split before the whole character.
#[test]
fn shared_chunked_frame() {
	use tern_sdk::wire::{Encoder, Frame, Message, Op, TextMode};
	let frame = Message::Frame(Frame {
		sf:  "s".into(),
		s:   1,
		ops: vec![Op::Text { id: "a".into(), mode: TextMode::Append, text: "界\n<&".into() }],
	});
	let expected: String =
		serde_json::from_str(include_str!("fixtures/frame.json")).expect("fixture");
	assert_eq!(Encoder::new(46).encode(&frame).expect("encode"), expected.as_bytes());
}

#[test]
fn shared_input_streams() {
	let cases: Vec<Case> =
		serde_json::from_str(include_str!("fixtures/input.json")).expect("input cases");
	for case in cases {
		for split in 0..=case.input.len() {
			let mut parser = Parser::new();
			let mut keys = Decoder::new();
			let (a, b) = case.input.as_bytes().split_at(split);
			let mut got = Vec::new();
			for item in parser
				.feed(a)
				.into_iter()
				.chain(parser.feed(b))
				.chain(parser.flush())
			{
				match item {
					Item::Keys(bytes) => got.extend(keys.feed(&bytes).into_iter().map(|k| json!(k))),
					Item::Event(Event::Range(r)) => got.push(json!({
						"ev": "range", "sf": r.sf, "id": r.id, "from": r.from, "to": r.to
					})),
					other => panic!("unexpected input at byte {split}: {other:?}"),
				}
			}
			got.extend(keys.flush().into_iter().map(|k| json!(k)));
			assert_eq!(got, case.expected, "split at byte {split} of {:?}", case.input);
		}
	}
}
