import { describe, expect, test } from 'bun:test';
import { decodeEvent, ui, type RangeEvent } from '../src/index.js';

describe('window', () => {
   test('range events carry the span and surface', () => {
      expect(
         decodeEvent({ ev: 'range', sf: 's1', id: 'main.p', from: 1200, to: 1236 })
      ).toMatchObject({ ev: 'range', sf: 's1', id: 'main.p', from: 1200, to: 1236 });
   });

   test('malformed range events fall back to unknown', () => {
      expect(decodeEvent({ ev: 'range', id: 'main.p', from: 1200 }).ev).toBe('unknown');
      expect(decodeEvent({ ev: 'range', id: 'main.p', from: '1200', to: 1236 }).ev).toBe(
         'unknown'
      );
   });

   test('picker windows serialize as at and size', () => {
      expect(
         ui.picker({ order: ['a', 'b'], window: { at: 1200, size: 5000 } }).props
      ).toEqual({ order: ['a', 'b'], window: { at: 1200, size: 5000 } });
   });

   test('pickers take an onRange handler', () => {
      const onRange = (_event: RangeEvent): void => {};
      expect(ui.picker({ onRange }).handlers?.onRange).toBe(onRange);
   });
});
