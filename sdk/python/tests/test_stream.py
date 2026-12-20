"""Run the same byte streams as the other three SDKs."""

import json
from pathlib import Path
from typing import Any

import pytest

from tern_sdk import wire
from tern_sdk.input import InputParser
from tern_sdk.keys import KeyDecoder
from tern_sdk.wire import RangeEvent

CASES = Path(__file__).resolve().parents[2] / "rust/tests/fixtures/input.json"


def test_shared_chunked_frame() -> None:
    frame = wire.frame("s", 1, [wire.Ops.text("a", "append", "界\n<&")])
    expected = json.loads(CASES.with_name("frame.json").read_text(encoding="utf-8"))
    assert wire.encode("f", frame.body(), limit=46, chunk="1") == expected.encode()


@pytest.mark.parametrize("case", json.loads(CASES.read_text(encoding="utf-8")))
def test_shared_input_streams(case: dict[str, Any]) -> None:
    data = case["input"].encode()
    for split in range(len(data) + 1):
        parser, keys = InputParser(), KeyDecoder()
        got = []
        for item in parser.feed(data[:split]) + parser.feed(data[split:]) + parser.flush():
            if isinstance(item, bytes):
                got.extend(key.to_json() for key in keys.feed(item))
            elif isinstance(item, RangeEvent):
                got.append({"ev": item.ev, "sf": item.sf, "id": item.id, "from": item.from_, "to": item.to})
            else:
                pytest.fail(f"unexpected input at byte {split}: {item!r}")
        got.extend(key.to_json() for key in keys.flush())
        assert got == case["expected"], f"split at byte {split}"
