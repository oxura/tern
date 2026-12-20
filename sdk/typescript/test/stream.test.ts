import { expect, test } from 'bun:test';
import frame from '../../rust/tests/fixtures/frame.json';
import cases from '../../rust/tests/fixtures/input.json';
import { encodeJson, InputParser, KeyDecoder } from '../src/index.js';

test('shared chunked frame', () => {
   const bytes = encodeJson(
      { verb: 'f', body: { sf: 's', s: 1, ops: [['text', 'a', 'append', '界\n<&']] } },
      { limit: 46, chunk: () => '1' }
   );
   expect(bytes).toEqual(new TextEncoder().encode(frame));
});

test('shared SDK input streams', () => {
   for (const { input, expected } of cases) {
      const bytes = new TextEncoder().encode(input);
      // The shared format omits modifiers that aren't held.
      const want = expected.map(item =>
         'name' in item ? { ctrl: false, alt: false, shift: false, meta: false, ...item } : item
      );
      for (let split = 0; split <= bytes.length; split++) {
         const parser = new InputParser();
         const keys = new KeyDecoder();
         const items = [
            ...parser.feed(bytes.subarray(0, split)),
            ...parser.feed(bytes.subarray(split)),
            ...parser.flush(),
         ];
         const got: object[] = [];
         for (const item of items) {
            if (item.type === 'keys') {
               got.push(...keys.feed(item.bytes));
            } else if (item.type === 'event' && item.event.ev === 'range') {
               const { ev, sf, id, from, to } = item.event;
               got.push({ ev, sf, id, from, to });
            } else {
               throw new Error(`Unexpected input at byte ${split}: ${JSON.stringify(item)}`);
            }
         }
         got.push(...keys.flush());
         expect(got, `split at byte ${split}`).toEqual(want);
      }
   }
});
